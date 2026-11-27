package capacity

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Activate moves the asset's Posted commitments whose window has started to
// Active with the tick's reference price (FR-COM-10, D-17). Without a fresh
// price nothing is activated; the next tick tries again.
func (s *Service) Activate(ctx context.Context, asset shared.AssetID, now time.Time) error {
	obs, err := s.env.Reference(ctx, asset, now)
	if errors.Is(err, shared.ErrNotFound) || errors.Is(err, shared.ErrStalePrice) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.maintain(ctx, asset, func(b *capacity.Book) ([]events.DomainEvent, error) {
		return b.Activate(now, obs.Price)
	})
}

// Expire applies time to the asset's book (FR-COM-07, FR-COM-08, D-60): lapsed
// reservations are released and commitments past their window with no slice in
// flight expire.
func (s *Service) Expire(ctx context.Context, asset shared.AssetID, now time.Time) error {
	return s.maintain(ctx, asset, func(b *capacity.Book) ([]events.DomainEvent, error) { return b.Tick(now) })
}

// maintain runs one book operation in a transaction and stores the book only
// when the operation raised events. An asset with no book has nothing to do.
func (s *Service) maintain(ctx context.Context, asset shared.AssetID, op func(*capacity.Book) ([]events.DomainEvent, error)) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		book, ver, err := tx.CapacityBooks().Load(ctx, asset)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		evs, err := op(book)
		if err != nil || len(evs) == 0 {
			return err
		}
		if err := tx.CapacityBooks().Save(ctx, book, asset, ver); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}
