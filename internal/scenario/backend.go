package scenario

import (
	"context"
	"errors"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Backend replaces the simulated settlement layer and venue gateway of the in-memory system with other adapters, for
// instance the evm adapters on Anvil (milestone M8 exit, D-22). With a Backend, Run wires the facility exactly as without
// one except that Settlement and Venue are the Backend's instead of simledger wrapped by simvenue; the driver then
//
//   - opens the scenario's positions with Backend.OpenPosition instead of Venue.OpenPosition and Ledger.OpenPosition,
//   - publishes every observed reference price with Backend.SetOraclePrice instead of Ledger.SetOraclePrice,
//
// and reads the providers' final balances through Backend.Settlement. Everything else (clock, halts, feed, HTTP driver,
// report) is unchanged, so a scenario run with a Backend must produce the report of the in-memory run.
type Backend struct {
	// Settlement and Venue are the ports the facility is wired with.
	Settlement ports.Settlement
	Venue      ports.VenueGateway
	// OpenPosition creates a borrower position on the venue before the first instant.
	OpenPosition func(venue shared.VenueID, pos shared.PositionID, asset shared.AssetID, collateral shared.Quantity, debt shared.Money, lltv shared.BasisPoints) error
	// SetOraclePrice moves the settlement layer's oracle price of the asset.
	SetOraclePrice func(asset shared.AssetID, p shared.Price) error
}

// phaseTolerantVenue is the Backend's gateway as the scenario facility sees it. A scenario may list an asset that has no
// position (and so no market and no token) on the backend; the in-memory venue accepts any phase, so the facility
// publishes one for every listed asset. A backend that cannot place the asset answers shared.ErrNotFound; there is no
// market to protect, so the driver drops that answer and the run stays comparable with the in-memory one
// (PROVISIONAL D-L13-05).
type phaseTolerantVenue struct {
	ports.VenueGateway
}

// PublishPhase forwards to the backend and ignores shared.ErrNotFound.
func (v phaseTolerantVenue) PublishPhase(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error {
	if err := v.VenueGateway.PublishPhase(ctx, asset, phase, validUntil); err != nil && !errors.Is(err, shared.ErrNotFound) {
		return err
	}
	return nil
}
