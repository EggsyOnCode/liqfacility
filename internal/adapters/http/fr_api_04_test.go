package http_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	apihttp "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_API_04_MissingOrUnknownKeyIs401OnEveryRoute(t *testing.T) {
	h := newHarness(t)
	routes := []struct{ method, path, body string }{
		{"POST", "/v1/providers", `{"displayName":"x","settlementAddress":"0xaa"}`},
		{"POST", "/v1/commitments", commitBody(nil)},
		{"POST", "/v1/commitments/c1/cancel", `{"asset":` + assetJSON + `}`},
		{"GET", "/v1/capacity/curve?symbol=TSLAx&chain=base&address=0xabc", ""},
		{"POST", "/v1/liquidations", submitBody(nil)},
		{"POST", "/v1/liquidations/r1/cure", `{}`},
		{"POST", "/v1/liquidations/r1/cancel", `{"reason":"venue_cancelled"}`},
		{"GET", "/v1/liquidations/r1", ""},
		{"GET", "/v1/liquidations?positionId=p", ""},
		{"POST", "/v1/auctions/bids", `{"asset":` + assetJSON + `,"limitPrice":"1","quantity":"1"}`},
		{"GET", "/v1/auctions/indicative?symbol=TSLAx&chain=base&address=0xabc", ""},
		{"POST", "/v1/escrow/prov-1/deposits", `{"amount":"1"}`},
		{"POST", "/v1/escrow/prov-1/withdrawals", `{"amount":"1"}`},
		{"GET", "/v1/escrow/prov-1/balance", ""},
		{"GET", "/v1/reconciliation", ""},
	}
	for _, rt := range routes {
		for _, key := range []string{"", "wrong-secret", secretProv1 + "x", strings.ToUpper(secretProv1), sha(secretProv1)} {
			r := h.do(req{Method: rt.method, Path: rt.path, Key: key, IdemKey: "k", Body: rt.body})
			if r.Status != 401 || r.errCode() != "unauthorized" {
				t.Errorf("%s %s key %q: status %d code %q", rt.method, rt.path, key, r.Status, r.errCode())
			}
			if r.Header.Get("WWW-Authenticate") == "" {
				t.Errorf("%s %s: 401 without WWW-Authenticate", rt.method, rt.path)
			}
		}
	}
	if h.f.total() != 0 {
		t.Fatalf("service reached %d times without a valid key", h.f.total())
	}
}

func TestFR_API_04_StoredHashNotTheSecretIsWhatAuthenticates(t *testing.T) {
	// presenting the hash itself must not authenticate (the config holds only hashes).
	h := newHarness(t)
	r := h.get("/v1/escrow/prov-1/balance", sha(secretProv1))
	if r.Status != 401 {
		t.Fatalf("status %d", r.Status)
	}
}

func TestFR_API_04_RoleMismatchIs403(t *testing.T) {
	h := newHarness(t)
	venueOnProviderRoutes := []struct{ method, path, body string }{
		{"POST", "/v1/providers", `{"displayName":"x","settlementAddress":"0xaa"}`},
		{"POST", "/v1/commitments", commitBody(nil)},
		{"POST", "/v1/commitments/c1/cancel", `{"asset":` + assetJSON + `}`},
		{"POST", "/v1/auctions/bids", `{"asset":` + assetJSON + `,"limitPrice":"1","quantity":"1"}`},
		{"POST", "/v1/escrow/prov-1/deposits", `{"amount":"1"}`},
		{"POST", "/v1/escrow/prov-1/withdrawals", `{"amount":"1"}`},
		{"GET", "/v1/escrow/prov-1/balance", ""},
		{"GET", "/v1/reconciliation", ""},
	}
	for _, rt := range venueOnProviderRoutes {
		r := h.do(req{Method: rt.method, Path: rt.path, Key: secretVenue1, IdemKey: "k", Body: rt.body})
		if r.Status != 403 || r.errCode() != "forbidden" {
			t.Errorf("venue key on %s %s: %d %q", rt.method, rt.path, r.Status, r.errCode())
		}
	}
	providerOnVenueRoutes := []struct{ method, path, body string }{
		{"POST", "/v1/liquidations", submitBody(nil)},
		{"POST", "/v1/liquidations/r1/cure", `{}`},
		{"POST", "/v1/liquidations/r1/cancel", `{"reason":"venue_cancelled"}`},
		{"GET", "/v1/liquidations/r1", ""},
		{"GET", "/v1/liquidations?positionId=p", ""},
	}
	for _, rt := range providerOnVenueRoutes {
		r := h.do(req{Method: rt.method, Path: rt.path, Key: secretProv1, IdemKey: "k", Body: rt.body})
		if r.Status != 403 || r.errCode() != "forbidden" {
			t.Errorf("provider key on %s %s: %d %q", rt.method, rt.path, r.Status, r.errCode())
		}
	}
	if h.f.total() != 0 {
		t.Fatalf("service reached on forbidden calls: %d", h.f.total())
	}
}

func TestFR_API_04_HealthzIsOpenAndNothingElse(t *testing.T) {
	h := newHarness(t)
	if r := h.get("/healthz", ""); r.Status != 200 {
		t.Fatalf("%d", r.Status)
	}
	// a 404 for unknown routes must not be reachable unauthenticated to probe the API surface either:
	// unknown /v1 paths without a key are 401.
	if r := h.get("/v1/does-not-exist", ""); r.Status != 401 {
		t.Fatalf("unknown route unauthenticated: %d", r.Status)
	}
}

func TestFR_API_04_NewRejectsBadKeyConfig(t *testing.T) {
	good := authCfg()
	bad := map[string]config.Auth{
		"short hash":     {APIKeys: []config.APIKey{{Kind: config.APIKeyProvider, Principal: "p", SHA256Hex: "abcd"}}},
		"upper hex":      {APIKeys: []config.APIKey{{Kind: config.APIKeyProvider, Principal: "p", SHA256Hex: strings.ToUpper(sha("s"))}}},
		"non hex":        {APIKeys: []config.APIKey{{Kind: config.APIKeyProvider, Principal: "p", SHA256Hex: strings.Repeat("z", 64)}}},
		"plain secret":   {APIKeys: []config.APIKey{{Kind: config.APIKeyProvider, Principal: "p", SHA256Hex: "secret-provider-one"}}},
		"bad kind":       {APIKeys: []config.APIKey{{Kind: "admin", Principal: "p", SHA256Hex: sha("s")}}},
		"empty princ":    {APIKeys: []config.APIKey{{Kind: config.APIKeyVenue, Principal: "", SHA256Hex: sha("s")}}},
		"duplicate hash": {APIKeys: []config.APIKey{{Kind: config.APIKeyVenue, Principal: "a", SHA256Hex: sha("s")}, {Kind: config.APIKeyProvider, Principal: "b", SHA256Hex: sha("s")}}},
	}
	f := &fake{}
	for name, a := range bad {
		_, err := apihttp.New(apihttp.Options{
			Services: apihttp.Services{Capacity: f, Liquidation: f, Auction: f, Escrow: f},
			Auth:     a, Now: func() time.Time { return t0 }, MaxWindow: time.Hour,
		})
		if !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	if _, err := apihttp.New(apihttp.Options{
		Services: apihttp.Services{Capacity: f, Liquidation: f, Auction: f, Escrow: f},
		Auth:     good, Now: func() time.Time { return t0 }, MaxWindow: time.Hour,
	}); err != nil {
		t.Fatalf("good config: %v", err)
	}
	for name, mod := range map[string]func(*apihttp.Options){
		"no now":        func(o *apihttp.Options) { o.Now = nil },
		"no max window": func(o *apihttp.Options) { o.MaxWindow = 0 },
		"no services":   func(o *apihttp.Options) { o.Services = apihttp.Services{} },
		"no keys":       func(o *apihttp.Options) { o.Auth = config.Auth{} },
	} {
		o := apihttp.Options{
			Services: apihttp.Services{Capacity: f, Liquidation: f, Auction: f, Escrow: f},
			Auth:     good, Now: func() time.Time { return t0 }, MaxWindow: time.Hour,
		}
		mod(&o)
		if _, err := apihttp.New(o); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// ---- NFR-07: a provider acts only on its own things; a venue only on its own requests ----

func TestNFR_07_ProviderIDFromKeyNotFromBody(t *testing.T) {
	h := newHarness(t)
	// prov-2 attempts to post as prov-1.
	r := h.post("/v1/commitments", secretProv2, "k", commitBody(map[string]string{"providerId": `"prov-1"`}))
	if r.Status != 403 || r.errCode() != "forbidden" {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	// naming oneself is accepted and equals the principal.
	r = h.post("/v1/commitments", secretProv2, "k2", commitBody(map[string]string{"providerId": `"prov-2"`}))
	if r.Status != 201 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	if h.f.count("PostCommitment") != 1 || as[app.PostCommitment](h.f.last("PostCommitment")).ProviderID != "prov-2" {
		t.Fatal("wrong provider")
	}
}

func TestNFR_07_ProviderCannotTouchAnotherProvidersEscrow(t *testing.T) {
	h := newHarness(t)
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/v1/escrow/prov-1/deposits", `{"amount":"1"}`},
		{"POST", "/v1/escrow/prov-1/withdrawals", `{"amount":"1"}`},
		{"GET", "/v1/escrow/prov-1/balance", ""},
	} {
		r := h.do(req{Method: c.method, Path: c.path, Key: secretProv2, IdemKey: "k", Body: c.body})
		if r.Status != 403 || r.errCode() != "forbidden" {
			t.Errorf("%s %s: %d %q", c.method, c.path, r.Status, r.errCode())
		}
	}
	if h.f.total() != 0 {
		t.Fatalf("service reached: %d", h.f.total())
	}
}

func TestNFR_07_BidderIsThePrincipal(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/auctions/bids", secretProv1, "k", `{"providerId":"prov-2","asset":`+assetJSON+`,"limitPrice":"1","quantity":"1"}`)
	if r.Status != 403 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	if h.f.count("PlaceBid") != 0 {
		t.Fatal("bid placed for another provider")
	}
}

func TestNFR_07_CancelCommitmentCarriesPrincipalSoServiceEnforcesOwnership(t *testing.T) {
	h := newHarness(t)
	h.f.cancelCom = func(c app.CancelCommitment) error {
		if c.ProviderID != "prov-1" {
			return shared.ErrNotFound
		}
		return nil
	}
	if r := h.post("/v1/commitments/c1/cancel", secretProv2, "k", `{"asset":`+assetJSON+`}`); r.Status != 404 {
		t.Fatalf("other provider: %d", r.Status)
	}
	if r := h.post("/v1/commitments/c1/cancel", secretProv1, "k", `{"asset":`+assetJSON+`}`); r.Status != 204 {
		t.Fatalf("owner: %d", r.Status)
	}
}

func TestNFR_07_VenueIDComesFromKeyOnEveryVenueCommand(t *testing.T) {
	h := newHarness(t)
	h.post("/v1/liquidations", secretVenue2, "k1", submitBody(nil))
	h.post("/v1/liquidations/r1/cure", secretVenue2, "k2", `{}`)
	h.post("/v1/liquidations/r1/cancel", secretVenue2, "k3", `{"reason":"venue_cancelled"}`)
	if v := as[app.SubmitLiquidation](h.f.last("Submit")).VenueID; v != "venue-2" {
		t.Errorf("submit venue %q", v)
	}
	if v := as[app.CureLiquidation](h.f.last("Cure")).VenueID; v != "venue-2" {
		t.Errorf("cure venue %q", v)
	}
	if v := as[app.CancelLiquidation](h.f.last("CancelLiq")).VenueID; v != "venue-2" {
		t.Errorf("cancel venue %q", v)
	}
}

func TestNFR_07_VenueIDInBodyMustMatchPrincipal(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/liquidations", secretVenue1, "k", submitBody(map[string]string{"venueId": `"venue-2"`}))
	if r.Status != 403 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	if h.f.count("Submit") != 0 {
		t.Fatal("submitted for another venue")
	}
}

func TestNFR_07_ForeignRequestStatusIsNotFoundNotForbidden(t *testing.T) {
	h := newHarness(t)
	// Status has no venue argument: the adapter hides requests of other venues (D-66).
	h.f.status = func(id shared.RequestID) (app.RequestView, error) { return reqView(id, "venue-1"), nil }
	if r := h.get("/v1/liquidations/req-1", secretVenue2); r.Status != 404 || r.errCode() != "not_found" {
		t.Fatalf("foreign venue: %d %s", r.Status, r.Body)
	}
	if r := h.get("/v1/liquidations/req-1", secretVenue1); r.Status != 200 {
		t.Fatalf("owner: %d", r.Status)
	}
	// the 404 for a foreign request is indistinguishable from a missing one.
	h.f.status = func(shared.RequestID) (app.RequestView, error) { return app.RequestView{}, shared.ErrNotFound }
	missing := h.get("/v1/liquidations/req-1", secretVenue2)
	h.f.status = func(id shared.RequestID) (app.RequestView, error) { return reqView(id, "venue-1"), nil }
	foreign := h.get("/v1/liquidations/req-1", secretVenue2)
	if missing.Status != foreign.Status || string(stripRID(missing.Body)) != string(stripRID(foreign.Body)) {
		t.Fatalf("distinguishable: %s vs %s", missing.Body, foreign.Body)
	}
}

func stripRID(b []byte) []byte {
	s := string(b)
	i := strings.Index(s, `"requestId"`)
	if i < 0 {
		return b
	}
	return []byte(s[:i])
}

func TestNFR_07_FindByPositionScopedToVenue(t *testing.T) {
	h := newHarness(t)
	h.get("/v1/liquidations?positionId=pos-9", secretVenue2)
	arg := as[struct {
		V shared.VenueID
		P shared.PositionID
	}](h.f.last("FindByPosition"))
	if arg.V != "venue-2" {
		t.Fatalf("venue %q", arg.V)
	}
}

func TestNFR_07_FindByPositionDropsViewsOfOtherVenues(t *testing.T) {
	h := newHarness(t)
	h.f.byPosition = func(v shared.VenueID, p shared.PositionID) ([]app.RequestView, error) {
		return []app.RequestView{reqView("r-a", "venue-1"), reqView("r-b", "venue-2")}, nil
	}
	rs := asArr(h.get("/v1/liquidations?positionId=pos-9", secretVenue1).JSON()["requests"])
	if len(rs) != 1 || asObj(rs[0])["requestId"] != "r-a" {
		t.Fatalf("defence in depth failed: %v", rs)
	}
}

func TestNFR_07_ReconciliationVenueForbiddenProviderSeesOwnBreaksOnly(t *testing.T) {
	h := newHarness(t)
	if r := h.get("/v1/reconciliation", secretVenue1); r.Status != 403 {
		t.Fatalf("venue: %d", r.Status)
	}
	br := asArr(h.get("/v1/reconciliation", secretProv1).JSON()["breaks"])
	for _, b := range br {
		if asObj(b)["providerId"] != "prov-1" {
			t.Fatalf("leaked break %v", b)
		}
	}
}

func TestNFR_07_SecretsNeverLoggedOrReturned(t *testing.T) {
	h := newHarness(t)
	h.post("/v1/commitments", secretProv1, "k", commitBody(nil))
	h.get("/v1/escrow/prov-1/balance", "wrong-secret-xyz")
	out := h.logs.String()
	for _, s := range []string{secretProv1, "wrong-secret-xyz", sha(secretProv1)} {
		if strings.Contains(out, s) {
			t.Fatalf("log contains credential material %q", s)
		}
	}
}

func TestNFR_07_ConstantTimeishAuthDoesNotAcceptPrefixes(t *testing.T) {
	h := newHarness(t)
	// Raw header values via the handler: the Go client would trim the spaces.
	for _, k := range []string{secretProv1[:len(secretProv1)-1], secretProv1 + " ", " " + secretProv1, secretProv1 + "\t", secretProv1 + "x"} {
		if r := h.direct("GET", "/v1/escrow/prov-1/balance", "", map[string]string{"X-API-Key": k}); r.Status != 401 {
			t.Errorf("key %q accepted: %d", k, r.Status)
		}
	}
}
