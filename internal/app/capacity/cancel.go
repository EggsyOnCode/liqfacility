package capacity

import (
	"context"
	"fmt"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const scopeCancel = "CancelCommitment"

// CancelCommitment cancels a Posted commitment before its window starts
// (FR-COM-04, I2). The escrow unlock follows from CommitmentCancelled. A
// commitment of another provider is reported as not found (NFR-07).
func (s *Service) CancelCommitment(ctx context.Context, cmd app.CancelCommitment) error {
	if cmd.IdempotencyKey == "" {
		return fmt.Errorf("%w: a command needs an idempotency key", shared.ErrInvalidValue)
	}
	if err := s.env.InUniverse(ctx, cmd.Asset); err != nil {
		return err
	}
	now := s.env.Now()
	return s.env.Do(ctx, func(tx ports.Tx) error {
		if _, found, err := kit.Lookup[bool](ctx, tx, scopeCancel, cmd.IdempotencyKey); err != nil || found {
			return err
		}
		book, ver, err := tx.CapacityBooks().Load(ctx, cmd.Asset)
		if err != nil {
			return err
		}
		view, ok := book.Commitment(cmd.CommitmentID)
		if !ok || view.Provider != cmd.ProviderID {
			return fmt.Errorf("%w: commitment %s", shared.ErrNotFound, cmd.CommitmentID)
		}
		evs, err := book.Cancel(cmd.CommitmentID, now)
		if err != nil {
			return err
		}
		if err := tx.CapacityBooks().Save(ctx, book, cmd.Asset, ver); err != nil {
			return err
		}
		if err := kit.Record(ctx, tx, scopeCancel, cmd.IdempotencyKey, true); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}
