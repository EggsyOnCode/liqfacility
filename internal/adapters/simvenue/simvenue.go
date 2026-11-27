// Package simvenue is the in-memory VenueGateway: positions, the PhaseOracle, queue marks and the notification log (D-22, D-25, D-47, D-65).
package simvenue

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// PhasePublication is one PublishPhase call as recorded by the venue.
type PhasePublication struct {
	Asset      shared.AssetID
	Phase      shared.MarketPhase
	ValidUntil time.Time
	// At is the clock's Now when the phase was published.
	At time.Time
}

// Notification is one Notify call as recorded by the venue.
type Notification struct {
	Venue  shared.VenueID
	Change ports.RequestStateChanged
}

// Venue is a ports.VenueGateway over in-memory positions, driven by an injected
// clock for mark and phase expiry (D-L8-06). Safe for concurrent use.
type Venue struct{}

var _ ports.VenueGateway = (*Venue)(nil)

// New returns an empty Venue.
func New(clock ports.Clock) *Venue { panic("unimplemented: simvenue.New") }

// OpenPosition registers a borrower position. Invalid arguments wrap
// shared.ErrInvalidValue, an existing (venue, position) wraps shared.ErrConflict.
func (v *Venue) OpenPosition(venue shared.VenueID, pos shared.PositionID, asset shared.AssetID, collateral shared.Quantity, debt shared.Money, lltv shared.BasisPoints) error {
	panic("unimplemented: simvenue.OpenPosition")
}

// OraclePhase is the phase the PhaseOracle reads at the clock's Now: the last
// published phase while Now is before its validUntil, Open after expiry (D-25)
// and for an asset that was never published.
func (v *Venue) OraclePhase(asset shared.AssetID) shared.MarketPhase {
	panic("unimplemented: simvenue.OraclePhase")
}

// Publications returns every PublishPhase call in order (a copy).
func (v *Venue) Publications() []PhasePublication { panic("unimplemented: simvenue.Publications") }

// Notifications returns every Notify call in order (a copy).
func (v *Venue) Notifications() []Notification { panic("unimplemented: simvenue.Notifications") }

// BadDebt is the cumulative debt written off on the position by settled fills.
func (v *Venue) BadDebt(venue shared.VenueID, pos shared.PositionID) shared.Money {
	panic("unimplemented: simvenue.BadDebt")
}

// WithSettlement returns a ports.Settlement that forwards every call to inner and,
// after a successful Execute that was not AlreadySettled, moves the venue's own
// position consistently with the fill (I7, D-L8-06). Positions unknown to the
// venue are untouched.
func (v *Venue) WithSettlement(inner ports.Settlement) ports.Settlement {
	panic("unimplemented: simvenue.WithSettlement")
}

// PublishPhase implements ports.VenueGateway.
func (v *Venue) PublishPhase(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error {
	panic("unimplemented: simvenue.PublishPhase")
}

// MarkQueued implements ports.VenueGateway.
func (v *Venue) MarkQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID, validUntil time.Time) error {
	panic("unimplemented: simvenue.MarkQueued")
}

// ClearQueued implements ports.VenueGateway.
func (v *Venue) ClearQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error {
	panic("unimplemented: simvenue.ClearQueued")
}

// Position implements ports.VenueGateway.
func (v *Venue) Position(ctx context.Context, venue shared.VenueID, pos shared.PositionID) (ports.PositionView, error) {
	panic("unimplemented: simvenue.Position")
}

// Positions implements ports.VenueGateway.
func (v *Venue) Positions(ctx context.Context, venue shared.VenueID, asset shared.AssetID) ([]ports.PositionView, error) {
	panic("unimplemented: simvenue.Positions")
}

// Notify implements ports.VenueGateway.
func (v *Venue) Notify(ctx context.Context, venue shared.VenueID, ev ports.RequestStateChanged) error {
	panic("unimplemented: simvenue.Notify")
}
