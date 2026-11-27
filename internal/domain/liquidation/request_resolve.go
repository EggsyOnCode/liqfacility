package liquidation

import (
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// pendingLeg returns the index of a still-pending leg of a Settling request.
func (r *Request) pendingLeg(id shared.FillID) (int, error) {
	if r.state != shared.RequestStateSettling {
		return 0, invalidTransition(r.state, "record a settlement result")
	}
	for i, l := range r.legs {
		if l.fill.FillID != id {
			continue
		}
		if l.att.State != LegStatePending {
			return 0, fmt.Errorf("%w: leg %q is already %s", shared.ErrInvalidTransition, id, l.att.State)
		}
		return i, nil
	}
	return 0, fmt.Errorf("%w: fill %q is not a leg of request %q", shared.ErrNotFound, id, r.id)
}

// resolve decides the request once every leg is final (D-23, D-49, D-61); until then it does nothing.
func (r *Request) resolve(phase shared.MarketPhase, now time.Time) (*Request, []events.Event, error) {
	var settled, failed []legRecord
	for _, l := range r.legs {
		switch l.att.State {
		case LegStatePending:
			return nil, nil, nil
		case LegStateSettled:
			settled = append(settled, l)
		default:
			failed = append(failed, l)
		}
	}
	switch {
	case len(failed) == 0:
		return nil, []events.Event{r.finish(now)}, nil
	case len(settled) == 0:
		return nil, r.requeueWhole(failed, phase, now), nil
	}
	child, evs := r.splitFailed(settled, failed, phase, now)
	return child, evs, nil
}

func fillsOf(recs []legRecord) []events.FillLeg {
	out := make([]events.FillLeg, len(recs))
	for i, l := range recs {
		out[i] = l.fill
	}
	return out
}

func fillIDsOf(recs []legRecord) []shared.FillID {
	out := make([]shared.FillID, len(recs))
	for i, l := range recs {
		out[i] = l.fill.FillID
	}
	return out
}

// finish moves a request whose remaining legs all settled to Filled or Auctioned and returns the event.
func (r *Request) finish(now time.Time) events.Event {
	legs := fillsOf(r.legs)
	proceeds, shortfall := r.Proceeds(), r.Shortfall()
	if r.auction == "" {
		r.state = shared.RequestStateFilled
		return events.LiquidationFilled{Meta: r.meta(now), RequestID: r.id, VenueID: r.venue, PositionID: r.position,
			Asset: r.asset, Legs: legs, Proceeds: proceeds, Shortfall: shortfall}
	}
	r.state = shared.RequestStateAuctioned
	return events.LiquidationAuctioned{Meta: r.meta(now), RequestID: r.id, AuctionID: r.auction, VenueID: r.venue,
		PositionID: r.position, Asset: r.asset, Legs: legs, Proceeds: proceeds, Shortfall: shortfall}
}

func (r *Request) failedEvent(settled, failed []legRecord, requeued *Request, now time.Time) events.Event {
	attempts := 0
	for _, l := range failed {
		attempts = max(attempts, l.att.Attempts)
	}
	return events.SettlementFailed{Meta: r.meta(now), RequestID: r.id, VenueID: r.venue, Asset: r.asset,
		FailedFillIDs: fillIDsOf(failed), SettledFillIDs: fillIDsOf(settled), RequeuedQuantity: sumQty(fillsOf(failed)),
		RequeuedRequestID: requeued.id, Attempts: attempts, LastError: r.lastError}
}

// requeueWhole handles no leg settled: the request itself returns to the queue head, or to the venue in Open (D-67).
func (r *Request) requeueWhole(failed []legRecord, phase shared.MarketPhase, now time.Time) []events.Event {
	sf := r.failedEvent(nil, failed, r, now)
	r.legs, r.auction = nil, ""
	return []events.Event{sf, r.route(r, events.QueueReasonSettlementFailed, phase, now)}
}

// splitFailed handles a mixed outcome: the request keeps the settled legs and a child carries the failed quantity.
func (r *Request) splitFailed(settled, failed []legRecord, phase shared.MarketPhase, now time.Time) (*Request, []events.Event) {
	child := r.newChild(sumQty(fillsOf(failed)))
	sf := r.failedEvent(settled, failed, child, now)
	r.qty, r.legs = sumQty(fillsOf(settled)), settled
	split := r.splitEvent(child, r.qty, events.SplitReasonSettlementFailed, now)
	done := r.finish(now)
	return child, []events.Event{sf, split, done, r.route(child, events.QueueReasonSettlementFailed, phase, now)}
}
