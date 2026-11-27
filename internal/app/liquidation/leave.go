package liquidation

import (
	"context"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const (
	scopeCure   = "CureLiquidation"
	scopeCancel = "CancelLiquidation"
)

// leaving describes how a request leaves the facility: Cure or Cancel.
type leaving struct {
	scope, key string
	venue      shared.VenueID
	id         shared.RequestID
	release    events.ReleaseReason
	withdraw   events.WithdrawReason
	apply      func(r *liquidation.Request, auctionCollecting bool, now time.Time) ([]events.DomainEvent, error)
}

// Cure removes a request from the queue or releases its reservation because the
// borrower repaid or added collateral (FR-LIQ-08, D-23, D-68).
func (s *Service) Cure(ctx context.Context, cmd app.CureLiquidation) error {
	return s.leave(ctx, leaving{
		scope: scopeCure, key: cmd.IdempotencyKey, venue: cmd.VenueID, id: cmd.RequestID,
		release: events.ReleaseReasonCured, withdraw: events.WithdrawReasonCured,
		apply: func(r *liquidation.Request, collecting bool, now time.Time) ([]events.DomainEvent, error) {
			return r.Cure(collecting, now)
		},
	})
}

// Cancel cancels a request with a reason (FR-LIQ-12, D-14, D-68).
func (s *Service) Cancel(ctx context.Context, cmd app.CancelLiquidation) error {
	return s.leave(ctx, leaving{
		scope: scopeCancel, key: cmd.IdempotencyKey, venue: cmd.VenueID, id: cmd.RequestID,
		release: events.ReleaseReasonCancelled, withdraw: events.WithdrawReasonCancelled,
		apply: func(r *liquidation.Request, collecting bool, now time.Time) ([]events.DomainEvent, error) {
			return r.Cancel(cmd.Reason, collecting, now)
		},
	})
}

// leave runs a Cure or Cancel in one transaction: the request transition, the
// release of its reservation, the withdrawal of its sell order from a collecting
// auction and its removal from the queue. A request of another venue is reported
// as not found (NFR-07, D-66).
func (s *Service) leave(ctx context.Context, l leaving) error {
	if l.key == "" {
		return invalid("a command needs an idempotency key")
	}
	now := s.env.Now()
	return s.env.Do(ctx, func(tx ports.Tx) error {
		if _, found, err := kit.Lookup[bool](ctx, tx, l.scope, l.key); err != nil || found {
			return err
		}
		req, rv, err := tx.Requests().Load(ctx, l.id)
		if err != nil {
			return err
		}
		if req.Venue() != l.venue {
			return fmt.Errorf("%w: request %s", shared.ErrNotFound, l.id)
		}
		slices := req.Slices()
		a, aid, av, collecting, err := s.collectingAuction(ctx, tx, req)
		if err != nil {
			return err
		}
		evs, err := l.apply(req, collecting, now)
		if err != nil {
			return err
		}
		more, err := s.afterLeave(ctx, tx, l, req, slices, a, aid, av, now)
		if err != nil {
			return err
		}
		if err := tx.Requests().Save(ctx, req, l.id, rv); err != nil {
			return err
		}
		if err := kit.Record(ctx, tx, l.scope, l.key, true); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, append(evs, more...)...)
	})
}

// collectingAuction returns the auction holding the request when it is still collecting.
func (s *Service) collectingAuction(ctx context.Context, tx ports.Tx, req *liquidation.Request) (a *auction.Auction, id shared.AuctionID, ver uint64, collecting bool, err error) {
	if req.State() != shared.RequestStateInAuction {
		return nil, "", 0, false, nil
	}
	a, id, ver, err = tx.Auctions().Open(ctx, req.Asset())
	if err != nil {
		return nil, "", 0, false, ignoreNotFound(err)
	}
	held, _ := req.AuctionID()
	return a, id, ver, id == held, nil
}

// afterLeave applies the side effects of a request leaving: reservation slices
// back to the book, the sell order out of the auction, the entry out of the queue.
func (s *Service) afterLeave(ctx context.Context, tx ports.Tx, l leaving, req *liquidation.Request, slices []events.ReservationSlice, a *auction.Auction, aid shared.AuctionID, av uint64, now time.Time) ([]events.DomainEvent, error) {
	var more []events.DomainEvent
	if len(slices) > 0 {
		bev, err := s.releaseSlices(ctx, tx, req.Asset(), slices, l.release, now)
		if err != nil {
			return nil, err
		}
		more = append(more, bev...)
	}
	if a != nil {
		wev, err := a.Withdraw(req.ID(), l.withdraw, now)
		if err != nil {
			return nil, err
		}
		if err := tx.Auctions().Save(ctx, a, aid, av); err != nil {
			return nil, err
		}
		more = append(more, wev...)
	}
	q, qv, err := kit.LoadQueue(ctx, tx, s.env.Cfg, req.Asset())
	if err != nil {
		return nil, err
	}
	if !q.Contains(req.ID()) {
		return more, nil
	}
	if err := kit.SyncQueue(q, req); err != nil {
		return nil, err
	}
	return more, tx.Queues().Save(ctx, q, req.Asset(), qv)
}

// releaseSlices releases the Held slices among the given ones in the asset's book.
func (s *Service) releaseSlices(ctx context.Context, tx ports.Tx, asset shared.AssetID, slices []events.ReservationSlice, reason events.ReleaseReason, now time.Time) ([]events.DomainEvent, error) {
	b, err := s.loadBook(ctx, tx, asset)
	if err != nil {
		return nil, err
	}
	var out []events.DomainEvent
	for _, sl := range slices {
		if v, ok := b.book.Reservation(sl.ReservationID); !ok || v.State != capacity.ReservationStateHeld {
			continue
		}
		bev, err := b.book.Release(sl.ReservationID, reason, now)
		if err != nil {
			return nil, err
		}
		out = append(out, bev...)
	}
	return out, b.save(ctx, tx)
}
