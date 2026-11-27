package http_test

import (
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpadapter "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var _ kit.CoverageObserver = (*httpadapter.Metrics)(nil)

func scrapeMetrics(t *testing.T, m *httpadapter.Metrics) string {
	t.Helper()
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(nethttp.MethodGet, "/metrics", nil))
	b, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func covAsset(t *testing.T, sym string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(sym, "base", "0x"+strings.ToLower(sym))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wantLine(t *testing.T, body, line string) {
	t.Helper()
	for _, l := range strings.Split(body, "\n") {
		if l == line {
			return
		}
	}
	t.Errorf("exposition lacks the line %q:\n%s", line, body)
}

func TestFR_COV_12_GaugeHoldsTheLastPublishedValuePerAsset(t *testing.T) {
	m := httpadapter.NewMetrics()
	tsla, nvda := covAsset(t, "TSLAx"), covAsset(t, "NVDAx")
	m.CoveragePublished(tsla, 5000)
	m.CoveragePublished(nvda, 120)
	body := scrapeMetrics(t, m)
	wantLine(t, body, `liqfacility_coverage_bp{asset="`+tsla.String()+`"} 5000`)
	wantLine(t, body, `liqfacility_coverage_bp{asset="`+nvda.String()+`"} 120`)
	m.CoveragePublished(tsla, 7500)
	body = scrapeMetrics(t, m)
	wantLine(t, body, `liqfacility_coverage_bp{asset="`+tsla.String()+`"} 7500`)
	if strings.Contains(body, `liqfacility_coverage_bp{asset="`+tsla.String()+`"} 5000`) {
		t.Error("the gauge keeps the old value next to the new one")
	}
	if !strings.Contains(body, "# TYPE liqfacility_coverage_bp gauge") {
		t.Error("liqfacility_coverage_bp must be a gauge")
	}
}

func TestFR_COV_12_SkipCounterCountsByAssetAndReason(t *testing.T) {
	m := httpadapter.NewMetrics()
	tsla, nvda := covAsset(t, "TSLAx"), covAsset(t, "NVDAx")
	m.CoverageSkipped(tsla, "stale_price")
	m.CoverageSkipped(tsla, "stale_price")
	m.CoverageSkipped(tsla, "position_read")
	m.CoverageSkipped(nvda, "stale_price")
	body := scrapeMetrics(t, m)
	wantLine(t, body, `liqfacility_coverage_skipped_total{asset="`+tsla.String()+`",reason="stale_price"} 2`)
	wantLine(t, body, `liqfacility_coverage_skipped_total{asset="`+tsla.String()+`",reason="position_read"} 1`)
	wantLine(t, body, `liqfacility_coverage_skipped_total{asset="`+nvda.String()+`",reason="stale_price"} 1`)
	if !strings.Contains(body, "# TYPE liqfacility_coverage_skipped_total counter") {
		t.Error("the skip series must be a counter")
	}
}

func TestFR_COV_12_ASkipLeavesTheGaugeAlone(t *testing.T) {
	m := httpadapter.NewMetrics()
	tsla := covAsset(t, "TSLAx")
	m.CoveragePublished(tsla, 4200)
	m.CoverageSkipped(tsla, "position_read")
	wantLine(t, scrapeMetrics(t, m), `liqfacility_coverage_bp{asset="`+tsla.String()+`"} 4200`)
}
