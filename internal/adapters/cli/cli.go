package cli

import (
	"context"
	"errors"
	"io"
	nethttp "net/http"
)

// ErrNotWired is what the backtest and bench subcommands report while no
// Runner is injected (M7 and M10 implement it).
var ErrNotWired = errors.New("not yet wired")

// Runner runs the offline commands; injected by cmd/liqctl (FR-API-02, D-33).
type Runner interface {
	// Backtest runs the named scenario and writes its report to out.
	Backtest(ctx context.Context, scenario string, out io.Writer) error
	// Bench runs the benchmark and writes its report to out.
	Bench(ctx context.Context, out io.Writer) error
}

// Env is everything Execute needs from the process.
type Env struct {
	Stdout, Stderr io.Writer
	// Getenv reads LIQCTL_SERVER and LIQCTL_API_KEY; nil means no environment.
	Getenv func(string) string
	// HTTP is the client for the API; nil means http.DefaultClient.
	HTTP *nethttp.Client
	// Runner serves backtest and bench; nil behaves as ErrNotWired.
	Runner Runner
}

// Execute runs one liqctl invocation (args exclude the program name) and
// returns the exit code: 0 success, 1 runtime or API failure, 2 usage error.
//
// Global flags: --server URL (env LIQCTL_SERVER), --api-key KEY (env LIQCTL_API_KEY),
// both before the command words. Commands (every one is an HTTP call to the API
// except backtest and bench; the response body is printed to Stdout):
//
//	provider register --name N --address A
//	commitment post --asset SYM@CHAIN:ADDR --window-start T --window-end T --quantity Q --discount-bp N [--fee-bp N]
//	commitment cancel <commitment-id> --asset SYM@CHAIN:ADDR
//	capacity curve --asset SYM@CHAIN:ADDR [--at T]
//	liquidation submit --position P --asset A --quantity Q --max-discount-bp N --eligible-at T --health-factor-bp N [--estimated-shortfall M]
//	liquidation cure <request-id>
//	liquidation cancel <request-id> --reason venue_cancelled|liquidated_elsewhere
//	liquidation status <request-id>
//	liquidation find --position P
//	auction bid --asset A --limit-price P --quantity Q
//	auction indicative --asset A
//	escrow deposit --provider P --amount M
//	escrow withdraw --provider P --amount M
//	escrow balance --provider P
//	reconciliation report
//	backtest run <scenario>
//	bench run
//
// Mutating commands send Idempotency-Key from --idempotency-key, or a fresh
// random key when the flag is absent. A non-2xx response makes the exit code 1
// and prints the API error code and message to Stderr.
func Execute(ctx context.Context, env Env, args []string) int { panic("unimplemented") }
