// Package staticfeed is the PriceFeed adapter for tests: it serves exactly the observations it was given.
package staticfeed

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Feed is a ports.PriceFeed with manually set observations. Safe for concurrent use.
type Feed struct{}

var _ ports.PriceFeed = (*Feed)(nil)

// New returns an empty Feed: Latest of every asset is shared.ErrNotFound.
func New() *Feed { panic("unimplemented: staticfeed.New") }

// Set makes obs the observation Latest returns for asset, replacing any earlier
// one. An invalid asset or price, a zero ObservedAt or an empty Source returns an
// error wrapping shared.ErrInvalidValue and changes nothing.
func (f *Feed) Set(asset shared.AssetID, obs ports.PriceObservation) error {
	panic("unimplemented: staticfeed.Set")
}

// Latest implements ports.PriceFeed.
func (f *Feed) Latest(ctx context.Context, asset shared.AssetID) (ports.PriceObservation, error) {
	panic("unimplemented: staticfeed.Latest")
}
