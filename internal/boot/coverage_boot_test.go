package boot_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/boot"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func bootConfig(t *testing.T) config.Config {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	cfg := config.Default()
	cfg.Market.CalendarFile = filepath.Join(filepath.Dir(file), "..", "..", "testdata", "calendars", "nyse.yaml")
	cfg.Assets = []config.AssetConfig{{Symbol: "TSLAx", Chain: "base", Address: "0xtsla"}}
	return cfg
}

func TestFR_COV_11_FacilityConfigMapsTheCoverageKeys(t *testing.T) {
	got, err := boot.FacilityConfig(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if got.CoverageStressDropBP != 1500 || got.CoveragePublishInterval != 15*time.Minute || got.CoverageValidUntilMargin != 30*time.Minute {
		t.Fatalf("coverage tunables = %d %v %v, want 1500 15m 30m", got.CoverageStressDropBP, got.CoveragePublishInterval, got.CoverageValidUntilMargin)
	}
	cfg := config.Default()
	cfg.Coverage.StressDropBP, cfg.Coverage.PublishInterval, cfg.Coverage.ValidUntilMargin = 2500, 5*time.Minute, 10*time.Minute
	got, err = boot.FacilityConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.CoverageStressDropBP != 2500 || got.CoveragePublishInterval != 5*time.Minute || got.CoverageValidUntilMargin != 10*time.Minute {
		t.Fatalf("overridden coverage tunables = %d %v %v", got.CoverageStressDropBP, got.CoveragePublishInterval, got.CoverageValidUntilMargin)
	}
}

func TestFR_COV_01_FacilityConfigListsEveryEVMVenueAndTheRefVenuesLiquidationThreshold(t *testing.T) {
	cfg := config.Default()
	cfg.EVM.Venues = []config.EVMVenue{
		{ID: "v2", Kind: config.VenueKindRef},
		{ID: "m1", Kind: config.VenueKindMorpho},
		{ID: "v1", Kind: config.VenueKindRef, LLTVBase: 7500, LLTVBoost: 8000, MinCoverageBP: 10000},
	}
	got, err := boot.FacilityConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := []shared.VenueID{"m1", "v1", "v2"} // ascending, so the sum order is deterministic
	if len(got.CoverageVenues) != len(want) {
		t.Fatalf("CoverageVenues = %v, want %v", got.CoverageVenues, want)
	}
	for i := range want {
		if got.CoverageVenues[i] != want[i] {
			t.Fatalf("CoverageVenues = %v, want %v", got.CoverageVenues, want)
		}
	}
	if len(got.LiquidationLTVBPByMarket) != 1 || got.LiquidationLTVBPByMarket["v1"] != 8000 {
		t.Fatalf("LiquidationLTVBPByMarket = %v, want only v1 -> 8000 (lltv_boost)", got.LiquidationLTVBPByMarket)
	}
}

// FR-LIQ-16 / D-95 / D-106: the production wiring (and so the backtest builder, which composes through boot)
// sizes fills to restore the target.
func TestFR_LIQ_16_FacilityConfigMapsTheRestoreSizingKeys(t *testing.T) {
	cfg := config.Default()
	got, err := boot.FacilityConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.TargetBufferBP != 500 || got.UnderwaterLTVBP != 10000 {
		t.Fatalf("TargetBufferBP %d UnderwaterLTVBP %d, want 500 and 10000", got.TargetBufferBP, got.UnderwaterLTVBP)
	}
	cfg.Liquidation.TargetBufferBP = 300
	got, _ = boot.FacilityConfig(cfg)
	if got.TargetBufferBP != 300 {
		t.Fatalf("TargetBufferBP = %d, want the configured 300", got.TargetBufferBP)
	}
}

// FR-COV-12: Options.CoverageObserver reaches the scheduler. A stale price skips the publication, so the simulated
// venue's PublishCoverage is never called.
func TestFR_COV_12_ComposePassesTheObserverToTheScheduler(t *testing.T) {
	cfg := bootConfig(t)
	now := time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)
	clock := fakeclock.New(now)
	rec := &apptest.CoverageRecorder{}
	sys, err := boot.Compose(cfg, clock, boot.Options{CoverageObserver: rec})
	if err != nil {
		t.Fatal(err)
	}
	tsla, err := shared.NewAssetID("TSLAx", "base", "0xtsla")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := shared.ParsePrice("100")
	if err := sys.Prices.Set(tsla, ports.PriceObservation{Price: p, ObservedAt: now.Add(-2 * time.Minute), Source: "test"}); err != nil {
		t.Fatal(err)
	}
	if err := sys.Facility.Scheduler.Tick(context.Background(), now); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	skips := rec.Skips()
	if len(skips) != 1 || skips[0].Asset != tsla || skips[0].Reason != "stale_price" {
		t.Fatalf("skips = %+v, want one stale_price for %s", skips, tsla)
	}
}

func TestFR_COV_12_ComposeWithoutAnObserverStillTicks(t *testing.T) {
	cfg := bootConfig(t)
	now := time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)
	sys, err := boot.Compose(cfg, fakeclock.New(now), boot.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := sys.Facility.Scheduler.Tick(context.Background(), now); err != nil {
		t.Fatalf("Tick: %v", err)
	}
}
