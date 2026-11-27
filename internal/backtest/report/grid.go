package report

import (
	"context"
	"fmt"
	"runtime"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// gateHedgeBP is the hedging cost of the headline gate (D-109); the other hedging costs of the sweep are shown beside it.
const gateHedgeBP = 50

// baselineStrategies are the strategies of the grid that are not facility runs, in report order.
var baselineStrategies = []baselines.Strategy{
	baselines.StrategyA, baselines.StrategyAPartial, baselines.StrategyB, baselines.StrategyC, baselines.StrategyE,
}

// baseRes is one baseline's cell of one scenario at one lltvBoost and impact multiplier; ok is false when the strategy
// could not run (E without a reference path, no impact curve).
type baseRes struct {
	ok   bool
	cell baselines.ScenarioCell
}

// facRes is one facility cell (D or D+coverage) of one scenario; ok is false when the facility could not run
// (no perp-reconstructed reference path).
type facRes struct {
	ok   bool
	cell baselines.ScenarioCell
}

// covRes is the coverage of one scenario's book at one lltvBoost and capacity level (FR-BL-13).
type covRes struct {
	bp      int64
	covered bool
}

// boostRes holds everything computed for one scenario at one lltvBoost.
type boostRes struct {
	// base is indexed [impact][baselineStrategies]; basePnL [hedge][baselineStrategies] is the liquidators' P&L at the
	// 1x impact (valid where base[1x] is ok).
	base    [][]baseRes
	basePnL [][]shared.Money
	// cov is indexed [capacity]; d and dcov [capacity][discount].
	cov  []covRes
	d    [][]facRes
	dcov [][]facRes
}

// gridRes is the full grid of one scenario.
type gridRes struct {
	name   string
	kind   runKind
	boosts []boostRes
}

// scenarioName is the short name of a scenario in the grid tables: "SYMBOL date", "night SYMBOL date" or the shock name.
func scenarioName(r *scenarioRun) string {
	switch r.kind {
	case kindWeekend:
		return closureKey(*r.weekend)
	case kindWeeknight:
		return "night " + closureKey(*r.weekend)
	}
	return r.input.Name
}

// inGrid reports whether a scenario is part of the grid: weekends and shocks always, weeknights only on the full grid.
func (b *bench) inGrid(kind runKind) bool { return kind != kindWeeknight || b.opts.Grid != GridReduced }

// facilityCell replays sc through the production services under the bounded facility slots and returns its cell.
func (b *bench) facilityCell(ctx context.Context, name string, in baselines.Input, sc *scenario.Scenario) (baselines.ScenarioCell, error) {
	select {
	case b.facSlots <- struct{}{}:
		defer func() { <-b.facSlots }()
	case <-ctx.Done():
		return baselines.ScenarioCell{}, ctx.Err()
	}
	if b.opts.OnFacilityRun != nil {
		b.opts.OnFacilityRun()
	}
	in.Scenario, in.Root = sc, b.root
	res, err := baselines.RunFacilityResult(ctx, in)
	if err != nil {
		return baselines.ScenarioCell{}, err
	}
	o, err := baselines.FacilityOutcome(res, b.bcfg)
	if err != nil {
		return baselines.ScenarioCell{}, err
	}
	fees, err := baselines.CommitmentFees(sc)
	if err != nil {
		return baselines.ScenarioCell{}, err
	}
	book, err := baselines.BookDebt(sc)
	if err != nil {
		return baselines.ScenarioCell{}, err
	}
	return baselines.CellOf(name, o, fees, book)
}

func newFacilitySlots() chan struct{} { return make(chan struct{}, max(1, runtime.GOMAXPROCS(0))) }

// computeGrid runs the benchmark grid of one scenario (FR-BL-14): per lltvBoost the baselines at every impact and hedging
// cost, the coverage at every capacity level and D and D+coverage at every capacity and discount.
func (b *bench) computeGrid(ctx context.Context, r *scenarioRun) error {
	g := &gridRes{name: scenarioName(r), kind: r.kind, boosts: make([]boostRes, len(b.cfg.Backtest.LLTVBoostSweepBP))}
	r.grid = g
	return parallel(ctx, len(g.boosts), func(i int) error { return b.computeBoost(ctx, r, g, i) })
}

// book builds the strategies' input and, when the facility can run, the facility scenario of a scenario at lltvBoost.
func (b *bench) book(r *scenarioRun, boostIdx int) (baselines.Input, *scenario.Scenario, error) {
	if r.kind == kindShock {
		in, sc, err := b.shockBook(r.input, r.input.Scenario, b.cfg.Backtest.LLTVBoostSweepBP[boostIdx])
		return in, sc, err
	}
	run := b.boostRuns[boostIdx]
	w := *r.weekend
	in, err := b.inputFrom(w, r.path, run.Positions, run.File)
	if err != nil || !w.HasPerp {
		return in, nil, err
	}
	sc, err := runner.BuildScenario(w, r.path, run.File, b.buildOptions(run.LTV))
	return in, sc, err
}

func (b *bench) computeBoost(ctx context.Context, r *scenarioRun, g *gridRes, i int) error {
	bt := b.cfg.Backtest
	boost := bt.LLTVBoostSweepBP[i]
	in, sc, err := b.book(r, i)
	if err != nil {
		return err
	}
	br := &g.boosts[i]
	if err := b.computeBaselines(ctx, g.name, in, br); err != nil {
		return err
	}
	if err := b.computeCoverage(in, boost, br); err != nil {
		return err
	}
	br.d, br.dcov = make([][]facRes, len(bt.CapacitySweepBP)), make([][]facRes, len(bt.CapacitySweepBP))
	for c := range bt.CapacitySweepBP {
		br.d[c], br.dcov[c] = make([]facRes, len(bt.DiscountSweepBP)), make([]facRes, len(bt.DiscountSweepBP))
		if sc == nil {
			continue
		}
		for d := range bt.DiscountSweepBP {
			if err := b.computeFacility(ctx, g.name, in, sc, br, i, c, d); err != nil {
				return err
			}
		}
	}
	return nil
}

// computeBaselines runs A, A-partial, B, C and E over the impact sweep and the hedging sweep of one book.
func (b *bench) computeBaselines(ctx context.Context, name string, in baselines.Input, br *boostRes) error {
	in.Scenario = nil
	rows, hedges, err := baselines.SweepHedges(ctx, in, b.bcfg, b.sweep, b.hedges)
	if err != nil {
		return err
	}
	book := shared.ZeroMoney()
	for _, p := range in.Positions {
		if book, err = book.Add(p.Debt); err != nil {
			return err
		}
	}
	br.base = make([][]baseRes, len(rows))
	for m, row := range rows {
		br.base[m] = make([]baseRes, len(baselineStrategies))
		for s, strat := range baselineStrategies {
			o, ok := outcomeOf(row.Outcomes, strat)
			if !ok || o.Unavailable != "" {
				continue
			}
			cell, err := baselines.CellOf(name, o, shared.ZeroMoney(), book)
			if err != nil {
				return err
			}
			br.base[m][s] = baseRes{ok: true, cell: cell}
		}
	}
	br.basePnL = make([][]shared.Money, len(hedges))
	for h, row := range hedges {
		br.basePnL[h] = make([]shared.Money, len(baselineStrategies))
		for s, strat := range baselineStrategies {
			o, ok := outcomeOf(row.Outcomes, strat)
			br.basePnL[h][s] = shared.ZeroMoney()
			if ok && o.Unavailable == "" {
				br.basePnL[h][s] = o.ProviderPnL
			}
		}
	}
	return nil
}

func outcomeOf(outs []baselines.Outcome, s baselines.Strategy) (baselines.Outcome, bool) {
	for _, o := range outs {
		if o.Strategy == s {
			return o, true
		}
	}
	return baselines.Outcome{}, false
}

// computeCoverage computes the coverage of the book at each capacity level (FR-BL-13).
func (b *bench) computeCoverage(in baselines.Input, boost int, br *boostRes) error {
	bt, cov := b.cfg.Backtest, b.cfg.Coverage
	drop, err := shared.NewBasisPoints(int64(cov.StressDropBP))
	if err != nil {
		return err
	}
	buffer, err := shared.NewBasisPoints(int64(b.cfg.Liquidation.TargetBufferBP))
	if err != nil {
		return err
	}
	cap, err := shared.NewBasisPoints(runner.MarketDiscountCapBP(int64(b.cfg.Liquidation.DefaultDiscountCapBP), int64(b.cfg.Liquidation.TargetBufferBP), int64(boost)))
	if err != nil {
		return err
	}
	br.cov = make([]covRes, len(bt.CapacitySweepBP))
	for c, share := range bt.CapacitySweepBP {
		capacity, err := shared.NewBasisPoints(int64(share))
		if err != nil {
			return err
		}
		res, err := baselines.CoverageOf(in, baselines.CoverageParams{CapacityBP: capacity, StressDropBP: drop, TargetBufferBP: buffer, DiscountCapBP: cap})
		if err != nil {
			return fmt.Errorf("coverage of %s at lltvBoost %d, capacity %d: %w", in.Name, boost, share, err)
		}
		br.cov[c] = covRes{bp: res.CoverageBP, covered: res.CoverageBP >= int64(cov.MinRatioBP)}
	}
	return nil
}

// computeFacility runs D at one capacity and discount and derives D+coverage from the coverage: with coverage at or above
// the minimum (or lltvBase not below the book's lltvBoost, or a cut that changes no debt) D+coverage is D itself; below it the
// debts above lltvBase x value are cut and the facility is replayed on the cut book (FR-BL-13).
func (b *bench) computeFacility(ctx context.Context, name string, in baselines.Input, sc *scenario.Scenario, br *boostRes, boostIdx, c, d int) error {
	bt := b.cfg.Backtest
	withCommit, err := runner.WithCommitment(sc, int64(bt.CapacitySweepBP[c]), int64(bt.DiscountSweepBP[d]))
	if err != nil {
		return err
	}
	cell, err := b.facilityCell(ctx, name, in, withCommit)
	if err != nil {
		return err
	}
	br.d[c][d] = facRes{ok: true, cell: cell}
	br.dcov[c][d] = br.d[c][d]
	if br.cov[c].covered {
		return nil
	}
	cut, err := runner.CapDebts(withCommit, int64(bt.LLTVBaseBP))
	if err != nil {
		return err
	}
	if sameDebts(cut, withCommit) {
		return nil
	}
	cutCell, err := b.facilityCell(ctx, name, in, cut)
	if err != nil {
		return err
	}
	br.dcov[c][d] = facRes{ok: true, cell: cutCell}
	return nil
}

func sameDebts(a, b *scenario.Scenario) bool {
	for i := range a.Positions {
		if a.Positions[i].Debt != b.Positions[i].Debt {
			return false
		}
	}
	return true
}

// gridRuns lists the scenarios of the grid in report order: real weekends, weeknights, synthetic shocks.
func (b *bench) gridRuns() []*gridRes {
	var out []*gridRes
	for _, group := range [][]*scenarioRun{b.real, b.nights, b.synthetic} {
		for _, r := range group {
			if r != nil && r.grid != nil {
				out = append(out, r.grid)
			}
		}
	}
	return out
}
