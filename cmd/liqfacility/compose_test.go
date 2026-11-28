package main

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func calendarPath(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "calendars", "nyse.yaml")
}

func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg := config.Default()
	cfg.Market.CalendarFile = calendarPath(t)
	cfg.Assets = []config.AssetConfig{
		{Symbol: "TSLAx", Chain: "base", Address: "0xtsla"},
		{Symbol: "NVDAx", Chain: "base", Address: "0xnvda"},
	}
	return cfg
}

func mustErr(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

func TestNFR_11_FacilityConfigMapsEveryTunable(t *testing.T) {
	cfg := config.Default()
	cfg.Capacity.StressMarginBPByAsset = map[string]int{"TSLAx": 3000}
	cfg.Liquidation.DiscountCapBPByMarket = map[string]int{"venue-2": 1000}
	cfg.Auction.ShortfallTiebreak = true
	got, err := facilityConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Location == nil || got.Location.String() != "America/New_York" {
		t.Fatalf("location = %v", got.Location)
	}
	type pair struct {
		name      string
		got, want any
	}
	for _, p := range []pair{
		{"ReservationTTL", got.ReservationTTL, 15 * time.Minute}, {"MaxWindow", got.MaxWindow, 120 * time.Hour},
		{"LeadTime", got.LeadTime, time.Hour}, {"StressMarginBP", got.StressMarginBP, 2000},
		{"StalenessLimit", got.StalenessLimit, 60 * time.Second}, {"EligibilitySlot", got.EligibilitySlot, 60 * time.Second},
		{"ShortfallTiebreak", got.ShortfallTiebreak, true}, {"DefaultDiscountCapBP", got.DefaultDiscountCapBP, 5000},
		{"AuctionDuration", got.AuctionDuration, 15 * time.Minute}, {"IndicativeInterval", got.IndicativeInterval, 30 * time.Second},
		{"SettlementMaxRetries", got.SettlementMaxRetries, 3}, {"SettlementRetryBackoff", got.SettlementRetryBackoff, 2 * time.Second},
		{"PhaseValidUntilMargin", got.PhaseValidUntilMargin, 5 * time.Minute}, {"MaxConflictRetries", got.MaxConflictRetries, 3},
		{"ReconciliationInterval", got.ReconciliationInterval, 5 * time.Minute},
		{"stress margin override", got.StressMarginBPByAsset["TSLAx"], 3000}, {"discount cap override", got.DiscountCapBPByMarket["venue-2"], 1000},
	} {
		if p.got != p.want {
			t.Errorf("%s = %v, want %v", p.name, p.got, p.want)
		}
	}
}

func TestNFR_11_FacilityConfigRejectsAnUnknownTimeZone(t *testing.T) {
	cfg := config.Default()
	cfg.Market.Timezone = "Mars/Olympus"
	_, err := facilityConfig(cfg)
	mustErr(t, err, shared.ErrInvalidValue)
}

func TestNFR_11_ComposeWiresTheServicesFromConfig(t *testing.T) {
	clock := fakeclock.New(time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC))
	s, err := compose(testConfig(t), clock)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	ctx := context.Background()
	tsla, _ := shared.NewAssetID("TSLAx", "base", "0xtsla")
	if _, err := s.Facility.Capacity.CapacityCurve(ctx, tsla, clock.Now()); err != nil {
		t.Fatalf("a configured asset is served: %v", err)
	}
	aapl, _ := shared.NewAssetID("AAPLx", "base", "0xaapl")
	_, err = s.Facility.Capacity.CapacityCurve(ctx, aapl, clock.Now())
	mustErr(t, err, shared.ErrNotFound)

	// the whole path: register, deposit, post (settlement lock), tick (phase + activation)
	price, _ := shared.ParsePrice("100")
	if err := s.Prices.Set(tsla, ports.PriceObservation{Price: price, ObservedAt: clock.Now(), Source: "test"}); err != nil {
		t.Fatal(err)
	}
	p, err := s.Facility.Capacity.RegisterProvider(ctx, app.RegisterProvider{IdempotencyKey: "r", DisplayName: "Alpha", SettlementAddress: "0xA"})
	if err != nil {
		t.Fatal(err)
	}
	amount, _ := shared.ParseMoney("100000")
	if err := s.Facility.Escrow.Deposit(ctx, app.Deposit{IdempotencyKey: "d", ProviderID: p, Amount: amount}); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 2, 6, 21, 0, 0, 0, time.UTC)
	end := time.Date(2026, 2, 9, 14, 30, 0, 0, time.UTC)
	w, err := shared.NewCapacityWindow(start, end, 72*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	qty, _ := shared.ParseQuantity("10")
	disc, _ := shared.NewBasisPoints(300)
	fee, _ := shared.NewBasisPoints(10)
	if _, err := s.Facility.Capacity.PostCommitment(ctx, app.PostCommitment{IdempotencyKey: "c", ProviderID: p, Asset: tsla, Window: w, Quantity: qty, Discount: disc, Fee: fee}); err != nil {
		t.Fatal(err)
	}
	b, err := s.Facility.Escrow.Balance(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := shared.ParseMoney("1164")
	if !b.Locked.Equal(want) {
		t.Fatalf("locked = %s, want 1164", b.Locked)
	}
	clock.Set(start)
	if err := s.Prices.Set(tsla, ports.PriceObservation{Price: price, ObservedAt: clock.Now(), Source: "test"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Facility.Scheduler.Tick(ctx, clock.Now()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	if got := s.Venue.OraclePhase(tsla); got != shared.MarketPhaseClosed {
		t.Fatalf("published phase = %s, want Closed at the Friday close", got)
	}
	cur, err := s.Facility.Capacity.CapacityCurve(ctx, tsla, clock.Now())
	if err != nil || len(cur.Tiers) != 1 {
		t.Fatalf("curve = %+v, %v", cur, err)
	}
	if len(s.Store.Events()) == 0 {
		t.Fatal("the store must record the events")
	}
}

func TestNFR_11_ComposeRejectsAMissingCalendarFile(t *testing.T) {
	clock := fakeclock.New(time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC))
	if _, err := compose(testConfig(t), clock); err != nil {
		t.Fatalf("the same configuration with a calendar composes: %v", err)
	}
	cfg := testConfig(t)
	cfg.Market.CalendarFile = filepath.Join(t.TempDir(), "missing.yaml")
	if _, err := compose(cfg, clock); err == nil {
		t.Fatal("a missing calendar file must fail the composition")
	}
}

type countingClock struct {
	mu   sync.Mutex
	n    int
	base time.Time
}

func (c *countingClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	return c.base.Add(time.Duration(c.n) * time.Second)
}

func (c *countingClock) calls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func TestFR_MKT_05_TickerTicksAtTheIntervalUntilTheContextIsCancelled(t *testing.T) {
	clock := &countingClock{base: time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)}
	s, err := compose(testConfig(t), clock)
	if err != nil {
		t.Fatalf("compose: %v", err)
	}
	tsla, _ := shared.NewAssetID("TSLAx", "base", "0xtsla")
	price, _ := shared.ParsePrice("100")
	if err := s.Prices.Set(tsla, ports.PriceObservation{Price: price, ObservedAt: clock.base.Add(time.Hour), Source: "test"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.runTicker(ctx, 5*time.Millisecond) }()
	deadline := time.After(5 * time.Second)
	for clock.calls() < 3 {
		select {
		case err := <-done:
			t.Fatalf("ticker stopped early: %v", err)
		case <-deadline:
			t.Fatalf("only %d ticks in 5s", clock.calls())
		case <-time.After(2 * time.Millisecond):
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("a cancelled ticker returns nil, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ticker did not stop after cancel")
	}
}
