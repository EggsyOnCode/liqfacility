package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	nethttp "net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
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

// DirRunner is an optional extension of Runner: a Runner that implements it writes the whole benchmark directory itself for
// `bench run -o dir` (report.md and the extra files such as the chart-ready required_capacity.csv, D-130); dir exists when it is called.
type DirRunner interface {
	BenchDir(ctx context.Context, dir string) error
}

// Env is everything Execute needs from the process.
type Env struct {
	Stdout, Stderr io.Writer
	// Getenv reads LIQCTL_SERVER and LIQCTL_API_KEY; nil means no environment.
	Getenv func(string) string
	// HTTP is the client for the API; nil means a client with a 30 second timeout.
	HTTP *nethttp.Client
	// Runner serves backtest and bench; nil behaves as ErrNotWired.
	Runner Runner
}

// Exit codes of Execute.
const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

const (
	maxResponseBytes  = 8 << 20
	defaultHTTPTimout = 30 * time.Second
)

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
//	backtest run <scenario> [-o FILE]
//	bench run [-o DIR]
//
// Mutating commands send Idempotency-Key from --idempotency-key, or a fresh
// random key when the flag is absent. A non-2xx response makes the exit code 1
// and prints the API error code and message to Stderr.
func Execute(ctx context.Context, env Env, args []string) int {
	e := &exec{ctx: ctx, env: env}
	if e.env.Stdout == nil {
		e.env.Stdout = io.Discard
	}
	if e.env.Stderr == nil {
		e.env.Stderr = io.Discard
	}
	err := e.run(args)
	var ue *usageError
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &ue):
		_, _ = fmt.Fprintf(e.env.Stderr, "liqctl: %s\n\n%s", ue.msg, usageText())
		return exitUsage
	default:
		_, _ = fmt.Fprintf(e.env.Stderr, "liqctl: %s\n", err)
		return exitFailure
	}
}

// usageError marks a mistake of the caller's command line (exit 2).
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return &usageError{fmt.Sprintf(format, a...)} }

type exec struct {
	ctx    context.Context
	env    Env
	server string
	apiKey string
}

func (e *exec) getenv(k string) string {
	if e.env.Getenv == nil {
		return ""
	}
	return e.env.Getenv(k)
}

func (e *exec) run(args []string) error {
	g := flag.NewFlagSet("liqctl", flag.ContinueOnError)
	g.SetOutput(io.Discard)
	server := g.String("server", "", "")
	key := g.String("api-key", "", "")
	if err := g.Parse(args); err != nil {
		return usagef("%v", err)
	}
	words := g.Args()
	if len(words) == 0 {
		return usagef("no command given")
	}
	e.server, e.apiKey = *server, *key
	if e.server == "" {
		e.server = e.getenv("LIQCTL_SERVER")
	}
	if e.apiKey == "" {
		e.apiKey = e.getenv("LIQCTL_API_KEY")
	}
	cmd, ok := commands()[words[0]]
	if !ok {
		return usagef("unknown command %q", words[0])
	}
	return cmd(e, words[1:])
}

type commandGroup func(e *exec, args []string) error

func commands() map[string]commandGroup {
	return map[string]commandGroup{
		"provider":       group("provider", subs{"register": providerRegister}),
		"commitment":     group("commitment", subs{"post": commitmentPost, "cancel": commitmentCancel}),
		"capacity":       group("capacity", subs{"curve": capacityCurve}),
		"liquidation":    group("liquidation", subs{"submit": liqSubmit, "cure": liqCure, "cancel": liqCancel, "status": liqStatus, "find": liqFind}),
		"auction":        group("auction", subs{"bid": auctionBid, "indicative": auctionIndicative}),
		"escrow":         group("escrow", subs{"deposit": escrowDeposit, "withdraw": escrowWithdraw, "balance": escrowBalance}),
		"reconciliation": group("reconciliation", subs{"report": reconciliationReport}),
		"backtest":       group("backtest", subs{"run": backtestRun}),
		"bench":          group("bench", subs{"run": benchRun}),
	}
}

type subs map[string]func(*exec, []string) error

func group(name string, s subs) commandGroup {
	return func(e *exec, args []string) error {
		if len(args) == 0 {
			return usagef("%s needs a subcommand (%s)", name, strings.Join(sortedKeys(s), ", "))
		}
		fn, ok := s[args[0]]
		if !ok {
			return usagef("unknown %s subcommand %q", name, args[0])
		}
		return fn(e, args[1:])
	}
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func usageText() string {
	return `usage: liqctl [--server URL] [--api-key KEY] <command>

commands:
  provider register --name N --address A
  commitment post --asset SYM@CHAIN:ADDR --window-start T --window-end T --quantity Q --discount-bp N [--fee-bp N]
  commitment cancel <commitment-id> --asset SYM@CHAIN:ADDR
  capacity curve --asset SYM@CHAIN:ADDR [--at T]
  liquidation submit --position P --asset A --quantity Q --max-discount-bp N --eligible-at T --health-factor-bp N [--estimated-shortfall M]
  liquidation cure <request-id>
  liquidation cancel <request-id> --reason venue_cancelled|liquidated_elsewhere
  liquidation status <request-id>
  liquidation find --position P
  auction bid --asset A --limit-price P --quantity Q
  auction indicative --asset A
  escrow deposit --provider P --amount M
  escrow withdraw --provider P --amount M
  escrow balance --provider P
  reconciliation report
  backtest run <scenario> [-o FILE]
  bench run [-o DIR]

environment: LIQCTL_SERVER, LIQCTL_API_KEY (flags win). Mutating commands accept --idempotency-key.
`
}

// ---- argument handling ----

// parsed is the result of parsing one subcommand's arguments.
type parsed struct {
	pos   string
	flags map[string]string
	seen  map[string]bool
}

func (p *parsed) has(name string) bool { return p.seen[name] }

// spec describes a subcommand's operands.
type spec struct {
	positional bool     // takes one leading operand
	required   []string // flags that must be present
	optional   []string // other accepted flags
}

// parseArgs takes the optional leading operand, then flags; leftovers, missing
// required flags and unknown flags are usage errors.
func parseArgs(name string, sp spec, args []string) (*parsed, error) {
	p := &parsed{flags: map[string]string{}, seen: map[string]bool{}}
	if sp.positional {
		if len(args) == 0 || strings.HasPrefix(args[0], "-") {
			return nil, usagef("%s needs an identifier argument", name)
		}
		p.pos, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	vals := map[string]*string{}
	for _, n := range append(append([]string{}, sp.required...), sp.optional...) {
		vals[n] = fs.String(n, "", "")
	}
	if err := fs.Parse(args); err != nil {
		return nil, usagef("%s: %v", name, err)
	}
	if fs.NArg() > 0 {
		return nil, usagef("%s: unexpected argument %q", name, fs.Arg(0))
	}
	fs.Visit(func(f *flag.Flag) { p.seen[f.Name] = true; p.flags[f.Name] = *vals[f.Name] })
	for _, n := range sp.required {
		if !p.seen[n] || p.flags[n] == "" {
			return nil, usagef("%s: --%s is required", name, n)
		}
	}
	return p, nil
}

// asset parses SYMBOL@CHAIN:ADDRESS into the API's asset object.
func parseAsset(s string) (map[string]string, error) {
	sym, rest, ok := strings.Cut(s, "@")
	chain, addr, ok2 := strings.Cut(rest, ":")
	if !ok || !ok2 || sym == "" || chain == "" || addr == "" {
		return nil, usagef("asset %q must look like SYMBOL@CHAIN:ADDRESS", s)
	}
	return map[string]string{"symbol": sym, "chain": chain, "address": addr}, nil
}

func (p *parsed) asset(name string) (map[string]string, error) { return parseAsset(p.flags[name]) }

func (p *parsed) integer(name string) (int64, error) {
	v, err := strconv.ParseInt(p.flags[name], 10, 64)
	if err != nil {
		return 0, usagef("--%s must be an integer", name)
	}
	return v, nil
}

func (p *parsed) instant(name string) (string, error) {
	if _, err := time.Parse(time.RFC3339, p.flags[name]); err != nil {
		return "", usagef("--%s must be an RFC 3339 time with a zone", name)
	}
	return p.flags[name], nil
}

// ---- HTTP ----

func (e *exec) needServer() error {
	if e.server == "" {
		return usagef("no API server: pass --server or set LIQCTL_SERVER")
	}
	if e.apiKey == "" {
		return usagef("no API key: pass --api-key or set LIQCTL_API_KEY")
	}
	return nil
}

func (e *exec) client() *nethttp.Client {
	if e.env.HTTP != nil {
		return e.env.HTTP
	}
	return &nethttp.Client{Timeout: defaultHTTPTimout}
}

func newKey() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate idempotency key: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// call sends one API request and prints the response body; body nil sends none.
// idem is the Idempotency-Key for a mutating call, "" for a read.
func (e *exec) call(method, path string, q url.Values, body map[string]any, idem string) error {
	if err := e.needServer(); err != nil {
		return err
	}
	u := strings.TrimRight(e.server, "/") + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := nethttp.NewRequestWithContext(e.ctx, method, u, rdr)
	if err != nil {
		return usagef("bad server URL")
	}
	req.Header.Set("X-API-Key", e.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	return e.send(req)
}

func (e *exec) send(req *nethttp.Request) error {
	res, err := e.client().Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return apiFailure(res.StatusCode, raw)
	}
	if len(raw) > 0 {
		_, _ = e.env.Stdout.Write(raw)
		if raw[len(raw)-1] != '\n' {
			_, _ = io.WriteString(e.env.Stdout, "\n")
		}
	}
	return nil
}

// apiFailure turns an error response into the message for Stderr.
func apiFailure(status int, raw []byte) error {
	var e struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &e) == nil && e.Error.Code != "" {
		return fmt.Errorf("%s: %s (HTTP %d)", e.Error.Code, e.Error.Message, status)
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > 200 {
		text = text[:200]
	}
	return fmt.Errorf("HTTP %d: %s", status, text)
}

// mutate sends a mutating call with the given or a fresh Idempotency-Key.
func (e *exec) mutate(p *parsed, path string, body map[string]any) error {
	key := p.flags["idempotency-key"]
	if key == "" {
		var err error
		if key, err = newKey(); err != nil {
			return err
		}
	}
	return e.call(nethttp.MethodPost, path, nil, body, key)
}

func (e *exec) read(path string, q url.Values) error {
	return e.call(nethttp.MethodGet, path, q, nil, "")
}

func assetQuery(a map[string]string) url.Values {
	return url.Values{"symbol": {a["symbol"]}, "chain": {a["chain"]}, "address": {a["address"]}}
}

func esc(id string) string { return url.PathEscape(id) }
