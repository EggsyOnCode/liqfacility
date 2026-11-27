package runner_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// FR-BT-01: the harness drives the clock tick by tick through the closure.
func TestFR_BT_01_ClockIsDrivenTickByTick(t *testing.T) {
	sc := btLoad(t, btScenarioPath("02_moderate_shock"))
	var ticks []time.Time
	res, err := runner.Run(context.Background(), sc, runner.Options{Root: btRoot, OnTick: func(at time.Time) { ticks = append(ticks, at) }})
	if err != nil {
		t.Fatal(err)
	}
	want := int(sc.End.Sub(sc.Start)/sc.Tick) + 1
	if len(ticks) != want || res.Ticks != want {
		t.Fatalf("OnTick called %d times, Result.Ticks = %d, want %d", len(ticks), res.Ticks, want)
	}
	if !ticks[0].Equal(sc.Start) || !ticks[len(ticks)-1].Equal(sc.End) {
		t.Fatalf("first %s last %s, want %s and %s", ticks[0], ticks[len(ticks)-1], sc.Start, sc.End)
	}
	for i := 1; i < len(ticks); i++ {
		if ticks[i].Sub(ticks[i-1]) != sc.Tick {
			t.Fatalf("tick %d at %s follows %s, want a step of %s", i, ticks[i], ticks[i-1], sc.Tick)
		}
	}
	if res.Scenario != sc.Name || !res.Start.Equal(sc.Start) || !res.End.Equal(sc.End) {
		t.Fatalf("result header %q %s %s", res.Scenario, res.Start, res.End)
	}
}

// FR-BT-01: the same application services run: the event log shows the
// weekend phases and the lifecycle the production composition produces.
func TestFR_BT_01_RunsTheProductionServices(t *testing.T) {
	// Scenario 5 queues requests behind a spent commitment, so the run includes the reopening
	// auction (scenarios 3 and 4 are fully covered by the commitments since FR-LIQ-16).
	res := btRun(t, btScenarioPath("05_cures"))
	for i, e := range res.Events {
		if e.Seq != i+1 {
			t.Fatalf("event %d has Seq %d, want %d", i, e.Seq, i+1)
		}
		if i > 0 && e.At.Before(res.Events[i-1].At) {
			t.Fatalf("event %d (%s) at %s precedes event %d", i, e.Name, e.At, i-1)
		}
	}
	for name, n := range map[string]int{
		"CommitmentPosted": 1, "CommitmentActivated": 1, "LiquidationRequested": 5, "LiquidationSplit": 2, "AuctionOpened": 1, "AuctionCleared": 1, "LiquidationAuctioned": 2,
	} {
		if got := btEventCount(res, name); got < n {
			t.Errorf("%s raised %d times, want at least %d", name, got, n)
		}
	}
	// The reopening auction opens at the Sunday 20:00 New York resumption (srs 9.4 scenario 5).
	var opened time.Time
	for _, e := range res.Events {
		if e.Name == "AuctionOpened" {
			opened, _ = time.Parse(time.RFC3339, "2026-02-09T01:00:00Z")
			if !e.At.Equal(opened) || e.Asset != "TSLAx" {
				t.Fatalf("AuctionOpened at %s for %q, want 2026-02-09T01:00:00Z for TSLAx", e.At, e.Asset)
			}
		}
	}
}

// FR-BT-01: in-process results equal the HTTP-driven results of L11 for every
// synthetic scenario, so both drive the same services.
func TestFR_BT_01_MatchesHTTPRunnerOnSyntheticScenarios(t *testing.T) {
	for _, name := range btSynthetic {
		t.Run(name, func(t *testing.T) {
			path := btScenarioPath(name)
			res, rep := btRun(t, path), btHTTP(t, path)
			if got := res.Metrics.BadDebt.String(); got != rep.BadDebt {
				t.Errorf("bad debt %s, HTTP runner %s", got, rep.BadDebt)
			}
			if res.Metrics.FillCount != len(rep.Fills) {
				t.Errorf("fill count %d, HTTP runner %d", res.Metrics.FillCount, len(rep.Fills))
			}
			if len(res.Events) != len(rep.Events) {
				t.Errorf("%d events, HTTP runner %d", len(res.Events), len(rep.Events))
			}
			for i := range min(len(res.Events), len(rep.Events)) {
				if res.Events[i].Name != rep.Events[i].Name || !res.Events[i].At.Equal(rep.Events[i].At) {
					t.Fatalf("event %d: %s at %s, HTTP runner %s at %s", i, res.Events[i].Name, res.Events[i].At, rep.Events[i].Name, rep.Events[i].At)
				}
			}
			for sym, peak := range rep.PeakQueue {
				if res.Metrics.PeakQueue[sym] != peak {
					t.Errorf("peak queue %s = %d, HTTP runner %d", sym, res.Metrics.PeakQueue[sym], peak)
				}
			}
			if len(res.Metrics.Auctions) != len(rep.Auctions) {
				t.Fatalf("%d auctions, HTTP runner %d", len(res.Metrics.Auctions), len(rep.Auctions))
			}
			for i, a := range rep.Auctions {
				g := res.Metrics.Auctions[i]
				if g.Asset != a.Asset || !g.OpenedAt.Equal(a.OpenedAt) || !g.ClearedAt.Equal(a.ClearedAt) || g.Outcome != a.Outcome ||
					g.ClearingPrice != a.ClearingPrice || g.ExecutedQuantity != a.ExecutedQuantity || g.ReferencePrice != a.ReferencePrice || g.Orders != a.Orders {
					t.Errorf("auction %d = %+v, HTTP runner %+v", i, g, a)
				}
			}
		})
	}
}

// FR-BT-01 and FR-BT-02: a real-weekend scenario with liquidations matches the HTTP runner too.
func TestFR_BT_01_MatchesHTTPRunnerOnRealWeekend(t *testing.T) {
	path := btRealPath("real_NVDA_2026-11-06")
	res, rep := btRun(t, path), btHTTP(t, path)
	if res.Metrics.FillCount == 0 || res.Metrics.FillCount != len(rep.Fills) {
		t.Fatalf("fill count %d, HTTP runner %d (want a non-zero equal count)", res.Metrics.FillCount, len(rep.Fills))
	}
	if res.Metrics.BadDebt.String() != rep.BadDebt {
		t.Errorf("bad debt %s, HTTP runner %s", res.Metrics.BadDebt, rep.BadDebt)
	}
	if len(res.Metrics.Auctions) != len(rep.Auctions) || len(res.Events) != len(rep.Events) {
		t.Errorf("%d auctions and %d events, HTTP runner %d and %d", len(res.Metrics.Auctions), len(res.Events), len(rep.Auctions), len(rep.Events))
	}
	if res.Metrics.PeakQueue["NVDAx"] != rep.PeakQueue["NVDAx"] {
		t.Errorf("peak queue %d, HTTP runner %d", res.Metrics.PeakQueue["NVDAx"], rep.PeakQueue["NVDAx"])
	}
}

// Scenario 1 and the three quiet real weekends: nothing is liquidated.
func TestFR_BT_01_QuietScenariosHaveNoFills(t *testing.T) {
	for _, path := range []string{
		btScenarioPath("01_quiet_weekend"),
		btRealPath("real_TSLA_2026-11-20"), btRealPath("real_NVDA_2026-11-20"), btRealPath("real_META_2026-11-20"),
	} {
		res := btRun(t, path)
		m := res.Metrics
		if m.FillCount != 0 || !m.FillVolume.IsZero() || !m.BadDebt.IsZero() || !m.FillNotional.IsZero() || m.AvgDiscountBP != 0 || len(m.Auctions) != 0 {
			t.Errorf("%s: %+v, want no fills, no bad debt, no auctions", path, m)
		}
		for sym, n := range m.PeakQueue {
			if n != 0 {
				t.Errorf("%s: peak queue %s = %d, want 0", path, sym, n)
			}
		}
		if btEventCount(res, "LiquidationRequested") != 0 {
			t.Errorf("%s: a liquidation was requested", path)
		}
	}
}

// Actions with a credential override are API authentication probes: the
// harness skips them (02_moderate_shock has one, "intruder"), so no request is created for it.
func TestFR_BT_01_CredentialProbesAreSkipped(t *testing.T) {
	res := btRun(t, btScenarioPath("02_moderate_shock"))
	if got := btEventCount(res, "LiquidationRequested"); got != 3 {
		t.Fatalf("LiquidationRequested raised %d times, want 3 (s1, s2, s3; intruder skipped, replay executed once)", got)
	}
}

func TestFR_BT_01_NilScenarioIsInvalid(t *testing.T) {
	_, err := runner.Run(context.Background(), nil, runner.Options{Root: btRoot})
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("Run(nil) error = %v, want shared.ErrInvalidValue", err)
	}
}

func TestFR_BT_01_CancelledContextStopsTheRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	n := 0
	_, err := runner.Run(ctx, btLoad(t, btScenarioPath("02_moderate_shock")), runner.Options{Root: btRoot, OnTick: func(time.Time) {
		if n++; n == 10 {
			cancel()
		}
	}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if n < 10 || n > 12 {
		t.Fatalf("%d ticks ran, want the run to stop right after the cancellation at tick 10", n)
	}
}

func TestFR_BT_01_MissingCalendarFails(t *testing.T) {
	sc := btLoad(t, btScenarioPath("02_moderate_shock"))
	sc.Calendar = "testdata/calendars/does-not-exist.yaml"
	if _, err := runner.Run(context.Background(), sc, runner.Options{Root: btRoot}); err == nil {
		t.Fatal("Run with a missing calendar file succeeded")
	}
}

// Run must not modify the scenario it replays.
func TestFR_BT_01_RunDoesNotMutateTheScenario(t *testing.T) {
	path := btScenarioPath("03_severe_shock")
	used, pristine := btLoad(t, path), btLoad(t, path)
	if _, err := runner.Run(context.Background(), used, runner.Options{Root: btRoot}); err != nil {
		t.Fatal(err)
	}
	if !equalScenario(used, pristine) {
		t.Fatal("Run modified the scenario")
	}
}
