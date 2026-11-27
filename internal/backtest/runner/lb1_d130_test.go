package runner_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
)

func day(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }

// D-130 (2): committed capacity of 150% of the asset's collateral is a valid commitment. Total collateral is 20 tokens:
// 150% is 30 tokens and the deposit is ceil(2 x 30 x 100) = 6000, so invariant I3 holds.
func TestFR_BL_14_WithCommitmentAcceptsCapitalHeavyShares(t *testing.T) {
	sc := lb1Scenario("90.000000", time.Minute, time.Hour)
	got, err := runner.WithCommitment(sc, 15000, 300)
	if err != nil {
		t.Fatal(err)
	}
	if got.Actions[0].Quantity != "30.000000000000000000" || got.Providers[0].Deposit != "6000.000000" {
		t.Errorf("quantity %s deposit %s, want 30 tokens and 6000", got.Actions[0].Quantity, got.Providers[0].Deposit)
	}
	if _, err := runner.WithCommitment(sc, 50000, 300); err != nil {
		t.Errorf("500%% (the maximum) rejected: %v", err)
	}
}

// D-130 (4), hand computed. TSLA closures: a weekend with gap -3% and perp drawdown -5% (severity 50,000 ppm), a weeknight with
// gap -6% and no perp (the drawdown column is ignored without perp data; severity 60,000 ppm), an upside gap (ignored)
// and an NVDA closure with a -40% gap (another asset). The worst downside closure is the weeknight: 1.5 x 6% = 9% = 900 bp.
func TestFR_BL_14_CalibrateStressTakesTheWorstDownsideClosureOfTheAsset(t *testing.T) {
	closures := []runner.Weekend{
		{Symbol: "TSLA", FriDate: day(time.January, 2), GapPPM: -30000, DrawdownPPM: -50000, HasPerp: true},
		{Symbol: "TSLA", FriDate: day(time.February, 6), GapPPM: 90000},
		{Symbol: "TSLA", FriDate: day(time.March, 3), GapPPM: -60000, DrawdownPPM: -999999, Weeknight: true},
		{Symbol: "NVDA", FriDate: day(time.April, 3), GapPPM: -400000},
	}
	got, err := runner.CalibrateStress("TSLA", closures, 1500, 500)
	if err != nil {
		t.Fatal(err)
	}
	if got.DropBP != 900 || got.WorstPPM != 60000 || got.Closure != "night TSLA 2026-03-03" || got.Floored || got.Symbol != "TSLA" {
		t.Errorf("calibration = %+v, want 900 bp from night TSLA 2026-03-03 (60000 ppm), not floored", got)
	}
	if got.Criterion != runner.CriterionMondayGap {
		t.Errorf("criterion = %s, want monday_gap", got.Criterion)
	}
	// The perp drawdown sets it when it is the worse downside move: -5% drawdown beats -3% gap.
	only := closures[:1]
	if got, err = runner.CalibrateStress("TSLA", only, 1500, 500); err != nil || got.DropBP != 750 || got.Criterion != runner.CriterionPerpDrawdown || got.Closure != "TSLA 2026-01-02" {
		t.Errorf("drawdown closure: %+v, %v, want 750 bp from the perp drawdown of TSLA 2026-01-02", got, err)
	}
}

// D-130 (4): floored at 500 bp: the worst closure is -2% (20,000 ppm), 1.5 x 2% = 300 bp, floored to 500 bp.
// Rounded UP to a whole bp: 10,001 ppm x 1.5 = 150.015 bp -> 151 bp (above the floor with a 100 bp floor); exact 70,000 ppm -> 1050 bp.
func TestFR_BL_14_CalibrateStressFloorsAndRoundsUp(t *testing.T) {
	mk := func(gap int64) []runner.Weekend {
		return []runner.Weekend{{Symbol: "COIN", FriDate: day(time.May, 1), GapPPM: gap}}
	}
	cases := []struct {
		name     string
		gap      int64
		floor    int64
		want     int64
		floored  bool
		multiple int64
	}{
		{"below the floor", -20000, 500, 500, true, 1500},
		{"just above the floor", -33334, 500, 501, false, 1500}, // 33,334 x 1.5 / 100 = 500.01 -> 501
		{"round up", -10001, 100, 151, false, 1500},
		{"exact", -70000, 500, 1050, false, 1500},
		{"other multiplier", -70000, 500, 1400, false, 2000},
		{"capped at 9999", -900000, 500, 9999, false, 1500},
	}
	for _, c := range cases {
		got, err := runner.CalibrateStress("COIN", mk(c.gap), c.multiple, c.floor)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got.DropBP != c.want || got.Floored != c.floored {
			t.Errorf("%s: drop %d floored %v, want %d floored %v", c.name, got.DropBP, got.Floored, c.want, c.floored)
		}
	}
}

// D-130 (4): an asset with no closure, or only upside closures, is at the floor and names no closure.
func TestFR_BL_14_CalibrateStressWithoutDownsideIsTheFloor(t *testing.T) {
	got, err := runner.CalibrateStress("MSTR", []runner.Weekend{{Symbol: "MSTR", FriDate: day(time.May, 1), GapPPM: 50000}}, 1500, 500)
	if err != nil {
		t.Fatal(err)
	}
	if got.DropBP != 500 || !got.Floored || got.Closure != "" || got.WorstPPM != 0 {
		t.Errorf("calibration = %+v, want the 500 bp floor and no closure", got)
	}
	if got, err = runner.CalibrateStress("MSTR", nil, 1500, 500); err != nil || got.DropBP != 500 {
		t.Errorf("no closures: %+v, %v", got, err)
	}
}

// Ties go to the earlier date, then the weekend before the weeknight, whatever the input order.
func TestFR_BL_14_CalibrateStressTieBreakIsDeterministic(t *testing.T) {
	a := runner.Weekend{Symbol: "META", FriDate: day(time.June, 5), GapPPM: -80000, Weeknight: true}
	b := runner.Weekend{Symbol: "META", FriDate: day(time.June, 5), GapPPM: -80000}
	c := runner.Weekend{Symbol: "META", FriDate: day(time.June, 12), GapPPM: -80000}
	for _, in := range [][]runner.Weekend{{a, b, c}, {c, b, a}, {b, c, a}} {
		got, err := runner.CalibrateStress("META", in, 1500, 500)
		if err != nil {
			t.Fatal(err)
		}
		if got.Closure != "META 2026-06-05" || got.DropBP != 1200 {
			t.Errorf("calibration %+v, want the weekend META 2026-06-05 at 1200 bp", got)
		}
	}
}

func TestFR_BL_14_CalibrateStressRejectsBadParameters(t *testing.T) {
	for _, c := range []struct{ mult, floor int64 }{{0, 500}, {1500, 0}, {1500, 10000}, {-1, 500}} {
		if _, err := runner.CalibrateStress("TSLA", nil, c.mult, c.floor); err == nil {
			t.Errorf("multiplier %d floor %d accepted", c.mult, c.floor)
		}
	}
	if _, err := runner.CalibrateStress("", nil, 1500, 500); err == nil {
		t.Error("empty symbol accepted")
	}
}
