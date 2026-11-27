package main

import (
	"context"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/calendar/filecalendar"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/halts/nohalts"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/idgen"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/membus"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/memstore"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/pricefeed/staticfeed"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simledger"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simvenue"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// system is the wired process: the in-memory adapters and the facility on top.
type system struct {
	// Facility is the application layer.
	Facility *facility.Facility
	// Store is the in-memory persistence and unit of work.
	Store *memstore.Store
	// Bus is the synchronous event bus; the facility's Handle is subscribed to it.
	Bus *membus.Bus
	// Ledger is the simulated settlement layer.
	Ledger *simledger.Ledger
	// Venue is the simulated venue gateway.
	Venue *simvenue.Venue
	// Prices is the reference price feed.
	Prices *staticfeed.Feed

	clock ports.Clock
	// errs receives the errors of event handlers, which the bus swallows after commit.
	errs io.Writer
}

// facilityConfig maps the process configuration onto the application tunables.
// A time zone that cannot be loaded returns an error wrapping shared.ErrInvalidValue.
func facilityConfig(cfg config.Config) (facility.Config, error) {
	loc, err := time.LoadLocation(cfg.Market.Timezone)
	if err != nil {
		return facility.Config{}, fmt.Errorf("%w: market time zone %q: %v", shared.ErrInvalidValue, cfg.Market.Timezone, err)
	}
	return facility.Config{
		Location: loc, ReservationTTL: cfg.Capacity.ReservationTTL, MaxWindow: cfg.Capacity.MaxWindow, LeadTime: cfg.Capacity.LeadTime,
		StressMarginBP: cfg.Capacity.StressMarginBP, StressMarginBPByAsset: cfg.Capacity.StressMarginBPByAsset,
		StalenessLimit: cfg.Pricing.StalenessLimit, EligibilitySlot: cfg.Liquidation.EligibilitySlot,
		ShortfallTiebreak: cfg.Auction.ShortfallTiebreak, DefaultDiscountCapBP: cfg.Liquidation.DefaultDiscountCapBP,
		DiscountCapBPByMarket: cfg.Liquidation.DiscountCapBPByMarket, AuctionDuration: cfg.Auction.Duration,
		IndicativeInterval: cfg.Auction.IndicativeInterval, SettlementMaxRetries: cfg.Settlement.MaxRetries,
		SettlementRetryBackoff: cfg.Settlement.RetryBackoff, PhaseValidUntilMargin: cfg.PhaseOracle.ValidUntilMargin,
		MaxConflictRetries: cfg.Concurrency.MaxConflictRetries, ReconciliationInterval: cfg.Scheduler.ReconciliationInterval,
	}, nil
}

// universe is the configured asset list as ports.AssetUniverse.
type universe []shared.AssetID

// Assets returns the served assets in ascending order (D-66c).
func (u universe) Assets(context.Context) ([]shared.AssetID, error) {
	out := append([]shared.AssetID(nil), u...)
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

func assetUniverse(cfg config.Config) (universe, error) {
	out := make(universe, 0, len(cfg.Assets))
	for _, a := range cfg.Assets {
		id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// compose wires config -> in-memory adapters -> services (NFR-11): the calendar
// from cfg.Market.CalendarFile, the asset universe from cfg.Assets in ascending
// asset order, memstore with membus, simledger wrapped by the simulated venue,
// and the facility's event handler subscribed to the bus.
func compose(cfg config.Config, clock ports.Clock) (*system, error) {
	fcfg, err := facilityConfig(cfg)
	if err != nil {
		return nil, err
	}
	cal, err := filecalendar.Load(cfg.Market.CalendarFile, fcfg.Location)
	if err != nil {
		return nil, err
	}
	assets, err := assetUniverse(cfg)
	if err != nil {
		return nil, err
	}
	bus := membus.New()
	store := memstore.New(bus)
	ledger := simledger.New(clock)
	venue := simvenue.New(clock)
	prices := staticfeed.New()
	fac, err := facility.New(facility.Deps{
		UoW: store, Settlement: venue.WithSettlement(ledger), Venue: venue, Prices: prices, Calendar: cal, Halts: nohalts.New(),
		Assets: assets, Clock: clock, IDs: idgen.New("id"), Sequences: idgen.NewSequenceSource(),
	}, fcfg)
	if err != nil {
		return nil, err
	}
	s := &system{Facility: fac, Store: store, Bus: bus, Ledger: ledger, Venue: venue, Prices: prices, clock: clock, errs: io.Discard}
	bus.Subscribe(func(ctx context.Context, ev events.DomainEvent) error {
		err := fac.Handle(ctx, ev)
		if err != nil {
			_, _ = fmt.Fprintf(s.errs, "liqfacility: %v\n", err)
		}
		return err
	})
	return s, nil
}

// runTicker calls Scheduler.Tick with the clock's now every interval until ctx
// is cancelled and then returns nil; a Tick error is returned at once.
func (s *system) runTicker(ctx context.Context, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if err := s.Facility.Scheduler.Tick(ctx, s.clock.Now()); err != nil {
				return err
			}
		}
	}
}
