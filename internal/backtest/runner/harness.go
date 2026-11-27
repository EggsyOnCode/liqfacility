package runner

import (
	"context"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// Options configures Run.
type Options struct {
	// Root is the repository root against which Scenario.Calendar resolves.
	Root string
	// OnTick, when non-nil, is called once per tick instant, in ascending
	// order, after the clock was set to that instant and before the scheduler
	// ticks (FR-BT-01).
	OnTick func(at time.Time)
}

// EventRecord is one domain event of the run in commit order.
type EventRecord struct {
	// Seq counts the events of the run from 1 without gaps.
	Seq int
	At  time.Time
	// Name is the event's Name().
	Name string
	// Asset is the asset symbol of the scenario, empty for events without one.
	Asset string
}

// AuctionOutcome is one reopening auction, in order of opening; the strings
// have the same forms as scenario.AuctionRecord (ClearingPrice is empty when
// the auction cleared nothing).
type AuctionOutcome struct {
	Asset            string
	OpenedAt         time.Time
	ClearedAt        time.Time
	ReferencePrice   string
	Orders           int
	Outcome          string
	ClearingPrice    string
	ExecutedQuantity string
}

// Metrics is the facility's FR-BT-03 metric set; every amount is fixed-point.
type Metrics struct {
	// BadDebt is the sum of the shortfalls of every filled and auctioned request.
	BadDebt shared.Money
	// FillCount counts the settled legs (commitment and auction).
	FillCount int
	// FillVolume is the sum of the settled leg quantities.
	FillVolume shared.Quantity
	// FillNotional is the sum over legs of floor(quantity * leg price).
	FillNotional shared.Money
	// AvgDiscountBP is the discount paid, quantity-weighted over legs:
	// floor(sum(q*(ref-price))*10000 / sum(q*ref)), where ref is the reference
	// price in force when the leg was decided (the feed price for a commitment
	// leg, the auction's reference price for an auction leg). 0 without legs.
	AvgDiscountBP int64
	// Auctions lists the auctions in order of opening.
	Auctions []AuctionOutcome
	// PeakQueue is the largest queue size per asset symbol (Queued plus
	// InAuction requests, children included), 0 when never queued.
	PeakQueue map[string]int
	// HighestLTVZeroBadDebtBP is HighestLTVZeroBadDebt over the scenario's
	// positions, each at its LTV under the price in force at Start.
	HighestLTVZeroBadDebtBP int64
	// FillVolumeUSD is the fill volume in USD, the sum over legs of
	// floor(quantity * leg price) (D-97). Token quantities are never summed across assets.
	FillVolumeUSD shared.Money
	// Positions is the per-position breakdown of the scenario's positions in
	// scenario order (D-97, FR-BL-11); see PositionReport.
	Positions []PositionReport
}

// Result is the outcome of one run.
type Result struct {
	Scenario string
	Start    time.Time
	End      time.Time
	// Ticks is the number of tick instants driven: (End-Start)/Tick + 1.
	Ticks int
	// Events is the event log in commit order.
	Events  []EventRecord
	Metrics Metrics
}

// Run replays sc in process (FR-BT-01): it boots the application services
// through the production composition root (internal/boot) with the simulated
// adapters, sets the fake clock to each instant Start + k*Tick up to End
// inclusive and, in this order at every instant, refreshes the reference feed
// from the scenario's price path (unless stale), runs the actions with
// At == instant in file order through the application services (not over
// HTTP), then calls Scheduler.Tick. Actions that carry a Credential override
// model API authentication probes and are skipped; an action the application
// refuses with a domain or validation error is skipped, not a Run error; an
// action marked Replay is executed once. A nil scenario is
// shared.ErrInvalidValue; a cancelled ctx stops the run with ctx.Err(); a setup
// failure or a failing Scheduler.Tick is returned wrapped. The scenario is not
// modified.
func Run(ctx context.Context, sc *scenario.Scenario, opts Options) (*Result, error) {
	if sc == nil {
		return nil, fmt.Errorf("%w: nil scenario", shared.ErrInvalidValue)
	}
	d, err := newDriver(sc, opts)
	if err != nil {
		return nil, err
	}
	if err := d.setup(ctx); err != nil {
		return nil, err
	}
	if err := d.loop(ctx); err != nil {
		return nil, err
	}
	return d.result(ctx)
}

// PositionOutcome is one scenario position for HighestLTVZeroBadDebt.
type PositionOutcome struct {
	// LTVBP is debt / (collateral * start price) in basis points, rounded down.
	LTVBP int64
	// BadDebt is the sum of the shortfalls of the position's requests (zero when never liquidated).
	BadDebt shared.Money
}

// HighestLTVZeroBadDebt is the highest LTV L among the positions such that no
// position with an LTV at or below L has bad debt: with no bad debt at all it
// is the largest LTV; otherwise it is the largest LTV strictly below the
// smallest LTV that has bad debt, or 0 when there is none. No positions give 0.
func HighestLTVZeroBadDebt(positions []PositionOutcome) int64 {
	lowestBad, anyBad := int64(0), false
	for _, p := range positions {
		if p.BadDebt.Sign() > 0 && (!anyBad || p.LTVBP < lowestBad) {
			lowestBad, anyBad = p.LTVBP, true
		}
	}
	var best int64
	for _, p := range positions {
		if (!anyBad || p.LTVBP < lowestBad) && p.LTVBP > best {
			best = p.LTVBP
		}
	}
	return best
}
