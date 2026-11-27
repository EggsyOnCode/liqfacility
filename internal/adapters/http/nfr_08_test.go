package http_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestNFR_08_RejectsMalformedJSONAndShape(t *testing.T) {
	h := newHarness(t)
	for i, body := range []string{
		`{`, `[]`, `"str"`, `null`, `12`, `{"displayName":"x","settlementAddress":"0xaa"} trailing`,
		`{"displayName":"x","settlementAddress":"0xaa"}{"a":1}`, `{"displayName":1,"settlementAddress":"0xaa"}`,
		`{"displayName":"x","settlementAddress":"0xaa","extra":true}`,      // unknown fields rejected
		`{"displayName":"x","displayName":"y","settlementAddress":"0xaa"}`, // duplicate keys rejected
	} {
		r := h.post("/v1/providers", secretProv1, fmt.Sprintf("k%d", i), body)
		if r.Status != 400 || r.errCode() != "invalid_request" {
			t.Errorf("%q: status %d code %q", body, r.Status, r.errCode())
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called with invalid input")
	}
}

func TestNFR_08_BodySizeLimit(t *testing.T) {
	h := newHarness(t)
	big := `{"displayName":"` + strings.Repeat("a", 70000) + `","settlementAddress":"0xaa"}`
	r := h.post("/v1/providers", secretProv1, "k", big)
	if r.Status != 413 || r.errCode() != "payload_too_large" {
		t.Fatalf("status %d code %q", r.Status, r.errCode())
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_CustomBodyLimitHonoured(t *testing.T) {
	h := newHarness(t, func(o *optionsT) { o.MaxBodyBytes = 64 })
	r := h.post("/v1/providers", secretProv1, "k", `{"displayName":"`+strings.Repeat("a", 100)+`","settlementAddress":"0xaa"}`)
	if r.Status != 413 {
		t.Fatalf("status %d", r.Status)
	}
	if r := h.post("/v1/providers", secretProv1, "k2", `{"displayName":"a","settlementAddress":"0xaa"}`); r.Status != 201 {
		t.Fatalf("small body %d %s", r.Status, r.Body)
	}
}

func TestNFR_08_FieldLengthLimits(t *testing.T) {
	h := newHarness(t)
	long := strings.Repeat("a", 300)
	for i, c := range []struct{ path, key, body string }{
		{"/v1/providers", secretProv1, `{"displayName":"` + long + `","settlementAddress":"0xaa"}`},
		{"/v1/providers", secretProv1, `{"displayName":"x","settlementAddress":"` + long + `"}`},
		{"/v1/liquidations", secretVenue1, submitBody(map[string]string{"positionId": `"` + long + `"`})},
		{"/v1/commitments", secretProv1, commitBody(map[string]string{"asset": `{"symbol":"` + long + `","chain":"base","address":"0xabc"}`})},
	} {
		r := h.post(c.path, c.key, fmt.Sprintf("k%d", i), c.body)
		if r.Status != 400 {
			t.Errorf("case %d: status %d", i, r.Status)
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_ControlCharactersInStringsRejected(t *testing.T) {
	h := newHarness(t)
	for i, name := range []string{`"a\u0000b"`, `"a\nb"`, "\"a\u202eb\"", `"a\u202eb"`} {
		r := h.post("/v1/providers", secretProv1, fmt.Sprintf("k%d", i), `{"displayName":`+name+`,"settlementAddress":"0xaa"}`)
		if r.Status != 400 {
			t.Errorf("%s: status %d", name, r.Status)
		}
	}
}

func TestNFR_08_ContentType(t *testing.T) {
	h := newHarness(t)
	r := h.do(req{Method: "POST", Path: "/v1/providers", Key: secretProv1, IdemKey: "k", Body: `{"displayName":"x","settlementAddress":"0xaa"}`, NoCT: true})
	if r.Status != 415 {
		t.Fatalf("no content type: %d", r.Status)
	}
	r = h.do(req{Method: "POST", Path: "/v1/providers", Key: secretProv1, IdemKey: "k", Body: `x=1`, Header: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
	if r.Status != 415 {
		t.Fatalf("form: %d", r.Status)
	}
	r = h.do(req{Method: "POST", Path: "/v1/providers", Key: secretProv1, IdemKey: "k2", Body: `{"displayName":"x","settlementAddress":"0xaa"}`, Header: map[string]string{"Content-Type": "application/json; charset=utf-8"}})
	if r.Status != 201 {
		t.Fatalf("json with charset: %d %s", r.Status, r.Body)
	}
}

// Quantities, prices and money are decimal strings; JSON numbers are never accepted (NFR-03).
func TestNFR_08_DecimalsMustBeStringsNotNumbers(t *testing.T) {
	h := newHarness(t)
	for i, m := range []map[string]string{
		{"quantity": `100.5`}, {"quantity": `100`}, {"quantity": `1e2`},
	} {
		if r := h.post("/v1/commitments", secretProv1, fmt.Sprintf("c%d", i), commitBody(m)); r.Status != 400 {
			t.Errorf("commitment quantity %v: %d", m, r.Status)
		}
	}
	if r := h.post("/v1/auctions/bids", secretProv1, "b", `{"asset":`+assetJSON+`,"limitPrice":199.5,"quantity":"1"}`); r.Status != 400 {
		t.Errorf("bid float price: %d", r.Status)
	}
	if r := h.post("/v1/escrow/prov-1/deposits", secretProv1, "d", `{"amount":5}`); r.Status != 400 {
		t.Errorf("deposit number: %d", r.Status)
	}
	if r := h.post("/v1/liquidations", secretVenue1, "s", submitBody(map[string]string{"estimatedShortfall": `1.5`})); r.Status != 400 {
		t.Errorf("shortfall number: %d", r.Status)
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_MalformedDecimalStrings(t *testing.T) {
	h := newHarness(t)
	bad := []string{
		`""`, `"abc"`, `"-1"`, `"1e3"`, `"1,5"`, `" 1"`, `"1 "`, `"+1"`, `".5"`, `"5."`, `"0x10"`, `"NaN"`, `"Infinity"`,
		`"1.1234567890123456789"`,            // more than 18 decimals
		`"` + strings.Repeat("9", 400) + `"`, // unbounded digit string
	}
	for i, q := range bad {
		r := h.post("/v1/commitments", secretProv1, fmt.Sprintf("k%d", i), commitBody(map[string]string{"quantity": q}))
		if r.Status != 400 {
			t.Errorf("quantity %.40s: status %d", q, r.Status)
		}
	}
	for i, q := range []string{`"1.1234567"`, `"-5"`, `"abc"`, `""`} { // price has 6 decimals
		r := h.post("/v1/auctions/bids", secretProv1, fmt.Sprintf("b%d", i), `{"asset":`+assetJSON+`,"limitPrice":`+q+`,"quantity":"1"}`)
		if r.Status != 400 {
			t.Errorf("price %s: status %d", q, r.Status)
		}
	}
	for i, q := range []string{`"1.1234567"`, `"0"`, `"-5"`, `"x"`} { // money has 6 decimals; amount must be positive
		r := h.post("/v1/escrow/prov-1/deposits", secretProv1, fmt.Sprintf("d%d", i), `{"amount":`+q+`}`)
		if r.Status != 400 {
			t.Errorf("amount %s: status %d", q, r.Status)
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_QuantityMustBePositiveOnCommitmentBidAndSubmit(t *testing.T) {
	h := newHarness(t)
	if r := h.post("/v1/commitments", secretProv1, "a", commitBody(map[string]string{"quantity": `"0"`})); r.Status != 400 {
		t.Errorf("commitment zero qty: %d", r.Status)
	}
	if r := h.post("/v1/liquidations", secretVenue1, "b", submitBody(map[string]string{"quantity": `"0"`})); r.Status != 400 {
		t.Errorf("submit zero qty: %d", r.Status)
	}
	if r := h.post("/v1/auctions/bids", secretProv1, "c", `{"asset":`+assetJSON+`,"limitPrice":"1","quantity":"0"}`); r.Status != 400 {
		t.Errorf("bid zero qty: %d", r.Status)
	}
	if r := h.post("/v1/auctions/bids", secretProv1, "d", `{"asset":`+assetJSON+`,"limitPrice":"0","quantity":"1"}`); r.Status != 400 {
		t.Errorf("bid zero price: %d", r.Status)
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_BasisPointsMustBeIntegersInRange(t *testing.T) {
	h := newHarness(t)
	for i, m := range []map[string]string{
		{"discountBp": `10001`}, {"discountBp": `-1`}, {"discountBp": `2.5`}, {"discountBp": `"250"`},
		{"discountBp": `1e2`}, {"discountBp": `99999999999999999999999`}, {"feeBp": `10001`}, {"feeBp": `-3`}, {"feeBp": `0.5`},
		{"discountBp": `null`},
	} {
		if r := h.post("/v1/commitments", secretProv1, fmt.Sprintf("k%d", i), commitBody(m)); r.Status != 400 {
			t.Errorf("%v: status %d", m, r.Status)
		}
	}
	// the health factor is a BasisPoints: above 10 000 is rejected at the boundary (D-27).
	if r := h.post("/v1/liquidations", secretVenue1, "h1", submitBody(map[string]string{"healthFactorBp": `10001`})); r.Status != 400 {
		t.Errorf("hf 10001: %d", r.Status)
	}
	if r := h.post("/v1/liquidations", secretVenue1, "h2", submitBody(map[string]string{"maxDiscountBp": `-1`})); r.Status != 400 {
		t.Errorf("maxDiscount -1: %d", r.Status)
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_HealthFactorOfExactlyOneReachesServiceWhichOwnsTheSanityCheck(t *testing.T) {
	// D-27: 10 000 fails the submission sanity check in the use case, not in the adapter.
	h := newHarness(t)
	if r := h.post("/v1/liquidations", secretVenue1, "h", submitBody(map[string]string{"healthFactorBp": `10000`})); r.Status != 201 {
		t.Fatalf("status %d %s", r.Status, r.Body)
	}
}

func TestNFR_08_TimestampsMustBeRFC3339WithZone(t *testing.T) {
	h := newHarness(t)
	for i, ts := range []string{
		`"2026-03-07"`, `"2026-03-07T14:30:00"`, `"yesterday"`, `1772893800`, `""`, `"2026-13-07T14:30:00Z"`,
		`"2026-03-07 14:30:00Z"`, `null`,
	} {
		if r := h.post("/v1/commitments", secretProv1, fmt.Sprintf("a%d", i), commitBody(map[string]string{"windowStart": ts})); r.Status != 400 {
			t.Errorf("windowStart %s: %d", ts, r.Status)
		}
		if r := h.post("/v1/liquidations", secretVenue1, fmt.Sprintf("b%d", i), submitBody(map[string]string{"eligibleAt": ts})); r.Status != 400 {
			t.Errorf("eligibleAt %s: %d", ts, r.Status)
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_WindowValidatedAtBoundary(t *testing.T) {
	h := newHarness(t) // MaxWindow is 72h
	cases := map[string]map[string]string{
		"end before start": {"windowStart": `"2026-03-09T14:30:00Z"`, "windowEnd": `"2026-03-07T14:30:00Z"`},
		"empty window":     {"windowStart": `"2026-03-09T14:30:00Z"`, "windowEnd": `"2026-03-09T14:30:00Z"`},
		"too long":         {"windowStart": `"2026-03-07T14:30:00Z"`, "windowEnd": `"2026-03-12T14:30:00Z"`},
	}
	i := 0
	for name, m := range cases {
		i++
		r := h.post("/v1/commitments", secretProv1, fmt.Sprintf("w%d", i), commitBody(m))
		if r.Status != 400 || r.errCode() != "invalid_request" {
			t.Errorf("%s: %d %q", name, r.Status, r.errCode())
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_AssetPartsRequiredAndNoSurprises(t *testing.T) {
	h := newHarness(t)
	for i, a := range []string{
		`{"symbol":"TSLAx","chain":"base"}`, `{"symbol":"","chain":"base","address":"0xabc"}`, `"TSLAx@base:0xabc"`,
		`{"symbol":"TSLAx","chain":"base","address":"0xabc","extra":1}`, `null`, `{}`,
	} {
		if r := h.post("/v1/commitments", secretProv1, fmt.Sprintf("a%d", i), commitBody(map[string]string{"asset": a})); r.Status != 400 {
			t.Errorf("asset %s: %d", a, r.Status)
		}
	}
	if h.f.total() != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_PathParametersValidated(t *testing.T) {
	h := newHarness(t)
	long := strings.Repeat("x", 300)
	for _, p := range []string{"/v1/liquidations/" + long, "/v1/liquidations/%00", "/v1/liquidations/a%0Ab", "/v1/liquidations/%20"} {
		if r := h.get(p, secretVenue1); r.Status != 400 && r.Status != 404 {
			t.Errorf("%s: %d", p, r.Status)
		}
	}
	if h.f.count("Status") != 0 {
		t.Fatal("service called with an invalid id")
	}
}

func TestNFR_08_QueryParametersBoundedAndUnknownRejected(t *testing.T) {
	h := newHarness(t)
	long := strings.Repeat("a", 300)
	for _, q := range []string{
		"symbol=" + long + "&chain=base&address=0xabc",
		"symbol=TSLAx&chain=base&address=0xabc&surprise=1",
		"symbol=TSLAx&symbol=OTHER&chain=base&address=0xabc",
	} {
		if r := h.get("/v1/capacity/curve?"+q, secretProv1); r.Status != 400 {
			t.Errorf("%.60s: %d", q, r.Status)
		}
	}
	if h.f.count("CapacityCurve") != 0 {
		t.Fatal("service called")
	}
}

func TestNFR_08_HugeHeaderIsRejected(t *testing.T) {
	h := newHarness(t)
	r := h.do(req{Method: "GET", Path: "/healthz", Header: map[string]string{"X-Request-Id": strings.Repeat("a", 5000)}})
	// an oversized or odd request id is replaced, never echoed.
	if got := r.Header.Get("X-Request-Id"); len(got) > 64 {
		t.Fatalf("echoed %d bytes", len(got))
	}
}

func TestNFR_08_ValidationErrorNeverEchoesInputBack(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/commitments", secretProv1, "k", commitBody(map[string]string{"quantity": `"<script>alert(1)</script>"`}))
	if r.Status != 400 || strings.Contains(string(r.Body), "<script>") {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
}

func TestNFR_08_ResponsesHaveNoFloatsInMoneyFields(t *testing.T) {
	h := newHarness(t)
	for _, p := range []struct{ path, key string }{
		{"/v1/capacity/curve?symbol=TSLAx&chain=base&address=0xabc", secretProv1},
		{"/v1/escrow/prov-1/balance", secretProv1},
		{"/v1/auctions/indicative?symbol=TSLAx&chain=base&address=0xabc", secretProv1},
		{"/v1/liquidations/req-1", secretVenue1},
		{"/v1/reconciliation", secretProv1},
	} {
		r := h.get(p.path, p.key)
		if r.Status != 200 {
			t.Fatalf("%s: %d", p.path, r.Status)
		}
		walkNoFloat(t, p.path, r.JSON())
	}
}

// walkNoFloat fails when a JSON number with a fraction appears; integers are
// allowed only for bp fields, sequence and counts.
func walkNoFloat(t *testing.T, path string, v any) {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if f, ok := e.(float64); ok {
				if f != float64(int64(f)) {
					t.Errorf("%s: %s is a fractional JSON number", path, k)
				}
				if !(strings.HasSuffix(k, "Bp") || k == "sequence" || k == "providersChecked") {
					t.Errorf("%s: %s is a JSON number, want a decimal string", path, k)
				}
				continue
			}
			walkNoFloat(t, path, e)
		}
	case []any:
		for _, e := range x {
			walkNoFloat(t, path, e)
		}
	}
}
