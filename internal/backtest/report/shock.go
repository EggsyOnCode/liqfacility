package report

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// shockLLTVSweep runs the LLTV sweep of a synthetic shock (D-98): the shock's collateral is split into equal
// buckets whose LTV at the opening price runs evenly from LLTV - spread to LLTV, in the shock's single market.
func (b *bench) shockLLTVSweep(ctx context.Context, r *scenarioRun, sc *scenario.Scenario) error {
	lltvs := b.cfg.Backtest.LLTVSweepBP
	r.lltv = make([]lltvOutcomes, len(lltvs))
	return parallel(ctx, len(lltvs), func(i int) error {
		in, shock, err := b.shockBook(r.input, sc, lltvs[i])
		if err != nil {
			return err
		}
		in.Scenario = shock
		outs, err := baselines.RunAll(ctx, in, b.bcfg)
		r.lltv[i] = lltvOutcomes{lltvBP: lltvs[i], outs: outs}
		return err
	})
}

// shockBook rebuilds the positions of a shock at one LLTV, for the baselines' input and for the facility scenario.
func (b *bench) shockBook(base baselines.Input, sc *scenario.Scenario, lltv int) (baselines.Input, *scenario.Scenario, error) {
	if len(base.Positions) == 0 {
		return baselines.Input{}, nil, fmt.Errorf("%w: shock %s has no positions", shared.ErrInvalidValue, sc.Name)
	}
	cfg := b.cfg.Backtest
	positions, err := shockPositions(base, lltv, cfg.LLTVSweepSpreadBP, cfg.LTV.Buckets)
	if err != nil {
		return baselines.Input{}, nil, err
	}
	in := base
	in.Positions = positions
	shock := *sc
	shock.Positions, err = shockScenarioPositions(positions, sc.Positions[0].Asset)
	if err != nil {
		return baselines.Input{}, nil, err
	}
	if shock.Actions, err = shockActions(sc, shock.Positions); err != nil {
		return baselines.Input{}, nil, err
	}
	snapToTick(&shock, shockSweepTick)
	return in, &shock, nil
}

// shockSweepTick is the tick of the shocks' LLTV sweep runs. A refused fill is retried every tick and the
// capacity book grows with every retry, so a position stuck between 95% and 100% LTV costs time
// quadratic in the number of ticks; five minutes keeps the sweep affordable (PROVISIONAL D-105).
const shockSweepTick = 5 * time.Minute

// snapToTick sets the tick of sc and moves every action up to the next tick instant (the runner only runs
// actions that fall on a tick), keeping their order.
func snapToTick(sc *scenario.Scenario, tick time.Duration) {
	sc.Tick = tick
	acts := make([]scenario.Action, len(sc.Actions))
	for i, a := range sc.Actions {
		if off := a.At.Sub(sc.Start) % tick; off != 0 {
			a.At = a.At.Add(tick - off)
		}
		acts[i] = a
	}
	sc.Actions = acts
}

// shockPositions splits the total collateral of the shock's positions into buckets at LLTV - spread .. LLTV.
func shockPositions(base baselines.Input, lltv, spread, buckets int) ([]baselines.Position, error) {
	total := new(big.Int)
	for _, p := range base.Positions {
		total.Add(total, p.Quantity.Units())
	}
	n := big.NewInt(int64(buckets))
	each, rem := new(big.Int).QuoRem(total, n, new(big.Int))
	limit, err := shared.NewBasisPoints(int64(lltv))
	if err != nil {
		return nil, err
	}
	out := make([]baselines.Position, 0, buckets)
	for i := 0; i < buckets; i++ {
		units := new(big.Int).Set(each)
		if i == buckets-1 {
			units.Add(units, rem)
		}
		ltv := int64(lltv - spread)
		if buckets > 1 {
			ltv += int64(spread) * int64(i) / int64(buckets-1)
		}
		p, err := shockPosition(base, i, units, ltv, limit)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func shockPosition(base baselines.Input, i int, units *big.Int, ltv int64, lltv shared.BasisPoints) (baselines.Position, error) {
	q, err := shared.NewQuantity(units)
	if err != nil {
		return baselines.Position{}, err
	}
	value, err := shared.Notional(q, base.FriClose, shared.RoundDown)
	if err != nil {
		return baselines.Position{}, err
	}
	bp, err := shared.NewBasisPoints(ltv)
	if err != nil {
		return baselines.Position{}, err
	}
	debt, err := value.ScaleBP(bp, shared.RoundDown)
	if err != nil {
		return baselines.Position{}, err
	}
	first := base.Positions[0]
	return baselines.Position{ID: fmt.Sprintf("%s-lltv-b%d", first.Market, i), Market: first.Market, Quantity: q, Debt: debt, LLTV: lltv}, nil
}

func shockScenarioPositions(ps []baselines.Position, asset string) ([]scenario.Position, error) {
	out := make([]scenario.Position, len(ps))
	for i, p := range ps {
		out[i] = scenario.Position{Venue: p.Market, ID: p.ID, Asset: asset, Collateral: p.Quantity.String(), Debt: p.Debt.String(), LLTVBP: p.LLTV.Value()}
	}
	return out, nil
}

// shockActions keeps the shock's non-liquidation actions and submits each rebuilt position at the first
// price point after the start at which it is liquidatable (D-94), like runner.BuildScenario.
func shockActions(sc *scenario.Scenario, positions []scenario.Position) ([]scenario.Action, error) {
	var acts []scenario.Action
	maxDiscount := int64(1500)
	for _, a := range sc.Actions {
		if a.Kind == scenario.ActionSubmitLiquidation {
			maxDiscount = a.MaxDiscountBP
			continue
		}
		acts = append(acts, a)
	}
	asset := positions[0].Asset
	pts := sc.Prices[asset]
	for _, p := range positions {
		at, ok, err := firstBreach(p, pts)
		if err != nil {
			return nil, err
		}
		if ok {
			acts = append(acts, scenario.Action{At: at, Kind: scenario.ActionSubmitLiquidation, Ref: "s-" + p.ID, Venue: p.Venue,
				Position: p.ID, Asset: asset, Quantity: p.Collateral, MaxDiscountBP: maxDiscount})
		}
	}
	sort.SliceStable(acts, func(i, j int) bool { return acts[i].At.Before(acts[j].At) })
	return acts, nil
}

func firstBreach(p scenario.Position, pts []scenario.PricePoint) (time.Time, bool, error) {
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return time.Time{}, false, err
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return time.Time{}, false, err
	}
	lltv, err := shared.NewBasisPoints(p.LLTVBP)
	if err != nil {
		return time.Time{}, false, err
	}
	for _, pt := range pts[min(1, len(pts)):] {
		price, err := shared.ParsePrice(pt.Price)
		if err != nil {
			return time.Time{}, false, err
		}
		liq, err := runner.Liquidatable(coll, debt, lltv, price)
		if err != nil {
			return time.Time{}, false, err
		}
		if liq {
			return pt.At, true, nil
		}
	}
	return time.Time{}, false, nil
}
