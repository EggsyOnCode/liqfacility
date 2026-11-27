package scenario

import (
	"fmt"
	"sort"
	"time"
	_ "time/tzdata" // the New York zone of the official opens is always available

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// regularOpen is the local time of the regular open (srs 9.4: 09:30 New York).
const (
	openHour   = 9
	openMinute = 30
)

type point struct {
	at    time.Time
	price shared.Price
}

// feed is the price path of one asset: the 24/7 reference plus the official opens.
type feed struct {
	symbol string
	asset  shared.AssetID
	points []point
	stale  []StaleInterval
	idx    int
}

// buildFeeds merges, per asset in declaration order, the reference path with
// each official open inserted at 09:30 New York of its session.
func buildFeeds(sc *Scenario) ([]*feed, error) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		return nil, err
	}
	var out []*feed
	for _, a := range sc.Assets {
		id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
		if err != nil {
			return nil, err
		}
		f := &feed{symbol: a.Symbol, asset: id}
		for _, p := range sc.Prices[a.Symbol] {
			pr, err := shared.ParsePrice(p.Price)
			if err != nil {
				return nil, fmt.Errorf("scenario: price of %s: %w", a.Symbol, err)
			}
			f.points = append(f.points, point{p.At, pr})
		}
		for _, o := range sc.Opens[a.Symbol] {
			day, err := time.Parse("2006-01-02", o.Session)
			if err != nil {
				return nil, err
			}
			pr, err := shared.ParsePrice(o.Price)
			if err != nil {
				return nil, fmt.Errorf("scenario: open of %s: %w", a.Symbol, err)
			}
			at := time.Date(day.Year(), day.Month(), day.Day(), openHour, openMinute, 0, 0, ny).UTC()
			f.points = append(f.points, point{at, pr})
		}
		sort.SliceStable(f.points, func(i, j int) bool { return f.points[i].at.Before(f.points[j].at) })
		for _, s := range sc.Stale {
			if s.Asset == a.Symbol {
				f.stale = append(f.stale, s)
			}
		}
		out = append(out, f)
	}
	return out, nil
}

func (f *feed) isStale(t time.Time) bool {
	for _, s := range f.stale {
		if !t.Before(s.From) && t.Before(s.To) {
			return true
		}
	}
	return false
}

// current is the latest point at or before t.
func (f *feed) current(t time.Time) (point, bool) {
	for f.idx+1 < len(f.points) && !f.points[f.idx+1].at.After(t) {
		f.idx++
	}
	if len(f.points) == 0 || f.points[f.idx].at.After(t) {
		return point{}, false
	}
	return f.points[f.idx], true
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
		if err := d.setOracle(f.asset, p.price); err != nil {
			return err
		}
	}
	return nil
}

// setOracle moves the settlement layer's oracle price: the backend's when one replaces the in-memory ledger.
func (d *driver) setOracle(asset shared.AssetID, p shared.Price) error {
	if d.backend != nil {
		return d.backend.SetOraclePrice(asset, p)
	}
	d.sys.Ledger.SetOraclePrice(asset, p)
	return nil
}
