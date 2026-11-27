package http_test

import (
	"errors"
	"fmt"
	nethttp "net/http"
	"os"
	"strings"
	"testing"
	"time"

	apihttp "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_API_01_RegisterProvider(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/providers", secretProv1, "k1", `{"displayName":"Acme Capital","settlementAddress":"0x00000000000000000000000000000000000000aa"}`)
	if r.Status != 201 {
		t.Fatalf("status %d body %s", r.Status, r.Body)
	}
	if got := r.JSON()["providerId"]; got != "prov-new" {
		t.Fatalf("providerId = %v", got)
	}
	c := h.f.last("RegisterProvider").(app.RegisterProvider)
	if c.DisplayName != "Acme Capital" || c.SettlementAddress != "0x00000000000000000000000000000000000000aa" {
		t.Fatalf("command = %+v", c)
	}
	if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("content type %q", r.Header.Get("Content-Type"))
	}
}

func TestFR_API_01_RegisterProviderRejectsEmptyFields(t *testing.T) {
	h := newHarness(t)
	for i, body := range []string{
		`{"displayName":"","settlementAddress":"0xaa"}`,
		`{"displayName":"x","settlementAddress":""}`,
		`{"displayName":"x"}`,
		`{}`,
	} {
		r := h.post("/v1/providers", secretProv1, fmt.Sprintf("k%d", i), body)
		if r.Status != 400 || r.errCode() != "invalid_request" {
			t.Fatalf("%s: status %d code %q", body, r.Status, r.errCode())
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called for invalid input")
	}
}

func TestFR_API_01_PostCommitment(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments", secretProv1, "k1", commitBody(nil))
	if r.Status != 201 || r.JSON()["commitmentId"] != "com-1" {
		t.Fatalf("status %d body %s", r.Status, r.Body)
	}
	c := h.f.last("PostCommitment").(app.PostCommitment)
	if c.ProviderID != "prov-1" {
		t.Fatalf("provider from key principal expected, got %q", c.ProviderID)
	}
	if c.Asset != tsla {
		t.Fatalf("asset %v", c.Asset)
	}
	if !c.Window.Start().Equal(time.Date(2026, 3, 7, 14, 30, 0, 0, time.UTC)) || !c.Window.End().Equal(time.Date(2026, 3, 9, 14, 30, 0, 0, time.UTC)) {
		t.Fatalf("window %v..%v", c.Window.Start(), c.Window.End())
	}
	if c.Window.Start().Location() != time.UTC {
		t.Fatal("window instants must be UTC")
	}
	if !c.Quantity.Equal(qty("100.5")) || c.Discount.Value() != 250 || c.Fee.Value() != 10 {
		t.Fatalf("command %+v", c)
	}
}

func TestFR_API_01_PostCommitmentNonUTCOffsetNormalised(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments", secretProv1, "k1", commitBody(map[string]string{
		"windowStart": `"2026-03-07T09:30:00-05:00"`, "windowEnd": `"2026-03-09T09:30:00-05:00"`,
	}))
	if r.Status != 201 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	c := h.f.last("PostCommitment").(app.PostCommitment)
	if !c.Window.Start().Equal(time.Date(2026, 3, 7, 14, 30, 0, 0, time.UTC)) || c.Window.Start().Location() != time.UTC {
		t.Fatalf("start %v", c.Window.Start())
	}
}

func TestFR_API_01_PostCommitmentFeeDefaultsToZero(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments", secretProv1, "k1", commitBody(map[string]string{"feeBp": ""}))
	if r.Status != 201 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	if c := h.f.last("PostCommitment").(app.PostCommitment); c.Fee.Value() != 0 {
		t.Fatalf("fee %d", c.Fee.Value())
	}
}

func TestFR_API_01_CancelCommitment(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments/com-77/cancel", secretProv1, "k1", `{"asset":`+assetJSON+`}`)
	if r.Status != 204 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	c := h.f.last("CancelCommitment").(app.CancelCommitment)
	if c.ProviderID != "prov-1" || c.CommitmentID != "com-77" || c.Asset != tsla {
		t.Fatalf("command %+v", c)
	}
}

func TestFR_API_01_CapacityCurve(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/capacity/curve?symbol=TSLAx&chain=base&address=0xabc&at=2026-03-06T15:00:00Z", secretProv1)
	if r.Status != 200 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	arg := h.f.last("CapacityCurve").(struct {
		Asset shared.AssetID
		At    time.Time
	})
	if arg.Asset != tsla || !arg.At.Equal(time.Date(2026, 3, 6, 15, 0, 0, 0, time.UTC)) {
		t.Fatalf("args %+v", arg)
	}
	tiers, _ := r.JSON()["tiers"].([]any)
	if len(tiers) != 2 {
		t.Fatalf("tiers %v", r.JSON()["tiers"])
	}
	t1 := tiers[1].(map[string]any)
	if t1["discountBp"] != float64(250) || t1["quantity"] != "5.5" || t1["cumulative"] != "15.5" {
		t.Fatalf("tier %v", t1)
	}
	// quantities are decimal strings, never numbers (NFR-03).
	if _, ok := t1["quantity"].(string); !ok {
		t.Fatal("quantity must be a JSON string")
	}
}

func TestFR_API_01_CapacityCurveDefaultsToNow(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/capacity/curve?symbol=TSLAx&chain=base&address=0xabc", secretVenue1)
	if r.Status != 200 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	arg := h.f.last("CapacityCurve").(struct {
		Asset shared.AssetID
		At    time.Time
	})
	if !arg.At.Equal(t0) {
		t.Fatalf("at %v want injected now %v", arg.At, t0)
	}
}

func TestFR_API_01_CapacityCurveBadQuery(t *testing.T) {
	h := newHarness(t)
	for _, q := range []string{
		"", "?symbol=TSLAx&chain=base", "?symbol=TSLAx&chain=base&address=0xabc&at=yesterday",
		"?symbol=TSLAx&chain=base&address=0xabc&at=1700000000",
	} {
		r := h.get("/v1/capacity/curve"+q, secretProv1)
		if r.Status != 400 || r.errCode() != "invalid_request" {
			t.Fatalf("%q: status %d code %q", q, r.Status, r.errCode())
		}
	}
}

func TestFR_API_01_SubmitLiquidation(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	if r.Status != 201 || r.JSON()["requestId"] != "req-1" {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	c := h.f.last("Submit").(app.SubmitLiquidation)
	if c.VenueID != "venue-1" || c.PositionID != "pos-9" || c.Asset != tsla {
		t.Fatalf("command %+v", c)
	}
	if !c.Quantity.Equal(qty("12.5")) || c.MaxDiscount.Value() != 300 || c.HealthFactor.Value() != 9500 {
		t.Fatalf("command %+v", c)
	}
	if !c.EligibleAt.Equal(time.Date(2026, 3, 6, 11, 0, 0, 0, time.UTC)) {
		t.Fatalf("eligibleAt %v", c.EligibleAt)
	}
	if c.EstimatedShortfall.String() != "125.5" && c.EstimatedShortfall.String() != "125.500000" {
		t.Fatalf("shortfall %s", c.EstimatedShortfall)
	}
}

func TestFR_API_01_SubmitShortfallOptionalDefaultsToZeroMoney(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/liquidations", secretVenue1, "k1", submitBody(map[string]string{"estimatedShortfall": ""}))
	if r.Status != 201 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	c := h.f.last("Submit").(app.SubmitLiquidation)
	if !c.EstimatedShortfall.IsValid() || c.EstimatedShortfall.Micros().Sign() != 0 {
		t.Fatalf("want ZeroMoney (D-62), got %v", c.EstimatedShortfall)
	}
}

func TestFR_API_01_CureAndCancelLiquidation(t *testing.T) {
	h := newHarness(t)
	if r := h.post("/v1/liquidations/req-5/cure", secretVenue1, "k1", `{}`); r.Status != 204 {
		t.Fatalf("cure status %d %s", r.Status, r.Body)
	}
	cure := h.f.last("Cure").(app.CureLiquidation)
	if cure.VenueID != "venue-1" || cure.RequestID != "req-5" {
		t.Fatalf("cure %+v", cure)
	}
	if r := h.post("/v1/liquidations/req-5/cancel", secretVenue1, "k2", `{"reason":"venue_cancelled"}`); r.Status != 204 {
		t.Fatalf("cancel status %d %s", r.Status, r.Body)
	}
	cn := h.f.last("CancelLiq").(app.CancelLiquidation)
	if cn.VenueID != "venue-1" || cn.RequestID != "req-5" || cn.Reason != shared.CancelReasonVenueCancelled {
		t.Fatalf("cancel %+v", cn)
	}
	if r := h.post("/v1/liquidations/req-5/cancel", secretVenue1, "k3", `{"reason":"liquidated_elsewhere"}`); r.Status != 204 {
		t.Fatalf("status %d", r.Status)
	}
	if cn := h.f.last("CancelLiq").(app.CancelLiquidation); cn.Reason != shared.CancelReasonLiquidatedElsewhere {
		t.Fatalf("reason %v", cn.Reason)
	}
}

func TestFR_API_01_CureWithoutBodyAccepted(t *testing.T) {
	h := newHarness(t)
	if r := h.post("/v1/liquidations/req-5/cure", secretVenue1, "k1", ""); r.Status != 204 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
}

func TestFR_API_01_CancelRejectsUnknownReason(t *testing.T) {
	h := newHarness(t)
	for i, b := range []string{`{"reason":"because"}`, `{"reason":""}`, `{}`} {
		r := h.post("/v1/liquidations/req-5/cancel", secretVenue1, fmt.Sprintf("k%d", i), b)
		if r.Status != 400 {
			t.Fatalf("%s: status %d", b, r.Status)
		}
	}
	if h.f.count("CancelLiq") != 0 {
		t.Fatal("service called")
	}
}

func TestFR_API_01_LiquidationStatus(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/liquidations/req-1", secretVenue1)
	if r.Status != 200 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	m := r.JSON()
	want := map[string]any{
		"requestId": "req-1", "venueId": "venue-1", "positionId": "pos-9", "state": "queued",
		"quantity": "12.5", "filledQuantity": "0", "maxDiscountBp": float64(300),
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v (%T), want %v", k, m[k], m[k], v)
		}
	}
	ids, _ := m["fillIds"].([]any)
	if len(ids) != 2 || ids[0] != "fill-1" {
		t.Fatalf("fillIds %v", m["fillIds"])
	}
	if _, ok := m["shortfall"].(string); !ok {
		t.Fatalf("shortfall must be a decimal string, got %T", m["shortfall"])
	}
}

func TestFR_API_01_LiquidationStatusFinalCancelledShowsReason(t *testing.T) {
	h := newHarness(t)
	h.f.status = func(id shared.RequestID) (app.RequestView, error) {
		v := reqView(id, "venue-1")
		v.State = shared.RequestStateCancelled
		v.CancelReason = shared.CancelReasonLiquidatedElsewhere
		return v, nil
	}
	m := h.get("/v1/liquidations/req-1", secretVenue1).JSON()
	if m["state"] != "cancelled" || m["cancelReason"] != "liquidated_elsewhere" {
		t.Fatalf("%v", m)
	}
}

func TestFR_API_01_FindByPosition(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/liquidations?positionId=pos-9", secretVenue1)
	if r.Status != 200 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	arg := h.f.last("FindByPosition").(struct {
		V shared.VenueID
		P shared.PositionID
	})
	if arg.V != "venue-1" || arg.P != "pos-9" {
		t.Fatalf("args %+v", arg)
	}
	rs, _ := r.JSON()["requests"].([]any)
	if len(rs) != 2 || rs[0].(map[string]any)["requestId"] != "req-1" {
		t.Fatalf("requests %v", r.JSON()["requests"])
	}
}

func TestFR_API_01_FindByPositionEmptyIsEmptyArrayNotNull(t *testing.T) {
	h := newHarness(t)
	h.f.byPosition = func(shared.VenueID, shared.PositionID) ([]app.RequestView, error) { return nil, nil }
	r := h.get("/v1/liquidations?positionId=pos-none", secretVenue1)
	if r.Status != 200 || !strings.Contains(strings.ReplaceAll(string(r.Body), " ", ""), `"requests":[]`) {
		t.Fatalf("status %d body %s", r.Status, r.Body)
	}
}

func TestFR_API_01_FindByPositionRequiresPositionID(t *testing.T) {
	h := newHarness(t)
	if r := h.get("/v1/liquidations", secretVenue1); r.Status != 400 {
		t.Fatalf("status %d", r.Status)
	}
}

func TestFR_API_01_PlaceBid(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/auctions/bids", secretProv2, "k1", `{"asset":`+assetJSON+`,"limitPrice":"199.5","quantity":"3"}`)
	if r.Status != 201 || r.JSON()["bidId"] != "bid-1" {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	c := h.f.last("PlaceBid").(app.PlaceBid)
	if c.ProviderID != "prov-2" || c.Asset != tsla || !c.LimitPrice.Equal(price("199.5")) || !c.Quantity.Equal(qty("3")) {
		t.Fatalf("command %+v", c)
	}
}

func TestFR_API_01_AuctionIndicative(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/auctions/indicative?symbol=TSLAx&chain=base&address=0xabc", secretProv1)
	if r.Status != 200 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	m := r.JSON()
	want := map[string]any{
		"auctionId": "auc-1", "state": "collecting", "hasIndicative": true,
		"referencePrice": "200.5", "indicativePrice": "198.25", "indicativeVolume": "7.5",
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v want %v", k, m[k], v)
		}
	}
	if m["publishedAt"] != "2026-03-06T12:00:00Z" || m["collectUntil"] != "2026-03-06T13:00:00Z" {
		t.Errorf("times %v %v", m["publishedAt"], m["collectUntil"])
	}
}

func TestFR_API_01_EscrowDepositWithdrawBalance(t *testing.T) {
	h := newHarness(t)
	if r := h.post("/v1/escrow/prov-1/deposits", secretProv1, "k1", `{"amount":"250.75"}`); r.Status != 204 {
		t.Fatalf("deposit %d %s", r.Status, r.Body)
	}
	d := h.f.last("Deposit").(app.Deposit)
	if d.ProviderID != "prov-1" || d.Amount.Micros().Cmp(bigInt("250750000")) != 0 {
		t.Fatalf("deposit %+v", d)
	}
	if r := h.post("/v1/escrow/prov-1/withdrawals", secretProv1, "k2", `{"amount":"10"}`); r.Status != 204 {
		t.Fatalf("withdraw %d %s", r.Status, r.Body)
	}
	w := h.f.last("Withdraw").(app.Withdraw)
	if w.ProviderID != "prov-1" || w.Amount.Micros().Cmp(bigInt("10000000")) != 0 {
		t.Fatalf("withdraw %+v", w)
	}
	r := h.get("/v1/escrow/prov-1/balance", secretProv1)
	if r.Status != 200 {
		t.Fatalf("balance %d %s", r.Status, r.Body)
	}
	m := r.JSON()
	if m["providerId"] != "prov-1" || m["total"] != "1000.5" || m["locked"] != "400" || m["free"] != "600.5" || m["accruedFees"] != "1.25" {
		t.Fatalf("balance %v", m)
	}
}

func TestFR_API_01_ReconciliationReport(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/reconciliation", secretProv1)
	if r.Status != 200 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
	m := r.JSON()
	if m["ranAt"] != "2026-03-06T12:00:00Z" || m["providersChecked"] != float64(2) {
		t.Fatalf("report %v", m)
	}
	br, _ := m["breaks"].([]any)
	if len(br) != 1 { // provider key sees its own break only (D-L10-02)
		t.Fatalf("breaks %v", m["breaks"])
	}
	b := br[0].(map[string]any)
	if b["providerId"] != "prov-1" || b["field"] != "total" || b["ledger"] != "10" || b["settlement"] != "9" || b["difference"] != "1" {
		t.Fatalf("break %v", b)
	}
}

func TestFR_API_01_ReconciliationNoBreaksIsEmptyArray(t *testing.T) {
	h := newHarness(t)
	h.f.reconcile = func() (app.ReconciliationReport, error) {
		return app.ReconciliationReport{RanAt: t0, ProvidersChecked: 1}, nil
	}
	r := h.get("/v1/reconciliation", secretProv1)
	if r.Status != 200 || !strings.Contains(strings.ReplaceAll(string(r.Body), " ", ""), `"breaks":[]`) {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
}

func TestFR_API_01_ReconciliationNegativeDifferenceIsDecimalString(t *testing.T) {
	h := newHarness(t)
	r := h.get("/v1/reconciliation", secretProv2)
	br := r.JSON()["breaks"].([]any)
	if len(br) != 1 || br[0].(map[string]any)["difference"] != "-1" {
		t.Fatalf("%v", r.JSON())
	}
}

func TestFR_API_01_Healthz(t *testing.T) {
	h := newHarness(t)
	if r := h.get("/healthz", ""); r.Status != 200 {
		t.Fatalf("healthz %d", r.Status)
	}
}

func TestFR_API_01_UnknownRouteAndMethod(t *testing.T) {
	h := newHarness(t)
	if r := h.get("/v1/nope", secretProv1); r.Status != 404 {
		t.Fatalf("unknown route %d", r.Status)
	}
	r := h.do(req{Method: "DELETE", Path: "/v1/commitments", Key: secretProv1})
	if r.Status != 405 {
		t.Fatalf("wrong method %d", r.Status)
	}
	if r.Header.Get("Allow") == "" {
		t.Fatal("405 must carry Allow")
	}
}

func TestFR_API_01_ErrorBodyShapeAndRequestID(t *testing.T) {
	h := newHarness(t)
	h.f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) { return "", shared.ErrMarketOpen }
	r := h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	if r.Status != 409 {
		t.Fatalf("status %d", r.Status)
	}
	e := r.JSON()["error"].(map[string]any)
	if e["code"] != "market_open" || e["message"] == "" {
		t.Fatalf("error %v", e)
	}
	if rid := r.Header.Get("X-Request-Id"); rid == "" || r.JSON()["requestId"] != rid {
		t.Fatalf("request id header %q body %v", rid, r.JSON()["requestId"])
	}
}

// FR-API-01 error mapping table.
func TestFR_API_01_ErrorMappingTable(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{shared.ErrMarketOpen, 409, "market_open"},
		{shared.ErrWindowBinding, 409, "window_binding"},
		{shared.ErrInsufficientEscrow, 422, "insufficient_escrow"},
		{shared.ErrNotFound, 404, "not_found"},
		{shared.ErrConflict, 409, "conflict"},
		{shared.ErrInvalidTransition, 409, "invalid_transition"},
		{shared.ErrStalePrice, 503, "stale_price"},
		{shared.ErrInvalidValue, 400, "invalid_request"},
		{fmt.Errorf("wrapped: %w", shared.ErrInsufficientEscrow), 422, "insufficient_escrow"},
		{fmt.Errorf("a: %w", fmt.Errorf("b: %w", shared.ErrNotFound)), 404, "not_found"},
		{errors.New("database exploded at 10.0.0.5"), 500, "internal"},
	}
	for _, c := range cases {
		s, code := apihttp.StatusFor(c.err)
		if s != c.status || code != c.code {
			t.Errorf("StatusFor(%v) = %d %q, want %d %q", c.err, s, code, c.status, c.code)
		}
	}
}

func TestFR_API_01_ErrorMappingThroughEveryEndpoint(t *testing.T) {
	type ep struct {
		name string
		set  func(*fake, error)
		do   func(*harness) resp
	}
	eps := []ep{
		{"register", func(f *fake, e error) {
			f.register = func(app.RegisterProvider) (shared.ProviderID, error) { return "", e }
		},
			func(h *harness) resp {
				return h.post("/v1/providers", secretProv1, "k", `{"displayName":"x","settlementAddress":"0xaa"}`)
			}},
		{"post", func(f *fake, e error) {
			f.post = func(app.PostCommitment) (shared.CommitmentID, error) { return "", e }
		},
			func(h *harness) resp { return h.post("/v1/commitments", secretProv1, "k", commitBody(nil)) }},
		{"cancelCommitment", func(f *fake, e error) { f.cancelCom = func(app.CancelCommitment) error { return e } },
			func(h *harness) resp {
				return h.post("/v1/commitments/c1/cancel", secretProv1, "k", `{"asset":`+assetJSON+`}`)
			}},
		{"curve", func(f *fake, e error) {
			f.curve = func(shared.AssetID, time.Time) (app.CapacityCurve, error) { return app.CapacityCurve{}, e }
		}, func(h *harness) resp {
			return h.get("/v1/capacity/curve?symbol=TSLAx&chain=base&address=0xabc", secretProv1)
		}},
		{"submit", func(f *fake, e error) {
			f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) { return "", e }
		},
			func(h *harness) resp { return h.post("/v1/liquidations", secretVenue1, "k", submitBody(nil)) }},
		{"cure", func(f *fake, e error) { f.cure = func(app.CureLiquidation) error { return e } },
			func(h *harness) resp { return h.post("/v1/liquidations/r1/cure", secretVenue1, "k", `{}`) }},
		{"cancel", func(f *fake, e error) { f.cancelLiq = func(app.CancelLiquidation) error { return e } },
			func(h *harness) resp {
				return h.post("/v1/liquidations/r1/cancel", secretVenue1, "k", `{"reason":"venue_cancelled"}`)
			}},
		{"status", func(f *fake, e error) {
			f.status = func(shared.RequestID) (app.RequestView, error) { return app.RequestView{}, e }
		}, func(h *harness) resp { return h.get("/v1/liquidations/r1", secretVenue1) }},
		{"bid", func(f *fake, e error) { f.bid = func(app.PlaceBid) (shared.BidID, error) { return "", e } },
			func(h *harness) resp {
				return h.post("/v1/auctions/bids", secretProv1, "k", `{"asset":`+assetJSON+`,"limitPrice":"1","quantity":"1"}`)
			}},
		{"indicative", func(f *fake, e error) {
			f.indicative = func(shared.AssetID) (app.IndicativeView, error) { return app.IndicativeView{}, e }
		}, func(h *harness) resp {
			return h.get("/v1/auctions/indicative?symbol=TSLAx&chain=base&address=0xabc", secretProv1)
		}},
		{"deposit", func(f *fake, e error) { f.deposit = func(app.Deposit) error { return e } },
			func(h *harness) resp { return h.post("/v1/escrow/prov-1/deposits", secretProv1, "k", `{"amount":"1"}`) }},
		{"withdraw", func(f *fake, e error) { f.withdraw = func(app.Withdraw) error { return e } },
			func(h *harness) resp {
				return h.post("/v1/escrow/prov-1/withdrawals", secretProv1, "k", `{"amount":"1"}`)
			}},
		{"balance", func(f *fake, e error) {
			f.balance = func(shared.ProviderID) (app.BalanceView, error) { return app.BalanceView{}, e }
		}, func(h *harness) resp { return h.get("/v1/escrow/prov-1/balance", secretProv1) }},
		{"reconcile", func(f *fake, e error) {
			f.reconcile = func() (app.ReconciliationReport, error) { return app.ReconciliationReport{}, e }
		}, func(h *harness) resp { return h.get("/v1/reconciliation", secretProv1) }},
	}
	for _, e := range eps {
		h := newHarness(t)
		e.set(h.f, fmt.Errorf("ctx: %w", shared.ErrStalePrice))
		r := e.do(h)
		if r.Status != 503 || r.errCode() != "stale_price" {
			t.Errorf("%s: status %d code %q body %s", e.name, r.Status, r.errCode(), r.Body)
		}
	}
}

func TestFR_API_01_InternalErrorDoesNotLeakDetail(t *testing.T) {
	h := newHarness(t)
	h.f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) {
		return "", errors.New("pq: password authentication failed for user admin at 10.1.2.3")
	}
	r := h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	if r.Status != 500 || r.errCode() != "internal" {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	if strings.Contains(string(r.Body), "10.1.2.3") || strings.Contains(string(r.Body), "password") {
		t.Fatalf("internal detail leaked: %s", r.Body)
	}
}

func TestFR_API_01_ServicePanicBecomes500(t *testing.T) {
	h := newHarness(t)
	h.f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) { panic("boom") }
	r := h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	if r.Status != 500 || r.errCode() != "internal" {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	// server still serves
	if r := h.get("/healthz", ""); r.Status != 200 {
		t.Fatal("server died after panic")
	}
}

func TestFR_API_01_DocsDescribeEveryRoute(t *testing.T) {
	b, err := os.ReadFile("../../../docs/api.md")
	if err != nil {
		t.Fatalf("docs/api.md missing: %v", err)
	}
	doc := string(b)
	for _, want := range []string{
		"openapi: 3", "/v1/providers", "/v1/commitments", "/v1/commitments/{id}/cancel", "/v1/capacity/curve",
		"/v1/liquidations", "/v1/liquidations/{id}", "/v1/liquidations/{id}/cure", "/v1/liquidations/{id}/cancel",
		"/v1/auctions/bids", "/v1/auctions/indicative", "/v1/escrow/{providerId}/deposits",
		"/v1/escrow/{providerId}/withdrawals", "/v1/escrow/{providerId}/balance", "/v1/reconciliation",
		"Idempotency-Key", "X-API-Key", "409", "422", "503",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/api.md does not mention %q", want)
		}
	}
}

var _ = nethttp.StatusOK
