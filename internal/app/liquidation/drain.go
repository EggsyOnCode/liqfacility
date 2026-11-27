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

// Drain serves the asset's queue from the head until capacity or the queue runs
// out (FR-LIQ-09, I5). Nothing is reserved while the phase is Open (I6).
func (s *Service) Drain(ctx context.Context, asset shared.AssetID, now time.Time) error {
	for {
		again, err := s.drainOne(ctx, asset, now)
		if err != nil || !again {
			return err
		}
	}
}

// drainOne reserves for the queue head and takes its fill decision; it reports
// whether it made progress.
func (s *Service) drainOne(ctx context.Context, asset shared.AssetID, now time.Time) (bool, error) {
	var head *liquidation.Request
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		phase, err := kit.PhaseOf(ctx, tx, asset)
		if err != nil || phase == shared.MarketPhaseOpen {
			return err
		}
		q, _, err := tx.Queues().Load(ctx, asset)
		if err != nil {
			return ignoreNotFound(err)
		}
		e, ok := q.Peek()
		if !ok {
			return nil
		}
		head, _, err = tx.Requests().Load(ctx, e.ID())
		return err
	})
	if err != nil || head == nil {
		return false, err
	}
	in := s.readInputs(ctx, head.Venue(), head.Position(), asset)
	progressed := false
	err = s.env.Do(ctx, func(tx ports.Tx) error {
		progressed = false
		phase, err := kit.PhaseOf(ctx, tx, asset)
		if err != nil || phase == shared.MarketPhaseOpen {
			return err
		}
		q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, asset)
		if err != nil {
			return err
		}
		e, ok := q.Peek()
		if !ok {
			return nil
		}
		req, rv, err := tx.Requests().Load(ctx, e.ID())
		if err != nil {
			return err
		}
		b, err := s.loadBook(ctx, tx, asset)
		if err != nil {
			return err
		}
		child, evs, reserved, err := s.reserveFor(b, req, phase, now)
		if err != nil || !reserved {
			return err
		}
		if in != nil && req.ID() == head.ID() {
			dec, decided, err := s.decideFill(req, b.book, in, phase, now)
			if err != nil {
				return err
			}
			if decided {
				evs = append(evs, dec...)
			}
		}
		progressed = true
		return s.saveServed(ctx, tx, req, rv, child, q, qv, b, evs)
	})
	return progressed, err
}

// saveServed stores a request that left the queue (or came back to it) together
// with its child, the queue, the book and the events.
func (s *Service) saveServed(ctx context.Context, tx ports.Tx, req *liquidation.Request, rv uint64, child *liquidation.Request, q *liquidation.Queue, qv uint64, b *bookState, evs []events.DomainEvent) error {
	if err := tx.Requests().Save(ctx, req, req.ID(), rv); err != nil {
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
	if err := tx.Queues().Save(ctx, q, req.Asset(), qv); err != nil {
		return err
	}
	if err := b.save(ctx, tx); err != nil {
		return err
	}
	return tx.Outbox().Append(ctx, evs...)
}

// RetryFills retries the fill decision of every Reserved request of the asset
// (D-L9-03): a stale price or a discount above the request's maximum left it
// Reserved, a fresher price or a refreshed observation may allow it now.
func (s *Service) RetryFills(ctx context.Context, asset shared.AssetID, now time.Time) error {
	var ids []shared.RequestID
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		phase, err := kit.PhaseOf(ctx, tx, asset)
		if err != nil || phase == shared.MarketPhaseOpen {
			return err
		}
		ids, err = tx.Requests().ByAsset(ctx, asset, shared.RequestStateReserved)
		return err
	})
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.retryFill(ctx, asset, id, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) retryFill(ctx context.Context, asset shared.AssetID, id shared.RequestID, now time.Time) error {
	var peek *liquidation.Request
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		var err error
		peek, _, err = tx.Requests().Load(ctx, id)
		return err
	})
	if err != nil {
		return err
	}
	in := s.readInputs(ctx, peek.Venue(), peek.Position(), asset)
	if in == nil {
		return nil
	}
	return s.env.Do(ctx, func(tx ports.Tx) error {
		req, rv, err := tx.Requests().Load(ctx, id)
		if err != nil || req.State() != shared.RequestStateReserved {
			return err
		}
		phase, err := kit.PhaseOf(ctx, tx, asset)
		if err != nil {
			return err
		}
		b, err := s.loadBook(ctx, tx, asset)
		if err != nil {
			return err
		}
		dec, decided, err := s.decideFill(req, b.book, in, phase, now)
		if err != nil || !decided {
			return err
		}
		q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, asset)
		if err != nil {
			return err
		}
		return s.saveServed(ctx, tx, req, rv, nil, q, qv, b, dec)
	})
}

// requeueExpired returns a Reserved request to the head of the queue after one of
// its slices lapsed (FR-COM-07), or to the venue while the phase is Open (D-67).
// Its other slices, if any, are released with it.
func (s *Service) requeueExpired(ctx context.Context, e events.ReservationReleased) error {
	at := e.OccurredAt()
	return s.env.Do(ctx, func(tx ports.Tx) error {
		req, rv, err := tx.Requests().Load(ctx, e.RequestID)
		if err != nil || req.State() != shared.RequestStateReserved {
			return ignoreNotFound(err)
		}
		phase, err := kit.PhaseOf(ctx, tx, e.Asset)
		if err != nil {
			return err
		}
		evs, err := s.releaseSlices(ctx, tx, e.Asset, req.Slices(), events.ReleaseReasonCancelled, at)
		if err != nil {
			return err
		}
		qev, err := req.Queue(events.QueueReasonReservationExpired, phase, at)
		if err != nil {
			return err
		}
		if err := tx.Requests().Save(ctx, req, req.ID(), rv); err != nil {
			return err
		}
		q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, e.Asset)
		if err != nil {
			return err
		}
		if err := kit.SyncQueue(q, req); err != nil {
			return err
		}
		if err := tx.Queues().Save(ctx, q, e.Asset, qv); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, append(evs, qev...)...)
	})
}

// returnQueued returns every queued request of the asset to the venue when the
// phase becomes Open (FR-LIQ-11, D-67).
func (s *Service) returnQueued(ctx context.Context, asset shared.AssetID, at time.Time) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, asset)
		if err != nil || q.Len() == 0 {
			return err
		}
		var evs []events.DomainEvent
		for _, e := range q.Snapshot() {
			req, rv, err := tx.Requests().Load(ctx, e.ID())
			if err != nil {
				return err
			}
			rev, err := req.ReturnToVenue(at)
			if err != nil {
				return err
			}
			if err := tx.Requests().Save(ctx, req, req.ID(), rv); err != nil {
				return err
			}
			if err := kit.SyncQueue(q, req); err != nil {
				return err
			}
			evs = append(evs, rev...)
		}
		if err := tx.Queues().Save(ctx, q, asset, qv); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}

// RefreshMarks extends the queue mark of every position with a live request
// before it lapses (D-25, D-65).
func (s *Service) RefreshMarks(ctx context.Context, asset shared.AssetID, now time.Time) error {
	type target struct {
		venue shared.VenueID
		pos   shared.PositionID
	}
	var targets []target
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		ids, err := tx.Requests().ByAsset(ctx, asset, liveStates...)
		if err != nil {
			return err
		}
		seen := map[target]bool{}
		for _, id := range ids {
			r, _, err := tx.Requests().Load(ctx, id)
			if err != nil {
				return err
			}
			t := target{r.Venue(), r.Position()}
			if !seen[t] {
				seen[t] = true
				targets = append(targets, t)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, t := range targets {
		errs = append(errs, s.env.Venue.MarkQueued(ctx, t.venue, t.pos, now.Add(s.env.Cfg.PhaseValidUntilMargin)))
	}
	return errors.Join(errs...)
}

// liveStates are the non-final request states (D-65).
var liveStates = []shared.RequestState{
	shared.RequestStatePending, shared.RequestStateReserved, shared.RequestStateQueued,
	shared.RequestStateInAuction, shared.RequestStateSettling,
}
