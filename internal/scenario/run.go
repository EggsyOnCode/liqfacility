package scenario

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/halts/replayhalts"
	"github.com/EggsyOnCode/liqfacility/internal/boot"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Run boots the system, drives the scenario over HTTP as described in the
// package comment and returns its report. It returns an error when setup fails,
// when a transport error or an unexpected 5xx occurs, or when Scheduler.Tick fails.
func Run(ctx context.Context, sc *Scenario, opts Options) (*Report, error) {
	d, err := newDriver(sc, opts)
	if err != nil {
		return nil, err
	}
	defer d.g.close()
	if err := d.setup(); err != nil {
		return nil, err
	}
	if err := d.loop(ctx); err != nil {
		return nil, err
	}
	return d.report()
}

// driver holds one run.
type driver struct {
	sc    *Scenario
	clock *fakeclock.Clock
	sys   *boot.System
	// backend replaces the in-memory settlement layer and venue when set (Options.NewBackend).
	backend *Backend
	g       *gateway
	x       *actor
	feeds   []*feed
	assets  map[string]shared.AssetID

	queue    map[string]*queueTrack
	samples  []QueueSample
	polled   int
	pollSize map[string]int
}

type queueTrack struct {
	last int
	peak int
}

func newDriver(sc *Scenario, opts Options) (*driver, error) {
	cfg := config.Default()
	cfg.Market.CalendarFile = filepath.Join(opts.Root, sc.Calendar)
	// Recorded runs keep coverage publication off: the benchmark computes coverage itself (FR-BL-13). Each market's
	// discount cap is set below 1 - (LLTV - buffer) so restore sizing never rejects a submission (D-106).
	cfg.Coverage.PublishInterval = 0
	cfg.Liquidation.DiscountCapBPByMarket = marketCaps(cfg, sc.Positions)
	d := &driver{sc: sc, clock: fakeclock.New(sc.Start), assets: map[string]shared.AssetID{}, queue: map[string]*queueTrack{}}
	for _, a := range sc.Assets {
		cfg.Assets = append(cfg.Assets, config.AssetConfig{Symbol: a.Symbol, Chain: a.Chain, Address: a.Address})
		id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
		if err != nil {
			return nil, err
		}
		d.assets[a.Symbol] = id
		d.queue[a.Symbol] = &queueTrack{}
	}
	halts, err := haltFeed(sc)
	if err != nil {
		return nil, err
	}
	bopts := boot.Options{Halts: halts}
	if opts.NewBackend != nil {
		if d.backend, err = opts.NewBackend(d.clock); err != nil {
			return nil, err
		}
		bopts.Settlement, bopts.Venue = d.backend.Settlement, phaseTolerantVenue{d.backend.Venue}
	}
	if d.sys, err = boot.Compose(cfg, d.clock, bopts); err != nil {
		return nil, err
	}
	if d.g, err = newGateway(d.sys, d.clock.Now, sc); err != nil {
		return nil, err
	}
	d.x = newActor(d.g, sc)
	if d.feeds, err = buildFeeds(sc); err != nil {
		d.g.close()
		return nil, err
	}
	return d, nil
}

// haltFeed builds the replayhalts feed from the scenario's halts.
func haltFeed(sc *Scenario) (ports.HaltFeed, error) {
	var b strings.Builder
	b.WriteString("symbol,chain,address,start,resumption\n")
	for _, h := range sc.Halts {
		a := sc.asset(h.Asset)
		res := ""
		if !h.Resumption.IsZero() {
			res = h.Resumption.Format(time.RFC3339)
		}
		fmt.Fprintf(&b, "%s,%s,%s,%s,%s\n", a["symbol"], a["chain"], a["address"], h.Start.Format(time.RFC3339), res)
	}
	return replayhalts.Parse(strings.NewReader(b.String()))
}

// setup opens the positions, then registers and funds the providers in file order.
func (d *driver) setup() error {
	for _, p := range d.sc.Positions {
		if err := d.openPosition(p); err != nil {
			return err
		}
	}
	for _, p := range d.sc.Providers {
		if err := d.g.register(p); err != nil {
			return err
		}
		if err := d.g.fund(p); err != nil {
			return err
		}
	}
	return nil
}

func (d *driver) openPosition(p Position) error {
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return fmt.Errorf("scenario: position %s collateral: %w", p.ID, err)
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return fmt.Errorf("scenario: position %s debt: %w", p.ID, err)
	}
	lltv, err := shared.NewBasisPoints(p.LLTVBP)
	if err != nil {
		return err
	}
	v, id, asset := shared.VenueID(p.Venue), shared.PositionID(p.ID), d.assets[p.Asset]
	if d.backend != nil {
		return d.backend.OpenPosition(v, id, asset, coll, debt, lltv)
	}
	if err := d.sys.Venue.OpenPosition(v, id, asset, coll, debt, lltv); err != nil {
		return err
	}
	return d.sys.Ledger.OpenPosition(v, id, asset, coll, debt)
}

// loop runs the instants Start + k*Tick up to End.
func (d *driver) loop(ctx context.Context) error {
	if err := d.sample(d.sc.Start, true); err != nil {
		return err
	}
	next := 0
	for t := d.sc.Start; !t.After(d.sc.End); t = t.Add(d.sc.Tick) {
		d.clock.Set(t)
		if err := d.refreshFeeds(t); err != nil {
			return err
		}
		for next < len(d.sc.Actions) && d.sc.Actions[next].At.Equal(t) {
			if err := d.x.run(d.sc.Actions[next]); err != nil {
				return err
			}
			next++
		}
		if err := d.sys.Facility.Scheduler.Tick(ctx, t); err != nil {
			return fmt.Errorf("scenario: Tick(%s): %w", t.Format(time.RFC3339), err)
		}
		if err := d.sample(t, false); err != nil {
			return err
		}
	}
	return nil
}

// sample records the queue size of every asset; it polls the API only when the
// event log changed since the last poll (states only change through events).
func (d *driver) sample(t time.Time, first bool) error {
	n := len(d.sys.Store.Events())
	if first || n != d.polled {
		sizes, err := d.queueSizes()
		if err != nil {
			return err
		}
		d.pollSize, d.polled = sizes, n
	}
	for _, a := range d.sc.Assets {
		q, size := d.queue[a.Symbol], d.pollSize[a.Symbol]
		if first || size != q.last {
			d.appendSample(QueueSample{At: t, Asset: a.Symbol, Size: size})
		}
		q.last = size
		q.peak = max(q.peak, size)
	}
	return nil
}

func (d *driver) appendSample(s QueueSample) { d.samples = append(d.samples, s) }

// marketCaps gives every venue of the scenario's positions a discount cap that leaves room for the restore
// target (D-106): the configured default, lowered to just below 10000 - (LLTV - buffer) where needed.
func marketCaps(cfg config.Config, positions []Position) map[string]int {
	caps := map[string]int{}
	for _, p := range positions {
		limit := cfg.Liquidation.DefaultDiscountCapBP
		if room := 10000 - (int(p.LLTVBP) - cfg.Liquidation.TargetBufferBP) - 1; p.LLTVBP > 0 && room < limit {
			limit = room
		}
		if cur, ok := caps[p.Venue]; !ok || limit < cur {
			caps[p.Venue] = limit
		}
	}
	return caps
}
