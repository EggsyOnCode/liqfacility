package evmtest

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// FundingSettlement decorates the evm Settlement for tests: after a provider registers, its signing key's address gets
// gas money and USDC (MockUSDC mints freely), which the scenario's deposits then move into escrow.
type FundingSettlement struct {
	*evm.Settlement
	F *Facility
	T testing.TB
	// Addresses records the on-chain address of every provider registered through the decorator.
	Addresses map[shared.ProviderID]common.Address
}

// RegisterProvider registers on the inner settlement, then funds the provider's key.
func (s *FundingSettlement) RegisterProvider(ctx context.Context, p shared.ProviderID, settlementAddress string) error {
	if err := s.Settlement.RegisterProvider(ctx, p, settlementAddress); err != nil {
		return err
	}
	addr, ok := s.Settlement.ProviderAddress(p)
	if !ok {
		return fmt.Errorf("evmtest: registered provider %s has no address", p)
	}
	if _, seen := s.Addresses[p]; !seen {
		s.F.FundProvider(s.T, addr)
		s.Addresses[p] = addr
	}
	return nil
}

// ScenarioRun is a scenario backend on Anvil together with the handles the assertions need.
type ScenarioRun struct {
	Facility  *Facility
	Settle    *FundingSettlement
	Gateway   *evm.VenueGateway
	Positions []scenario.Position
}

// NewScenarioBackend returns the Options.NewBackend of a scenario run on a fresh Anvil, and the ScenarioRun that is
// filled once Run has called it. Anvil's genesis is an hour before the scenario's start; the adapters' BeforeSend hook
// moves block time to the scenario clock. One market is deployed per (venue, asset) of the scenario's positions, with the
// positions' LLTV (which must agree within a market). Oracle prices are only sent when they change.
func NewScenarioBackend(t testing.TB, sc *scenario.Scenario) (func(clock ports.Clock) (*scenario.Backend, error), *ScenarioRun) {
	t.Helper()
	run := &ScenarioRun{Positions: sc.Positions}
	assets := map[string]shared.AssetID{}
	for _, a := range sc.Assets {
		id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
		if err != nil {
			t.Fatal(err)
		}
		assets[a.Symbol] = id
	}
	type key struct{ venue, asset string }
	lltv := map[key]int64{}
	for _, p := range sc.Positions {
		k := key{p.Venue, p.Asset}
		if old, ok := lltv[k]; ok && old != p.LLTVBP {
			t.Fatalf("scenario %s: positions of %v disagree on the LLTV (%d vs %d)", sc.Name, k, old, p.LLTVBP)
		}
		lltv[k] = p.LLTVBP
	}
	keys := make([]key, 0, len(lltv))
	for k := range lltv {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].venue != keys[j].venue {
			return keys[i].venue < keys[j].venue
		}
		return keys[i].asset < keys[j].asset
	})
	return func(clock ports.Clock) (*scenario.Backend, error) {
		c := StartAnvil(t, sc.Start.Add(-time.Hour))
		var spec Spec
		for _, k := range keys {
			spec.Markets = append(spec.Markets, MarketSpec{Venue: shared.VenueID(k.venue), Asset: assets[k.asset], LLTVBP: lltv[k]})
		}
		f := Deploy(t, c, spec)
		cfg := f.EVMConfig(clock, c.FollowClock(clock.Now))
		settle, err := evm.NewSettlement(cfg)
		if err != nil {
			return nil, err
		}
		gw, err := evm.NewVenueGateway(cfg)
		if err != nil {
			return nil, err
		}
		run.Facility = f
		run.Settle = &FundingSettlement{Settlement: settle, F: f, T: t, Addresses: map[shared.ProviderID]common.Address{}}
		run.Gateway = gw
		last := map[shared.AssetID]shared.Price{}
		return &scenario.Backend{
			Settlement: run.Settle,
			Venue:      gw,
			OpenPosition: func(venue shared.VenueID, pos shared.PositionID, asset shared.AssetID, collateral shared.Quantity, debt shared.Money, _ shared.BasisPoints) error {
				f.OpenPosition(t, venue, pos, asset, collateral, debt)
				return gw.TrackPosition(venue, pos)
			},
			SetOraclePrice: func(asset shared.AssetID, p shared.Price) error {
				if old, ok := last[asset]; ok && old.Equal(p) {
					return nil
				}
				last[asset] = p
				f.SetOraclePrice(t, asset, p)
				return nil
			},
		}, nil
	}, run
}
