package evm

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Notification is one Notify call as recorded by the gateway.
type Notification struct {
	Venue  shared.VenueID
	Change ports.RequestStateChanged
}

// VenueGateway is the evm ports.VenueGateway: PhaseOracle publication, RefVenue queue marks and position reads.
type VenueGateway struct{}

var _ ports.VenueGateway = (*VenueGateway)(nil)

// NewVenueGateway builds the gateway over cfg's PhaseOracle, assets and markets.
func NewVenueGateway(cfg Config) (*VenueGateway, error) { panic("unimplemented") }

// TrackPosition teaches the gateway a position ID that is not in the 0x+40-hex address form, so Positions can list it
// (its borrower address is a hash and cannot be turned back into the ID). Address-form IDs are discovered from chain
// events and need no tracking.
func (g *VenueGateway) TrackPosition(venue shared.VenueID, pos shared.PositionID) error {
	panic("unimplemented")
}

// Notifications returns a copy of every Notify call in order.
func (g *VenueGateway) Notifications() []Notification { panic("unimplemented") }

// PublishPhase implements ports.VenueGateway: PhaseOracle.setPhase for the asset's token. The port's validUntil is
// exclusive (the phase reads Open from validUntil on) while the contracts compare inclusively, so the adapter publishes
// validUntil minus one second (PROVISIONAL D-L13-02).
func (g *VenueGateway) PublishPhase(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error {
	panic("unimplemented")
}

// MarkQueued implements ports.VenueGateway: RefVenue.markQueued, with the same one-second shift as PublishPhase.
func (g *VenueGateway) MarkQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID, validUntil time.Time) error {
	panic("unimplemented")
}

// ClearQueued implements ports.VenueGateway: RefVenue.clearQueued; clearing an unmarked position is a no-op.
func (g *VenueGateway) ClearQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error {
	panic("unimplemented")
}

// Position implements ports.VenueGateway.
func (g *VenueGateway) Position(ctx context.Context, venue shared.VenueID, pos shared.PositionID) (ports.PositionView, error) {
	panic("unimplemented")
}

// Positions implements ports.VenueGateway: ascending by position ID bytewise, filtered by venue and asset.
func (g *VenueGateway) Positions(ctx context.Context, venue shared.VenueID, asset shared.AssetID) ([]ports.PositionView, error) {
	panic("unimplemented")
}

// Notify implements ports.VenueGateway: it validates and records the change (no contract call).
func (g *VenueGateway) Notify(ctx context.Context, venue shared.VenueID, ev ports.RequestStateChanged) error {
	panic("unimplemented")
}
