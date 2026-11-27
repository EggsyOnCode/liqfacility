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

// FR-BT-03 (facility metric set), scenario 2: three fills at 300 bp off a reference of 92, each
// restore-sized by FR-LIQ-16 to 11.857707509881422925 tokens (see TestScenario_02_ModerateShock).
func TestFR_BT_03_FacilityMetricsModerateShock(t *testing.T) {
	m := btRun(t, btScenarioPath("02_moderate_shock")).Metrics
	wantMetric(t, "bad debt", m.BadDebt.String(), "0.000000")
	if m.FillCount != 3 {
		t.Errorf("fill count = %d, want 3", m.FillCount)
	}
	wantMetric(t, "fill volume", m.FillVolume.String(), "35.573122529644268775") // 3 x 11.857707509881422925, one asset
	wantMetric(t, "fill notional", m.FillNotional.String(), "3174.545454")       // 3 x 1058.181818
	wantMetric(t, "fill volume (USD)", m.FillVolumeUSD.String(), "3174.545454")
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

// FR-BT-03, scenario 3: five restore-sized positions (FR-LIQ-16) filled from the commitments; no
// queue and no auction. 100 tokens at 300 bp (77.60) and 26.14814814814814815 at 500 bp (76).
func TestFR_BT_03_FacilityMetricsSevereShock(t *testing.T) {
	m := btRun(t, btScenarioPath("03_severe_shock")).Metrics
	wantMetric(t, "bad debt", m.BadDebt.String(), "0.000000")
	if m.FillCount != 6 {
		t.Errorf("fill count = %d, want 6 (five requests, s4 filled by two providers; golden report fills)", m.FillCount)
	}
	// 2 x 24.074074074074074075 + 3 x 26 tokens; 1868.148148 x 2 + 2017.6 + 2017.362962 + 1976 USD.
	wantMetric(t, "fill volume", m.FillVolume.String(), "126.148148148148148150")
	wantMetric(t, "fill notional", m.FillNotional.String(), "9747.259258")
	wantMetric(t, "fill volume (USD)", m.FillVolumeUSD.String(), "9747.259258")
	// 100 tokens at 300 bp and 26.14814814814814815 at 500 bp, reference 80 throughout:
	// (100 x 300 + 26.148 x 500) / 126.148 = 341.4 bp.
	if m.AvgDiscountBP != 341 {
		t.Errorf("average discount = %d bp, want 341", m.AvgDiscountBP)
	}
	if len(m.Auctions) != 0 {
		t.Errorf("auctions = %+v, want none (the commitments cover every request)", m.Auctions)
	}
	if m.PeakQueue["TSLAx"] != 0 || m.PeakQueue["NVDAx"] != 0 {
		t.Errorf("peak queue = %v, want TSLAx 0, NVDAx 0", m.PeakQueue)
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
	// FR-LIQ-16: the restore-sized requests of the real weekend fit in the commitment, so the
	// queue stays empty and no auction opens.
	if m.PeakQueue["NVDAx"] != 0 {
		t.Errorf("peak queue = %v, want NVDAx 0 (the commitment covers every restore-sized request)", m.PeakQueue)
	}
	if len(m.Auctions) != 0 {
		t.Errorf("auctions = %+v, want none", m.Auctions)
	}
	if !m.FillVolumeUSD.Equal(m.FillNotional) {
		t.Errorf("fill volume (USD) %s, want the leg notional %s", m.FillVolumeUSD, m.FillNotional)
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
