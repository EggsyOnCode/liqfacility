// Command liqfacility is the facility service: the HTTP API and the scheduler
// for capacity windows, reservations and the reopening auction. This is the
// composition root: configuration, in-memory adapters, the application services
// and the scheduler ticker on the system clock, plus the HTTP API server.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // D-06: the zone database is always available

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/systemclock"
	httpadapter "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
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
	metrics := httpadapter.NewMetrics()
	sys, err := composeObserved(cfg, systemclock.New(), metrics)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	sys.Errs = stderr
	feedMetrics(sys, metrics, configAssets(cfg))
	api, err := httpadapter.New(httpadapter.Options{
		Services:    httpadapter.Services{Capacity: sys.Facility.Capacity, Liquidation: sys.Facility.Liquidation, Auction: sys.Facility.Auction, Escrow: sys.Facility.Escrow},
		Auth:        cfg.Auth,
		Now:         sys.clock.Now,
		MaxWindow:   cfg.Capacity.MaxWindow,
		Logger:      slog.New(slog.NewJSONHandler(stdout, nil)),
		Metrics:     metrics,
		TraceWriter: stderr,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	mux := nethttp.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.Handle("/", api)
	ln, err := net.Listen("tcp", cfg.HTTP.Listen)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	srv := &nethttp.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	_, _ = fmt.Fprintf(stdout, "liqfacility: serving %d asset(s) on %s, scheduler ticking every %s\n", len(cfg.Assets), ln.Addr(), cfg.Scheduler.TickInterval)
	tickCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		if e := <-serveErr; e != nil && e != nethttp.ErrServerClosed {
			_, _ = fmt.Fprintln(stderr, e)
			cancel()
		}
	}()
	tickErr := sys.runTicker(tickCtx, cfg.Scheduler.TickInterval)
	shCtx, shCancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer shCancel()
	_ = srv.Shutdown(shCtx)
	_ = api.Shutdown(shCtx)
	if tickErr != nil {
		_, _ = fmt.Fprintln(stderr, tickErr)
		return 1
	}
	return 0
}
