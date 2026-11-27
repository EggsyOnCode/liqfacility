package report

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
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

// scenarioRun is one weekend or shock with the outcomes of every strategy at every multiplier.
type scenarioRun struct {
	title string
	// class is the stress label of a real weekend; nil for a synthetic shock.
	class   *runner.Classification
	weekend *runner.Weekend
	path    runner.PerpPath
	input   baselines.Input
	rows    []baselines.SweepRow
	// byStart holds the 1x outcomes of the LTV sensitivity run per start LTV; real weekends with a perp-reconstructed reference only.
	byStart map[int][]baselines.Outcome
	dReason string
}

// bench holds everything loaded and computed for one report.
type bench struct {
	root       string
	cfg        config.Config
	bcfg       baselines.Config
	sweep      []impact.Multiplier
	weekends   []runner.Weekend
	positions  runner.PositionsFile
	curves     map[string]impact.Curve
	stressed   []runner.StressWeekend
	real       []*scenarioRun
	synthetic  []*scenarioRun
	chainlinks int
}

func load(ctx context.Context, root string) (*bench, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b := &bench{root: root, cfg: config.Default()}
	var err error
	if b.bcfg, b.sweep, err = benchConfig(b.cfg.Backtest); err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "testdata", "weekends")
	if b.weekends, err = runner.LoadWeekendsFile(filepath.Join(dir, "weekends.csv")); err != nil {
		return nil, err
	}
	if b.positions, err = runner.LoadPositionsFile(filepath.Join(dir, "positions.yaml")); err != nil {
		return nil, err
	}
	if err = b.loadCurves(ctx); err != nil {
		return nil, err
	}
	th, err := runner.NewStressThresholds(b.cfg.Backtest.StressThresholdBP, b.cfg.Backtest.StressTopUpBP)
	if err != nil {
		return nil, err
	}
	if b.stressed, err = runner.SelectStressWeekends(b.weekends, runner.SelectionConfig{Thresholds: th, MinWeekends: 3}); err != nil {
		return nil, err
	}
	b.chainlinks = countChainlink(filepath.Join(root, "testdata"))
	return b, nil
}

func benchConfig(c config.Backtest) (baselines.Config, []impact.Multiplier, error) {
	cfg := baselines.DefaultConfig()
	p, err := shared.NewBasisPoints(int64(c.BaselineBParticipationBP))
	if err != nil {
		return cfg, nil, err
	}
	cfg.ParticipationBP = p
	ms := make([]impact.Multiplier, 0, len(c.ImpactSweepPermille))
	for _, pm := range c.ImpactSweepPermille {
		m, err := impact.NewMultiplier(int64(pm))
		if err != nil {
			return cfg, nil, err
		}
		ms = append(ms, m)
	}
	return cfg, ms, cfg.Validate()
}

// loadCurves builds the Kraken book impact curve of each symbol the report needs.
func (b *bench) loadCurves(ctx context.Context) error {
	depth, err := pooldepth.OpenFileDepth(ports.ImpactSourceKrakenBook, filepath.Join(b.root, "testdata", "pools", "impact_curves.csv"))
	if err != nil {
		return err
	}
	b.curves = map[string]impact.Curve{}
	for _, sym := range []string{"TSLA", "NVDA", "META"} {
		id, err := shared.NewAssetID(sym, "base", "0x0000000000000000000000000000000000000000")
		if err != nil {
			return err
		}
		snap, err := depth.Snapshot(ctx, id, latest)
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
	for _, sw := range b.stressed {
		for _, class := range sw.Names {
			if err := ctx.Err(); err != nil {
				return err
			}
			r, err := b.realWeekend(ctx, class)
			if err != nil {
				return err
			}
			b.real = append(b.real, r)
		}
	}
	for _, f := range syntheticFiles {
		if err := ctx.Err(); err != nil {
			return err
		}
		r, err := b.syntheticShock(ctx, f)
		if err != nil {
			return err
		}
		b.synthetic = append(b.synthetic, r)
	}
	return nil
}

func (b *bench) findWeekend(class runner.Classification) (runner.Weekend, error) {
	for _, w := range b.weekends {
		if w.Symbol == class.Symbol && w.FriDate.Equal(class.FriDate) {
			return w, nil
		}
	}
	return runner.Weekend{}, fmt.Errorf("%w: weekend %s %s", shared.ErrNotFound, class.Symbol, class.FriDate.Format("2006-01-02"))
}

func (b *bench) realWeekend(ctx context.Context, class runner.Classification) (*scenarioRun, error) {
	w, err := b.findWeekend(class)
	if err != nil {
		return nil, err
	}
	r := &scenarioRun{title: "Real weekend " + w.Symbol + " " + w.FriDate.Format("2006-01-02"), class: &class, weekend: &w}
	dir := filepath.Join(b.root, "testdata", "weekends")
	fri := w.FriDate.Format("2006-01-02")
	if w.HasPerp {
		if r.path, err = runner.LoadPerpPathFile(filepath.Join(dir, "paths", w.Symbol+"_"+fri+".csv")); err != nil {
			return nil, err
		}
	}
	base, err := b.weekendInput(w, r.path, b.cfg.Backtest.LTV)
	if err != nil {
		return nil, err
	}
	if w.HasPerp {
		sc, err := runner.BuildWeekend(dir, w.Symbol, fri, b.buildOptions(b.cfg.Backtest.LTV))
		if err != nil {
			return nil, err
		}
		base.Scenario, base.Root = sc, b.root
	} else {
		r.dReason = "no perp-reconstructed reference path to build the facility scenario"
	}
	r.input = base
	if r.rows, err = baselines.Sweep(ctx, base, b.bcfg, b.sweep); err != nil {
		return nil, err
	}
	if w.HasPerp {
		err = b.sensitivity(ctx, r, w, fri)
	}
	return r, err
}

func (b *bench) buildOptions(ltv config.LTVDistribution) runner.BuildOptions {
	o := runner.DefaultBuildOptions()
	o.LTV = ltv
	return o
}

// weekendInput derives the position book with the LTV distribution and builds the strategies' input.
func (b *bench) weekendInput(w runner.Weekend, path runner.PerpPath, ltv config.LTVDistribution) (baselines.Input, error) {
	all, err := runner.DerivePositions(b.positions, ltv)
	if err != nil {
		return baselines.Input{}, err
	}
	return b.inputFrom(w, path, all)
}

func (b *bench) inputFrom(w runner.Weekend, path runner.PerpPath, all []runner.BucketPosition) (baselines.Input, error) {
	var mine []runner.BucketPosition
	for _, p := range all {
		if p.Asset == w.Symbol {
			mine = append(mine, p)
		}
	}
	lltv := map[string]shared.BasisPoints{}
	for _, m := range b.positions.Markets {
		lltv[m.ID] = m.MaxLTV
	}
	return baselines.InputFromWeekend(w, path, mine, lltv, b.curves[w.Symbol])
}

// sensitivity runs the 1x comparison for each configured start LTV (D-36).
func (b *bench) sensitivity(ctx context.Context, r *scenarioRun, w runner.Weekend, fri string) error {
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
		in, err := b.inputFrom(w, r.path, s.Positions)
		if err != nil {
			return err
		}
		alt := b.cfg.Backtest.LTV
		alt.StartBP = s.StartBP
		sc, err := runner.BuildWeekend(filepath.Join(b.root, "testdata", "weekends"), w.Symbol, fri, b.buildOptions(alt))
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
	rows, err := baselines.Sweep(ctx, in, b.bcfg, b.sweep)
	if err != nil {
		return nil, err
	}
	return &scenarioRun{title: "Synthetic shock " + sc.Name, input: in, rows: rows}, nil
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
