package baselines

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// noReference is the reason E (and D on a real weekend) cannot run without a perp-reconstructed reference.
const noReference = "no perp-reconstructed reference"

// noBaselineInput is the reason the baselines are unavailable on an input without an impact curve (D still runs
// when a scenario is attached): every baseline sells into the depth curve.
const noBaselineInput = "no impact curve"

// Run runs strategy A, A-partial, B, C or E on in. Strategy D, an invalid strategy, an
// invalid Config, an invalid Input (no positions is allowed; invalid prices,
// WindowEnd not after WindowStart, an invalid Curve) is shared.ErrInvalidValue.
// E without a Path is shared.ErrNotFound. Mechanics are documented per strategy
// in the tests and in docs/decisions.md.
func Run(s Strategy, in Input, cfg Config) (Outcome, error) {
	if !s.IsValid() || s == StrategyD || s == StrategyDCoverage {
		return Outcome{}, invalid("strategy %q cannot be run by Run", s)
	}
	if err := cfg.Validate(); err != nil {
		return Outcome{}, err
	}
	if err := in.validate(); err != nil {
		return Outcome{}, err
	}
	pl, err := planFor(s, in, cfg)
	if err != nil {
		return Outcome{}, err
	}
	o, err := sim{in: in, cfg: cfg, pl: pl}.run()
	if err != nil {
		return Outcome{}, err
	}
	o.Strategy = s
	return o, nil
}

func planFor(s Strategy, in Input, cfg Config) (plan, error) {
	full := int64(shared.BasisPointsDenominator)
	switch s {
	case StrategyA, StrategyAPartial:
		return plan{decisions: resumedDecisions(in), sliceBP: full, positions: in.Positions, partial: s == StrategyAPartial}, nil
	case StrategyB:
		slices := (full + cfg.ParticipationBP.Value() - 1) / cfg.ParticipationBP.Value()
		return plan{
			decisions: []decision{{in.WindowEnd, in.MonOpen}}, sliceBP: cfg.ParticipationBP.Value(),
			extra: time.Duration(slices-1) * time.Minute, positions: in.Positions, slippageToBorrower: true,
		}, nil
	case StrategyC:
		at := in.resume()
		pos, err := capDebts(in, cfg)
		return plan{decisions: []decision{{at, in.PriceAt(at)}}, sliceBP: full, positions: pos}, err
	default:
		return continuousPlan(in)
	}
}

// resumedDecisions are the decision instants of A and A-partial (D-94 (3), D-96): the
// feed resumption (Sunday 20:00 ET) at the price then in force, then every path
// point after it up to and including the window end, like E but at Morpho's LIF.
func resumedDecisions(in Input) []decision {
	at := in.resume()
	ds := []decision{{at, in.PriceAt(at)}}
	for _, p := range in.Path {
		if p.At.After(at) && !p.At.After(in.WindowEnd) {
			ds = append(ds, decision{p.At, p.Price})
		}
	}
	return ds
}

// continuousPlan is Baseline E: every path point in the window is a decision instant.
func continuousPlan(in Input) (plan, error) {
	if len(in.Path) == 0 {
		return plan{}, fmt.Errorf("%w: %s", shared.ErrNotFound, noReference)
	}
	var ds []decision
	for _, p := range in.Path {
		if !p.At.Before(in.WindowStart) && !p.At.After(in.WindowEnd) {
			ds = append(ds, decision{p.At, p.Price})
		}
	}
	return plan{decisions: ds, sliceBP: shared.BasisPointsDenominator, positions: in.Positions}, nil
}

// capDebts returns the positions as Baseline C sees them: in a market whose
// cap is below the position's LLTV every borrower sits at the cap, so the debt
// is quantity * FriClose * cap (PROVISIONAL D-L15-03); a cap at or above the
// LLTV protects nothing and leaves the position unchanged.
func capDebts(in Input, cfg Config) ([]Position, error) {
	out := make([]Position, len(in.Positions))
	for i, p := range in.Positions {
		v, err := shared.Notional(p.Quantity, in.FriClose, shared.RoundDown)
		if err != nil {
			return nil, err
		}
		limit, err := v.ScaleBP(cfg.StaticCapBP, shared.RoundDown)
		if err != nil {
			return nil, err
		}
		if cfg.StaticCapBP.Cmp(p.LLTV) < 0 {
			p.Debt = limit
		}
		out[i] = p
	}
	return out, nil
}

// RunFacility runs strategy D: runner.Run on in.Scenario with in.Root, then
// FacilityOutcome. A nil Scenario is shared.ErrInvalidValue.
func RunFacility(ctx context.Context, in Input, cfg Config) (Outcome, error) {
	if in.Scenario == nil {
		return Outcome{}, invalid("strategy D needs a scenario")
	}
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	res, err := runFacilityResult(ctx, in)
	if err != nil {
		return Outcome{}, err
	}
	return FacilityOutcome(res, cfg)
}

// RunFacilityResult replays the input's scenario through the production services and returns the raw result, for
// callers (the benchmark grid) that derive several Outcomes from one run. A nil Scenario is shared.ErrInvalidValue.
func RunFacilityResult(ctx context.Context, in Input) (*runner.Result, error) {
	return runFacilityResult(ctx, in)
}

// runFacilityResult replays the input's scenario through the production services.
func runFacilityResult(ctx context.Context, in Input) (*runner.Result, error) {
	if in.Scenario == nil {
		return nil, invalid("strategy D needs a scenario")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return runner.Run(ctx, in.Scenario, runner.Options{Root: in.Root})
}

// FacilityOutcome maps the facility's runner.Result to an Outcome: BadDebt,
// FillCount, FillVolume, FillNotional, AvgDiscountBP, HighestLTVZeroBadDebtBP
// and the maximum PeakQueue over assets are copied; BorrowerLoss is
// floor(FillNotional*AvgDiscountBP/(10000-AvgDiscountBP)); ProviderPnL is
// BorrowerLoss - floor(FillNotional*HedgeCostBP/10000); TimeToResolution is the
// time of the last LiquidationFilled or LiquidationAuctioned event minus
// res.Start, zero without such an event. Multiplier is cfg.Multiplier.
func FacilityOutcome(res *runner.Result, cfg Config) (Outcome, error) {
	if res == nil {
		return Outcome{}, invalid("nil result")
	}
	if err := cfg.Validate(); err != nil {
		return Outcome{}, err
	}
	m := res.Metrics
	d := int64(m.AvgDiscountBP)
	if d < 0 || d >= shared.BasisPointsDenominator || !m.FillNotional.IsValid() {
		return Outcome{}, invalid("facility discount %d or notional", d)
	}
	loss := new(big.Int).Mul(m.FillNotional.Micros(), big.NewInt(d))
	loss.Quo(loss, big.NewInt(shared.BasisPointsDenominator-d))
	lossMoney, err := shared.NewMoney(loss)
	if err != nil {
		return Outcome{}, err
	}
	hedge, err := m.FillNotional.ScaleBP(cfg.HedgeCostBP, shared.RoundDown)
	if err != nil {
		return Outcome{}, err
	}
	pnl, err := lossMoney.Sub(hedge)
	if err != nil {
		return Outcome{}, err
	}
	peak := 0
	for _, q := range m.PeakQueue {
		peak = max(peak, q)
	}
	o := Outcome{
		Strategy: StrategyD, Multiplier: cfg.Multiplier, BadDebt: m.BadDebt, FillCount: m.FillCount,
		FillVolume: m.FillVolume, FillNotional: m.FillNotional, AvgDiscountBP: m.AvgDiscountBP, PeakQueue: peak,
		HighestLTVZeroBadDebtBP: m.HighestLTVZeroBadDebtBP, BorrowerLoss: lossMoney, ProviderPnL: pnl,
		TimeToResolution: lastSettlement(res), FillVolumeUSD: m.FillVolumeUSD, DebtRepaid: m.FillNotional,
		LossPerRepaidBP: lossPerRepaidBP(loss, m.FillNotional.Micros()), Positions: m.Positions,
	}
	o.Unresolved, o.UnresolvedExposure, err = unresolvedOf(m.Positions)
	return o, err
}

// unresolvedOf counts the positions still above their LLTV at the Monday open and sums their exposure (D-94 (5), D-97).
func unresolvedOf(rows []runner.PositionReport) (int, shared.Money, error) {
	n, sum := 0, shared.ZeroMoney()
	for _, r := range rows {
		if r.Status != runner.PositionUnresolved {
			continue
		}
		var err error
		if sum, err = sum.Add(r.Exposure); err != nil {
			return 0, shared.Money{}, err
		}
		n++
	}
	return n, sum, nil
}

// lastSettlement is the time of the last LiquidationFilled or LiquidationAuctioned event after res.Start.
func lastSettlement(res *runner.Result) time.Duration {
	var last time.Duration
	for _, e := range res.Events {
		if e.Name == "LiquidationFilled" || e.Name == "LiquidationAuctioned" {
			last = max(last, e.At.Sub(res.Start))
		}
	}
	return last
}

// RunAll runs A, B, C, then D (only when in.Scenario != nil), then E, in that
// order, on the same input. E without a Path yields an Outcome with Unavailable
// set instead of an error. Any other error aborts.
func RunAll(ctx context.Context, in Input, cfg Config) ([]Outcome, error) {
	var d *Outcome
	if in.Scenario != nil {
		o, err := RunFacility(ctx, in, cfg)
		if err != nil {
			return nil, err
		}
		d = &o
	}
	return runAllWith(in, cfg, d)
}

// runAllWith runs the baselines and slots the facility outcome (when present) in place D.
func runAllWith(in Input, cfg Config, facility *Outcome) ([]Outcome, error) {
	var out []Outcome
	scenarioOnly := !in.Curve.Asset().IsValid() && (facility != nil || (in.FriClose.IsValid() && in.MonOpen.IsValid()))
	for _, s := range All() {
		if s == StrategyD {
			if facility != nil {
				d := *facility
				d.Multiplier = cfg.Multiplier
				out = append(out, d)
			}
			continue
		}
		if scenarioOnly {
			out = append(out, unavailable(s, cfg.Multiplier, noBaselineInput))
			continue
		}
		o, err := Run(s, in, cfg)
		if errors.Is(err, shared.ErrNotFound) && s == StrategyE {
			o, err = unavailable(s, cfg.Multiplier, noReference), nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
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
	if len(ms) == 0 {
		return nil, invalid("empty multiplier list")
	}
	rows, _, err := SweepHedges(ctx, in, cfg, ms, nil)
	return rows, err
}
