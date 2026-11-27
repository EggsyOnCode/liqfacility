// Package replayopens is the OpeningPrints adapter of backtests: official opening prices from testdata/weekends/official_prices.csv (D-20).
package replayopens

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

type key struct {
	asset shared.AssetID
	date  string // YYYY-MM-DD, New York calendar date
}

var newYork = mustLocation("America/New_York")

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Opens is a ports.OpeningPrints keyed by (asset, New York calendar date) (D-L8-05). Safe for concurrent use.
type Opens struct {
	mu   sync.RWMutex
	data map[key]shared.Price
}

var _ ports.OpeningPrints = (*Opens)(nil)

// New returns an empty Opens.
func New() *Opens { return &Opens{data: map[key]shared.Price{}} }

// sessionKey returns the key of an instant that is exactly 09:30 New York.
func sessionKey(asset shared.AssetID, session time.Time) (key, bool) {
	ny := session.In(newYork)
	if ny.Hour() != 9 || ny.Minute() != 30 || ny.Second() != 0 || ny.Nanosecond() != 0 {
		return key{}, false
	}
	return key{asset: asset, date: ny.Format(time.DateOnly)}, true
}

// Add records the official opening price of asset for the session starting at
// session, which must be 09:30 America/New_York; otherwise, or for an invalid
// asset or price, the error wraps shared.ErrInvalidValue. Adding the same
// (asset, date) with another price wraps shared.ErrConflict; the same price is a no-op.
func (o *Opens) Add(asset shared.AssetID, session time.Time, price shared.Price) error {
	k, err := validate(asset, session, price)
	if err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	staged := map[key]shared.Price{}
	if err := o.put(staged, k, price); err != nil {
		return err
	}
	o.data[k] = price
	return nil
}

func validate(asset shared.AssetID, session time.Time, price shared.Price) (key, error) {
	k, ok := sessionKey(asset, session)
	if !asset.IsValid() || !price.IsValid() || !ok {
		return key{}, fmt.Errorf("%w: opening print needs a valid asset, a positive price and a 09:30 New York session", shared.ErrInvalidValue)
	}
	return k, nil
}

// put records price at k unless it conflicts with the stored or the staged price.
func (o *Opens) put(staged map[key]shared.Price, k key, price shared.Price) error {
	old, ok := staged[k]
	if !ok {
		old, ok = o.data[k]
	}
	if ok && !old.Equal(price) {
		return fmt.Errorf("%w: %s already has an opening print for %s", shared.ErrConflict, k.asset, k.date)
	}
	staged[k] = price
	return nil
}

var header = []string{"date", "symbol", "open", "close"}

// LoadCSV reads an official_prices.csv (header date,symbol,open,close): the open
// column of every row whose symbol is a key of assets is recorded for that asset
// at 09:30 America/New_York of the row's date; other symbols are skipped. A
// malformed file returns shared.ErrInvalidValue and records nothing.
func (o *Opens) LoadCSV(path string, assets map[string]shared.AssetID) error {
	rows, err := readRows(path)
	if err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	staged := map[key]shared.Price{}
	for n, r := range rows {
		if err := o.stageRow(staged, r, assets); err != nil {
			return fmt.Errorf("%s: row %d: %w", path, n+1, err)
		}
	}
	for k, p := range staged {
		o.data[k] = p
	}
	return nil
}

func readRows(path string) ([][]string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = fh.Close() }()
	all, err := csv.NewReader(fh).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", shared.ErrInvalidValue, path, err)
	}
	if len(all) < 2 || !equalFields(all[0], header) {
		return nil, fmt.Errorf("%w: %s: unexpected header or no data", shared.ErrInvalidValue, path)
	}
	return all[1:], nil
}

func equalFields(a, b []string) bool {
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

func (o *Opens) stageRow(staged map[key]shared.Price, r []string, assets map[string]shared.AssetID) error {
	if len(r) != len(header) {
		return fmt.Errorf("%w: %d fields", shared.ErrInvalidValue, len(r))
	}
	day, err := time.ParseInLocation(time.DateOnly, r[0], newYork)
	if err != nil {
		return fmt.Errorf("%w: date %q", shared.ErrInvalidValue, r[0])
	}
	open, err := shared.ParsePrice(r[2])
	if err != nil || !open.IsValid() {
		return fmt.Errorf("%w: open %q", shared.ErrInvalidValue, r[2])
	}
	asset, ok := assets[r[1]]
	if !ok {
		return nil
	}
	session := time.Date(day.Year(), day.Month(), day.Day(), 9, 30, 0, 0, newYork)
	k, err := validate(asset, session, open)
	if err != nil {
		return err
	}
	return o.put(staged, k, open)
}

// OpeningPrice implements ports.OpeningPrints: shared.ErrNotFound for an unknown
// asset, a date without a print or an instant that is not 09:30 New York.
func (o *Opens) OpeningPrice(_ context.Context, asset shared.AssetID, session time.Time) (shared.Price, error) {
	k, ok := sessionKey(asset, session)
	o.mu.RLock()
	defer o.mu.RUnlock()
	if p, found := o.data[k]; ok && found {
		return p, nil
	}
	return shared.Price{}, fmt.Errorf("%w: no opening print of %s at %s", shared.ErrNotFound, asset, session.UTC().Format(time.RFC3339))
}
