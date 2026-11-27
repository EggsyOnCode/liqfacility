package runner

import (
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/halts/replayhalts"
	"github.com/EggsyOnCode/liqfacility/internal/boot"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// driver holds one in-process run.
type driver struct {
	sc     *scenario.Scenario
	opts   Options
	clock  *fakeclock.Clock
	sys    *boot.System
	feeds  []*refFeed
	assets map[string]shared.AssetID

	providers map[string]shared.ProviderID
	acts      actionLog
	tally     *tally

	queue     map[string]int
	peak      map[string]int
	startRefs map[string]shared.Price
	polled    int
}

func newDriver(sc *scenario.Scenario, opts Options) (*driver, error) {
	cfg := config.Default()
	cfg.Market.CalendarFile = filepath.Join(opts.Root, sc.Calendar)
	// Recorded runs keep coverage publication off: the benchmark computes coverage itself (FR-BL-13). Each market's
	// discount cap is set below 1 - (LLTV - buffer) so restore sizing never rejects a submission (D-106).
	cfg.Coverage.PublishInterval = 0
	cfg.Liquidation.DiscountCapBPByMarket = marketCaps(cfg, sc.Positions)
	d := &driver{
		sc: sc, opts: opts, clock: fakeclock.New(sc.Start), assets: map[string]shared.AssetID{},
		providers: map[string]shared.ProviderID{}, acts: newActionLog(), tally: newTally(),
		queue: map[string]int{}, peak: map[string]int{}, startRefs: map[string]shared.Price{}, polled: -1,
	}
	for _, a := range sc.Assets {
		cfg.Assets = append(cfg.Assets, config.AssetConfig{Symbol: a.Symbol, Chain: a.Chain, Address: a.Address})
		id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
		if err != nil {
			return nil, err
		}
		d.assets[a.Symbol] = id
		d.peak[a.Symbol] = 0
	}
	halts, err := haltFeed(sc)
	if err != nil {
		return nil, err
	}
	if d.sys, err = boot.Compose(cfg, d.clock, boot.Options{Halts: halts}); err != nil {
		return nil, err
	}
	if d.feeds, err = buildFeeds(sc); err != nil {
		return nil, err
	}
	return d, nil
}

// haltFeed builds the replayhalts feed from the scenario's halts.
func haltFeed(sc *scenario.Scenario) (ports.HaltFeed, error) {
	var b strings.Builder
	b.WriteString("symbol,chain,address,start,resumption\n")
	for _, h := range sc.Halts {
		a, ok := assetOf(sc, h.Asset)
		if !ok {
			return nil, fmt.Errorf("%w: halt of undeclared asset %q", shared.ErrInvalidValue, h.Asset)
		}
		res := ""
		if !h.Resumption.IsZero() {
			res = h.Resumption.Format(time.RFC3339)
		}
		fmt.Fprintf(&b, "%s,%s,%s,%s,%s\n", a.Symbol, a.Chain, a.Address, h.Start.Format(time.RFC3339), res)
	}
	return replayhalts.Parse(strings.NewReader(b.String()))
}

func assetOf(sc *scenario.Scenario, symbol string) (scenario.Asset, bool) {
	for _, a := range sc.Assets {
		if a.Symbol == symbol {
			return a, true
		}
	}
	return scenario.Asset{}, false
}

// setup opens the positions, then registers and funds the providers in file order.
func (d *driver) setup(ctx context.Context) error {
	for _, p := range d.sc.Positions {
		if err := d.openPosition(p); err != nil {
			return err
		}
	}
	for _, p := range d.sc.Providers {
		if err := d.registerProvider(ctx, p); err != nil {
			return err
		}
	}
	for _, f := range d.feeds {
		if pt, ok := f.current(d.sc.Start); ok {
			d.startRefs[f.symbol] = pt.price
		}
	}
	return nil
}

func (d *driver) openPosition(p scenario.Position) error {
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return fmt.Errorf("backtest: position %s collateral: %w", p.ID, err)
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return fmt.Errorf("backtest: position %s debt: %w", p.ID, err)
	}
	lltv, err := shared.NewBasisPoints(p.LLTVBP)
	if err != nil {
		return err
	}
	v, id, asset := shared.VenueID(p.Venue), shared.PositionID(p.ID), d.assets[p.Asset]
	if err := d.sys.Venue.OpenPosition(v, id, asset, coll, debt, lltv); err != nil {
		return err
	}
	return d.sys.Ledger.OpenPosition(v, id, asset, coll, debt)
}

// loop runs the instants Start + k*Tick up to End.
func (d *driver) loop(ctx context.Context) error {
	next := 0
	for t := d.sc.Start; !t.After(d.sc.End); t = t.Add(d.sc.Tick) {
		if err := ctx.Err(); err != nil {
			return err
		}
		d.clock.Set(t)
		if d.opts.OnTick != nil {
			d.opts.OnTick(t)
		}
		if err := d.refreshFeeds(t); err != nil {
			return err
		}
		for next < len(d.sc.Actions) && d.sc.Actions[next].At.Equal(t) {
			if err := d.act(ctx, d.sc.Actions[next]); err != nil {
				return err
			}
			next++
		}
		if err := d.sys.Facility.Scheduler.Tick(ctx, t); err != nil {
			return fmt.Errorf("backtest: Tick(%s): %w", t.Format(time.RFC3339), err)
		}
		if err := d.observe(ctx); err != nil {
			return err
		}
		d.tally.ticks++
	}
	return nil
}

// refreshFeeds observes the current price of every asset at t on the feed and
// on the ledger's oracle, unless the asset's feed is stale at t.
func (d *driver) refreshFeeds(t time.Time) error {
	for _, f := range d.feeds {
		p, ok := f.current(t)
		if !ok || f.isStale(t) {
			continue
		}
		obs := ports.PriceObservation{Price: p.price, ObservedAt: t, Source: "scenario"}
		if err := d.sys.Prices.Set(f.asset, obs); err != nil {
			return err
		}
		d.sys.Ledger.SetOraclePrice(f.asset, p.price)
		d.tally.refs[f.symbol] = p.price
	}
	return nil
}

// observe folds the events committed since the last tick into the tally and
// samples the queue sizes; states only change through events, so the queue is
// read only when the event log grew.
func (d *driver) observe(ctx context.Context) error {
	evs := d.sys.Store.Events()
	if len(evs) == d.polled {
		return nil
	}
	if err := d.tally.absorb(evs[max(d.polled, 0):]); err != nil {
		return err
	}
	d.polled = len(evs)
	sizes := map[string]int{}
	for _, p := range d.sc.Positions {
		views, err := d.sys.Facility.Liquidation.FindByPosition(ctx, shared.VenueID(p.Venue), shared.PositionID(p.ID))
		if err != nil {
			return err
		}
		for _, v := range views {
			if v.State == shared.RequestStateQueued || v.State == shared.RequestStateInAuction {
				sizes[p.Asset]++
			}
		}
	}
	for sym := range d.peak {
		d.peak[sym] = max(d.peak[sym], sizes[sym])
	}
	return nil
}

// result assembles the Result after the last tick.
func (d *driver) result(ctx context.Context) (*Result, error) {
	m, err := d.metrics(ctx)
	if err != nil {
		return nil, err
	}
	return &Result{Scenario: d.sc.Name, Start: d.sc.Start, End: d.sc.End, Ticks: d.tally.ticks, Events: d.tally.log, Metrics: m}, nil
}

func (d *driver) metrics(ctx context.Context) (Metrics, error) {
	m, err := d.tally.metrics()
	if err != nil {
		return Metrics{}, err
	}
	m.PeakQueue = d.peak
	if m.Positions, err = d.positionReports(); err != nil {
		return Metrics{}, err
	}
	outcomes, err := d.positionOutcomes(ctx)
	if err != nil {
		return Metrics{}, err
	}
	m.HighestLTVZeroBadDebtBP = HighestLTVZeroBadDebt(outcomes)
	return m, nil
}

// positionOutcomes pairs each scenario position's start LTV with the shortfall
// of its requests; a position without a price at Start is left out.
func (d *driver) positionOutcomes(ctx context.Context) ([]PositionOutcome, error) {
	var out []PositionOutcome
	for _, p := range d.sc.Positions {
		ltv, ok, err := startLTV(p, d.startRefs[p.Asset])
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		bad := shared.ZeroMoney()
		views, err := d.sys.Facility.Liquidation.FindByPosition(ctx, shared.VenueID(p.Venue), shared.PositionID(p.ID))
		if err != nil {
			return nil, err
		}
		for _, v := range views {
			if bad, err = bad.Add(v.Shortfall); err != nil {
				return nil, err
			}
		}
		out = append(out, PositionOutcome{LTVBP: ltv, BadDebt: bad})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LTVBP < out[j].LTVBP })
	return out, nil
}

// startLTV is debt / (collateral * price) in basis points, rounded down.
func startLTV(p scenario.Position, price shared.Price) (int64, bool, error) {
	if !price.IsValid() {
		return 0, false, nil
	}
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return 0, false, err
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return 0, false, err
	}
	den := new(big.Int).Mul(coll.Units(), price.Micros())
	if den.Sign() == 0 {
		return 0, false, nil
	}
	num := new(big.Int).Mul(debt.Micros(), big.NewInt(weiPerToken))
	num.Mul(num, big.NewInt(10_000))
	return num.Quo(num, den).Int64(), true, nil
}

// marketCaps gives every venue of the scenario's positions a discount cap that leaves room for the restore
// target (D-106): the configured default, lowered to just below 10000 - (LLTV - buffer) where needed.
func marketCaps(cfg config.Config, positions []scenario.Position) map[string]int {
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
