package simledger

import (
	"context"
	"fmt"
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// RegisterProvider implements ports.Settlement: it records the address and opens a zero account; repeating it
// with the same address is a no-op, a different address is shared.ErrConflict (D-64).
func (l *Ledger) RegisterProvider(ctx context.Context, p shared.ProviderID, settlementAddress string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !p.IsValid() || settlementAddress == "" {
		return fmt.Errorf("%w: provider needs an ID and a settlement address", shared.ErrInvalidValue)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if a, ok := l.accounts[p]; ok {
		if a.address != settlementAddress {
			return fmt.Errorf("%w: provider %s is registered with another address", shared.ErrConflict, p)
		}
		return nil
	}
	l.accounts[p] = newAccount(settlementAddress)
	return nil
}

// Balances implements ports.Settlement.
func (l *Ledger) Balances(ctx context.Context, p shared.ProviderID) (ports.EscrowBalances, error) {
	if err := ctx.Err(); err != nil {
		return ports.EscrowBalances{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	a, err := l.account(p)
	if err != nil {
		return ports.EscrowBalances{}, err
	}
	return a.bal, nil
}

// Deposit implements ports.Settlement. It is not idempotent (D-50).
func (l *Ledger) Deposit(ctx context.Context, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	if err := requirePositive(amount); err != nil {
		return ports.SettlementReceipt{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	a, err := l.account(p)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	a.adjust(amount.Micros(), zeroInt())
	return l.receipt(amount.Micros()), nil
}

// Withdraw implements ports.Settlement: only free funds may leave.
func (l *Ledger) Withdraw(ctx context.Context, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	if err := requirePositive(amount); err != nil {
		return ports.SettlementReceipt{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	a, err := l.account(p)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	if amount.Micros().Cmp(a.free()) > 0 {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: withdrawal %s exceeds free funds", shared.ErrInsufficientEscrow, amount)
	}
	a.adjust(new(big.Int).Neg(amount.Micros()), zeroInt())
	return l.receipt(amount.Micros()), nil
}

// account returns the registered account. The caller holds l.mu.
func (l *Ledger) account(p shared.ProviderID) (*account, error) {
	a, ok := l.accounts[p]
	if !ok {
		return nil, fmt.Errorf("%w: provider %q is not registered", shared.ErrNotFound, p)
	}
	return a, nil
}

func requirePositive(amount shared.Money) error {
	if !amount.IsValid() || amount.Sign() <= 0 {
		return fmt.Errorf("%w: amount must be strictly positive", shared.ErrInvalidValue)
	}
	return nil
}
