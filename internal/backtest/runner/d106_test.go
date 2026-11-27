package runner_test

import "testing"

// D-106 / FR-LIQ-16: the backtest builder composes the production application services through boot. With the cap
// rule of D-106 (a market whose discount cap leaves no room for T < 1 - d is an ErrInvalidValue at submission), the
// builder must configure each market's discount cap, so the facility still sizes every fill to restore the target.
// This is the same scenario as TestFR_LIQ_16_FacilityFillSellsOnlyWhatRestoresTheTarget, pinned to D-106.
func TestD106_BacktestFacilityStillSizesToRestoreTargetUnderTheCapRule(t *testing.T) {
	defer guard(t)
	res := btRun(t, btScenarioPath("l16/restore_sizing"))
	m := res.Metrics
	if m.FillCount != 1 || !m.FillVolume.Equal(qtyOf(t, "26")) {
		t.Fatalf("fills %d volume %s, want 1 fill of 26 tokens (restore to target, not unsized and not rejected)", m.FillCount, m.FillVolume)
	}
	if got := btEventCount(res, "LiquidationRequested"); got != 1 {
		t.Errorf("LiquidationRequested = %d, want 1: the builder's submission must not be refused with ErrInvalidValue", got)
	}
}
