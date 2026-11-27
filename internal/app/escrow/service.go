// Package escrow implements the Escrow use cases of the application layer
// (SRS 7.1): deposit, withdrawal, balances and reconciliation, and the lock
// ledger that follows the events of the other contexts (SRS 3.4, D-24, D-54,
// D-55, D-56). Money moves only through ports.Settlement, outside any
// transaction; the ProviderAccount is the ledger of what Settlement did.
package escrow

import (
	"context"
	"fmt"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Service implements app.EscrowService and the Escrow event handlers.
type Service struct {
	env *kit.Env
}

var _ app.EscrowService = (*Service)(nil)

// New builds the service over the shared environment.
func New(env *kit.Env) *Service { return &Service{env: env} }

const (
	scopeDeposit  = "Deposit"
	scopeWithdraw = "Withdraw"
)

func (s *Service) checkMoney(key string, amount shared.Money) error {
	if key == "" || !amount.IsValid() || amount.Sign() <= 0 {
		return fmt.Errorf("%w: a deposit or withdrawal needs a key and a positive amount", shared.ErrInvalidValue)
	}
	return nil
}

// Deposit records a deposit into the provider's escrow (FR-ESC-01, D-50).
func (s *Service) Deposit(ctx context.Context, cmd app.Deposit) error {
	if err := s.checkMoney(cmd.IdempotencyKey, cmd.Amount); err != nil {
		return err
	}
	return s.move(ctx, scopeDeposit, cmd.IdempotencyKey, cmd.ProviderID, cmd.Amount, nil,
		s.env.Settlement.Deposit,
		func(a *escrow.ProviderAccount, receipt string) ([]eventList, error) {
			evs, err := a.RecordDeposit(cmd.Amount, receipt, s.env.Now())
			return []eventList{evs}, err
		})
}

// Withdraw withdraws free escrow only (FR-ESC-01).
func (s *Service) Withdraw(ctx context.Context, cmd app.Withdraw) error {
	if err := s.checkMoney(cmd.IdempotencyKey, cmd.Amount); err != nil {
		return err
	}
	free := func(a *escrow.ProviderAccount) error {
		if cmd.Amount.Cmp(a.Free()) > 0 {
			return fmt.Errorf("%w: withdrawal %s exceeds free escrow %s", shared.ErrInsufficientEscrow, cmd.Amount, a.Free())
		}
		return nil
	}
	return s.move(ctx, scopeWithdraw, cmd.IdempotencyKey, cmd.ProviderID, cmd.Amount, free,
		s.env.Settlement.Withdraw,
		func(a *escrow.ProviderAccount, receipt string) ([]eventList, error) {
			evs, err := a.RecordWithdrawal(cmd.Amount, receipt, s.env.Now())
			return []eventList{evs}, err
		})
}

// move is the shared flow of Deposit and Withdraw: validate and look the key up
// in a transaction, move the money once through Settlement, then record it.
func (s *Service) move(
	ctx context.Context, scope, key string, p shared.ProviderID, amount shared.Money,
	precheck func(*escrow.ProviderAccount) error,
	settle func(context.Context, shared.ProviderID, shared.Money) (ports.SettlementReceipt, error),
	record func(*escrow.ProviderAccount, string) ([]eventList, error),
) error {
	cached := false
	err := s.env.Do(ctx, func(tx ports.Tx) error {
		_, found, err := kit.Lookup[bool](ctx, tx, scope, key)
		if err != nil || found {
			cached = found
			return err
		}
		acct, _, err := tx.Providers().Load(ctx, p)
		if err != nil || precheck == nil {
			return err
		}
		return precheck(acct)
	})
	if err != nil || cached {
		return err
	}
	receipt, err := settle(ctx, p, amount)
	if err != nil {
		return err
	}
	return s.env.Do(ctx, func(tx ports.Tx) error {
		if _, found, err := kit.Lookup[bool](ctx, tx, scope, key); err != nil || found {
			return err
		}
		acct, ver, err := tx.Providers().Load(ctx, p)
		if err != nil {
			return err
		}
		lists, err := record(acct, receipt.Reference)
		if err != nil {
			return err
		}
		if err := tx.Providers().Save(ctx, acct, p, ver); err != nil {
			return err
		}
		if err := kit.Record(ctx, tx, scope, key, true); err != nil {
			return err
		}
		for _, l := range lists {
			if err := tx.Outbox().Append(ctx, l...); err != nil {
				return err
			}
		}
		return nil
	})
}

// Balance returns the provider's escrow balances (FR-ESC-01).
func (s *Service) Balance(ctx context.Context, p shared.ProviderID) (app.BalanceView, error) {
	var out app.BalanceView
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		a, _, err := tx.Providers().Load(ctx, p)
		if err != nil {
			return err
		}
		out = app.BalanceView{ProviderID: p, Total: a.Total(), Locked: a.Locked(), Free: a.Free(), AccruedFees: a.AccruedFees()}
		return nil
	})
	return out, err
}

// Reconcile compares the lock ledger with Settlement.Balances for every
// registered provider and reports each difference as a break; it never changes
// a balance (FR-ESC-04, D-24, D-58).
func (s *Service) Reconcile(ctx context.Context) (app.ReconciliationReport, error) {
	ledger := map[shared.ProviderID]escrow.Balances{}
	var ids []shared.ProviderID
	err := s.env.UoW.Do(ctx, func(tx ports.Tx) error {
		var err error
		if ids, err = tx.Providers().List(ctx); err != nil {
			return err
		}
		for _, id := range ids {
			a, _, err := tx.Providers().Load(ctx, id)
			if err != nil {
				return err
			}
			ledger[id] = a.Ledger()
		}
		return nil
	})
	if err != nil {
		return app.ReconciliationReport{}, err
	}
	settlement := make(map[shared.ProviderID]escrow.Balances, len(ids))
	for _, id := range ids {
		b, err := s.env.Settlement.Balances(ctx, id)
		if err != nil {
			return app.ReconciliationReport{}, err
		}
		settlement[id] = escrow.Balances{Total: b.Total, Locked: b.Locked}
	}
	breaks, err := escrow.Reconcile(ledger, settlement)
	if err != nil {
		return app.ReconciliationReport{}, err
	}
	rep := app.ReconciliationReport{RanAt: s.env.Now(), ProvidersChecked: len(ids)}
	for _, b := range breaks {
		rep.Breaks = append(rep.Breaks, app.ReconciliationBreak{
			ProviderID: b.ProviderID, Field: app.BreakField(b.Field), Ledger: b.Ledger, Settlement: b.Settlement, Difference: b.Difference,
		})
	}
	return rep, nil
}
