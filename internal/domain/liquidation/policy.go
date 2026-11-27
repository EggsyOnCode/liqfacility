package liquidation

import (
	"fmt"
	"math/big"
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
	if !reference.IsValid() || len(legs) == 0 || ltvBasisPoints < 0 {
		return FillHealthVerdict{}, fmt.Errorf("%w: fill health needs a reference price, legs and a non-negative LTV", shared.ErrInvalidValue)
	}
	cheapest, err := cheapestPrice(legs)
	if err != nil {
		return FillHealthVerdict{}, err
	}
	if ltvBasisPoints >= shared.BasisPointsDenominator {
		return FillHealthVerdict{Allowed: true, Underwater: true}, nil
	}
	lhs := new(big.Int).Mul(cheapest.Micros(), big.NewInt(shared.BasisPointsDenominator))
	rhs := new(big.Int).Mul(reference.Micros(), big.NewInt(ltvBasisPoints))
	return FillHealthVerdict{Allowed: lhs.Cmp(rhs) > 0}, nil
}

func cheapestPrice(legs []events.FillLeg) (shared.Price, error) {
	var cheapest shared.Price
	for i, l := range legs {
		if !l.Price.IsValid() {
			return shared.Price{}, fmt.Errorf("%w: leg %q has no valid price", shared.ErrInvalidValue, l.FillID)
		}
		if i == 0 || l.Price.Cmp(cheapest) < 0 {
			cheapest = l.Price
		}
	}
	return cheapest, nil
}

// CheckPriceFresh enforces the FR-LIQ-05 staleness limit: an observation is
// fresh iff now - observedAt <= limit (exactly the limit is fresh; an
// observation after now is fresh). Older returns shared.ErrStalePrice; a zero
// observedAt or non-positive limit shared.ErrInvalidValue.
func CheckPriceFresh(observedAt, now time.Time, limit time.Duration) error {
	if observedAt.IsZero() || limit <= 0 {
		return fmt.Errorf("%w: price observation needs a time and a positive staleness limit", shared.ErrInvalidValue)
	}
	if now.Sub(observedAt) > limit {
		return fmt.Errorf("%w: observed %v, now %v, limit %v", shared.ErrStalePrice, observedAt, now, limit)
	}
	return nil
}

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
func QueueMarkAction(states []shared.RequestState) MarkAction {
	for _, s := range states {
		if !s.IsFinal() {
			return MarkActionRefresh
		}
	}
	return MarkActionClear
}
