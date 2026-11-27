package escrow

import (
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func positive(amount shared.Money, what string) error {
	if !amount.IsValid() || amount.Sign() <= 0 {
		return fmt.Errorf("%w: %s must be strictly positive", shared.ErrInvalidValue, what)
	}
	return nil
}

func (r LockRef) validate() error {
	if !r.Purpose.IsValid() || r.ID == "" {
		return fmt.Errorf("%w: invalid lock reference", shared.ErrInvalidValue)
	}
	return nil
}

// add and sub combine valid Money values, which cannot fail (shared.Money is unbounded).
func add(a, b shared.Money) shared.Money {
	r, _ := a.Add(b)
	return r
}

func sub(a, b shared.Money) shared.Money {
	r, _ := a.Sub(b)
	return r
}

func checkNow(now time.Time) error {
	if now.IsZero() {
		return fmt.Errorf("%w: zero time", shared.ErrInvalidValue)
	}
	return nil
}

// RecordDeposit records a deposit receipt (FR-ESC-01, D-50): Total grows by amount. It raises EscrowDeposited.
func (a *ProviderAccount) RecordDeposit(amount shared.Money, receipt string, now time.Time) ([]events.Event, error) {
	if err := positive(amount, "deposit"); err != nil {
		return nil, err
	}
	if err := checkNow(now); err != nil {
		return nil, err
	}
	a.total = add(a.total, amount)
	return []events.Event{events.EscrowDeposited{Meta: a.nextMeta(now), ProviderID: a.id, Amount: amount, Receipt: receipt}}, nil
}

// RecordWithdrawal records a withdrawal receipt (FR-ESC-01): only FREE escrow may leave. It raises EscrowWithdrawn.
func (a *ProviderAccount) RecordWithdrawal(amount shared.Money, receipt string, now time.Time) ([]events.Event, error) {
	if err := positive(amount, "withdrawal"); err != nil {
		return nil, err
	}
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if amount.Cmp(a.Free()) > 0 {
		return nil, fmt.Errorf("%w: withdrawal %s exceeds free escrow %s", shared.ErrInsufficientEscrow, amount, a.Free())
	}
	a.total = sub(a.total, amount)
	return []events.Event{events.EscrowWithdrawn{Meta: a.nextMeta(now), ProviderID: a.id, Amount: amount, Receipt: receipt}}, nil
}

// RecordLock records that Settlement.Lock locked amount under ref (FR-ESC-02, D-24, D-55). It is idempotent per
// ref (also after release, D-L4-02); a different amount is ErrConflict. It raises EscrowLocked.
func (a *ProviderAccount) RecordLock(ref LockRef, amount shared.Money, receipt string, now time.Time) ([]events.Event, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}
	if err := positive(amount, "lock"); err != nil {
		return nil, err
	}
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if e, ok := a.locks[ref]; ok {
		if e.amount.Equal(amount) {
			return nil, nil
		}
		return nil, fmt.Errorf("%w: lock %s/%s exists with amount %s", shared.ErrConflict, ref.Purpose, ref.ID, e.amount)
	}
	if amount.Cmp(a.Free()) > 0 {
		return nil, fmt.Errorf("%w: lock %s exceeds free escrow %s", shared.ErrInsufficientEscrow, amount, a.Free())
	}
	a.locked = add(a.locked, amount)
	a.locks[ref] = &lockEntry{amount: amount, remaining: amount}
	return []events.Event{events.EscrowLocked{
		Meta: a.nextMeta(now), ProviderID: a.id, Amount: amount, Purpose: ref.Purpose, Reference: ref.ID, Receipt: receipt,
	}}, nil
}

// RecordFillSettled records that a fill drew proceeds on the lock ref and left escrow to the venue (FR-ESC-03,
// D-55). It is idempotent per fill ID and raises no event.
func (a *ProviderAccount) RecordFillSettled(ref LockRef, fillID shared.FillID, proceeds shared.Money, now time.Time) ([]events.Event, error) {
	if !fillID.IsValid() {
		return nil, fmt.Errorf("%w: empty fill ID", shared.ErrInvalidValue)
	}
	if err := positive(proceeds, "proceeds"); err != nil {
		return nil, err
	}
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if _, done := a.fills[fillID]; done {
		return nil, nil
	}
	e, ok := a.locks[ref]
	if !ok {
		return nil, fmt.Errorf("%w: lock %s/%s", shared.ErrNotFound, ref.Purpose, ref.ID)
	}
	if proceeds.Cmp(e.remaining) > 0 {
		return nil, fmt.Errorf("%w: proceeds %s exceed lock remainder %s", shared.ErrInsufficientEscrow, proceeds, e.remaining)
	}
	e.remaining, a.locked, a.total = sub(e.remaining, proceeds), sub(a.locked, proceeds), sub(a.total, proceeds)
	a.fills[fillID] = struct{}{}
	return nil, nil
}

// RecordUnlock records that Settlement.Unlock released the whole remainder of the lock ref (FR-ESC-02, D-55,
// D-56). It raises EscrowUnlocked; a release of an already released lock is a no-op.
func (a *ProviderAccount) RecordUnlock(ref LockRef, receipt string, now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	e, ok := a.locks[ref]
	if !ok {
		return nil, fmt.Errorf("%w: lock %s/%s", shared.ErrNotFound, ref.Purpose, ref.ID)
	}
	if e.released {
		return nil, nil
	}
	released := e.remaining
	a.locked = sub(a.locked, released)
	e.remaining, e.released = shared.ZeroMoney(), true
	return []events.Event{events.EscrowUnlocked{
		Meta: a.nextMeta(now), ProviderID: a.id, Amount: released, Purpose: ref.Purpose, Reference: ref.ID, Receipt: receipt,
	}}, nil
}

// CheckFunded is the I3 check with a caller-provided stress price (D-16): it returns RequiredEscrow, with
// shared.ErrInsufficientEscrow when Free is below it. It never changes the account.
func (a *ProviderAccount) CheckFunded(quantity shared.Quantity, discount shared.BasisPoints, stressPrice shared.Price) (shared.Money, error) {
	req, err := RequiredEscrow(quantity, discount, stressPrice)
	if err != nil {
		return shared.Money{}, err
	}
	if req.Cmp(a.Free()) > 0 {
		return req, fmt.Errorf("%w: required %s, free %s", shared.ErrInsufficientEscrow, req, a.Free())
	}
	return req, nil
}

// RequiredEscrow is the I3 requirement: quantity x (stress price discounted by discount), the discounted price
// rounded down (D-13) and the product rounded UP so that the lock never undershoots (D-L4-05).
func RequiredEscrow(quantity shared.Quantity, discount shared.BasisPoints, stressPrice shared.Price) (shared.Money, error) {
	if !quantity.IsValid() || quantity.IsZero() {
		return shared.Money{}, fmt.Errorf("%w: quantity must be positive", shared.ErrInvalidValue)
	}
	dp, err := shared.NewDiscountedPrice(stressPrice, discount)
	if err != nil {
		return shared.Money{}, err
	}
	return shared.Notional(quantity, dp.Price(), shared.RoundUp)
}
