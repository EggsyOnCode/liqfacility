package main

import "github.com/EggsyOnCode/liqfacility/internal/adapters/cli"

// newRunner returns the Runner injected into the CLI: Backtest runs the
// in-process harness of internal/backtest/runner with root as repository root;
// Bench reports cli.ErrNotWired until M10.
func newRunner(root string) cli.Runner { panic("unimplemented") }
