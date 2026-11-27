package liquidation

import (
	"context"
	"errors"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// ignoreTransition turns the outcomes of a stale settlement record into nil.
func ignoreTransition(err error) error {
	if errors.Is(err, shared.ErrInvalidTransition) || errors.Is(err, shared.ErrNotFound) {
		return nil
	}
	return err
}

// Handle is the Liquidation context's reaction to the events of the other
// contexts and to its own (SRS 3.4, D-65, D-67): capacity that appears or is
// released drains the queue, a lapsed reservation requeues its request, the
// phase turning Open returns the queue to the venue, a cleared auction is
// decided, and every state change is reported to the venue. Events it does not
// consume are ignored.
func (s *Service) Handle(ctx context.Context, ev events.DomainEvent) error {
	switch e := ev.(type) {
	case events.MarketPhaseChanged:
		if e.To == shared.MarketPhaseOpen {
			return s.returnQueued(ctx, e.Asset, e.OccurredAt())
		}
	case events.CommitmentPosted:
		return s.Drain(ctx, e.Asset, e.OccurredAt())
	case events.CommitmentActivated:
		return s.Drain(ctx, e.Asset, e.OccurredAt())
	case events.ReservationReleased:
		return s.onReleased(ctx, e)
	case events.AuctionCleared:
		return s.onAuctionCleared(ctx, e)
	default:
		return s.report(ctx, ev)
	}
	return nil
}

func (s *Service) onReleased(ctx context.Context, e events.ReservationReleased) error {
	if e.Reason == events.ReleaseReasonTTLExpired || e.Reason == events.ReleaseReasonWindowEnded {
		if err := s.requeueExpired(ctx, e); err != nil {
			return err
		}
	}
	return s.Drain(ctx, e.Asset, e.OccurredAt())
}
