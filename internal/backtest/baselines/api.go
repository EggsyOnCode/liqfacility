package baselines

import (
	"context"
	"fmt"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Strategy names one of the five compared strategies (D-34).
type Strategy string

// The strategies.
const (
	StrategyA Strategy = "A"
	// StrategyAPartial is Baseline A-partial (D-96, FR-BL-10): A's continuous
	// mechanics with restore-to-target liquidation sizing at Morpho's LIF.
	StrategyAPartial Strategy = "A-partial"
	StrategyB        Strategy = "B"
	StrategyC        Strategy = "C"
	StrategyD        Strategy = "D"
	StrategyE        Strategy = "E"
	// StrategyDCoverage is D+coverage (FR-BL-13, D-108): the facility with the coverage gate. It is run by
	// the report's grid, not by Run, and is not part of All().
	StrategyDCoverage Strategy = "D+coverage"
)

// All returns A, A-partial, B, C, D, E in that order (D-96).
func All() []Strategy {
	return []Strategy{StrategyA, StrategyAPartial, StrategyB, StrategyC, StrategyD, StrategyE}
}

// AllGrid returns the seven strategies of the benchmark grid in report order: A, A-partial, B, C, E, D and D+coverage
// (FR-BL-14).
func AllGrid() []Strategy {
	return []Strategy{StrategyA, StrategyAPartial, StrategyB, StrategyC, StrategyE, StrategyD, StrategyDCoverage}
}

// IsValid reports whether s is one of the strategies.
func (s Strategy) IsValid() bool { return s.Label() != "" }

// Label is the table label: "A frozen feed", "B blocked until open",
// "C static LTV cap", "D facility", "E 24/7 continuous"; "" when invalid.
func (s Strategy) Label() string {
	switch s {
	case StrategyA:
		return "A frozen feed"
	case StrategyAPartial:
		return "A-partial restore-to-target"
	case StrategyB:
		return "B blocked until open"
	case StrategyC:
		return "C static LTV cap"
	case StrategyD:
		return "D facility"
	case StrategyE:
		return "E 24/7 continuous"
	case StrategyDCoverage:
		return "D+coverage gated facility"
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
	// TargetBufferBP is the buffer below the LLTV that A-partial restores a
	// position to: LTV (LLTV - TargetBufferBP) (D-96, default 500, range 0..9999).
	TargetBufferBP shared.BasisPoints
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
		TargetBufferBP:  mustBP(500),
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
// or negative Gas, a TargetBufferBP outside 0..9999, and a zero-value Config.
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
	case c.TargetBufferBP.Value() > shared.BasisPointsDenominator-1:
		return invalid("target buffer %d outside 0..9999", c.TargetBufferBP.Value())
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
	// BorrowerLoss is the penalty (seizedValue - repaid) [AMENDED D-94 (4): A, A-partial,
	// C and E count the penalty only; slippage is the liquidator's cost. B adds the
	// slippage (seizedValue - proceeds) because B sells into the market on the borrower's behalf].
	BorrowerLoss shared.Money
	// ProviderPnL is sum(proceeds - repaid - Gas - floor(seizedValue*HedgeCostBP/10000)); may be negative.
	ProviderPnL shared.Money
	// TimeToResolution is the instant of the last liquidation minus WindowStart; zero without liquidations.
	TimeToResolution time.Duration
	// Unresolved counts positions that were liquidatable at their strategy's decision
	// instant but were not liquidated because the bonus did not exceed impact plus gas
	// [AMENDED D-94 (5): for D, every request returned to the venue at the open whose
	// position still has LTV above its LLTV at the Monday open price].
	Unresolved int

	// FillVolumeUSD is the fill volume in USD (D-97): for the baselines the seized
	// value (quantity x reference price) summed over liquidations, for D the sum of
	// quantity x fill price over legs. Never tokens summed across assets.
	FillVolumeUSD shared.Money
	// DebtRepaid is the debt repaid by the liquidations (for D the USDC paid by the legs).
	DebtRepaid shared.Money
	// LossPerRepaidBP is the borrower loss per dollar of debt repaid in basis points,
	// floor(BorrowerLoss * 10000 / DebtRepaid); 0 when nothing was repaid (D-97).
	LossPerRepaidBP int64
	// UnresolvedExposure is the sum of PositionReport.Exposure over the unresolved
	// positions, in USD x hours (D-97).
	UnresolvedExposure shared.Money
	// Positions is the per-position breakdown in input order (D-97, FR-BL-11).
	Positions []runner.PositionReport
}

// DefaultHedgeSweep returns the hedging costs of the provider P&L sweep:
// 0, 50 and 150 basis points of seized value (D-94, FR-BL-06).
func DefaultHedgeSweep() []shared.BasisPoints {
	return []shared.BasisPoints{mustBP(0), mustBP(50), mustBP(150)}
}

// unavailable is the Outcome of a strategy that cannot run on the input.
func unavailable(s Strategy, m impact.Multiplier, reason string) Outcome {
	return Outcome{
		Strategy: s, Multiplier: m, Unavailable: reason,
		BadDebt: shared.ZeroMoney(), FillVolume: shared.ZeroQuantity(), FillNotional: shared.ZeroMoney(),
		BorrowerLoss: shared.ZeroMoney(), ProviderPnL: shared.ZeroMoney(), FillVolumeUSD: shared.ZeroMoney(),
		DebtRepaid: shared.ZeroMoney(), UnresolvedExposure: shared.ZeroMoney(),
	}
}

// HedgeRow holds every strategy's Outcome at one hedging cost (D-94).
type HedgeRow struct {
	HedgeCostBP shared.BasisPoints
	Outcomes    []Outcome
}

// HedgeSweep runs RunAll once per hedging cost at cfg.Multiplier, in the given
// order (an empty list is shared.ErrInvalidValue). Only ProviderPnL differs
// between rows (it is charged floor(seized value * hedge / 10000)); D is run once
// and its Outcome is recomputed per hedging cost.
func HedgeSweep(ctx context.Context, in Input, cfg Config, hedges []shared.BasisPoints) ([]HedgeRow, error) {
	_, rows, err := SweepHedges(ctx, in, cfg, nil, hedges)
	return rows, err
}

// SweepHedges runs the multiplier sweep (like Sweep, at cfg's hedging cost; skipped
// when ms is empty) and the hedging sweep (like HedgeSweep, at cfg.Multiplier; skipped
// when hedges is empty) with one facility run between them. Both lists empty is
// shared.ErrInvalidValue.
func SweepHedges(ctx context.Context, in Input, cfg Config, ms []impact.Multiplier, hedges []shared.BasisPoints) ([]SweepRow, []HedgeRow, error) {
	if len(ms) == 0 && len(hedges) == 0 {
		return nil, nil, invalid("empty multiplier and hedging cost lists")
	}
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}
	var res *runner.Result
	if in.Scenario != nil {
		r, err := runFacilityResult(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		res = r
	}
	rows, err := sweepRows(in, cfg, ms, res)
	if err != nil {
		return nil, nil, err
	}
	hrows, err := hedgeRows(in, cfg, hedges, res)
	return rows, hrows, err
}

// facilityAt is D's Outcome from a facility result under cfg; nil without a result.
func facilityAt(res *runner.Result, cfg Config) (*Outcome, error) {
	if res == nil {
		return nil, nil
	}
	o, err := FacilityOutcome(res, cfg)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func sweepRows(in Input, cfg Config, ms []impact.Multiplier, res *runner.Result) ([]SweepRow, error) {
	d, err := facilityAt(res, cfg)
	if err != nil {
		return nil, err
	}
	rows := make([]SweepRow, 0, len(ms))
	for _, m := range ms {
		outs, err := runAllWith(in, cfg.WithMultiplier(m), d)
		if err != nil {
			return nil, err
		}
		rows = append(rows, SweepRow{Multiplier: m, Outcomes: outs})
	}
	return rows, nil
}

func hedgeRows(in Input, cfg Config, hedges []shared.BasisPoints, res *runner.Result) ([]HedgeRow, error) {
	rows := make([]HedgeRow, 0, len(hedges))
	for _, h := range hedges {
		c := cfg
		c.HedgeCostBP = h
		d, err := facilityAt(res, c)
		if err != nil {
			return nil, err
		}
		outs, err := runAllWith(in, c, d)
		if err != nil {
			return nil, err
		}
		rows = append(rows, HedgeRow{HedgeCostBP: h, Outcomes: outs})
	}
	return rows, nil
}
