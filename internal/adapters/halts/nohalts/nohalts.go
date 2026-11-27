// Package nohalts is the HaltFeed that never reports a halt.
package nohalts

import (
	"context"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Feed is the empty HaltFeed.
type Feed struct{}

// New returns the empty feed.
func New() *Feed { return &Feed{} }

// ActiveHalts always returns no halts.
func (*Feed) ActiveHalts(_ context.Context, _ time.Time) ([]schedule.Halt, error) {
	return nil, nil
}

// HaltsBetween returns no halts; from after to wraps shared.ErrInvalidValue.
func (*Feed) HaltsBetween(_ context.Context, from, to time.Time) ([]schedule.Halt, error) {
	if from.After(to) {
		return nil, fmt.Errorf("%w: halts window from %s is after to %s", shared.ErrInvalidValue, from, to)
	}
	return nil, nil
}
