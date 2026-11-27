package http_test

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func logLines(t *testing.T, h *harness) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(h.logs.String()))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", sc.Text())
		}
		out = append(out, m)
	}
	return out
}

func TestNFR_10_EveryLogLineIsJSONWithRequestIDAndAggregateID(t *testing.T) {
	h := newHarness(t)
	h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	h.post("/v1/liquidations/req-5/cure", secretVenue1, "k2", `{}`)
	h.get("/v1/liquidations/req-1", secretVenue1)
	h.get("/v1/escrow/prov-1/balance", "bad-key")
	h.post("/v1/commitments", secretProv1, "k3", commitBody(map[string]string{"quantity": `"x"`}))
	lines := logLines(t, h)
	if len(lines) < 5 {
		t.Fatalf("only %d log lines for 5 requests", len(lines))
	}
	for _, l := range lines {
		for _, k := range []string{"time", "level", "msg", "request_id", "aggregate_id"} {
			if _, ok := l[k]; !ok {
				t.Errorf("line lacks %q: %v", k, l)
			}
		}
		if rid, _ := l["request_id"].(string); rid == "" {
			t.Errorf("empty request_id: %v", l)
		}
	}
}

func TestNFR_10_AggregateIDPerUseCase(t *testing.T) {
	h := newHarness(t)
	rSubmit := h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	rCure := h.post("/v1/liquidations/req-5/cure", secretVenue1, "k2", `{}`)
	rCommit := h.post("/v1/commitments", secretProv1, "k3", commitBody(nil))
	rBal := h.get("/v1/escrow/prov-1/balance", secretProv1)
	rBid := h.post("/v1/auctions/bids", secretProv1, "k4", `{"asset":`+assetJSON+`,"limitPrice":"1","quantity":"1"}`)
	want := map[string]string{
		rSubmit.Header.Get("X-Request-Id"): "req-1",
		rCure.Header.Get("X-Request-Id"):   "req-5",
		rCommit.Header.Get("X-Request-Id"): "com-1",
		rBal.Header.Get("X-Request-Id"):    "prov-1",
		rBid.Header.Get("X-Request-Id"):    "bid-1",
	}
	seen := map[string]bool{}
	for _, l := range logLines(t, h) {
		rid, _ := l["request_id"].(string)
		if agg, ok := want[rid]; ok && l["aggregate_id"] == agg {
			seen[rid] = true
		} else if ok && l["aggregate_id"] != "" && l["aggregate_id"] != agg {
			t.Errorf("request %s logged aggregate %v, want %s", rid, l["aggregate_id"], agg)
		}
	}
	for rid, agg := range want {
		if !seen[rid] {
			t.Errorf("no log line carries request %s with aggregate %s", rid, agg)
		}
	}
}

func TestNFR_10_RequestIDGeneratedUniqueAndEchoed(t *testing.T) {
	h := newHarness(t)
	a := h.get("/healthz", "").Header.Get("X-Request-Id")
	b := h.get("/healthz", "").Header.Get("X-Request-Id")
	if a == "" || a == b {
		t.Fatalf("ids %q %q", a, b)
	}
	r := h.do(req{Method: "GET", Path: "/healthz", Header: map[string]string{"X-Request-Id": "client-req-42"}})
	if r.Header.Get("X-Request-Id") != "client-req-42" {
		t.Fatalf("well-formed client id must be honoured, got %q", r.Header.Get("X-Request-Id"))
	}
	r = h.do(req{Method: "GET", Path: "/healthz", Header: map[string]string{"X-Request-Id": "bad id\twith junk"}})
	if got := r.Header.Get("X-Request-Id"); got == "" || strings.ContainsAny(got, " \t") {
		t.Fatalf("malformed client id must be replaced, got %q", got)
	}
}

func TestNFR_10_LogLineCarriesMethodRouteStatusDuration(t *testing.T) {
	h := newHarness(t)
	h.get("/v1/liquidations/req-1", secretVenue1)
	var found bool
	for _, l := range logLines(t, h) {
		if l["route"] == "/v1/liquidations/{id}" && l["method"] == "GET" && l["status"] == float64(200) {
			if _, ok := l["duration_ms"]; !ok {
				t.Errorf("no duration_ms: %v", l)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("no access line: %s", h.logs.String())
	}
}

func TestNFR_10_ErrorsLoggedAtWarnOrErrorWithCode(t *testing.T) {
	h := newHarness(t)
	h.f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) { return "", shared.ErrMarketOpen }
	h.post("/v1/liquidations", secretVenue1, "k1", submitBody(nil))
	h.f.submit = func(app.SubmitLiquidation) (shared.RequestID, error) { return "", io.ErrUnexpectedEOF }
	h.post("/v1/liquidations", secretVenue1, "k2", submitBody(nil))
	var sawDomain, sawInternal bool
	for _, l := range logLines(t, h) {
		switch l["error_code"] {
		case "market_open":
			sawDomain = l["level"] == "WARN" || l["level"] == "INFO"
		case "internal":
			sawInternal = l["level"] == "ERROR"
		}
	}
	if !sawDomain || !sawInternal {
		t.Fatalf("domain=%v internal=%v\n%s", sawDomain, sawInternal, h.logs.String())
	}
}

func TestNFR_10_PanicIsLoggedWithRequestID(t *testing.T) {
	h := newHarness(t)
	h.f.cure = func(app.CureLiquidation) error { panic("kaboom") }
	r := h.post("/v1/liquidations/r1/cure", secretVenue1, "k", `{}`)
	rid := r.Header.Get("X-Request-Id")
	if r.Status != 500 || rid == "" {
		t.Fatalf("%d %q", r.Status, rid)
	}
	var found bool
	for _, l := range logLines(t, h) {
		if l["request_id"] == rid && l["level"] == "ERROR" {
			found = true
		}
	}
	if !found {
		t.Fatalf("panic not logged: %s", h.logs.String())
	}
}

func scrape(t *testing.T, h *harness) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.metrics.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if rec.Code != 200 {
		t.Fatalf("metrics status %d", rec.Code)
	}
	return rec.Body.String()
}

func TestNFR_10_MetricsExposeRequiredSeries(t *testing.T) {
	h := newHarness(t)
	m := h.metrics
	m.SetQueueDepth(tsla, 4)
	m.SetAvailableCapacity(tsla, qty("15.5"))
	m.AddFills(tsla, 3)
	m.AddFills(tsla, 2)
	m.AddAuctionVolume(tsla, qty("7.25"))
	m.AddReservationExpiries(tsla, 1)
	out := scrape(t, h)
	lbl := `{asset="TSLAx@base:0xabc"}`
	for _, want := range []string{
		"liq_queue_depth" + lbl + " 4",
		"liq_available_capacity" + lbl + " 15.5",
		"liq_fills_total" + lbl + " 5",
		"liq_auction_volume" + lbl + " 7.25",
		"liq_reservation_expiries_total" + lbl + " 1",
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, typ := range []string{
		"# TYPE liq_queue_depth gauge", "# TYPE liq_available_capacity gauge", "# TYPE liq_fills_total counter",
		"# TYPE liq_auction_volume counter", "# TYPE liq_reservation_expiries_total counter",
		"# TYPE liq_http_request_duration_seconds histogram",
	} {
		if !strings.Contains(out, typ) {
			t.Errorf("missing %q", typ)
		}
	}
}

func TestNFR_10_MetricsGaugeOverwritesCounterAccumulates(t *testing.T) {
	h := newHarness(t)
	h.metrics.SetQueueDepth(tsla, 9)
	h.metrics.SetQueueDepth(tsla, 2)
	h.metrics.AddFills(tsla, 1)
	h.metrics.AddFills(tsla, 1)
	out := scrape(t, h)
	if !strings.Contains(out, `liq_queue_depth{asset="TSLAx@base:0xabc"} 2`+"\n") || !strings.Contains(out, `liq_fills_total{asset="TSLAx@base:0xabc"} 2`+"\n") {
		t.Fatal(out)
	}
}

func TestNFR_10_MetricsRegistriesAreIndependent(t *testing.T) {
	a, b := newHarness(t), newHarness(t)
	a.metrics.AddFills(tsla, 1)
	if strings.Contains(scrape(t, b), "liq_fills_total{") {
		t.Fatal("instances share a registry")
	}
}

func TestNFR_10_HTTPLatencyHistogramByRouteNotRawPath(t *testing.T) {
	h := newHarness(t)
	h.get("/v1/liquidations/req-1", secretVenue1)
	h.get("/v1/liquidations/req-2", secretVenue1)
	h.get("/v1/liquidations/req-3", "bad")
	h.post("/v1/liquidations", secretVenue1, "k", submitBody(nil))
	out := scrape(t, h)
	re := regexp.MustCompile(`liq_http_request_duration_seconds_count\{(?:[^{}]|\{[^{}]*\})*\} (\d+)`)
	counts := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(out, -1) {
		counts[m[0][:strings.LastIndex(m[0], "} ")+1]] = m[1]
	}
	var sawGet200, sawGet401, sawPost bool
	for k, v := range counts {
		if strings.Contains(k, `method="GET"`) && strings.Contains(k, `route="/v1/liquidations/{id}"`) && strings.Contains(k, `status="200"`) && v == "2" {
			sawGet200 = true
		}
		if strings.Contains(k, `status="401"`) && v == "1" {
			sawGet401 = true
		}
		if strings.Contains(k, `method="POST"`) && strings.Contains(k, `route="/v1/liquidations"`) && strings.Contains(k, `status="201"`) {
			sawPost = true
		}
		if strings.Contains(k, "req-1") || strings.Contains(k, "req-2") {
			t.Errorf("raw path in label (cardinality): %s", k)
		}
	}
	if !sawGet200 || !sawGet401 || !sawPost {
		t.Fatalf("get200=%v get401=%v post=%v\n%v", sawGet200, sawGet401, sawPost, counts)
	}
	if !strings.Contains(out, "liq_http_request_duration_seconds_bucket{") {
		t.Fatal("no buckets")
	}
}

func TestNFR_10_UnknownRoutesDoNotExplodeLabelCardinality(t *testing.T) {
	h := newHarness(t)
	for i := 0; i < 20; i++ {
		h.get("/v1/random-"+string(rune('a'+i)), secretProv1)
	}
	out := scrape(t, h)
	if strings.Contains(out, "random-") {
		t.Fatal("unknown path leaked into labels")
	}
}

func TestNFR_10_TracesExportedToStdoutWriter(t *testing.T) {
	h := newHarness(t)
	r := h.post("/v1/liquidations", secretVenue1, "k", submitBody(nil))
	if r.Status != 201 {
		t.Fatalf("%d", r.Status)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(h.traces.String(), "liquidations") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	out := h.traces.String()
	if !strings.Contains(out, "POST /v1/liquidations") {
		t.Fatalf("span named after method and route expected, got:\n%s", out)
	}
	if !strings.Contains(out, "TraceID") && !strings.Contains(out, "traceID") && !strings.Contains(out, "trace_id") {
		t.Fatalf("not an OpenTelemetry stdout span:\n%s", out)
	}
	if !strings.Contains(out, rid(r)) {
		t.Fatalf("span lacks the request id attribute %q:\n%s", rid(r), out)
	}
	if strings.Contains(out, secretVenue1) {
		t.Fatal("secret in trace")
	}
}

func rid(r resp) string { return r.Header.Get("X-Request-Id") }

func TestNFR_10_NoTraceOutputWhenDisabled(t *testing.T) {
	h := newHarness(t, func(o *optionsT) { o.TraceWriter = nil })
	if r := h.get("/healthz", ""); r.Status != 200 {
		t.Fatal(r.Status)
	}
	if h.traces.String() != "" {
		t.Fatal("trace output while disabled")
	}
}

func TestNFR_10_NoLoggerNoMetricsStillServes(t *testing.T) {
	h := newHarness(t, func(o *optionsT) { o.Logger = nil; o.Metrics = nil; o.TraceWriter = nil })
	if r := h.post("/v1/liquidations", secretVenue1, "k", submitBody(nil)); r.Status != 201 {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
}
