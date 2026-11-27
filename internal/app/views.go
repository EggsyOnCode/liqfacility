package app

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// CapacityTier is one discount tier of the available-capacity curve.
type CapacityTier struct {
	// Discount is the tier's discount factor.
	Discount shared.BasisPoints
	// Quantity is the capacity available at exactly this discount.
	Quantity shared.Quantity
	// Cumulative is the capacity available at this discount or any lower one.
	Cumulative shared.Quantity
}

// CapacityCurve is the available capacity of an asset at an instant: cumulative
// quantity per discount tier, in ascending discount order (FR-COM-09).
type CapacityCurve struct {
	// Asset is the asset the curve describes.
	Asset shared.AssetID
	// At is the UTC instant the curve was computed for.
	At time.Time
	// Tiers are the discount tiers, ascending by Discount.
	Tiers []CapacityTier
}

// RequestView is the read model of a LiquidationRequest.
type RequestView struct {
	// RequestID identifies the request.
	RequestID shared.RequestID
	// ParentRequestID is the request this one was split from (D-49); empty for a
	// request submitted by a venue.
	ParentRequestID shared.RequestID
	// VenueID is the owning venue.
	VenueID shared.VenueID
	// PositionID is the borrower position.
	PositionID shared.PositionID
	// Asset is the collateral asset.
	Asset shared.AssetID
	// State is the lifecycle state (D-14). One request has exactly one state; a
	// partly filled request is a parent in Settling, Filled or Auctioned with a
	// child holding the remainder (D-49).
	State shared.RequestState
	// CancelReason is set only when State is Cancelled.
	CancelReason shared.CancelReason
	// Quantity is the quantity this request currently carries: the submitted
	// quantity, reduced by any split that moved a remainder to a child (D-49).
	Quantity shared.Quantity
	// FilledQuantity is the quantity settled so far; ZeroQuantity() before any
	// leg settled (D-62).
	FilledQuantity shared.Quantity
	// MaxDiscount is the venue's maximum acceptable discount.
	MaxDiscount shared.BasisPoints
	// EligibleAt is the eligibility time.
	EligibleAt time.Time
	// Sequence is the global sequence number.
	Sequence shared.Sequence
	// Shortfall is the bad debt recognised on the request's settled fills
	// (FR-LIQ-14, D-53); ZeroMoney() until Filled or Auctioned and for a healthy
	// position (D-62).
	Shortfall shared.Money
	// FillIDs are the fill IDs of the request's fills, in order.
	FillIDs []shared.FillID
	// UpdatedAt is the UTC instant of the last state change.
	UpdatedAt time.Time
}

// IndicativeView is the indicative clearing price and volume of an open
// auction, published at the configured interval (FR-AUC-02).
type IndicativeView struct {
	// AuctionID identifies the auction.
	AuctionID shared.AuctionID
	// Asset is the auctioned asset.
	Asset shared.AssetID
	// State is Scheduled or Collecting.
	State shared.AuctionState
	// ReferencePrice is the reference price at auction open.
	ReferencePrice shared.Price
	// HasIndicative is false until some price would clear; then IndicativePrice
	// and IndicativeVolume are meaningful.
	HasIndicative bool
	// IndicativePrice is the price that would clear now.
	IndicativePrice shared.Price
	// IndicativeVolume is the volume that would execute at IndicativePrice;
	// ZeroQuantity() when HasIndicative is false (D-62).
	IndicativeVolume shared.Quantity
	// CollectUntil is the bid cutoff.
	CollectUntil time.Time
	// PublishedAt is the interval boundary the values were computed for: the
	// auction open plus a whole number of indicative intervals (D-66).
	PublishedAt time.Time
}

// BalanceView is the read model of a provider's escrow.
type BalanceView struct {
	// ProviderID identifies the provider.
	ProviderID shared.ProviderID
	// Total is the escrowed balance.
	Total shared.Money
	// Locked is the part locked by live commitments and bids.
	Locked shared.Money
	// Free is the withdrawable part: Total minus Locked.
	Free shared.Money
	// AccruedFees is the commitment fees owed to the provider and not yet paid;
	// ZeroMoney() when none (D-62).
	AccruedFees shared.Money
}

// BreakField says which balance of a provider disagrees (FR-ESC-04).
type BreakField string

// Break fields.
const (
	// BreakFieldTotal is the escrowed total balance.
	BreakFieldTotal BreakField = "total"
	// BreakFieldLocked is the locked part of the balance.
	BreakFieldLocked BreakField = "locked"
)

// ReconciliationBreak is one disagreement between the lock ledger and the
// settlement layer (FR-ESC-04, D-58). The settlement layer is balance truth.
type ReconciliationBreak struct {
	// ProviderID is the provider whose balance disagrees.
	ProviderID shared.ProviderID
	// Field says which balance disagrees.
	Field BreakField
	// Ledger is the value the Go lock ledger holds.
	Ledger shared.Money
	// Settlement is the value Settlement.Balances reports.
	Settlement shared.Money
	// Difference is Ledger minus Settlement; never zero in a break. Ledger,
	// Settlement and Difference are valid Money (D-62).
	Difference shared.Money
}

// ReconciliationReport is the result of one reconciliation run (FR-ESC-04).
type ReconciliationReport struct {
	// RanAt is the UTC instant of the run.
	RanAt time.Time
	// ProvidersChecked is the number of providers compared.
	ProvidersChecked int
	// Breaks lists every disagreement, ascending by provider ID then field; empty
	// when the two layers agree.
	Breaks []ReconciliationBreak
}
