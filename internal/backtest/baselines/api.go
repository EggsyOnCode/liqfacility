package baselines

import (
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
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
func All() []Strategy {
	return []Strategy{StrategyA, StrategyB, StrategyC, StrategyD, StrategyE}
}

// IsValid reports whether s is one of the five strategies.
func (s Strategy) IsValid() bool { return s.Label() != "" }

// Label is the table label: "A frozen feed", "B blocked until open",
// "C static LTV cap", "D facility", "E 24/7 continuous"; "" when invalid.
func (s Strategy) Label() string {
	switch s {
	case StrategyA:
		return "A frozen feed"
	case StrategyB:
		return "B blocked until open"
	case StrategyC:
		return "C static LTV cap"
	case StrategyD:
		return "D facility"
	case StrategyE:
		return "E 24/7 continuous"
	}
	return ""
}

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
func DefaultConfig() Config {
	return Config{
		Multiplier:      mustMultiplier(1000),
		ParticipationBP: mustBP(1000),
		StaticCapBP:     mustBP(6000),
		HedgeCostBP:     mustBP(0),
		Gas:             shared.ZeroMoney(),
	}
}

func mustBP(v int64) shared.BasisPoints {
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		panic(fmt.Sprintf("baselines: constant basis points %d: %v", v, err))
	}
	return b
}

func mustMultiplier(permille int64) impact.Multiplier {
	m, err := impact.NewMultiplier(permille)
	if err != nil {
		panic(fmt.Sprintf("baselines: constant multiplier %d: %v", permille, err))
	}
	return m
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{shared.ErrInvalidValue}, args...)...)
}

// Validate rejects (shared.ErrInvalidValue) an invalid multiplier, a
// ParticipationBP outside 1..10000, a StaticCapBP outside 1..10000, an invalid
// or negative Gas, and a zero-value Config.
func (c Config) Validate() error {
	switch {
	case !c.Multiplier.IsValid():
		return invalid("config multiplier")
	case c.ParticipationBP.Value() < 1 || c.ParticipationBP.Value() > shared.BasisPointsDenominator:
		return invalid("participation %d outside 1..10000", c.ParticipationBP.Value())
	case c.StaticCapBP.Value() < 1 || c.StaticCapBP.Value() > shared.BasisPointsDenominator:
		return invalid("static cap %d outside 1..10000", c.StaticCapBP.Value())
	case !c.Gas.IsValid() || c.Gas.Sign() < 0:
		return invalid("gas must be a non-negative amount")
	}
	return nil
}

// WithMultiplier returns a copy of c with the multiplier replaced.
func (c Config) WithMultiplier(m impact.Multiplier) Config {
	c.Multiplier = m
	return c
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

// unavailable is the Outcome of a strategy that cannot run on the input.
func unavailable(s Strategy, m impact.Multiplier, reason string) Outcome {
	return Outcome{
		Strategy: s, Multiplier: m, Unavailable: reason,
		BadDebt: shared.ZeroMoney(), FillVolume: shared.ZeroQuantity(), FillNotional: shared.ZeroMoney(),
		BorrowerLoss: shared.ZeroMoney(), ProviderPnL: shared.ZeroMoney(),
	}
}
