package runner_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/config"
)

// D-140: every closure of the benchmark data (holiday weekends are 89.5h) fits the facility's
// maximum capacity window, so a commitment can span the full closure.
func TestD140_EveryBenchmarkClosureFitsTheMaxWindow(t *testing.T) {
	max := config.Default().Capacity.MaxWindow
	for _, dir := range []string{"weekends", "coin_mstr"} {
		ws, err := runner.LoadWeekendsFile(filepath.Join("../../../testdata", dir, "weekends.csv"))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range ws {
			if d := w.WindowEnd.Sub(w.WindowStart); d > max {
				t.Errorf("%s %s %s: closure %v exceeds the maximum capacity window %v", dir, w.Symbol, w.FriDate.Format("2006-01-02"), d, max)
			}
		}
	}
}

// D-140: on the real MLK (2026-01-16) and July 3 (2026-07-02) closures the commitment is posted and
// the facility fills; before the fix the 89.5h window was rejected and nothing filled.
func TestD140_FacilityFillsOnHolidayClosures(t *testing.T) {
	for _, c := range []struct{ symbol, fri string }{
		{"TSLA", "2026-01-16"}, {"NVDA", "2026-01-16"}, {"META", "2026-01-16"},
		{"TSLA", "2026-07-02"}, {"NVDA", "2026-07-02"}, {"META", "2026-07-02"},
	} {
		sc, err := runner.BuildWeekend(realDir, c.symbol, c.fri, runner.DefaultBuildOptions())
		if err != nil {
			t.Fatal(err)
		}
		res, err := runner.Run(context.Background(), sc, runner.Options{Root: btRoot})
		if err != nil {
			t.Fatal(err)
		}
		posted := false
		for _, e := range res.Events {
			if e.Name == "CommitmentPosted" {
				posted = true
			}
		}
		if !posted {
			t.Errorf("%s %s: the full-closure commitment was not posted", c.symbol, c.fri)
		}
		if len(sc.Actions) > 1 && res.Metrics.FillCount == 0 {
			t.Errorf("%s %s: %d liquidations were submitted but the facility made no fill", c.symbol, c.fri, len(sc.Actions)-1)
		}
	}
}
