package escrow

import (
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// This file declares the exported API of the Escrow and fees context that the L4 tests specify
// (SRS 3.2, FR-COM-01, FR-COM-10, FR-ESC-01..04, D-16, D-17, D-24, D-54..D-58, D-60).
//
// Conventions common to all behaviour methods of ProviderAccount:
//   - The caller passes `now` (the injected Clock); the aggregate never reads the wall clock. A zero `now`
//     is shared.ErrInvalidValue.
//   - A behaviour method returns the events it raised, in a deterministic order, and nil events with a
//     non-nil error when it fails. A failed call leaves the aggregate unchanged. A call that finds its work
//     already done (an idempotent repeat) returns nil events and a nil error and changes nothing.
//   - Every event has AggregateID == provider ID text, OccurredAt == now (UTC) and a non-empty EventID that is
//     unique within the account and derived deterministically from the account's own history (same calls,
//     same IDs): "<provider>#e<n>" with n counting from 1.
//   - The account is the LEDGER; the settlement layer is balance truth (D-24). The Record* methods therefore
//     record an effect that Settlement already executed and take the settlement receipt reference. They never
//     talk to a port.
//   - Errors wrap the shared sentinels (errors.Is).

// LockRef identifies one escrow lock (D-55): a commitment's lock or a bid's lock. It mirrors ports.LockRef,
// which the domain cannot import; the application layer converts between the two.
type LockRef struct {
	// Purpose says whether the lock backs a commitment or a bid.
	Purpose events.LockPurpose
	// ID is the commitment ID or the bid ID text.
	ID string
}

// Balances is a provider's total and locked escrow balance. Free is Total minus Locked.
type Balances struct {
	// Total is the escrowed stablecoin balance.
	Total shared.Money
	// Locked is the part locked by live commitments and bids.
	Locked shared.Money
}

// LockView is a read-only snapshot of one lock entry of the ledger. Released entries stay in the ledger so
// that a repeated Lock or Unlock is idempotent (D-55).
type LockView struct {
	// Ref is the lock reference.
	Ref LockRef
	// Amount is the amount originally locked.
	Amount shared.Money
	// Remaining is what is still locked: Amount minus the proceeds of fills that drew on the lock; zero once released.
	Remaining shared.Money
	// Released is true once Unlock released the remainder.
	Released bool
}

// FeeState is the state of one FeeLedger entry.
type FeeState string

// Fee states: accrued at activation (D-17), finalised on expiry or exhaustion (D-54, D-60).
const (
	FeeStateAccrued   FeeState = "accrued"
	FeeStateFinalized FeeState = "finalized"
)

// FeeEntry is a read-only snapshot of one FeeLedger entry (FR-COM-10).
type FeeEntry struct {
	// CommitmentID is the commitment the fee is for.
	CommitmentID shared.CommitmentID
	// Fee is fee bp x committed quantity x reference price, rounded up (D-13).
	Fee shared.Money
	// State is Accrued or Finalized.
	State FeeState
}

// FeeSpec is the input of AccrueFee: what CommitmentActivated says plus the commitment's fee rate.
type FeeSpec struct {
	// CommitmentID is the activated commitment.
	CommitmentID shared.CommitmentID
	// Quantity is the committed quantity (the whole commitment, not the available part).
	Quantity shared.Quantity
	// FeeBP is the commitment's fee in basis points.
	FeeBP shared.BasisPoints
	// ReferencePrice is the reference price of the activating tick (D-17).
	ReferencePrice shared.Price
}

// FillInput is the input of InstructionForFill.
type FillInput struct {
	// VenueID routes the instruction (D-22).
	VenueID shared.VenueID
	// PositionID is the borrower position the collateral leaves.
	PositionID shared.PositionID
	// Asset is the collateral token.
	Asset shared.AssetID
	// Leg is the fill leg: one fill ID, one provider, a commitment or a bid.
	Leg events.FillLeg
	// ReferencePrice is the fill's reference price (informational, D-69).
	ReferencePrice shared.Price
	// MaxDiscount is the request's maximum discount.
	MaxDiscount shared.BasisPoints
}

// Instruction is the one settlement instruction a fill leg produces (FR-ESC-03, D-22, D-23). It mirrors
// ports.SettlementInstruction field for field; the application layer converts.
type Instruction struct {
	FillID         shared.FillID
	VenueID        shared.VenueID
	PositionID     shared.PositionID
	Asset          shared.AssetID
	ProviderID     shared.ProviderID
	Lock           LockRef
	Quantity       shared.Quantity
	Price          shared.Price
	Proceeds       shared.Money
	ReferencePrice shared.Price
	MaxDiscount    shared.BasisPoints
}

// BreakField says which balance of a provider disagrees (FR-ESC-04). The values equal app.BreakField's.
type BreakField string

// Break fields.
const (
	BreakFieldTotal  BreakField = "total"
	BreakFieldLocked BreakField = "locked"
)

// Break is one disagreement between the lock ledger and the settlement layer (FR-ESC-04, D-58).
type Break struct {
	ProviderID shared.ProviderID
	Field      BreakField
	// Ledger is the value the Go lock ledger holds.
	Ledger shared.Money
	// Settlement is the value Settlement.Balances reports (balance truth).
	Settlement shared.Money
	// Difference is Ledger minus Settlement; never zero.
	Difference shared.Money
}
