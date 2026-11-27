package baselines_test

import (
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func run(t *testing.T, s baselines.Strategy, in baselines.Input, cfg baselines.Config) baselines.Outcome {
	t.Helper()
	o, err := baselines.Run(s, in, cfg)
	if err != nil {
		t.Fatalf("Run(%s): %v", s, err)
	}
	if o.Strategy != s {
		t.Fatalf("Outcome.Strategy = %q, want %q", o.Strategy, s)
	}
	return o
}

// wantS1 checks the zero-impact liquidation of the s1 position at price 80:
// seized value min(6400, 5000*1.0810) = 5405, repaid 5000, penalty 405.
func wantS1(t *testing.T, o baselines.Outcome) {
	t.Helper()
	if o.FillCount != 1 || o.PeakQueue != 1 || o.Unresolved != 0 || o.Unavailable != "" {
		t.Errorf("counts: %s", sig(o))
	}
	wantQty(t, "FillVolume", o.FillVolume, "67.5625")
	wantMoney(t, "FillNotional", o.FillNotional, "5405")
	wantMoney(t, "BadDebt", o.BadDebt, "0")
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "405")
	wantMoney(t, "ProviderPnL", o.ProviderPnL, "405")
	if o.AvgDiscountBP != 749 {
		t.Errorf("AvgDiscountBP = %d, want 749", o.AvgDiscountBP)
	}
	if o.HighestLTVZeroBadDebtBP != 6250 {
		t.Errorf("HighestLTVZeroBadDebtBP = %d, want 6250", o.HighestLTVZeroBadDebtBP)
	}
}

// ---- Baseline A (FR-BL-01) ----

func TestFR_BL_01_FrozenFeedLiquidatesAtResumeAtResumePrice(t *testing.T) {
	o := run(t, baselines.StrategyA, s1(t, flatCurve(t)), baselines.DefaultConfig())
	wantS1(t, o)
	if o.TimeToResolution != resume.Sub(ws) {
		t.Errorf("TimeToResolution = %s, want %s (feed resume minus Friday close)", o.TimeToResolution, resume.Sub(ws))
	}
	if o.Multiplier.Permille() != 1000 {
		t.Errorf("Multiplier = %s", o.Multiplier)
	}
}

func TestFR_BL_01_FrozenFeedSeesNothingThatRecoveredBeforeResume(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = append(in.Path, baselines.PricePoint{At: sun12, Price: price(t, "100")})
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	if o.FillCount != 0 || o.Unresolved != 0 || o.TimeToResolution != 0 {
		t.Errorf("A liquidated although the price was back at 100 when the feed resumed: %s", sig(o))
	}
	wantMoney(t, "BadDebt", o.BadDebt, "0")
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "0")
	wantMoney(t, "ProviderPnL", o.ProviderPnL, "0")
	wantMoney(t, "FillNotional", o.FillNotional, "0")
	wantQty(t, "FillVolume", o.FillVolume, "0")
}

func TestFR_BL_01_HealthyAtLLTVBoundaryIsNotLiquidated(t *testing.T) {
	// LTV is exactly 7500 at price 80: debt 4800 / (80*80). Morpho: liquidatable only above the LLTV.
	in := s1(t, flatCurve(t))
	in.Positions = []baselines.Position{pos(t, "edge", "80", "4800", 7500)}
	if o := run(t, baselines.StrategyA, in, baselines.DefaultConfig()); o.FillCount != 0 || o.Unresolved != 0 {
		t.Errorf("position at exactly the LLTV was liquidated: %s", sig(o))
	}
	in.Positions = []baselines.Position{pos(t, "over", "80", "4801", 7500)}
	if o := run(t, baselines.StrategyA, in, baselines.DefaultConfig()); o.FillCount != 1 {
		t.Errorf("position just above the LLTV was not liquidated: %s", sig(o))
	}
}

func TestFR_BL_01_ImpactReducesProceedsButNotTheBorrowerLoss(t *testing.T) {
	// D-94 (4): slippage is the liquidator's cost; A's borrower loss is the penalty (405) at every multiplier.
	cases := []struct {
		permille            int64
		notional, loss, pnl string
	}{
		{500, "5377.975", "405", "377.975"},
		{1000, "5350.95", "405", "350.95"},
		{2000, "5296.9", "405", "296.9"},
	}
	for _, tc := range cases {
		cfg := cfgWith(t, func(c *baselines.Config) { c.Multiplier = mult(t, tc.permille) })
		o := run(t, baselines.StrategyA, s1(t, stepCurve(t)), cfg)
		if o.Multiplier.Permille() != tc.permille || o.FillCount != 1 {
			t.Fatalf("%dx: %s", tc.permille, sig(o))
		}
		wantMoney(t, "FillNotional", o.FillNotional, tc.notional)
		wantMoney(t, "BorrowerLoss", o.BorrowerLoss, tc.loss)
		wantMoney(t, "ProviderPnL", o.ProviderPnL, tc.pnl)
		wantMoney(t, "BadDebt", o.BadDebt, "0")
	}
}

func TestFR_BL_01_LiquidatorActsOnlyIfBonusExceedsImpactPlusGas(t *testing.T) {
	// bonus 405, impact cost 54.05 at 1x on the step curve.
	cases := []struct {
		gas  string
		acts bool
	}{{"0", true}, {"300", true}, {"350.949999", true}, {"350.95", false}, {"400", false}}
	for _, tc := range cases {
		cfg := cfgWith(t, func(c *baselines.Config) { c.Gas = money(t, tc.gas) })
		o := run(t, baselines.StrategyA, s1(t, stepCurve(t)), cfg)
		if (o.FillCount == 1) != tc.acts {
			t.Errorf("gas %s: FillCount %d, want acts=%v", tc.gas, o.FillCount, tc.acts)
		}
		if tc.acts {
			continue
		}
		if o.Unresolved != 1 || o.TimeToResolution != 0 {
			t.Errorf("gas %s: skipped liquidation must count as Unresolved: %s", tc.gas, sig(o))
		}
		wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "0")
	}
	cfg := cfgWith(t, func(c *baselines.Config) { c.Gas = money(t, "300") })
	o := run(t, baselines.StrategyA, s1(t, stepCurve(t)), cfg)
	wantMoney(t, "ProviderPnL after gas", o.ProviderPnL, "50.95")
}

func TestFR_BL_06_HedgingCostReducesProviderPnLOnly(t *testing.T) {
	cfg := cfgWith(t, func(c *baselines.Config) { c.HedgeCostBP = bp(t, 100) })
	o := run(t, baselines.StrategyA, s1(t, flatCurve(t)), cfg)
	wantMoney(t, "ProviderPnL", o.ProviderPnL, "350.95") // 405 - floor(5405 * 1%)
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "405")
	wantMoney(t, "FillNotional", o.FillNotional, "5405")
}

func TestFR_BL_06_ProviderPnLCanBeNegative(t *testing.T) {
	cfg := cfgWith(t, func(c *baselines.Config) { c.HedgeCostBP = bp(t, 1000) })
	o := run(t, baselines.StrategyA, s1(t, flatCurve(t)), cfg)
	wantMoney(t, "ProviderPnL", o.ProviderPnL, "-135.5") // 405 - 540.5
}

func TestFR_BL_01_UnderwaterPositionCreatesBadDebt(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "50")}}
	in.MonOpen = price(t, "50")
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	// value 4000 < debt 5000: all 80 tokens are seized, repaid floor(4000/1.0810) = 3700.27752.
	if o.FillCount != 1 {
		t.Fatalf("%s", sig(o))
	}
	wantQty(t, "FillVolume", o.FillVolume, "80")
	wantMoney(t, "FillNotional", o.FillNotional, "4000")
	wantMoney(t, "BadDebt", o.BadDebt, "1299.72248")
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "299.72248")
	if o.HighestLTVZeroBadDebtBP != 0 {
		t.Errorf("the only position has bad debt, so HighestLTVZeroBadDebtBP = %d, want 0", o.HighestLTVZeroBadDebtBP)
	}
}

func TestFR_BT_03_UnliquidatedUnderwaterPositionCountsShortfallAtMonOpen(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "50")}}
	in.MonOpen = price(t, "50")
	cfg := cfgWith(t, func(c *baselines.Config) { c.Gas = money(t, "1000000") })
	o := run(t, baselines.StrategyA, in, cfg)
	if o.FillCount != 0 || o.Unresolved != 1 {
		t.Fatalf("%s", sig(o))
	}
	wantMoney(t, "BadDebt", o.BadDebt, "1000") // 5000 - 80*50
}

func TestFR_BT_03_PeakQueueAndTotalsOverSeveralPositions(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Positions = []baselines.Position{pos(t, "p1", "80", "5000", 7500), pos(t, "p2", "80", "5000", 7500), pos(t, "p3", "80", "3000", 7500)}
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	if o.FillCount != 2 || o.PeakQueue != 2 {
		t.Fatalf("p3 (LTV 46.9%% at 80) must stay healthy: %s", sig(o))
	}
	wantQty(t, "FillVolume", o.FillVolume, "135.125")
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "810")
	if o.HighestLTVZeroBadDebtBP != 6250 {
		t.Errorf("HighestLTVZeroBadDebtBP = %d, want 6250 (largest initial LTV, no bad debt)", o.HighestLTVZeroBadDebtBP)
	}
}

func TestFR_BT_03_NoPositionsGivesZeroOutcome(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Positions = nil
	for _, s := range []baselines.Strategy{baselines.StrategyA, baselines.StrategyB, baselines.StrategyC, baselines.StrategyE} {
		o := run(t, s, in, baselines.DefaultConfig())
		if o.FillCount != 0 || o.PeakQueue != 0 || o.HighestLTVZeroBadDebtBP != 0 || !o.BadDebt.IsZero() || !o.BorrowerLoss.IsZero() || !o.ProviderPnL.IsZero() {
			t.Errorf("%s: %s", s, sig(o))
		}
	}
}

// ---- Baseline B (FR-BL-02, D-34) ----

func TestFR_BL_02_BlockedUntilOpenLiquidatesAtOpeningPrice(t *testing.T) {
	cfg := cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, 10000) })
	o := run(t, baselines.StrategyB, s1(t, flatCurve(t)), cfg)
	wantS1(t, o)
	if want := we.Sub(ws); o.TimeToResolution != want {
		t.Errorf("TimeToResolution = %s, want %s (Monday open minus Friday close)", o.TimeToResolution, want)
	}
}

func TestFR_BL_02_BlockedIgnoresTheWeekendPath(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "50")}} // path says 50, open says 80
	o := run(t, baselines.StrategyB, in, cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, 10000) }))
	wantS1(t, o)
	in.MonOpen = price(t, "100") // healthy at the open: nothing to liquidate
	if o := run(t, baselines.StrategyB, in, baselines.DefaultConfig()); o.FillCount != 0 {
		t.Errorf("healthy at the open yet liquidated: %s", sig(o))
	}
}

func TestD34_ParticipationRateScalesTheSoldSizeThroughTheCurve(t *testing.T) {
	// Seized value 5405. Step curve: 0bp below 2000, 100bp from 2000.
	cases := []struct {
		participation int64
		loss          string
		extra         time.Duration
	}{
		{10000, "459.05", 0},              // 5405 sold per slice: 100bp
		{4000, "459.05", 2 * time.Minute}, // 2162 per slice: 100bp, 3 slices
		{3000, "405", 3 * time.Minute},    // 1621.5 per slice: below the first point, 4 slices
		{1000, "405", 9 * time.Minute},    // 540.5 per slice, 10 slices
	}
	for _, tc := range cases {
		cfg := cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, tc.participation) })
		o := run(t, baselines.StrategyB, s1(t, stepCurve(t)), cfg)
		wantMoney(t, "BorrowerLoss", o.BorrowerLoss, tc.loss)
		if want := we.Sub(ws) + tc.extra; o.TimeToResolution != want {
			t.Errorf("participation %d: TimeToResolution = %s, want %s", tc.participation, o.TimeToResolution, want)
		}
	}
}

// ---- Baseline C (FR-BL-03) ----

func TestFR_BL_03_StaticCapReducesDebtToTheCap(t *testing.T) {
	cfg := cfgWith(t, func(c *baselines.Config) { c.StaticCapBP = bp(t, 5000) })
	o := run(t, baselines.StrategyC, s1(t, flatCurve(t)), cfg)
	// debt capped to 80*100*50% = 4000: LTV at 80 is 62.5%, healthy.
	if o.FillCount != 0 || !o.BadDebt.IsZero() {
		t.Errorf("%s", sig(o))
	}
}

func TestFR_BL_03_DefaultCapSixtyPercentLeavesExactlyLLTVHealthy(t *testing.T) {
	// cap 60% -> debt 4800 -> LTV 75% at price 80 equals the LLTV: healthy.
	o := run(t, baselines.StrategyC, s1(t, flatCurve(t)), baselines.DefaultConfig())
	if o.FillCount != 0 {
		t.Errorf("%s", sig(o))
	}
}

func TestFR_BL_03_CapAboveTheLTVLeavesPositionsUnchanged(t *testing.T) {
	cfg := cfgWith(t, func(c *baselines.Config) { c.StaticCapBP = bp(t, 6500) })
	o := run(t, baselines.StrategyC, s1(t, flatCurve(t)), cfg)
	// debt capped to 5200 (initial LTV 6500); at 80 the LTV is 81.25% > 75%.
	if o.FillCount != 1 {
		t.Fatalf("%s", sig(o))
	}
	wantMoney(t, "FillNotional", o.FillNotional, "5621.2") // min(6400, 5200*1.0810)
	if o.HighestLTVZeroBadDebtBP != 6500 {
		t.Errorf("HighestLTVZeroBadDebtBP = %d, want 6500 (capped initial LTV)", o.HighestLTVZeroBadDebtBP)
	}
	loose := cfgWith(t, func(c *baselines.Config) { c.StaticCapBP = bp(t, 9000) })
	c := run(t, baselines.StrategyC, s1(t, flatCurve(t)), loose)
	a := run(t, baselines.StrategyA, s1(t, flatCurve(t)), loose)
	c.Strategy = baselines.StrategyA
	if sig(c) != sig(a) {
		t.Errorf("C with a cap above every LTV must equal A:\n%s\n%s", sig(c), sig(a))
	}
	if run(t, baselines.StrategyC, s1(t, flatCurve(t)), loose).Strategy != baselines.StrategyC {
		t.Error("strategy label")
	}
}

// ---- Baseline E (FR-BL-08, D-34) ----

func TestFR_BL_08_ContinuousLiquidationAtTheFirstBreachInstant(t *testing.T) {
	o := run(t, baselines.StrategyE, s1(t, flatCurve(t)), baselines.DefaultConfig())
	wantS1(t, o)
	if want := sat12.Sub(ws); o.TimeToResolution != want {
		t.Errorf("TimeToResolution = %s, want %s (first breach minus Friday close)", o.TimeToResolution, want)
	}
}

func TestFR_BL_08_ContinuousLiquidatesEvenWhenThePriceRecovers(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = append(in.Path, baselines.PricePoint{At: sun12, Price: price(t, "100")})
	e := run(t, baselines.StrategyE, in, baselines.DefaultConfig())
	if e.FillCount != 1 || e.TimeToResolution != sat12.Sub(ws) {
		t.Errorf("E: %s", sig(e))
	}
	if a := run(t, baselines.StrategyA, in, baselines.DefaultConfig()); a.FillCount != 0 {
		t.Errorf("A must not liquidate: %s", sig(a))
	}
}

func TestFR_BL_08_TimeToResolutionIsTheLastLiquidation(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = append(in.Path, baselines.PricePoint{At: sun12, Price: price(t, "60")})
	in.Positions = []baselines.Position{pos(t, "p1", "80", "5000", 7500), pos(t, "p2", "80", "5000", 9000)}
	o := run(t, baselines.StrategyE, in, baselines.DefaultConfig())
	if o.FillCount != 2 || o.PeakQueue != 1 {
		t.Fatalf("p1 breaches at 80, p2 (LLTV 90%%) at 60: %s", sig(o))
	}
	if want := sun12.Sub(ws); o.TimeToResolution != want {
		t.Errorf("TimeToResolution = %s, want %s", o.TimeToResolution, want)
	}
	if o.BadDebt.Sign() <= 0 {
		t.Errorf("p2 is underwater at 60 (value 4800 < debt 5000) so bad debt must be positive: %s", o.BadDebt)
	}
}

func TestFR_BL_08_WithoutPerpReferenceIsNotFound(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = nil
	if _, err := baselines.Run(baselines.StrategyE, in, baselines.DefaultConfig()); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

// ---- Run contract ----

func TestFR_BL_07_RunRejectsBadArguments(t *testing.T) {
	good := s1(t, flatCurve(t))
	if _, err := baselines.Run(baselines.StrategyD, good, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("D via Run: %v", err)
	}
	if _, err := baselines.Run("Z", good, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("unknown strategy: %v", err)
	}
	if _, err := baselines.Run(baselines.StrategyA, good, baselines.Config{}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero config: %v", err)
	}
	bad := good
	bad.WindowEnd = bad.WindowStart
	if _, err := baselines.Run(baselines.StrategyA, bad, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("empty window: %v", err)
	}
	bad = good
	bad.FriClose = shared.Price{}
	if _, err := baselines.Run(baselines.StrategyA, bad, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid friday close: %v", err)
	}
	bad = good
	bad.MonOpen = shared.Price{}
	if _, err := baselines.Run(baselines.StrategyB, bad, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid monday open: %v", err)
	}
	bad = good
	bad.Curve = baselines.Input{}.Curve
	if _, err := baselines.Run(baselines.StrategyA, bad, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero curve: %v", err)
	}
}

func TestFR_BL_07_RunsAreDeterministicAndDoNotMutateTheInput(t *testing.T) {
	in := s1(t, stepCurve(t))
	before := in.Positions[0].Debt.String() + in.Positions[0].Quantity.String()
	pathLen := len(in.Path)
	for _, s := range []baselines.Strategy{baselines.StrategyA, baselines.StrategyB, baselines.StrategyC, baselines.StrategyE} {
		first := sig(run(t, s, in, baselines.DefaultConfig()))
		for i := 0; i < 3; i++ {
			if again := sig(run(t, s, in, baselines.DefaultConfig())); again != first {
				t.Fatalf("%s run %d differs:\n%s\n%s", s, i, first, again)
			}
		}
	}
	if after := in.Positions[0].Debt.String() + in.Positions[0].Quantity.String(); after != before || len(in.Path) != pathLen {
		t.Error("Run modified its input")
	}
}
