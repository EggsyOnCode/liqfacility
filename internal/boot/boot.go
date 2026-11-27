// Package boot is the shared composition of the in-memory system: config ->
// calendar, asset universe, memstore with membus, simledger wrapped by the
// simulated venue, the facility and its event handler subscribed to the bus
// (NFR-11). cmd/liqfacility and the scenario driver both call Compose; the
// clock and the halt feed are the injection points.
package boot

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
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// System is the wired process: the in-memory adapters and the facility on top.
type System struct {
	// Facility is the application layer.
	Facility *facility.Facility
	// Store is the in-memory persistence and unit of work.
	Store *memstore.Store
	// Bus is the synchronous event bus; the facility's Handle is subscribed to it.
	Bus *membus.Bus
	// Ledger is the simulated settlement layer; nil when Options replaced it.
	Ledger *simledger.Ledger
	// Venue is the simulated venue gateway; nil when Options replaced it.
	Venue *simvenue.Venue
	// Prices is the reference price feed.
	Prices *staticfeed.Feed
	// Config is the facility tunables the system was built with.
	Config facility.Config
	// Errs receives the errors of event handlers, which the bus swallows after
	// commit. It may be replaced after Compose.
	Errs io.Writer
}

// Options are the injection points of Compose.
type Options struct {
	// Halts is the halt feed; nil means nohalts.
	Halts ports.HaltFeed
	// Settlement and Venue replace the simulated settlement layer and venue gateway (milestone M8: the evm adapters on
	// Anvil). Both must be set together; System.Ledger and System.Venue are then nil.
	Settlement ports.Settlement
	Venue      ports.VenueGateway
	// CoverageObserver receives the coverage metrics events of the scheduler (FR-COV-12); nil means none.
	CoverageObserver kit.CoverageObserver
}

// FacilityConfig maps the process configuration onto the application tunables.
// A time zone that cannot be loaded returns an error wrapping shared.ErrInvalidValue.
func FacilityConfig(cfg config.Config) (facility.Config, error) {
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
		TargetBufferBP: cfg.Liquidation.TargetBufferBP, UnderwaterLTVBP: cfg.Liquidation.UnderwaterLTVBP,
		CoverageStressDropBP: cfg.Coverage.StressDropBP, CoveragePublishInterval: cfg.Coverage.PublishInterval,
		CoverageValidUntilMargin: cfg.Coverage.ValidUntilMargin,
		CoverageVenues:           coverageVenues(cfg), LiquidationLTVBPByMarket: liquidationLTVs(cfg),
	}, nil
}

// coverageVenues lists every configured evm venue in ascending ID order: each is asked for every asset's
// positions (FR-COV-01), and the ascending order makes the sum deterministic.
func coverageVenues(cfg config.Config) []shared.VenueID {
	out := make([]shared.VenueID, 0, len(cfg.EVM.Venues))
	for _, v := range cfg.EVM.Venues {
		out = append(out, shared.VenueID(v.ID))
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// liquidationLTVs maps each ref venue with a configured gate to its liquidation threshold, lltv_boost (D-110).
func liquidationLTVs(cfg config.Config) map[string]int {
	var out map[string]int
	for _, v := range cfg.EVM.Venues {
		if v.Kind == config.VenueKindRef && v.LLTVBoost > 0 {
			if out == nil {
				out = map[string]int{}
			}
			out[v.ID] = v.LLTVBoost
		}
	}
	return out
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

// simulated returns the in-memory settlement layer and venue (wrapped together) unless Options replaced them; the
// concrete simulators are nil in that case.
func simulated(clock ports.Clock, opts Options) (*simledger.Ledger, *simvenue.Venue, ports.Settlement, ports.VenueGateway) {
	if opts.Settlement != nil {
		return nil, nil, opts.Settlement, opts.Venue
	}
	ledger, venue := simledger.New(clock), simvenue.New(clock)
	return ledger, venue, venue.WithSettlement(ledger), venue
}

// Compose wires config -> in-memory adapters -> services (NFR-11): the calendar
// from cfg.Market.CalendarFile, the asset universe from cfg.Assets in ascending
// asset order, memstore with membus, simledger wrapped by the simulated venue,
// and the facility's event handler subscribed to the bus.
func Compose(cfg config.Config, clock ports.Clock, opts Options) (*System, error) {
	fcfg, err := FacilityConfig(cfg)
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
	halts := opts.Halts
	if halts == nil {
		halts = nohalts.New()
	}
	if (opts.Settlement == nil) != (opts.Venue == nil) {
		return nil, fmt.Errorf("%w: Options.Settlement and Options.Venue are set together", shared.ErrInvalidValue)
	}
	bus := membus.New()
	store := memstore.New(bus)
	ledger, venue, settlement, gateway := simulated(clock, opts)
	prices := staticfeed.New()
	fac, err := facility.New(facility.Deps{
		UoW: store, Settlement: settlement, Venue: gateway, Prices: prices, Calendar: cal, Halts: halts,
		Assets: assets, Clock: clock, IDs: idgen.New("id"), Sequences: idgen.NewSequenceSource(),
		CoverageObserver: opts.CoverageObserver,
	}, fcfg)
	if err != nil {
		return nil, err
	}
	s := &System{Facility: fac, Store: store, Bus: bus, Ledger: ledger, Venue: venue, Prices: prices, Config: fcfg, Errs: io.Discard}
	bus.Subscribe(func(ctx context.Context, ev events.DomainEvent) error {
		err := fac.Handle(ctx, ev)
		if err != nil {
			_, _ = fmt.Fprintf(s.Errs, "liqfacility: %v\n", err)
		}
		return err
	})
	return s, nil
}
