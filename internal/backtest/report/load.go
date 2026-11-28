package report

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/pooldepth"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// syntheticFiles are the two synthetic shocks of the report (srs 9.4 scenarios 2 and 3).
var syntheticFiles = []string{"02_moderate_shock.yaml", "03_severe_shock.yaml"}

// syntheticSymbol is the asset of the synthetic scenarios that carries the positions.
const syntheticSymbol = "TSLAx"

// unverifiedGaps are the weekends whose Monday gap cannot be confirmed from the
// repository data (PROVISIONAL D-L7-04a).
var unverifiedGaps = []string{"NVDA 2026-11-20"}

// latest selects the newest impact capture.
var latest = time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)

// runKind says what a scenarioRun replays.
type runKind string

// Run kinds.
const (
	kindWeekend   runKind = "weekend"
	kindWeeknight runKind = "weeknight"
	kindShock     runKind = "shock"
)

// reportSymbols are the assets of the benchmark, in report order (D-99).
var reportSymbols = []string{"TSLA", "NVDA", "META", "COIN", "MSTR"}

// scenarioRun is one closure (weekend or weeknight) or shock with the outcomes of every strategy at every multiplier.
type scenarioRun struct {
	title string
	kind  runKind
	// class is the stress label of a real closure; nil for a synthetic shock.
	class   *runner.Classification
	weekend *runner.Weekend
	path    runner.PerpPath
	input   baselines.Input
	rows    []baselines.SweepRow
	// hedge holds the 1x outcomes per hedging cost (D-94).
	hedge []baselines.HedgeRow
	// byStart holds the 1x outcomes of the LTV sensitivity run per start LTV; real weekends with a perp-reconstructed reference only.
	byStart map[int][]baselines.Outcome
	// lltv holds the 1x outcomes of the LLTV sweep, one entry per swept LLTV in order (D-98).
	lltv    []lltvOutcomes
	dReason string
	// grid is the benchmark grid of the scenario (FR-BL-14); nil outside the grid.
	grid *gridRes
}

// lltvOutcomes are the outcomes of every strategy at one swept LLTV.
type lltvOutcomes struct {
	lltvBP int
	outs   []baselines.Outcome
}

// bench holds everything loaded and computed for one report.
type bench struct {
	opts       Options
	err        error
	root       string
	cfg        config.Config
	bcfg       baselines.Config
	sweep      []impact.Multiplier
	hedges     []shared.BasisPoints
	weekends   []runner.Weekend
	weeknights []runner.Weekend
	// dirs maps "SYMBOL date" of a closure to the testdata directory that holds its path file.
	dirs      map[string]string
	positions runner.PositionsFile
	curves    map[string]impact.Curve
	// noCurve maps a symbol without an exit-depth curve to the reason.
	noCurve    map[string]string
	lltvRuns   []runner.LLTVRun
	boostRuns  []runner.LLTVRun
	facSlots   chan struct{}
	stressed   []runner.StressWeekend
	nightsSel  []runner.StressWeekend
	real       []*scenarioRun
	nights     []*scenarioRun
	synthetic  []*scenarioRun
	chainlinks int
	// calib is the calibrated stress drop of each asset (D-130 (4)), by asset symbol.
	calib map[string]runner.StressCalibration
	// series is the analytic vs simulated required capacity series, computed once (D-130 (6)).
	series     []seriesRow
	seriesDone bool
}

func load(ctx context.Context, root string, opts Options) (*bench, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b := &bench{opts: opts, root: root, cfg: config.Default(), dirs: map[string]string{}, noCurve: map[string]string{}, facSlots: newFacilitySlots()}
	switch {
	case opts.Backtest != nil:
		b.cfg.Backtest = *opts.Backtest
	case opts.Grid == GridReduced:
		b.cfg.Backtest = ReducedBacktest()
	}
	var err error
	if err = b.cfg.Validate(); err != nil {
		return nil, err
	}
	if b.bcfg, b.sweep, b.hedges, err = benchConfig(b.cfg.Backtest); err != nil {
		return nil, err
	}
	if err = b.loadData(); err != nil {
		return nil, err
	}
	if err = b.loadCurves(ctx); err != nil {
		return nil, err
	}
	th, err := runner.NewStressThresholds(b.cfg.Backtest.StressThresholdBP, b.cfg.Backtest.StressTopUpBP)
	if err != nil {
		return nil, err
	}
	sel := runner.SelectionConfig{Thresholds: th, MinWeekends: 3}
	if b.stressed, err = runner.SelectStressWeekends(b.weekends, sel); err != nil {
		return nil, err
	}
	if b.nightsSel, err = runner.SelectStressWeekends(b.weeknights, sel); err != nil {
		return nil, err
	}
	if b.lltvRuns, err = runner.LLTVSweepRuns(b.positions, b.cfg.Backtest.LTV, b.cfg.Backtest.LLTVSweepBP, b.cfg.Backtest.LLTVSweepSpreadBP); err != nil {
		return nil, err
	}
	if b.boostRuns, err = runner.LLTVSweepRuns(b.positions, b.cfg.Backtest.LTV, b.cfg.Backtest.LLTVBoostSweepBP, b.cfg.Backtest.LLTVSweepSpreadBP); err != nil {
		return nil, err
	}
	if err = b.calibrate(); err != nil {
		return nil, err
	}
	b.chainlinks = countChainlink(filepath.Join(root, "testdata"))
	return b, nil
}

// calibrate computes the calibrated stress drop of every asset of the report from the committed weekends and weeknights
// (D-130 (4)).
func (b *bench) calibrate() error {
	all := append(append([]runner.Weekend{}, b.weekends...), b.weeknights...)
	b.calib = map[string]runner.StressCalibration{}
	for _, sym := range reportSymbols {
		c, err := runner.CalibrateStress(sym, all, int64(b.cfg.Backtest.CalibratedStressMultiplierPermille), int64(b.cfg.Backtest.CalibratedStressFloorBP))
		if err != nil {
			return err
		}
		b.calib[sym] = c
	}
	return nil
}

// loadData reads the weekends (TSLA, NVDA, META and COIN, MSTR), the weeknight closures and the positions file.
func (b *bench) loadData() error {
	td := filepath.Join(b.root, "testdata")
	var err error
	main, err := runner.LoadWeekendsFile(filepath.Join(td, "weekends", "weekends.csv"))
	if err != nil {
		return err
	}
	coin, err := runner.LoadWeekendsFile(filepath.Join(td, "coin_mstr", "weekends.csv"))
	if err != nil {
		return err
	}
	for _, w := range main {
		b.dirs[closureKey(w)] = filepath.Join(td, "weekends")
	}
	for _, w := range coin {
		b.dirs[closureKey(w)] = filepath.Join(td, "coin_mstr")
	}
	b.weekends = sortedClosures(append(main, coin...))
	if b.weeknights, err = runner.LoadWeeknightsFile(filepath.Join(td, "weeknights", "weeknights.csv")); err != nil {
		return err
	}
	for _, w := range b.weeknights {
		b.dirs["night "+closureKey(w)] = filepath.Join(td, "weeknights")
	}
	b.positions, err = runner.LoadPositionsFile(filepath.Join(td, "weekends", "positions.yaml"))
	return err
}

func closureKey(w runner.Weekend) string { return w.Symbol + " " + w.FriDate.Format("2006-01-02") }

func sortedClosures(ws []runner.Weekend) []runner.Weekend {
	sort.SliceStable(ws, func(i, j int) bool {
		if !ws[i].FriDate.Equal(ws[j].FriDate) {
			return ws[i].FriDate.Before(ws[j].FriDate)
		}
		return ws[i].Symbol < ws[j].Symbol
	})
	return ws
}

func benchConfig(c config.Backtest) (baselines.Config, []impact.Multiplier, []shared.BasisPoints, error) {
	cfg := baselines.DefaultConfig()
	p, err := shared.NewBasisPoints(int64(c.BaselineBParticipationBP))
	if err != nil {
		return cfg, nil, nil, err
	}
	cfg.ParticipationBP = p
	ms := make([]impact.Multiplier, 0, len(c.ImpactSweepPermille))
	for _, pm := range c.ImpactSweepPermille {
		m, err := impact.NewMultiplier(int64(pm))
		if err != nil {
			return cfg, nil, nil, err
		}
		ms = append(ms, m)
	}
	hedges := make([]shared.BasisPoints, 0, len(c.HedgeCostSweepBP))
	for _, h := range c.HedgeCostSweepBP {
		bp, err := shared.NewBasisPoints(int64(h))
		if err != nil {
			return cfg, nil, nil, err
		}
		hedges = append(hedges, bp)
	}
	return cfg, ms, hedges, cfg.Validate()
}

// loadCurves builds the Kraken book impact curve of each symbol the report needs; a symbol
// without a snapshot is recorded in noCurve and reported without the impact-dependent baselines.
func (b *bench) loadCurves(ctx context.Context) error {
	depth, err := pooldepth.OpenFileDepth(ports.ImpactSourceKrakenBook, filepath.Join(b.root, "testdata", "pools", "impact_curves.csv"))
	if err != nil {
		return err
	}
	b.curves = map[string]impact.Curve{}
	for _, sym := range reportSymbols {
		id, err := shared.NewAssetID(sym, "base", "0x0000000000000000000000000000000000000000")
		if err != nil {
			return err
		}
		snap, err := depth.Snapshot(ctx, id, latest)
		if errors.Is(err, shared.ErrNotFound) {
			b.noCurve[sym] = "no Kraken book snapshot in testdata/pools/impact_curves.csv"
			continue
		}
		if err != nil {
			return err
		}
		if b.curves[sym], err = impact.NewCurve(snap); err != nil {
			return err
		}
	}
	return nil
}

// countChainlink counts the files under dir whose name mentions Chainlink.
func countChainlink(dir string) int {
	n := 0
	walk(dir, func(name string) {
		if strings.Contains(strings.ToLower(name), "chainlink") {
			n++
		}
	})
	return n
}

func walk(dir string, visit func(name string)) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		visit(e.Name())
		if e.IsDir() {
			walk(filepath.Join(dir, e.Name()), visit)
		}
	}
}

// run computes every scenario of the report.
func (b *bench) run(ctx context.Context) error {
	var err error
	if b.real, err = b.closures(ctx, b.stressed, kindWeekend); err != nil {
		return err
	}
	if !b.opts.GridOnly || b.inGrid(kindWeeknight) {
		if b.nights, err = b.closures(ctx, b.nightsSel, kindWeeknight); err != nil {
			return err
		}
	}
	b.synthetic = make([]*scenarioRun, len(syntheticFiles))
	return parallel(ctx, len(syntheticFiles), func(i int) error {
		r, err := b.syntheticShock(ctx, syntheticFiles[i])
		b.synthetic[i] = r
		return err
	})
}

func (b *bench) closures(ctx context.Context, sel []runner.StressWeekend, kind runKind) ([]*scenarioRun, error) {
	var classes []runner.Classification
	for _, sw := range sel {
		classes = append(classes, sw.Names...)
	}
	out := make([]*scenarioRun, len(classes))
	err := parallel(ctx, len(classes), func(i int) error {
		r, err := b.closure(ctx, classes[i], kind)
		out[i] = r
		return err
	})
	return out, err
}

// parallel runs fn(0..n-1) on up to GOMAXPROCS goroutines. Each call writes only its own slot,
// so the results do not depend on scheduling; the first error (lowest index) is returned.
func parallel(ctx context.Context, n int, fn func(i int) error) error {
	errs := make([]error, n)
	sem := make(chan struct{}, max(1, runtime.GOMAXPROCS(0)))
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		if err := ctx.Err(); err != nil {
			errs[i] = err
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			errs[i] = fn(i)
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (b *bench) findClosure(class runner.Classification, kind runKind) (runner.Weekend, error) {
	all := b.weekends
	if kind == kindWeeknight {
		all = b.weeknights
	}
	for _, w := range all {
		if w.Symbol == class.Symbol && w.FriDate.Equal(class.FriDate) {
			return w, nil
		}
	}
	return runner.Weekend{}, fmt.Errorf("%w: closure %s %s", shared.ErrNotFound, class.Symbol, class.FriDate.Format("2006-01-02"))
}

func (b *bench) closure(ctx context.Context, class runner.Classification, kind runKind) (*scenarioRun, error) {
	w, err := b.findClosure(class, kind)
	if err != nil {
		return nil, err
	}
	title := "Real weekend "
	dir, key := "", closureKey(w)
	if kind == kindWeeknight {
		title, key = "Weeknight ", "night "+key
	}
	dir = b.dirs[key]
	r := &scenarioRun{title: title + closureKey(w), kind: kind, class: &class, weekend: &w}
	if w.HasPerp {
		file := filepath.Join(dir, "paths", w.Symbol+"_"+w.FriDate.Format("2006-01-02")+".csv")
		if r.path, err = runner.LoadPerpPathFile(file); err != nil {
			return nil, err
		}
	}
	all, err := runner.DerivePositions(b.positions, b.cfg.Backtest.LTV)
	if err != nil {
		return nil, err
	}
	base, err := b.inputFrom(w, r.path, all, b.positions)
	if err != nil {
		return nil, err
	}
	if w.HasPerp {
		sc, err := runner.BuildScenario(w, r.path, b.positions, b.buildOptions(b.cfg.Backtest.LTV))
		if err != nil {
			return nil, err
		}
		base.Scenario, base.Root = sc, b.root
	} else {
		r.dReason = "no perp-reconstructed reference path to build the facility scenario"
	}
	r.input = base
	if !b.opts.GridOnly {
		if err = b.compute(ctx, r); err != nil {
			return nil, err
		}
		if w.HasPerp && kind == kindWeekend {
			if err = b.runLLTVSweep(ctx, r); err != nil {
				return nil, err
			}
			if err = b.sensitivity(ctx, r, w); err != nil {
				return nil, err
			}
		}
	}
	if b.inGrid(kind) {
		err = b.computeGrid(ctx, r)
	}
	return r, err
}

// compute runs the impact sweep and the hedging sweep of one run.
func (b *bench) compute(ctx context.Context, r *scenarioRun) error {
	var err error
	if r.rows, r.hedge, err = baselines.SweepHedges(ctx, r.input, b.bcfg, b.sweep, b.hedges); err != nil {
		return err
	}
	b.markNoCurve(r)
	return nil
}

// markNoCurve states the reason on every baseline of a run whose asset has no impact curve.
func (b *bench) markNoCurve(r *scenarioRun) {
	why, ok := b.noCurve[r.input.Symbol]
	if !ok {
		return
	}
	reason := "no impact curve: " + why
	for _, row := range r.rows {
		markOutcomes(row.Outcomes, reason)
	}
	for _, row := range r.hedge {
		markOutcomes(row.Outcomes, reason)
	}
}

func markOutcomes(outs []baselines.Outcome, reason string) {
	for i := range outs {
		if outs[i].Strategy != baselines.StrategyD {
			outs[i].Unavailable = reason
		}
	}
}

func (b *bench) buildOptions(ltv config.LTVDistribution) runner.BuildOptions {
	o := runner.DefaultBuildOptions()
	o.LTV = ltv
	return o
}

// inputFrom builds the strategies' input of a closure from the derived positions of its symbol; a symbol
// without an impact curve gets an input that carries only the facility scenario.
func (b *bench) inputFrom(w runner.Weekend, path runner.PerpPath, all []runner.BucketPosition, file runner.PositionsFile) (baselines.Input, error) {
	var mine []runner.BucketPosition
	for _, p := range all {
		if p.Asset == w.Symbol {
			mine = append(mine, p)
		}
	}
	lltv := map[string]shared.BasisPoints{}
	for _, m := range file.Markets {
		lltv[m.ID] = m.MaxLTV
	}
	in, err := baselines.InputFromWeekend(w, path, mine, lltv, b.curves[w.Symbol])
	if err != nil {
		return baselines.Input{}, err
	}
	if _, missing := b.noCurve[w.Symbol]; missing {
		in.Curve = impact.Curve{}
	}
	return in, nil
}

// sensitivity runs the 1x comparison for each configured start LTV (D-36).
func (b *bench) sensitivity(ctx context.Context, r *scenarioRun, w runner.Weekend) error {
	runs, err := runner.SensitivityRuns(b.positions, b.cfg.Backtest.LTV)
	if err != nil {
		return err
	}
	r.byStart = map[int][]baselines.Outcome{}
	for _, s := range runs {
		if s.StartBP == b.cfg.Backtest.LTV.StartBP {
			r.byStart[s.StartBP] = headline(r.rows).Outcomes
			continue
		}
		in, err := b.inputFrom(w, r.path, s.Positions, b.positions)
		if err != nil {
			return err
		}
		alt := b.cfg.Backtest.LTV
		alt.StartBP = s.StartBP
		sc, err := runner.BuildScenario(w, r.path, b.positions, b.buildOptions(alt))
		if err != nil {
			return err
		}
		in.Scenario, in.Root = sc, b.root
		outs, err := baselines.RunAll(ctx, in, b.bcfg)
		if err != nil {
			return err
		}
		r.byStart[s.StartBP] = outs
	}
	return nil
}

// runLLTVSweep runs the 1x comparison for each swept LLTV on a book spread from LLTV - spread to LLTV (D-98).
func (b *bench) runLLTVSweep(ctx context.Context, r *scenarioRun) error {
	w := *r.weekend
	r.lltv = make([]lltvOutcomes, len(b.lltvRuns))
	return parallel(ctx, len(b.lltvRuns), func(i int) error {
		run := b.lltvRuns[i]
		in, err := b.inputFrom(w, r.path, run.Positions, run.File)
		if err != nil {
			return err
		}
		sc, err := runner.BuildScenario(w, r.path, run.File, b.buildOptions(run.LTV))
		if err != nil {
			return err
		}
		in.Scenario, in.Root = sc, b.root
		outs, err := baselines.RunAll(ctx, in, b.bcfg)
		if err != nil {
			return err
		}
		if why, ok := b.noCurve[w.Symbol]; ok {
			markOutcomes(outs, "no impact curve: "+why)
		}
		r.lltv[i] = lltvOutcomes{lltvBP: run.LLTVBP, outs: outs}
		return nil
	})
}

// headline is the row of the 1x multiplier (the first row when the sweep has none).
func headline(rows []baselines.SweepRow) baselines.SweepRow {
	for _, row := range rows {
		if row.Multiplier.Permille() == 1000 {
			return row
		}
	}
	return rows[0]
}

func (b *bench) syntheticShock(ctx context.Context, file string) (*scenarioRun, error) {
	sc, err := scenario.Load(filepath.Join(b.root, "testdata", "scenarios", file))
	if err != nil {
		return nil, err
	}
	in, err := baselines.InputFromScenario(sc, b.root, syntheticSymbol, b.curves["TSLA"])
	if err != nil {
		return nil, err
	}
	r := &scenarioRun{title: "Synthetic shock " + sc.Name, kind: kindShock, input: in}
	if !b.opts.GridOnly {
		if err = b.compute(ctx, r); err != nil {
			return nil, err
		}
		if err = b.shockLLTVSweep(ctx, r, sc); err != nil {
			return nil, err
		}
	}
	if err = b.computeGrid(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

// deviationBP is the path of a weekend as signed basis points from the Friday close.
func deviationBP(in baselines.Input) []int64 {
	out := make([]int64, 0, len(in.Path))
	for _, p := range in.Path {
		d := new(big.Int).Sub(p.Price.Micros(), in.FriClose.Micros())
		d.Mul(d, big.NewInt(shared.BasisPointsDenominator))
		out = append(out, d.Quo(d, in.FriClose.Micros()).Int64())
	}
	return out
}
