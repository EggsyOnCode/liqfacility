package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FR-BL-06: `bench run -o dir` writes the report into dir/report.md instead of stdout.
func TestFR_BL_06_BenchRunOutputDirWritesReportMd(t *testing.T) {
	fr := &fakeRunner{out: "# Benchmark report\n"}
	dir := filepath.Join(t.TempDir(), "out", "bench")
	r := run(t, nil, nil, fr, "bench", "run", "-o", dir)
	if r.Code != 0 || fr.bench != 1 || r.Out != "" {
		t.Fatalf("%+v bench=%d", r, fr.bench)
	}
	got, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil || string(got) != "# Benchmark report\n" {
		t.Fatalf("report.md = %q, %v", got, err)
	}
}

func TestFR_BL_06_BenchRunOutputDirNotCreatedOnRunnerError(t *testing.T) {
	fr := &fakeRunner{err: os.ErrInvalid}
	dir := filepath.Join(t.TempDir(), "bench")
	r := run(t, nil, nil, fr, "bench", "run", "-o", dir)
	if r.Code != 1 || !strings.Contains(r.ErrOut, "invalid argument") {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(dir, "report.md")); err == nil {
		t.Error("report.md written although the benchmark failed")
	}
}

func TestFR_BL_06_BenchRunRejectsPositionalArguments(t *testing.T) {
	fr := &fakeRunner{}
	if r := run(t, nil, nil, fr, "bench", "run", "extra"); r.Code == 0 || fr.bench != 0 {
		t.Fatalf("%+v bench=%d", r, fr.bench)
	}
}
