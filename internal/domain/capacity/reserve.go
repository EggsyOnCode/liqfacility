package capacity

import (
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Reserve allocates qty for a request across Active commitments before their
// window end, lowest discount first then earliest posted (FR-COM-06, I4),
// splitting across commitments. Events: CapacityReserved when something was
// reserved, then CapacityExhausted when the request could not be covered in
// full. qty zero or invalid, or an empty request ID, wraps shared.ErrInvalidValue.
func (b *Book) Reserve(request shared.RequestID, qty shared.Quantity, now time.Time) ([]events.Event, error) {
	if !request.IsValid() || !qty.IsValid() || qty.IsZero() {
		return nil, fmt.Errorf("%w: reserve needs a request ID and a positive quantity", shared.ErrInvalidValue)
	}
	slices, got := b.allocate(request, qty.Units(), now)
	var evs []events.Event
	if len(slices) > 0 {
		evs = append(evs, b.reservedEvent(slices, got, now))
	}
	if got.Cmp(qty.Units()) < 0 {
		evs = append(evs, events.CapacityExhausted{
			Meta: b.meta(now), Asset: b.asset, RequestID: request, Requested: qty, Reserved: quantityOf(got),
		})
	}
	return b.done(now, evs, nil)
}

// allocate walks the price-priority order and holds slices until want is covered.
func (b *Book) allocate(request shared.RequestID, want *big.Int, now time.Time) ([]*reservation, *big.Int) {
	left := new(big.Int).Set(want)
	got := new(big.Int)
	var slices []*reservation
	for _, c := range b.order {
		if left.Sign() == 0 {
			break
		}
		if !c.reservable(now) || c.free.Sign() <= 0 {
			continue
		}
		c = b.own(c)
		take := new(big.Int).Set(c.free)
		if take.Cmp(left) > 0 {
			take.Set(left)
		}
		slices = append(slices, b.hold(c, request, take, now))
		left.Sub(left, take)
		got.Add(got, take)
	}
	return slices, got
}

// hold creates a Held slice of take on c for the request.
func (b *Book) hold(c *commitment, request shared.RequestID, take *big.Int, now time.Time) *reservation {
	id := b.nextReservationID()
	r := &reservation{
		id: id, cm: c, request: request, qty: take, state: ReservationStateHeld,
		createdAt: now.UTC(), expiresAt: now.UTC().Add(b.cfg.ReservationTTL), seq: b.resSeq,
	}
	c.reserved.Add(c.reserved, take)
	c.free.Sub(c.free, take)
	c.heldN++
	c.openN++
	c.slices = append(c.slices, r)
	b.resByID[id] = r
	b.resByReq[request] = append(b.resByReq[request], r)
	return r
}

// reservedEvent builds CapacityReserved with the quantity-weighted average
// discount rounded down (PROVISIONAL D-L2-01).
func (b *Book) reservedEvent(slices []*reservation, total *big.Int, now time.Time) events.Event {
	out := make([]events.ReservationSlice, len(slices))
	weighted := new(big.Int)
	for i, r := range slices {
		out[i] = events.ReservationSlice{
			ReservationID: r.id, CommitmentID: r.cm.id, ProviderID: r.cm.provider,
			Quantity: quantityOf(r.qty), Discount: r.cm.discount,
		}
		weighted.Add(weighted, new(big.Int).Mul(r.qty, big.NewInt(r.cm.discount.Value())))
	}
	avg, err := shared.NewBasisPoints(new(big.Int).Div(weighted, total).Int64())
	if err != nil {
		avg = slices[0].cm.discount // unreachable: the average of valid discounts is a valid discount
	}
	return events.CapacityReserved{
		Meta: b.meta(now), Asset: b.asset, RequestID: slices[0].request, Slices: out,
		Quantity: quantityOf(total), AverageDiscount: avg, ExpiresAt: slices[0].expiresAt,
	}
}

// Curve returns the capacity curve at now (FR-COM-09): Active commitments with
// now before window end and Available > 0, grouped by discount ascending, with
// cumulative quantities. It does not mutate the book.
func (b *Book) Curve(now time.Time) []CurveTier {
	var tiers []CurveTier
	var tierQty []*big.Int
	cum := new(big.Int)
	for _, c := range b.order {
		if !c.reservable(now) || c.free.Sign() <= 0 {
			continue
		}
		n := len(tiers)
		if n == 0 || !tiers[n-1].Discount.Equal(c.discount) {
			tiers = append(tiers, CurveTier{Discount: c.discount})
			tierQty = append(tierQty, new(big.Int))
			n++
		}
		tierQty[n-1].Add(tierQty[n-1], c.free)
	}
	for i := range tiers {
		cum.Add(cum, tierQty[i])
		tiers[i].Quantity = quantityOf(tierQty[i])
		tiers[i].Cumulative = quantityOf(cum)
	}
	return tiers
}
