package liquidation

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// onAuctionCleared resolves every order of a cleared auction (FR-AUC-06,
// FR-AUC-07, D-56, D-68): an order with fills takes the fill decision on the
// price of the decision instant (D-69), an order with none returns to the queue
// head. Every order leaves InAuction here, so no bid leg stays undecided.
func (s *Service) onAuctionCleared(ctx context.Context, e events.AuctionCleared) error {
	legs := map[shared.RequestID][]events.FillLeg{}
	var order []shared.RequestID
	for _, l := range e.Fills {
		if _, seen := legs[l.RequestID]; !seen {
			order = append(order, l.RequestID)
		}
		legs[l.RequestID] = append(legs[l.RequestID], l)
	}
	for _, u := range e.Unfilled {
		if _, seen := legs[u.RequestID]; !seen {
			order = append(order, u.RequestID)
		}
	}
	var errs []error
	for _, id := range order {
		errs = append(errs, s.resolveOrder(ctx, e, id, legs[id]))
	}
	return errors.Join(errs...)
}

// resolveOrder decides one order of a cleared auction.
func (s *Service) resolveOrder(ctx context.Context, e events.AuctionCleared, id shared.RequestID, legs []events.FillLeg) error {
	at := e.OccurredAt()
	var in *inputs
	if len(legs) > 0 {
		var peek *liquidation.Request
		err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
			var err error
			peek, _, err = tx.Requests().Load(ctx, id)
			return err
		})
		if err != nil {
			return ignoreNotFound(err)
		}
		in = s.readInputs(ctx, peek.Venue(), peek.Position(), e.Asset)
	}
	return s.env.Do(ctx, func(tx ports.Tx) error {
		req, rv, err := tx.Requests().Load(ctx, id)
		if err != nil {
			return ignoreNotFound(err)
		}
		if held, _ := req.AuctionID(); req.State() != shared.RequestStateInAuction || held != e.AuctionID {
			return nil
		}
		phase, err := kit.PhaseOf(ctx, tx, e.Asset)
		if err != nil {
			return err
		}
		child, evs, err := s.auctionOutcome(req, e.AuctionID, legs, in, phase, at)
		if err != nil {
			return err
		}
		q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, e.Asset)
		if err != nil {
			return err
		}
		if err := tx.Requests().Save(ctx, req, id, rv); err != nil {
			return err
		}
		if child != nil {
			if err := tx.Requests().Save(ctx, child, child.ID(), 0); err != nil {
				return err
			}
		}
		if err := kit.SyncQueue(q, req, child); err != nil {
			return err
		}
		if err := tx.Queues().Save(ctx, q, e.Asset, qv); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}

// auctionOutcome applies the fill decision to the order, or returns it to the
// queue head when it has no fill or the decision cannot be taken (a stale price,
// an unreadable position, a debt too small for any leg).
func (s *Service) auctionOutcome(req *liquidation.Request, auctionID shared.AuctionID, legs []events.FillLeg, in *inputs, phase shared.MarketPhase, at time.Time) (*liquidation.Request, []events.DomainEvent, error) {
	if len(legs) > 0 && in != nil {
		child, evs, err := req.DecideFill(liquidation.FillDecision{
			Phase: phase, Observation: in.obs, StalenessLimit: s.env.Cfg.StalenessLimit, Health: in.health,
			AuctionID: auctionID, Legs: legs,
		}, at)
		if err == nil {
			return child, evs, nil
		}
	}
	evs, err := req.Queue(events.QueueReasonAuctionUnfilled, phase, at)
	return nil, evs, err
}
