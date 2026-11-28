package runner

import (
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// MarketDiscountCapBP is the discount cap the backtest gives a market with liquidation LTV lltvBP (D-106, D-118): the
// given cap (the benchmark's backtest.stress_discount_cap_bp, 1000 bp, D-135; 10000 gives the D-106 maximum), lowered to just below 10000 - (lltvBP - targetBufferBP) where the restore target leaves no room.
// The facility runs use the configured default; the coverage of FR-BL-13 uses the benchmark cap (D-135). A zero lltvBP
// keeps the cap.
func MarketDiscountCapBP(defaultCapBP, targetBufferBP, lltvBP int64) int64 {
	limit := defaultCapBP
	if room := bpDenominator - (lltvBP - targetBufferBP) - 1; lltvBP > 0 && room < limit {
		limit = room
	}
	return limit
}

// MaxCommitmentShareBP is the largest committed capacity WithCommitment accepts: 500% of the asset's collateral (D-130).
const MaxCommitmentShareBP = 50000

// defaultSubmitMaxDiscountBP is the max_discount_bp of rebuilt liquidations when the scenario has none to copy
// (DefaultBuildOptions).
const defaultSubmitMaxDiscountBP = 1000

func cloneScenario(sc *scenario.Scenario) *scenario.Scenario {
	cp := *sc
	cp.Positions = append([]scenario.Position(nil), sc.Positions...)
	cp.Actions = append([]scenario.Action(nil), sc.Actions...)
	cp.Providers = append([]scenario.Provider(nil), sc.Providers...)
	return &cp
}

// CapDebts returns a copy of sc for strategy D+coverage on a book without valid coverage (FR-BL-13): every debt above
// baseBP x collateral value at the window start (the first price of the position's asset, rounded down) is cut to it, as
// in Baseline C; lower debts stay. The liquidation threshold (LLTVBP) is unchanged. The liquidation actions are rebuilt
// for the cut debts, at the first price point after the first at which a position is liquidatable (D-94), snapped up to
// the scenario tick, with the max_discount_bp of the scenario's first liquidation (1000 without one); every other action
// is kept in order. sc is not modified. A nil scenario, a baseBP outside 1..10000 or a position without a price path is
// shared.ErrInvalidValue.
func CapDebts(sc *scenario.Scenario, baseBP int64) (*scenario.Scenario, error) {
	if sc == nil {
		return nil, invalid("nil scenario")
	}
	if baseBP < 1 || baseBP > bpDenominator {
		return nil, invalid("base cap %d outside 1..10000", baseBP)
	}
	base, err := shared.NewBasisPoints(baseBP)
	if err != nil {
		return nil, err
	}
	out := cloneScenario(sc)
	for i, p := range out.Positions {
		pts := out.Prices[p.Asset]
		if len(pts) == 0 {
			return nil, invalid("position %s: no price path for %s", p.ID, p.Asset)
		}
		if out.Positions[i].Debt, err = cutDebt(p, pts[0].Price, base); err != nil {
			return nil, err
		}
	}
	out.Actions, err = rebuildLiquidations(out)
	return out, err
}

// cutDebt is min(debt, floor(floor(collateral x price) x cap)) as a Money string.
func cutDebt(p scenario.Position, firstPrice string, cap shared.BasisPoints) (string, error) {
	coll, err := shared.ParseQuantity(p.Collateral)
	if err != nil {
		return "", err
	}
	debt, err := shared.ParseMoney(p.Debt)
	if err != nil {
		return "", err
	}
	px, err := shared.ParsePrice(firstPrice)
	if err != nil {
		return "", err
	}
	value, err := shared.Notional(coll, px, shared.RoundDown)
	if err != nil {
		return "", err
	}
	limit, err := value.ScaleBP(cap, shared.RoundDown)
	if err != nil {
		return "", err
	}
	if debt.Cmp(limit) > 0 {
		debt = limit
	}
	return debt.String(), nil
}

// rebuildLiquidations keeps the non-liquidation actions of sc and submits each position at its first breach.
func rebuildLiquidations(sc *scenario.Scenario) ([]scenario.Action, error) {
	maxDiscount := int64(defaultSubmitMaxDiscountBP)
	found := false
	var acts []scenario.Action
	for _, a := range sc.Actions {
		if a.Kind != scenario.ActionSubmitLiquidation {
			acts = append(acts, a)
			continue
		}
		if !found {
			maxDiscount, found = a.MaxDiscountBP, true
		}
	}
	for _, p := range sc.Positions {
		at, ok, err := breachInstant(p, sc.Prices[p.Asset])
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		acts = append(acts, scenario.Action{
			At: snapUp(at, sc.Start, sc.Tick), Kind: scenario.ActionSubmitLiquidation, Ref: "s-" + p.ID, Venue: p.Venue, Position: p.ID,
			Asset: p.Asset, Quantity: p.Collateral, MaxDiscountBP: maxDiscount,
		})
	}
	sort.SliceStable(acts, func(i, j int) bool { return acts[i].At.Before(acts[j].At) })
	return acts, nil
}

// snapUp moves at up to the next instant start + k x tick (the runner only runs actions that fall on a tick).
func snapUp(at, start time.Time, tick time.Duration) time.Time {
	if tick <= 0 {
		return at
	}
	if off := at.Sub(start) % tick; off != 0 {
		return at.Add(tick - off)
	}
	return at
}

// WithCommitment returns a copy of sc whose first commitment holds shareBP of the total collateral tokens of its asset
// (floor(total x shareBP / 10000)) at discountBP (FR-BL-14, committed capacity and provider discount of the grid). The
// fee is unchanged. The provider's deposit becomes ceil(2 x quantity x first price) so that invariant I3 holds for any
// share. sc is not modified. A nil scenario, a scenario without a commitment, a share outside 1..MaxCommitmentShareBP (a
// share above 10000 commits more than the asset's collateral: the capital-heavy levels of D-130), a discount outside
// 1..5000 or a zero quantity is shared.ErrInvalidValue.
func WithCommitment(sc *scenario.Scenario, shareBP, discountBP int64) (*scenario.Scenario, error) {
	if sc == nil {
		return nil, invalid("nil scenario")
	}
	if shareBP < 1 || shareBP > MaxCommitmentShareBP || discountBP < 1 || discountBP > 5000 {
		return nil, invalid("commitment share %d bp or discount %d bp out of range", shareBP, discountBP)
	}
	out := cloneScenario(sc)
	idx := -1
	for i, a := range out.Actions {
		if a.Kind == scenario.ActionPostCommitment {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, invalid("scenario %q has no commitment", sc.Name)
	}
	a := out.Actions[idx]
	total := new(big.Int)
	for _, p := range out.Positions {
		if p.Asset != a.Asset {
			continue
		}
		q, err := shared.ParseQuantity(p.Collateral)
		if err != nil {
			return nil, err
		}
		total.Add(total, q.Units())
	}
	units := total.Mul(total, big.NewInt(shareBP))
	units.Quo(units, big.NewInt(bpDenominator))
	q, err := shared.NewQuantity(units)
	if err != nil || q.IsZero() {
		return nil, invalid("commitment quantity of %d bp rounds to zero", shareBP)
	}
	pts := out.Prices[a.Asset]
	if len(pts) == 0 {
		return nil, invalid("no price path for %s", a.Asset)
	}
	px, err := shared.ParsePrice(pts[0].Price)
	if err != nil {
		return nil, err
	}
	a.Quantity, a.DiscountBP = q.String(), discountBP
	out.Actions[idx] = a
	for i, p := range out.Providers {
		if p.ID == a.Provider {
			out.Providers[i].Deposit = ceilDeposit(q.Units(), px)
			return out, nil
		}
	}
	return nil, fmt.Errorf("%w: provider %q of the commitment", shared.ErrNotFound, a.Provider)
}
