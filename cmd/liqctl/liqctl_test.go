package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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

// FR-BL-06: the benchmark runner renders the committed report. LIQCTL_BENCH_GRID=reduced selects the reduced fixture
// grid (FR-BL-14), which keeps make ci fast and is committed as testdata/benchmark/report_reduced.md; `make bench` runs the
// full grid into docs/benchmark/report.md.
func TestFR_BL_06_NewRunnerBenchWritesTheReport(t *testing.T) {
	t.Setenv("LIQCTL_BENCH_GRID", "reduced")
	var out bytes.Buffer
	if err := newRunner(root).Bench(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(root, "testdata", "benchmark", "report_reduced.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatal("Bench output differs from testdata/benchmark/report_reduced.md")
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

// FR-BL-06 and FR-BL-07: the real binary runs the benchmark, twice with identical bytes, to stdout and with -o dir.
func TestFR_BL_07_LiqctlBenchRunIsByteIdentical(t *testing.T) {
	t.Setenv("LIQCTL_BENCH_GRID", "reduced")
	bin := buildLiqctl(t)
	a, errA, err := runLiqctl(t, bin, "bench", "run")
	if err != nil {
		t.Fatalf("run 1: %v\n%s", err, errA)
	}
	if strings.Contains(string(errA), "not yet wired") {
		t.Fatalf("bench run still not wired: %s", errA)
	}
	b, _, err := runLiqctl(t, bin, "bench", "run")
	if err != nil || len(a) == 0 || !bytes.Equal(a, b) {
		t.Fatalf("two runs differ or failed: %v (%d and %d bytes)", err, len(a), len(b))
	}
	if !strings.Contains(string(a), "perp-reconstructed reference") {
		t.Error("report lacks the perp-reconstructed reference wording")
	}
	dir := filepath.Join(t.TempDir(), "bench")
	stdout, stderr, err := runLiqctl(t, bin, "bench", "run", "-o", dir)
	if err != nil || len(stdout) != 0 {
		t.Fatalf("-o run: %v stdout %q stderr %s", err, stdout, stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil || !bytes.Equal(got, a) {
		t.Fatalf("-o report.md differs from stdout output (%v, %d vs %d bytes)", err, len(got), len(a))
	}
}

// FR-BL-06: `make bench` is a declared, phony target that runs `liqctl bench run -o docs/benchmark`.
func TestFR_BL_06_MakefileBenchTarget(t *testing.T) {
	mk, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mk), "\nbench:") {
		t.Fatal("Makefile has no bench target")
	}
	cmd := exec.Command("make", "-n", "bench")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -n bench: %v\n%s", err, out)
	}
	if s := string(out); !strings.Contains(s, "bench run") || !strings.Contains(s, "docs/benchmark") {
		t.Fatalf("target must run `bench run -o docs/benchmark`; make -n printed:\n%s", s)
	}
	phony := regexp.MustCompile(`(?m)^\.PHONY:.*\bbench\b`)
	if !phony.MatchString(string(mk)) {
		t.Error("bench must be declared .PHONY")
	}
}

// FR-BL-14: an unknown LIQCTL_BENCH_GRID is an error naming the variable, never a silent fallback to one of the grids.
func TestFR_BL_14_BenchGridEnvironmentValueIsValidated(t *testing.T) {
	t.Setenv("LIQCTL_BENCH_GRID", "huge")
	var out bytes.Buffer
	err := newRunner(root).Bench(context.Background(), &out)
	if err == nil || !strings.Contains(err.Error(), "LIQCTL_BENCH_GRID") {
		t.Fatalf("err = %v, want one naming LIQCTL_BENCH_GRID", err)
	}
	if out.Len() != 0 {
		t.Errorf("%d bytes written on error", out.Len())
	}
}

// D-130 (3): `bench run -o dir` also writes the chart-ready required capacity series next to report.md, deterministically.
func TestFR_BL_15_LiqctlBenchRunOutDirWritesTheRequiredCapacityCSV(t *testing.T) {
	t.Setenv("LIQCTL_BENCH_GRID", "reduced")
	bin := buildLiqctl(t)
	dir := filepath.Join(t.TempDir(), "bench")
	if _, stderr, err := runLiqctl(t, bin, "bench", "run", "-o", dir); err != nil {
		t.Fatalf("-o run: %v\n%s", err, stderr)
	}
	csv, err := os.ReadFile(filepath.Join(dir, "required_capacity.csv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(csv)), "\n")
	if lines[0] != "lltv_bp,stress,asset,stress_drop_bp,analytic_bp,simulated_bp,difference_bp" || len(lines) < 5 {
		t.Fatalf("required_capacity.csv = %q", csv)
	}
	md, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil || !strings.Contains(string(md), "required_capacity.csv") {
		t.Fatalf("report.md does not point at the CSV (%v)", err)
	}
}
