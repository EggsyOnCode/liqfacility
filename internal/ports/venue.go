package ports

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// PositionView is a borrower position as read from a lending venue, translated
// into the domain's terms by the anti-corruption layer. Loan-to-value and
// health factor are derived by the domain from the reference price: LTV can
// reach or exceed 1 for an underwater position (D-27), which a BasisPoints
// value cannot hold.
type PositionView struct {
	// VenueID is the venue holding the position.
	VenueID shared.VenueID
	// PositionID identifies the position at the venue. For an evm venue its text
	// form is the borrower address: "0x" plus 40 lower-case hex digits (D-64).
	PositionID shared.PositionID
	// Asset is the collateral token.
	Asset shared.AssetID
	// Collateral is the collateral quantity in the position.
	Collateral shared.Quantity
	// Debt is the position's outstanding debt in USD.
	Debt shared.Money
	// LiquidationThreshold is the venue's liquidation threshold (LLTV for Morpho).
	LiquidationThreshold shared.BasisPoints
	// Queued is true while the position carries an unexpired queue mark.
	Queued bool
}

// RequestStateChanged tells a venue that one of its liquidation requests changed
// state (FR-LIQ-10). It replaces the removed VenueNotifier payload (D-22).
type RequestStateChanged struct {
	// RequestID identifies the request.
	RequestID shared.RequestID
	// PositionID is the position the request concerns.
	PositionID shared.PositionID
	// Asset is the collateral token.
	Asset shared.AssetID
	// From is the state before the change.
	From shared.RequestState
	// To is the state after the change.
	To shared.RequestState
	// CancelReason is set only when To is Cancelled.
	CancelReason shared.CancelReason
	// Quantity is the quantity the change concerns (filled, queued or returned).
	Quantity shared.Quantity
	// Shortfall is the bad debt recognised on the request's fills (FR-LIQ-14, D-53);
	// set only when To is Filled or Auctioned, ZeroMoney() otherwise (D-62).
	Shortfall shared.Money
	// At is the UTC instant of the change.
	At time.Time
}

// VenueGateway is the anti-corruption layer between the facility and a lending
// venue's contracts (D-22). It owns phase publication, queue marking, position
// reads and notification; money and token movement belong to Settlement.
type VenueGateway interface {
	// PublishPhase publishes an asset's market phase with the instant it expires;
	// after validUntil the oracle reads as Open so a dead facility cannot freeze
	// liquidations (D-25, FR-VEN-02). The phase is a property of the asset, not of
	// a venue, so it takes no VenueID: a deployment has ONE PhaseOracle (address
	// in config.EVM.PhaseOracleAddress) shared by every venue that reads it, and a
	// gateway that fronts several venues publishes once per asset (D-66).
	PublishPhase(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error
	// PublishCoverage publishes an asset's coverage in basis points (at most
	// coverage.MaxBP) with the exclusive instant it expires; after it the on-chain
	// value reads 0 (fail safe, FR-COV-06, FR-COV-07, D-107). Like PublishPhase it
	// takes no VenueID: one PhaseOracle is shared by every venue (D-66). The evm
	// gateway writes validUntil - 1s on-chain (D-L13-02(d)).
	PublishCoverage(ctx context.Context, asset shared.AssetID, coverageBP int64, validUntil time.Time) error
	// MarkQueued marks a position queued at the venue, blocking withdrawCollateral
	// and borrow for it. The mark lapses at validUntil so a dead facility cannot
	// trap borrowers (D-25, FR-VEN-03). Calling it again extends the mark.
	MarkQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID, validUntil time.Time) error
	// ClearQueued removes a position's queue mark before it lapses, because the
	// request was filled, cured, cancelled or returned to the venue (FR-VEN-05).
	// The mark is per (venue, position), but a position can have several requests
	// at once: a Filled parent and its Queued child share the position (D-49).
	// The use case therefore calls ClearQueued only when no request of the
	// position is left in a non-final state (Pending, Reserved, Queued, InAuction
	// or Settling, found with RequestRepo.ByPosition inside the same Tx); while a
	// sibling is live it calls MarkQueued instead, refreshing validUntil (D-65).
	// Clearing an unmarked position is not an error.
	ClearQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error
	// Position reads one position (D-58). The fill-time health check (D-27) and the
	// evm watcher use it; it returns an error wrapping shared.ErrNotFound for an
	// unknown position. It is the primary read: RefVenue has no position
	// enumeration, as positions are keyed by borrower address.
	Position(ctx context.Context, venue shared.VenueID, pos shared.PositionID) (PositionView, error)
	// Positions reads the venue's positions in the asset, ascending by PositionID
	// string (bytewise). A venue that cannot enumerate (RefVenue) returns only the
	// positions the facility has seen a request for; callers needing one position
	// use Position.
	Positions(ctx context.Context, venue shared.VenueID, asset shared.AssetID) ([]PositionView, error)
	// Notify reports a request state change to the venue (D-22).
	Notify(ctx context.Context, venue shared.VenueID, ev RequestStateChanged) error
}
