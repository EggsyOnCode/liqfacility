package http_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

type mutating struct {
	name, path, body, svc string
	key                   string
}

func mutatingEndpoints() []mutating {
	return []mutating{
		{"register", "/v1/providers", `{"displayName":"x","settlementAddress":"0xaa"}`, "RegisterProvider", secretProv1},
		{"post", "/v1/commitments", commitBody(nil), "PostCommitment", secretProv1},
		{"cancelCommitment", "/v1/commitments/c1/cancel", `{"asset":` + assetJSON + `}`, "CancelCommitment", secretProv1},
		{"submit", "/v1/liquidations", submitBody(nil), "Submit", secretVenue1},
		{"cure", "/v1/liquidations/r1/cure", `{}`, "Cure", secretVenue1},
		{"cancel", "/v1/liquidations/r1/cancel", `{"reason":"venue_cancelled"}`, "CancelLiq", secretVenue1},
		{"bid", "/v1/auctions/bids", `{"asset":` + assetJSON + `,"limitPrice":"1","quantity":"1"}`, "PlaceBid", secretProv1},
		{"deposit", "/v1/escrow/prov-1/deposits", `{"amount":"5"}`, "Deposit", secretProv1},
		{"withdraw", "/v1/escrow/prov-1/withdrawals", `{"amount":"5"}`, "Withdraw", secretProv1},
	}
}

func TestFR_API_03_EveryMutatingEndpointRequiresIdempotencyKey(t *testing.T) {
	for _, e := range mutatingEndpoints() {
		h := newHarness(t)
		r := h.post(e.path, e.key, "", e.body)
		if r.Status != 400 || r.errCode() != "idempotency_key_required" {
			t.Errorf("%s: status %d code %q", e.name, r.Status, r.errCode())
		}
		if h.f.total() != 0 {
			t.Errorf("%s: service called without key", e.name)
		}
	}
}

func TestFR_API_03_MalformedIdempotencyKeyRejected(t *testing.T) {
	long := strings.Repeat("k", 129)
	for _, k := range []string{long, "has space", "new\nline", "tab\t", "ünïcode", "a,b"} {
		h := newHarness(t)
		r := h.do(req{Method: "POST", Path: "/v1/commitments", Key: secretProv1, Body: commitBody(nil), Header: map[string]string{"Idempotency-Key": k}})
		if r.Status != 400 {
			t.Errorf("key %q: status %d", k, r.Status)
		}
		if h.f.total() != 0 {
			t.Errorf("key %q: service called", k)
		}
	}
}

func TestFR_API_03_MaxLengthKeyAccepted(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments", secretProv1, strings.Repeat("k", 128), commitBody(nil))
	if r.Status != 201 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
}

func TestFR_API_03_SameKeySameBodyReturnsOriginalWithoutSideEffects(t *testing.T) {
	for _, e := range mutatingEndpoints() {
		h := newHarness(t)
		first := h.post(e.path, e.key, "key-1", e.body)
		if first.Status/100 != 2 {
			t.Fatalf("%s: first %d %s", e.name, first.Status, first.Body)
		}
		second := h.post(e.path, e.key, "key-1", e.body)
		if second.Status != first.Status || string(second.Body) != string(first.Body) {
			t.Errorf("%s: replay differs: %d %q vs %d %q", e.name, second.Status, second.Body, first.Status, first.Body)
		}
		if n := h.f.count(e.svc); n != 1 {
			t.Errorf("%s: service called %d times, want 1 (no new side effects)", e.name, n)
		}
	}
}

func TestFR_API_03_ReplayReturnsOriginalIDEvenIfServiceWouldNowAnswerDifferently(t *testing.T) {
	h := newHarness(t)
	n := 0
	h.f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) {
		n++
		return shared.RequestID(fmt.Sprintf("req-%d", n)), nil
	}
	a := h.post("/v1/liquidations", secretVenue1, "k", submitBody(nil))
	b := h.post("/v1/liquidations", secretVenue1, "k", submitBody(nil))
	if a.JSON()["requestId"] != "req-1" || b.JSON()["requestId"] != "req-1" {
		t.Fatalf("%s / %s", a.Body, b.Body)
	}
	c := h.post("/v1/liquidations", secretVenue1, "k2", submitBody(nil))
	if c.JSON()["requestId"] != "req-2" {
		t.Fatalf("new key must run again: %s", c.Body)
	}
}

func TestFR_API_03_SameKeyDifferentBodyIs422(t *testing.T) {
	for _, e := range mutatingEndpoints() {
		h := newHarness(t)
		if r := h.post(e.path, e.key, "key-1", e.body); r.Status/100 != 2 {
			t.Fatalf("%s: first %d %s", e.name, r.Status, r.Body)
		}
		other := strings.Replace(e.body, "5", "6", 1)
		if other == e.body {
			other = e.body[:len(e.body)-1] + `,"x":1}`
			if e.body == `{}` {
				other = `{"x":1}`
			}
		}
		switch e.name {
		case "cancelCommitment":
			other = `{"asset":{"symbol":"OTHER","chain":"base","address":"0xabc"}}`
		case "cancel":
			other = `{"reason":"liquidated_elsewhere"}`
		case "cure":
			other = `{"x":1}`
		case "post":
			other = commitBody(map[string]string{"quantity": `"1"`})
		case "submit":
			other = submitBody(map[string]string{"quantity": `"1"`})
		case "bid":
			other = `{"asset":` + assetJSON + `,"limitPrice":"2","quantity":"1"}`
		case "register":
			other = `{"displayName":"y","settlementAddress":"0xaa"}`
		}
		r := h.post(e.path, e.key, "key-1", other)
		if r.Status != 422 || r.errCode() != "idempotency_key_reuse" {
			t.Errorf("%s: status %d code %q body %s", e.name, r.Status, r.errCode(), r.Body)
		}
		if n := h.f.count(e.svc); n != 1 {
			t.Errorf("%s: service called %d times", e.name, n)
		}
	}
}

func TestFR_API_03_BodyComparisonIsOnSemanticsNotWhitespaceOrKeyOrder(t *testing.T) {
	h := newHarness(t)
	a := `{"displayName":"x","settlementAddress":"0xaa"}`
	b := "{ \"settlementAddress\" : \"0xaa\",\n \"displayName\" : \"x\" }"
	r1 := h.post("/v1/providers", secretProv1, "k", a)
	r2 := h.post("/v1/providers", secretProv1, "k", b)
	if r1.Status != 201 || r2.Status != 201 || h.f.count("RegisterProvider") != 1 {
		t.Fatalf("%d %d calls=%d body2=%s", r1.Status, r2.Status, h.f.count("RegisterProvider"), r2.Body)
	}
}

func TestFR_API_03_KeyIsScopedByEndpoint(t *testing.T) {
	h := newHarness(t)
	if r := h.post("/v1/liquidations/r1/cure", secretVenue1, "same", `{}`); r.Status != 204 {
		t.Fatalf("%d", r.Status)
	}
	// same key on a different endpoint is a new operation, not a 422 and not a replay.
	r := h.post("/v1/liquidations/r1/cancel", secretVenue1, "same", `{"reason":"venue_cancelled"}`)
	if r.Status != 204 || h.f.count("CancelLiq") != 1 {
		t.Fatalf("status %d cancel calls %d", r.Status, h.f.count("CancelLiq"))
	}
	// and a different path parameter is a different operation too.
	if r := h.post("/v1/liquidations/r2/cure", secretVenue1, "same", `{}`); r.Status != 204 || h.f.count("Cure") != 2 {
		t.Fatalf("status %d cure calls %d", r.Status, h.f.count("Cure"))
	}
}

func TestFR_API_03_KeyIsScopedByCaller(t *testing.T) {
	h := newHarness(t)
	a := h.post("/v1/liquidations", secretVenue1, "shared-key", submitBody(nil))
	b := h.post("/v1/liquidations", secretVenue2, "shared-key", submitBody(nil))
	if a.Status != 201 || b.Status != 201 {
		t.Fatalf("%d %d", a.Status, b.Status)
	}
	if h.f.count("Submit") != 2 {
		t.Fatalf("another venue's key must not replay: calls=%d", h.f.count("Submit"))
	}
}

func TestFR_API_03_CommandIdempotencyKeyIsNamespacedByPrincipal(t *testing.T) {
	h := newHarness(t)
	h.post("/v1/liquidations", secretVenue1, "abc", submitBody(nil))
	h.post("/v1/liquidations", secretVenue2, "abc", submitBody(nil))
	h.mu()
	c := h.f.calls
	h.unmu()
	k1 := c[0].Arg.(app.SubmitLiquidation).IdempotencyKey
	k2 := c[1].Arg.(app.SubmitLiquidation).IdempotencyKey
	if k1 == k2 {
		t.Fatalf("both venues passed %q to the service (cross-tenant replay, NFR-07)", k1)
	}
	if !strings.Contains(k1, "venue-1") || !strings.Contains(k1, "abc") || !strings.Contains(k2, "venue-2") {
		t.Fatalf("keys %q %q must embed principal and header value", k1, k2)
	}
}

func TestFR_API_03_ConcurrentSameKeyRunsServiceOnce(t *testing.T) {
	h := newHarness(t)
	h.f.postBlocker = make(chan struct{})
	const n = 12
	var wg sync.WaitGroup
	out := make([]resp, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = h.post("/v1/commitments", secretProv1, "dup", commitBody(nil))
		}()
	}
	deadline := time.Now().Add(2 * time.Second)
	for h.f.count("PostCommitment") == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond) // let the duplicates arrive and wait
	close(h.f.postBlocker)
	wg.Wait()
	if c := h.f.count("PostCommitment"); c != 1 {
		t.Fatalf("service called %d times for one key", c)
	}
	for i, r := range out {
		if r.Status != 201 || string(r.Body) != string(out[0].Body) {
			t.Errorf("response %d: %d %s", i, r.Status, r.Body)
		}
	}
}

func TestFR_API_03_FailedResponsesAreNotCached(t *testing.T) {
	h := newHarness(t)
	calls := 0
	h.f.deposit = func(app.Deposit) error {
		calls++
		if calls == 1 {
			return shared.ErrConflict
		}
		return nil
	}
	if r := h.post("/v1/escrow/prov-1/deposits", secretProv1, "k", `{"amount":"5"}`); r.Status != 409 {
		t.Fatalf("first %d", r.Status)
	}
	// A retry with the same key reaches the service again (it owns NFR-05) and can succeed.
	if r := h.post("/v1/escrow/prov-1/deposits", secretProv1, "k", `{"amount":"5"}`); r.Status != 204 {
		t.Fatalf("retry %d %s", r.Status, r.Body)
	}
	if h.f.count("Deposit") != 2 {
		t.Fatalf("calls %d", h.f.count("Deposit"))
	}
}

func TestFR_API_03_ValidationFailureDoesNotBurnTheKey(t *testing.T) {
	h := newHarness(t)
	if r := h.post("/v1/commitments", secretProv1, "k", commitBody(map[string]string{"quantity": `"-1"`})); r.Status != 400 {
		t.Fatalf("%d", r.Status)
	}
	if r := h.post("/v1/commitments", secretProv1, "k", commitBody(nil)); r.Status != 201 {
		t.Fatalf("corrected request with same key: %d %s", r.Status, r.Body)
	}
}

func TestFR_API_03_ReadsDoNotNeedKey(t *testing.T) {
	h := newHarness(t)
	for _, p := range []string{
		"/v1/capacity/curve?symbol=TSLAx&chain=base&address=0xabc", "/v1/liquidations/r1",
		"/v1/escrow/prov-1/balance", "/v1/auctions/indicative?symbol=TSLAx&chain=base&address=0xabc",
	} {
		if r := h.get(p, secretProv1); r.Status == 400 {
			t.Errorf("%s asked for an idempotency key", p)
		}
	}
}

func TestFR_API_03_AuthChecksPrecedeIdempotency(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments", "", "", commitBody(nil))
	if r.Status != 401 {
		t.Fatalf("unauthenticated without idempotency key must be 401, got %d", r.Status)
	}
}
