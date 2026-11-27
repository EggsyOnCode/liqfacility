package runner_test

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// btRoot is the repository root seen from this package's directory.
const btRoot = "../../.."

// synthetic scenario names (srs 9.4) and the real weekend scenarios of L12.
var btSynthetic = []string{
	"01_quiet_weekend", "02_moderate_shock", "03_severe_shock", "04_thin_auction",
	"05_cures", "06_trading_halt", "07_stale_price",
}

func btScenarioPath(name string) string {
	return filepath.Join(btRoot, "testdata", "scenarios", name+".yaml")
}

func btRealPath(name string) string {
	return filepath.Join(btRoot, "testdata", "scenarios", "real", name+".yaml")
}

func btLoad(t testing.TB, path string) *scenario.Scenario {
	t.Helper()
	sc, err := scenario.Load(path)
	if err != nil {
		t.Fatalf("Load(%s): %v", path, err)
	}
	return sc
}

// btRun runs a scenario file in process.
func btRun(t testing.TB, path string) *runner.Result {
	t.Helper()
	res, err := runner.Run(context.Background(), btLoad(t, path), runner.Options{Root: btRoot})
	if err != nil {
		t.Fatalf("Run(%s): %v", path, err)
	}
	return res
}

// btHTTP runs a scenario file through the HTTP-driven runner of L11.
func btHTTP(t testing.TB, path string) *scenario.Report {
	t.Helper()
	rep, err := scenario.Run(context.Background(), btLoad(t, path), scenario.Options{Root: btRoot})
	if err != nil {
		t.Fatalf("scenario.Run(%s): %v", path, err)
	}
	return rep
}

func btEventCount(r *runner.Result, name string) int {
	n := 0
	for _, e := range r.Events {
		if e.Name == name {
			n++
		}
	}
	return n
}

func equalScenario(a, b *scenario.Scenario) bool { return reflect.DeepEqual(a, b) }
