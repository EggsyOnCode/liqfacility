package simledger

import (
	"math/big"
	"sync"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// This file holds the state and the read surface of the simledger adapter. Beyond ports.Settlement the ledger
// offers a small simulation surface (oracle, positions, read accessors) because the in-memory double-entry
// ledger has to stand in for FacilityEscrow plus a venue (D-22, D-28, D-53, D-57, D-L4-06).
//
// Contract common to the Settlement methods:
//   - Receipts carry a deterministic Reference "ledger-<n>" where n counts every successful, state-changing
//     operation from 1 (an idempotent repeat returns the ORIGINAL receipt with AlreadySettled set), SettledAt
//     from the injected clock at the time of the operation, and valid Money in Amount and BadDebt (ZeroMoney()
//     when nothing moved, D-62).
//   - A failed call changes nothing. Errors wrap the shared sentinels.
//   - Safe for concurrent use.
//   - Execute enforces the floor against the ledger's OWN oracle (SetOraclePrice), never against
//     SettlementInstruction.ReferencePrice (D-69b).

// PositionState is the ledger's record of one venue position.
type PositionState struct {
	// Asset is the collateral token of the position.
	Asset shared.AssetID
	// Collateral is the collateral quantity still in the position.
	Collateral shared.Quantity
	// Debt is the stablecoin debt still outstanding (after repayments and write-offs).
	Debt shared.Money
	// ExcessToBorrower is the cumulative proceeds that exceeded the outstanding debt and were paid back to the
	// borrower in USDC (D-28 safety net).
	ExcessToBorrower shared.Money
	// BadDebt is the cumulative debt written off (D-53).
	BadDebt shared.Money
}

// account keeps its balances as immutable Money values that are rebuilt only when a balance changes, so a
// failed operation leaves the very same values behind.
type account struct {
	address string
	bal     ports.EscrowBalances
}

func newAccount(address string) *account {
	z := shared.ZeroMoney()
	return &account{address: address, bal: ports.EscrowBalances{Total: z, Locked: z, Free: z}}
}

// adjust adds the deltas (possibly negative) to total and locked and rebuilds the three balances. Callers have
// checked that the result is valid, so it cannot fail.
func (a *account) adjust(dTotal, dLocked *big.Int) {
	total := new(big.Int).Add(a.bal.Total.Micros(), dTotal)
	locked := new(big.Int).Add(a.bal.Locked.Micros(), dLocked)
	a.bal = ports.EscrowBalances{
		Total: moneyOf(total), Locked: moneyOf(locked), Free: moneyOf(new(big.Int).Sub(total, locked)),
	}
}

func (a *account) free() *big.Int { return a.bal.Free.Micros() }

type lockEntry struct {
	owner     shared.ProviderID
	amount    *big.Int
	remaining *big.Int
	released  bool
	receipt   ports.SettlementReceipt
	unlocked  ports.SettlementReceipt
}

type posKey struct {
	venue    shared.VenueID
	position shared.PositionID
}

type position struct {
	asset      shared.AssetID
	collateral *big.Int
	debt       *big.Int
	excess     *big.Int
	badDebt    *big.Int
}

type collKey struct {
	provider shared.ProviderID
	asset    shared.AssetID
}

// Ledger is the in-memory double-entry Settlement adapter.
type Ledger struct {
	mu        sync.Mutex
	clock     ports.Clock
	ops       int
	oracle    map[shared.AssetID]shared.Price
	accounts  map[shared.ProviderID]*account
	locks     map[ports.LockRef]*lockEntry
	fills     map[shared.FillID]ports.SettlementReceipt
	positions map[posKey]*position
	venueRecv map[shared.VenueID]*big.Int
	collOf    map[collKey]*big.Int
}

var _ ports.Settlement = (*Ledger)(nil)

// New returns an empty ledger that stamps receipts with clock.Now().
func New(clock ports.Clock) *Ledger {
	return &Ledger{
		clock:     clock,
		oracle:    map[shared.AssetID]shared.Price{},
		accounts:  map[shared.ProviderID]*account{},
		locks:     map[ports.LockRef]*lockEntry{},
		fills:     map[shared.FillID]ports.SettlementReceipt{},
		positions: map[posKey]*position{},
		venueRecv: map[shared.VenueID]*big.Int{},
		collOf:    map[collKey]*big.Int{},
	}
}

// SetOraclePrice sets the oracle price of an asset, the price Execute's floor check reads (I9, D-28, D-57).
// Execute of an asset with no oracle price fails with shared.ErrNotFound.
func (l *Ledger) SetOraclePrice(asset shared.AssetID, price shared.Price) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.oracle[asset] = price
}

// Position returns the recorded state of a registered position.
func (l *Ledger) Position(venue shared.VenueID, positionID shared.PositionID) (PositionState, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, ok := l.positions[posKey{venue, positionID}]
	if !ok {
		return PositionState{}, false
	}
	return PositionState{
		Asset: p.asset, Collateral: quantityOf(p.collateral), Debt: moneyOf(p.debt),
		ExcessToBorrower: moneyOf(p.excess), BadDebt: moneyOf(p.badDebt),
	}, true
}

// VenueReceived returns the cumulative stablecoins credited to the venue by Execute (valid Money).
func (l *Ledger) VenueReceived(venue shared.VenueID) shared.Money {
	l.mu.Lock()
	defer l.mu.Unlock()
	return moneyOf(l.venueRecv[venue])
}

// CollateralOf returns the collateral tokens of an asset credited to a provider by Execute (valid Quantity).
func (l *Ledger) CollateralOf(provider shared.ProviderID, asset shared.AssetID) shared.Quantity {
	l.mu.Lock()
	defer l.mu.Unlock()
	return quantityOf(l.collOf[collKey{provider, asset}])
}

// ProviderAddress returns the settlement address recorded by RegisterProvider.
func (l *Ledger) ProviderAddress(p shared.ProviderID) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.accounts[p]
	if !ok {
		return "", false
	}
	return a.address, true
}

// moneyOf wraps v (nil means zero) as a valid Money; the ledger never holds an invalid amount.
func moneyOf(v *big.Int) shared.Money {
	if v == nil {
		return shared.ZeroMoney()
	}
	m, err := shared.NewMoney(new(big.Int).Set(v))
	if err != nil {
		return shared.ZeroMoney()
	}
	return m
}

func quantityOf(v *big.Int) shared.Quantity {
	if v == nil {
		return shared.ZeroQuantity()
	}
	q, err := shared.NewQuantity(new(big.Int).Set(v))
	if err != nil {
		return shared.ZeroQuantity()
	}
	return q
}

// receipt stamps a new receipt for a state-changing operation. The caller holds l.mu.
func (l *Ledger) receipt(amount *big.Int) ports.SettlementReceipt {
	l.ops++
	return ports.SettlementReceipt{
		Reference: "ledger-" + big.NewInt(int64(l.ops)).String(),
		SettledAt: l.clock.Now().UTC(),
		Amount:    moneyOf(amount),
		BadDebt:   shared.ZeroMoney(),
	}
}
