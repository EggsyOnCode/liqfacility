package runner_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
)

func wantMetric(t *testing.T, label, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %s, want %s", label, got, want)
	}
}

// FR-BT-03 (facility metric set), scenario 2: three fills of 30 at 300 bp off a reference of 92.
func TestFR_BT_03_FacilityMetricsModerateShock(t *testing.T) {
	m := btRun(t, btScenarioPath("02_moderate_shock")).Metrics
	wantMetric(t, "bad debt", m.BadDebt.String(), "0.000000")
	if m.FillCount != 3 {
		t.Errorf("fill count = %d, want 3", m.FillCount)
	}
	wantMetric(t, "fill volume", m.FillVolume.String(), "90.000000000000000000")
	wantMetric(t, "fill notional", m.FillNotional.String(), "8031.600000")
	if m.AvgDiscountBP != 300 {
		t.Errorf("average discount = %d bp, want 300", m.AvgDiscountBP)
	}
	if len(m.Auctions) != 0 {
		t.Errorf("auctions = %+v, want none", m.Auctions)
	}
	if m.PeakQueue["TSLAx"] != 0 {
		t.Errorf("peak queue = %v, want TSLAx 0", m.PeakQueue)
	}
	// 3000 debt / (40 tokens * 100 at the start) = 75%.
	if m.HighestLTVZeroBadDebtBP != 7500 {
		t.Errorf("highest LTV with zero bad debt = %d bp, want 7500", m.HighestLTVZeroBadDebtBP)
	}
}

// FR-BT-03, scenario 3: 22860 notional over 300 tokens, a cleared auction at 75, a queue of 2.
func TestFR_BT_03_FacilityMetricsSevereShock(t *testing.T) {
	m := btRun(t, btScenarioPath("03_severe_shock")).Metrics
	wantMetric(t, "bad debt", m.BadDebt.String(), "0.000000")
	if m.FillCount != 7 {
		t.Errorf("fill count = %d, want 7 (golden report fills)", m.FillCount)
	}
	wantMetric(t, "fill volume", m.FillVolume.String(), "300.000000000000000000")
	wantMetric(t, "fill notional", m.FillNotional.String(), "22860.000000")
	// 100 tokens at 300 bp, 100 at 500 bp and 100 at 625 bp (75 against the auction reference 80), reference 80 throughout.
	if m.AvgDiscountBP != 475 {
		t.Errorf("average discount = %d bp, want 475", m.AvgDiscountBP)
	}
	if len(m.Auctions) != 1 {
		t.Fatalf("auctions = %+v, want one", m.Auctions)
	}
	a := m.Auctions[0]
	if a.Asset != "TSLAx" || a.Outcome != "cleared" || a.ClearingPrice != "75.000000" || a.ExecutedQuantity != "100.000000000000000000" || a.ReferencePrice != "80.000000" || a.Orders != 2 {
		t.Errorf("auction = %+v", a)
	}
	if m.PeakQueue["TSLAx"] != 2 || m.PeakQueue["NVDAx"] != 0 {
		t.Errorf("peak queue = %v, want TSLAx 2, NVDAx 0", m.PeakQueue)
	}
	// 5000 / (80 * 100) = 62.5%.
	if m.HighestLTVZeroBadDebtBP != 6250 {
		t.Errorf("highest LTV with zero bad debt = %d bp, want 6250", m.HighestLTVZeroBadDebtBP)
	}
}

// The real weekend with liquidations yields a coherent metric set from the run.
func TestFR_BT_03_RealWeekendMetricsAreCoherent(t *testing.T) {
	m := btRun(t, btRealPath("real_NVDA_2026-11-06")).Metrics
	if m.FillCount == 0 || m.FillVolume.IsZero() || m.FillNotional.Sign() <= 0 {
		t.Fatalf("metrics %+v, want fills on a weekend with liquidations", m)
	}
	if m.AvgDiscountBP < 0 || m.AvgDiscountBP > 10_000 {
		t.Errorf("average discount %d bp out of range", m.AvgDiscountBP)
	}
	if m.PeakQueue["NVDAx"] < 1 {
		t.Errorf("peak queue = %v, want NVDAx at least 1 (the run ends with a no-bid auction)", m.PeakQueue)
	}
	if len(m.Auctions) == 0 {
		t.Error("no auction outcome recorded")
	}
	if m.HighestLTVZeroBadDebtBP <= 0 || m.HighestLTVZeroBadDebtBP > 10_000 {
		t.Errorf("highest LTV with zero bad debt %d bp out of range", m.HighestLTVZeroBadDebtBP)
	}
}

func TestFR_BT_03_HighestLTVZeroBadDebt(t *testing.T) {
	zero, loss := money(t, "0"), money(t, "12.5")
	cases := []struct {
		name string
		in   []runner.PositionOutcome
		want int64
	}{
		{"no positions", nil, 0},
		{"no bad debt: the largest LTV", []runner.PositionOutcome{{LTVBP: 5000, BadDebt: zero}, {LTVBP: 7000, BadDebt: zero}, {LTVBP: 6000, BadDebt: zero}}, 7000},
		{"bad debt at the top", []runner.PositionOutcome{{LTVBP: 5000, BadDebt: zero}, {LTVBP: 6000, BadDebt: zero}, {LTVBP: 7000, BadDebt: loss}}, 6000},
		{"bad debt in the middle cuts everything above", []runner.PositionOutcome{{LTVBP: 7000, BadDebt: zero}, {LTVBP: 6000, BadDebt: loss}, {LTVBP: 5000, BadDebt: zero}}, 5000},
		{"bad debt at the lowest LTV", []runner.PositionOutcome{{LTVBP: 5000, BadDebt: loss}, {LTVBP: 6000, BadDebt: zero}}, 0},
		{"equal LTVs share their fate", []runner.PositionOutcome{{LTVBP: 5000, BadDebt: zero}, {LTVBP: 6000, BadDebt: zero}, {LTVBP: 6000, BadDebt: loss}}, 5000},
	}
	for _, c := range cases {
		if got := runner.HighestLTVZeroBadDebt(c.in); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}
