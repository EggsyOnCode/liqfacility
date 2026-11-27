package evm_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports/porttest"
)

// TestD22_Contract_EvmPassesTheSharedSettlementSuite runs the shared Settlement port suite (SRS 9.2) against the evm
// Settlement on a fresh Anvil per subtest: provider registration, deposit, withdraw, idempotent lock and unlock, Execute
// with conservation, fill-ID idempotency, the floor and bad debt (D-22, D-23, D-28, D-50, D-53, D-55, D-57, D-62, D-64).
func TestD22_Contract_EvmPassesTheSharedSettlementSuite(t *testing.T) {
	defer unimpl(t)
	porttest.RunSettlementSuite(t, func(t *testing.T) porttest.SettlementHarness {
		r := newRig(t, false)
		tsla := r.assets["TSLAx"]
		return porttest.SettlementHarness{
			Settlement: r.settle,
			SetOracle:  func(a shared.AssetID, p shared.Price) { r.f.SetOraclePrice(t, a, p) },
			OpenPosition: func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, c shared.Quantity, d shared.Money) {
				t.Helper()
				r.open(t, venue, pos, a, c.String(), d.String())
			},
			Now: r.clk.Now,
			CollateralOf: func(p shared.ProviderID, a shared.AssetID) shared.Quantity {
				addr, ok := r.settle.ProviderAddress(p)
				if !ok {
					return shared.ZeroQuantity()
				}
				q, err := quantityOf(r.f.StockOf(t, a, addr))
				noErr(t, err)
				return q
			},
			VenueReceived: func(venue shared.VenueID) shared.Money {
				m, err := moneyOf(r.f.VenueReceived(t, venue))
				noErr(t, err)
				return m
			},
			PositionOf: func(venue shared.VenueID, pos shared.PositionID) (shared.Quantity, shared.Money, bool) {
				return r.f.PositionState(t, venue, tsla, pos)
			},
		}
	})
}

// TestD22_Contract_EvmPassesTheSharedVenueGatewaySuite runs the shared VenueGateway port suite against the evm gateway:
// phase publication with validUntil expiry, queue marks that lapse, position reads and the notification record (D-22,
// D-25, D-47, D-65, D-66c, FR-VEN-02, FR-VEN-03, FR-VEN-05).
func TestD22_Contract_EvmPassesTheSharedVenueGatewaySuite(t *testing.T) {
	defer unimpl(t)
	porttest.RunVenueGatewaySuite(t, func(t *testing.T) porttest.VenueHarness {
		r := newRig(t, true)
		return porttest.VenueHarness{
			Gateway: r.gw,
			OpenPosition: func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, c shared.Quantity, d shared.Money, l shared.BasisPoints) {
				t.Helper()
				if l.Value() != lltv {
					t.Fatalf("the harness markets have LLTV %d bp, the suite asked for %d", lltv, l.Value())
				}
				r.open(t, venue, pos, a, c.String(), d.String())
			},
			SetNow: func(at time.Time) {
				r.clk.Set(at)
				r.chain.SetTime(t, at)
			},
			OraclePhase: func(a shared.AssetID) shared.MarketPhase {
				return phaseOnChain(t, r, a)
			},
			Notifications: func() []porttest.Notified {
				var out []porttest.Notified
				for _, n := range r.gw.Notifications() {
					out = append(out, porttest.Notified{Venue: n.Venue, Change: n.Change})
				}
				return out
			},
		}
	})
}
