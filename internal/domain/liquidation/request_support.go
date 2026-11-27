package liquidation

import (
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// legRecord is one fill leg of a Settling request with its attempt state and receipt amounts.
type legRecord struct {
	fill events.FillLeg
	att  LegAttempt
	paid shared.Money
	bad  shared.Money
}

func checkNow(now time.Time) error {
	if now.IsZero() {
		return fmt.Errorf("%w: transition time", shared.ErrInvalidValue)
	}
	return nil
}

func invalidTransition(from shared.RequestState, what string) error {
	return fmt.Errorf("%w: cannot %s from %s", shared.ErrInvalidTransition, what, from)
}

// checkNotOpen rejects an unknown phase and the Open phase (I6).
func checkNotOpen(phase shared.MarketPhase) error {
	if !phase.IsValid() {
		return fmt.Errorf("%w: market phase %q", shared.ErrInvalidValue, phase)
	}
	if phase == shared.MarketPhaseOpen {
		return fmt.Errorf("%w: no reservation or fill while the market is open", shared.ErrMarketOpen)
	}
	return nil
}

func validateParams(p NewRequestParams) error {
	ok := p.ID.IsValid() && p.Venue.IsValid() && p.Position.IsValid() && p.Asset.IsValid() &&
		p.Quantity.IsValid() && !p.Quantity.IsZero() && !p.EligibleAt.IsZero() && p.Sequence.IsValid() &&
		p.EstimatedShortfall.IsValid() && p.EstimatedShortfall.Sign() >= 0 &&
		p.HealthFactor.Value() < shared.BasisPointsDenominator
	if !ok {
		return fmt.Errorf("%w: liquidation request %q", shared.ErrInvalidValue, p.ID)
	}
	return checkNotOpen(p.Phase)
}

// meta returns a fresh event envelope for an event raised by this aggregate.
func (r *Request) meta(now time.Time) events.Meta {
	r.updated = now.UTC()
	m, _ := events.NewMeta(r.ids.New(), r.id.String(), now)
	return m
}

// newChild creates the Queued-to-be child of a split (D-49): a new ID, everything else inherited.
func (r *Request) newChild(qty shared.Quantity) *Request {
	c := *r
	c.id = shared.RequestID(r.ids.New())
	c.qty, c.parent = qty, r.id
	c.state, c.cancelReason, c.auction, c.refusedAt, c.lastError = shared.RequestStatePending, "", "", time.Time{}, ""
	c.slices, c.legs = nil, nil
	return &c
}

func (r *Request) splitEvent(child *Request, parentQty shared.Quantity, reason events.SplitReason, now time.Time) events.Event {
	return events.LiquidationSplit{Meta: r.meta(now), ParentRequestID: r.id, ChildRequestID: child.id, VenueID: r.venue,
		PositionID: r.position, Asset: r.asset, ParentQuantity: parentQty, ChildQuantity: child.qty,
		Sequence: r.seq, Reason: reason}
}

// route moves subject s into the queue, or to the venue when the phase is Open (D-67), and returns the event.
func (r *Request) route(s *Request, reason events.QueueReason, phase shared.MarketPhase, now time.Time) events.Event {
	if phase == shared.MarketPhaseOpen {
		return r.returnEvent(s, now)
	}
	s.state, s.updated = shared.RequestStateQueued, now.UTC()
	return events.LiquidationQueued{Meta: r.meta(now), RequestID: s.id, VenueID: s.venue, PositionID: s.position,
		Asset: s.asset, Quantity: s.qty, Sequence: s.seq, Reason: reason}
}

func (r *Request) returnEvent(s *Request, now time.Time) events.Event {
	s.state, s.slices, s.updated = shared.RequestStateReturnedToVenue, nil, now.UTC()
	return events.LiquidationReturnedToVenue{Meta: r.meta(now), RequestID: s.id, VenueID: s.venue,
		PositionID: s.position, Asset: s.asset, Quantity: s.qty}
}

func queueReasonFor(s shared.RequestState) (map[events.QueueReason]bool, bool) {
	switch s {
	case shared.RequestStatePending:
		return map[events.QueueReason]bool{events.QueueReasonQueueBusy: true, events.QueueReasonNoCapacity: true}, true
	case shared.RequestStateReserved:
		return map[events.QueueReason]bool{events.QueueReasonReservationExpired: true}, true
	case shared.RequestStateInAuction:
		return map[events.QueueReason]bool{events.QueueReasonAuctionUnfilled: true}, true
	}
	return nil, false
}

// checkLeavable is the shared Cure and Cancel rule (FR-LIQ-08, FR-LIQ-12, D-68).
func (r *Request) checkLeavable(auctionCollecting bool) error {
	switch r.state {
	case shared.RequestStatePending, shared.RequestStateReserved, shared.RequestStateQueued:
		return nil
	case shared.RequestStateInAuction:
		if auctionCollecting {
			return nil
		}
		return fmt.Errorf("%w: the auction has cleared (D-68)", shared.ErrInvalidTransition)
	}
	return invalidTransition(r.state, "cure or cancel")
}

// checkSlices validates reservation slices and returns their total, which must not exceed the quantity.
func checkSlices(slices []events.ReservationSlice, qty shared.Quantity) (shared.Quantity, error) {
	if len(slices) == 0 {
		return shared.Quantity{}, fmt.Errorf("%w: no reservation slices", shared.ErrInvalidValue)
	}
	total := shared.ZeroQuantity()
	for _, s := range slices {
		if !s.ReservationID.IsValid() || !s.CommitmentID.IsValid() || !s.Quantity.IsValid() || s.Quantity.IsZero() {
			return shared.Quantity{}, fmt.Errorf("%w: reservation slice %q", shared.ErrInvalidValue, s.ReservationID)
		}
		total, _ = total.Add(s.Quantity)
	}
	if total.Cmp(qty) > 0 {
		return shared.Quantity{}, fmt.Errorf("%w: slices %s exceed the request quantity %s", shared.ErrInvalidValue, total, qty)
	}
	return total, nil
}

func sumQty(legs []events.FillLeg) shared.Quantity {
	total := shared.ZeroQuantity()
	for _, l := range legs {
		total, _ = total.Add(l.Quantity)
	}
	return total
}

func sumMoney(legs []legRecord, pick func(legRecord) shared.Money) shared.Money {
	total := shared.ZeroMoney()
	for _, l := range legs {
		if l.att.State == LegStateSettled {
			total, _ = total.Add(pick(l))
		}
	}
	return total
}

func validReceiptMoney(m shared.Money) bool { return m.IsValid() && m.Sign() >= 0 }

// ---- fill decision ----

// checkDecision validates a fill decision against the request, in the order documented on DecideFill.
func (r *Request) checkDecision(d FillDecision, now time.Time) error {
	commitment := d.AuctionID == ""
	switch {
	case r.state == shared.RequestStateReserved && commitment:
	case r.state == shared.RequestStateInAuction && !commitment && d.AuctionID == r.auction:
	default:
		return invalidTransition(r.state, "decide a fill")
	}
	if err := checkNow(now); err != nil {
		return err
	}
	if err := checkNotOpen(d.Phase); err != nil {
		return err
	}
	if err := r.checkShape(d, commitment); err != nil {
		return err
	}
	if err := CheckPriceFresh(d.Observation.ObservedAt, now, d.StalenessLimit); err != nil {
		return err
	}
	if !r.refusedAt.IsZero() && !d.Observation.ObservedAt.After(r.refusedAt) {
		return fmt.Errorf("%w: observation is not later than the refusal at %v", shared.ErrStalePrice, r.refusedAt)
	}
	return nil
}

func (r *Request) checkShape(d FillDecision, commitment bool) error {
	if !d.Observation.Price.IsValid() || d.StalenessLimit <= 0 || d.Health.LTVBasisPoints < 0 ||
		!d.Health.Debt.IsValid() || d.Health.Debt.Sign() <= 0 {
		return fmt.Errorf("%w: fill decision observation, staleness or health", shared.ErrInvalidValue)
	}
	if len(d.Legs) == 0 {
		return fmt.Errorf("%w: fill decision has no legs", shared.ErrInvalidValue)
	}
	seen := make(map[shared.FillID]bool, len(d.Legs))
	for _, l := range d.Legs {
		if err := r.checkLeg(l, commitment); err != nil || seen[l.FillID] {
			return fmt.Errorf("%w: leg %q is malformed or duplicated", shared.ErrInvalidValue, l.FillID)
		}
		seen[l.FillID] = true
	}
	total := sumQty(d.Legs)
	if c := total.Cmp(r.qty); c > 0 || (commitment && c != 0) {
		return fmt.Errorf("%w: legs total %s against request quantity %s", shared.ErrInvalidValue, total, r.qty)
	}
	return nil
}

func (r *Request) checkLeg(l events.FillLeg, commitment bool) error {
	ok := l.FillID.IsValid() && l.RequestID == r.id && l.Quantity.IsValid() && !l.Quantity.IsZero() && l.Price.IsValid()
	if commitment {
		ok = ok && l.ReservationID.IsValid() && l.CommitmentID.IsValid()
	} else {
		ok = ok && l.BidID.IsValid()
	}
	if !ok {
		return shared.ErrInvalidValue
	}
	return nil
}

// checkDiscounts enforces FR-LIQ-05, I9: every commitment leg price is at or above reference x (10 000 - max) / 10 000.
func (r *Request) checkDiscounts(d FillDecision) error {
	floor := new(big.Int).Mul(d.Observation.Price.Micros(), big.NewInt(shared.BasisPointsDenominator-r.maxDiscount.Value()))
	for _, l := range d.Legs {
		if new(big.Int).Mul(l.Price.Micros(), big.NewInt(shared.BasisPointsDenominator)).Cmp(floor) < 0 {
			return fmt.Errorf("%w: leg %q at %s", ErrDiscountExceedsMaximum, l.FillID, l.Price)
		}
	}
	return nil
}

// refuse takes the FR-LIQ-14 refusal outcome: FillRefused, then the request returns to the queue head (D-59).
func (r *Request) refuse(d FillDecision, now time.Time) []events.Event {
	legs := append([]events.FillLeg(nil), d.Legs...)
	ids := make([]shared.FillID, len(legs))
	for i, l := range legs {
		ids[i] = l.FillID
	}
	fr := events.FillRefused{Meta: r.meta(now), RequestID: r.id, AuctionID: d.AuctionID, VenueID: r.venue,
		PositionID: r.position, Asset: r.asset, ReferencePrice: d.Observation.Price, RefusedLegs: legs,
		RefusedFillIDs: ids, RefusedQuantity: sumQty(legs)}
	r.slices, r.auction, r.refusedAt = nil, "", now
	return []events.Event{fr, r.route(r, events.QueueReasonFillRefused, d.Phase, now)}
}

// fillPlan is the D-28 debt-capped shape of an allowed fill.
type fillPlan struct {
	legs     []events.FillLeg
	dropped  []shared.FillID
	preCap   shared.Quantity
	kept     shared.Quantity
	proceeds shared.Money
}

func (p fillPlan) capped() bool { return p.kept.Cmp(p.preCap) < 0 }

// planFill sizes the legs in order so the cumulative USDC paid stays within the debt (D-28, D-59).
func planFill(d FillDecision) (fillPlan, error) {
	plan := fillPlan{preCap: sumQty(d.Legs), proceeds: shared.ZeroMoney()}
	legs, err := sizeLegs(d)
	if err != nil {
		return fillPlan{}, err
	}
	remaining := d.Health.Debt
	exhausted := false
	for _, l := range legs {
		if !exhausted {
			n, err := shared.Notional(l.Quantity, l.Price, shared.RoundDown)
			if err != nil {
				return fillPlan{}, err
			}
			if n.Cmp(remaining) > 0 {
				exhausted = true
				if l.Quantity, err = shared.QuantityForMoney(remaining, l.Price, shared.RoundDown); err != nil {
					return fillPlan{}, err
				}
				n, _ = shared.Notional(l.Quantity, l.Price, shared.RoundDown)
			}
			if !l.Quantity.IsZero() {
				plan.legs = append(plan.legs, l)
				plan.proceeds, _ = plan.proceeds.Add(n)
				remaining, _ = remaining.Sub(n)
				exhausted = exhausted || remaining.IsZero()
				continue
			}
		}
		if d.AuctionID != "" {
			plan.dropped = append(plan.dropped, l.FillID)
		}
	}
	if len(plan.legs) == 0 {
		return fillPlan{}, fmt.Errorf("%w: the debt is too small for any leg", shared.ErrInvalidValue)
	}
	plan.kept = sumQty(plan.legs)
	return plan, nil
}

// sizeLegs trims the legs, in order, to the quantity that restores the position's
// health (D-95, FR-LIQ-16) when the decision carries a sizing; a leg trimmed to
// zero is dropped by planFill like a leg beyond the debt cap. A full sale, a
// position already at the target and a decision without sizing keep the legs as decided.
// The restoring quantity is computed at the lowest leg price, so the target is reached
// whichever legs fill.
func sizeLegs(d FillDecision) ([]events.FillLeg, error) {
	sz := d.Health.Sizing
	if sz == nil || len(d.Legs) == 0 {
		return d.Legs, nil
	}
	low := d.Legs[0].Price
	for _, l := range d.Legs[1:] {
		if l.Price.Cmp(low) < 0 {
			low = l.Price
		}
	}
	res, err := RestoreQuantity(*sz, d.Health.Debt, d.Observation.Price, low)
	if err != nil {
		return nil, err
	}
	if res.Full || res.Quantity.IsZero() {
		return d.Legs, nil
	}
	left := res.Quantity
	out := make([]events.FillLeg, len(d.Legs))
	for i, l := range d.Legs {
		if l.Quantity.Cmp(left) > 0 {
			l.Quantity = left
		}
		out[i] = l
		left, _ = left.Sub(l.Quantity)
	}
	return out, nil
}

// settle moves the request to Settling with the kept legs, each pending with its first attempt due now (D-61).
func (r *Request) settle(d FillDecision, plan fillPlan, now time.Time) {
	r.legs = make([]legRecord, len(plan.legs))
	for i, l := range plan.legs {
		r.legs[i] = legRecord{fill: l, att: LegAttempt{State: LegStatePending, NextAttemptAt: now}}
	}
	r.state, r.slices, r.qty, r.auction = shared.RequestStateSettling, nil, plan.kept, d.AuctionID
}

func (r *Request) settlingEvent(d FillDecision, plan fillPlan, v FillHealthVerdict, now time.Time) events.Event {
	expected := shared.ZeroMoney()
	if v.Underwater {
		if short, err := d.Health.Debt.Sub(plan.proceeds); err == nil {
			expected = short
		}
	}
	unsold := shared.ZeroQuantity()
	if plan.capped() {
		unsold, _ = plan.preCap.Sub(plan.kept)
	}
	return events.LiquidationSettling{Meta: r.meta(now), RequestID: r.id, VenueID: r.venue, PositionID: r.position,
		Asset: r.asset, ReferencePrice: d.Observation.Price, MaxDiscount: r.maxDiscount, Underwater: v.Underwater,
		ExpectedShortfall: expected, Legs: append([]events.FillLeg(nil), plan.legs...), DebtCapped: plan.capped(),
		UnsoldQuantity: unsold, DroppedFillIDs: plan.dropped}
}
