package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/cli"
)

type seen struct {
	Method, Path, Query, Key, Idem, CT string
	Body                               map[string]any
	RawBody                            string
}

// apiStub is a recording stub of the HTTP API: it replies with canned bodies.
type apiStub struct {
	mu     sync.Mutex
	reqs   []seen
	status int
	body   string
	srv    *httptest.Server
}

func newAPI(t *testing.T, status int, body string) *apiStub {
	t.Helper()
	a := &apiStub{status: status, body: body}
	a.srv = httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		b, _ := io.ReadAll(r.Body)
		s := seen{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Key: r.Header.Get("X-API-Key"),
			Idem: r.Header.Get("Idempotency-Key"), CT: r.Header.Get("Content-Type"), RawBody: string(b)}
		if len(b) > 0 {
			_ = json.Unmarshal(b, &s.Body)
		}
		a.mu.Lock()
		a.reqs = append(a.reqs, s)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(a.status)
		_, _ = io.WriteString(w, a.body)
	}))
	t.Cleanup(a.srv.Close)
	return a
}

func (a *apiStub) only(t *testing.T) seen {
	t.Helper()
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.reqs) != 1 {
		t.Fatalf("API got %d requests, want 1: %+v", len(a.reqs), a.reqs)
	}
	return a.reqs[0]
}

type fakeRunner struct {
	scenario string
	bench    int
	err      error
	out      string
}

func (f *fakeRunner) Backtest(_ context.Context, s string, out io.Writer) error {
	f.scenario = s
	_, _ = io.WriteString(out, f.out)
	return f.err
}

func (f *fakeRunner) Bench(_ context.Context, out io.Writer) error {
	f.bench++
	_, _ = io.WriteString(out, f.out)
	return f.err
}

type result struct {
	Code        int
	Out, ErrOut string
}

func run(t *testing.T, a *apiStub, env map[string]string, runner cli.Runner, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	e := cli.Env{
		Stdout: &out, Stderr: &errb, Runner: runner,
		Getenv: func(k string) string { return env[k] },
	}
	full := args
	if a != nil {
		e.HTTP = a.srv.Client()
		full = append([]string{"--server", a.srv.URL, "--api-key", "sekret"}, args...)
	}
	code := cli.Execute(context.Background(), e, full)
	return result{code, out.String(), errb.String()}
}

const asset = "TSLAx@base:0xabc"

func wantAsset(t *testing.T, m map[string]any) {
	t.Helper()
	a, _ := m["asset"].(map[string]any)
	if a["symbol"] != "TSLAx" || a["chain"] != "base" || a["address"] != "0xabc" {
		t.Fatalf("asset %v", m["asset"])
	}
}

type tc struct {
	name   string
	args   []string
	method string
	path   string
	mutate bool
	reply  string
	check  func(*testing.T, seen)
}

func cases() []tc {
	return []tc{
		{"provider register", []string{"provider", "register", "--name", "Acme", "--address", "0xaa"}, "POST", "/v1/providers", true, `{"providerId":"prov-9"}`,
			func(t *testing.T, s seen) {
				if s.Body["displayName"] != "Acme" || s.Body["settlementAddress"] != "0xaa" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"commitment post", []string{"commitment", "post", "--asset", asset, "--window-start", "2026-03-07T14:30:00Z", "--window-end", "2026-03-09T14:30:00Z", "--quantity", "100.5", "--discount-bp", "250", "--fee-bp", "10"},
			"POST", "/v1/commitments", true, `{"commitmentId":"com-1"}`,
			func(t *testing.T, s seen) {
				wantAsset(t, s.Body)
				if s.Body["quantity"] != "100.5" || s.Body["discountBp"] != float64(250) || s.Body["feeBp"] != float64(10) ||
					s.Body["windowStart"] != "2026-03-07T14:30:00Z" || s.Body["windowEnd"] != "2026-03-09T14:30:00Z" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"commitment cancel", []string{"commitment", "cancel", "com-7", "--asset", asset}, "POST", "/v1/commitments/com-7/cancel", true, ``,
			func(t *testing.T, s seen) { wantAsset(t, s.Body) }},
		{"capacity curve", []string{"capacity", "curve", "--asset", asset, "--at", "2026-03-06T15:00:00Z"}, "GET", "/v1/capacity/curve", false, `{"tiers":[]}`,
			func(t *testing.T, s seen) {
				for _, w := range []string{"symbol=TSLAx", "chain=base", "address=0xabc", "at=2026-03-06T15%3A00%3A00Z"} {
					if !strings.Contains(s.Query, w) {
						t.Fatalf("query %q lacks %q", s.Query, w)
					}
				}
			}},
		{"liquidation submit", []string{"liquidation", "submit", "--position", "pos-9", "--asset", asset, "--quantity", "12.5", "--max-discount-bp", "300", "--eligible-at", "2026-03-06T11:00:00Z", "--health-factor-bp", "9500", "--estimated-shortfall", "125.5"},
			"POST", "/v1/liquidations", true, `{"requestId":"req-1"}`,
			func(t *testing.T, s seen) {
				wantAsset(t, s.Body)
				if s.Body["positionId"] != "pos-9" || s.Body["quantity"] != "12.5" || s.Body["maxDiscountBp"] != float64(300) ||
					s.Body["healthFactorBp"] != float64(9500) || s.Body["estimatedShortfall"] != "125.5" || s.Body["eligibleAt"] != "2026-03-06T11:00:00Z" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"liquidation cure", []string{"liquidation", "cure", "req-5"}, "POST", "/v1/liquidations/req-5/cure", true, ``, nil},
		{"liquidation cancel", []string{"liquidation", "cancel", "req-5", "--reason", "venue_cancelled"}, "POST", "/v1/liquidations/req-5/cancel", true, ``,
			func(t *testing.T, s seen) {
				if s.Body["reason"] != "venue_cancelled" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"liquidation status", []string{"liquidation", "status", "req-5"}, "GET", "/v1/liquidations/req-5", false, `{"requestId":"req-5","state":"queued"}`, nil},
		{"liquidation find", []string{"liquidation", "find", "--position", "pos-9"}, "GET", "/v1/liquidations", false, `{"requests":[]}`,
			func(t *testing.T, s seen) {
				if s.Query != "positionId=pos-9" {
					t.Fatalf("query %q", s.Query)
				}
			}},
		{"auction bid", []string{"auction", "bid", "--asset", asset, "--limit-price", "199.5", "--quantity", "3"}, "POST", "/v1/auctions/bids", true, `{"bidId":"bid-1"}`,
			func(t *testing.T, s seen) {
				wantAsset(t, s.Body)
				if s.Body["limitPrice"] != "199.5" || s.Body["quantity"] != "3" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"auction indicative", []string{"auction", "indicative", "--asset", asset}, "GET", "/v1/auctions/indicative", false, `{"auctionId":"auc-1"}`,
			func(t *testing.T, s seen) {
				if !strings.Contains(s.Query, "symbol=TSLAx") || !strings.Contains(s.Query, "address=0xabc") {
					t.Fatalf("query %q", s.Query)
				}
			}},
		{"escrow deposit", []string{"escrow", "deposit", "--provider", "prov-1", "--amount", "250.75"}, "POST", "/v1/escrow/prov-1/deposits", true, ``,
			func(t *testing.T, s seen) {
				if s.Body["amount"] != "250.75" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"escrow withdraw", []string{"escrow", "withdraw", "--provider", "prov-1", "--amount", "10"}, "POST", "/v1/escrow/prov-1/withdrawals", true, ``,
			func(t *testing.T, s seen) {
				if s.Body["amount"] != "10" {
					t.Fatalf("%v", s.Body)
				}
			}},
		{"escrow balance", []string{"escrow", "balance", "--provider", "prov-1"}, "GET", "/v1/escrow/prov-1/balance", false, `{"providerId":"prov-1","total":"1"}`, nil},
		{"reconciliation report", []string{"reconciliation", "report"}, "GET", "/v1/reconciliation", false, `{"breaks":[]}`, nil},
	}
}

// FR-API-02: the CLI mirrors every use case of the API as an HTTP client.
func TestFR_API_02_EveryUseCaseIsAnHTTPCall(t *testing.T) {
	for _, c := range cases() {
		status := 200
		if c.method == "POST" && c.reply != "" {
			status = 201
		}
		if c.method == "POST" && c.reply == "" {
			status = 204
		}
		a := newAPI(t, status, c.reply)
		r := run(t, a, nil, nil, c.args...)
		if r.Code != 0 {
			t.Errorf("%s: exit %d stderr %q", c.name, r.Code, r.ErrOut)
			continue
		}
		s := a.only(t)
		if s.Method != c.method || s.Path != c.path {
			t.Errorf("%s: %s %s, want %s %s", c.name, s.Method, s.Path, c.method, c.path)
		}
		if s.Key != "sekret" {
			t.Errorf("%s: X-API-Key %q", c.name, s.Key)
		}
		if c.mutate {
			if s.Idem == "" {
				t.Errorf("%s: no Idempotency-Key", c.name)
			}
			if s.RawBody != "" && !strings.HasPrefix(s.CT, "application/json") {
				t.Errorf("%s: content type %q", c.name, s.CT)
			}
		} else if s.Idem != "" {
			t.Errorf("%s: read sent an Idempotency-Key", c.name)
		}
		if c.check != nil {
			c.check(t, s)
		}
		if c.reply != "" && !strings.Contains(r.Out, strings.Trim(c.reply, `{}`)) {
			t.Errorf("%s: stdout %q does not show the response %q", c.name, r.Out, c.reply)
		}
	}
}

func TestFR_API_02_ResponseBodyPrintedAsIs(t *testing.T) {
	a := newAPI(t, 200, `{"providerId":"prov-1","total":"1000.5"}`)
	r := run(t, a, nil, nil, "escrow", "balance", "--provider", "prov-1")
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Out), &m); err != nil {
		t.Fatalf("stdout is not JSON: %q", r.Out)
	}
	if m["total"] != "1000.5" {
		t.Fatalf("%v", m)
	}
	if r.ErrOut != "" {
		t.Fatalf("stderr %q", r.ErrOut)
	}
}

func TestFR_API_02_IdempotencyKeyFlagSentVerbatim(t *testing.T) {
	a := newAPI(t, 204, "")
	r := run(t, a, nil, nil, "liquidation", "cure", "req-5", "--idempotency-key", "my-key-1")
	if r.Code != 0 || a.only(t).Idem != "my-key-1" {
		t.Fatalf("%+v %+v", r, a.reqs)
	}
}

func TestFR_API_02_GeneratedIdempotencyKeysAreFreshAndValid(t *testing.T) {
	a := newAPI(t, 204, "")
	for i := 0; i < 3; i++ {
		run(t, a, nil, nil, "liquidation", "cure", "req-5")
	}
	seenKeys := map[string]bool{}
	for _, s := range a.reqs {
		if len(s.Idem) < 16 || len(s.Idem) > 128 || strings.ContainsAny(s.Idem, " \t\n,") {
			t.Errorf("bad generated key %q", s.Idem)
		}
		seenKeys[s.Idem] = true
	}
	if len(seenKeys) != 3 {
		t.Fatalf("keys not unique: %v", seenKeys)
	}
}

func TestFR_API_02_ServerAndKeyFromEnvironment(t *testing.T) {
	a := newAPI(t, 200, `{}`)
	var out, errb bytes.Buffer
	code := cli.Execute(context.Background(), cli.Env{
		Stdout: &out, Stderr: &errb, HTTP: a.srv.Client(),
		Getenv: func(k string) string {
			return map[string]string{"LIQCTL_SERVER": a.srv.URL, "LIQCTL_API_KEY": "env-key"}[k]
		},
	}, []string{"reconciliation", "report"})
	if code != 0 {
		t.Fatalf("exit %d %q", code, errb.String())
	}
	if s := a.only(t); s.Key != "env-key" {
		t.Fatalf("key %q", s.Key)
	}
}

func TestFR_API_02_FlagsBeatEnvironment(t *testing.T) {
	a := newAPI(t, 200, `{}`)
	r := run(t, a, map[string]string{"LIQCTL_API_KEY": "env-key", "LIQCTL_SERVER": "http://127.0.0.1:1"}, nil, "reconciliation", "report")
	if r.Code != 0 || a.only(t).Key != "sekret" {
		t.Fatalf("%+v", r)
	}
}

func TestFR_API_02_MissingServerOrKeyIsUsageError(t *testing.T) {
	r := run(t, nil, nil, nil, "reconciliation", "report")
	if r.Code != 2 || r.ErrOut == "" {
		t.Fatalf("%+v", r)
	}
	var out, errb bytes.Buffer
	code := cli.Execute(context.Background(), cli.Env{Stdout: &out, Stderr: &errb}, []string{"--server", "http://x", "reconciliation", "report"})
	if code != 2 || !strings.Contains(strings.ToLower(errb.String()), "api") {
		t.Fatalf("no key: %d %q", code, errb.String())
	}
}

func TestFR_API_02_NonSuccessExitsOneWithErrorCodeAndMessage(t *testing.T) {
	for status, body := range map[int]string{
		409: `{"error":{"code":"market_open","message":"market is open"},"requestId":"r"}`,
		422: `{"error":{"code":"insufficient_escrow","message":"insufficient escrow"},"requestId":"r"}`,
		401: `{"error":{"code":"unauthorized","message":"bad key"},"requestId":"r"}`,
		503: `{"error":{"code":"stale_price","message":"stale price"},"requestId":"r"}`,
	} {
		a := newAPI(t, status, body)
		r := run(t, a, nil, nil, "liquidation", "cure", "req-5")
		var e struct {
			Error struct{ Code, Message string }
		}
		_ = json.Unmarshal([]byte(body), &e)
		if r.Code != 1 || !strings.Contains(r.ErrOut, e.Error.Code) || !strings.Contains(r.ErrOut, e.Error.Message) {
			t.Errorf("status %d: exit %d stderr %q", status, r.Code, r.ErrOut)
		}
		if strings.Contains(r.Out, e.Error.Code) {
			t.Errorf("status %d: error printed on stdout", status)
		}
	}
}

func TestFR_API_02_NonJSONErrorBodyStillReported(t *testing.T) {
	a := newAPI(t, 502, "<html>bad gateway</html>")
	r := run(t, a, nil, nil, "reconciliation", "report")
	if r.Code != 1 || !strings.Contains(r.ErrOut, "502") {
		t.Fatalf("%+v", r)
	}
}

func TestFR_API_02_UnreachableServerExitsOne(t *testing.T) {
	var out, errb bytes.Buffer
	code := cli.Execute(context.Background(), cli.Env{Stdout: &out, Stderr: &errb},
		[]string{"--server", "http://127.0.0.1:1", "--api-key", "k", "reconciliation", "report"})
	if code != 1 || errb.Len() == 0 {
		t.Fatalf("%d %q", code, errb.String())
	}
}

func TestFR_API_02_UsageErrors(t *testing.T) {
	a := newAPI(t, 200, `{}`)
	for _, args := range [][]string{
		{}, {"nonsense"}, {"liquidation"}, {"liquidation", "nonsense"}, {"liquidation", "cure"},
		{"liquidation", "cure", "a", "b"}, {"liquidation", "cancel", "r1"}, {"liquidation", "cancel", "r1", "--reason", "whatever"},
		{"provider", "register", "--name", "x"}, {"commitment", "post", "--asset", "bad-asset"},
		{"commitment", "post", "--asset", asset, "--quantity", "1"}, {"escrow", "deposit", "--provider", "p"},
		{"capacity", "curve"}, {"capacity", "curve", "--asset", "TSLAx"}, {"backtest"}, {"backtest", "run"}, {"bench"},
		{"liquidation", "submit", "--position", "p", "--asset", asset, "--quantity", "1", "--max-discount-bp", "abc", "--eligible-at", "2026-03-06T11:00:00Z", "--health-factor-bp", "9500"},
		{"liquidation", "submit", "--position", "p", "--asset", asset, "--quantity", "1", "--max-discount-bp", "3.5", "--eligible-at", "2026-03-06T11:00:00Z", "--health-factor-bp", "9500"},
		{"--bogus-flag", "reconciliation", "report"},
	} {
		r := run(t, a, nil, &fakeRunner{}, args...)
		if r.Code != 2 {
			t.Errorf("%v: exit %d, want 2 (stderr %q)", args, r.Code, r.ErrOut)
		}
		if r.ErrOut == "" {
			t.Errorf("%v: no usage message", args)
		}
	}
	if len(a.reqs) != 0 {
		t.Fatalf("API reached by a usage error: %+v", a.reqs)
	}
}

func TestFR_API_02_NoArgsPrintsUsageListingCommands(t *testing.T) {
	r := run(t, nil, nil, nil)
	if r.Code != 2 {
		t.Fatalf("exit %d", r.Code)
	}
	for _, w := range []string{"provider", "commitment", "capacity", "liquidation", "auction", "escrow", "reconciliation", "backtest", "bench"} {
		if !strings.Contains(r.ErrOut, w) {
			t.Errorf("usage lacks %q:\n%s", w, r.ErrOut)
		}
	}
}

func TestFR_API_02_BacktestRunCallsRunner(t *testing.T) {
	fr := &fakeRunner{out: "report-ok\n"}
	r := run(t, nil, nil, fr, "backtest", "run", "scenario-3")
	if r.Code != 0 || fr.scenario != "scenario-3" || r.Out != "report-ok\n" {
		t.Fatalf("%+v scenario=%q", r, fr.scenario)
	}
}

func TestFR_API_02_BacktestDoesNotNeedServerOrKey(t *testing.T) {
	fr := &fakeRunner{}
	r := run(t, nil, nil, fr, "backtest", "run", "s1")
	if r.Code != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestFR_API_02_BenchRunCallsRunner(t *testing.T) {
	fr := &fakeRunner{out: "bench-ok\n"}
	r := run(t, nil, nil, fr, "bench", "run")
	if r.Code != 0 || fr.bench != 1 || r.Out != "bench-ok\n" {
		t.Fatalf("%+v bench=%d", r, fr.bench)
	}
}

func TestFR_API_02_RunnerErrorExitsOne(t *testing.T) {
	fr := &fakeRunner{err: errors.New("scenario file corrupt")}
	r := run(t, nil, nil, fr, "backtest", "run", "s1")
	if r.Code != 1 || !strings.Contains(r.ErrOut, "scenario file corrupt") {
		t.Fatalf("%+v", r)
	}
	r = run(t, nil, nil, fr, "bench", "run")
	if r.Code != 1 || !strings.Contains(r.ErrOut, "scenario file corrupt") {
		t.Fatalf("%+v", r)
	}
}

func TestFR_API_02_BacktestAndBenchNotYetWiredWithoutRunner(t *testing.T) {
	for _, args := range [][]string{{"backtest", "run", "s1"}, {"bench", "run"}} {
		r := run(t, nil, nil, nil, args...)
		if r.Code != 1 || !strings.Contains(r.ErrOut, "not yet wired") {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if !strings.Contains(cli.ErrNotWired.Error(), "not yet wired") {
		t.Fatalf("ErrNotWired text %q", cli.ErrNotWired)
	}
}

func TestFR_API_02_RunnerReceivesCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var got error
	r := &ctxRunner{f: func(c context.Context) { got = c.Err() }}
	var out, errb bytes.Buffer
	cli.Execute(ctx, cli.Env{Stdout: &out, Stderr: &errb, Runner: r}, []string{"bench", "run"})
	if got == nil {
		t.Fatal("context not propagated to the runner")
	}
}

type ctxRunner struct{ f func(context.Context) }

func (c *ctxRunner) Backtest(ctx context.Context, _ string, _ io.Writer) error { c.f(ctx); return nil }
func (c *ctxRunner) Bench(ctx context.Context, _ io.Writer) error              { c.f(ctx); return nil }

func TestFR_API_02_ServerURLTrailingSlashTolerated(t *testing.T) {
	a := newAPI(t, 200, `{}`)
	var out, errb bytes.Buffer
	code := cli.Execute(context.Background(), cli.Env{Stdout: &out, Stderr: &errb, HTTP: a.srv.Client()},
		[]string{"--server", a.srv.URL + "/", "--api-key", "k", "reconciliation", "report"})
	if code != 0 || a.only(t).Path != "/v1/reconciliation" {
		t.Fatalf("%d %q %+v", code, errb.String(), a.reqs)
	}
}

func TestFR_API_02_IDsInPathAreEscaped(t *testing.T) {
	a := newAPI(t, 200, `{}`)
	r := run(t, a, nil, nil, "liquidation", "status", "a/b?c")
	if r.Code != 0 {
		t.Fatalf("%+v", r)
	}
	s := a.only(t)
	if strings.Contains(s.Query, "c") && s.Query != "" {
		t.Fatalf("id leaked into the query: %q", s.Query)
	}
}

func TestFR_API_02_APIKeyNeverPrinted(t *testing.T) {
	a := newAPI(t, 401, `{"error":{"code":"unauthorized","message":"bad key"}}`)
	r := run(t, a, nil, nil, "liquidation", "cure", "req-5")
	if strings.Contains(r.Out+r.ErrOut, "sekret") {
		t.Fatal("api key printed")
	}
}

// dirRunner is a Runner that also writes a benchmark directory (report.md and extra files).
type dirRunner struct {
	fakeRunner
	dir string
}

func (d *dirRunner) BenchDir(_ context.Context, dir string) error {
	d.dir = dir
	return os.WriteFile(filepath.Join(dir, "extra.csv"), []byte("a,b\n"), 0o600)
}

// D-130 (3): with -o, a Runner that can write a directory writes the report and its extra files itself.
func TestFR_API_02_BenchRunOutDirUsesTheDirectoryRunner(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bench")
	dr := &dirRunner{}
	r := run(t, nil, nil, dr, "bench", "run", "-o", dir)
	if r.Code != 0 || dr.dir != dir {
		t.Fatalf("%+v dir=%q", r, dr.dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "extra.csv")); err != nil {
		t.Errorf("extra file not written: %v", err)
	}
	if dr.bench != 0 {
		t.Errorf("the plain Bench was also called %d times", dr.bench)
	}
}
