package main

import (
	"context"
	"math/big"

	httpadapter "github.com/EggsyOnCode/liqfacility/internal/adapters/http"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// feedMetrics keeps the business series of NFR-10 current from the composition
// root: a bus subscriber counts fills, auction volume and reservation expiries
// from the events and then refreshes the queue depth and the available
// capacity gauges of the asset the event concerns. The gauges are also set once
// for every served asset so the first scrape shows them.
func feedMetrics(sys *system, m *httpadapter.Metrics, assets []shared.AssetID) {
	refresh := func(ctx context.Context, a shared.AssetID) { refreshGauges(ctx, sys, m, a) }
	for _, a := range assets {
		refresh(context.Background(), a)
	}
	sys.Bus.Subscribe(func(ctx context.Context, ev events.DomainEvent) error {
		var asset shared.AssetID
		switch e := ev.(type) {
		case events.LiquidationFilled:
			asset = e.Asset
			m.AddFills(asset, len(e.Legs))
		case events.LiquidationAuctioned:
			asset = e.Asset
			m.AddFills(asset, len(e.Legs))
			if vol, ok := sumLegs(e.Legs); ok {
				m.AddAuctionVolume(asset, vol)
			}
		case events.ReservationReleased:
			asset = e.Asset
			if e.Reason == events.ReleaseReasonTTLExpired {
				m.AddReservationExpiries(asset, 1)
			}
		case events.LiquidationQueued:
			asset = e.Asset
		case events.LiquidationEnteredAuction:
			asset = e.Asset
		case events.LiquidationCancelled:
			asset = e.Asset
		case events.LiquidationCured:
			asset = e.Asset
		case events.CapacityReserved:
			asset = e.Asset
		case events.CommitmentPosted:
			asset = e.Asset
		case events.CommitmentActivated:
			asset = e.Asset
		case events.CommitmentCancelled:
			asset = e.Asset
		}
		if asset.IsValid() {
			refresh(ctx, asset)
		}
		return nil
	})
}

func sumLegs(legs []events.FillLeg) (shared.Quantity, bool) {
	total := new(big.Int)
	for _, l := range legs {
		if !l.Quantity.IsValid() {
			return shared.Quantity{}, false
		}
		total.Add(total, l.Quantity.Units())
	}
	q, err := shared.NewQuantity(total)
	return q, err == nil
}

// refreshGauges reads the queue length and the available capacity (the last
// curve tier's cumulative quantity) and sets the gauges; a read error leaves
// the previous value.
func refreshGauges(ctx context.Context, sys *system, m *httpadapter.Metrics, a shared.AssetID) {
	_ = sys.Store.Do(ctx, func(tx ports.Tx) error {
		q, _, err := tx.Queues().Load(ctx, a)
		if err != nil {
			return err
		}
		m.SetQueueDepth(a, q.Len())
		return nil
	})
	cur, err := sys.Facility.Capacity.CapacityCurve(ctx, a, sys.clock.Now())
	if err != nil {
		return
	}
	avail := shared.ZeroQuantity()
	if n := len(cur.Tiers); n > 0 {
		avail = cur.Tiers[n-1].Cumulative
	}
	m.SetAvailableCapacity(a, avail)
}

// configAssets lists the configured asset universe as asset IDs.
func configAssets(cfg config.Config) []shared.AssetID {
	out := make([]shared.AssetID, 0, len(cfg.Assets))
	for _, a := range cfg.Assets {
		if id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address); err == nil {
			out = append(out, id)
		}
	}
	return out
}
