package main

import (
	"context"
	"fmt"
	"io"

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

// Bench runs the five-strategy benchmark from the testdata under the root and writes the Markdown report to out.
func (r backtestRunner) Bench(ctx context.Context, out io.Writer) error {
	res, err := report.Generate(ctx, r.root)
	if err != nil {
		return err
	}
	if _, err := out.Write(res.Markdown); err != nil {
		return fmt.Errorf("bench: writing report: %w", err)
	}
	return nil
}

// newRunner returns the Runner injected into the CLI: Backtest runs the
// in-process harness of internal/backtest/runner with root as repository root;
// Bench renders the benchmark report of internal/backtest/report.
func newRunner(root string) cli.Runner {
	return backtestRunner{bt: runner.Runner{Root: root}, root: root}
}
