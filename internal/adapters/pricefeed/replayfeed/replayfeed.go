// Package replayfeed is the PriceFeed adapter of backtests: it replays recorded price paths against an injected clock (D-20, D-32).
package replayfeed

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// SourcePerpReference is the Source of every observation built from a
// testdata/weekends/paths file: the perp-reconstructed reference (D-32).
const SourcePerpReference = "perp-reconstructed reference"

// Feed is a ports.PriceFeed whose cursor is the injected clock (D-L8-04). Safe for concurrent use.
type Feed struct{}

var _ ports.PriceFeed = (*Feed)(nil)

// New returns an empty Feed driven by clock.
func New(clock ports.Clock) *Feed { panic("unimplemented: replayfeed.New") }

// AddSeries adds recorded observations of asset. They must be non-empty, strictly
// ascending by ObservedAt, with valid prices, non-zero ObservedAt and non-empty
// Source; otherwise the error wraps shared.ErrInvalidValue and nothing is added.
// Series of one asset merge by ObservedAt; the same instant with a different price
// returns an error wrapping shared.ErrConflict and nothing is added.
func (f *Feed) AddSeries(asset shared.AssetID, obs []ports.PriceObservation) error {
	panic("unimplemented: replayfeed.AddSeries")
}

// LoadPathCSV adds the candles of one testdata/weekends/paths/*.csv file for asset:
// one observation per candle, Price the close, ObservedAt the candle's close
// instant (t_utc plus the interval column), Source SourcePerpReference. An
// unreadable file returns an error wrapping the OS error; a malformed file returns
// shared.ErrInvalidValue and adds nothing.
func (f *Feed) LoadPathCSV(asset shared.AssetID, path string) error {
	panic("unimplemented: replayfeed.LoadPathCSV")
}

// Latest implements ports.PriceFeed: the last observation of asset with
// ObservedAt at or before the clock's Now, or shared.ErrNotFound.
func (f *Feed) Latest(ctx context.Context, asset shared.AssetID) (ports.PriceObservation, error) {
	panic("unimplemented: replayfeed.Latest")
}
