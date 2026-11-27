package ports

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Clock is the only source of time. Domain code never calls time.Now; only the
// clock adapters do (SRS 6.4, D-06). Implementations return UTC instants.
type Clock interface {
	// Now returns the current instant in UTC.
	Now() time.Time
}

// PriceObservation is one reference-price reading of an asset. For the
// 24/7 feed the Source names the perp-reconstructed reference (D-32).
type PriceObservation struct {
	// Price is the reference price in USD per token (6 decimals).
	Price shared.Price
	// ObservedAt is the UTC instant the price was observed; callers compare it
	// with the Clock to enforce the staleness limit (FR-LIQ-05, D-16).
	ObservedAt time.Time
	// Source names where the price came from, for audit.
	Source string
}

// PriceFeed returns the reference price used for fills, floors and the stress
// price of invariant I3. The port does not judge staleness; the use case does.
// Latest has no time argument: a replay feed shares the scheduler's cursor, and
// catch-up ticks after a restart read the feed at its own current position, so a
// replay adapter must be driven by the same clock as the scheduler.
type PriceFeed interface {
	// Latest returns the most recent observation at or before the feed's own
	// notion of now (the replay cursor in a backtest). It returns
	// shared.ErrNotFound when the feed has no price for the asset.
	Latest(ctx context.Context, asset shared.AssetID) (PriceObservation, error)
}

// OpeningPrints returns the official opening price after a regular open.
type OpeningPrints interface {
	// OpeningPrice returns the official opening price of the asset for the
	// regular session that starts at session (the 09:30 instant, UTC). It returns
	// shared.ErrNotFound when no print exists.
	OpeningPrice(ctx context.Context, asset shared.AssetID, session time.Time) (shared.Price, error)
}

// MarketCalendar is the reference market's trading calendar (FR-MKT-02, D-05,
// D-10). The default adapter loads a versioned NYSE YAML covering 2025-2027.
type MarketCalendar interface {
	// Holidays returns the full-day market holidays of a calendar year, ascending.
	Holidays(ctx context.Context, year int) ([]time.Time, error)
	// Session returns the regular session of the calendar day containing day,
	// in the reference market's time zone. ok is false on a non-trading day. On a
	// half day close is the early close, and the phase after it is Closed (D-10).
	Session(ctx context.Context, day time.Time) (open, close time.Time, ok bool, err error)
}

// HaltFeed reports trading halts of the reference market (FR-MKT-03, D-09).
// A halt is the interval [Start, Resumption) of schedule.Halt; a zero Resumption
// means no resumption is known yet, a future Resumption is an announced one.
type HaltFeed interface {
	// ActiveHalts returns every halt in force at the instant, across assets: Start
	// at or before the instant and no Resumption, or a Resumption after it. A
	// halt whose Resumption is at or before the instant is not active. Order: by
	// (Start, asset).
	ActiveHalts(ctx context.Context, at time.Time) ([]schedule.Halt, error)
	// HaltsBetween returns every halt, across assets, whose interval overlaps the
	// half-open window (from, to]: it started inside the window, was in force at
	// from, or resumed inside the window. Halts that began and resumed between two
	// scheduler ticks, or while the facility was down, are included, so the
	// scheduler sees every halt resumption exactly once (FR-MKT-05, D-09, D-51).
	// A resumption instant R belongs to the window iff from < R <= to. Order: by
	// (Start, asset).
	HaltsBetween(ctx context.Context, from, to time.Time) ([]schedule.Halt, error)
}

// AssetUniverse is the set of assets the facility serves (D-58). The scheduler
// ticks exactly these assets, including an asset that has requests but no
// CapacityBook yet; Submit, PostCommitment and PlaceBid reject any other asset
// with an error wrapping shared.ErrNotFound. The default adapter reads the
// configured asset list.
type AssetUniverse interface {
	// Assets returns the served assets, ascending (NFR-02).
	Assets(ctx context.Context) ([]shared.AssetID, error)
}
