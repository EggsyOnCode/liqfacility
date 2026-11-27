package runner

import (
	"context"
	"fmt"
	"io"

	"github.com/EggsyOnCode/liqfacility/internal/scenario"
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
	sc, err := scenario.Load(path)
	if err != nil {
		return err
	}
	res, err := Run(ctx, sc, Options{Root: r.Root})
	if err != nil {
		return err
	}
	doc, err := res.JSON()
	if err != nil {
		return err
	}
	if _, err := out.Write(doc); err != nil {
		return fmt.Errorf("backtest: writing report: %w", err)
	}
	return nil
}
