package baselines_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// guard turns a panic (the stubs panic "unimplemented") into a test failure.
func guard(t *testing.T) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}

var mon08 = time.Date(2026, 2, 9, 8, 0, 0, 0, time.UTC) // after the feed resumed (01:00Z), before the open (14:30Z)

// between fails unless lo <= got <= hi (the restore-to-target arithmetic rounds at the micro).
func between(t *testing.T, label string, got shared.Money, lo, hi string) {
	t.Helper()
	if got.Cmp(money(t, lo)) < 0 || got.Cmp(money(t, hi)) > 0 {
		t.Errorf("%s = %s, want within [%s, %s]", label, got, lo, hi)
	}
}

func strip(o baselines.Outcome) string { o.Strategy = ""; return sig(o) }

// ---- D-94 (3): A runs continuously from feed resumption ----

func TestD94_ADecidesAtEveryPathPointAfterTheFeedResumes(t *testing.T) {
	defer guard(t)
	// Healthy when the feed resumes (price 100), breached at 08:00Z Monday (price 80), before the open.
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: mon08, Price: price(t, "80")}}
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	if o.FillCount != 1 || o.Unresolved != 0 {
		t.Fatalf("A must catch the breach after resumption: %s", sig(o))
	}
	if want := mon08.Sub(ws); o.TimeToResolution != want {
		t.Errorf("TimeToResolution = %s, want %s (the path point of the breach minus the Friday close)", o.TimeToResolution, want)
	}
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "405")
}

func TestD94_ADecidesAtAPathPointExactlyAtTheWindowEnd(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: we, Price: price(t, "80")}}
	if o := run(t, baselines.StrategyA, in, baselines.DefaultConfig()); o.FillCount != 1 || o.TimeToResolution != we.Sub(ws) {
		t.Errorf("a point at the Monday open is a decision instant: %s", sig(o))
	}
	in.Path[1].At = we.Add(time.Second)
	if o := run(t, baselines.StrategyA, in, baselines.DefaultConfig()); o.FillCount != 0 {
		t.Errorf("a point after the window end is not a decision instant: %s", sig(o))
	}
}

func TestD94_AIgnoresBreachesThatHealedBeforeTheFeedResumed(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "80")}, {At: sun12, Price: price(t, "100")}}
	if o := run(t, baselines.StrategyA, in, baselines.DefaultConfig()); o.FillCount != 0 || o.Unresolved != 0 {
		t.Errorf("A is frozen until Sunday 20:00 ET: %s", sig(o))
	}
}

func TestD94_AEqualsEWhenTheWholePathLiesAfterTheResumption(t *testing.T) {
	defer guard(t)
	in := s1(t, stepCurve(t))
	in.Path = []baselines.PricePoint{{At: resume.Add(time.Hour), Price: price(t, "80")}, {At: mon08, Price: price(t, "60")}}
	in.Positions = []baselines.Position{pos(t, "p1", "80", "5000", 7500), pos(t, "p2", "80", "4000", 7500)}
	a := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	e := run(t, baselines.StrategyE, in, baselines.DefaultConfig())
	if strip(a) != strip(e) {
		t.Errorf("A and E see the same points after resumption and must agree:\nA %s\nE %s", sig(a), sig(e))
	}
	if a.FillCount != 2 {
		t.Errorf("p1 breaches at 80, p2 at 60: %s", sig(a))
	}
}

func TestD94_AEvaluatesEachPositionOnce(t *testing.T) {
	defer guard(t)
	// The liquidator walks away at the resume price (gas above the bonus); a lower price later is not retried.
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "80")}, {At: mon08, Price: price(t, "60")}}
	cfg := cfgWith(t, func(c *baselines.Config) { c.Gas = money(t, "1000000") })
	o := run(t, baselines.StrategyA, in, cfg)
	if o.FillCount != 0 || o.Unresolved != 1 {
		t.Errorf("%s", sig(o))
	}
}

// ---- D-94 (1-2): one trigger for every strategy ----

func TestD94_EveryStrategyUsesTheStrictTrigger(t *testing.T) {
	defer guard(t)
	// 80 tokens at 80 are worth 6400; 75% of that is exactly 4800.
	for _, s := range []baselines.Strategy{baselines.StrategyA, baselines.StrategyAPartial, baselines.StrategyB, baselines.StrategyE} {
		in := s1(t, flatCurve(t))
		cfg := cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, 10000) })
		in.Positions = []baselines.Position{pos(t, "edge", "80", "4800", 7500)}
		if o := run(t, s, in, cfg); o.FillCount != 0 || o.Unresolved != 0 {
			t.Errorf("%s: a position at exactly its LLTV was acted on: %s", s, sig(o))
		}
		in.Positions = []baselines.Position{pos(t, "over", "80", "4800.000001", 7500)}
		if o := run(t, s, in, cfg); o.FillCount < 1 {
			t.Errorf("%s: a position just above its LLTV was not liquidated: %s", s, sig(o))
		}
	}
}

func TestD94_InputFromWeekendMatchesTheFacilityScenarioPositionsOnEveryRealWeekend(t *testing.T) {
	defer guard(t)
	dir := filepath.Join(repoRoot, "testdata", "weekends")
	all, err := runner.LoadWeekendsFile(filepath.Join(dir, "weekends.csv"))
	if err != nil {
		t.Fatal(err)
	}
	pf, err := runner.LoadPositionsFile(filepath.Join(dir, "positions.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	opts := runner.DefaultBuildOptions()
	derived, err := runner.DerivePositions(pf, opts.LTV)
	if err != nil {
		t.Fatal(err)
	}
	lltv := map[string]shared.BasisPoints{}
	for _, m := range pf.Markets {
		lltv[m.ID] = m.MaxLTV
	}
	checked := 0
	for _, w := range all {
		if !w.HasPerp {
			continue
		}
		path, err := runner.LoadPerpPathFile(filepath.Join(dir, "paths", w.Symbol+"_"+w.FriDate.Format("2006-01-02")+".csv"))
		if err != nil {
			t.Fatal(err)
		}
		var mine []runner.BucketPosition
		for _, b := range derived {
			if b.Asset == w.Symbol {
				mine = append(mine, b)
			}
		}
		sc, err := runner.BuildScenario(w, path, pf, opts)
		if err != nil {
			t.Fatalf("%s %s: %v", w.Symbol, w.FriDate, err)
		}
		in, err := baselines.InputFromWeekend(w, path, mine, lltv, flatCurve(t))
		if err != nil {
			t.Fatalf("%s %s: %v", w.Symbol, w.FriDate, err)
		}
		if len(sc.Positions) != len(in.Positions) || len(mine) != len(in.Positions) {
			t.Fatalf("%s %s: %d scenario positions, %d input positions", w.Symbol, w.FriDate, len(sc.Positions), len(in.Positions))
		}
		for i, sp := range sc.Positions {
			ip := in.Positions[i]
			if sp.Collateral != ip.Quantity.String() || sp.Debt != ip.Debt.String() || sp.LLTVBP != ip.LLTV.Value() {
				t.Errorf("%s %s position %d: scenario {%s %s %d} vs baseline {%s %s %d}", w.Symbol, w.FriDate, i,
					sp.Collateral, sp.Debt, sp.LLTVBP, ip.Quantity, ip.Debt, ip.LLTV.Value())
			}
		}
		checked++
	}
	if checked < 100 {
		t.Errorf("only %d real weekends checked", checked)
	}
}

// ---- D-94 (4): borrower loss ----

func TestD94_BorrowerLossIsThePenaltyOnlyForACAndE(t *testing.T) {
	defer guard(t)
	cfg := cfgWith(t, func(c *baselines.Config) { c.StaticCapBP = bp(t, 10000) }) // C = A: a cap at 100% protects nothing
	for _, s := range []baselines.Strategy{baselines.StrategyA, baselines.StrategyC, baselines.StrategyE} {
		o := run(t, s, s1(t, stepCurve(t)), cfg)
		if o.FillCount != 1 {
			t.Fatalf("%s: %s", s, sig(o))
		}
		wantMoney(t, string(s)+" BorrowerLoss", o.BorrowerLoss, "405")
		wantMoney(t, string(s)+" ProviderPnL", o.ProviderPnL, "350.95") // proceeds 5350.95 - repaid 5000: slippage is the provider's cost
		wantMoney(t, string(s)+" FillNotional", o.FillNotional, "5350.95")
	}
}

func TestD94_BBorrowerLossKeepsTheSlippage(t *testing.T) {
	defer guard(t)
	// B sells into the market on the borrower's behalf: loss = penalty 405 + slippage 54.05.
	cfg := cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, 10000) })
	o := run(t, baselines.StrategyB, s1(t, stepCurve(t)), cfg)
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "459.05")
	wantMoney(t, "ProviderPnL", o.ProviderPnL, "350.95")
}

// ---- D-94 (6): hedging sweep ----

func TestD94_DefaultHedgeSweepIs0_50_150(t *testing.T) {
	defer guard(t)
	got := baselines.DefaultHedgeSweep()
	if len(got) != 3 || got[0].Value() != 0 || got[1].Value() != 50 || got[2].Value() != 150 {
		t.Fatalf("DefaultHedgeSweep() = %v, want 0, 50, 150", got)
	}
}

func TestD94_HedgeSweepChangesOnlyProviderPnL(t *testing.T) {
	defer guard(t)
	rows, err := baselines.HedgeSweep(context.Background(), s1(t, flatCurve(t)), baselines.DefaultConfig(), baselines.DefaultHedgeSweep())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("%d rows", len(rows))
	}
	wantPnL := []string{"405", "377.975", "323.925"} // 405 - floor(5405 * 0, 0.5%, 1.5%)
	for i, r := range rows {
		if r.HedgeCostBP.Value() != []int64{0, 50, 150}[i] || len(r.Outcomes) != 5 {
			t.Fatalf("row %d: hedge %d, %d outcomes", i, r.HedgeCostBP.Value(), len(r.Outcomes))
		}
		a := r.Outcomes[0]
		if a.Strategy != baselines.StrategyA {
			t.Fatalf("row %d first outcome %s", i, a.Strategy)
		}
		wantMoney(t, "A ProviderPnL", a.ProviderPnL, wantPnL[i])
		wantMoney(t, "A BorrowerLoss", a.BorrowerLoss, "405")
		wantMoney(t, "A FillNotional", a.FillNotional, "5405")
		single := run(t, baselines.StrategyA, s1(t, flatCurve(t)), cfgWith(t, func(c *baselines.Config) { c.HedgeCostBP = r.HedgeCostBP }))
		if sig(single) != sig(a) {
			t.Errorf("row %d differs from Run with HedgeCostBP %d:\n%s\n%s", i, r.HedgeCostBP.Value(), sig(single), sig(a))
		}
	}
}

func TestD94_HedgeSweepRecomputesTheFacilityProviderPnL(t *testing.T) {
	defer guard(t)
	sc := loadScenario(t, "02_moderate_shock.yaml")
	in := baselines.Input{Name: sc.Name, Symbol: "TSLAx", Scenario: sc, Root: repoRoot}
	rows, err := baselines.HedgeSweep(context.Background(), in, baselines.DefaultConfig(), baselines.DefaultHedgeSweep())
	if err != nil {
		t.Fatal(err)
	}
	d := func(r baselines.HedgeRow) baselines.Outcome {
		for _, o := range r.Outcomes {
			if o.Strategy == baselines.StrategyD {
				return o
			}
		}
		t.Fatal("no D outcome")
		return baselines.Outcome{}
	}
	base := d(rows[0])
	if base.FillCount == 0 {
		t.Fatalf("D filled nothing: %s", sig(base))
	}
	for i, h := range []int64{0, 50, 150} {
		got := d(rows[i])
		if !got.BorrowerLoss.Equal(base.BorrowerLoss) || !got.FillNotional.Equal(base.FillNotional) {
			t.Errorf("hedge %d changed the borrower loss or the volume: %s", h, sig(got))
		}
		hedge, err := base.FillNotional.ScaleBP(bp(t, h), shared.RoundDown)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := base.ProviderPnL.Sub(hedge)
		if !got.ProviderPnL.Equal(want) {
			t.Errorf("hedge %d: ProviderPnL %s, want %s", h, got.ProviderPnL, want)
		}
	}
}

func TestD94_HedgeSweepRejectsAnEmptyListAndABadConfig(t *testing.T) {
	defer guard(t)
	if _, err := baselines.HedgeSweep(context.Background(), s1(t, flatCurve(t)), baselines.DefaultConfig(), nil); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("empty list: %v", err)
	}
	if _, err := baselines.HedgeSweep(context.Background(), s1(t, flatCurve(t)), baselines.Config{}, baselines.DefaultHedgeSweep()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero config: %v", err)
	}
}

// ---- D-96, FR-BL-10: Baseline A-partial ----

func TestD96_DefaultTargetBufferIs500AndIsValidated(t *testing.T) {
	defer guard(t)
	c := baselines.DefaultConfig()
	if c.TargetBufferBP.Value() != 500 {
		t.Errorf("TargetBufferBP = %d, want 500", c.TargetBufferBP.Value())
	}
	c.TargetBufferBP = bp(t, 10000)
	if err := c.Validate(); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("a buffer of 100%% must be invalid: %v", err)
	}
	c.TargetBufferBP = bp(t, 0)
	if err := c.Validate(); err != nil {
		t.Errorf("a zero buffer restores to the LLTV and is valid: %v", err)
	}
}

func TestFR_BL_10_PartialRestoresTheTargetAtMorphosLIF(t *testing.T) {
	defer guard(t)
	// 80 tokens at 80 (6400), debt 5000, LLTV 75%, LIF 1.081, target 70%:
	// repaid R = (5000 - 0.7*6400) / (1 - 0.7*1.081) = 2137.28, seized 1.081*R = 2310.40 USD, penalty 0.081*R = 173.12.
	o := run(t, baselines.StrategyAPartial, s1(t, flatCurve(t)), baselines.DefaultConfig())
	if o.FillCount != 1 || o.PeakQueue != 1 || o.Unresolved != 0 || o.Unavailable != "" {
		t.Fatalf("%s", sig(o))
	}
	between(t, "DebtRepaid", o.DebtRepaid, "2137.27", "2137.29")
	between(t, "BorrowerLoss", o.BorrowerLoss, "173.11", "173.13")
	between(t, "FillVolumeUSD", o.FillVolumeUSD, "2310.39", "2310.41")
	wantMoney(t, "BadDebt", o.BadDebt, "0")
	if o.TimeToResolution != resume.Sub(ws) {
		t.Errorf("TimeToResolution = %s, want %s (A's continuous mechanics start at the resumption)", o.TimeToResolution, resume.Sub(ws))
	}
	if len(o.Positions) != 1 {
		t.Fatalf("%d position rows", len(o.Positions))
	}
	p := o.Positions[0]
	if p.Status != runner.PositionLiquidated || p.LTVAtOpenBP < 6999 || p.LTVAtOpenBP > 7000 {
		t.Errorf("status %s, LTV at open %d, want liquidated and restored to 70%% (6999..7000)", p.Status, p.LTVAtOpenBP)
	}
	if p.Quantity.Cmp(qty(t, "28.87")) < 0 || p.Quantity.Cmp(qty(t, "28.89")) > 0 {
		t.Errorf("quantity %s, want about 28.88 tokens", p.Quantity)
	}
}

func TestFR_BL_10_PartialBufferChangesTheTarget(t *testing.T) {
	defer guard(t)
	// Buffer 1000: target 65%: R = (5000 - 0.65*6400) / (1 - 0.65*1.081) = 2824.95. Buffer 0: target 75%: R = 1056.8.
	for _, tc := range []struct {
		buffer int64
		lo, hi string
	}{{1000, "2824.9", "2825.1"}, {0, "1056.7", "1056.9"}} {
		cfg := cfgWith(t, func(c *baselines.Config) { c.TargetBufferBP = bp(t, tc.buffer) })
		o := run(t, baselines.StrategyAPartial, s1(t, flatCurve(t)), cfg)
		between(t, "DebtRepaid", o.DebtRepaid, tc.lo, tc.hi)
	}
}

func TestFR_BL_10_UnderwaterPositionIsLiquidatedInFullLikeA(t *testing.T) {
	defer guard(t)
	// Restoring is impossible when the collateral is worth less than the debt: full liquidation, exactly A.
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "50")}}
	in.MonOpen = price(t, "50")
	a := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	p := run(t, baselines.StrategyAPartial, in, baselines.DefaultConfig())
	if strip(a) != strip(p) {
		t.Errorf("A-partial must equal A when restoring is impossible:\nA         %s\nA-partial %s", sig(a), sig(p))
	}
	wantMoney(t, "BadDebt", p.BadDebt, "1299.72248")
}

func TestFR_BL_10_PartialLiquidatesAgainWhenThePriceFallsFurther(t *testing.T) {
	defer guard(t)
	// After the first partial liquidation at 80 (LTV 70%), the price falls to 60: LTV 93%, restoring is impossible
	// (it needs more collateral than is left), so the second liquidation is a full one that leaves bad debt.
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "80")}, {At: mon08, Price: price(t, "60")}}
	in.MonOpen = price(t, "60")
	o := run(t, baselines.StrategyAPartial, in, baselines.DefaultConfig())
	if o.FillCount != 2 {
		t.Fatalf("%s", sig(o))
	}
	if want := mon08.Sub(ws); o.TimeToResolution != want {
		t.Errorf("TimeToResolution = %s, want %s", o.TimeToResolution, want)
	}
	if o.BadDebt.Sign() <= 0 {
		t.Errorf("the second, full liquidation leaves bad debt: %s", o.BadDebt)
	}
}

func TestFR_BL_10_PartialDoesNotRepeatOnARestoredPosition(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "80")}, {At: sun12, Price: price(t, "80")}, {At: mon08, Price: price(t, "80")}}
	if o := run(t, baselines.StrategyAPartial, in, baselines.DefaultConfig()); o.FillCount != 1 {
		t.Errorf("a position restored to 70%% at an unchanged price is healthy: %s", sig(o))
	}
}

func TestFR_BL_10_PartialSeesBreachesAfterTheResumptionLikeA(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: mon08, Price: price(t, "80")}}
	o := run(t, baselines.StrategyAPartial, in, baselines.DefaultConfig())
	if o.FillCount != 1 || o.TimeToResolution != mon08.Sub(ws) {
		t.Errorf("%s", sig(o))
	}
}

func TestFR_BL_10_PartialWalksAwayWhenTheLiquidatorCannotProfit(t *testing.T) {
	defer guard(t)
	cfg := cfgWith(t, func(c *baselines.Config) { c.Gas = money(t, "1000000") })
	o := run(t, baselines.StrategyAPartial, s1(t, flatCurve(t)), cfg)
	if o.FillCount != 0 || o.Unresolved != 1 {
		t.Errorf("%s", sig(o))
	}
}

func TestFR_BL_10_RunAllIncludesPartialInOrder(t *testing.T) {
	defer guard(t)
	outs, err := baselines.RunAll(context.Background(), s1(t, stepCurve(t)), baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(outs) != 5 || outs[1].Strategy != baselines.StrategyAPartial {
		t.Fatalf("outcomes %d, second %q", len(outs), outs[1].Strategy)
	}
	if sig(run(t, baselines.StrategyAPartial, s1(t, stepCurve(t)), baselines.DefaultConfig())) != sig(outs[1]) {
		t.Error("RunAll differs from Run for A-partial")
	}
}

// ---- D-97, FR-BL-11: metrics ----

func TestFR_BL_11_FillVolumeIsInUSDAndBorrowerLossPerDollarRepaid(t *testing.T) {
	defer guard(t)
	o := run(t, baselines.StrategyA, s1(t, stepCurve(t)), baselines.DefaultConfig())
	wantMoney(t, "FillVolumeUSD", o.FillVolumeUSD, "5405") // seized value at the reference price, not the proceeds 5350.95
	wantMoney(t, "DebtRepaid", o.DebtRepaid, "5000")
	if o.LossPerRepaidBP != 810 { // 405 / 5000
		t.Errorf("LossPerRepaidBP = %d, want 810", o.LossPerRepaidBP)
	}
	cfg := cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, 10000) })
	b := run(t, baselines.StrategyB, s1(t, stepCurve(t)), cfg)
	wantMoney(t, "B FillVolumeUSD", b.FillVolumeUSD, "5405")
	if b.LossPerRepaidBP != 918 { // floor(459.05 / 5000 * 10000)
		t.Errorf("B LossPerRepaidBP = %d, want 918", b.LossPerRepaidBP)
	}
}

func TestFR_BL_11_NoLiquidationGivesZeroUSDMetrics(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Positions = []baselines.Position{pos(t, "p", "80", "3000", 7500)}
	for _, s := range []baselines.Strategy{baselines.StrategyA, baselines.StrategyAPartial, baselines.StrategyB, baselines.StrategyC, baselines.StrategyE} {
		o := run(t, s, in, baselines.DefaultConfig())
		if !o.FillVolumeUSD.IsValid() || !o.FillVolumeUSD.IsZero() || !o.DebtRepaid.IsValid() || !o.DebtRepaid.IsZero() || o.LossPerRepaidBP != 0 ||
			!o.UnresolvedExposure.IsValid() || !o.UnresolvedExposure.IsZero() {
			t.Errorf("%s: %+v", s, o)
		}
	}
}

func TestFR_BL_11_TotalsOverSeveralPositions(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Positions = []baselines.Position{pos(t, "p1", "80", "5000", 7500), pos(t, "p2", "80", "5000", 7500), pos(t, "p3", "80", "3000", 7500)}
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	wantMoney(t, "FillVolumeUSD", o.FillVolumeUSD, "10810")
	wantMoney(t, "DebtRepaid", o.DebtRepaid, "10000")
	if o.LossPerRepaidBP != 810 {
		t.Errorf("LossPerRepaidBP = %d", o.LossPerRepaidBP)
	}
}

func TestFR_BL_11_UnresolvedExposureIsDebtTimesHoursFromTheTrigger(t *testing.T) {
	defer guard(t)
	// The liquidator walks away at the resumption (Mon 01:00Z); the open is 13.5 hours later: 5000 x 13.5 = 67500 USD-hours.
	cfg := cfgWith(t, func(c *baselines.Config) { c.Gas = money(t, "1000000") })
	o := run(t, baselines.StrategyA, s1(t, flatCurve(t)), cfg)
	if o.Unresolved != 1 {
		t.Fatalf("%s", sig(o))
	}
	wantMoney(t, "UnresolvedExposure", o.UnresolvedExposure, "67500")
	if len(o.Positions) != 1 {
		t.Fatalf("%d rows", len(o.Positions))
	}
	p := o.Positions[0]
	if p.Status != runner.PositionUnresolved || !p.TriggerAt.Equal(resume) || p.LTVAtOpenBP != 7812 { // 5000 / 6400 = 78.125%
		t.Errorf("status %s trigger %s LTV at open %d, want unresolved at the resumption with 7812", p.Status, p.TriggerAt, p.LTVAtOpenBP)
	}
	wantMoney(t, "row Exposure", p.Exposure, "67500")
	wantMoney(t, "row DebtAtOpen", p.DebtAtOpen, "5000")
	// E sees the breach at Saturday 12:00Z, which is 50.5 hours before the open at Monday 14:30Z.
	e := run(t, baselines.StrategyE, s1(t, flatCurve(t)), cfg)
	wantMoney(t, "E UnresolvedExposure", e.UnresolvedExposure, "252500") // 5000 x (Mon 14:30Z - Sat 12:00Z = 50.5 h)
}

func TestFR_BL_11_PerPositionBreakdownOfALiquidation(t *testing.T) {
	defer guard(t)
	in := s1(t, stepCurve(t))
	in.Positions = []baselines.Position{pos(t, "p1", "80", "5000", 7500), pos(t, "p3", "80", "3000", 7500)}
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	if len(o.Positions) != 2 || o.Positions[0].ID != "p1" || o.Positions[1].ID != "p3" {
		t.Fatalf("rows %+v, want p1 then p3 in input order", o.Positions)
	}
	p := o.Positions[0]
	if p.Market != "m" || p.LTVBeforeBP != 6250 || !p.TriggerAt.Equal(resume) || p.Status != runner.PositionLiquidated {
		t.Errorf("p1: %+v", p)
	}
	wantQty(t, "p1 Quantity", p.Quantity, "67.5625")
	if !p.Price.Equal(price(t, "80")) {
		t.Errorf("p1 Price = %s, want the reference price 80", p.Price)
	}
	wantMoney(t, "p1 Penalty", p.Penalty, "405")
	wantMoney(t, "p1 Slippage", p.Slippage, "54.05") // the liquidator's cost, shown beside the penalty
	wantMoney(t, "p1 BadDebt", p.BadDebt, "0")
	wantMoney(t, "p1 DebtAtOpen", p.DebtAtOpen, "0")
	wantMoney(t, "p1 Exposure", p.Exposure, "0")
	if p.LTVAtOpenBP != 0 {
		t.Errorf("p1 LTVAtOpenBP = %d, want 0 (no debt left)", p.LTVAtOpenBP)
	}
	h := o.Positions[1]
	if h.Status != runner.PositionHealthy || !h.TriggerAt.IsZero() || !h.Quantity.IsZero() || h.LTVBeforeBP != 3750 || h.LTVAtOpenBP != 4687 {
		t.Errorf("p3: %+v, want healthy, untriggered, LTV 3750 before and 4687 (3000/6400) at the open", h)
	}
	wantMoney(t, "p3 Penalty", h.Penalty, "0")
	wantMoney(t, "p3 Slippage", h.Slippage, "0")
	wantMoney(t, "p3 DebtAtOpen", h.DebtAtOpen, "3000")
}

func TestFR_BL_11_PerPositionTriggerTimeFollowsTheStrategy(t *testing.T) {
	defer guard(t)
	cfg := cfgWith(t, func(c *baselines.Config) { c.ParticipationBP = bp(t, 10000) })
	for _, tc := range []struct {
		s    baselines.Strategy
		want time.Time
	}{{baselines.StrategyA, resume}, {baselines.StrategyB, we}, {baselines.StrategyE, sat12}} {
		o := run(t, tc.s, s1(t, flatCurve(t)), cfg)
		if len(o.Positions) != 1 || !o.Positions[0].TriggerAt.Equal(tc.want) {
			t.Errorf("%s: %+v, want the trigger at %s", tc.s, o.Positions, tc.want)
		}
	}
}

func TestFR_BL_11_UnderwaterRowCarriesTheBadDebt(t *testing.T) {
	defer guard(t)
	in := s1(t, flatCurve(t))
	in.Path = []baselines.PricePoint{{At: ws, Price: price(t, "100")}, {At: sat12, Price: price(t, "50")}}
	in.MonOpen = price(t, "50")
	o := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	if len(o.Positions) != 1 {
		t.Fatal("rows")
	}
	wantMoney(t, "row BadDebt", o.Positions[0].BadDebt, "1299.72248")
	wantMoney(t, "row Penalty", o.Positions[0].Penalty, "299.72248")
}

// ---- D-94 (5), D-97: the facility outcome ----

func TestD94_FacilityOutcomeCountsUnresolvedPositionsAndExposure(t *testing.T) {
	defer guard(t)
	res := &runner.Result{Start: ws, End: we, Metrics: runner.Metrics{
		BadDebt: shared.ZeroMoney(), FillCount: 3, FillVolume: qty(t, "3"), FillNotional: money(t, "10000"), FillVolumeUSD: money(t, "9500"),
		AvgDiscountBP: 500, PeakQueue: map[string]int{"TSLAx": 2}, HighestLTVZeroBadDebtBP: 6000,
		Positions: []runner.PositionReport{
			{ID: "a", Status: runner.PositionLiquidated, LTVAtOpenBP: 7000, Exposure: shared.ZeroMoney()},
			{ID: "b", Status: runner.PositionUnresolved, LTVAtOpenBP: 8100, Exposure: money(t, "1234.5")},
			{ID: "c", Status: runner.PositionHealthy, Exposure: shared.ZeroMoney()},
			{ID: "d", Status: runner.PositionUnresolved, LTVAtOpenBP: 7600, Exposure: money(t, "100.25")},
		},
	}}
	o, err := baselines.FacilityOutcome(res, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if o.Unresolved != 2 {
		t.Errorf("Unresolved = %d, want 2 (the positions still above their LLTV at the open)", o.Unresolved)
	}
	wantMoney(t, "UnresolvedExposure", o.UnresolvedExposure, "1334.75")
	wantMoney(t, "FillVolumeUSD", o.FillVolumeUSD, "9500")
	wantMoney(t, "DebtRepaid", o.DebtRepaid, "10000")
	if o.LossPerRepaidBP != 526 { // BorrowerLoss 526.315789 per 10000 repaid
		t.Errorf("LossPerRepaidBP = %d, want 526", o.LossPerRepaidBP)
	}
	if len(o.Positions) != 4 || o.Positions[1].ID != "b" || o.Positions[1].LTVAtOpenBP != 8100 {
		t.Errorf("Positions = %+v, want the runner's rows", o.Positions)
	}
}

func TestD94_FacilityOutcomeWithoutPositionsHasNoUnresolved(t *testing.T) {
	defer guard(t)
	res := &runner.Result{Start: ws, End: we, Metrics: runner.Metrics{
		BadDebt: shared.ZeroMoney(), FillVolume: qty(t, "0"), FillNotional: shared.ZeroMoney(), FillVolumeUSD: shared.ZeroMoney(), PeakQueue: map[string]int{},
	}}
	o, err := baselines.FacilityOutcome(res, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if o.Unresolved != 0 || !o.UnresolvedExposure.IsZero() || o.LossPerRepaidBP != 0 || !o.DebtRepaid.IsZero() {
		t.Errorf("%+v", o)
	}
}

func TestD94_RunFacilityReportsARequestReturnedToTheVenue(t *testing.T) {
	defer guard(t)
	in := baselines.Input{Scenario: loadScenario(t, "l16/returned_to_venue.yaml"), Root: repoRoot}
	o, err := baselines.RunFacility(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if o.Unresolved != 1 || o.FillCount != 0 {
		t.Fatalf("Unresolved %d FillCount %d, want 1 and 0 (the request went back to the venue with LTV 7812 > 7500)", o.Unresolved, o.FillCount)
	}
	wantMoney(t, "UnresolvedExposure", o.UnresolvedExposure, "252083.333333")
	if len(o.Positions) != 1 || o.Positions[0].Status != runner.PositionUnresolved || o.Positions[0].LTVAtOpenBP != 7812 {
		t.Errorf("Positions = %+v", o.Positions)
	}
	if o.LossPerRepaidBP != 0 || !o.DebtRepaid.IsZero() {
		t.Errorf("nothing repaid: %+v", o)
	}
}

func TestFR_LIQ_16_RunFacilityRestoresToTheTargetAndReportsUSDVolume(t *testing.T) {
	defer guard(t)
	in := baselines.Input{Scenario: loadScenario(t, "l16/restore_sizing.yaml"), Root: repoRoot}
	o, err := baselines.RunFacility(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if o.FillCount != 1 || o.Unresolved != 0 {
		t.Fatalf("%s", sig(o))
	}
	wantQty(t, "FillVolume", o.FillVolume, "26")
	wantMoney(t, "FillVolumeUSD", o.FillVolumeUSD, "1976")
	wantMoney(t, "DebtRepaid", o.DebtRepaid, "1976")
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "104") // floor(1976 * 500 / 9500)
	if o.LossPerRepaidBP != 526 {
		t.Errorf("LossPerRepaidBP = %d, want 526 (104 / 1976)", o.LossPerRepaidBP)
	}
	if len(o.Positions) != 1 || o.Positions[0].Status != runner.PositionLiquidated || o.Positions[0].LTVAtOpenBP != 7000 {
		t.Errorf("Positions = %+v, want one liquidated position restored to 7000", o.Positions)
	}
}

func TestD97_FacilityPositionRowsOfTheModerateShock(t *testing.T) {
	defer guard(t)
	in := baselines.Input{Scenario: loadScenario(t, "02_moderate_shock.yaml"), Root: repoRoot}
	o, err := baselines.RunFacility(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Positions) != 3 || o.Unresolved != 0 {
		t.Fatalf("%d rows, unresolved %d", len(o.Positions), o.Unresolved)
	}
	trigger := time.Date(2026, 2, 7, 12, 5, 0, 0, time.UTC)
	for _, p := range o.Positions {
		if p.Status != runner.PositionLiquidated || p.LTVBeforeBP != 7500 || !p.TriggerAt.Equal(trigger) {
			t.Errorf("%+v", p)
		}
		if p.Quantity.IsZero() || p.Penalty.Sign() <= 0 || !p.Slippage.IsZero() || !p.Price.Equal(price(t, "92")) {
			t.Errorf("%s: quantity %s penalty %s slippage %s price %s, want a partial sale at reference 92 with a discount cost and no impact", p.ID, p.Quantity, p.Penalty, p.Slippage, p.Price)
		}
		// D-95: restored to LLTV 80% - 5% = 75%: at most 7500 after the sale, never far below it.
		if p.LTVAtOpenBP < 7499 || p.LTVAtOpenBP > 7500 {
			t.Errorf("%s: LTV at open %d, want 7499..7500 (restored to 75%%)", p.ID, p.LTVAtOpenBP)
		}
		if p.Quantity.Cmp(qty(t, "30")) >= 0 {
			t.Errorf("%s: sold %s of the 40 collateral tokens, want less than the 30 requested (restore sizing)", p.ID, p.Quantity)
		}
	}
}

func TestD97_QuietScenarioPositionRowsAreHealthy(t *testing.T) {
	defer guard(t)
	in := baselines.Input{Scenario: loadScenario(t, "01_quiet_weekend.yaml"), Root: repoRoot}
	o, err := baselines.RunFacility(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Positions) == 0 || o.Unresolved != 0 {
		t.Fatalf("%d rows, unresolved %d", len(o.Positions), o.Unresolved)
	}
	for _, p := range o.Positions {
		if p.Status != runner.PositionHealthy {
			t.Errorf("%+v", p)
		}
	}
}

// ---- D-99: COIN and MSTR without a depth curve ----

func TestD99_InputFromWeekendCoversCOINAndMSTR(t *testing.T) {
	defer guard(t)
	dir := filepath.Join(repoRoot, "testdata")
	all, err := runner.LoadWeekendsFile(filepath.Join(dir, "coin_mstr", "weekends.csv"))
	if err != nil {
		t.Fatal(err)
	}
	pf, err := runner.LoadPositionsFile(filepath.Join(dir, "weekends", "positions.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	derived, err := runner.DerivePositions(pf, config.Default().Backtest.LTV)
	if err != nil {
		t.Fatal(err)
	}
	lltv := map[string]shared.BasisPoints{}
	for _, m := range pf.Markets {
		lltv[m.ID] = m.MaxLTV
	}
	seen := map[string]bool{}
	for _, w := range all {
		if !w.HasPerp || seen[w.Symbol] {
			continue
		}
		seen[w.Symbol] = true
		path, err := runner.LoadPerpPathFile(filepath.Join(dir, "coin_mstr", "paths", w.Symbol+"_"+w.FriDate.Format("2006-01-02")+".csv"))
		if err != nil {
			t.Fatal(err)
		}
		var mine []runner.BucketPosition
		for _, b := range derived {
			if b.Asset == w.Symbol {
				mine = append(mine, b)
			}
		}
		if len(mine) == 0 {
			t.Fatalf("%s: positions.yaml has no stylized %s totals", w.Symbol, w.Symbol)
		}
		in, err := baselines.InputFromWeekend(w, path, mine, lltv, flatCurve(t))
		if err != nil {
			t.Fatalf("%s: %v", w.Symbol, err)
		}
		outs, err := baselines.RunAll(context.Background(), in, baselines.DefaultConfig())
		if err != nil || len(outs) != 5 {
			t.Fatalf("%s: RunAll %d outcomes, %v", w.Symbol, len(outs), err)
		}
		for _, o := range outs {
			if o.Unavailable != "" || len(o.Positions) != len(mine) {
				t.Errorf("%s %s: unavailable %q, %d rows for %d positions", w.Symbol, o.Strategy, o.Unavailable, len(o.Positions), len(mine))
			}
		}
	}
	if !seen["COIN"] || !seen["MSTR"] {
		t.Errorf("symbols covered: %v", seen)
	}
}
