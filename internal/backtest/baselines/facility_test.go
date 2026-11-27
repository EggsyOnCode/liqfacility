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
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

func loadScenario(t *testing.T, name string) *scenario.Scenario {
	t.Helper()
	sc, err := scenario.Load(filepath.Join(repoRoot, "testdata", "scenarios", name))
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func TestFR_BL_04_FacilityOutcomeMapsTheRunnerResult(t *testing.T) {
	res := &runner.Result{
		Scenario: "x", Start: ws, End: we, Ticks: 10,
		Events: []runner.EventRecord{
			{Seq: 1, At: ws.Add(30 * time.Minute), Name: "AuctionOpened", Asset: "TSLAx"},
			{Seq: 2, At: ws.Add(time.Hour), Name: "LiquidationFilled", Asset: "TSLAx"},
			{Seq: 3, At: ws.Add(3 * time.Hour), Name: "LiquidationAuctioned", Asset: "TSLAx"},
			{Seq: 4, At: ws.Add(4 * time.Hour), Name: "AuctionCleared", Asset: "TSLAx"},
		},
		Metrics: runner.Metrics{
			BadDebt: money(t, "12"), FillCount: 3, FillVolume: qty(t, "3"), FillNotional: money(t, "10000"), AvgDiscountBP: 500,
			PeakQueue: map[string]int{"TSLAx": 2, "NVDAx": 1}, HighestLTVZeroBadDebtBP: 6000,
		},
	}
	cfg := cfgWith(t, func(c *baselines.Config) { c.HedgeCostBP = bp(t, 100); c.Multiplier = mult(t, 2000) })
	o, err := baselines.FacilityOutcome(res, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if o.Strategy != baselines.StrategyD || o.FillCount != 3 || o.PeakQueue != 2 || o.AvgDiscountBP != 500 || o.HighestLTVZeroBadDebtBP != 6000 || o.Multiplier.Permille() != 2000 {
		t.Errorf("%s", sig(o))
	}
	wantMoney(t, "BadDebt", o.BadDebt, "12")
	wantQty(t, "FillVolume", o.FillVolume, "3")
	wantMoney(t, "FillNotional", o.FillNotional, "10000")
	wantMoney(t, "BorrowerLoss", o.BorrowerLoss, "526.315789") // floor(10000 * 500 / 9500)
	wantMoney(t, "ProviderPnL", o.ProviderPnL, "426.315789")   // minus floor(10000 * 1%) = 100
	if o.TimeToResolution != 3*time.Hour {
		t.Errorf("TimeToResolution = %s, want 3h (last LiquidationFilled/Auctioned event)", o.TimeToResolution)
	}
}

func TestFR_BL_04_FacilityOutcomeWithoutSettlementEvents(t *testing.T) {
	res := &runner.Result{Start: ws, End: we, Metrics: runner.Metrics{
		BadDebt: shared.ZeroMoney(), FillVolume: qty(t, "0"), FillNotional: shared.ZeroMoney(), PeakQueue: map[string]int{},
	}}
	o, err := baselines.FacilityOutcome(res, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if o.TimeToResolution != 0 || o.PeakQueue != 0 || !o.BorrowerLoss.IsZero() || !o.ProviderPnL.IsZero() {
		t.Errorf("%s", sig(o))
	}
}

func TestFR_BL_04_FacilityOutcomeRejectsNilAndBadConfig(t *testing.T) {
	if _, err := baselines.FacilityOutcome(nil, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("nil result: %v", err)
	}
	if _, err := baselines.FacilityOutcome(&runner.Result{}, baselines.Config{}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero config: %v", err)
	}
}

func TestFR_BL_04_RunFacilityUsesTheSameServicesAsProduction(t *testing.T) {
	sc := loadScenario(t, "02_moderate_shock.yaml")
	in := baselines.Input{Name: sc.Name, Symbol: "TSLAx", Scenario: sc, Root: repoRoot}
	o, err := baselines.RunFacility(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	res, err := runner.Run(context.Background(), sc, runner.Options{Root: repoRoot})
	if err != nil {
		t.Fatal(err)
	}
	if o.Strategy != baselines.StrategyD || o.Unavailable != "" {
		t.Fatalf("%s", sig(o))
	}
	if o.FillCount != res.Metrics.FillCount || o.FillCount != 3 || !o.BadDebt.Equal(res.Metrics.BadDebt) ||
		!o.FillNotional.Equal(res.Metrics.FillNotional) || !o.FillVolume.Equal(res.Metrics.FillVolume) || o.AvgDiscountBP != res.Metrics.AvgDiscountBP {
		t.Errorf("D differs from runner.Run: %s vs %+v", sig(o), res.Metrics)
	}
	if o.TimeToResolution <= 0 {
		t.Errorf("TimeToResolution = %s, want > 0", o.TimeToResolution)
	}
	again, err := baselines.RunFacility(context.Background(), in, baselines.DefaultConfig())
	if err != nil || sig(again) != sig(o) {
		t.Errorf("RunFacility is not deterministic: %v\n%s\n%s", err, sig(o), sig(again))
	}
}

func TestFR_BL_04_RunFacilityRejectsNilScenarioAndHonoursCancel(t *testing.T) {
	if _, err := baselines.RunFacility(context.Background(), baselines.Input{}, baselines.DefaultConfig()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("nil scenario: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	in := baselines.Input{Scenario: loadScenario(t, "01_quiet_weekend.yaml"), Root: repoRoot}
	if _, err := baselines.RunFacility(ctx, in, baselines.DefaultConfig()); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
}

// ---- inputs ----

func TestFR_BL_07_InputFromScenarioCarriesTheScenarioFacts(t *testing.T) {
	sc := loadScenario(t, "03_severe_shock.yaml")
	in, err := baselines.InputFromScenario(sc, repoRoot, "TSLAx", flatCurve(t))
	if err != nil {
		t.Fatal(err)
	}
	if in.Symbol != "TSLAx" || in.Scenario != sc || in.Root != repoRoot {
		t.Errorf("identity: %+v", in)
	}
	if !in.WindowStart.Equal(sc.Prices["TSLAx"][0].At) || !in.WindowEnd.Equal(sc.End) {
		t.Errorf("window %s..%s", in.WindowStart, in.WindowEnd)
	}
	if !in.FriClose.Equal(price(t, "100")) || !in.MonOpen.Equal(price(t, "80")) {
		t.Errorf("prices %s / %s", in.FriClose, in.MonOpen)
	}
	if len(in.Path) != 2 || !in.Path[1].Price.Equal(price(t, "80")) {
		t.Errorf("path %+v", in.Path)
	}
	if len(in.Positions) != 5 {
		t.Fatalf("positions = %d, want the 5 TSLAx positions", len(in.Positions))
	}
	p := in.Positions[0]
	if p.ID != "pos-1" || !p.Debt.Equal(money(t, "5000")) || !p.Quantity.Equal(qty(t, "80")) || p.LLTV.Value() != 7500 {
		t.Errorf("position %+v", p)
	}
	// All five strategies see 5 liquidatable positions at the resumed price 80.
	a := run(t, baselines.StrategyA, in, baselines.DefaultConfig())
	if a.FillCount != 5 || a.PeakQueue != 5 {
		t.Errorf("A on severe_shock: %s", sig(a))
	}
}

func TestFR_BL_07_InputFromScenarioErrors(t *testing.T) {
	sc := loadScenario(t, "03_severe_shock.yaml")
	for _, sym := range []string{"NOPE", ""} {
		if _, err := baselines.InputFromScenario(sc, repoRoot, sym, flatCurve(t)); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("symbol %q: err = %v, want ErrNotFound", sym, err)
		}
	}
	if _, err := baselines.InputFromScenario(nil, repoRoot, "TSLAx", flatCurve(t)); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("nil scenario: %v", err)
	}
}

func realWeekend(t *testing.T, symbol, fri string) (runner.Weekend, runner.PerpPath, []runner.BucketPosition, map[string]shared.BasisPoints) {
	t.Helper()
	dir := filepath.Join(repoRoot, "testdata", "weekends")
	ws, err := runner.LoadWeekendsFile(filepath.Join(dir, "weekends.csv"))
	if err != nil {
		t.Fatal(err)
	}
	var w runner.Weekend
	found := false
	for _, x := range ws {
		if x.Symbol == symbol && x.FriDate.Format("2006-01-02") == fri {
			w, found = x, true
		}
	}
	if !found {
		t.Fatalf("weekend %s %s missing", symbol, fri)
	}
	var path runner.PerpPath
	if w.HasPerp {
		if path, err = runner.LoadPerpPathFile(filepath.Join(dir, "paths", symbol+"_"+fri+".csv")); err != nil {
			t.Fatal(err)
		}
	}
	pf, err := runner.LoadPositionsFile(filepath.Join(dir, "positions.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	all, err := runner.DerivePositions(pf, config.Default().Backtest.LTV)
	if err != nil {
		t.Fatal(err)
	}
	var mine []runner.BucketPosition
	for _, b := range all {
		if b.Asset == symbol {
			mine = append(mine, b)
		}
	}
	lltv := map[string]shared.BasisPoints{}
	for _, m := range pf.Markets {
		lltv[m.ID] = m.MaxLTV
	}
	return w, path, mine, lltv
}

func TestFR_BL_07_InputFromWeekendBuildsPathAndPositions(t *testing.T) {
	defer guard(t)
	w, path, pos, lltv := realWeekend(t, "NVDA", "2026-11-20")
	in, err := baselines.InputFromWeekend(w, path, pos, lltv, flatCurve(t))
	if err != nil {
		t.Fatal(err)
	}
	if in.Symbol != "NVDA" || !in.WindowStart.Equal(w.WindowStart) || !in.WindowEnd.Equal(w.WindowEnd) || !in.FriClose.Equal(w.FriClose) || !in.MonOpen.Equal(w.MonOpen) {
		t.Errorf("identity: %+v", in)
	}
	if in.Scenario != nil {
		t.Error("InputFromWeekend does not attach a scenario")
	}
	n := len(path.Candles)
	if len(in.Path) != n+1 {
		t.Fatalf("path has %d points, want candles+1 = %d", len(in.Path), n+1)
	}
	if !in.Path[0].At.Equal(path.Candles[0].Start) || !in.Path[0].Price.Equal(path.Candles[0].Open) {
		t.Errorf("first point %+v", in.Path[0])
	}
	last := path.Candles[n-1]
	if !in.Path[n].At.Equal(last.Start.Add(path.Interval.Duration())) || !in.Path[n].Price.Equal(last.Close) {
		t.Errorf("last point %+v", in.Path[n])
	}
	if len(in.Positions) != len(pos) || len(pos) == 0 {
		t.Fatalf("positions %d vs %d", len(in.Positions), len(pos))
	}
	for i, p := range in.Positions {
		b := pos[i]
		if !p.Debt.Equal(b.Debt) || p.LLTV != lltv[b.Market] || p.Market != b.Market {
			t.Errorf("position %d: %+v vs %+v", i, p, b)
		}
		want, err := runner.CollateralQuantity(b.Collateral, w.FriClose)
		if err != nil || !p.Quantity.Equal(want) {
			t.Errorf("position %d: quantity %s, want %s from the shared runner.CollateralQuantity (%v)", i, p.Quantity, want, err)
		}
	}
}

func TestFR_BL_07_InputFromWeekendWithoutPerpHasEmptyPath(t *testing.T) {
	w, path, pos, lltv := realWeekend(t, "TSLA", "2025-08-22")
	in, err := baselines.InputFromWeekend(w, path, pos, lltv, flatCurve(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Path) != 0 {
		t.Errorf("path = %d points, want none without perp data", len(in.Path))
	}
	if _, err := baselines.Run(baselines.StrategyE, in, baselines.DefaultConfig()); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("E without perp: %v", err)
	}
	// A, B and C still run: the frozen and blocked baselines need no weekend path.
	for _, s := range []baselines.Strategy{baselines.StrategyA, baselines.StrategyB, baselines.StrategyC} {
		if _, err := baselines.Run(s, in, baselines.DefaultConfig()); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
}

func TestFR_BL_07_InputFromWeekendMissingMarketIsNotFound(t *testing.T) {
	w, path, pos, _ := realWeekend(t, "NVDA", "2026-11-20")
	if _, err := baselines.InputFromWeekend(w, path, pos, map[string]shared.BasisPoints{}, flatCurve(t)); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

// ---- RunAll and Sweep ----

func TestFR_BL_07_RunAllRunsIdenticalInputsInOrder(t *testing.T) {
	in := s1(t, stepCurve(t))
	outs, err := baselines.RunAll(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	want := []baselines.Strategy{"A", "A-partial", "B", "C", "E"}
	if len(outs) != len(want) {
		t.Fatalf("got %d outcomes, want A,A-partial,B,C,E without a scenario", len(outs))
	}
	for i, o := range outs {
		if o.Strategy != want[i] {
			t.Errorf("outcome %d is %s, want %s", i, o.Strategy, want[i])
		}
		single := run(t, o.Strategy, in, baselines.DefaultConfig())
		if sig(single) != sig(o) {
			t.Errorf("RunAll differs from Run for %s", o.Strategy)
		}
	}
}

func TestFR_BL_08_RunAllMarksEUnavailableWithoutPerp(t *testing.T) {
	in := s1(t, flatCurve(t))
	in.Path = nil
	outs, err := baselines.RunAll(context.Background(), in, baselines.DefaultConfig())
	if err != nil || len(outs) != 5 {
		t.Fatalf("%v %d", err, len(outs))
	}
	if e := outs[4]; e.Strategy != baselines.StrategyE || e.Unavailable == "" {
		t.Errorf("E must be unavailable: %+v", e)
	}
	for _, o := range outs[:4] {
		if o.Unavailable != "" {
			t.Errorf("%s unavailable: %s", o.Strategy, o.Unavailable)
		}
	}
}

func TestFR_BL_07_RunAllIncludesFacilityWhenAScenarioIsAttached(t *testing.T) {
	sc := loadScenario(t, "03_severe_shock.yaml")
	in, err := baselines.InputFromScenario(sc, repoRoot, "TSLAx", flatCurve(t))
	if err != nil {
		t.Fatal(err)
	}
	outs, err := baselines.RunAll(context.Background(), in, baselines.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	var got []baselines.Strategy
	for _, o := range outs {
		got = append(got, o.Strategy)
	}
	if len(got) != 6 || got[0] != "A" || got[1] != "A-partial" || got[2] != "B" || got[3] != "C" || got[4] != "D" || got[5] != "E" {
		t.Fatalf("order = %v, want A A-partial B C D E", got)
	}
}

func TestD33_SweepRunsTheThreeMultipliersInOrder(t *testing.T) {
	in := s1(t, stepCurve(t))
	rows, err := baselines.Sweep(context.Background(), in, baselines.DefaultConfig(), []impactMultiplier{mult(t, 500), mult(t, 1000), mult(t, 2000)})
	if err != nil {
		t.Fatal(err)
	}
	wantLoss := []string{"405", "405", "405"} // D-94 (4): A's borrower loss is the penalty only, whatever the impact
	if len(rows) != 3 {
		t.Fatalf("rows = %d", len(rows))
	}
	for i, r := range rows {
		if r.Multiplier.Permille() != []int64{500, 1000, 2000}[i] {
			t.Errorf("row %d multiplier %s", i, r.Multiplier)
		}
		if len(r.Outcomes) != 5 {
			t.Fatalf("row %d: %d outcomes", i, len(r.Outcomes))
		}
		for _, o := range r.Outcomes {
			if o.Multiplier.Permille() != r.Multiplier.Permille() {
				t.Errorf("row %d: %s carries multiplier %s", i, o.Strategy, o.Multiplier)
			}
		}
		wantMoney(t, "A borrower loss", r.Outcomes[0].BorrowerLoss, wantLoss[i])
	}
}

func TestD33_SweepReusesTheFacilityOutcomeAcrossMultipliers(t *testing.T) {
	sc := loadScenario(t, "03_severe_shock.yaml")
	in, err := baselines.InputFromScenario(sc, repoRoot, "TSLAx", stepCurve(t))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := baselines.Sweep(context.Background(), in, baselines.DefaultConfig(), baselinesDefaultSweep(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %d", len(rows))
	}
	d := func(r baselines.SweepRow) baselines.Outcome {
		for _, o := range r.Outcomes {
			if o.Strategy == baselines.StrategyD {
				return o
			}
		}
		t.Fatal("no D outcome")
		return baselines.Outcome{}
	}
	for i := 1; i < 3; i++ {
		a, b := d(rows[0]), d(rows[i])
		a.Multiplier, b.Multiplier = rows[0].Multiplier, rows[0].Multiplier
		if sig(a) != sig(b) {
			t.Errorf("D differs between multipliers: %s vs %s", sig(a), sig(b))
		}
	}
}

func TestD33_SweepRejectsEmptyMultiplierList(t *testing.T) {
	if _, err := baselines.Sweep(context.Background(), s1(t, flatCurve(t)), baselines.DefaultConfig(), nil); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v", err)
	}
}
