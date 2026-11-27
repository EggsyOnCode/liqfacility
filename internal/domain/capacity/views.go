package capacity

import (
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func (b *Book) commitmentView(c *commitment) CommitmentView {
	avail := new(big.Int)
	if c.reservable(b.seen) {
		avail.Set(c.free)
	}
	return CommitmentView{
		ID: c.id, Provider: c.provider, Window: c.window, Quantity: c.quantity,
		Discount: c.discount, Fee: c.fee, Locked: c.locked, State: c.state, PostedAt: c.postedAt,
		Reserved: quantityOf(c.reserved), Consumed: quantityOf(c.consumed), Available: quantityOf(avail),
	}
}

func reservationView(r *reservation) ReservationView {
	return ReservationView{
		ID: r.id, Commitment: r.cm.id, Request: r.request, Quantity: quantityOf(r.qty),
		State: r.state, CreatedAt: r.createdAt, ExpiresAt: r.expiresAt,
	}
}

// Commitment returns the live commitment with the ID.
func (b *Book) Commitment(id shared.CommitmentID) (CommitmentView, bool) {
	c, err := b.lookup(id)
	if err != nil {
		return CommitmentView{}, false
	}
	return b.commitmentView(c), true
}

// Commitments returns all live commitments in posting order.
func (b *Book) Commitments() []CommitmentView {
	out := make([]CommitmentView, len(b.all))
	for i, c := range b.all {
		out[i] = b.commitmentView(c)
	}
	return out
}

// Reservation returns a slice of a live commitment, in any state; slices
// vanish with their pruned commitment.
func (b *Book) Reservation(id shared.ReservationID) (ReservationView, bool) {
	r, ok := b.resByID[id]
	if !ok {
		return ReservationView{}, false
	}
	return reservationView(r), true
}

// ReservationsFor returns the request's slices in creation order.
func (b *Book) ReservationsFor(request shared.RequestID) []ReservationView {
	list := b.resByReq[request]
	out := make([]ReservationView, len(list))
	for i, r := range list {
		out[i] = reservationView(r)
	}
	return out
}
