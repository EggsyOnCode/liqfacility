package liquidation

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// change is one request state change as an event describes it.
type change struct {
	id        shared.RequestID
	venue     shared.VenueID
	position  shared.PositionID
	asset     shared.AssetID
	from      shared.RequestState // empty when the event does not say; the last reported state then applies
	to        shared.RequestState
	quantity  shared.Quantity
	shortfall shared.Money
	reason    shared.CancelReason
	at        time.Time
	mark      bool // the position's queue mark is re-evaluated after the change (D-65)
}

// report tells the venue about the state change an event describes
// (FR-LIQ-10, D-22) and keeps the position's queue mark right (D-65). Events that
// change no request state are ignored.
func (s *Service) report(ctx context.Context, ev events.DomainEvent) error {
	c, ok, err := s.changeOf(ctx, ev)
	if err != nil || !ok {
		return err
	}
	from := c.from
	if from == "" {
		from = s.lastState(c.id)
	}
	notice := ports.RequestStateChanged{
		RequestID: c.id, PositionID: c.position, Asset: c.asset, From: from, To: c.to, CancelReason: c.reason,
		Quantity: c.quantity, Shortfall: c.shortfall, At: c.at,
	}
	s.setState(c.id, c.to)
	errs := []error{s.env.Venue.Notify(ctx, c.venue, notice)}
	if c.mark {
		errs = append(errs, s.syncMark(ctx, c.venue, c.position))
	}
	return errors.Join(errs...)
}

func (s *Service) lastState(id shared.RequestID) shared.RequestState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.last[id]; ok {
		return st
	}
	return shared.RequestStatePending
}

func (s *Service) setState(id shared.RequestID, st shared.RequestState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st.IsFinal() {
		delete(s.last, id)
		return
	}
	s.last[id] = st
}

// changeOf maps an event to the request state change it carries.
func (s *Service) changeOf(ctx context.Context, ev events.DomainEvent) (change, bool, error) {
	at := ev.OccurredAt()
	zero := shared.ZeroMoney()
	switch e := ev.(type) {
	case events.CapacityReserved:
		return s.withRequest(ctx, change{id: e.RequestID, to: shared.RequestStateReserved, quantity: e.Quantity, shortfall: zero, at: at}, false)
	case events.LiquidationQueued:
		return change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, to: shared.RequestStateQueued, quantity: e.Quantity, shortfall: zero, at: at, mark: true}, true, nil
	case events.LiquidationEnteredAuction:
		return s.withRequest(ctx, change{id: e.RequestID, to: shared.RequestStateInAuction, shortfall: zero, at: at}, true)
	case events.LiquidationSettling:
		return change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, to: shared.RequestStateSettling, quantity: sum(e.Legs), shortfall: zero, at: at}, true, nil
	case events.LiquidationFilled:
		return change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, to: shared.RequestStateFilled, quantity: sum(e.Legs), shortfall: e.Shortfall, at: at, mark: true}, true, nil
	case events.LiquidationAuctioned:
		return change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, to: shared.RequestStateAuctioned, quantity: sum(e.Legs), shortfall: e.Shortfall, at: at, mark: true}, true, nil
	case events.LiquidationReturnedToVenue:
		return change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, to: shared.RequestStateReturnedToVenue, quantity: e.Quantity, shortfall: zero, at: at, mark: true}, true, nil
	case events.LiquidationCured:
		return s.withRequest(ctx, change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, from: e.From, to: shared.RequestStateCured, shortfall: zero, at: at}, true)
	case events.LiquidationCancelled:
		return s.withRequest(ctx, change{id: e.RequestID, venue: e.VenueID, position: e.PositionID, asset: e.Asset, from: e.From, to: shared.RequestStateCancelled, reason: e.Reason, shortfall: zero, at: at}, true)
	}
	return change{}, false, nil
}

// withRequest completes a change with what the event does not carry, read from
// the request: its venue and position, and its quantity when the event has none.
func (s *Service) withRequest(ctx context.Context, c change, mark bool) (change, bool, error) {
	var req *liquidation.Request
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		var err error
		req, _, err = tx.Requests().Load(ctx, c.id)
		return err
	})
	if err != nil {
		return change{}, false, err
	}
	c.venue, c.position, c.asset, c.mark = req.Venue(), req.Position(), req.Asset(), mark
	if !c.quantity.IsValid() {
		c.quantity = req.Quantity()
	}
	return c, true, nil
}

func sum(legs []events.FillLeg) shared.Quantity {
	total := shared.ZeroQuantity()
	for _, l := range legs {
		total, _ = total.Add(l.Quantity)
	}
	return total
}

// syncMark applies the D-65 sibling rule: the queue mark of a position is
// refreshed while any of its requests is live and cleared when none is.
func (s *Service) syncMark(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error {
	var states []shared.RequestState
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		ids, err := tx.Requests().ByPosition(ctx, venue, pos)
		if err != nil {
			return err
		}
		for _, id := range ids {
			r, _, err := tx.Requests().Load(ctx, id)
			if err != nil {
				return err
			}
			states = append(states, r.State())
		}
		return nil
	})
	if err != nil {
		return err
	}
	if liquidation.QueueMarkAction(states) == liquidation.MarkActionClear {
		return s.env.Venue.ClearQueued(ctx, venue, pos)
	}
	return s.env.Venue.MarkQueued(ctx, venue, pos, s.env.Now().Add(s.env.Cfg.PhaseValidUntilMargin))
}
