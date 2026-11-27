package report

import (
	"context"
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
func Generate(ctx context.Context, root string) (*Output, error) { panic("unimplemented") }

// WriteDir creates dir (and parents) and writes report.md and every extra file under it.
func (o *Output) WriteDir(dir string) error { panic("unimplemented") }

// Sparkline renders values as one ASCII character each from the 8-level ramp
// "._-~=+*#": level = floor((v-min)*7/(max-min)); a constant series is all '.';
// an empty series is "".
func Sparkline(values []int64) string { panic("unimplemented") }
