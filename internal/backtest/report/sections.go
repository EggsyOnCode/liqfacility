package report

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// curveSales are the measured sale sizes of the impact curves (50k, 250k and 1M USD).
var curveSales = []string{"50000", "250000", "1000000"}

// liquidityCliff explains the step in the Kraken book that makes A's liquidator walk away (D-94).
func (b *bench) liquidityCliff(d *doc) {
	d.line("## Liquidity cliff")
	d.blank()
	d.line("The Kraken order book that prices every baseline's sale has a liquidity cliff of about $700k. This is real data, not a bug (D-94): the curve is measured at three sale sizes ($50k, $250k and $1M, table below) and between them holds the lower point's impact, so it understates impact and the step sits at the next measured size. For NVDA the 1x impact is under 1%% at $250k and 14%% at $1M: in the NVDA 2026-11-06 run the largest positions seize $682k (impact 0.9%%) and $1.09M (impact 14.2%%). The thinner books are worse: TSLA fills only 44%% of a $1M sale, and META and COIN fill about 58%% and 60%% of a $250k sale.")
	d.blank()
	d.line("This is why A walks away. A's liquidator liquidates only when the bonus exceeds the impact cost of the sale plus gas. At the 60%% LLTV of the stylized markets Morpho's incentive is 13.6%% of the debt, 12%% of the seized value, so a sale that costs 14.2%% (the $1.09M NVDA position) is a loss: the liquidator walks away, the position stays above its LLTV, and it is counted as unresolved with its LTV at the Monday open (see the Per-position breakdown). The $682k position costs 0.9%% and is liquidated. Facility D has no impact model: its provider commits capital at a fixed discount, so the cliff does not decide whether D liquidates.")
	d.blank()
	one, err := impact.NewMultiplier(1000)
	if err != nil {
		return
	}
	header := []string{"Asset", "Sale (USD)", "Impact at 1x (bp)", "Filled share (bp)"}
	d.header(header...)
	for _, sym := range reportSymbols {
		c, ok := b.curves[sym]
		if !ok {
			d.row(sym, "n/a (no impact curve: "+b.noCurve[sym]+")", "-", "-")
			continue
		}
		for _, sale := range curveSales {
			m, err := shared.ParseMoney(sale)
			if err != nil {
				continue
			}
			res, err := c.Evaluate(m, one)
			if err != nil {
				continue
			}
			d.row(sym, sale, strconv.FormatInt(res.Impact.Value(), 10), strconv.FormatInt(res.FilledFraction.Value(), 10))
		}
	}
	d.blank()
}

// hedgingSweep is the provider P&L at each hedging cost (D-94 (6)).
func (b *bench) hedgingSweep(d *doc) {
	runs := b.comparable()
	d.line("## Hedging cost sweep")
	d.blank()
	d.line("The hedging cost is a sweep, not a single number: 0, 50 and 150 bp of the seized value (D-94). It changes only the liquidator's Provider P&L, which is charged floor(seized value x cost / 10000) per liquidation; bad debt, fills and borrower loss do not move. Totals of Provider P&L (USD) over the same %d runs, at multiplier 1x. For D the seized value is the fill notional.", len(runs))
	d.blank()
	d.header(append([]string{"Hedging cost"}, labels()...)...)
	for i, h := range b.hedges {
		cells := []string{strconv.FormatInt(h.Value(), 10) + " bp"}
		for _, s := range baselines.All() {
			sum := shared.ZeroMoney()
			for _, r := range runs {
				sum = addMoney(sum, pnlOf(r, i, s))
			}
			cells = append(cells, usd(sum))
		}
		d.row(cells...)
	}
	d.blank()
}

func pnlOf(r *scenarioRun, i int, s baselines.Strategy) shared.Money {
	if i >= len(r.hedge) {
		return shared.ZeroMoney()
	}
	o := find(r.hedge[i].Outcomes, s)
	if o.Unavailable != "" {
		return shared.ZeroMoney()
	}
	return o.ProviderPnL
}

// lltvScenarios are the runs of the LLTV sweep: every report weekend with a perp-reconstructed reference and every shock.
func (b *bench) lltvScenarios() []*scenarioRun {
	var out []*scenarioRun
	for _, group := range [][]*scenarioRun{b.real, b.nights, b.synthetic} {
		for _, r := range group {
			if len(r.lltv) > 0 {
				out = append(out, r)
			}
		}
	}
	return out
}

// lltvSweep is the bad debt per strategy at each LLTV with the book spread below it (D-98).
func (b *bench) lltvSweep(d *doc) {
	runs := b.lltvScenarios()
	spread := b.cfg.Backtest.LLTVSweepSpreadBP
	d.line("## LLTV sweep")
	d.blank()
	d.line("Every report weekend and shock is repeated at LLTV %s with the position book spread evenly from (LLTV - %d bp) to LLTV (D-98), %d buckets per market and asset, so the top bucket sits exactly at the LLTV and bad debt is reachable when the price falls. Collateral totals stay the stylized (not measured) positions.yaml totals. The synthetic shocks are swept on a book built from their own collateral, at a five-minute tick (a run-time bound: the facility retries a refused fill every tick). Weekends without a perp-reconstructed reference are not (no facility scenario can be built) and weeknight closures are not (a run-time bound, PROVISIONAL D-101). Tables show Bad debt (USD) per strategy at multiplier 1x. The first table totals every swept run on which all six strategies are available.",
		lltvPercentList(b.cfg.Backtest.LLTVSweepBP), spread, b.cfg.Backtest.LTV.Buckets)
	d.blank()
	d.line("Totals over %d swept runs", len(runs))
	d.blank()
	d.header(append([]string{"LLTV"}, labels()...)...)
	for i, lltv := range b.cfg.Backtest.LLTVSweepBP {
		d.row(lltvRow(lltv, runs, i)...)
	}
	d.blank()
	for _, r := range runs {
		d.line("%s", r.title)
		d.blank()
		d.header(append([]string{"LLTV"}, labels()...)...)
		for i, lltv := range b.cfg.Backtest.LLTVSweepBP {
			d.row(lltvRow(lltv, []*scenarioRun{r}, i)...)
		}
		d.blank()
	}
}

func lltvPercentList(bps []int) string {
	parts := make([]string, len(bps))
	for i, v := range bps {
		parts[i] = lltvLabel(v)
	}
	return strings.Join(parts, ", ")
}

// lltvLabel renders basis points as a percentage without a fraction when it is whole.
func lltvLabel(bp int) string {
	if bp%100 == 0 {
		return strconv.Itoa(bp/100) + "%"
	}
	return fmt.Sprintf("%d.%02d%%", bp/100, bp%100)
}

// lltvRow sums the bad debt of every strategy at the i-th swept LLTV over runs.
func lltvRow(lltv int, runs []*scenarioRun, i int) []string {
	cells := []string{lltvLabel(lltv)}
	for _, s := range baselines.All() {
		sum, any := shared.ZeroMoney(), false
		for _, r := range runs {
			if i >= len(r.lltv) {
				continue
			}
			o := find(r.lltv[i].outs, s)
			if o.Unavailable != "" {
				continue
			}
			sum, any = addMoney(sum, o.BadDebt), true
		}
		if !any {
			cells = append(cells, "n/a")
			continue
		}
		cells = append(cells, usd(sum))
	}
	return cells
}

// weeknightSection renders the weeknight closures like the weekends (D-99).
func (b *bench) weeknightSection(d *doc) {
	d.line("## Weeknight closures")
	d.blank()
	d.line("Each weeknight from the regular close to the next regular open (Monday to Thursday, NYSE calendar, early closes handled) is an additional closure window (D-99), selected like the weekends: every downside-primary date plus, only when fewer than three exist, the worst top-ups. The facility acts overnight because the overnight phase is Closed (D-08). A's feed resumption is 20:00 New York of the close date (PROVISIONAL D-101). Positions are stylized (not measured).")
	d.blank()
	runs := perpOf(b.nights)
	d.line("Totals over the %d weeknight names with a perp-reconstructed reference, at multiplier 1x.", len(runs))
	d.blank()
	d.header(columns...)
	for _, s := range baselines.All() {
		a := newAgg()
		for _, r := range runs {
			a.add(find(headline(r.rows).Outcomes, s))
		}
		d.row(a.cells(s.Label())...)
	}
	d.blank()
	for _, r := range b.nights {
		b.realSection(d, r)
	}
}

// perPosition is the per-position breakdown per closure and strategy (D-97).
func (b *bench) perPosition(d *doc) {
	d.line("## Per-position breakdown")
	d.blank()
	d.line("For every closure and shock, each strategy's treatment of every position at multiplier 1x. LTV before is at the closing price; trigger time is the instant the strategy first found the position liquidatable (for D the instant the venue submitted it); quantity and price are the collateral taken and the reference price at the trigger; penalty is the liquidation penalty paid by the borrower (seized value minus debt repaid; for D the discount paid to the provider); slippage is the impact cost (the liquidator's for A, A-partial, C and E, the borrower's for B; D has no impact model); LTV at Monday open is what is left of the position (debt left over collateral left) at the official open price, 0 when no debt is left. Outcome is healthy, liquidated, or unresolved (still above the LLTV at the open); exposure is the debt left times the hours from the trigger to the open, for unresolved positions only. A position that was never triggered and stayed healthy is summarised in one row per strategy. Positions are stylized (not measured).")
	d.blank()
	for _, group := range [][]*scenarioRun{b.real, b.nights, b.synthetic} {
		for _, r := range group {
			b.positionBlock(d, r)
		}
	}
}

var positionColumns = []string{
	"Strategy", "Position", "LTV before (bp)", "Trigger time", "Quantity", "Price", "Penalty", "Slippage", "Outcome", "Exposure (USD-h)", "LTV at Monday open (bp)",
}

func (b *bench) positionBlock(d *doc, r *scenarioRun) {
	d.line("#### %s", strings.TrimPrefix(r.title, "Real weekend "))
	d.blank()
	d.header(positionColumns...)
	row := headline(r.rows)
	for _, s := range baselines.All() {
		o := find(row.Outcomes, s)
		switch {
		case s == baselines.StrategyD && !hasOutcome(row.Outcomes, s):
			d.row(positionNA(s.Label(), "n/a ("+r.dReason+")")...)
		case o.Unavailable != "":
			d.row(positionNA(s.Label(), "n/a ("+o.Unavailable+")")...)
		default:
			b.positionRows(d, s.Label(), o)
		}
	}
	d.blank()
}

func positionNA(label, reason string) []string {
	cells := []string{label, reason}
	for len(cells) < len(positionColumns) {
		cells = append(cells, "-")
	}
	return cells
}

// positionRows lists the positions a strategy touched or left unresolved and summarises the rest.
func (b *bench) positionRows(d *doc, label string, o baselines.Outcome) {
	untouched, lo, hi := 0, int64(0), int64(0)
	for _, p := range o.Positions {
		if p.Status == runner.PositionHealthy && p.TriggerAt.IsZero() {
			if untouched == 0 || p.LTVBeforeBP < lo {
				lo = p.LTVBeforeBP
			}
			hi = max(hi, p.LTVBeforeBP)
			untouched++
			continue
		}
		d.row(label, p.ID, strconv.FormatInt(p.LTVBeforeBP, 10), triggerText(p), tokens(p.Quantity), priceText(p), usd(p.Penalty), usd(p.Slippage),
			string(p.Status), usd(p.Exposure), strconv.FormatInt(p.LTVAtOpenBP, 10))
	}
	if untouched > 0 {
		d.row(label, fmt.Sprintf("%d untouched (LTV %d-%d bp)", untouched, lo, hi), "-", "-", "-", "-", "-", "-", string(runner.PositionHealthy), "-", "-")
	}
}

func triggerText(p runner.PositionReport) string {
	if p.TriggerAt.IsZero() {
		return "-"
	}
	return stamp(p.TriggerAt)
}

func priceText(p runner.PositionReport) string {
	if !p.Price.IsValid() {
		return "-"
	}
	return price(p.Price)
}

// dataCoverage lists what each asset has: closures, perp paths, depth and the stylized book (D-99).
func (b *bench) dataCoverage(d *doc) {
	d.line("## Data coverage")
	d.blank()
	d.line("What the benchmark reads per asset. A stylized (not measured) collateral total comes from positions.yaml; an asset without an exit-depth curve is reported without the impact-dependent baselines (A, A-partial, B, C, E) and keeps the facility D, which has no impact model.")
	d.blank()
	for _, sym := range reportSymbols {
		d.line("- %s: %s", sym, b.coverageLine(sym))
	}
	d.blank()
}

func (b *bench) coverageLine(sym string) string {
	weekends, withPerp := countSymbol(b.weekends, sym)
	nights, nightsPerp := countSymbol(b.weeknights, sym)
	inReport := 0
	for _, r := range append(append([]*scenarioRun{}, b.real...), b.nights...) {
		if r.weekend.Symbol == sym {
			inReport++
		}
	}
	depth := "Kraken book depth curve"
	if why, ok := b.noCurve[sym]; ok {
		depth = "n/a (no impact curve: " + why + ")"
	}
	return fmt.Sprintf("%d weekends (%d with a perp-reconstructed reference), %d weeknight closures (%d with one), %d stressed names in this report; %s; stylized (not measured) collateral %s USD.",
		weekends, withPerp, nights, nightsPerp, inReport, depth, b.totalFor(sym))
}

func countSymbol(ws []runner.Weekend, sym string) (n, perp int) {
	for _, w := range ws {
		if w.Symbol != sym {
			continue
		}
		n++
		if w.HasPerp {
			perp++
		}
	}
	return n, perp
}

// totalFor is the stylized collateral total of sym over all markets.
func (b *bench) totalFor(sym string) string {
	sum := shared.ZeroMoney()
	for _, m := range b.positions.Markets {
		for _, a := range m.Assets {
			if a.Symbol == sym {
				sum = addMoney(sum, a.CollateralUSD)
			}
		}
	}
	return usd(sum)
}
