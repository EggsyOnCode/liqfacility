package report

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Output is the rendered benchmark: one Markdown document plus optional extra files.
type Output struct {
	// Markdown is docs/benchmark/report.md.
	Markdown []byte
	// Files are extra files (charts) by path relative to the report directory; empty when charts are inline sparklines.
	Files map[string][]byte
}

// Generate runs the whole benchmark from the committed testdata under root and
// renders the report. Deterministic: two calls return identical bytes. It
// contains no wall-clock time. Layout (the tests pin the headings): "# Benchmark
// report", "## Comparison", "## Impact sweep" (rows "| 0.5x |", "| 1x |", "| 2x |"),
// "## LTV sensitivity" (rows "| <start bp> |" for config backtest.ltv.sensitivity_start_bps),
// the per-weekend sections "### Real weekend SYMBOL YYYY-MM-DD" (one per stressed name of
// every runner.SelectStressWeekends date at 5%/3%, minimum 3 dates; each with the line
// "Stress criterion: <criterion> (<tier>)", for weekends with perp data the line
// "Perp-reconstructed reference path: `<sparkline>`", and a table with one row per strategy
// label of baselines.Strategy.Label, "n/a (no perp-reconstructed reference)" for an
// unavailable E, "n/a (<reason>)" for a D that cannot run) and "### Synthetic shock
// moderate_shock" / "### Synthetic shock severe_shock" (testdata/scenarios/02_ and 03_),
// then "## Chainlink comparison" and "## Caveats". Strategy D on a real weekend runs
// through runner.BuildWeekend and baselines.RunFacility.
func Generate(ctx context.Context, root string) (*Output, error) {
	b, err := load(ctx, root)
	if err != nil {
		return nil, err
	}
	if err := b.run(ctx); err != nil {
		return nil, err
	}
	return &Output{Markdown: b.render()}, nil
}

// WriteDir creates dir (and parents) and writes report.md and every extra file under it.
func (o *Output) WriteDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("report: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), o.Markdown, 0o644); err != nil {
		return fmt.Errorf("report: %w", err)
	}
	names := make([]string, 0, len(o.Files))
	for name := range o.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("report: file path %q escapes the report directory", name)
		}
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("report: %w", err)
		}
		if err := os.WriteFile(path, o.Files[name], 0o644); err != nil {
			return fmt.Errorf("report: %w", err)
		}
	}
	return nil
}

// ramp is the 8-level sparkline alphabet, lowest first.
const ramp = "._-~=+*#"

// Sparkline renders values as one ASCII character each from the 8-level ramp
// "._-~=+*#": level = floor((v-min)*7/(max-min)); a constant series is all '.';
// an empty series is "".
func Sparkline(values []int64) string {
	if len(values) == 0 {
		return ""
	}
	lo, hi := values[0], values[0]
	for _, v := range values {
		lo, hi = min(lo, v), max(hi, v)
	}
	out := make([]byte, len(values))
	for i, v := range values {
		level := int64(0)
		if hi > lo {
			level = (v - lo) * 7 / (hi - lo)
		}
		out[i] = ramp[level]
	}
	return string(out)
}
