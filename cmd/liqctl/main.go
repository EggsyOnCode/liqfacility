// Command liqctl is the command-line client of the facility: an HTTP client of
// the API plus the `backtest run` command (the in-process harness of M7, run
// from the repository root or with LIQCTL_ROOT set) and `bench run`, which
// reports "not yet wired" until M10.
package main

import (
	"context"
	"os"
	"os/signal"
	_ "time/tzdata" // D-06: the zone database is always available

	"github.com/EggsyOnCode/liqfacility/internal/adapters/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Execute(ctx, cli.Env{Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv, Runner: newRunner(repoRoot())}, os.Args[1:])
	stop()
	os.Exit(code)
}

// repoRoot is the directory scenario calendars resolve against: LIQCTL_ROOT, or the working directory.
func repoRoot() string {
	if r := os.Getenv("LIQCTL_ROOT"); r != "" {
		return r
	}
	return "."
}
