// Package replayopens is the OpeningPrints adapter of backtests: official opening prices from testdata/weekends/official_prices.csv (D-20).
package replayopens

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Opens is a ports.OpeningPrints keyed by (asset, New York calendar date) (D-L8-05). Safe for concurrent use.
type Opens struct{}

var _ ports.OpeningPrints = (*Opens)(nil)

// New returns an empty Opens.
func New() *Opens { panic("unimplemented: replayopens.New") }

// Add records the official opening price of asset for the session starting at
// session, which must be 09:30 America/New_York; otherwise, or for an invalid
// asset or price, the error wraps shared.ErrInvalidValue. Adding the same
// (asset, date) with another price wraps shared.ErrConflict; the same price is a no-op.
func (o *Opens) Add(asset shared.AssetID, session time.Time, price shared.Price) error {
	panic("unimplemented: replayopens.Add")
}

// LoadCSV reads an official_prices.csv (header date,symbol,open,close): the open
// column of every row whose symbol is a key of assets is recorded for that asset
// at 09:30 America/New_York of the row's date; other symbols are skipped. A
// malformed file returns shared.ErrInvalidValue and records nothing.
func (o *Opens) LoadCSV(path string, assets map[string]shared.AssetID) error {
	panic("unimplemented: replayopens.LoadCSV")
}

// OpeningPrice implements ports.OpeningPrints: shared.ErrNotFound for an unknown
// asset, a date without a print or an instant that is not 09:30 New York.
func (o *Opens) OpeningPrice(ctx context.Context, asset shared.AssetID, session time.Time) (shared.Price, error) {
	panic("unimplemented: replayopens.OpeningPrice")
}
