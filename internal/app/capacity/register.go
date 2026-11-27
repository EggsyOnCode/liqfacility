package capacity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const scopeRegister = "RegisterProvider"

// providerIDFor derives the provider ID from the command's idempotency key. The
// ID is therefore a function of the key, so a repeated command registers the same
// provider at the settlement layer instead of a new one, with a single
// transaction per attempt (NFR-04, NFR-05).
//
// A key of the form "reg-<id>" names the provider <id> directly, which keeps the
// IDs of scripted scenarios readable; any other key is hashed.
func providerIDFor(key string) shared.ProviderID {
	if rest := strings.TrimPrefix(key, "reg-"); rest != key && rest != "" {
		return shared.ProviderID(rest)
	}
	sum := sha256.Sum256([]byte(scopeRegister + ":" + key))
	return shared.ProviderID("prov-" + hex.EncodeToString(sum[:8]))
}

// RegisterProvider registers a provider or a liquidator (FR-COM-01, D-19). The
// settlement layer learns the provider's address first, outside any transaction
// and idempotently (D-64); the ledger account follows in one transaction. A
// settlement refusal is the command's error unless the key was already recorded,
// in which case the original result is returned (NFR-05).
func (s *Service) RegisterProvider(ctx context.Context, cmd app.RegisterProvider) (shared.ProviderID, error) {
	if cmd.IdempotencyKey == "" || cmd.DisplayName == "" || cmd.SettlementAddress == "" {
		return "", fmt.Errorf("%w: a provider needs a key, a display name and a settlement address", shared.ErrInvalidValue)
	}
	id := providerIDFor(cmd.IdempotencyKey)
	settleErr := s.env.Settlement.RegisterProvider(ctx, id, cmd.SettlementAddress)
	err := s.env.Do(ctx, func(tx ports.Tx) error {
		if _, found, err := kit.Lookup[shared.ProviderID](ctx, tx, scopeRegister, cmd.IdempotencyKey); err != nil || found {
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
	return id, nil
}
