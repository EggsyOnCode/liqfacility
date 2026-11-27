package simledger

import (
	"context"
	"fmt"
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Lock implements ports.Settlement: idempotent per ref (also after release, D-L4-02); the same ref with another
// provider or amount is shared.ErrConflict (D-55).
func (l *Ledger) Lock(ctx context.Context, ref ports.LockRef, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	if err := validRef(ref); err != nil {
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
	if e, ok := l.locks[ref]; ok {
		return repeatLock(e, p, amount)
	}
	if amount.Micros().Cmp(a.free()) > 0 {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: lock %s exceeds free funds", shared.ErrInsufficientEscrow, amount)
	}
	a.adjust(zeroInt(), amount.Micros())
	rc := l.receipt(amount.Micros())
	l.locks[ref] = &lockEntry{owner: p, amount: amount.Micros(), remaining: amount.Micros(), receipt: rc}
	return rc, nil
}

func repeatLock(e *lockEntry, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	if e.owner != p || e.amount.Cmp(amount.Micros()) != 0 {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: lock reference exists with another provider or amount", shared.ErrConflict)
	}
	rc := e.receipt
	rc.AlreadySettled = true
	return rc, nil
}

// Unlock implements ports.Settlement: it releases the whole remainder; repeating it is an AlreadySettled receipt
// with zero Amount, an unknown ref is shared.ErrNotFound (D-55).
func (l *Ledger) Unlock(ctx context.Context, ref ports.LockRef) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.locks[ref]
	if !ok {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: lock %s/%s", shared.ErrNotFound, ref.Purpose, ref.ID)
	}
	if e.released {
		rc := e.unlocked
		rc.AlreadySettled = true
		rc.Amount = shared.ZeroMoney()
		return rc, nil
	}
	a := l.accounts[e.owner]
	a.adjust(zeroInt(), new(big.Int).Neg(e.remaining))
	e.unlocked = l.receipt(e.remaining)
	e.remaining, e.released = zeroInt(), true
	return e.unlocked, nil
}

func validRef(ref ports.LockRef) error {
	if !ref.Purpose.IsValid() || ref.ID == "" {
		return fmt.Errorf("%w: invalid lock reference", shared.ErrInvalidValue)
	}
	return nil
}
