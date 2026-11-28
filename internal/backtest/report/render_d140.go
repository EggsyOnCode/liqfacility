package report

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
)

// D-140 report additions: the executive summary at the top, the real-closure bad-debt statement, section 3 (bad debt, in place
// of the removed "highest LLTV with zero bad debt" table) and the discount sweep table.

// byKind keeps the grid runs of the given kinds.
func byKind(runs []*gridRes, kinds ...runKind) []*gridRes {
	var out []*gridRes
	for _, g := range runs {
		for _, k := range kinds {
			if g.kind == k {
				out = append(out, g)
				break
			}
		}
	}
	return out
}

// refBoost is the index of the lltvBoost the single-LLTV tables use: lltvBase (the book at the default market LLTV) when swept, else the last.
func (b *bench) refBoost() int {
	return indexOr(b.cfg.Backtest.LLTVBoostSweepBP, b.cfg.Backtest.LLTVBaseBP)
}

// badCell is one grid cell (a strategy at an lltvBoost, impact, capacity and discount) with bad debt.
type badCell struct {
	label string
	boost int
	where string
	total baselines.Totals
}

// realBadDebt scans every grid cell of the real closures (weekends and weeknights): the baselines at every impact multiplier and
// lltvBoost, D and D+coverage at every capacity and discount. It returns the cells checked and the cells with bad debt.
func (b *bench) realBadDebt(runs []*gridRes) (checked int, bad []badCell) {
	bt := b.cfg.Backtest
	real := byKind(runs, kindWeekend, kindWeeknight)
	for bi, v := range bt.LLTVBoostSweepBP {
		for s, strat := range baselineStrategies {
			for m, mult := range b.sweep {
				t := b.agg(baseCells(real, s, m, bi), 0)
				if t.Scenarios == 0 {
					continue
				}
				checked++
				if t.BadDebt.Sign() > 0 {
					bad = append(bad, badCell{strat.Label(), v, "impact " + mult.String(), t})
				}
			}
		}
		for _, k := range b.facKinds() {
			for ci, cp := range bt.CapacitySweepBP {
				for di, ds := range bt.DiscountSweepBP {
					t := b.agg(facCells(real, k, bi, ci, di), 0)
					if t.Scenarios == 0 {
						continue
					}
					checked++
					if t.BadDebt.Sign() > 0 {
						bad = append(bad, badCell{k.label, v, fmt.Sprintf("capacity %s, discount %d bp", capLabel(cp), ds), t})
					}
				}
			}
		}
	}
	return checked, bad
}

// realClosureStatement states, from the run, whether the real closures produced bad debt (D-140).
func (b *bench) realClosureStatement(runs []*gridRes) string {
	real := byKind(runs, kindWeekend, kindWeeknight)
	w, n := len(byKind(runs, kindWeekend)), len(byKind(runs, kindWeeknight))
	checked, bad := b.realBadDebt(runs)
	bt := b.cfg.Backtest
	if len(real) == 0 || checked == 0 {
		return "This run has no real closure with a result, so no statement about real closures is made."
	}
	if len(bad) == 0 {
		return fmt.Sprintf("Real closures (%d weekends and %d weeknights) produced zero bad debt for all strategies at all swept LLTVs (lltvBoost %s): none of the %d strategy cells checked, over every impact multiplier, capacity and discount, has bad debt.",
			w, n, pctList(bt.LLTVBoostSweepBP), checked)
	}
	byLabel := map[string][]string{}
	worst := map[string]badCell{}
	var order []string
	for _, c := range bad {
		if _, ok := byLabel[c.label]; !ok {
			order = append(order, c.label)
		}
		byLabel[c.label] = append(byLabel[c.label], pct(c.boost))
		if w, ok := worst[c.label]; !ok || c.total.BadDebt.Cmp(w.total.BadDebt) > 0 {
			worst[c.label] = c
		}
	}
	parts := make([]string, 0, len(order))
	for _, l := range order {
		w := worst[l]
		parts = append(parts, fmt.Sprintf("%s (lltvBoost %s; at most %s USD, at %s, lltvBoost %s)", l, strings.Join(uniq(byLabel[l]), ", "), usd(w.total.BadDebt), w.where, pct(w.boost)))
	}
	return fmt.Sprintf("Real closures (%d weekends and %d weeknights) did NOT produce zero bad debt for all strategies at all swept LLTVs: %d of %d strategy cells checked (over every impact multiplier, capacity and discount) have bad debt, namely %s; every other cell is zero.",
		w, n, len(bad), checked, strings.Join(parts, "; "))
}

func uniq(vs []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range vs {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// requiredShort is a required-capacity cell for the executive summary: the capacity level and the marks, or "not achievable".
func requiredShort(rc baselines.RequiredCapacity) string {
	if !rc.Achievable {
		return "not achievable"
	}
	s := capLabel(int(rc.CapacityBP))
	if m := marksOf(rc.Headline); m != "-" {
		s += ", " + m
	}
	return s
}

// execSummary is the short summary at the very top of the report (D-140). Only the grid runs feed it; a grid-only or empty run prints nothing.
func (b *bench) execSummary(d *doc) {
	runs := b.gridRuns()
	if len(runs) == 0 {
		return
	}
	bt := b.cfg.Backtest
	bi := b.refBoost()
	c, di := b.refCell()
	d.line("## Executive summary")
	d.blank()
	d.line("%s The required-capacity table below is a stress result (a hypothetical drop applied to the book at each window start), not an observation of what the real closures did.", b.realClosureStatement(runs))
	d.blank()
	d.line("Borrower cost and unresolved exposure at lltvBoost %s (D at capacity %s, discount %d bp; impact %s; stylized book; sections 1 and 2 give every LLTV):", pct(bt.LLTVBoostSweepBP[bi]), pct(bt.CapacitySweepBP[c]), bt.DiscountSweepBP[di], b.sweep[b.unitIdx()])
	d.blank()
	d.header("Strategy", "Borrower cost per $ repaid (bp)", "Unresolved exposure, weekends (USD-h)", "Unresolved exposure, weeknights (USD-h)")
	wk, nt, all := byKind(runs, kindWeekend), byKind(runs, kindWeeknight), runs
	cost := func(r strategyRow) string {
		t := b.agg(r.cells(bi), 0)
		switch {
		case t.Scenarios == 0:
			return "n/a"
		case t.DebtRepaid.Sign() == 0:
			return "-"
		}
		return strconv.FormatInt(t.CostPerRepaidBP, 10)
	}
	expo := func(rs []*gridRes, label string) string {
		for _, r := range b.strategyRows(rs) {
			if r.label == label && (r.impact == "n/a" || r.impact == b.sweep[b.unitIdx()].String()) {
				if t := b.agg(r.cells(bi), 0); t.Scenarios > 0 {
					return usd(t.Exposure)
				}
			}
		}
		return "n/a"
	}
	for _, r := range b.strategyRows(all) {
		if r.impact != "n/a" && r.impact != b.sweep[b.unitIdx()].String() {
			continue
		}
		if strings.HasPrefix(r.label, baselines.StrategyDCoverage.Label()) {
			continue // D+coverage is D at lltvBase (the gate only caps debts above it)
		}
		d.row(r.label, cost(r), expo(wk, r.label), expo(nt, r.label))
	}
	d.blank()
	d.line("Required capacity (share of the asset's collateral) for the coverage gate to open and the three headline conditions to hold, and the analytic formula behind it:")
	d.blank()
	d.header("lltvBoost", "Calibrated stress", pct(b.cfg.Coverage.StressDropBP)+" stress")
	bps, gate := b.hedgeArgs()
	for i, v := range bt.LLTVBoostSweepBP {
		if v <= bt.LLTVBaseBP {
			continue
		}
		row := []string{pct(v)}
		for st := range b.stressNames() {
			rc, err := baselines.SelectRequiredCapacity(b.requiredLevels(runs, i, st), bps, gate)
			if err != nil && b.err == nil {
				b.err = err
			}
			row = append(row, requiredShort(rc))
		}
		d.row(row...)
	}
	d.blank()
	d.line("Analytic stress sale, as a share of the position's pre-drop collateral value: `(L - T(1-x)) / (1 - T/(1-d))`, with L the position's LTV, x the drop, T = L - %s the restore target and d the discount. Read it as the debt still above target after the drop (numerator) over how much each dollar of proceeds improves it (denominator); at or above 100%% the whole collateral is sold (method section).", pct(b.cfg.Liquidation.TargetBufferBP))
	d.blank()
}

// ---- 3 ----

func (b *bench) section3(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	c, di := b.refCell()
	d.line(headBadDebt)
	d.blank()
	d.line("Bad debt in USD, summed over every scenario of the run, per strategy and lltvBoost (D and D+coverage at the reference capacity %s and discount %d bp; the baselines do not depend on them). The real closures (weekends and weeknights) are the measurement; the synthetic shocks are stress. The table of the highest LLTV with zero bad debt was removed per D-140: it saturates, because wherever a run has no bad debt it reads the top of the swept range. %s", pct(bt.CapacitySweepBP[c]), bt.DiscountSweepBP[di], b.realClosureStatement(runs))
	d.blank()
	for _, g := range []struct {
		title string
		kinds []runKind
	}{{"Real closures (weekends and weeknights):", []runKind{kindWeekend, kindWeeknight}}, {"Synthetic shocks:", []runKind{kindShock}}} {
		rs := byKind(runs, g.kinds...)
		if len(rs) == 0 {
			continue
		}
		d.line(g.title)
		d.blank()
		d.header(b.boostHeader("Strategy", "Impact")...)
		for _, r := range b.strategyRows(rs) {
			row := []string{r.label, r.impact}
			for bi := range bt.LLTVBoostSweepBP {
				if t := b.agg(r.cells(bi), 0); t.Scenarios == 0 {
					row = append(row, "n/a")
				} else {
					row = append(row, usd(t.BadDebt))
				}
			}
			d.row(row...)
		}
		d.blank()
	}
}

// ---- discount sweep (D-140 (4)) ----

// discountSweep confirms that the grid ran every swept discount and shows D's result per discount at the reference LLTV and capacity.
func (b *bench) discountSweep(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	bi := b.refBoost()
	c, _ := b.refCell()
	d.line(hDiscountSweep)
	d.blank()
	counts := make([]int, len(bt.DiscountSweepBP))
	total := 0
	for _, g := range runs {
		for ci := range bt.CapacitySweepBP {
			for bj := range bt.LLTVBoostSweepBP {
				for dj := range bt.DiscountSweepBP {
					if g.boosts[bj].d[ci][dj].ok {
						counts[dj]++
						total++
					}
				}
			}
		}
	}
	parts := make([]string, len(counts))
	for i, n := range counts {
		parts[i] = fmt.Sprintf("%d bp: %d runs", bt.DiscountSweepBP[i], n)
	}
	d.line("The grid ran the facility at all %d swept discounts (%s bp): %d facility runs in total over %d scenarios, %d lltvBoost levels and %d capacity levels (%s); D+coverage replays the capped book where its gate is closed, on top of these. The table shows D at lltvBoost %s and capacity %s, aggregated over every scenario; provider P&L includes the commitment fees, in USD, at %s bp hedging (D-109).",
		len(bt.DiscountSweepBP), intList(bt.DiscountSweepBP), total, len(runs), len(bt.LLTVBoostSweepBP), len(bt.CapacitySweepBP), strings.Join(parts, ", "), pct(bt.LLTVBoostSweepBP[bi]), capLabel(bt.CapacitySweepBP[c]), intList(bt.HedgeCostSweepBP))
	d.blank()
	head := []string{"Discount (bp)", "D fills", "Borrower cost per $ repaid (bp)", "Cost incl. fees (bp)"}
	for _, h := range bt.HedgeCostSweepBP {
		head = append(head, fmt.Sprintf("Provider P&L %d bp hedging", h))
	}
	d.header(head...)
	for di, ds := range bt.DiscountSweepBP {
		cells := facCells(runs, facKind{label: baselines.StrategyD.Label()}, bi, c, di)
		if len(cells) == 0 {
			d.row(append([]string{strconv.Itoa(ds), "n/a", "n/a", "n/a"}, repeat("n/a", len(bt.HedgeCostSweepBP))...)...)
			continue
		}
		t := b.agg(cells, 0)
		row := []string{strconv.Itoa(ds), strconv.Itoa(t.FillCount), strconv.FormatInt(t.CostPerRepaidBP, 10), strconv.FormatInt(t.CostInclFeesBP, 10)}
		for _, h := range bt.HedgeCostSweepBP {
			row = append(row, PnLCell(b.agg(cells, h).PnL))
		}
		d.row(row...)
	}
	d.blank()
}

func repeat(s string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}
