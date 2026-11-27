package capacity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const scopePost = "PostCommitment"

// PostCommitment posts a commitment (FR-COM-02, FR-COM-03, FR-ESC-06, D-24): it
// validates, locks the I3 requirement through Settlement.Lock outside any
// transaction, posts, and unlocks as compensation when posting fails.
func (s *Service) PostCommitment(ctx context.Context, cmd app.PostCommitment) (shared.CommitmentID, error) {
	if cmd.IdempotencyKey == "" {
		return "", fmt.Errorf("%w: a command needs an idempotency key", shared.ErrInvalidValue)
	}
	if err := s.env.InUniverse(ctx, cmd.Asset); err != nil {
		return "", err
	}
	now := s.env.Now()
	obs, err := s.env.Reference(ctx, cmd.Asset, now)
	if err != nil {
		return "", err
	}
	stress, err := s.env.StressPrice(cmd.Asset, obs.Price)
	if err != nil {
		return "", err
	}
	var id shared.CommitmentID
	var required shared.Money
	cached := false
	err = s.env.Do(ctx, func(tx ports.Tx) error {
		prev, found, err := kit.Lookup[shared.CommitmentID](ctx, tx, scopePost, cmd.IdempotencyKey)
		if err != nil || found {
			id, cached = prev, found
			return err
		}
		if id == "" {
			id = shared.CommitmentID(s.env.IDs.New())
		}
		acct, _, err := tx.Providers().Load(ctx, cmd.ProviderID)
		if err != nil {
			return err
		}
		if required, err = acct.CheckFunded(cmd.Quantity, cmd.Discount, stress); err != nil {
			return err
		}
		book, _, err := kit.LoadBook(ctx, tx, s.env.Cfg, cmd.Asset)
		if err != nil {
			return err
		}
		_, err = book.Post(spec(id, cmd, required), now) // dry run: the same validation as the real post
		return err
	})
	if err != nil || cached {
		return idOr(id, err), err
	}
	ref := ports.LockRef{Purpose: events.LockPurposeCommitment, ID: id.String()}
	if _, err := s.env.Settlement.Lock(ctx, ref, cmd.ProviderID, required); err != nil {
		return "", err
	}
	if err := s.post(ctx, cmd, id, required, now); err != nil {
		if _, uerr := s.env.Settlement.Unlock(ctx, ref); uerr != nil {
			err = errors.Join(err, uerr)
		}
		return "", err
	}
	return id, nil
}

func idOr(id shared.CommitmentID, err error) shared.CommitmentID {
	if err != nil {
		return ""
	}
	return id
}

func spec(id shared.CommitmentID, cmd app.PostCommitment, locked shared.Money) capacity.CommitmentSpec {
	return capacity.CommitmentSpec{
		ID: id, Provider: cmd.ProviderID, Window: cmd.Window, Quantity: cmd.Quantity,
		Discount: cmd.Discount, Fee: cmd.Fee, Locked: locked,
	}
}

func (s *Service) post(ctx context.Context, cmd app.PostCommitment, id shared.CommitmentID, locked shared.Money, now time.Time) error {
	return s.env.Do(ctx, func(tx ports.Tx) error {
		book, ver, err := kit.LoadBook(ctx, tx, s.env.Cfg, cmd.Asset)
		if err != nil {
			return err
		}
		evs, err := book.Post(spec(id, cmd, locked), now)
		if err != nil {
			return err
		}
		if err := tx.CapacityBooks().Save(ctx, book, cmd.Asset, ver); err != nil {
			return err
		}
		if err := kit.Record(ctx, tx, scopePost, cmd.IdempotencyKey, id); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
}
