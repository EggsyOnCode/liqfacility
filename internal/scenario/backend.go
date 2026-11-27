package scenario

import (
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
