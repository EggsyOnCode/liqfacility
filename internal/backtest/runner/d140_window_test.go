package runner_test

import (
	"context"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// D-140 (verifier follow-up): a commitment window longer than the configured maximum must fail the
// run loudly. Before, the runner treated the rejection as an ordinary refusal and the facility
// silently made no fills, which is how the holiday-closure bug went unnoticed.
func TestD140_CommitmentWindowBeyondMaxFailsTheRunLoudly(t *testing.T) {
	sc, err := runner.BuildWeekend(realDir, "TSLA", "2026-01-16", runner.DefaultBuildOptions())
	if err != nil {
		t.Fatal(err)
	}
	if sc.Actions[0].Kind != scenario.ActionPostCommitment {
		t.Fatal("first action is not the commitment")
	}
	sc.Actions[0].WindowEnd = sc.Actions[0].WindowStart.Add(400 * time.Hour)
	if _, err := runner.Run(context.Background(), sc, runner.Options{Root: btRoot}); err == nil {
		t.Fatal("a commitment window beyond the maximum must fail the run, not be dropped silently")
	}
}
