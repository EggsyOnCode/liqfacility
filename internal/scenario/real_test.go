package scenario_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

func realFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoRoot(), "testdata", "scenarios", "real", "*.yaml"))
	if err != nil || len(files) < 3 {
		t.Fatalf("%d files in testdata/scenarios/real (%v), want at least 3 real-weekend scenarios", len(files), err)
	}
	return files
}

// FR-BT-02, D-32, D-36: the real-weekend scenarios are declarative files built from the perp-reconstructed
// reference path, the official Monday open and the positions file.
func TestFR_BT_02_RealScenarioFilesLoad(t *testing.T) {
	names := map[string]bool{}
	for _, f := range realFiles(t) {
		sc, err := scenario.Load(f)
		if err != nil {
			t.Fatalf("Load(%s): %v", f, err)
		}
		if names[sc.Name] || !strings.HasPrefix(sc.Name, "real_") {
			t.Errorf("%s: name %q repeated or not real_*", f, sc.Name)
		}
		names[sc.Name] = true
		if sc.Tick <= 0 || sc.Tick > time.Minute || !sc.Start.Before(sc.End) {
			t.Errorf("%s: tick %s, window %s..%s", f, sc.Tick, sc.Start, sc.End)
		}
		if len(sc.Assets) != 1 || len(sc.Prices[sc.Assets[0].Symbol]) < 10 {
			t.Errorf("%s: want one asset with a perp-reconstructed path of many points", f)
		}
		if len(sc.Opens[sc.Assets[0].Symbol]) != 1 {
			t.Errorf("%s: want the official Monday open", f)
		}
		if len(sc.Positions) < 5 || len(sc.Venues) < 1 || len(sc.Providers) < 1 {
			t.Errorf("%s: %d positions, %d venues, %d providers", f, len(sc.Positions), len(sc.Venues), len(sc.Providers))
		}
		commits := 0
		for _, a := range sc.Actions {
			if a.Kind == scenario.ActionPostCommitment {
				commits++
			}
		}
		if commits != 1 {
			t.Errorf("%s: %d commitments, want 1", f, commits)
		}
	}
}

// FR-BT-02: the HTTP-driven runner replays every real scenario without error and
// without bad debt; at least one of them liquidates through the facility.
func TestFR_BT_02_RealScenariosRunOverHTTP(t *testing.T) {
	filled := 0
	for _, f := range realFiles(t) {
		sc, err := scenario.Load(f)
		if err != nil {
			t.Fatal(err)
		}
		rep, err := scenario.Run(context.Background(), sc, scenario.Options{Root: repoRoot()})
		if err != nil {
			t.Fatalf("Run(%s): %v", f, err)
		}
		if rep.BadDebt != "0.000000" {
			t.Errorf("%s: bad debt %s", f, rep.BadDebt)
		}
		for _, a := range rep.API {
			if a.Status >= 400 {
				t.Errorf("%s: API call %s %s refused with %d %s", f, a.Method, a.Path, a.Status, a.Code)
			}
		}
		filled += len(rep.Fills)
	}
	if filled == 0 {
		t.Fatal("no real scenario produced a fill")
	}
}
