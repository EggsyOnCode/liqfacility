package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/cli"
)

const root = "../.."

// FR-BT-01: the runner injected into the CLI is the in-process harness.
func TestFR_BT_01_NewRunnerBacktestRunsTheScenario(t *testing.T) {
	var out bytes.Buffer
	if err := newRunner(root).Backtest(context.Background(), filepath.Join(root, "testdata", "scenarios", "02_moderate_shock.yaml"), &out); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Metrics struct {
			FillCount int `json:"fill_count"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil || doc.Metrics.FillCount != 3 {
		t.Fatalf("report %v fill_count %d: %s", err, doc.Metrics.FillCount, out.String())
	}
}

// D-33 and M10: the benchmark runner is still not wired.
func TestFR_BT_01_NewRunnerBenchIsNotWired(t *testing.T) {
	if err := newRunner(root).Bench(context.Background(), &bytes.Buffer{}); !errors.Is(err, cli.ErrNotWired) {
		t.Fatalf("Bench error = %v, want cli.ErrNotWired", err)
	}
}

func buildLiqctl(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "liqctl")
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("go toolchain not on PATH (run via make): %v", err)
	}
	cmd := exec.Command(goBin, "build", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func runLiqctl(t *testing.T, bin string, args ...string) (stdout, stderr []byte, err error) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = root
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	return o.Bytes(), e.Bytes(), err
}

// FR-BT-01 and FR-BT-04: the real binary runs a scenario, twice with identical bytes, to stdout and with -o.
func TestFR_BT_04_LiqctlBacktestRunIsByteIdentical(t *testing.T) {
	bin := buildLiqctl(t)
	scen := "testdata/scenarios/03_severe_shock.yaml"
	a, errA, err := runLiqctl(t, bin, "backtest", "run", scen)
	if err != nil {
		t.Fatalf("run 1: %v\n%s", err, errA)
	}
	if strings.Contains(string(errA), "not yet wired") {
		t.Fatalf("backtest run still reports not yet wired: %s", errA)
	}
	b, _, err := runLiqctl(t, bin, "backtest", "run", scen)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Fatalf("two runs differ (%d and %d bytes)", len(a), len(b))
	}
	if !json.Valid(a) {
		t.Fatalf("stdout is not JSON: %s", a)
	}
	outFile := filepath.Join(t.TempDir(), "report.json")
	stdout, stderr, err := runLiqctl(t, bin, "backtest", "run", scen, "-o", outFile)
	if err != nil || len(stdout) != 0 {
		t.Fatalf("-o run: %v stdout %q stderr %s", err, stdout, stderr)
	}
	got, err := os.ReadFile(outFile)
	if err != nil || !bytes.Equal(got, a) {
		t.Fatalf("-o file differs from stdout output (%v, %d vs %d bytes)", err, len(got), len(a))
	}
}

func TestFR_BT_01_LiqctlBacktestRunErrors(t *testing.T) {
	bin := buildLiqctl(t)
	_, stderr, err := runLiqctl(t, bin, "backtest", "run", "testdata/scenarios/no_such_scenario.yaml")
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 1 || !strings.Contains(string(stderr), "no_such_scenario") {
		t.Fatalf("err %v stderr %s, want exit 1 naming the file", err, stderr)
	}
	// bench stays unwired.
	_, stderr, err = runLiqctl(t, bin, "bench", "run")
	if !errors.As(err, &ee) || !strings.Contains(string(stderr), "not yet wired") {
		t.Fatalf("bench: err %v stderr %s", err, stderr)
	}
}

// FR-BT-04: `make backtest-determinism` runs liqctl backtest run twice on a scenario and cmps the outputs.
func TestFR_BT_04_MakefileDeterminismTarget(t *testing.T) {
	mk, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mk), "\nbacktest-determinism:") {
		t.Fatal("Makefile has no backtest-determinism target")
	}
	cmd := exec.Command("make", "-n", "backtest-determinism")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -n backtest-determinism: %v\n%s", err, out)
	}
	s := string(out)
	if strings.Count(s, "backtest run") < 2 || !strings.Contains(s, "cmp ") {
		t.Fatalf("target must run `backtest run` twice and cmp the outputs; make -n printed:\n%s", s)
	}
	if !strings.Contains(string(mk), "backtest-determinism") || !strings.Contains(string(mk), ".PHONY") {
		t.Error("target should be declared .PHONY")
	}
}
