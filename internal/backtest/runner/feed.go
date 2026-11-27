package runner

import (
	"fmt"
	"sort"
	"time"
	_ "time/tzdata" // the New York zone of the official opens is always available

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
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

// refFeed is the price path of one asset: the 24/7 reference plus the official opens.
type refFeed struct {
	symbol string
	asset  shared.AssetID
	points []point
	stale  []scenario.StaleInterval
	idx    int
}

// buildFeeds merges, per asset in declaration order, the reference path with
// each official open inserted at 09:30 New York of its session.
func buildFeeds(sc *scenario.Scenario) ([]*refFeed, error) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		return nil, err
	}
	var out []*refFeed
	for _, a := range sc.Assets {
		f, err := newRefFeed(sc, a, ny)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func newRefFeed(sc *scenario.Scenario, a scenario.Asset, ny *time.Location) (*refFeed, error) {
	id, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
	if err != nil {
		return nil, err
	}
	f := &refFeed{symbol: a.Symbol, asset: id}
	for _, p := range sc.Prices[a.Symbol] {
		pr, err := shared.ParsePrice(p.Price)
		if err != nil {
			return nil, fmt.Errorf("backtest: price of %s: %w", a.Symbol, err)
		}
		f.points = append(f.points, point{p.At, pr})
	}
	for _, o := range sc.Opens[a.Symbol] {
		day, err := time.Parse("2006-01-02", o.Session)
		if err != nil {
			return nil, fmt.Errorf("%w: open session %q", shared.ErrInvalidValue, o.Session)
		}
		pr, err := shared.ParsePrice(o.Price)
		if err != nil {
			return nil, fmt.Errorf("backtest: open of %s: %w", a.Symbol, err)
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
	return f, nil
}

func (f *refFeed) isStale(t time.Time) bool {
	for _, s := range f.stale {
		if !t.Before(s.From) && t.Before(s.To) {
			return true
		}
	}
	return false
}

// current is the latest point at or before t; t must not decrease between calls.
func (f *refFeed) current(t time.Time) (point, bool) {
	for f.idx+1 < len(f.points) && !f.points[f.idx+1].at.After(t) {
		f.idx++
	}
	if len(f.points) == 0 || f.points[f.idx].at.After(t) {
		return point{}, false
	}
	return f.points[f.idx], true
}
