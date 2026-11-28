package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/cli"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/report"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
)

// backtestRunner is the Runner injected into the CLI: Backtest runs the
// in-process harness, Bench renders the benchmark report.
type backtestRunner struct {
	bt   runner.Runner
	root string
}

func (r backtestRunner) Backtest(ctx context.Context, path string, out io.Writer) error {
	return r.bt.Backtest(ctx, path, out)
}

// benchGridEnv selects the grid of `bench run`: "full" (default, the whole FR-BL-14 grid) or "reduced" (the fixture grid
// the tests use to keep make ci fast).
const benchGridEnv = "LIQCTL_BENCH_GRID"

// benchGrid reads benchGridEnv; an unknown value is an error, never a silent fallback.
func benchGrid() (report.Grid, error) {
	switch v := os.Getenv(benchGridEnv); v {
	case "", string(report.GridFull):
		return report.GridFull, nil
	case string(report.GridReduced):
		return report.GridReduced, nil
	default:
		return "", fmt.Errorf("bench: %s must be %q or %q, got %q", benchGridEnv, report.GridFull, report.GridReduced, v)
	}
}

// Bench runs the benchmark (the seven-strategy grid of FR-BL-14, or its reduced fixture with LIQCTL_BENCH_GRID=reduced)
// from the testdata under the root and writes the Markdown report to out.
func (r backtestRunner) Bench(ctx context.Context, out io.Writer) error {
	grid, err := benchGrid()
	if err != nil {
		return err
	}
	res, err := report.GenerateWith(ctx, r.root, report.Options{Grid: grid})
	if err != nil {
		return err
	}
	if _, err := out.Write(res.Markdown); err != nil {
		return fmt.Errorf("bench: writing report: %w", err)
	}
	return nil
}

// BenchDir runs the benchmark like Bench and writes report.md and the extra files (required_capacity.csv) under dir.
func (r backtestRunner) BenchDir(ctx context.Context, dir string) error {
	grid, err := benchGrid()
	if err != nil {
		return err
	}
	res, err := report.GenerateWith(ctx, r.root, report.Options{Grid: grid})
	if err != nil {
		return err
	}
	return res.WriteDir(dir)
}

// newRunner returns the Runner injected into the CLI: Backtest runs the
// in-process harness of internal/backtest/runner with root as repository root;
// Bench renders the benchmark report of internal/backtest/report.
func newRunner(root string) cli.Runner {
	return backtestRunner{bt: runner.Runner{Root: root}, root: root}
}
