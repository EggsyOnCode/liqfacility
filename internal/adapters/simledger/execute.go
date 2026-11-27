package simledger

import (
	"context"
	"fmt"
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func zeroInt() *big.Int { return new(big.Int) }

// OpenPosition registers a venue position with its collateral and debt (D-28, D-53). A position of the same
// venue and ID that already exists is shared.ErrConflict; an invalid ID, asset, quantity or debt (debt must be
// non-negative) is shared.ErrInvalidValue. Execute against an unregistered position works but has no debt cap
// and no bad debt.
func (l *Ledger) OpenPosition(venue shared.VenueID, positionID shared.PositionID, asset shared.AssetID, collateral shared.Quantity, debt shared.Money) error {
	if !venue.IsValid() || !positionID.IsValid() || !asset.IsValid() || !collateral.IsValid() || !debt.IsValid() || debt.Sign() < 0 {
		return fmt.Errorf("%w: invalid position", shared.ErrInvalidValue)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	key := posKey{venue, positionID}
	if _, ok := l.positions[key]; ok {
		return fmt.Errorf("%w: position %s/%s exists", shared.ErrConflict, venue, positionID)
	}
	l.positions[key] = &position{
		asset: asset, collateral: collateral.Units(), debt: debt.Micros(), excess: zeroInt(), badDebt: zeroInt(),
	}
	return nil
}

// FillSettled implements ports.Settlement.
func (l *Ledger) FillSettled(ctx context.Context, fillID shared.FillID) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.fills[fillID]
	return ok, nil
}

// Execute implements ports.Settlement: dedupe by fill ID (D-23), conservation against the named lock (I7), the
// floor against the ledger's own oracle (I9, D-57), the debt cap and bad debt (D-28, D-53). A failure changes
// nothing.
func (l *Ledger) Execute(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	if !ins.FillID.IsValid() {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: empty fill ID", shared.ErrInvalidValue)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if rc, ok := l.fills[ins.FillID]; ok {
		rc.AlreadySettled = true
		return rc, nil
	}
	if err := validInstruction(ins); err != nil {
		return ports.SettlementReceipt{}, err
	}
	lk, err := l.checkLock(ins)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	if err := l.checkFloor(ins); err != nil {
		return ports.SettlementReceipt{}, err
	}
	pos, err := l.checkPosition(ins)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	return l.apply(ins, lk, pos), nil
}

func validInstruction(ins ports.SettlementInstruction) error {
	if !ins.VenueID.IsValid() || !ins.PositionID.IsValid() || !ins.ProviderID.IsValid() || !ins.Asset.IsValid() ||
		!ins.Quantity.IsValid() || ins.Quantity.IsZero() || !ins.Price.IsValid() ||
		!ins.Proceeds.IsValid() || ins.Proceeds.Sign() <= 0 {
		return fmt.Errorf("%w: invalid settlement instruction", shared.ErrInvalidValue)
	}
	return validRef(ins.Lock)
}

// checkLock finds the lock the fill draws on and checks ownership and cover. The caller holds l.mu.
func (l *Ledger) checkLock(ins ports.SettlementInstruction) (*lockEntry, error) {
	lk, ok := l.locks[ins.Lock]
	if !ok {
		return nil, fmt.Errorf("%w: lock %s/%s", shared.ErrNotFound, ins.Lock.Purpose, ins.Lock.ID)
	}
	if lk.owner != ins.ProviderID {
		return nil, fmt.Errorf("%w: lock belongs to another provider", shared.ErrConflict)
	}
	if lk.released || ins.Proceeds.Micros().Cmp(lk.remaining) > 0 {
		return nil, fmt.Errorf("%w: proceeds %s exceed the lock remainder", shared.ErrInsufficientEscrow, ins.Proceeds)
	}
	return lk, nil
}

// checkFloor enforces I9 against the ledger's own oracle with the D-57 tolerance of one raw USDC unit:
// (proceeds + 1) x 1e18 >= floorPrice x quantity, the floor price being oracle x (10000 - maxDiscount) / 10000
// rounded up. The caller holds l.mu.
func (l *Ledger) checkFloor(ins ports.SettlementInstruction) error {
	oracle, ok := l.oracle[ins.Asset]
	if !ok {
		return fmt.Errorf("%w: no oracle price for %s", shared.ErrNotFound, ins.Asset)
	}
	d := big.NewInt(shared.BasisPointsDenominator)
	num := new(big.Int).Mul(oracle.Micros(), big.NewInt(ins.MaxDiscount.Complement().Value()))
	floorPrice := new(big.Int).Div(new(big.Int).Add(num, new(big.Int).Sub(d, big.NewInt(1))), d)
	lhs := new(big.Int).Mul(new(big.Int).Add(ins.Proceeds.Micros(), big.NewInt(1)), pow10(shared.QuantityDecimals))
	rhs := new(big.Int).Mul(floorPrice, ins.Quantity.Units())
	if lhs.Cmp(rhs) < 0 {
		return fmt.Errorf("%w: fill price is below the oracle floor", shared.ErrInvalidValue)
	}
	return nil
}

func pow10(n uint32) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

// checkPosition validates the fill against a registered position; nil means the position is not registered. The
// caller holds l.mu.
func (l *Ledger) checkPosition(ins ports.SettlementInstruction) (*position, error) {
	pos, ok := l.positions[posKey{ins.VenueID, ins.PositionID}]
	if !ok {
		return nil, nil
	}
	if pos.asset != ins.Asset {
		return nil, fmt.Errorf("%w: asset %s differs from the position's %s", shared.ErrInvalidValue, ins.Asset, pos.asset)
	}
	if ins.Quantity.Units().Cmp(pos.collateral) > 0 {
		return nil, fmt.Errorf("%w: quantity exceeds the position's collateral", shared.ErrInvalidValue)
	}
	return pos, nil
}

// apply moves the money and the tokens of a checked fill and records its receipt. It cannot fail. The caller
// holds l.mu.
func (l *Ledger) apply(ins ports.SettlementInstruction, lk *lockEntry, pos *position) ports.SettlementReceipt {
	proceeds, qty := ins.Proceeds.Micros(), ins.Quantity.Units()
	acct := l.accounts[ins.ProviderID]
	lk.remaining.Sub(lk.remaining, proceeds)
	acct.adjust(new(big.Int).Neg(proceeds), new(big.Int).Neg(proceeds))
	addTo(l.venueRecv, ins.VenueID, proceeds)
	ck := collKey{ins.ProviderID, ins.Asset}
	if l.collOf[ck] == nil {
		l.collOf[ck] = zeroInt()
	}
	l.collOf[ck].Add(l.collOf[ck], qty)
	rc := l.receipt(proceeds)
	rc.FillID = ins.FillID
	if pos != nil {
		rc.BadDebt = moneyOf(settleOnPosition(pos, proceeds, qty))
	}
	l.fills[ins.FillID] = rc
	return rc
}

func addTo[K comparable](m map[K]*big.Int, k K, v *big.Int) {
	if m[k] == nil {
		m[k] = zeroInt()
	}
	m[k].Add(m[k], v)
}

// settleOnPosition takes the collateral out of the position, repays debt by min(proceeds, debt), records the
// excess (D-28) and writes off the remaining debt when the last collateral left (D-53). It returns the bad debt
// written off by this fill.
func settleOnPosition(pos *position, proceeds, qty *big.Int) *big.Int {
	pos.collateral.Sub(pos.collateral, qty)
	repaid := proceeds
	if pos.debt.Cmp(repaid) < 0 {
		repaid = new(big.Int).Set(pos.debt)
	}
	pos.debt.Sub(pos.debt, repaid)
	pos.excess.Add(pos.excess, new(big.Int).Sub(proceeds, repaid))
	written := zeroInt()
	if pos.collateral.Sign() == 0 && pos.debt.Sign() > 0 {
		written.Set(pos.debt)
		pos.badDebt.Add(pos.badDebt, written)
		pos.debt = zeroInt()
	}
	return written
}
