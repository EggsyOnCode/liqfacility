// Command liqfacility is the facility service: the HTTP API and the scheduler
// for capacity windows, reservations and the reopening auction. This is the
// composition root: configuration, in-memory adapters, the application services
// and the scheduler ticker on the system clock. The HTTP adapter is not
// delivered yet (internal/adapters/http holds only its package comment), so the
// process runs the scheduler only.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // D-06: the zone database is always available

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/systemclock"
	"github.com/EggsyOnCode/liqfacility/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run loads the configuration, wires the system and ticks the scheduler until
// ctx is cancelled. It returns the process exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("liqfacility", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("config", "", "path to the YAML configuration file (defaults if empty)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cfg := config.Default()
	if *path != "" {
		loaded, err := config.Load(*path)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		cfg = loaded
	}
	sys, err := compose(cfg, systemclock.New())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	sys.Errs = stderr
	_, _ = fmt.Fprintf(stdout, "liqfacility: serving %d asset(s), scheduler ticking every %s\n", len(cfg.Assets), cfg.Scheduler.TickInterval)
	if err := sys.runTicker(ctx, cfg.Scheduler.TickInterval); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
