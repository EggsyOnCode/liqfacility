package liquidation

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// FillHealthVerdict is the result of the fill-time health check (D-27).
type FillHealthVerdict struct {
	// Allowed is true when the fill may proceed.
	Allowed bool
	// Underwater is true when LTV >= 1 (10 000 bp): the fill is allowed to cap loss.
	Underwater bool
}

// CheckFillHealth is the D-27 fill-time health check, evaluated once on the
// fill's highest leg discount (D-59): a fill is allowed iff discount < 1 - LTV,
// that is, in exact integer arithmetic, iff for the cheapest leg
// price x 10 000 > reference x ltvBasisPoints. Equality is refused. When
// ltvBasisPoints >= 10 000 the position is underwater: the fill is allowed and
// Underwater is true. A negative LTV, no legs or an invalid reference price
// returns shared.ErrInvalidValue.
func CheckFillHealth(reference shared.Price, legs []events.FillLeg, ltvBasisPoints int64) (FillHealthVerdict, error) {
	panic("unimplemented")
}

// CheckPriceFresh enforces the FR-LIQ-05 staleness limit: an observation is
// fresh iff now - observedAt <= limit (exactly the limit is fresh; an
// observation after now is fresh). Older returns shared.ErrStalePrice; a zero
// observedAt or non-positive limit shared.ErrInvalidValue.
func CheckPriceFresh(observedAt, now time.Time, limit time.Duration) error { panic("unimplemented") }

// MarkAction is what the use case does with a position's queue mark after a transition (D-65).
type MarkAction string

// Mark actions.
const (
	// MarkActionRefresh means call MarkQueued to refresh validUntil: a request of the position is still live.
	MarkActionRefresh MarkAction = "refresh"
	// MarkActionClear means call ClearQueued: no request of the position is live.
	MarkActionClear MarkAction = "clear"
)

// QueueMarkAction is the pure D-65 sibling rule over the states of every request
// of one (venue, position): refresh when any is non-final (Pending, Reserved,
// Queued, InAuction, Settling), clear only when none is (including no requests).
func QueueMarkAction(states []shared.RequestState) MarkAction { panic("unimplemented") }
