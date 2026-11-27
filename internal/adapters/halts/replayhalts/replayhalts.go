// Package replayhalts is a HaltFeed that replays halts from a CSV file.
package replayhalts

import (
	"context"
	"io"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
)

// Feed serves a fixed list of halts.
type Feed struct{}

// Parse reads CSV with the header `symbol,chain,address,start,resumption`;
// start and resumption are RFC 3339 instants, resumption may be empty (none
// known). A bad header, row width, asset, instant, or resumption not after
// start wraps shared.ErrInvalidValue.
func Parse(r io.Reader) (*Feed, error) { panic("unimplemented") }

// Load reads the file; a missing file wraps fs.ErrNotExist.
func Load(path string) (*Feed, error) { panic("unimplemented") }

// ActiveHalts implements ports.HaltFeed.ActiveHalts.
func (*Feed) ActiveHalts(ctx context.Context, at time.Time) ([]schedule.Halt, error) {
	panic("unimplemented")
}

// HaltsBetween implements ports.HaltFeed.HaltsBetween (D-51); from after to
// wraps shared.ErrInvalidValue.
func (*Feed) HaltsBetween(ctx context.Context, from, to time.Time) ([]schedule.Halt, error) {
	panic("unimplemented")
}
