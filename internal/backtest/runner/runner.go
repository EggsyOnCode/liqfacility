package runner

import (
	"context"
	"io"
)

// Runner serves `liqctl backtest run` (FR-BT-01, FR-BT-04).
type Runner struct {
	// Root is the repository root against which scenario calendars resolve.
	Root string
}

// Backtest loads the scenario file at path (relative to the working directory
// or absolute), runs it with Run and writes Result.JSON to out. A missing file
// wraps fs.ErrNotExist, an invalid scenario file wraps shared.ErrInvalidValue.
// Nothing is written to out on error.
func (r Runner) Backtest(ctx context.Context, path string, out io.Writer) error {
	panic("unimplemented")
}
