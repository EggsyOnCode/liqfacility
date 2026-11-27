package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FR-BT-04: `liqctl backtest run <scenario> -o <file>` writes the runner's report to the file, not to stdout.
func TestFR_BT_04_BacktestOutFlagWritesTheFile(t *testing.T) {
	fr := &fakeRunner{out: "{\"report\":true}\n"}
	dir := t.TempDir()
	for _, flag := range []string{"-o", "--o"} {
		out := filepath.Join(dir, "report"+flag+".json")
		r := run(t, nil, nil, fr, "backtest", "run", "scenario-7", flag, out)
		if r.Code != 0 || r.Out != "" {
			t.Fatalf("%s: %+v, want exit 0 and an empty stdout", flag, r)
		}
		got, err := os.ReadFile(out)
		if err != nil || string(got) != "{\"report\":true}\n" {
			t.Fatalf("%s: file = %q, %v", flag, got, err)
		}
		if fr.scenario != "scenario-7" {
			t.Fatalf("runner got scenario %q", fr.scenario)
		}
	}
}

func TestFR_BT_04_BacktestOutFlagReplacesAnExistingFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(out, []byte("old content that is longer than the new report"), 0o600); err != nil {
		t.Fatal(err)
	}
	fr := &fakeRunner{out: "new\n"}
	if r := run(t, nil, nil, fr, "backtest", "run", "s", "-o", out); r.Code != 0 {
		t.Fatalf("%+v", r)
	}
	if got, _ := os.ReadFile(out); string(got) != "new\n" {
		t.Fatalf("file = %q, want the old content replaced", got)
	}
}

func TestFR_BT_04_BacktestOutFlagUnwritablePathExitsOne(t *testing.T) {
	out := filepath.Join(t.TempDir(), "no-such-dir", "r.json")
	fr := &fakeRunner{out: "x"}
	r := run(t, nil, nil, fr, "backtest", "run", "s", "-o", out)
	if r.Code != 1 || !strings.Contains(r.ErrOut, "no-such-dir") {
		t.Fatalf("%+v, want exit 1 naming the path", r)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("file exists")
	}
}

func TestFR_BT_04_BacktestOutFlagNeedsAValue(t *testing.T) {
	fr := &fakeRunner{}
	if r := run(t, nil, nil, fr, "backtest", "run", "s", "-o"); r.Code != 2 {
		t.Fatalf("%+v, want usage exit 2", r)
	}
}

// A failing runner leaves no half-written report behind.
func TestFR_BT_04_BacktestOutFlagRunnerErrorWritesNothing(t *testing.T) {
	out := filepath.Join(t.TempDir(), "r.json")
	fr := &fakeRunner{err: os.ErrInvalid}
	r := run(t, nil, nil, fr, "backtest", "run", "s", "-o", out)
	if r.Code != 1 {
		t.Fatalf("%+v", r)
	}
	if b, err := os.ReadFile(out); err == nil && len(b) != 0 {
		t.Fatalf("file holds %q after a failed run", b)
	}
}
