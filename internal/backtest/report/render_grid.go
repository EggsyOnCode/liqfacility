package report

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Headings of the six sections of FR-BL-15, in the SRS order.
const (
	headBorrowerCost = "## 1. Borrower cost per dollar repaid"
	headExposure     = "## 2. Unresolved exposure and worst LTV at the open"
	headZeroBadDebt  = "## 3. Highest LLTV with zero bad debt"
	headProviderPnL  = "## 4. Provider P&L after hedging"
	headCoverage     = "## 5. Coverage and residual risk"
	headSummary      = "## 6. Summary: headline result"
)

// PnLCell renders a provider P&L amount truncated toward zero to cents and flags every negative amount with " [NEG]",
// including a negative amount that truncates to 0.00 (shown as -0.00) (FR-BL-15 (4)).
func PnLCell(m shared.Money) string {
	s := usd(m)
	if m.IsValid() && m.Sign() < 0 {
		if !strings.HasPrefix(s, "-") {
			s = "-" + s
		}
		return s + " [NEG]"
	}
	return s
}

// pct renders basis points as a percentage: 7500 as "75%", 7550 as "75.50%".
func pct(bp int) string {
	if bp%100 == 0 {
		return fmt.Sprintf("%d%%", bp/100)
	}
	return fmt.Sprintf("%d.%02d%%", bp/100, bp%100)
}

// agg aggregates cells at a hedging cost; an arithmetic failure is kept in b.err and fails Generate.
func (b *bench) agg(cells []baselines.ScenarioCell, hedge int) baselines.Totals {
	bp, err := shared.NewBasisPoints(int64(hedge))
	if err == nil {
		var t baselines.Totals
		if t, err = baselines.Aggregate(cells, bp); err == nil {
			return t
		}
	}
	if b.err == nil {
		b.err = err
	}
	return baselines.Totals{}
}

// unitIdx is the index of the 1x multiplier in the impact sweep (the first when there is none).
func (b *bench) unitIdx() int {
	for i, m := range b.sweep {
		if m.Permille() == 1000 {
			return i
		}
	}
	return 0
}

// refCell is the capacity and discount index the single-cell tables use: 25% and 500 bp when swept, else the last value.
func (b *bench) refCell() (capIdx, discIdx int) {
	bt := b.cfg.Backtest
	return indexOr(bt.CapacitySweepBP, 2500), indexOr(bt.DiscountSweepBP, 500)
}

func indexOr(vs []int, want int) int {
	for i, v := range vs {
		if v == want {
			return i
		}
	}
	return len(vs) - 1
}

// baseCells collects the cells of baseline s at impact m and lltvBoost index bi over the scenarios where it ran.
func baseCells(runs []*gridRes, s, m, bi int) []baselines.ScenarioCell {
	var out []baselines.ScenarioCell
	for _, g := range runs {
		if r := g.boosts[bi].base[m][s]; r.ok {
			out = append(out, r.cell)
		}
	}
	return out
}

// facCells collects the cells of D (or D+coverage at a stress level) at one capacity and discount over the scenarios where the
// facility ran.
func facCells(runs []*gridRes, k facKind, bi, c, di int) []baselines.ScenarioCell {
	var out []baselines.ScenarioCell
	for _, g := range runs {
		r := g.boosts[bi].d[c][di]
		if k.coverage {
			r = g.boosts[bi].dcov[k.stress][c][di]
		}
		if r.ok {
			out = append(out, r.cell)
		}
	}
	return out
}

func nonNil(c []baselines.ScenarioCell) []baselines.ScenarioCell {
	if c == nil {
		return []baselines.ScenarioCell{}
	}
	return c
}

// strategyRow is one row of a per-strategy table: a label, an impact column and a cell source per lltvBoost index.
type strategyRow struct {
	label, impact string
	cells         func(bi int) []baselines.ScenarioCell
}

// strategyRows are the baselines at every impact multiplier, then D and D+coverage at the reference capacity and discount
// (impact never changes the facility, so one row each).
func (b *bench) strategyRows(runs []*gridRes) []strategyRow {
	var rows []strategyRow
	for s, strat := range baselineStrategies {
		for m, mult := range b.sweep {
			s, m := s, m
			rows = append(rows, strategyRow{strat.Label(), mult.String(), func(bi int) []baselines.ScenarioCell { return baseCells(runs, s, m, bi) }})
		}
	}
	c, di := b.refCell()
	for _, k := range b.facKinds() {
		k := k
		rows = append(rows, strategyRow{k.label, "n/a", func(bi int) []baselines.ScenarioCell { return facCells(runs, k, bi, c, di) }})
	}
	return rows
}

func (b *bench) boostHeader(first ...string) []string {
	h := append([]string{}, first...)
	for _, v := range b.cfg.Backtest.LLTVBoostSweepBP {
		h = append(h, "lltvBoost "+pct(v))
	}
	return h
}

func (b *bench) gridSections(d *doc) {
	runs := b.gridRuns()
	b.gridIntro(d, runs)
	b.section1(d, runs)
	b.section2(d, runs)
	b.section3(d, runs)
	b.section4(d, runs)
	b.section5(d, runs)
	b.section6(d, runs)
}

func (b *bench) gridIntro(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	c, di := b.refCell()
	kinds := map[runKind]int{}
	for _, g := range runs {
		kinds[g.kind]++
	}
	d.line("The benchmark grid (FR-BL-14, D-108) runs strategies A, A-partial, B, C, E, D and D+coverage over lltvBoost %s with lltvBase %s fixed (the book of each lltvBoost is spread evenly from lltvBoost - %d bp to lltvBoost, FR-BL-12), committed capacity %s of the asset's total collateral (levels from 75%% are labelled capital-heavy, D-130), provider discount %s bp, hedging cost %s bp of seized value and impact multipliers %s, on %d stressed weekend names, %d stressed weeknight names and %d synthetic shocks (downside-only stress, D-99; stylized positions, not measured). Grid: %s.",
		pctList(bt.LLTVBoostSweepBP), pct(bt.LLTVBaseBP), bt.LLTVSweepSpreadBP, capList(bt.CapacitySweepBP), intList(bt.DiscountSweepBP), intList(bt.HedgeCostSweepBP),
		multiplierList(b), kinds[kindWeekend], kinds[kindWeeknight], kinds[kindShock], b.opts.Grid)
	d.blank()
	d.line("D+coverage (FR-BL-13) is the facility with the coverage gate. At the window start the benchmark computes the asset's coverage with coverage.Compute: committed capacity is the capacity share of the asset's total collateral, the positions carry the liquidation threshold lltvBoost and the market's discount cap (10000 - (lltvBoost - %d bp) - 1 bp at most, D-106), and the stress drop is the asset's calibrated drop (1.5 x its worst observed downside closure move, floored at 5%%; table below) or the %d bp sensitivity, both reported everywhere the stress level matters (D+coverage rows are labelled with the stress level). Coverage at or above %d bp lets the book sit up to lltvBoost, so D+coverage is D. Below it, debts above lltvBase x collateral value at the window start are cut to it (as in Baseline C) and the facility is replayed on the cut book. The liquidation threshold is lltvBoost in both cases. A level counts as having opened the gate only if coverage is at or above the minimum at the window start in every scenario of the run (D-130); otherwise some scenarios would run capped at lltvBase and the boost would not have been tested throughout.",
		b.cfg.Liquidation.TargetBufferBP, b.cfg.Coverage.StressDropBP, b.cfg.Coverage.MinRatioBP)
	d.blank()
	d.line("Parameters that do not change a strategy's mechanics are applied without re-running it: the impact multiplier never re-runs D or D+coverage (the facility has no impact model) and the hedging cost only changes provider P&L. Single-cell tables use the reference cell of capacity %s and discount %d bp; the baselines do not depend on capacity or discount. Cost and exposure figures aggregate every scenario of the run (sum over sum); n/a means the strategy could not run on any scenario.",
		pct(bt.CapacitySweepBP[c]), bt.DiscountSweepBP[di])
	d.blank()
	b.calibrationTable(d)
}

func pctList(vs []int) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = pct(v)
	}
	return strings.Join(parts, ", ")
}

func intList(vs []int) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}

// ---- 1 ----

func (b *bench) section1(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	d.line(headBorrowerCost)
	d.blank()
	d.line("Borrower cost per dollar of debt repaid, in bp: the penalty over the debt repaid for A, A-partial, C and E, the penalty plus slippage for B, and the discount captured by the providers over the USDC paid for D and D+coverage. A's bonus is Morpho's liquidation incentive minus 1 at that LLTV.")
	d.blank()
	d.header(b.boostHeader("Strategy", "Impact")...)
	bonus := []string{"A's bonus (bp)", "-"}
	for _, v := range bt.LLTVBoostSweepBP {
		bonus = append(bonus, strconv.FormatInt(aBonus(v), 10))
	}
	d.row(bonus...)
	for _, r := range b.strategyRows(runs) {
		row := []string{r.label, r.impact}
		for bi := range bt.LLTVBoostSweepBP {
			t := b.agg(r.cells(bi), 0)
			switch {
			case t.Scenarios == 0:
				row = append(row, "n/a")
			case t.DebtRepaid.Sign() == 0:
				row = append(row, "-")
			default:
				row = append(row, strconv.FormatInt(t.CostPerRepaidBP, 10))
			}
		}
		d.row(row...)
	}
	d.blank()
	c, di := b.refCell()
	d.line("Facility borrower cost at the reference cell (capacity %s, discount %d bp): the commitment fees per dollar of debt across all borrowers of the market sit beside the per-fill discount cost; a headline cell is valid only if the cost including fees is below A's bonus (D-109).", pct(bt.CapacitySweepBP[c]), bt.DiscountSweepBP[di])
	d.blank()
	d.header("Strategy", "lltvBoost", "Discount cost per $ repaid (bp)", "Commitment fees per $ of debt (bp)", "Borrower cost including fees (bp)", "A's bonus (bp)")
	for _, k := range b.facKinds() {
		label := k.label
		for bi, v := range bt.LLTVBoostSweepBP {
			t := b.agg(facCells(runs, k, bi, c, di), 0)
			if t.Scenarios == 0 {
				d.row(label, pct(v), "n/a", "n/a", "n/a", strconv.FormatInt(aBonus(v), 10))
				continue
			}
			d.row(label, pct(v), strconv.FormatInt(t.CostPerRepaidBP, 10), strconv.FormatInt(t.FeesPerDebtBP, 10), strconv.FormatInt(t.CostInclFeesBP, 10), strconv.FormatInt(aBonus(v), 10))
		}
	}
	d.blank()
	d.line("Facility borrower cost including fees (bp) over the whole grid, one column per capacity and discount (capacity/discount):")
	d.blank()
	head := []string{"Strategy", "lltvBoost"}
	for _, cp := range bt.CapacitySweepBP {
		for _, ds := range bt.DiscountSweepBP {
			head = append(head, fmt.Sprintf("%s / %d bp", capLabel(cp), ds))
		}
	}
	d.header(head...)
	for _, k := range b.facKinds() {
		label := k.label
		for bi, v := range bt.LLTVBoostSweepBP {
			row := []string{label, pct(v)}
			for ci := range bt.CapacitySweepBP {
				for dj := range bt.DiscountSweepBP {
					t := b.agg(facCells(runs, k, bi, ci, dj), 0)
					if t.Scenarios == 0 {
						row = append(row, "n/a")
					} else {
						row = append(row, strconv.FormatInt(t.CostInclFeesBP, 10))
					}
				}
			}
			d.row(row...)
		}
	}
	d.blank()
}

// aBonus is A's bonus at an LLTV in bp: Morpho's liquidation incentive factor minus 1.
func aBonus(lltv int) int64 {
	bp, err := shared.NewBasisPoints(int64(lltv))
	if err != nil {
		return 0
	}
	return baselines.LIFBP(bp) - shared.BasisPointsDenominator
}

// ---- 2 ----

func (b *bench) section2(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	d.line(headExposure)
	d.blank()
	d.line("Unresolved exposure (USD-h): the debt of each position still above its LLTV at the Monday open times the hours from when it first became liquidatable to the open, summed over the run (D-97). Worst LTV at the open (bp): the highest LTV at the open among the unresolved positions of any scenario (0 when none; PROVISIONAL D-122).")
	d.blank()
	d.line("Unresolved exposure (USD-h):")
	d.blank()
	d.header(b.boostHeader("Strategy", "Impact")...)
	rows := b.strategyRows(runs)
	for _, r := range rows {
		row := []string{r.label, r.impact}
		for bi := range bt.LLTVBoostSweepBP {
			if t := b.agg(r.cells(bi), 0); t.Scenarios == 0 {
				row = append(row, "n/a")
			} else {
				row = append(row, usd(t.Exposure))
			}
		}
		d.row(row...)
	}
	d.blank()
	d.line("Worst LTV at the open (bp):")
	d.blank()
	d.header(b.boostHeader("Strategy", "Impact")...)
	for _, r := range rows {
		row := []string{r.label, r.impact}
		for bi := range bt.LLTVBoostSweepBP {
			if t := b.agg(r.cells(bi), 0); t.Scenarios == 0 {
				row = append(row, "n/a")
			} else {
				row = append(row, strconv.FormatInt(t.WorstLTVOpenBP, 10))
			}
		}
		d.row(row...)
	}
	d.blank()
}

// ---- 3 ----

func (b *bench) section3(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	_, di := b.refCell()
	d.line(headZeroBadDebt)
	d.blank()
	d.line("The highest swept lltvBoost such that it and every lower swept lltvBoost have zero bad debt (zero over every scenario of the run), per strategy and capacity level. The baselines do not depend on the capacity, so their cells repeat; D and D+coverage are read at the %d bp reference discount. \"none\" means bad debt already at the lowest lltvBoost.", bt.DiscountSweepBP[di])
	d.blank()
	head := []string{"Strategy", "Impact"}
	for _, cp := range bt.CapacitySweepBP {
		head = append(head, "Capacity "+capLabel(cp))
	}
	d.header(head...)
	for _, r := range b.strategyRowsByCapacity(runs, di) {
		row := []string{r.label, r.impact}
		for ci := range bt.CapacitySweepBP {
			row = append(row, b.highestZero(r.cells(ci), bt.LLTVBoostSweepBP))
		}
		d.row(row...)
	}
	d.blank()
}

// capRow is one row of the per-capacity table: cells(ci) gives, per lltvBoost index, the scenario cells at capacity ci.
type capRow struct {
	label, impact string
	cells         func(ci int) func(bi int) []baselines.ScenarioCell
}

func (b *bench) strategyRowsByCapacity(runs []*gridRes, di int) []capRow {
	var rows []capRow
	for s, strat := range baselineStrategies {
		for m, mult := range b.sweep {
			s, m := s, m
			rows = append(rows, capRow{strat.Label(), mult.String(), func(int) func(int) []baselines.ScenarioCell {
				return func(bi int) []baselines.ScenarioCell { return baseCells(runs, s, m, bi) }
			}})
		}
	}
	for _, k := range b.facKinds() {
		k := k
		rows = append(rows, capRow{k.label, "n/a", func(ci int) func(int) []baselines.ScenarioCell {
			return func(bi int) []baselines.ScenarioCell { return facCells(runs, k, bi, ci, di) }
		}})
	}
	return rows
}

// highestZero renders the highest zero-bad-debt lltvBoost of a strategy at one capacity level.
func (b *bench) highestZero(cells func(bi int) []baselines.ScenarioCell, boosts []int) string {
	rows := make([]baselines.LLTVBadDebt, 0, len(boosts))
	for bi, v := range boosts {
		t := b.agg(cells(bi), 0)
		if t.Scenarios == 0 {
			return "n/a"
		}
		rows = append(rows, baselines.LLTVBadDebt{LLTVBP: int64(v), BadDebt: t.BadDebt})
	}
	if best, ok := baselines.HighestZeroBadDebt(rows); ok {
		return pct(int(best))
	}
	return "none"
}

// ---- 4 ----

func (b *bench) section4(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	d.line(headProviderPnL)
	d.blank()
	d.line("Aggregate provider P&L in USD over every scenario of the run, per discount and hedging cost (bp of seized value, applied to the fill notional). For D and D+coverage the first table includes the commitment fees providers earn whether or not their capacity is used, the second excludes them (discount captured minus hedging cost, on fills only). Every negative cell is flagged [NEG].")
	d.blank()
	for _, withFees := range []bool{true, false} {
		if withFees {
			d.line("Facility providers, including fees:")
		} else {
			d.line("Facility providers, excluding fees:")
		}
		d.blank()
		head := []string{"Strategy", "lltvBoost", "Capacity"}
		for _, ds := range bt.DiscountSweepBP {
			for _, h := range bt.HedgeCostSweepBP {
				head = append(head, fmt.Sprintf("%d bp discount, %d bp hedging", ds, h))
			}
		}
		d.header(head...)
		for _, k := range b.facKinds() {
			label := k.label
			for bi, v := range bt.LLTVBoostSweepBP {
				for ci, cp := range bt.CapacitySweepBP {
					row := []string{label, pct(v), capLabel(cp)}
					for dj := range bt.DiscountSweepBP {
						cells := facCells(runs, k, bi, ci, dj)
						for _, h := range bt.HedgeCostSweepBP {
							t := b.agg(cells, h)
							switch {
							case t.Scenarios == 0:
								row = append(row, "n/a")
							case withFees:
								row = append(row, PnLCell(t.PnL))
							default:
								row = append(row, PnLCell(t.PnLExFees))
							}
						}
					}
					d.row(row...)
				}
			}
		}
		d.blank()
	}
	d.line("Baseline liquidators (the bonus replaces the discount; impact 1x), aggregate P&L after hedging:")
	d.blank()
	head := []string{"Strategy", "lltvBoost"}
	for _, h := range b.hedges {
		head = append(head, fmt.Sprintf("%d bp hedging", h.Value()))
	}
	d.header(head...)
	for s, strat := range baselineStrategies {
		for bi, v := range bt.LLTVBoostSweepBP {
			row := []string{strat.Label(), pct(v)}
			for h := range b.hedges {
				sum, any := shared.ZeroMoney(), false
				for _, g := range runs {
					if g.boosts[bi].base[b.unitIdx()][s].ok {
						var err error
						if sum, err = sum.Add(g.boosts[bi].basePnL[h][s]); err != nil && b.err == nil {
							b.err = err
						}
						any = true
					}
				}
				if any {
					row = append(row, PnLCell(sum))
				} else {
					row = append(row, "n/a")
				}
			}
			d.row(row...)
		}
	}
	d.blank()
}

// ---- 5 ----

func (b *bench) section5(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	_, di := b.refCell()
	minBP := b.cfg.Coverage.MinRatioBP
	d.line(headCoverage)
	d.blank()
	d.line("Coverage per weekend and asset (FR-COV-01): committed capacity over the stress sale at the window start, in bp, at capacity %s (a * marks a value below the minimum of %d bp, where D+coverage caps the book at lltvBase). Each scenario is one closure of one asset. One table per stress level: the asset's calibrated drop (table in the introduction) and the %s sensitivity.", strings.ReplaceAll(capList(bt.CapacitySweepBP), ", ", " / "), minBP, pct(b.cfg.Coverage.StressDropBP))
	d.blank()
	for st, name := range b.stressNames() {
		d.line("Coverage at the %s stress:", name)
		d.blank()
		d.header(b.boostHeader("Scenario")...)
		for _, g := range runs {
			row := []string{g.name}
			for bi := range bt.LLTVBoostSweepBP {
				parts := make([]string, len(bt.CapacitySweepBP))
				for ci, c := range g.boosts[bi].cov[st] {
					parts[ci] = strconv.FormatInt(c.bp, 10)
					if !c.covered {
						parts[ci] += "*"
					}
				}
				row = append(row, strings.Join(parts, " / "))
			}
			d.row(row...)
		}
		d.blank()
	}
	d.line("Residual risk of existing boost positions (FR-COV-09): the gate limits new risk only, so on the scenarios where coverage fell below the minimum the positions opened while coverage was valid stay at their boost LTV. The first three result columns replay D on that uncapped boost book with the liquidation threshold lltvBoost (the %d bp reference discount); the last three show D+coverage on the same scenarios, where the book was cut to lltvBase. Bad debt in USD, unresolved exposure in USD-h, worst LTV at the open in bp (the highest among unresolved positions). One row per stress level.", bt.DiscountSweepBP[di])
	d.blank()
	d.header("lltvBoost", "Capacity", "Stress", "Scenarios below the minimum", "Bad debt (USD)", "Unresolved exposure (USD-h)", "Worst LTV at the open (bp)", "D+coverage bad debt (USD)", "D+coverage unresolved exposure (USD-h)", "D+coverage worst LTV at the open (bp)")
	for bi, v := range bt.LLTVBoostSweepBP {
		for ci, cp := range bt.CapacitySweepBP {
			for st, name := range b.stressNames() {
				var low, lowCov []baselines.ScenarioCell
				for _, g := range runs {
					br := g.boosts[bi]
					if br.cov[st][ci].covered || !br.d[ci][di].ok {
						continue
					}
					low, lowCov = append(low, br.d[ci][di].cell), append(lowCov, br.dcov[st][ci][di].cell)
				}
				if len(low) == 0 {
					d.row(pct(v), capLabel(cp), name, "0", "-", "-", "-", "-", "-", "-")
					continue
				}
				u, c := b.agg(low, 0), b.agg(lowCov, 0)
				d.row(pct(v), capLabel(cp), name, strconv.Itoa(len(low)), usd(u.BadDebt), usd(u.Exposure), strconv.FormatInt(u.WorstLTVOpenBP, 10),
					usd(c.BadDebt), usd(c.Exposure), strconv.FormatInt(c.WorstLTVOpenBP, 10))
			}
		}
	}
	d.blank()
}

// ---- 6 ----

// shownHedges are the hedging costs shown beside the headline: the sweep plus the gate (D-109), ascending.
func (b *bench) shownHedges() []int {
	seen := map[int]bool{gateHedgeBP: true}
	out := []int{gateHedgeBP}
	for _, h := range b.cfg.Backtest.HedgeCostSweepBP {
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	sort.Ints(out)
	return out
}

// hedgeArgs are the shown hedging costs and the gate hedging cost as basis points.
func (b *bench) hedgeArgs() ([]shared.BasisPoints, shared.BasisPoints) {
	shown := b.shownHedges()
	bps := make([]shared.BasisPoints, len(shown))
	for i, h := range shown {
		bps[i], _ = shared.NewBasisPoints(int64(h))
	}
	gate, _ := shared.NewBasisPoints(gateHedgeBP)
	return bps, gate
}

// gateState counts, at lltvBoost bi, stress level st and capacity ci, the scenarios where the facility ran and among them
// those where coverage was at or above the minimum at the window start (D-130 (a)).
func gateState(runs []*gridRes, bi, st, ci int) (opened, scenarios int) {
	for _, g := range runs {
		br := g.boosts[bi]
		if len(br.d[ci]) == 0 || !br.d[ci][0].ok {
			continue
		}
		scenarios++
		if br.cov[st][ci].covered {
			opened++
		}
	}
	return opened, scenarios
}

// candidates are the headline candidates of one lltvBoost, stress level and capacity level, one per discount; the gate state
// is carried on each (D-130 (1)).
func (b *bench) candidates(runs []*gridRes, bi, st, ci int) []baselines.Candidate {
	bt := b.cfg.Backtest
	opened, scenarios := gateState(runs, bi, st, ci)
	closed := scenarios == 0 || opened != scenarios
	dcov, plain := b.facKinds()[1+st], b.facKinds()[0]
	cands := make([]baselines.Candidate, 0, len(bt.DiscountSweepBP))
	for dj, ds := range bt.DiscountSweepBP {
		cands = append(cands, baselines.Candidate{
			LLTVBoostBP: int64(bt.LLTVBoostSweepBP[bi]), DiscountBP: int64(ds), Cells: facCells(runs, dcov, bi, ci, dj),
			CostCells: nonNil(facCells(runs, plain, bi, ci, dj)), GateClosed: closed,
		})
	}
	return cands
}

func (b *bench) section6(d *doc, runs []*gridRes) {
	d.line(headSummary)
	d.blank()
	d.line("The headline of the benchmark is the required capacity: for each lltvBoost, how much committed capacity the facility needs before that lltvBoost is safe and affordable. A cell counts only if the coverage gate actually opened at that capacity (D-130): without the gate the book runs capped at lltvBase and a result says nothing about the boost. Subsections: required capacity, the same search per capacity level, the analytic model against the simulation, the 1 - d line and the method.")
	d.blank()
	b.requiredCapacity(d, runs)
	b.headlineByLevel(d, runs)
	b.analyticSection(d, runs)
	b.healthLine(d)
	b.methodSection(d, runs)
}

// headlineByLevel is the per-capacity-level table kept below the required capacity table (D-130 (e)): a cell counts only if
// the gate opened.
func (b *bench) headlineByLevel(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	shown := b.shownHedges()
	bps, gate := b.hedgeArgs()
	d.line(hByLevel)
	d.blank()
	d.line("For each capacity level and stress level, the highest lltvBoost at which the coverage gate opened (coverage at or above the minimum at the window start in every scenario) AND D+coverage has zero bad debt over every scenario AND the aggregate provider P&L after hedging is positive at %d bp hedging (the other hedging costs are shown beside it, not gated; D-109) AND D's own borrower cost including fees, read from D's cells at the same capacity, discount and lltvBoost, not D+coverage's (discount cost per dollar repaid plus commitment fees per dollar of debt, each aggregated over the run) is below A's bonus (LIF - 1 at that LLTV). Among the discounts that qualify at that lltvBoost the lowest is shown (PROVISIONAL D-122). The cell prints the P&L excluding fees and the worst single-scenario P&L (including fees, %d bp); it is marked fee-dependent when the P&L excluding fees is zero or negative and fragile when the worst scenario is negative; a mark never empties the cell. \"not achievable: coverage gate never opened\" means the gate did not open at any swept lltvBoost, so no cell can count; \"not achievable\" means the gate opened somewhere but no lltvBoost qualifies at any swept discount.", gateHedgeBP, gateHedgeBP)
	d.blank()
	head := []string{"Capacity", "Stress", "Headline lltvBoost", "Discount (bp)", "A's bonus (bp)", "Borrower cost incl. fees (bp)"}
	for _, h := range shown {
		head = append(head, fmt.Sprintf("Provider P&L %d bp", h))
	}
	head = append(head, fmt.Sprintf("P&L excl. fees (%d bp)", gateHedgeBP), fmt.Sprintf("Worst scenario P&L (%d bp)", gateHedgeBP), "Marks")
	d.header(head...)
	for ci, cp := range bt.CapacitySweepBP {
		for st, name := range b.stressNames() {
			var cands []baselines.Candidate
			anyOpen := false
			for bi := range bt.LLTVBoostSweepBP {
				cs := b.candidates(runs, bi, st, ci)
				anyOpen = anyOpen || (len(cs) > 0 && !cs[0].GateClosed)
				cands = append(cands, cs...)
			}
			h, err := baselines.SelectHeadline(int64(cp), cands, bps, gate)
			if err != nil && b.err == nil {
				b.err = err
			}
			if !h.Achievable {
				verdict := "not achievable"
				if !anyOpen {
					verdict = "not achievable: coverage gate never opened"
				}
				row := []string{capLabel(cp), name, verdict}
				for len(row) < len(head) {
					row = append(row, "-")
				}
				d.row(row...)
				continue
			}
			row := []string{capLabel(cp), name, pct(int(h.LLTVBoostBP)), strconv.FormatInt(h.DiscountBP, 10), strconv.FormatInt(h.ABonusBP, 10), strconv.FormatInt(h.CostInclFeesBP, 10)}
			for _, p := range h.PnLByHedge {
				row = append(row, PnLCell(p.PnL))
			}
			row = append(row, PnLCell(h.PnLExFees), PnLCell(h.WorstScenarioPnL)+" ("+h.WorstScenario+")", marksOf(h))
			d.row(row...)
		}
	}
	d.blank()
	b.qualificationMatrix(d, runs, gate)
}

func marksOf(h baselines.Headline) string {
	var marks []string
	if h.FeeDependent {
		marks = append(marks, "fee-dependent")
	}
	if h.Fragile {
		marks = append(marks, "fragile")
	}
	if len(marks) == 0 {
		return "-"
	}
	return strings.Join(marks, ", ")
}

// qualificationMatrix lists, per lltvBoost, stress level and capacity, the gate and why each discount qualifies or not (a
// list, not a table).
func (b *bench) qualificationMatrix(d *doc, runs []*gridRes, gate shared.BasisPoints) {
	bt := b.cfg.Backtest
	d.line("Why each cell qualifies or not, per discount (gate = the coverage gate did not open in every scenario, with the number of scenarios where it did; bad debt = bad debt in some scenario; P&L = aggregate provider P&L at %d bp not positive; cost = borrower cost including fees not below A's bonus):", gateHedgeBP)
	d.blank()
	for bi, v := range bt.LLTVBoostSweepBP {
		for ci, cp := range bt.CapacitySweepBP {
			for st, name := range b.stressNames() {
				opened, scenarios := gateState(runs, bi, st, ci)
				cands := b.candidates(runs, bi, st, ci)
				parts := make([]string, 0, len(cands))
				for _, c := range cands {
					q, err := baselines.Evaluate(c, gate)
					if err != nil && b.err == nil {
						b.err = err
					}
					parts = append(parts, fmt.Sprintf("%d bp: %s", c.DiscountBP, reasons(q)))
				}
				d.line("- lltvBoost %s, capacity %s, %s stress: gate open in %d of %d scenarios; %s", pct(v), capLabel(cp), name, opened, scenarios, strings.Join(parts, "; "))
			}
		}
	}
	d.blank()
}

func reasons(q baselines.Qualification) string {
	if q.NoScenarios {
		return "n/a"
	}
	var r []string
	if q.GateClosed {
		r = append(r, "gate")
	}
	if q.BadDebt {
		r = append(r, "bad debt")
	}
	if q.PnLNotPositive {
		r = append(r, "P&L")
	}
	if q.CostNotBelowBonus {
		r = append(r, "cost")
	}
	if len(r) == 0 {
		return "ok"
	}
	return strings.Join(r, "+")
}
