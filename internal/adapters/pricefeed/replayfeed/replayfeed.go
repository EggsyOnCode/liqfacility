// Package replayfeed is the PriceFeed adapter of backtests: it replays recorded price paths against an injected clock (D-20, D-32).
package replayfeed

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// SourcePerpReference is the Source of every observation built from a
// testdata/weekends/paths file: the perp-reconstructed reference (D-32).
const SourcePerpReference = "perp-reconstructed reference"

// Feed is a ports.PriceFeed whose cursor is the injected clock (D-L8-04). Safe for concurrent use.
type Feed struct {
	clock ports.Clock
	mu    sync.RWMutex
	data  map[shared.AssetID][]ports.PriceObservation // ascending by ObservedAt
}

var _ ports.PriceFeed = (*Feed)(nil)

// New returns an empty Feed driven by clock.
func New(clock ports.Clock) *Feed {
	return &Feed{clock: clock, data: map[shared.AssetID][]ports.PriceObservation{}}
}

// AddSeries adds recorded observations of asset. They must be non-empty, strictly
// ascending by ObservedAt, with valid prices, non-zero ObservedAt and non-empty
// Source; otherwise the error wraps shared.ErrInvalidValue and nothing is added.
// Series of one asset merge by ObservedAt; the same instant with a different price
// returns an error wrapping shared.ErrConflict and nothing is added.
func (f *Feed) AddSeries(asset shared.AssetID, obs []ports.PriceObservation) error {
	series, err := validateSeries(asset, obs)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	merged, err := merge(f.data[asset], series)
	if err != nil {
		return err
	}
	f.data[asset] = merged
	return nil
}

func validateSeries(asset shared.AssetID, obs []ports.PriceObservation) ([]ports.PriceObservation, error) {
	if !asset.IsValid() || len(obs) == 0 {
		return nil, fmt.Errorf("%w: series needs a valid asset and observations", shared.ErrInvalidValue)
	}
	out := make([]ports.PriceObservation, len(obs))
	for i, o := range obs {
		if !o.Price.IsValid() || o.ObservedAt.IsZero() || o.Source == "" {
			return nil, fmt.Errorf("%w: observation %d needs price, observed_at and source", shared.ErrInvalidValue, i)
		}
		o.ObservedAt = o.ObservedAt.UTC()
		if i > 0 && !o.ObservedAt.After(out[i-1].ObservedAt) {
			return nil, fmt.Errorf("%w: observation %d is not after observation %d", shared.ErrInvalidValue, i, i-1)
		}
		out[i] = o
	}
	return out, nil
}

// merge returns the union of two ascending series; a shared instant must carry one price.
func merge(a, b []ports.PriceObservation) ([]ports.PriceObservation, error) {
	out := make([]ports.PriceObservation, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case j == len(b) || (i < len(a) && a[i].ObservedAt.Before(b[j].ObservedAt)):
			out = append(out, a[i])
			i++
		case i == len(a) || b[j].ObservedAt.Before(a[i].ObservedAt):
			out = append(out, b[j])
			j++
		default:
			if !a[i].Price.Equal(b[j].Price) {
				return nil, fmt.Errorf("%w: observation at %s has another price", shared.ErrConflict, a[i].ObservedAt.Format(time.RFC3339))
			}
			out = append(out, a[i])
			i++
			j++
		}
	}
	return out, nil
}

var pathHeader = []string{"t_utc", "t_et", "open", "high", "low", "close", "volume", "trades", "interval"}

// LoadPathCSV adds the candles of one testdata/weekends/paths/*.csv file for asset:
// one observation per candle, Price the close, ObservedAt the candle's close
// instant (t_utc plus the interval column), Source SourcePerpReference. An
// unreadable file returns an error wrapping the OS error; a malformed file returns
// shared.ErrInvalidValue and adds nothing.
func (f *Feed) LoadPathCSV(asset shared.AssetID, path string) error {
	rows, err := readCSV(path)
	if err != nil {
		return err
	}
	obs, err := candles(rows)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return f.AddSeries(asset, obs)
}

func readCSV(path string) ([][]string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = fh.Close() }()
	rows, err := csv.NewReader(fh).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", shared.ErrInvalidValue, path, err)
	}
	return rows, nil
}

func candles(rows [][]string) ([]ports.PriceObservation, error) {
	if len(rows) == 0 || !sameFields(rows[0], pathHeader) {
		return nil, fmt.Errorf("%w: unexpected header", shared.ErrInvalidValue)
	}
	obs := make([]ports.PriceObservation, 0, len(rows)-1)
	for n, r := range rows[1:] {
		o, err := candle(r)
		if err != nil {
			return nil, fmt.Errorf("%w: candle %d: %v", shared.ErrInvalidValue, n+1, err)
		}
		obs = append(obs, o)
	}
	return obs, nil
}

func sameFields(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func candle(r []string) (ports.PriceObservation, error) {
	if len(r) != len(pathHeader) {
		return ports.PriceObservation{}, fmt.Errorf("%d fields", len(r))
	}
	open, err := time.Parse(time.RFC3339, r[0])
	if err != nil {
		return ports.PriceObservation{}, err
	}
	width, err := time.ParseDuration(r[8])
	if err != nil || width <= 0 {
		return ports.PriceObservation{}, fmt.Errorf("interval %q", r[8])
	}
	closePrice, err := shared.ParsePrice(r[5])
	if err != nil {
		return ports.PriceObservation{}, err
	}
	return ports.PriceObservation{Price: closePrice, ObservedAt: open.Add(width), Source: SourcePerpReference}, nil
}

// Latest implements ports.PriceFeed: the last observation of asset with
// ObservedAt at or before the clock's Now, or shared.ErrNotFound.
func (f *Feed) Latest(_ context.Context, asset shared.AssetID) (ports.PriceObservation, error) {
	now := f.clock.Now()
	f.mu.RLock()
	defer f.mu.RUnlock()
	s := f.data[asset]
	i := sort.Search(len(s), func(i int) bool { return s[i].ObservedAt.After(now) })
	if i == 0 {
		return ports.PriceObservation{}, fmt.Errorf("%w: no observation of %s at or before %s", shared.ErrNotFound, asset, now.UTC().Format(time.RFC3339))
	}
	return s[i-1], nil
}
