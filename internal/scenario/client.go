package scenario

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	httpadapter "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/boot"
	"github.com/EggsyOnCode/liqfacility/internal/config"
)

// swap is the handler behind the httptest server: the authentication
// configuration changes while providers register (see rebuild).
type swap struct {
	mu sync.RWMutex
	h  http.Handler
}

func (s *swap) set(h http.Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.h = h
}

func (s *swap) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	h := s.h
	s.mu.RUnlock()
	h.ServeHTTP(w, r)
}

// gateway serves the facility over httptest and records the driver's calls.
type gateway struct {
	sys     *boot.System
	now     func() time.Time
	handler *swap
	srv     *httptest.Server
	client  *http.Client
	sc      *Scenario
	// providerIDs holds the API's provider id per scenario label, set on registration.
	providerIDs map[string]string
	calls       []APICall
}

func newGateway(sys *boot.System, now func() time.Time, sc *Scenario) (*gateway, error) {
	g := &gateway{sys: sys, now: now, sc: sc, handler: &swap{}, providerIDs: map[string]string{}}
	if err := g.rebuild(); err != nil {
		return nil, err
	}
	g.srv = httptest.NewServer(g.handler)
	g.client = g.srv.Client()
	return g, nil
}

func (g *gateway) close() {
	g.client.CloseIdleConnections()
	g.srv.Close()
}

func keyHash(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// rebuild builds the HTTP server over the facility with the keys known so far.
// A provider's id is derived by the application from its registration command
// (D-L9-08a), so before registration its key is bound to a bootstrap principal
// that may register; afterwards to the id the API returned.
func (g *gateway) rebuild() error {
	var keys []config.APIKey
	for _, p := range g.sc.Providers {
		who := "bootstrap:" + p.ID
		if id, ok := g.providerIDs[p.ID]; ok {
			who = id
		}
		keys = append(keys, config.APIKey{Kind: config.APIKeyProvider, Principal: who, SHA256Hex: keyHash(p.APIKey)})
	}
	for _, v := range g.sc.Venues {
		keys = append(keys, config.APIKey{Kind: config.APIKeyVenue, Principal: v.ID, SHA256Hex: keyHash(v.APIKey)})
	}
	f := g.sys.Facility
	srv, err := httpadapter.New(httpadapter.Options{
		Services: httpadapter.Services{Capacity: f.Capacity, Liquidation: f.Liquidation, Auction: f.Auction, Escrow: f.Escrow},
		Auth:     config.Auth{APIKeys: keys}, Now: g.now, MaxWindow: g.sys.Config.MaxWindow,
	})
	if err != nil {
		return err
	}
	g.handler.set(srv)
	return nil
}

// secret is the API key of a credential; ok is false for "none".
func (g *gateway) secret(credential string) (string, bool) {
	kind, id, _ := strings.Cut(credential, ":")
	switch kind {
	case "provider":
		for _, p := range g.sc.Providers {
			if p.ID == id {
				return p.APIKey, true
			}
		}
	case "venue":
		for _, v := range g.sc.Venues {
			if v.ID == id {
				return v.APIKey, true
			}
		}
	}
	return "", false
}

// result is the outcome of one HTTP call.
type result struct {
	status int
	code   string
	body   []byte
}

func (r result) ok() bool { return r.status >= 200 && r.status < 300 }

// send issues one request. A POST carries the Idempotency-Key and a JSON body.
// When record is set the call is added to the API log.
func (g *gateway) send(method, path, credential, ref, idemKey string, replay bool, body any, record bool) (result, error) {
	var rd io.Reader
	if method == http.MethodPost {
		b, err := json.Marshal(body)
		if err != nil {
			return result{}, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, g.srv.URL+path, rd)
	if err != nil {
		return result{}, err
	}
	if secret, ok := g.secret(credential); ok {
		req.Header.Set("X-API-Key", secret)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", idemKey)
	}
	resp, err := g.client.Do(req)
	if err != nil {
		return result{}, fmt.Errorf("scenario: %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return result{}, err
	}
	res := result{status: resp.StatusCode, body: raw}
	if !res.ok() {
		var e struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		res.code = e.Error.Code
		if res.code == "" {
			res.code = fmt.Sprintf("http_%d", res.status)
		}
	}
	if res.status >= http.StatusInternalServerError {
		return res, fmt.Errorf("scenario: %s %s: status %d: %s", method, path, res.status, raw)
	}
	if record {
		g.calls = append(g.calls, APICall{
			Seq: len(g.calls) + 1, At: g.now().UTC(), Method: method, Path: path, Ref: ref, Credential: credential,
			IdempotencyKey: idemKey, Replay: replay, Status: res.status, Code: res.code,
		})
	}
	return res, nil
}

// register registers a provider and records the id the API returned.
func (g *gateway) register(p Provider) error {
	cred := "provider:" + p.ID
	body := map[string]any{"displayName": p.DisplayName, "settlementAddress": p.SettlementAddress}
	res, err := g.send(http.MethodPost, "/v1/providers", cred, "setup:"+p.ID, "setup-register-"+p.ID, false, body, true)
	if err != nil {
		return err
	}
	var out struct {
		ProviderID string `json:"providerId"`
	}
	if !res.ok() || json.Unmarshal(res.body, &out) != nil || out.ProviderID == "" {
		return fmt.Errorf("scenario: registering provider %s: status %d %s", p.ID, res.status, res.body)
	}
	g.providerIDs[p.ID] = out.ProviderID
	return g.rebuild()
}

func (g *gateway) fund(p Provider) error {
	path := "/v1/escrow/" + g.providerIDs[p.ID] + "/deposits"
	res, err := g.send(http.MethodPost, path, "provider:"+p.ID, "setup:"+p.ID, "setup-deposit-"+p.ID, false, map[string]string{"amount": p.Deposit}, true)
	if err != nil {
		return err
	}
	if !res.ok() {
		return fmt.Errorf("scenario: funding provider %s: status %d %s", p.ID, res.status, res.body)
	}
	return nil
}

// view is the request view as the API serves it.
type view struct {
	RequestID       string `json:"requestId"`
	ParentRequestID string `json:"parentRequestId"`
	PositionID      string `json:"positionId"`
	Asset           struct {
		Symbol string `json:"symbol"`
	} `json:"asset"`
	State          string `json:"state"`
	CancelReason   string `json:"cancelReason"`
	Quantity       string `json:"quantity"`
	FilledQuantity string `json:"filledQuantity"`
	Shortfall      string `json:"shortfall"`
	Sequence       uint64 `json:"sequence"`
}

// requestsOf lists the requests of one position through the venue's key.
func (g *gateway) requestsOf(p Position) ([]view, error) {
	res, err := g.send(http.MethodGet, "/v1/liquidations?positionId="+p.ID, "venue:"+p.Venue, "", "", false, nil, false)
	if err != nil {
		return nil, err
	}
	if !res.ok() {
		return nil, fmt.Errorf("scenario: listing requests of %s: status %d %s", p.ID, res.status, res.body)
	}
	var out struct {
		Requests []view `json:"requests"`
	}
	if err := json.Unmarshal(res.body, &out); err != nil {
		return nil, err
	}
	return out.Requests, nil
}

// balance reads a provider's escrow balance.
func (g *gateway) balance(p Provider) (ProviderRecord, error) {
	path := "/v1/escrow/" + g.providerIDs[p.ID] + "/balance"
	res, err := g.send(http.MethodGet, path, "provider:"+p.ID, "", "", false, nil, false)
	if err != nil {
		return ProviderRecord{}, err
	}
	if !res.ok() {
		return ProviderRecord{}, fmt.Errorf("scenario: balance of %s: status %d %s", p.ID, res.status, res.body)
	}
	var b struct {
		Total, Locked, Free, AccruedFees string
	}
	if err := json.Unmarshal(res.body, &b); err != nil {
		return ProviderRecord{}, err
	}
	return ProviderRecord{ID: p.ID, Total: b.Total, Locked: b.Locked, Free: b.Free, AccruedFees: b.AccruedFees}, nil
}
