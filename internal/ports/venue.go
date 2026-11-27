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
	// PositionID identifies the position at the venue.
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
	// set only when To is Filled or Auctioned, zero otherwise.
	Shortfall shared.Money
	// At is the UTC instant of the change.
	At time.Time
}

// VenueGateway is the anti-corruption layer between the facility and a lending
// venue's contracts (D-22). It owns phase publication, queue marking, position
// reads and notification; money and token movement belong to Settlement.
type VenueGateway interface {
	// PublishPhase publishes an asset's market phase to the venue's PhaseOracle
	// with the instant it expires; after validUntil the oracle reads as Open so a
	// dead facility cannot freeze liquidations (D-25, FR-VEN-02).
	PublishPhase(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error
	// MarkQueued marks a position queued at the venue, blocking withdrawCollateral
	// and borrow for it. The mark lapses at validUntil so a dead facility cannot
	// trap borrowers (D-25, FR-VEN-03). Calling it again extends the mark.
	MarkQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID, validUntil time.Time) error
	// ClearQueued removes a position's queue mark before it lapses, because the
	// request was filled, cured, cancelled or returned to the venue (FR-VEN-05).
	ClearQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error
	// Position reads one position (D-58). The fill-time health check (D-27) and the
	// evm watcher use it; it returns an error wrapping shared.ErrNotFound for an
	// unknown position. It is the primary read: RefVenue has no position
	// enumeration, as positions are keyed by borrower address.
	Position(ctx context.Context, venue shared.VenueID, pos shared.PositionID) (PositionView, error)
	// Positions reads the venue's positions in the asset. A venue that cannot
	// enumerate (RefVenue) returns only the positions the facility has seen a
	// request for; callers needing one position use Position.
	Positions(ctx context.Context, venue shared.VenueID, asset shared.AssetID) ([]PositionView, error)
	// Notify reports a request state change to the venue (D-22).
	Notify(ctx context.Context, venue shared.VenueID, ev RequestStateChanged) error
}
