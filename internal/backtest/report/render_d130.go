package report

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Headings of the subsections of D-130.
const (
	hCalibration   = "### Stress calibration"
	hRequired      = "### Required capacity"
	hDiscountSweep = "### Discount sweep"
	hByLevel       = "### Headline by capacity level"
	hAnalytic      = "### Analytic vs simulated required capacity"
	hOneMinusD     = "### The 1 - d line"
	hMethod        = "### Method: the stress sale"
)

// exampleDiscountBP is the discount of the worked example of the method section: the highest provider discount of the full grid.
const exampleDiscountBP = 500

// requiredCapacityCSV is the chart-ready series file of D-130 (3), under the report directory.
const requiredCapacityCSV = "required_capacity.csv"

// ppmPct renders parts per million as a percentage with four decimals: 771875 as "77.1875%".
func ppmPct(v int64) string {
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%04d%%", sign, v/10000, v%10000)
}

// permilleStr renders 1500 as "1.5" and 2000 as "2".
func permilleStr(p int) string {
	if p%1000 == 0 {
		return strconv.Itoa(p / 1000)
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", p/1000, p%1000), "0")
}

// calibrationTable reports the calibrated stress drop of each asset and the closure that set it (D-130 (4)).
func (b *bench) calibrationTable(d *doc) {
	bt := b.cfg.Backtest
	d.line(hCalibration)
	d.blank()
	d.line("D+coverage's coverage is computed at a stress drop calibrated per asset: %s x the worst observed downside closure move of the asset over the committed weekends and weeknights (the same downside measure as the stress tag, D-99: the worse of the Monday or next-open gap and the perp drawdown, downside only), floored at %d bp and rounded up to a whole bp. The %s drop of coverage.stress_drop_bp is kept as a sensitivity. The calibrated drop feeds the coverage computation only; the price paths are unchanged (D-130).",
		permilleStr(bt.CalibratedStressMultiplierPermille), bt.CalibratedStressFloorBP, pct(b.cfg.Coverage.StressDropBP))
	d.blank()
	d.header("Asset", "Calibrated stress drop (bp)", "Worst downside move (ppm)", "Closure", "Worst move", "Floored")
	for _, sym := range reportSymbols {
		c := b.calib[sym]
		closure, criterion := "-", "-"
		if c.Closure != "" {
			closure, criterion = c.Closure, strings.ReplaceAll(string(c.Criterion), "_", " ")
		}
		floored := "no"
		if c.Floored {
			floored = "yes"
		}
		d.row(sym, strconv.FormatInt(c.DropBP, 10), strconv.FormatInt(c.WorstPPM, 10), closure, criterion, floored)
	}
	d.blank()
}

// ---- required capacity (D-130 (5)) ----

// requiredCell renders a required capacity cell: the lowest capacity level, the qualifying discount, the share of scenarios in
// which the gate opened and the marks; "not achievable" when no level qualifies.
func requiredCell(rc baselines.RequiredCapacity) string {
	if !rc.Achievable {
		return "not achievable"
	}
	h := rc.Headline
	s := fmt.Sprintf("%s, discount %d bp, gate open in %d%% of scenarios", capLabel(int(rc.CapacityBP)), h.DiscountBP, rc.Opened*100/rc.Scenarios)
	if h.FeeDependent {
		s += ", fee-dependent"
	}
	if h.Fragile {
		s += ", fragile"
	}
	return s
}

// requiredLevels are the capacity levels of one lltvBoost and stress level for the required capacity search.
func (b *bench) requiredLevels(runs []*gridRes, bi, st int) []baselines.CapacityLevel {
	bt := b.cfg.Backtest
	levels := make([]baselines.CapacityLevel, len(bt.CapacitySweepBP))
	for ci, cp := range bt.CapacitySweepBP {
		opened, scenarios := gateState(runs, bi, st, ci)
		levels[ci] = baselines.CapacityLevel{CapacityBP: int64(cp), Opened: opened, Scenarios: scenarios, Cands: b.candidates(runs, bi, st, ci)}
	}
	return levels
}

func (b *bench) requiredCapacity(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	bps, gate := b.hedgeArgs()
	d.line(hRequired)
	d.blank()
	d.line("Rows: lltvBoost above lltvBase. Columns: the stress level of D+coverage's coverage computation (the asset's calibrated drop, and %s). Each cell is the lowest capacity level at which (1) the coverage gate opened (coverage at or above %d bp at the window start in every scenario) AND (2) D+coverage has zero bad debt over every scenario AND (3) the aggregate provider P&L is positive at %d bp hedging AND (4) D's borrower cost including fees is below A's bonus at that LLTV; with the qualifying discount (the lowest that qualifies), the share of scenarios in which the gate opened at that level, and the marks: fee-dependent when the provider P&L excluding fees is zero or negative, fragile when the worst single scenario is negative. \"not achievable\" means no swept capacity level qualifies. Levels from 75%% are capital-heavy: the providers commit most or all of the asset's collateral value.", pct(b.cfg.Coverage.StressDropBP), b.cfg.Coverage.MinRatioBP, gateHedgeBP)
	d.blank()
	d.header("lltvBoost", "Calibrated stress", pct(b.cfg.Coverage.StressDropBP)+" stress")
	type detail struct {
		boost  int
		stress string
		rc     baselines.RequiredCapacity
	}
	var details []detail
	for bi, v := range bt.LLTVBoostSweepBP {
		if v <= bt.LLTVBaseBP {
			continue
		}
		row := []string{pct(v)}
		for st, name := range b.stressNames() {
			rc, err := baselines.SelectRequiredCapacity(b.requiredLevels(runs, bi, st), bps, gate)
			if err != nil && b.err == nil {
				b.err = err
			}
			row = append(row, requiredCell(rc))
			if rc.Achievable {
				details = append(details, detail{v, name, rc})
			}
		}
		d.row(row...)
	}
	d.blank()
	b.gateSensitivity(d, runs)
	if len(details) > 0 {
		d.line("Figures of the qualifying cells (provider P&L in USD, aggregated over every scenario; borrower cost and A's bonus in bp):")
		d.blank()
		for _, x := range details {
			h := x.rc.Headline
			pnl := make([]string, len(h.PnLByHedge))
			for i, p := range h.PnLByHedge {
				pnl[i] = fmt.Sprintf("%d bp %s", p.HedgeBP.Value(), PnLCell(p.PnL))
			}
			d.line("- lltvBoost %s, %s stress: capacity %s at %d bp discount; borrower cost including fees %d bp against A's bonus %d bp; provider P&L %s; excluding fees (%d bp) %s; worst scenario %s (%s); marks: %s",
				pct(x.boost), x.stress, capLabel(int(x.rc.CapacityBP)), h.DiscountBP, h.CostInclFeesBP, h.ABonusBP, strings.Join(pnl, ", "), gateHedgeBP, PnLCell(h.PnLExFees), PnLCell(h.WorstScenarioPnL), h.WorstScenario, marksOf(h))
		}
		d.blank()
	}
	d.line("Share of scenarios in which the gate opened (coverage at or above the minimum at the window start), per capacity level, stress level and lltvBoost:")
	d.blank()
	head := []string{"Capacity"}
	for _, name := range b.stressNames() {
		for _, v := range bt.LLTVBoostSweepBP {
			head = append(head, name+" / "+pct(v))
		}
	}
	d.header(head...)
	for ci, cp := range bt.CapacitySweepBP {
		row := []string{capLabel(cp)}
		for st := range b.stressNames() {
			for bi := range bt.LLTVBoostSweepBP {
				opened, scenarios := gateState(runs, bi, st, ci)
				if scenarios == 0 {
					row = append(row, "n/a")
					continue
				}
				row = append(row, fmt.Sprintf("%d%%", opened*100/scenarios))
			}
		}
		d.row(row...)
	}
	d.blank()
}

// gateLevel is the lowest swept capacity level at which the coverage gate opened in every scenario (coverage only, no
// facility outcome), with the benchmark cap or, worst, the cap at its D-106 maximum; "none" when no level qualifies.
func (b *bench) gateLevel(runs []*gridRes, bi, st int, worst bool) string {
	for ci, cp := range b.cfg.Backtest.CapacitySweepBP {
		opened, scenarios := 0, 0
		for _, g := range runs {
			br := g.boosts[bi]
			if len(br.d[ci]) == 0 || !br.d[ci][0].ok {
				continue
			}
			scenarios++
			cov := br.cov
			if worst {
				cov = br.covWorst
			}
			if cov[st][ci].covered {
				opened++
			}
		}
		if scenarios > 0 && opened == scenarios {
			return capLabel(cp)
		}
	}
	return "none"
}

// gateSensitivity shows the D-135 sensitivity of the required capacity table: the gate-only required capacity under the
// benchmark cap and under the worst case (cap at its D-106 maximum).
func (b *bench) gateSensitivity(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	d.line("Sensitivity, %s: the lowest swept capacity at which the coverage gate opens in every scenario (coverage only, facility outcomes not re-run), with the stress sale sized at the benchmark's discount cap of %d bp (backtest.stress_discount_cap_bp, D-135, clipped by D-106) and at the market's cap at its D-106 maximum, the old assumption.", worstCaseLabel, bt.StressDiscountCapBP)
	d.blank()
	head := []string{"lltvBoost (gate only)"}
	for _, name := range b.stressNames() {
		head = append(head, name+", benchmark cap", name+", "+worstCaseLabel)
	}
	d.header(head...)
	for bi, v := range bt.LLTVBoostSweepBP {
		if v <= bt.LLTVBaseBP {
			continue
		}
		row := []string{pct(v)}
		for st := range b.stressNames() {
			row = append(row, b.gateLevel(runs, bi, st, false), b.gateLevel(runs, bi, st, true))
		}
		d.row(row...)
	}
	d.blank()
}

// ---- analytic vs simulated (D-130 (6), (c)) ----

// seriesRow is one point of the chart-ready series: the analytic and the simulated required capacity of an asset at one
// lltvBoost and stress level.
type seriesRow struct {
	lltvBP     int
	stress     string
	asset      string
	dropBP     int64
	analyticBP int64
	// simulatedBP is the maximum over the scenarios of the asset; hasSim is false when the asset has no scenario.
	simulatedBP int64
	hasSim      bool
	// worstAnalyticBP and worstSimulatedBP are the same with the cap at its D-106 maximum (D-135 sensitivity).
	worstAnalyticBP, worstSimulatedBP int64
}

func (r seriesRow) diff() int64 { return r.simulatedBP - r.analyticBP }

// seriesRows computes the series once: per swept lltvBoost, stress level and asset, the analytic required capacity (the stress
// sale of the formula integrated over the stylized book, at the asset's drop and the venue discount cap of that lltvBoost) and
// the simulated one (coverage.Compute on the actual positions at the window start, maximum over the asset's scenarios).
func (b *bench) seriesRows(runs []*gridRes) []seriesRow {
	if b.seriesDone {
		return b.series
	}
	b.seriesDone = true
	bt := b.cfg.Backtest
	buffer := int64(b.cfg.Liquidation.TargetBufferBP)
	for bi, boost := range bt.LLTVBoostSweepBP {
		book := map[string][]baselines.BookBucket{}
		for _, p := range b.boostRuns[bi].Positions {
			book[p.Asset] = append(book[p.Asset], baselines.BookBucket{Collateral: p.Collateral, LTVBP: p.LTV.Value()})
		}
		discount, worstDiscount := b.stressCap(boost), b.worstCap(boost)
		for st, name := range b.stressNames() {
			for _, sym := range reportSymbols {
				drops, err := b.stressDrops(sym)
				if err != nil {
					b.fail(err)
					return nil
				}
				row := seriesRow{lltvBP: boost, stress: name, asset: sym, dropBP: drops[st]}
				row.analyticBP, err = baselines.AnalyticRequiredCapacityBP(book[sym], baselines.StressSaleParams{LLTVBP: int64(boost), BufferBP: buffer, DropBP: drops[st], DiscountBP: discount})
				if err != nil {
					b.fail(fmt.Errorf("analytic required capacity of %s at lltvBoost %d: %w", sym, boost, err))
					return nil
				}
				row.worstAnalyticBP, err = baselines.AnalyticRequiredCapacityBP(book[sym], baselines.StressSaleParams{LLTVBP: int64(boost), BufferBP: buffer, DropBP: drops[st], DiscountBP: worstDiscount})
				if err != nil {
					b.fail(fmt.Errorf("worst-case analytic required capacity of %s at lltvBoost %d: %w", sym, boost, err))
					return nil
				}
				for _, g := range runs {
					if g.asset != sym {
						continue
					}
					row.simulatedBP, row.hasSim = max(row.simulatedBP, g.boosts[bi].required[st]), true
					row.worstSimulatedBP = max(row.worstSimulatedBP, g.boosts[bi].requiredWorst[st])
				}
				b.series = append(b.series, row)
			}
		}
	}
	return b.series
}

func (b *bench) fail(err error) {
	if b.err == nil {
		b.err = err
	}
}

func (b *bench) analyticSection(d *doc, runs []*gridRes) {
	d.line(hAnalytic)
	d.blank()
	d.line("Required capacity is the stress sale as a share of the asset's total collateral, in bp: the capacity at which coverage reaches 10000 bp. Analytic = the formula of the method section integrated over the stylized book (LTV spread evenly from lltvBoost - %d bp to lltvBoost, equal collateral per bucket) at the stress drop of the row and the discount cap of the benchmark's markets, backtest.stress_discount_cap_bp = %d bp (D-135), clipped by D-106 to below 10000 - (lltvBoost - %d bp) where the restore target leaves no room. Simulated = coverage.Compute on the actual positions at the window start, the maximum over the asset's scenarios in the run. Difference = simulated - analytic. The same series is written as chart-ready CSV to %s (columns lltv_bp, stress, asset, stress_drop_bp, analytic_bp, simulated_bp, difference_bp; an asset without a scenario has empty simulated and difference). The two series are close but not identical, and the difference has two sources (D-140): the simulated series sizes each actual position, whose token quantity is rounded up to the token unit (D-94) and which carries its own LTV from the bucket construction, while the analytic series integrates the formula over the evenly spread book (equal collateral per bucket, LTVs spread evenly between lltvBoost - the spread and lltvBoost). Quantity rounding (always up) and per-position LTVs against the evenly spread book are what separate them; the comparison checks the formula against the position-level simulation, not an independent model of the market.",
		b.cfg.Backtest.LLTVSweepSpreadBP, b.cfg.Backtest.StressDiscountCapBP, b.cfg.Liquidation.TargetBufferBP, requiredCapacityCSV)
	d.blank()
	d.header("LLTV", "Stress", "Asset", "Stress drop (bp)", "Analytic required capacity (bp)", "Simulated required capacity (bp)", "Difference (bp)")
	for _, r := range b.seriesRows(runs) {
		sim, diff := "n/a", "n/a"
		if r.hasSim {
			sim, diff = strconv.FormatInt(r.simulatedBP, 10), strconv.FormatInt(r.diff(), 10)
		}
		d.row(lltvLabel(r.lltvBP), r.stress, r.asset, strconv.FormatInt(r.dropBP, 10), strconv.FormatInt(r.analyticBP, 10), sim, diff)
	}
	d.blank()
	d.line("Sensitivity, %s: the same series with the stress sale sized at the market's discount cap at its D-106 maximum (10000 - (lltvBoost - %d bp) - 1 bp, the old assumption: the denominator 1 - T/(1-d) is then close to zero and every breached position counts as a full sale). It is not written to the CSV.", worstCaseLabel, b.cfg.Liquidation.TargetBufferBP)
	d.blank()
	d.header("LLTV (worst case)", "Stress", "Asset", "Stress drop (bp)", "Analytic required capacity, "+worstCaseLabel+" (bp)", "Simulated required capacity, "+worstCaseLabel+" (bp)", "Difference (bp)")
	for _, r := range b.seriesRows(runs) {
		sim, diff := "n/a", "n/a"
		if r.hasSim {
			sim, diff = strconv.FormatInt(r.worstSimulatedBP, 10), strconv.FormatInt(r.worstSimulatedBP-r.worstAnalyticBP, 10)
		}
		d.row(lltvLabel(r.lltvBP), r.stress, r.asset, strconv.FormatInt(r.dropBP, 10), strconv.FormatInt(r.worstAnalyticBP, 10), sim, diff)
	}
	d.blank()
}

// csv is the chart-ready series as a deterministic CSV.
func (b *bench) csv() []byte {
	var sb strings.Builder
	sb.WriteString("lltv_bp,stress,asset,stress_drop_bp,analytic_bp,simulated_bp,difference_bp\n")
	for _, r := range b.seriesRows(b.gridRuns()) {
		sim, diff := "", ""
		if r.hasSim {
			sim, diff = strconv.FormatInt(r.simulatedBP, 10), strconv.FormatInt(r.diff(), 10)
		}
		fmt.Fprintf(&sb, "%d,%s,%s,%d,%d,%s,%s\n", r.lltvBP, r.stress, r.asset, r.dropBP, r.analyticBP, sim, diff)
	}
	return []byte(sb.String())
}

// ---- the 1 - d line (D-130 (7)) ----

func (b *bench) healthLine(d *doc) {
	bt := b.cfg.Backtest
	top := slices.Max(bt.LLTVBoostSweepBP)
	stress := b.cfg.Coverage.StressDropBP
	d.line(hOneMinusD)
	d.blank()
	d.line("A fill at discount d sells collateral worth c for c(1-d) of debt. The position's LTV falls only while debt / collateral value is below 1 - d: at or above the line 1 - d a fill cannot improve health, it raises the LTV. The line is a property of the discount, not of the market. The last column is the instant price drop that takes a position sitting exactly at lltvBoost %s onto the line, 1 - L / (1 - d) rounded up.", pct(top))
	d.blank()
	d.header("Discount (bp)", "1 - d line (bp)", "1 - d line (LTV)", "Drop from lltvBoost "+pct(top)+" to the line (bp)", "Beyond the "+pct(stress)+" stress drop")
	var beyond []string
	for _, ds := range bt.DiscountSweepBP {
		crit := baselines.CriticalDropBP(int64(top), int64(ds))
		past := "no"
		if crit <= int64(stress) {
			past, beyond = "yes", append(beyond, strconv.Itoa(ds))
		}
		d.row(strconv.Itoa(ds), strconv.FormatInt(baselines.HealthLineBP(int64(ds)), 10), pct(int(baselines.HealthLineBP(int64(ds)))), strconv.FormatInt(crit, 10), past)
	}
	d.blank()
	capBP := b.stressCap(top)
	d.line("At the benchmark's discount cap of %d bp (backtest.stress_discount_cap_bp, D-135, clipped by D-106) the line is %d bp (%s): a position at lltvBoost %s reaches it after an instant drop of %d bp, and positions at or above it after the drop sell their full collateral in the stress sale.", capBP, baselines.HealthLineBP(capBP), pct(int(baselines.HealthLineBP(capBP))), pct(top), baselines.CriticalDropBP(int64(top), capBP))
	d.blank()
	switch {
	case len(beyond) == 0:
		d.line("For lltvBoost %s the line sits above every instant drop of the %s stress: a position at the threshold hit by the stress drop still has a fill that improves its health at every tested discount.", pct(top), pct(stress))
	case len(beyond) == len(bt.DiscountSweepBP):
		d.line("For lltvBoost %s every tested discount has its line within the %s stress drop: a position at the threshold that is hit by the stress drop is on or past the line, where no fill can improve its health, and the stress sale of that position is its whole collateral (method section: the restore quantity reaches 100%% exactly when the LTV after the drop is at or above the line).", pct(top), pct(stress))
	default:
		d.line("For lltvBoost %s the %s stress drop reaches the line at the discounts %s bp: a position at the threshold hit by it is on or past the line there, and no fill can improve its health; at the other tested discounts a fill still improves it.", pct(top), pct(stress), strings.Join(beyond, ", "))
	}
	d.blank()
}

// ---- the method (D-130 (3), (e)) ----

func (b *bench) methodSection(d *doc, runs []*gridRes) {
	buffer, drop := int64(b.cfg.Liquidation.TargetBufferBP), int64(b.cfg.Coverage.StressDropBP)
	const lltv = 8000
	target := lltv - buffer
	d.line(hMethod)
	d.blank()
	d.line("For a position at LTV L (debt over collateral value before the drop) in a market with liquidation threshold LLTV, an instant price drop x, a restore target T = LLTV - %d bp (liquidation.target_buffer_bp) and a sale filled at discount d, the proceeds needed to bring it back to T, as a share of the pre-drop collateral value, are", buffer)
	d.blank()
	d.line("    proceeds = (L - T(1-x)) / (1 - T/(1-d))")
	d.blank()
	d.line("(selling collateral worth c at the discount repays c(1-d) of the debt; solve (L - proceeds) / ((1-x) - proceeds/(1-d)) = T). The proceeds are capped at the debt (D-28). A position that is not above its LLTV after the drop, L/(1-x) <= LLTV, sells nothing; a position with L/(1-x) >= 1 is underwater after the drop and sells its full collateral. The quantity share of the position's collateral is proceeds / ((1-d)(1-x)), at most 100%%: when it would exceed 100%% the position sells all of its collateral, which happens exactly when L/(1-x) >= 1-d (the 1 - d line below: past it a fill cannot improve health). The coverage of FR-COV-01 is the committed capacity over the sum of these sales over the book (coverage.Compute rounds each sale up and coverage down).")
	d.blank()
	params := func(disc int64) baselines.StressSaleParams {
		return baselines.StressSaleParams{LLTVBP: lltv, BufferBP: buffer, DropBP: drop, DiscountBP: disc}
	}
	venue := b.stressCap(lltv)
	const maxDisc = exampleDiscountBP
	low, err := baselines.StressSaleOf(lltv, params(maxDisc))
	if err != nil {
		b.fail(err)
		return
	}
	cap, err := baselines.StressSaleOf(lltv, params(venue))
	if err != nil {
		b.fail(err)
		return
	}
	num := int64(lltv*shared.BasisPointsDenominator) - target*(shared.BasisPointsDenominator-drop)
	d.line("A worked example you can check by hand: L = %s (a position at its LLTV), T = %s, x = %s. After the drop the LTV is %s / %s = %s of the new value: above the LLTV, below 100%%, so the position is liquidated. The numerator is L - T(1-x) = %s - %s x %s = %s of the pre-drop value.",
		pct(lltv), pct(int(target)), pct(int(drop)), pct(lltv), pct(int(shared.BasisPointsDenominator-drop)),
		ppmPct(lltv*shared.BasisPointsDenominator*100/(shared.BasisPointsDenominator-drop)), pct(lltv), pct(int(target)), pct(int(shared.BasisPointsDenominator-drop)), ppmPct(num/100))
	d.blank()
	d.line("- At d = %d bp (5%%, the highest discount of the full grid): 1 - T/(1-d) = 1 - %s / %s = %s, so proceeds = %s of the pre-drop value (below the debt of %s, so the cap does not bind) and the quantity share = %s / (%s x %s) = %s of the collateral.",
		maxDisc, pct(int(target)), pct(int(shared.BasisPointsDenominator-maxDisc)), ppmPct((shared.BasisPointsDenominator-maxDisc-target)*1_000_000/(shared.BasisPointsDenominator-maxDisc)),
		ppmPct(low.ProceedsPPM), pct(lltv), ppmPct(low.ProceedsPPM), pct(int(shared.BasisPointsDenominator-maxDisc)), pct(int(shared.BasisPointsDenominator-drop)), ppmPct(low.QuantityPPM))
	line := int(shared.BasisPointsDenominator - venue)
	if cap.Full {
		d.line("- At the benchmark's discount cap (backtest.stress_discount_cap_bp, D-135, clipped by D-106), d = %d bp: the 1 - d line is %s. After the drop the position's LTV is %s / %s = %s, at or above the line, so a fill cannot improve its health and it sells its full collateral: 100%% of the collateral, proceeds (1-x)(1-d) = %s x %s = %s of the pre-drop value, %s short of the debt of %s.",
			venue, pct(line), pct(lltv), pct(int(shared.BasisPointsDenominator-drop)), ppmPct(lltv*shared.BasisPointsDenominator*100/(shared.BasisPointsDenominator-drop)),
			pct(int(shared.BasisPointsDenominator-drop)), pct(line), ppmPct(cap.ProceedsPPM), ppmPct(lltv*100-cap.ProceedsPPM), pct(lltv))
	} else {
		d.line("- At the benchmark's discount cap (backtest.stress_discount_cap_bp, D-135, clipped by D-106), d = %d bp: the 1 - d line is %s; the quantity share is %s of the collateral and the proceeds %s of the pre-drop value.", venue, pct(line), ppmPct(cap.QuantityPPM), ppmPct(cap.ProceedsPPM))
	}
	const lowLTV = 7000
	if lowSale, err := baselines.StressSaleOf(lowLTV, params(venue)); err != nil {
		b.fail(err)
		return
	} else if !lowSale.Full {
		d.line("- A position at L = %s, same x and T, at d = %d bp: L / (1-x) = %s is above the LLTV and below the %s line, so it is liquidated and sells %s of its collateral. Positions whose post-drop LTV is at or above 1 - d sell their full collateral; the rest sell this share.",
			pct(lowLTV), venue, ppmPct(lowLTV*shared.BasisPointsDenominator*100/(shared.BasisPointsDenominator-drop)), pct(line), ppmPct(lowSale.QuantityPPM))
	}
	d.line("- The sensitivity %s sizes the same sale at the D-106 maximum of the cap, 1 bp below 10000 - (lltvBoost - %d bp); there 1 - d - T is close to zero and almost every breached position is on the full-sale side.", worstCaseLabel, buffer)
	d.blank()
	b.coverageExplanation(d, runs)
}

// coverageExplanation shows how the stress sale explains a coverage below the minimum at capacity of 50% and below.
func (b *bench) coverageExplanation(d *doc, runs []*gridRes) {
	bt := b.cfg.Backtest
	top := slices.Max(bt.LLTVBoostSweepBP)
	var need int64
	for _, r := range b.seriesRows(runs) {
		if r.lltvBP == top && r.stress == b.stressNames()[stressFixed] {
			need = r.analyticBP
			break
		}
	}
	if need <= 0 {
		return
	}
	const half = 5000
	cov := half * shared.BasisPointsDenominator / need
	if need > half {
		d.line("What this means for coverage: at the %s stress a book at lltvBoost %s needs %d bp of its collateral sold (analytic series above), because every position whose post-drop LTV is at or above the 1 - d line sells all of its collateral and the others sell the share of the method section. Coverage is committed capacity over that sale, so a capacity of 50%% (%d bp) covers floor(%d x 10000 / %d) = %d bp, below the %d bp minimum: the gate stays shut at 50%% and below, and opens only once the capacity reaches the required capacity (about %d bp at this stress).",
			pct(int(b.cfg.Coverage.StressDropBP)), pct(top), need, half, half, need, cov, b.cfg.Coverage.MinRatioBP, need)
	} else {
		d.line("What this means for coverage: at the %s stress a book at lltvBoost %s needs %d bp of its collateral sold (analytic series above), so a capacity of 50%% (%d bp) covers %d bp, at or above the %d bp minimum.",
			pct(int(b.cfg.Coverage.StressDropBP)), pct(top), need, half, cov, b.cfg.Coverage.MinRatioBP)
	}
	d.blank()
}
