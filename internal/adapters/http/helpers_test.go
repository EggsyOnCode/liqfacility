package http_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	apihttp "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	secretProv1  = "secret-provider-one"
	secretProv2  = "secret-provider-two"
	secretVenue1 = "secret-venue-one"
	secretVenue2 = "secret-venue-two"
)

var t0 = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)

func sha(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func authCfg() config.Auth {
	return config.Auth{APIKeys: []config.APIKey{
		{Kind: config.APIKeyProvider, Principal: "prov-1", SHA256Hex: sha(secretProv1)},
		{Kind: config.APIKeyProvider, Principal: "prov-2", SHA256Hex: sha(secretProv2)},
		{Kind: config.APIKeyVenue, Principal: "venue-1", SHA256Hex: sha(secretVenue1)},
		{Kind: config.APIKeyVenue, Principal: "venue-2", SHA256Hex: sha(secretVenue2)},
	}}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func qty(s string) shared.Quantity { return must(shared.ParseQuantity(s)) }
func money(s string) shared.Money  { return must(shared.ParseMoney(s)) }
func price(s string) shared.Price  { return must(shared.ParsePrice(s)) }
func bp(v int64) shared.BasisPoints {
	return must(shared.NewBasisPoints(v))
}

var tsla = must(shared.NewAssetID("TSLAx", "base", "0xabc"))

// fake implements all four service interfaces; every call is recorded and the
// result is set by the func fields. No generated mocks.
type fake struct {
	mu    sync.Mutex
	calls []call

	register    func(app.RegisterProvider) (shared.ProviderID, error)
	post        func(app.PostCommitment) (shared.CommitmentID, error)
	cancelCom   func(app.CancelCommitment) error
	curve       func(shared.AssetID, time.Time) (app.CapacityCurve, error)
	submit      func(app.SubmitLiquidation) (shared.RequestID, error)
	cure        func(app.CureLiquidation) error
	cancelLiq   func(app.CancelLiquidation) error
	status      func(shared.RequestID) (app.RequestView, error)
	byPosition  func(shared.VenueID, shared.PositionID) ([]app.RequestView, error)
	bid         func(app.PlaceBid) (shared.BidID, error)
	indicative  func(shared.AssetID) (app.IndicativeView, error)
	deposit     func(app.Deposit) error
	withdraw    func(app.Withdraw) error
	balance     func(shared.ProviderID) (app.BalanceView, error)
	reconcile   func() (app.ReconciliationReport, error)
	postBlocker chan struct{} // when non-nil, PostCommitment blocks on it
}

type call struct {
	Name string
	Arg  any
}

func (f *fake) rec(name string, arg any) {
	f.mu.Lock()
	f.calls = append(f.calls, call{name, arg})
	f.mu.Unlock()
}

func (f *fake) count(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c.Name == name {
			n++
		}
	}
	return n
}

func (f *fake) total() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.calls) }

func (f *fake) last(name string) any {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.calls) - 1; i >= 0; i-- {
		if f.calls[i].Name == name {
			return f.calls[i].Arg
		}
	}
	return nil
}

func (f *fake) RegisterProvider(_ context.Context, c app.RegisterProvider) (shared.ProviderID, error) {
	f.rec("RegisterProvider", c)
	if f.register != nil {
		return f.register(c)
	}
	return "prov-new", nil
}

func (f *fake) PostCommitment(_ context.Context, c app.PostCommitment) (shared.CommitmentID, error) {
	f.rec("PostCommitment", c)
	if f.postBlocker != nil {
		<-f.postBlocker
	}
	if f.post != nil {
		return f.post(c)
	}
	return "com-1", nil
}

func (f *fake) CancelCommitment(_ context.Context, c app.CancelCommitment) error {
	f.rec("CancelCommitment", c)
	if f.cancelCom != nil {
		return f.cancelCom(c)
	}
	return nil
}

func (f *fake) CapacityCurve(_ context.Context, a shared.AssetID, at time.Time) (app.CapacityCurve, error) {
	f.rec("CapacityCurve", struct {
		Asset shared.AssetID
		At    time.Time
	}{a, at})
	if f.curve != nil {
		return f.curve(a, at)
	}
	return app.CapacityCurve{Asset: a, At: at, Tiers: []app.CapacityTier{
		{Discount: bp(100), Quantity: qty("10"), Cumulative: qty("10")},
		{Discount: bp(250), Quantity: qty("5.5"), Cumulative: qty("15.5")},
	}}, nil
}

func (f *fake) Submit(_ context.Context, c app.SubmitLiquidation) (shared.RequestID, error) {
	f.rec("Submit", c)
	if f.submit != nil {
		return f.submit(c)
	}
	return "req-1", nil
}

func (f *fake) Cure(_ context.Context, c app.CureLiquidation) error {
	f.rec("Cure", c)
	if f.cure != nil {
		return f.cure(c)
	}
	return nil
}

func (f *fake) Cancel(_ context.Context, c app.CancelLiquidation) error {
	f.rec("CancelLiq", c)
	if f.cancelLiq != nil {
		return f.cancelLiq(c)
	}
	return nil
}

func (f *fake) Status(_ context.Context, id shared.RequestID) (app.RequestView, error) {
	f.rec("Status", id)
	if f.status != nil {
		return f.status(id)
	}
	return reqView(id, "venue-1"), nil
}

func (f *fake) FindByPosition(_ context.Context, v shared.VenueID, p shared.PositionID) ([]app.RequestView, error) {
	f.rec("FindByPosition", struct {
		V shared.VenueID
		P shared.PositionID
	}{v, p})
	if f.byPosition != nil {
		return f.byPosition(v, p)
	}
	return []app.RequestView{reqView("req-1", v), reqView("req-2", v)}, nil
}

func (f *fake) PlaceBid(_ context.Context, c app.PlaceBid) (shared.BidID, error) {
	f.rec("PlaceBid", c)
	if f.bid != nil {
		return f.bid(c)
	}
	return "bid-1", nil
}

func (f *fake) Indicative(_ context.Context, a shared.AssetID) (app.IndicativeView, error) {
	f.rec("Indicative", a)
	if f.indicative != nil {
		return f.indicative(a)
	}
	return app.IndicativeView{
		AuctionID: "auc-1", Asset: a, State: shared.AuctionStateCollecting,
		ReferencePrice: price("200.5"), HasIndicative: true,
		IndicativePrice: price("198.25"), IndicativeVolume: qty("7.5"),
		CollectUntil: t0.Add(time.Hour), PublishedAt: t0,
	}, nil
}

func (f *fake) Deposit(_ context.Context, c app.Deposit) error {
	f.rec("Deposit", c)
	if f.deposit != nil {
		return f.deposit(c)
	}
	return nil
}

func (f *fake) Withdraw(_ context.Context, c app.Withdraw) error {
	f.rec("Withdraw", c)
	if f.withdraw != nil {
		return f.withdraw(c)
	}
	return nil
}

func (f *fake) Balance(_ context.Context, p shared.ProviderID) (app.BalanceView, error) {
	f.rec("Balance", p)
	if f.balance != nil {
		return f.balance(p)
	}
	return app.BalanceView{
		ProviderID: p, Total: money("1000.5"), Locked: money("400"),
		Free: money("600.5"), AccruedFees: money("1.25"),
	}, nil
}

func (f *fake) Reconcile(context.Context) (app.ReconciliationReport, error) {
	f.rec("Reconcile", nil)
	if f.reconcile != nil {
		return f.reconcile()
	}
	return app.ReconciliationReport{RanAt: t0, ProvidersChecked: 2, Breaks: []app.ReconciliationBreak{
		{ProviderID: "prov-1", Field: app.BreakFieldTotal, Ledger: money("10"), Settlement: money("9"), Difference: money("1")},
		{ProviderID: "prov-2", Field: app.BreakFieldLocked, Ledger: money("5"), Settlement: money("6"), Difference: money("-1")},
	}}, nil
}

func reqView(id shared.RequestID, venue shared.VenueID) app.RequestView {
	return app.RequestView{
		RequestID: id, VenueID: venue, PositionID: "pos-9", Asset: tsla,
		State: shared.RequestStateQueued, Quantity: qty("12.5"), FilledQuantity: shared.ZeroQuantity(),
		MaxDiscount: bp(300), EligibleAt: t0, Sequence: must(shared.NewSequence(7)),
		Shortfall: shared.ZeroMoney(), FillIDs: []shared.FillID{"fill-1", "fill-2"}, UpdatedAt: t0,
	}
}

var (
	_ app.CapacityService    = (*fake)(nil)
	_ app.LiquidationService = (*fake)(nil)
	_ app.AuctionService     = (*fake)(nil)
	_ app.EscrowService      = (*fake)(nil)
)

// lockedBuf is a goroutine-safe buffer for log and trace output.
type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedBuf) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

type harness struct {
	t       *testing.T
	f       *fake
	srv     *apihttp.Server
	ts      *httptest.Server
	logs    *lockedBuf
	traces  *lockedBuf
	metrics *apihttp.Metrics
}

func newHarness(t *testing.T, mod ...func(*apihttp.Options)) *harness {
	t.Helper()
	h := &harness{t: t, f: &fake{}, logs: &lockedBuf{}, traces: &lockedBuf{}, metrics: apihttp.NewMetrics()}
	opts := apihttp.Options{
		Services:    apihttp.Services{Capacity: h.f, Liquidation: h.f, Auction: h.f, Escrow: h.f},
		Auth:        authCfg(),
		Now:         func() time.Time { return t0 },
		MaxWindow:   72 * time.Hour,
		Logger:      slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		Metrics:     h.metrics,
		TraceWriter: h.traces,
	}
	for _, m := range mod {
		m(&opts)
	}
	srv, err := apihttp.New(opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h.srv = srv
	h.ts = httptest.NewServer(srv)
	t.Cleanup(h.ts.Close)
	return h
}

type resp struct {
	Status int
	Header nethttp.Header
	Body   []byte
}

func (r resp) JSON() map[string]any {
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		panic("response is not a JSON object: " + string(r.Body))
	}
	return m
}

// errCode returns error.code of an error response.
func (r resp) errCode() string {
	e, _ := r.JSON()["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

type req struct {
	Method, Path, Key, IdemKey, Body string
	Header                           map[string]string
	NoCT                             bool
}

func (h *harness) do(r req) resp {
	h.t.Helper()
	var body io.Reader
	if r.Body != "" {
		body = strings.NewReader(r.Body)
	}
	hr, err := nethttp.NewRequest(r.Method, h.ts.URL+r.Path, body)
	if err != nil {
		h.t.Fatal(err)
	}
	if r.Key != "" {
		hr.Header.Set("X-API-Key", r.Key)
	}
	if r.IdemKey != "" {
		hr.Header.Set("Idempotency-Key", r.IdemKey)
	}
	if r.Body != "" && !r.NoCT {
		hr.Header.Set("Content-Type", "application/json")
	}
	for k, v := range r.Header {
		hr.Header.Set(k, v)
	}
	res, err := nethttp.DefaultClient.Do(hr)
	if err != nil {
		h.t.Fatalf("request: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return resp{Status: res.StatusCode, Header: res.Header, Body: b}
}

func (h *harness) post(path, key, idem, body string) resp {
	h.t.Helper()
	return h.do(req{Method: "POST", Path: path, Key: key, IdemKey: idem, Body: body})
}

func (h *harness) get(path, key string) resp {
	h.t.Helper()
	return h.do(req{Method: "GET", Path: path, Key: key})
}

const assetJSON = `{"symbol":"TSLAx","chain":"base","address":"0xabc"}`

func commitBody(mod map[string]string) string {
	f := map[string]string{
		"asset":       assetJSON,
		"windowStart": `"2026-03-07T14:30:00Z"`,
		"windowEnd":   `"2026-03-09T14:30:00Z"`,
		"quantity":    `"100.5"`,
		"discountBp":  `250`,
		"feeBp":       `10`,
	}
	for k, v := range mod {
		if v == "" {
			delete(f, k)
		} else {
			f[k] = v
		}
	}
	var parts []string
	for k, v := range f {
		parts = append(parts, `"`+k+`":`+v)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func submitBody(mod map[string]string) string {
	f := map[string]string{
		"positionId":         `"pos-9"`,
		"asset":              assetJSON,
		"quantity":           `"12.5"`,
		"maxDiscountBp":      `300`,
		"eligibleAt":         `"2026-03-06T11:00:00Z"`,
		"healthFactorBp":     `9500`,
		"estimatedShortfall": `"125.5"`,
	}
	for k, v := range mod {
		if v == "" {
			delete(f, k)
		} else {
			f[k] = v
		}
	}
	var parts []string
	for k, v := range f {
		parts = append(parts, `"`+k+`":`+v)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func bigInt(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }

func (h *harness) mu()   { h.f.mu.Lock() }
func (h *harness) unmu() { h.f.mu.Unlock() }

type optionsT = apihttp.Options

func asObj(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		panic("not a JSON object")
	}
	return m
}

func asArr(v any) []any {
	a, ok := v.([]any)
	if !ok {
		panic("not a JSON array")
	}
	return a
}

// direct serves a request straight into the handler, bypassing the Go HTTP
// client so header values reach the server exactly as given (the client trims
// or rejects whitespace and control characters). Headers are set verbatim.
func (h *harness) direct(method, path, body string, hdr map[string]string) resp {
	h.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, path, rd)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		r.Header[nethttp.CanonicalHeaderKey(k)] = []string{v}
	}
	w := httptest.NewRecorder()
	h.srv.ServeHTTP(w, r)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return resp{Status: res.StatusCode, Header: res.Header, Body: b}
}

// as is a checked type assertion for recorded call arguments.
func as[T any](v any) T {
	t, ok := v.(T)
	if !ok {
		panic(fmt.Sprintf("recorded argument has type %T, want %T", v, t))
	}
	return t
}
