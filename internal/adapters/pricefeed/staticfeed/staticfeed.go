// Package staticfeed is the PriceFeed adapter for tests: it serves exactly the observations it was given.
package staticfeed

import (
	"context"
	"fmt"
	"sync"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Feed is a ports.PriceFeed with manually set observations. Safe for concurrent use.
type Feed struct {
	mu   sync.RWMutex
	data map[shared.AssetID]ports.PriceObservation
}

var _ ports.PriceFeed = (*Feed)(nil)

// New returns an empty Feed: Latest of every asset is shared.ErrNotFound.
func New() *Feed { return &Feed{data: map[shared.AssetID]ports.PriceObservation{}} }

// Set makes obs the observation Latest returns for asset, replacing any earlier
// one. An invalid asset or price, a zero ObservedAt or an empty Source returns an
// error wrapping shared.ErrInvalidValue and changes nothing. ObservedAt is stored in UTC.
func (f *Feed) Set(asset shared.AssetID, obs ports.PriceObservation) error {
	switch {
	case !asset.IsValid():
		return fmt.Errorf("%w: asset", shared.ErrInvalidValue)
	case !obs.Price.IsValid():
		return fmt.Errorf("%w: price", shared.ErrInvalidValue)
	case obs.ObservedAt.IsZero():
		return fmt.Errorf("%w: observed_at", shared.ErrInvalidValue)
	case obs.Source == "":
		return fmt.Errorf("%w: source", shared.ErrInvalidValue)
	}
	obs.ObservedAt = obs.ObservedAt.UTC()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data[asset] = obs
	return nil
}

// Latest implements ports.PriceFeed.
func (f *Feed) Latest(_ context.Context, asset shared.AssetID) (ports.PriceObservation, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	obs, ok := f.data[asset]
	if !ok {
		return ports.PriceObservation{}, fmt.Errorf("%w: no price for %s", shared.ErrNotFound, asset)
	}
	return obs, nil
}
