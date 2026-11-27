package runner_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// FR-BT-01: Runner.Backtest is what liqctl calls; it writes the JSON report.
func TestFR_BT_01_BacktestWritesTheJSONReport(t *testing.T) {
	var out bytes.Buffer
	if err := (runner.Runner{Root: btRoot}).Backtest(context.Background(), btScenarioPath("02_moderate_shock"), &out); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Scenario string `json:"scenario"`
		Metrics  struct {
			FillCount int    `json:"fill_count"`
			BadDebt   string `json:"bad_debt"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out.String())
	}
	if doc.Scenario != "moderate_shock" || doc.Metrics.FillCount != 3 || doc.Metrics.BadDebt != "0.000000" {
		t.Fatalf("report %+v", doc)
	}
}

func TestFR_BT_01_BacktestMissingFile(t *testing.T) {
	var out bytes.Buffer
	err := (runner.Runner{Root: btRoot}).Backtest(context.Background(), filepath.Join(t.TempDir(), "nope.yaml"), &out)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v, want fs.ErrNotExist", err)
	}
	if out.Len() != 0 {
		t.Errorf("wrote %d bytes on error", out.Len())
	}
}

func TestFR_BT_01_BacktestInvalidScenarioFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(p, []byte("name: bad\nunknown_key: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := (runner.Runner{Root: btRoot}).Backtest(context.Background(), p, &out)
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("error = %v, want shared.ErrInvalidValue", err)
	}
	if out.Len() != 0 {
		t.Errorf("wrote %d bytes on error", out.Len())
	}
}

func TestFR_BT_01_BacktestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out bytes.Buffer
	err := (runner.Runner{Root: btRoot}).Backtest(ctx, btScenarioPath("02_moderate_shock"), &out)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if out.Len() != 0 {
		t.Errorf("wrote %d bytes on error", out.Len())
	}
}
