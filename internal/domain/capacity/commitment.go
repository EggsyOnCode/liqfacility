package capacity

import (
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	minDiscountBP = 1
	maxDiscountBP = 5000
)

// reservable reports whether new slices may be drawn from c at now: Active and
// before window end (FR-COM-06, D-60).
func (c *commitment) reservable(now time.Time) bool {
	return c.state == CommitmentStateActive && now.Before(c.window.End())
}

// ended reports whether the commitment's window has ended at now.
func (c *commitment) ended(now time.Time) bool { return !now.Before(c.window.End()) }

// validateSpec checks a Post request (FR-COM-02, FR-COM-03).
func (b *Book) validateSpec(s CommitmentSpec, now time.Time) error {
	invalid := func(why string) error { return fmt.Errorf("%w: %s", shared.ErrInvalidValue, why) }
	switch {
	case !s.ID.IsValid() || !s.Provider.IsValid():
		return invalid("commitment needs an ID and a provider")
	case !s.Quantity.IsValid() || s.Quantity.IsZero():
		return invalid("commitment quantity must be positive")
	case s.Discount.Value() < minDiscountBP || s.Discount.Value() > maxDiscountBP:
		return invalid("discount must be 1..5000 bp")
	case !s.Window.IsValid():
		return invalid("invalid capacity window")
	case s.Window.Duration() > b.cfg.MaxWindow:
		return invalid("capacity window longer than the maximum")
	case !s.Window.Start().After(now) || s.Window.Start().Before(now.Add(b.cfg.LeadTime)):
		return invalid("window must start at least the lead time after posting")
	case !s.Locked.IsValid():
		return invalid("invalid locked escrow amount")
	}
	if s.Locked.Sign() <= 0 {
		return fmt.Errorf("%w: commitment needs a positive locked escrow", shared.ErrInsufficientEscrow)
	}
	if _, dup := b.ids.seq[s.ID]; dup {
		return fmt.Errorf("%w: commitment %s already posted", shared.ErrConflict, s.ID)
	}
	return nil
}

// Post accepts a commitment (FR-COM-02, FR-COM-03, D-24). It raises
// CommitmentPosted. Rejections: invalid fields wrap shared.ErrInvalidValue;
// Locked not positive wraps shared.ErrInsufficientEscrow; a duplicate
// commitment ID wraps shared.ErrConflict.
func (b *Book) Post(spec CommitmentSpec, now time.Time) ([]events.Event, error) {
	if err := b.validateSpec(spec, now); err != nil {
		return nil, err
	}
	b.commitSeq++
	units := spec.Quantity.Units()
	b.insert(&commitment{
		id: spec.ID, provider: spec.Provider, window: spec.Window, quantity: spec.Quantity,
		discount: spec.Discount, fee: spec.Fee, locked: spec.Locked,
		state: CommitmentStatePosted, postedAt: now.UTC(), seq: b.commitSeq,
		total: units, reserved: new(big.Int), consumed: new(big.Int), free: new(big.Int).Set(units),
	})
	ev := events.CommitmentPosted{
		Meta: b.meta(now), Asset: b.asset, CommitmentID: spec.ID, ProviderID: spec.Provider,
		Window: spec.Window, Quantity: spec.Quantity, Discount: spec.Discount, Fee: spec.Fee, Locked: spec.Locked,
	}
	return b.done(now, []events.Event{ev}, nil)
}

// windowGuard returns the error that blocks a change to c at now: the window
// binding once the window has started (FR-COM-04, I2), nil before.
func windowGuard(c *commitment, now time.Time) error {
	if !now.Before(c.window.Start()) {
		return fmt.Errorf("%w: commitment %s window started at %s", shared.ErrWindowBinding, c.id, c.window.Start().Format(time.RFC3339))
	}
	return nil
}

func (b *Book) lookup(id shared.CommitmentID) (*commitment, error) {
	seq, ok := b.ids.seq[id]
	if ok {
		if c := b.bySeq(seq); c != nil && c.id == id {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%w: commitment %s", shared.ErrNotFound, id)
}

// Cancel cancels a Posted commitment before its window starts and prunes it
// (FR-COM-04). It raises CommitmentCancelled. At or after window start it wraps
// shared.ErrWindowBinding (I2); an unknown or pruned ID wraps shared.ErrNotFound.
func (b *Book) Cancel(id shared.CommitmentID, now time.Time) ([]events.Event, error) {
	c, err := b.lookup(id)
	if err != nil {
		return nil, err
	}
	if err := windowGuard(c, now); err != nil {
		return nil, err
	}
	if c.state != CommitmentStatePosted {
		return nil, fmt.Errorf("%w: commitment %s is %s", shared.ErrInvalidTransition, id, c.state)
	}
	b.prune(map[*commitment]bool{c: true})
	ev := events.CommitmentCancelled{Meta: b.meta(now), Asset: b.asset, CommitmentID: c.id, ProviderID: c.provider}
	return b.done(now, []events.Event{ev}, nil)
}

// Reduce would lower a commitment's quantity; after window start it is rejected
// with shared.ErrWindowBinding (FR-COM-04, I2). Unknown ID wraps
// shared.ErrNotFound. Before window start it is not supported (PROVISIONAL
// D-L2-03: the event catalogue has no reduction event, so the provider cancels
// and posts again) and wraps shared.ErrInvalidTransition.
func (b *Book) Reduce(id shared.CommitmentID, newQuantity shared.Quantity, now time.Time) ([]events.Event, error) {
	c, err := b.lookup(id)
	if err != nil {
		return nil, err
	}
	if err := windowGuard(c, now); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("%w: commitment %s cannot be reduced in place; cancel and post again", shared.ErrInvalidTransition, id)
}

// activationFee is fee bp x quantity x ref, rounded up to a micro-dollar (D-17).
func activationFee(c *commitment, ref shared.Price) (shared.Money, error) {
	num := new(big.Int).Mul(c.total, ref.Micros())
	num.Mul(num, big.NewInt(c.fee.Value()))
	decimals := shared.QuantityDecimals + shared.PriceDecimals + 4
	return shared.MoneyFromDecimal(num, decimals, shared.RoundUp)
}

// Activate moves every Posted commitment whose window has started (Start <= now)
// and not yet ended to Active, in posting order, raising CommitmentActivated
// with the fee (D-17). An invalid ref wraps shared.ErrInvalidValue. Idempotent.
func (b *Book) Activate(now time.Time, ref shared.Price) ([]events.Event, error) {
	if !ref.IsValid() {
		return nil, fmt.Errorf("%w: invalid reference price", shared.ErrInvalidValue)
	}
	var due []*commitment
	var fees []shared.Money
	for _, c := range b.all {
		if c.state != CommitmentStatePosted || now.Before(c.window.Start()) || c.ended(now) {
			continue
		}
		fee, err := activationFee(c, ref)
		if err != nil {
			return nil, err
		}
		due, fees = append(due, c), append(fees, fee)
	}
	evs := make([]events.Event, 0, len(due))
	for i, c := range due {
		c = b.own(c)
		c.state = CommitmentStateActive
		evs = append(evs, events.CommitmentActivated{
			Meta: b.meta(now), Asset: b.asset, CommitmentID: c.id, ProviderID: c.provider,
			ReferencePrice: ref, Fee: fees[i],
		})
	}
	return b.done(now, evs, nil)
}

// expiredEvent builds CommitmentExpired for c: the quantity never consumed lapsed (D-60).
func (b *Book) expiredEvent(c *commitment, now time.Time) events.Event {
	return events.CommitmentExpired{
		Meta: b.meta(now), Asset: b.asset, CommitmentID: c.id, ProviderID: c.provider,
		ConsumedQuantity: quantityOf(c.consumed), ExpiredQuantity: quantityOf(new(big.Int).Sub(c.total, c.consumed)),
	}
}

// expirable reports whether c has reached the end of its life by time: window
// ended and no Held or Settling slice left (D-60).
func (c *commitment) expirable(now time.Time) bool { return c.ended(now) && c.openN == 0 }

func quantityOf(units *big.Int) shared.Quantity {
	q, err := shared.NewQuantity(units)
	if err != nil {
		return shared.ZeroQuantity()
	}
	return q
}
