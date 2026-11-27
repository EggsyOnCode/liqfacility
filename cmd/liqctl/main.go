// Command liqctl is the command-line client of the facility: an HTTP client of
// the API plus the `backtest run` and `bench run` commands, which report "not
// yet wired" until the runners of M7 and M10 are injected.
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
	code := cli.Execute(ctx, cli.Env{Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv}, os.Args[1:])
	stop()
	os.Exit(code)
}
