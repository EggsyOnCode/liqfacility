package capacity

import (
	"context"
	"fmt"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const scopeRegister = "RegisterProvider"

// RegisterProvider registers a provider or a liquidator (FR-COM-01, D-19). The
// settlement layer learns the provider's address first, outside any transaction
// and idempotently (D-64); the ledger account follows in one transaction. A
// settlement refusal is the command's error unless the key was already recorded,
// in which case the original result is returned (NFR-05).
func (s *Service) RegisterProvider(ctx context.Context, cmd app.RegisterProvider) (shared.ProviderID, error) {
	if cmd.IdempotencyKey == "" || cmd.DisplayName == "" || cmd.SettlementAddress == "" {
		return "", fmt.Errorf("%w: a provider needs a key, a display name and a settlement address", shared.ErrInvalidValue)
	}
	// A repeated key returns the recorded ID. A new key gets a fresh ID from the
	// generator port, never one derived from the key (D-L9-09).
	var id shared.ProviderID
	known := false
	if err := s.env.Do(ctx, func(tx ports.Tx) error {
		var err error
		id, known, err = kit.Lookup[shared.ProviderID](ctx, tx, scopeRegister, cmd.IdempotencyKey)
		return err
	}); err != nil {
		return "", err
	}
	if known {
		return id, nil
	}
	id = shared.ProviderID(s.env.IDs.New())
	settleErr := s.env.Settlement.RegisterProvider(ctx, id, cmd.SettlementAddress)
	recorded := id
	err := s.env.Do(ctx, func(tx ports.Tx) error {
		if prev, found, err := kit.Lookup[shared.ProviderID](ctx, tx, scopeRegister, cmd.IdempotencyKey); err != nil || found {
			recorded = prev
			return err
		}
		if settleErr != nil {
			return settleErr
		}
		acct, evs, err := escrow.NewProviderAccount(id, cmd.DisplayName, cmd.SettlementAddress, s.env.Now())
		if err != nil {
			return err
		}
		if err := tx.Providers().Save(ctx, acct, id, 0); err != nil {
			return err
		}
		if err := kit.Record(ctx, tx, scopeRegister, cmd.IdempotencyKey, id); err != nil {
			return err
		}
		return tx.Outbox().Append(ctx, evs...)
	})
	if err != nil {
		return "", err
	}
	return recorded, nil
}
