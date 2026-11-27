package escrow

import (
	"context"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

type eventList = []events.DomainEvent

func commitmentRef(id shared.CommitmentID) escrow.LockRef {
	return escrow.LockRef{Purpose: events.LockPurposeCommitment, ID: id.String()}
}

func bidRef(id shared.BidID) escrow.LockRef {
	return escrow.LockRef{Purpose: events.LockPurposeBid, ID: id.String()}
}

func portRef(r escrow.LockRef) ports.LockRef { return ports.LockRef{Purpose: r.Purpose, ID: r.ID} }

// Handle is the Escrow context's reaction to the events of the other contexts
// (SRS 3.4). Events it does not consume are ignored. Handlers are idempotent:
// delivery is at-least-once.
func (s *Service) Handle(ctx context.Context, ev events.DomainEvent) error {
	at := ev.OccurredAt()
	switch e := ev.(type) {
	case events.CommitmentPosted:
		return s.recordLock(ctx, e.ProviderID, commitmentRef(e.CommitmentID), e.Locked, e.EventID(), at)
	case events.BidPlaced:
		need, err := shared.Notional(e.Quantity, e.LimitPrice, shared.RoundUp)
		if err != nil {
			return err
		}
		return s.recordLock(ctx, e.ProviderID, bidRef(e.BidID), need, e.EventID(), at)
	case events.CommitmentActivated:
		return s.accrueFee(ctx, e, at)
	case events.CommitmentCancelled:
		return s.release(ctx, e.ProviderID, commitmentRef(e.CommitmentID), "", at)
	case events.CommitmentExpired:
		return s.release(ctx, e.ProviderID, commitmentRef(e.CommitmentID), e.CommitmentID, at)
	case events.CommitmentExhausted:
		return s.release(ctx, e.ProviderID, commitmentRef(e.CommitmentID), e.CommitmentID, at)
	case events.ReservationConsumed:
		_, err := s.syncFills(ctx, e.RequestID, at)
		return err
	case events.LiquidationFilled:
		return s.afterResolution(ctx, e.RequestID, at)
	case events.LiquidationAuctioned:
		return s.afterResolution(ctx, e.RequestID, at)
	case events.SettlementFailed:
		return s.afterResolution(ctx, e.RequestID, at)
	case events.FillRefused:
		return s.afterAuctionStep(ctx, e.AuctionID != "", at)
	case events.LiquidationSettling:
		return s.afterAuctionStep(ctx, len(e.DroppedFillIDs) > 0, at)
	case events.AuctionCleared:
		return s.releaseBidLocks(ctx, at)
	}
	return nil
}

// recordLock mirrors a Settlement.Lock in the ledger (FR-ESC-02, D-24).
func (s *Service) recordLock(ctx context.Context, p shared.ProviderID, ref escrow.LockRef, amount shared.Money, receipt string, at time.Time) error {
	return s.withAccount(ctx, p, func(a *escrow.ProviderAccount) ([]events.DomainEvent, error) {
		return a.RecordLock(ref, amount, receipt, at)
	})
}

// accrueFee records the commitment's fee at activation (FR-COM-10, D-17).
func (s *Service) accrueFee(ctx context.Context, e events.CommitmentActivated, at time.Time) error {
	var spec escrow.FeeSpec
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		book, _, err := tx.CapacityBooks().Load(ctx, e.Asset)
		if err != nil {
			return err
		}
		v, ok := book.Commitment(e.CommitmentID)
		if !ok {
			return fmt.Errorf("%w: activated commitment %s is not live", shared.ErrNotFound, e.CommitmentID)
		}
		spec = escrow.FeeSpec{CommitmentID: e.CommitmentID, Quantity: v.Quantity, FeeBP: v.Fee, ReferencePrice: e.ReferencePrice}
		return nil
	})
	if err != nil {
		return err
	}
	return s.withAccount(ctx, e.ProviderID, func(a *escrow.ProviderAccount) ([]events.DomainEvent, error) {
		if _, done := a.Fee(e.CommitmentID); done {
			return nil, nil
		}
		return a.AccrueFee(spec, at)
	})
}

// release returns the remainder of a lock through Settlement.Unlock (outside any
// transaction), mirrors it in the ledger and, for an ended commitment, finalises
// its fee (FR-COM-08, D-54, D-60).
func (s *Service) release(ctx context.Context, p shared.ProviderID, ref escrow.LockRef, finalize shared.CommitmentID, at time.Time) error {
	receipt, err := s.env.Settlement.Unlock(ctx, portRef(ref))
	if err != nil {
		return err
	}
	return s.withAccount(ctx, p, func(a *escrow.ProviderAccount) ([]events.DomainEvent, error) {
		evs, err := a.RecordUnlock(ref, receipt.Reference, at)
		if err != nil || finalize == "" {
			return evs, err
		}
		fin, err := a.FinalizeFee(finalize, at)
		return append(evs, fin...), err
	})
}

// withAccount loads the provider's account, applies op and stores the result
// with the events it raised.
func (s *Service) withAccount(ctx context.Context, p shared.ProviderID, op func(*escrow.ProviderAccount) ([]events.DomainEvent, error)) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		a, ver, err := tx.Providers().Load(ctx, p)
		if err != nil {
			return err
		}
		evs, err := op(a)
		if err != nil {
			return err
		}
		if err := tx.Providers().Save(ctx, a, p, ver); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}
