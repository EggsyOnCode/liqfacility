package ports

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// ImpactSource names how an empirical impact curve was measured (D-33).
type ImpactSource string

// Impact sources.
const (
	// ImpactSourceKrakenBook is a walk of the visible Kraken order book (xStocks spot).
	ImpactSourceKrakenBook ImpactSource = "kraken_book"
	// ImpactSourceJupiterQuote is a set of Jupiter swap quotes on Solana.
	ImpactSourceJupiterQuote ImpactSource = "jupiter_quote"
)

// IsValid reports whether s is a known impact source.
func (s ImpactSource) IsValid() bool {
	return s == ImpactSourceKrakenBook || s == ImpactSourceJupiterQuote
}

// ImpactPoint is one measured sale: selling SaleSize of the token into the
// venue's depth sold TokensSold and realised AveragePrice (D-33). All values are
// converted from the collector's decimals by the adapter with an explicit
// rounding mode; Impact is rounded down so interpolation understates it.
type ImpactPoint struct {
	// SaleSize is the intended sale in USD at the reference price.
	SaleSize shared.Money
	// TokensSold is the quantity actually sold; less than the intended quantity
	// when the sale exceeds the visible depth.
	TokensSold shared.Quantity
	// FilledFraction is the filled share of the intended sale: 10 000 is fully filled.
	FilledFraction shared.BasisPoints
	// Proceeds is the USD received for TokensSold.
	Proceeds shared.Money
	// AveragePrice is Proceeds per token over the filled part; the zero Price
	// when nothing filled.
	AveragePrice shared.Price
	// Impact is the shortfall of AveragePrice against the reference price as a
	// positive number of basis points, rounded down (conservative for baselines).
	Impact shared.BasisPoints
}

// PoolSnapshot is the empirical price-impact curve of one asset at one source and
// instant (D-33). Points are ordered by ascending SaleSize. The impact model
// interpolates between points in a way that understates impact and sweeps the
// result at 0.5x, 1x and 2x.
type PoolSnapshot struct {
	// Asset is the token sold.
	Asset shared.AssetID
	// Source says how the curve was measured.
	Source ImpactSource
	// CapturedAt is the UTC instant of the measurement.
	CapturedAt time.Time
	// ReferencePrice is the price impact is measured against.
	ReferencePrice shared.Price
	// Route describes the execution path, for the report (for example the book
	// depth or the Jupiter route).
	Route string
	// Points are the measured sales, ascending by SaleSize.
	Points []ImpactPoint
}

// PoolDepth returns DEX and order-book liquidity snapshots for the price-impact
// model of the baselines and for liquidator decisions.
type PoolDepth interface {
	// Snapshot returns the asset's impact curve measured at or before at, or an
	// error wrapping shared.ErrNotFound when none exists.
	Snapshot(ctx context.Context, asset shared.AssetID, at time.Time) (PoolSnapshot, error)
}
