package capacity

import (
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func (b *Book) slice(id shared.ReservationID) (*reservation, error) {
	r, ok := b.resByID[id]
	if !ok {
		return nil, fmt.Errorf("%w: reservation %s", shared.ErrNotFound, id)
	}
	return b.ownSlice(r), nil
}

// settle takes a slice out of the open set (Held or Settling) into a final state.
func settle(r *reservation, final ReservationState) {
	if r.state == ReservationStateHeld {
		r.cm.heldN--
	}
	r.cm.openN--
	r.state = final
}

// releaseSlice returns a slice's quantity to its commitment and builds the event.
func (b *Book) releaseSlice(r *reservation, reason events.ReleaseReason, now time.Time) events.Event {
	c := r.cm
	settle(r, ReservationStateReleased)
	c.reserved.Sub(c.reserved, r.qty)
	c.free.Add(c.free, r.qty)
	return events.ReservationReleased{
		Meta: b.meta(now), Asset: b.asset, ReservationID: r.id, CommitmentID: c.id, RequestID: r.request,
		Quantity: quantityOf(r.qty), Reason: reason,
	}
}

// releaseAllowed checks the reason against the slice state (D-59).
func releaseAllowed(r *reservation, reason events.ReleaseReason) error {
	if !reason.IsValid() {
		return fmt.Errorf("%w: release reason %q", shared.ErrInvalidValue, reason)
	}
	ok := false
	switch r.state {
	case ReservationStateHeld:
		ok = reason == events.ReleaseReasonCured || reason == events.ReleaseReasonCancelled || reason == events.ReleaseReasonFillRefused
	case ReservationStateSettling:
		ok = reason == events.ReleaseReasonSettlementFailed
	}
	if !ok {
		return fmt.Errorf("%w: cannot release a %s slice with reason %s", shared.ErrInvalidTransition, r.state, reason)
	}
	return nil
}

// Release returns a slice's capacity (FR-COM-07, D-59). Held slices accept
// cured, cancelled and fill_refused; Settling slices accept only
// settlement_failed. At or after the commitment's window end the event's reason
// is window_ended, the quantity does not become available again and, once no
// Held or Settling slice is left, CommitmentExpired follows (D-60).
func (b *Book) Release(id shared.ReservationID, reason events.ReleaseReason, now time.Time) ([]events.Event, error) {
	r, err := b.slice(id)
	if err != nil {
		return nil, err
	}
	if err := releaseAllowed(r, reason); err != nil {
		return nil, err
	}
	if r.cm.ended(now) {
		reason = events.ReleaseReasonWindowEnded
	}
	evs := []events.Event{b.releaseSlice(r, reason, now)}
	if r.cm.expirable(now) {
		evs = append(evs, b.expiredEvent(r.cm, now))
		b.prune(map[*commitment]bool{r.cm: true})
	}
	return b.done(now, evs, nil)
}

// Pin moves a Held slice to Settling (D-63), atomically with the fill decision.
// fillQty must be positive and at most the slice quantity. A smaller fillQty
// shrinks the slice and releases the rest with ReleaseReasonDebtCapped (D-59).
func (b *Book) Pin(id shared.ReservationID, fillQty shared.Quantity, now time.Time) ([]events.Event, error) {
	r, err := b.slice(id)
	if err != nil {
		return nil, err
	}
	if r.state != ReservationStateHeld {
		return nil, fmt.Errorf("%w: only a held slice can be pinned, %s is %s", shared.ErrInvalidTransition, id, r.state)
	}
	if !fillQty.IsValid() || fillQty.IsZero() || fillQty.Units().Cmp(r.qty) > 0 {
		return nil, fmt.Errorf("%w: pin quantity must be positive and at most the slice", shared.ErrInvalidValue)
	}
	var evs []events.Event
	if rest := new(big.Int).Sub(r.qty, fillQty.Units()); rest.Sign() > 0 {
		c := r.cm
		c.reserved.Sub(c.reserved, rest)
		c.free.Add(c.free, rest)
		r.qty = fillQty.Units()
		evs = append(evs, events.ReservationReleased{
			Meta: b.meta(now), Asset: b.asset, ReservationID: r.id, CommitmentID: c.id, RequestID: r.request,
			Quantity: quantityOf(rest), Reason: events.ReleaseReasonDebtCapped,
		})
	}
	r.cm.heldN--
	r.state = ReservationStateSettling
	return b.done(now, evs, nil)
}

// Consume turns a Settling slice into Consumed on the settlement receipt
// (FR-COM-06, D-23, D-63). fillQty must equal the slice quantity. It raises
// ReservationConsumed, then CommitmentExhausted when the commitment is fully
// consumed (D-54) or CommitmentExpired when its window has ended and nothing is
// left in flight (D-60); the commitment is then pruned.
func (b *Book) Consume(id shared.ReservationID, fillQty shared.Quantity, now time.Time) ([]events.Event, error) {
	r, err := b.slice(id)
	if err != nil {
		return nil, err
	}
	if r.state != ReservationStateSettling {
		return nil, fmt.Errorf("%w: only a settling slice can be consumed, %s is %s", shared.ErrInvalidTransition, id, r.state)
	}
	if !fillQty.IsValid() || fillQty.Units().Cmp(r.qty) != 0 {
		return nil, fmt.Errorf("%w: consume quantity must equal the pinned quantity", shared.ErrInvalidValue)
	}
	c := r.cm
	settle(r, ReservationStateConsumed)
	c.reserved.Sub(c.reserved, r.qty)
	c.consumed.Add(c.consumed, r.qty)
	evs := []events.Event{events.ReservationConsumed{
		Meta: b.meta(now), Asset: b.asset, ReservationID: r.id, CommitmentID: c.id, RequestID: r.request,
		Quantity: quantityOf(r.qty),
	}}
	switch {
	case c.consumed.Cmp(c.total) == 0:
		evs = append(evs, events.CommitmentExhausted{
			Meta: b.meta(now), Asset: b.asset, CommitmentID: c.id, ProviderID: c.provider,
			ConsumedQuantity: quantityOf(c.consumed),
		})
		b.prune(map[*commitment]bool{c: true})
	case c.expirable(now):
		evs = append(evs, b.expiredEvent(c, now))
		b.prune(map[*commitment]bool{c: true})
	}
	return b.done(now, evs, nil)
}

// Tick applies time (FR-COM-07, FR-COM-08, D-60): it releases Held slices whose
// TTL lapsed, ordered by (ExpiresAt, creation order), with reason ttl_expired or
// window_ended; Settling slices ignore the TTL (D-23). Then it expires every
// commitment whose window ended and that has no Held or Settling slice, in
// posting order, and prunes it. Idempotent for an unchanged now.
func (b *Book) Tick(now time.Time) ([]events.Event, error) {
	var evs []events.Event
	for _, r := range b.lapsedSlices(now) {
		r = b.ownSlice(r)
		reason := events.ReleaseReasonTTLExpired
		if r.cm.ended(now) {
			reason = events.ReleaseReasonWindowEnded
		}
		evs = append(evs, b.releaseSlice(r, reason, now))
	}
	gone := map[*commitment]bool{}
	for _, c := range b.all {
		if c.expirable(now) {
			evs = append(evs, b.expiredEvent(c, now))
			gone[c] = true
		}
	}
	b.prune(gone)
	return b.done(now, evs, nil)
}

// lapsedSlices lists the Held slices whose TTL has lapsed, oldest expiry first.
func (b *Book) lapsedSlices(now time.Time) []*reservation {
	var out []*reservation
	for _, c := range b.all {
		if c.heldN == 0 {
			continue
		}
		for _, r := range c.slices {
			if r.state == ReservationStateHeld && !r.expiresAt.After(now) {
				out = append(out, r)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].expiresAt.Equal(out[j].expiresAt) {
			return out[i].expiresAt.Before(out[j].expiresAt)
		}
		return out[i].seq < out[j].seq
	})
	return out
}
