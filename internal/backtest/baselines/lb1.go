package baselines

import (
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// CoverageParams are the knobs of the coverage of FR-BL-13 for one capacity level.
type CoverageParams struct {
	// CapacityBP is the committed capacity as basis points of the asset's total collateral; above 10000 it commits more than
	// the collateral (the capital-heavy levels of D-130).
	CapacityBP int64
	// StressDropBP is coverage.stress_drop_bp (FR-COV-02).
	StressDropBP shared.BasisPoints
	// TargetBufferBP is liquidation.target_buffer_bp (FR-LIQ-16).
	TargetBufferBP shared.BasisPoints
	// DiscountCapBP is the market's discount cap (runner.MarketDiscountCapBP).
	DiscountCapBP shared.BasisPoints
}

// CoverageOf is the coverage of the input's book at its window start (FR-BL-13, FR-COV-01): the committed capacity is
// floor(total collateral x CapacityBP / 10000) tokens, none reserved or consumed; every position counts with its own
// LLTV (lltvBoost, the liquidation threshold) at the price in force at WindowStart. It is coverage.Compute on those
// inputs; an invalid input is shared.ErrInvalidValue.
func CoverageOf(in Input, p CoverageParams) (coverage.Result, error) {
	total := new(big.Int)
	positions := make([]coverage.Position, 0, len(in.Positions))
	for _, pos := range in.Positions {
		if !pos.Quantity.IsValid() {
			return coverage.Result{}, invalid("coverage: position %q quantity", pos.ID)
		}
		total.Add(total, pos.Quantity.Units())
		positions = append(positions, coverage.Position{Collateral: pos.Quantity, Debt: pos.Debt, LiquidationLTV: pos.LLTV, DiscountCap: p.DiscountCapBP})
	}
	if p.CapacityBP < 0 {
		return coverage.Result{}, invalid("coverage: capacity %d bp", p.CapacityBP)
	}
	total.Mul(total, big.NewInt(p.CapacityBP))
	total.Quo(total, big.NewInt(shared.BasisPointsDenominator))
	avail, err := shared.NewQuantity(total)
	if err != nil {
		return coverage.Result{}, err
	}
	return coverage.Compute(coverage.Input{
		Reference: in.PriceAt(in.WindowStart), StressDropBP: p.StressDropBP, TargetBufferBP: p.TargetBufferBP, Available: avail, Positions: positions,
	})
}

// ---- fees and the book of a scenario (D-109) ----

// refAt is the price of pts in force at t: the last point at or before t, the first point before them all.
func refAt(pts []scenario.PricePoint, t time.Time) (shared.Price, error) {
	if len(pts) == 0 {
		return shared.Price{}, invalid("no price path")
	}
	i := sort.Search(len(pts), func(i int) bool { return pts[i].At.After(t) })
	return shared.ParsePrice(pts[max(i-1, 0)].Price)
}

// CommitmentFees is the sum, over the commitments of sc, of the commitment fee recorded at activation (D-17, FR-COM-10):
// fee bp x quantity x the reference price in force at the commitment's window start, rounded up to a micro-dollar. A
// scenario without commitments owes none. A nil scenario or an unparsable commitment is an error.
func CommitmentFees(sc *scenario.Scenario) (shared.Money, error) {
	if sc == nil {
		return shared.Money{}, invalid("nil scenario")
	}
	sum := new(big.Int)
	den := new(big.Int).Mul(big.NewInt(shared.BasisPointsDenominator), pow10(shared.QuantityDecimals))
	for _, a := range sc.Actions {
		if a.Kind != scenario.ActionPostCommitment {
			continue
		}
		q, err := shared.ParseQuantity(a.Quantity)
		if err != nil {
			return shared.Money{}, err
		}
		ref, err := refAt(sc.Prices[a.Asset], a.WindowStart)
		if err != nil {
			return shared.Money{}, err
		}
		n := new(big.Int).Mul(q.Units(), ref.Micros())
		n.Mul(n, big.NewInt(a.FeeBP))
		whole, rem := new(big.Int).QuoRem(n, den, new(big.Int))
		if rem.Sign() > 0 {
			whole.Add(whole, big.NewInt(1))
		}
		sum.Add(sum, whole)
	}
	return shared.NewMoney(sum)
}

// BookDebt is the total debt of the positions of sc in the asset of its first commitment (every position when it has no
// commitment): the denominator of the fees per dollar of debt across all borrowers (D-109 (1)).
func BookDebt(sc *scenario.Scenario) (shared.Money, error) {
	if sc == nil {
		return shared.Money{}, invalid("nil scenario")
	}
	asset := ""
	for _, a := range sc.Actions {
		if a.Kind == scenario.ActionPostCommitment {
			asset = a.Asset
			break
		}
	}
	sum := shared.ZeroMoney()
	for _, p := range sc.Positions {
		if asset != "" && p.Asset != asset {
			continue
		}
		d, err := shared.ParseMoney(p.Debt)
		if err != nil {
			return shared.Money{}, err
		}
		if sum, err = sum.Add(d); err != nil {
			return shared.Money{}, err
		}
	}
	return sum, nil
}

// ---- aggregation over scenarios (FR-BL-14, FR-BL-15, D-109) ----

// ScenarioCell is one scenario's contribution to one grid cell (a strategy at one lltvBoost, capacity and discount).
type ScenarioCell struct {
	Scenario string
	// BadDebt is the scenario's bad debt.
	BadDebt shared.Money
	// DebtRepaid is the denominator of the borrower cost: the debt repaid by the liquidations (for D the USDC paid).
	DebtRepaid shared.Money
	// DiscountCost is the borrower's discount cost: the penalty (baselines) or the discount captured by the providers (D).
	DiscountCost shared.Money
	// FillNotional is the base of the hedging cost (D: the fill notional).
	FillNotional shared.Money
	// Fees are the commitment fees paid in the scenario (zero for the baselines).
	Fees shared.Money
	// BookDebt is the debt of all borrowers of the asset's book, the denominator of the fees.
	BookDebt shared.Money
	// Unresolved and Exposure are the positions still above their LLTV at the open and their USD x hours.
	Unresolved int
	Exposure   shared.Money
	// WorstLTVOpenBP is the highest LTV at the Monday open among the unresolved positions (0 when none).
	WorstLTVOpenBP int64
	// FillCount is the number of settled legs of the scenario (D-140: the discount sweep table shows D's fills).
	FillCount int
}

// CellOf maps an Outcome and the facts of its book to a ScenarioCell. The worst LTV at the open is read from the
// unresolved positions of the per-position breakdown.
func CellOf(name string, o Outcome, fees, bookDebt shared.Money) (ScenarioCell, error) {
	if !fees.IsValid() || !bookDebt.IsValid() {
		return ScenarioCell{}, invalid("cell %q needs fees and a book debt", name)
	}
	var worst int64
	for _, p := range o.Positions {
		if p.Status == runner.PositionUnresolved {
			worst = max(worst, p.LTVAtOpenBP)
		}
	}
	return ScenarioCell{
		Scenario: name, BadDebt: o.BadDebt, DebtRepaid: o.DebtRepaid, DiscountCost: o.BorrowerLoss, FillNotional: o.FillNotional,
		Fees: fees, BookDebt: bookDebt, Unresolved: o.Unresolved, Exposure: o.UnresolvedExposure, WorstLTVOpenBP: worst, FillCount: o.FillCount,
	}, nil
}

// Totals aggregates the scenarios of one grid cell at one hedging cost.
type Totals struct {
	Scenarios int
	BadDebt   shared.Money
	// DebtRepaid, DiscountCost, FillNotional, Fees, BookDebt and Exposure are sums over the scenarios.
	DebtRepaid, DiscountCost, FillNotional, Fees, BookDebt, Exposure shared.Money
	Unresolved                                                       int
	// FillCount is the sum of the cells' settled legs (D-140).
	FillCount      int
	WorstLTVOpenBP int64
	// CostPerRepaidBP is floor(DiscountCost x 10000 / DebtRepaid) and FeesPerDebtBP is floor(Fees x 10000 / BookDebt),
	// each a sum over the run divided by a sum over the run (D-109); 0 when the denominator is 0.
	CostPerRepaidBP, FeesPerDebtBP int64
	// CostInclFeesBP is the borrower cost including fees: CostPerRepaidBP + FeesPerDebtBP.
	CostInclFeesBP int64
	// PnLExFees is the discount captured minus the hedging cost on fills (floor(FillNotional x hedge / 10000) per
	// scenario); PnL adds the fees.
	PnLExFees, PnL shared.Money
	// WorstScenarioPnL is the lowest per-scenario P&L including fees, and WorstScenario names that scenario ("" when none).
	WorstScenarioPnL shared.Money
	WorstScenario    string
}

func perTenThousand(num, den shared.Money) int64 {
	if !num.IsValid() || !den.IsValid() || den.Sign() <= 0 {
		return 0
	}
	n := new(big.Int).Mul(num.Micros(), big.NewInt(shared.BasisPointsDenominator))
	return n.Quo(n, den.Micros()).Int64()
}

// Aggregate sums cells and prices the provider P&L at the hedging cost hedge (FR-BL-14: the hedging cost only changes
// P&L, so the grid applies it here instead of re-running the facility).
func Aggregate(cells []ScenarioCell, hedge shared.BasisPoints) (Totals, error) {
	t := Totals{
		BadDebt: shared.ZeroMoney(), DebtRepaid: shared.ZeroMoney(), DiscountCost: shared.ZeroMoney(), FillNotional: shared.ZeroMoney(),
		Fees: shared.ZeroMoney(), BookDebt: shared.ZeroMoney(), Exposure: shared.ZeroMoney(), PnLExFees: shared.ZeroMoney(),
		PnL: shared.ZeroMoney(), WorstScenarioPnL: shared.ZeroMoney(),
	}
	for i, c := range cells {
		hedgeCost, err := c.FillNotional.ScaleBP(hedge, shared.RoundDown)
		if err != nil {
			return Totals{}, err
		}
		exFees, err := c.DiscountCost.Sub(hedgeCost)
		if err != nil {
			return Totals{}, err
		}
		withFees, err := exFees.Add(c.Fees)
		if err != nil {
			return Totals{}, err
		}
		for _, add := range []struct {
			dst *shared.Money
			v   shared.Money
		}{
			{&t.BadDebt, c.BadDebt}, {&t.DebtRepaid, c.DebtRepaid}, {&t.DiscountCost, c.DiscountCost}, {&t.FillNotional, c.FillNotional},
			{&t.Fees, c.Fees}, {&t.BookDebt, c.BookDebt}, {&t.Exposure, c.Exposure}, {&t.PnLExFees, exFees}, {&t.PnL, withFees},
		} {
			if *add.dst, err = add.dst.Add(add.v); err != nil {
				return Totals{}, err
			}
		}
		t.Unresolved += c.Unresolved
		t.FillCount += c.FillCount
		t.WorstLTVOpenBP = max(t.WorstLTVOpenBP, c.WorstLTVOpenBP)
		if i == 0 || withFees.Cmp(t.WorstScenarioPnL) < 0 {
			t.WorstScenarioPnL, t.WorstScenario = withFees, c.Scenario
		}
		t.Scenarios++
	}
	t.CostPerRepaidBP = perTenThousand(t.DiscountCost, t.DebtRepaid)
	t.FeesPerDebtBP = perTenThousand(t.Fees, t.BookDebt)
	t.CostInclFeesBP = t.CostPerRepaidBP + t.FeesPerDebtBP
	return t, nil
}

// LLTVBadDebt is the bad debt of one strategy at one swept LLTV, summed over every scenario of the run.
type LLTVBadDebt struct {
	LLTVBP  int64
	BadDebt shared.Money
}

// HighestZeroBadDebt is the highest swept LLTV L such that every swept LLTV at or below L has zero bad debt over the
// whole run (FR-BL-15 (3)); false when even the lowest has bad debt or there are no rows.
func HighestZeroBadDebt(rows []LLTVBadDebt) (int64, bool) {
	sorted := append([]LLTVBadDebt(nil), rows...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].LLTVBP < sorted[j].LLTVBP })
	var best int64
	for _, r := range sorted {
		if r.BadDebt.Sign() > 0 {
			break
		}
		best = r.LLTVBP
	}
	return best, best > 0
}

// Candidate is one lltvBoost and provider discount of one capacity level, over every scenario of the run. Cells are
// D+coverage's: the zero-bad-debt and provider P&L conditions are read from them. CostCells are D's cells at the same
// cell: the borrower-cost condition is read from them (FR-BL-15 (6), D-109). A nil CostCells means the cost is read
// from Cells.
type Candidate struct {
	LLTVBoostBP, DiscountBP int64
	Cells                   []ScenarioCell
	CostCells               []ScenarioCell
	// GateClosed is true when the coverage gate did not open (coverage at or above the minimum at the window start in every
	// scenario, D-130 (a)): such a candidate never qualifies, because the boost was not granted. The zero value is an open gate.
	GateClosed bool
}

func (c Candidate) costCells() []ScenarioCell {
	if c.CostCells != nil {
		return c.CostCells
	}
	return c.Cells
}

// HedgePnL is the aggregate provider P&L including fees at one hedging cost.
type HedgePnL struct {
	HedgeBP shared.BasisPoints
	PnL     shared.Money
}

// Headline is the summary cell of one capacity level (FR-BL-15 (6), D-109).
type Headline struct {
	CapacityBP int64
	// Achievable is false when no candidate qualifies ("not achievable").
	Achievable  bool
	LLTVBoostBP int64
	DiscountBP  int64
	// ABonusBP is A's bonus at that LLTV, LIF - 1 in basis points.
	ABonusBP int64
	// CostInclFeesBP is D's borrower cost including fees at the cell (the cost gate, D-109).
	CostInclFeesBP int64
	// PnLByHedge is the aggregate provider P&L including fees at each shown hedging cost.
	PnLByHedge []HedgePnL
	// PnLExFees is the aggregate P&L excluding fees at the gate hedging cost; WorstScenarioPnL the lowest single-scenario
	// P&L including fees at the same cost, named by WorstScenario.
	PnLExFees        shared.Money
	WorstScenarioPnL shared.Money
	WorstScenario    string
	// FeeDependent marks PnLExFees <= 0; Fragile marks a negative worst scenario. Neither empties the cell.
	FeeDependent, Fragile bool
}

// Qualification says which conditions of the headline a candidate fails (FR-BL-15 (6), D-109).
type Qualification struct {
	// BadDebt is true when the candidate has bad debt in some scenario.
	BadDebt bool
	// PnLNotPositive is true when the aggregate provider P&L at the gate hedging cost is not positive.
	PnLNotPositive bool
	// CostNotBelowBonus is true when the borrower cost including fees is not strictly below A's bonus.
	CostNotBelowBonus bool
	// NoScenarios is true when the candidate has no scenario to prove anything.
	NoScenarios bool
	// GateClosed is true when the coverage gate did not open (Candidate.GateClosed).
	GateClosed bool
	// ABonusBP is A's bonus at the candidate's lltvBoost.
	ABonusBP int64
	// Totals are D+coverage's (bad debt, P&L); CostTotals are D's (the borrower cost).
	Totals     Totals
	CostTotals Totals
}

// Qualifies is true when no condition fails.
func (q Qualification) Qualifies() bool {
	return !q.BadDebt && !q.PnLNotPositive && !q.CostNotBelowBonus && !q.NoScenarios && !q.GateClosed
}

// Evaluate checks the three headline conditions of c at the gate hedging cost.
func Evaluate(c Candidate, gate shared.BasisPoints) (Qualification, error) {
	boost, err := shared.NewBasisPoints(c.LLTVBoostBP)
	if err != nil {
		return Qualification{}, err
	}
	t, err := Aggregate(c.Cells, gate)
	if err != nil {
		return Qualification{}, err
	}
	ct, err := Aggregate(c.costCells(), gate)
	if err != nil {
		return Qualification{}, err
	}
	bonus := LIFBP(boost) - shared.BasisPointsDenominator
	return Qualification{
		BadDebt: t.BadDebt.Sign() > 0, PnLNotPositive: t.PnL.Sign() <= 0, CostNotBelowBonus: ct.CostInclFeesBP >= bonus,
		NoScenarios: len(c.Cells) == 0 || len(c.costCells()) == 0, GateClosed: c.GateClosed, ABonusBP: bonus, Totals: t, CostTotals: ct,
	}, nil
}

// SelectHeadline picks the headline of one capacity level: the highest lltvBoost at which D+coverage has zero bad
// debt over every scenario AND the aggregate provider P&L at the gate hedging cost is positive AND D's borrower
// cost including fees is strictly below A's bonus at that LLTV. Among the discounts that qualify at that lltvBoost the
// lowest is chosen (the cheapest for borrowers). The other hedging costs in hedges are shown, not gated (D-109). A
// candidate without scenarios, or whose coverage gate did not open (D-130 (1)), never qualifies. An empty hedge list is shared.ErrInvalidValue.
func SelectHeadline(capacityBP int64, cands []Candidate, hedges []shared.BasisPoints, gate shared.BasisPoints) (Headline, error) {
	if len(hedges) == 0 {
		return Headline{}, invalid("headline needs at least one hedging cost to show")
	}
	ordered := append([]Candidate(nil), cands...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].LLTVBoostBP != ordered[j].LLTVBoostBP {
			return ordered[i].LLTVBoostBP > ordered[j].LLTVBoostBP
		}
		return ordered[i].DiscountBP < ordered[j].DiscountBP
	})
	for _, c := range ordered {
		q, err := Evaluate(c, gate)
		if err != nil {
			return Headline{}, err
		}
		if !q.Qualifies() {
			continue
		}
		t := q.Totals
		h := Headline{
			CapacityBP: capacityBP, Achievable: true, LLTVBoostBP: c.LLTVBoostBP, DiscountBP: c.DiscountBP, ABonusBP: q.ABonusBP,
			CostInclFeesBP: q.CostTotals.CostInclFeesBP, PnLExFees: t.PnLExFees, WorstScenarioPnL: t.WorstScenarioPnL, WorstScenario: t.WorstScenario,
			FeeDependent: t.PnLExFees.Sign() <= 0, Fragile: t.WorstScenarioPnL.Sign() < 0,
		}
		for _, hedge := range hedges {
			at, err := Aggregate(c.Cells, hedge)
			if err != nil {
				return Headline{}, err
			}
			h.PnLByHedge = append(h.PnLByHedge, HedgePnL{HedgeBP: hedge, PnL: at.PnL})
		}
		return h, nil
	}
	return Headline{CapacityBP: capacityBP}, nil
}
