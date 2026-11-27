package simledger_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simledger"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

// TestD22_Contract_SimledgerPassesTheSharedSettlementSuite runs the shared Settlement port suite (SRS 9.2) against simledger.
func TestD22_Contract_SimledgerPassesTheSharedSettlementSuite(t *testing.T) {
	porttest.RunSettlementSuite(t, func(t *testing.T) porttest.SettlementHarness {
		clk := fakeclock.New(time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC))
		l := simledger.New(clk)
		return porttest.SettlementHarness{
			Settlement: l,
			SetOracle:  l.SetOraclePrice,
			OpenPosition: func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, c shared.Quantity, d shared.Money) {
				t.Helper()
				if err := l.OpenPosition(venue, pos, a, c, d); err != nil {
					t.Fatal(err)
				}
			},
			Now:           clk.Now,
			CollateralOf:  l.CollateralOf,
			VenueReceived: l.VenueReceived,
			PositionOf: func(venue shared.VenueID, pos shared.PositionID) (shared.Quantity, shared.Money, bool) {
				st, ok := l.Position(venue, pos)
				return st.Collateral, st.Debt, ok
			},
		}
	})
}
