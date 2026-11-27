package liquidation

import (
	"context"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const scopeSubmit = "SubmitLiquidation"

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", shared.ErrInvalidValue, fmt.Sprintf(format, args...))
}

// validate is the stateless part of the FR-LIQ-01 validation (D-L9-05); the
// aggregate validates again.
func (s *Service) validate(cmd app.SubmitLiquidation) error {
	limit := s.env.Cfg.DefaultDiscountCapBP
	if v, ok := s.env.Cfg.DiscountCapBPByMarket[cmd.VenueID.String()]; ok {
		limit = v
	}
	switch {
	case cmd.IdempotencyKey == "":
		return invalid("a command needs an idempotency key")
	case !cmd.VenueID.IsValid() || !cmd.PositionID.IsValid():
		return invalid("a request needs a venue and a position")
	case !cmd.Quantity.IsValid() || cmd.Quantity.IsZero():
		return invalid("the quantity must be positive")
	case cmd.EligibleAt.IsZero():
		return invalid("the eligibility time is required")
	case cmd.HealthFactor.Value() >= shared.BasisPointsDenominator:
		return invalid("a position at or above health factor 1.0 is not liquidatable")
	case int(cmd.MaxDiscount.Value()) > limit:
		return invalid("the maximum discount %d bp exceeds the market cap %d bp", cmd.MaxDiscount.Value(), limit)
	}
	return nil
}

// Submit accepts a venue's liquidation request (FR-LIQ-01..04). With an empty
// queue it reserves capacity at once and, on a fresh price, takes the fill
// decision in the same transaction (FR-LIQ-04, FR-LIQ-05, D-63); behind a
// queue it joins the tail.
func (s *Service) Submit(ctx context.Context, cmd app.SubmitLiquidation) (shared.RequestID, error) {
	if err := s.validate(cmd); err != nil {
		return "", err
	}
	if err := s.env.InUniverse(ctx, cmd.Asset); err != nil {
		return "", err
	}
	now := s.env.Now()
	in, err := s.readSized(ctx, cmd.VenueID, cmd.PositionID, cmd.Asset)
	if err != nil {
		return "", err
	}
	var id shared.RequestID
	var seq shared.Sequence
	err = s.env.Do(ctx, func(tx ports.Tx) error {
		prev, found, err := kit.Lookup[shared.RequestID](ctx, tx, scopeSubmit, cmd.IdempotencyKey)
		if err != nil || found {
			id = prev
			return err
		}
		phase, err := kit.PhaseOf(ctx, tx, cmd.Asset)
		if err != nil {
			return err
		}
		if phase == shared.MarketPhaseOpen {
			return fmt.Errorf("%w: %s is open, the venue liquidates normally", shared.ErrMarketOpen, cmd.Asset)
		}
		if id == "" {
			id = shared.RequestID(s.env.IDs.New())
		}
		if !seq.IsValid() {
			if seq, err = s.env.Sequences.Next(ctx); err != nil {
				return err
			}
		}
		return s.admit(ctx, tx, cmd, id, seq, phase, in, now)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// admit creates the request and routes it: reservation attempt behind an empty
// queue, the queue tail otherwise (FR-LIQ-03, FR-LIQ-04, FR-LIQ-06).
func (s *Service) admit(ctx context.Context, tx ports.Tx, cmd app.SubmitLiquidation, id shared.RequestID, seq shared.Sequence, phase shared.MarketPhase, in *inputs, now time.Time) error {
	req, evs, err := liquidation.NewRequest(liquidation.NewRequestParams{
		ID: id, Venue: cmd.VenueID, Position: cmd.PositionID, Asset: cmd.Asset, Quantity: cmd.Quantity,
		MaxDiscount: cmd.MaxDiscount, EligibleAt: cmd.EligibleAt, Sequence: seq, HealthFactor: cmd.HealthFactor,
		EstimatedShortfall: cmd.EstimatedShortfall, Phase: phase,
	}, s.env.IDs, now)
	if err != nil {
		return err
	}
	q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, cmd.Asset)
	if err != nil {
		return err
	}
	var child *liquidation.Request
	var book *bookState
	if q.Len() == 0 {
		if book, err = s.loadBook(ctx, tx, cmd.Asset); err != nil {
			return err
		}
		var rev []events.DomainEvent
		var reserved bool
		if child, rev, reserved, err = s.reserveFor(book, req, phase, now); err != nil {
			return err
		}
		evs = append(evs, rev...)
		if !reserved {
			qev, err := req.Queue(events.QueueReasonNoCapacity, phase, now)
			if err != nil {
				return err
			}
			evs = append(evs, qev...)
		}
	} else {
		qev, err := req.Queue(events.QueueReasonQueueBusy, phase, now)
		if err != nil {
			return err
		}
		evs = append(evs, qev...)
	}
	if req.State() == shared.RequestStateReserved && in != nil && book != nil {
		dev, decided, err := s.decideFill(req, book.book, in, phase, now)
		if err != nil {
			return err
		}
		if decided {
			evs = append(evs, dev...)
		}
	}
	if err := tx.Requests().Save(ctx, req, id, 0); err != nil {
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
	if err := tx.Queues().Save(ctx, q, cmd.Asset, qv); err != nil {
		return err
	}
	if book != nil {
		if err := book.save(ctx, tx); err != nil {
			return err
		}
	}
	if err := kit.Record(ctx, tx, scopeSubmit, cmd.IdempotencyKey, id); err != nil {
		return err
	}
	return tx.Outbox().Append(ctx, evs...)
}
