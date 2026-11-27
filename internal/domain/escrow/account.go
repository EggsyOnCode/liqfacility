package escrow

import (
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// ProviderAccount is the ProviderAccount aggregate root: one per capital
// provider or registered liquidator (D-19). It is the lock ledger of escrowed
// stablecoins, amounts locked by live commitments and bids, and accrued fees
// (the FeeLedger is part of this aggregate). The on-chain FacilityEscrow is the
// balance truth; this aggregate only mirrors it (D-24). Invariant: locked <=
// escrowed at all times.
type ProviderAccount struct {
	id      shared.ProviderID
	name    string
	address string
	total   shared.Money
	locked  shared.Money
	locks   map[LockRef]*lockEntry
	fills   map[shared.FillID]struct{}
	fees    map[shared.CommitmentID]*feeEntry
	seq     int
}

type lockEntry struct {
	amount    shared.Money
	remaining shared.Money
	released  bool
}

type feeEntry struct {
	fee   shared.Money
	state FeeState
}

// NewProviderAccount registers a provider or liquidator (FR-COM-01, D-19) with zero balances. The ID must be
// valid and the display name and settlement address non-empty (shared.ErrInvalidValue). It raises
// ProviderRegistered.
func NewProviderAccount(id shared.ProviderID, displayName, settlementAddress string, now time.Time) (*ProviderAccount, []events.Event, error) {
	if !id.IsValid() || displayName == "" || settlementAddress == "" || now.IsZero() {
		return nil, nil, fmt.Errorf("%w: provider needs id, display name, settlement address and time", shared.ErrInvalidValue)
	}
	a := &ProviderAccount{
		id: id, name: displayName, address: settlementAddress,
		total: shared.ZeroMoney(), locked: shared.ZeroMoney(),
		locks: map[LockRef]*lockEntry{}, fills: map[shared.FillID]struct{}{}, fees: map[shared.CommitmentID]*feeEntry{},
	}
	return a, []events.Event{events.ProviderRegistered{Meta: a.nextMeta(now), ProviderID: id, DisplayName: displayName, SettlementAddress: settlementAddress}}, nil
}

// nextMeta builds the next event envelope and advances the event counter. Callers have validated the ID and
// the instant, the only inputs NewMeta rejects.
func (a *ProviderAccount) nextMeta(now time.Time) events.Meta {
	a.seq++
	meta, _ := events.NewMeta(fmt.Sprintf("%s#e%d", a.id, a.seq), a.id.String(), now)
	return meta
}

// ID returns the provider ID.
func (a *ProviderAccount) ID() shared.ProviderID { return a.id }

// DisplayName returns the display name.
func (a *ProviderAccount) DisplayName() string { return a.name }

// SettlementAddress returns the settlement address.
func (a *ProviderAccount) SettlementAddress() string { return a.address }

// Total returns the escrowed balance the ledger holds.
func (a *ProviderAccount) Total() shared.Money { return a.total }

// Locked returns the locked part.
func (a *ProviderAccount) Locked() shared.Money { return a.locked }

// Free returns Total minus Locked, the only part that may be withdrawn or locked.
func (a *ProviderAccount) Free() shared.Money {
	return sub(a.total, a.locked)
}

// Ledger returns Total and Locked as the Balances compared against the settlement layer (FR-ESC-04).
func (a *ProviderAccount) Ledger() Balances { return Balances{Total: a.total, Locked: a.locked} }

// Lock returns the lock entry for ref.
func (a *ProviderAccount) Lock(ref LockRef) (LockView, bool) {
	e, ok := a.locks[ref]
	if !ok {
		return LockView{}, false
	}
	return LockView{Ref: ref, Amount: e.amount, Remaining: e.remaining, Released: e.released}, true
}

// Locks returns every lock entry ordered by purpose text then ID text (bytewise).
func (a *ProviderAccount) Locks() []LockView {
	refs := make([]LockRef, 0, len(a.locks))
	for r := range a.locks {
		refs = append(refs, r)
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].Purpose != refs[j].Purpose {
			return refs[i].Purpose < refs[j].Purpose
		}
		return refs[i].ID < refs[j].ID
	})
	out := make([]LockView, 0, len(refs))
	for _, r := range refs {
		v, _ := a.Lock(r)
		out = append(out, v)
	}
	return out
}

// Clone returns an independent deep copy of the account (repositories hand out copies). Money values are
// immutable, so copying the maps suffices.
func (a *ProviderAccount) Clone() *ProviderAccount {
	c := *a
	c.locks = make(map[LockRef]*lockEntry, len(a.locks))
	for k, v := range a.locks {
		e := *v
		c.locks[k] = &e
	}
	c.fills = make(map[shared.FillID]struct{}, len(a.fills))
	for k := range a.fills {
		c.fills[k] = struct{}{}
	}
	c.fees = make(map[shared.CommitmentID]*feeEntry, len(a.fees))
	for k, v := range a.fees {
		e := *v
		c.fees[k] = &e
	}
	return &c
}
