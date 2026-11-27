package main

import (
	"context"
	"io"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/cli"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
)

// backtestRunner is the Runner injected into the CLI: Backtest runs the
// in-process harness, Bench reports cli.ErrNotWired until M10.
type backtestRunner struct{ bt runner.Runner }

func (r backtestRunner) Backtest(ctx context.Context, path string, out io.Writer) error {
	return r.bt.Backtest(ctx, path, out)
}

func (backtestRunner) Bench(context.Context, io.Writer) error { return cli.ErrNotWired }

// newRunner returns the Runner injected into the CLI: Backtest runs the
// in-process harness of internal/backtest/runner with root as repository root;
// Bench reports cli.ErrNotWired until M10.
func newRunner(root string) cli.Runner { return backtestRunner{bt: runner.Runner{Root: root}} }
