package app

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Every command carries an IdempotencyKey: a caller-chosen string (the
// Idempotency-Key header over HTTP) that makes the command repeatable. Repeating
// a command with the same key returns the original result with no new side
// effects (NFR-05, FR-API-03). The key is scoped by command type. Commands hold
// only domain value objects; adapters validate raw input at the boundary and the
// value-object constructors validate it again (NFR-08).

// RegisterProvider registers a capital provider or a liquidator (FR-COM-01, D-19).
// A liquidator is a ProviderAccount that never posts a commitment.
type RegisterProvider struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// DisplayName is the provider's display name; non-empty.
	DisplayName string
	// SettlementAddress is the provider's on-chain settlement address; non-empty.
	// The use case passes it to Settlement.RegisterProvider, which is where the
	// evm adapter validates it against its configured provider table (D-64).
	SettlementAddress string
}

// PostCommitment posts a commitment (FR-COM-02). Validation: quantity > 0,
// discount 1 to 5 000 bp, window length at most the configured maximum, posted
// at least the configured lead time before the window starts.
type PostCommitment struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// ProviderID is the posting provider.
	ProviderID shared.ProviderID
	// Asset is the committed asset.
	Asset shared.AssetID
	// Window is the capacity window in which the commitment binds.
	Window shared.CapacityWindow
	// Quantity is the committed quantity.
	Quantity shared.Quantity
	// Discount is the discount factor applied to the reference price.
	Discount shared.BasisPoints
	// Fee is the flat commitment fee for the window in basis points (D-21).
	Fee shared.BasisPoints
}

// CancelCommitment cancels a Posted commitment before its window starts (FR-COM-04).
type CancelCommitment struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// ProviderID is the owning provider; a provider acts only on its own commitments (NFR-07).
	ProviderID shared.ProviderID
	// Asset is the committed asset; it keys the CapacityBook (D-15).
	Asset shared.AssetID
	// CommitmentID identifies the commitment.
	CommitmentID shared.CommitmentID
}

// SubmitLiquidation is a venue's request to sell collateral of a position
// (FR-LIQ-01).
type SubmitLiquidation struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// VenueID is the submitting venue; a venue acts only on its own requests (NFR-07).
	VenueID shared.VenueID
	// PositionID is the borrower position.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// Quantity is the collateral quantity to sell; positive.
	Quantity shared.Quantity
	// MaxDiscount is the maximum discount the venue accepts.
	MaxDiscount shared.BasisPoints
	// EligibleAt is the eligibility time; with the sequence it defines FIFO order (I5).
	EligibleAt time.Time
	// HealthFactor is the venue-reported health factor; 10 000 is 1.0. It is a
	// BasisPoints, so a value above 10 000 is rejected by the adapter's
	// constructor, and 10 000 itself fails the submission sanity check: a position
	// at or above 1.0 is not liquidatable (D-27). The authoritative check runs at
	// fill time (FR-LIQ-14).
	HealthFactor shared.BasisPoints
	// EstimatedShortfall is the venue's estimated shortfall, for the FR-LIQ-07
	// tiebreak; ZeroMoney() when the venue has no estimate (D-62).
	EstimatedShortfall shared.Money
}

// CureLiquidation reports that a request's borrower repaid or added collateral
// (FR-LIQ-08). The evm watcher also issues it after N confirmations (D-26).
type CureLiquidation struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// VenueID is the acting venue; a venue acts only on its own requests
	// (NFR-07). A request owned by another venue returns shared.ErrNotFound, so
	// foreign request IDs are not revealed (D-66). The evm watcher passes the
	// VenueID of the RequestView it resolved.
	VenueID shared.VenueID
	// RequestID identifies the request.
	RequestID shared.RequestID
}

// CancelLiquidation cancels a request (FR-LIQ-12, D-14). The evm watcher issues
// it with LiquidatedElsewhere after N confirmations (D-26).
type CancelLiquidation struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// VenueID is the acting venue; same ownership rule as CureLiquidation (NFR-07, D-66).
	VenueID shared.VenueID
	// RequestID identifies the request.
	RequestID shared.RequestID
	// Reason is VenueCancelled or LiquidatedElsewhere.
	Reason shared.CancelReason
}

// PlaceBid places a bid in an asset's open reopening auction (FR-AUC-04).
type PlaceBid struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// ProviderID is the bidder: a provider or a registered liquidator (D-19).
	ProviderID shared.ProviderID
	// Asset is the auctioned asset; the open auction is found by asset.
	Asset shared.AssetID
	// LimitPrice is the highest price per token the bidder will pay.
	LimitPrice shared.Price
	// Quantity is the quantity bid for; positive.
	Quantity shared.Quantity
}

// Deposit deposits stablecoins into a provider's escrow (FR-ESC-01).
type Deposit struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// ProviderID is the depositing provider.
	ProviderID shared.ProviderID
	// Amount is the amount to deposit; positive.
	Amount shared.Money
}

// Withdraw withdraws free stablecoins from a provider's escrow (FR-ESC-01).
type Withdraw struct {
	// IdempotencyKey makes the command repeatable.
	IdempotencyKey string
	// ProviderID is the withdrawing provider.
	ProviderID shared.ProviderID
	// Amount is the amount to withdraw; positive and at most the free balance.
	Amount shared.Money
}
