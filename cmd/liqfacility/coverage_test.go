package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	httpadapter "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// FR-COV-12: the process wires the Prometheus metrics as the scheduler's coverage observer.
func TestFR_COV_12_ComposeObservedFeedsTheSkipCounterOfTheMetrics(t *testing.T) {
	now := time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)
	cfg := testConfig(t)
	m := httpadapter.NewMetrics()
	s, err := composeObserved(cfg, fakeclock.New(now), m)
	if err != nil {
		t.Fatal(err)
	}
	tsla, _ := shared.NewAssetID("TSLAx", "base", "0xtsla")
	p, _ := shared.ParsePrice("100")
	if err := s.Prices.Set(tsla, ports.PriceObservation{Price: p, ObservedAt: now.Add(-2 * time.Minute), Source: "test"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Facility.Scheduler.Tick(context.Background(), now); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	body := scrape(t, m)
	line := `liqfacility_coverage_skipped_total{asset="` + tsla.String() + `",reason="stale_price"} `
	v, ok := seriesValue(body, line)
	if !ok || strings.TrimSpace(v) != "1" {
		t.Fatalf("exposition lacks %q1:\n%s", line, body)
	}
}

func TestFR_COV_11_FacilityConfigOfTheProcessCarriesTheCoverageDefaults(t *testing.T) {
	got, err := facilityConfig(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	if got.CoverageStressDropBP != 1500 || got.CoveragePublishInterval != 15*time.Minute || got.CoverageValidUntilMargin != 30*time.Minute {
		t.Fatalf("coverage tunables = %d %v %v", got.CoverageStressDropBP, got.CoveragePublishInterval, got.CoverageValidUntilMargin)
	}
}
