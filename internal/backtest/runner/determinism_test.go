package runner_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
)

func btReports(t *testing.T, path string) (jsonOut, mdOut []byte) {
	t.Helper()
	res := btRun(t, path)
	j, err := res.JSON()
	if err != nil {
		t.Fatal(err)
	}
	m, err := res.Markdown()
	if err != nil {
		t.Fatal(err)
	}
	return j, m
}

// FR-BT-04: two runs of the same scenario produce byte-identical reports.
func TestFR_BT_04_TwoRunsAreByteIdentical(t *testing.T) {
	paths := map[string]string{
		"03_severe_shock":      btScenarioPath("03_severe_shock"),
		"04_thin_auction":      btScenarioPath("04_thin_auction"),
		"real_NVDA_2026-11-06": btRealPath("real_NVDA_2026-11-06"),
	}
	for name, path := range paths {
		t.Run(name, func(t *testing.T) {
			j1, m1 := btReports(t, path)
			j2, m2 := btReports(t, path)
			if !bytes.Equal(j1, j2) {
				t.Errorf("JSON reports differ between two runs (first difference at byte %d)", firstDiff(j1, j2))
			}
			if !bytes.Equal(m1, m2) {
				t.Errorf("Markdown reports differ between two runs (first difference at byte %d)", firstDiff(m1, m2))
			}
			if len(j1) == 0 || len(m1) == 0 {
				t.Error("empty report")
			}
		})
	}
}

// FR-BT-04: one scenario value replayed twice gives the same bytes too.
func TestFR_BT_04_SameScenarioValueReplayedTwice(t *testing.T) {
	sc := btLoad(t, btScenarioPath("03_severe_shock"))
	var outs [2][]byte
	for i := range outs {
		res, err := runner.Run(context.Background(), sc, runner.Options{Root: btRoot})
		if err != nil {
			t.Fatal(err)
		}
		if outs[i], err = res.JSON(); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(outs[0], outs[1]) {
		t.Fatalf("replaying one scenario value twice differs at byte %d", firstDiff(outs[0], outs[1]))
	}
}

// FR-BT-04: Runner.Backtest (what `liqctl backtest run` calls) is byte-stable too.
func TestFR_BT_04_RunnerBacktestIsByteIdentical(t *testing.T) {
	r := runner.Runner{Root: btRoot}
	var a, b bytes.Buffer
	for _, buf := range []*bytes.Buffer{&a, &b} {
		if err := r.Backtest(context.Background(), btScenarioPath("03_severe_shock"), buf); err != nil {
			t.Fatal(err)
		}
	}
	if a.Len() == 0 || !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatalf("Backtest outputs differ (lengths %d and %d)", a.Len(), b.Len())
	}
	res := btRun(t, btScenarioPath("03_severe_shock"))
	want, err := res.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), want) {
		t.Fatal("Backtest output is not Result.JSON of the run")
	}
}

func firstDiff(a, b []byte) int {
	for i := 0; i < min(len(a), len(b)); i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}
