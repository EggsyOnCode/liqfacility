package baselines

import (
	"context"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// Strategy names one of the five compared strategies (D-34).
type Strategy string

// The strategies.
const (
	StrategyA Strategy = "A"
	StrategyB Strategy = "B"
	StrategyC Strategy = "C"
	StrategyD Strategy = "D"
	StrategyE Strategy = "E"
)

// All returns A, B, C, D, E in that order.
func All() []Strategy { panic("unimplemented") }

// IsValid reports whether s is one of the five strategies.
func (s Strategy) IsValid() bool { panic("unimplemented") }

// Label is the table label: "A frozen feed", "B blocked until open",
// "C static LTV cap", "D facility", "E 24/7 continuous"; "" when invalid.
func (s Strategy) Label() string { panic("unimplemented") }

// Config holds the tunables of the baselines. The zero Config is invalid; use DefaultConfig.
type Config struct {
	// Multiplier scales the empirical impact (D-33): 0.5x, 1x or 2x.
	Multiplier impact.Multiplier
	// ParticipationBP is Baseline B's participation rate: the share of the seized
	// sale that hits the underlying depth per one-minute slice (1..10000).
	ParticipationBP shared.BasisPoints
	// StaticCapBP is Baseline C's loan-to-value cap (default 6000).
	StaticCapBP shared.BasisPoints
	// HedgeCostBP is the hedging cost charged on the seized value in provider P&L (default 0).
	HedgeCostBP shared.BasisPoints
	// Gas is the fixed cost of one liquidation in USD (default zero).
	Gas shared.Money
}

// DefaultConfig returns multiplier 1x, ParticipationBP 1000, StaticCapBP 6000,
// HedgeCostBP 0 and zero Gas.
func DefaultConfig() Config { panic("unimplemented") }

// Validate rejects (shared.ErrInvalidValue) an invalid multiplier, a
// ParticipationBP outside 1..10000, a StaticCapBP outside 1..10000, an invalid
// or negative Gas, and a zero-value Config.
func (c Config) Validate() error { panic("unimplemented") }

// WithMultiplier returns a copy of c with the multiplier replaced.
func (c Config) WithMultiplier(m impact.Multiplier) Config { panic("unimplemented") }

// LIFBP is Morpho's liquidation incentive factor in basis points for a market
// with liquidation LTV lltv: floor(10000 * 10000 / (10000 - 3000*(10000-lltv)/10000))
// with the inner division in exact arithmetic, capped at 11500. For example lltv
// 7500 gives 10810 and lltv 8600 gives 10438; lltv 0 gives 10000 * 10000 / 7000 capped to 11500.
func LIFBP(lltv shared.BasisPoints) int64 { panic("unimplemented") }

// FeedResume is the Sunday 20:00 America/New_York instant of the weekend that
// contains windowStart (the first such instant strictly after windowStart).
// Fri 2026-02-06T21:00Z gives 2026-02-09T01:00:00Z; Fri 2026-07-17T20:00Z gives 2026-07-20T00:00:00Z.
func FeedResume(windowStart time.Time) time.Time { panic("unimplemented") }

// PricePoint is the reference price from At until the next point.
type PricePoint struct {
	At    time.Time
	Price shared.Price
}

// Position is one borrower position replayed on a weekend. Collateral is a token
// quantity; Debt is in USD.
type Position struct {
	ID       string
	Market   string
	Quantity shared.Quantity
	Debt     shared.Money
	LLTV     shared.BasisPoints
}

// InitialLTVBP is Debt * 10000 / (Quantity * friClose), rounded down.
func (p Position) InitialLTVBP(friClose shared.Price) (int64, error) { panic("unimplemented") }

// Input is the scenario input shared by all five strategies (FR-BL-07). Run
// functions never modify it.
type Input struct {
	Name        string
	Symbol      string
	WindowStart time.Time // Friday close
	WindowEnd   time.Time // Monday open
	FriClose    shared.Price
	MonOpen     shared.Price
	// Path is the perp-reconstructed reference, ascending by At; the price at t
	// is the last point with At <= t, FriClose before the first point. Empty when
	// the weekend has no perp data.
	Path      []PricePoint
	Positions []Position
	Curve     impact.Curve
	// Scenario and Root drive Strategy D through runner.Run; nil Scenario means D is not run.
	Scenario *scenario.Scenario
	Root     string
}

// PriceAt returns the perp-reconstructed reference price at t: the Price of the
// last Path point with At <= t, FriClose before the first point or with an empty Path.
func (in Input) PriceAt(t time.Time) shared.Price { panic("unimplemented") }

// InputFromWeekend builds the Input of one real weekend. Path holds, per candle,
// a point at the candle Start with its Open and, after the last candle, a point
// at Start+interval with its Close; empty when !w.HasPerp. Quantity of each
// position is floor(Collateral / FriClose) in token units; lltv maps a market id
// to its liquidation LTV, a missing market is shared.ErrNotFound.
func InputFromWeekend(w runner.Weekend, p runner.PerpPath, pos []runner.BucketPosition, lltv map[string]shared.BasisPoints, c impact.Curve) (Input, error) {
	panic("unimplemented")
}

// InputFromScenario builds the Input of a synthetic scenario for symbol (the
// scenario asset symbol, for example "TSLAx"): WindowStart is the first price
// point instant, WindowEnd is sc.End, FriClose the first price, MonOpen the last
// entry of sc.Opens[symbol], Path sc.Prices[symbol], Positions those of sc.Positions
// whose Asset is symbol (collateral is already a quantity, LLTV from lltv_bp),
// Scenario sc and Root root. An unknown symbol or a symbol without prices or
// opens is shared.ErrNotFound.
func InputFromScenario(sc *scenario.Scenario, root, symbol string, c impact.Curve) (Input, error) {
	panic("unimplemented")
}

// Outcome is the metric set of one strategy on one input at one multiplier
// (FR-BT-03, FR-BL-06). Money is fixed-point; no float is used anywhere.
type Outcome struct {
	Strategy   Strategy
	Multiplier impact.Multiplier
	// Unavailable is non-empty when the strategy cannot run on this input (for
	// example E without a perp-reconstructed reference); all metrics are then zero values.
	Unavailable string

	// BadDebt is the debt not covered by seized collateral, plus the shortfall
	// debt - value at MonOpen of every position left unliquidated and underwater.
	BadDebt      shared.Money
	FillCount    int
	FillVolume   shared.Quantity
	FillNotional shared.Money
	// AvgDiscountBP is floor(sum(bonus) * 10000 / sum(seizedValue)) over liquidations
	// (for D: the facility's own quantity-weighted figure).
	AvgDiscountBP int64
	// PeakQueue is the most liquidations executed at one instant.
	PeakQueue int
	// HighestLTVZeroBadDebtBP is runner.HighestLTVZeroBadDebt over the positions
	// with InitialLTVBP and the per-position bad debt (for D: the runner's figure).
	HighestLTVZeroBadDebtBP int64
	// BorrowerLoss is the penalty (seizedValue - repaid) plus the slippage (seizedValue - proceeds).
	BorrowerLoss shared.Money
	// ProviderPnL is sum(proceeds - repaid - Gas - floor(seizedValue*HedgeCostBP/10000)); may be negative.
	ProviderPnL shared.Money
	// TimeToResolution is the instant of the last liquidation minus WindowStart; zero without liquidations.
	TimeToResolution time.Duration
	// Unresolved counts positions that were liquidatable at their strategy's decision
	// instant but were not liquidated because the bonus did not exceed impact plus gas.
	Unresolved int
}

// Run runs strategy A, B, C or E on in. Strategy D, an invalid strategy, an
// invalid Config, an invalid Input (no positions is allowed; invalid prices,
// WindowEnd not after WindowStart, an invalid Curve) is shared.ErrInvalidValue.
// E without a Path is shared.ErrNotFound. Mechanics are documented per strategy
// in the tests and in docs/decisions.md.
func Run(s Strategy, in Input, cfg Config) (Outcome, error) { panic("unimplemented") }

// RunFacility runs strategy D: runner.Run on in.Scenario with in.Root, then
// FacilityOutcome. A nil Scenario is shared.ErrInvalidValue.
func RunFacility(ctx context.Context, in Input, cfg Config) (Outcome, error) {
	panic("unimplemented")
}

// FacilityOutcome maps the facility's runner.Result to an Outcome: BadDebt,
// FillCount, FillVolume, FillNotional, AvgDiscountBP, HighestLTVZeroBadDebtBP
// and the maximum PeakQueue over assets are copied; BorrowerLoss is
// floor(FillNotional*AvgDiscountBP/(10000-AvgDiscountBP)); ProviderPnL is
// BorrowerLoss - floor(FillNotional*HedgeCostBP/10000); TimeToResolution is the
// time of the last LiquidationFilled or LiquidationAuctioned event minus
// res.Start, zero without such an event. Multiplier is cfg.Multiplier.
func FacilityOutcome(res *runner.Result, cfg Config) (Outcome, error) { panic("unimplemented") }

// RunAll runs A, B, C, then D (only when in.Scenario != nil), then E, in that
// order, on the same input. E without a Path yields an Outcome with Unavailable
// set instead of an error. Any other error aborts.
func RunAll(ctx context.Context, in Input, cfg Config) ([]Outcome, error) {
	panic("unimplemented")
}

// SweepRow holds every strategy's Outcome at one multiplier.
type SweepRow struct {
	Multiplier impact.Multiplier
	Outcomes   []Outcome
}

// Sweep runs RunAll once per multiplier, in the given order (an empty list is
// shared.ErrInvalidValue). D is run once and its Outcome is reused for every
// multiplier (the facility has no impact model), with the Multiplier field set per row.
func Sweep(ctx context.Context, in Input, cfg Config, ms []impact.Multiplier) ([]SweepRow, error) {
	panic("unimplemented")
}
