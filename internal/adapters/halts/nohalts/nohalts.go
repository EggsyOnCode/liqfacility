// Package nohalts is the HaltFeed that never reports a halt.
package nohalts

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
)

// Feed is the empty HaltFeed.
type Feed struct{}

// New returns the empty feed.
func New() *Feed { return &Feed{} }

// ActiveHalts always returns no halts.
func (*Feed) ActiveHalts(ctx context.Context, at time.Time) ([]schedule.Halt, error) {
	panic("unimplemented")
}

// HaltsBetween returns no halts; from after to wraps shared.ErrInvalidValue.
func (*Feed) HaltsBetween(ctx context.Context, from, to time.Time) ([]schedule.Halt, error) {
	panic("unimplemented")
}
