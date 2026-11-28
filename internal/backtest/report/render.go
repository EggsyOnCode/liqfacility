package report

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// maxSpark bounds the number of characters of one sparkline.
const maxSpark = 96

var columns = []string{
	"Strategy", "Bad debt", "Fill count", "Fill volume (USD)", "Average discount (bp)", "Peak queue",
	"Highest LTV with zero bad debt (bp)", "Borrower loss", "Borrower loss per $ repaid (bp)", "Provider P&L", "Time to resolution",
	"Unresolved", "Unresolved exposure (USD-h)",
}

// doc accumulates the Markdown.
type doc struct{ sb strings.Builder }

func (d *doc) line(format string, args ...any) { fmt.Fprintf(&d.sb, format+"\n", args...) }
func (d *doc) blank()                          { d.sb.WriteString("\n") }

func (d *doc) row(cells ...string) { d.line("| %s |", strings.Join(cells, " | ")) }

func (d *doc) header(cells ...string) {
	d.row(cells...)
	d.row(separators(len(cells))...)
}

func separators(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "---"
	}
	return out
}

func (b *bench) render() []byte {
	d := &doc{}
	b.intro(d)
	b.gridSections(d)
	if b.opts.GridOnly {
		return []byte(d.sb.String())
	}
	b.comparison(d)
	b.impactSweep(d)
	b.liquidityCliff(d)
	b.hedgingSweep(d)
	b.ltvSensitivity(d)
	b.lltvSweep(d)
	d.line("## Weekends")
	d.blank()
	for _, r := range b.real {
		b.realSection(d, r)
	}
	for _, r := range b.synthetic {
		b.syntheticSection(d, r)
	}
	b.weeknightSection(d)
	b.perPosition(d)
	b.dataCoverage(d)
	b.chainlink(d)
	b.caveats(d)
	return []byte(d.sb.String())
}

func (b *bench) intro(d *doc) {
	cfg := b.bcfg
	d.line("# Benchmark report")
	d.blank()
	d.line("Six strategies read identical scenario inputs and are deterministic: A frozen feed (then continuous from the feed resumption at Morpho's liquidation incentive, D-94), A-partial restore-to-target (A's mechanics, each liquidation repaying only what restores the position to LLTV minus %d bp, D-96), B blocked until open, C static LTV cap, D facility (the production application services driven through the backtest runner; a fill sells only what restores the position to LLTV minus the same buffer, D-95) and E 24/7 continuous. One rule triggers every strategy: a position is liquidatable iff its LTV is strictly above its LLTV (Morpho convention). Every 24/7 price is the perp-reconstructed reference. All arithmetic is fixed point.", cfg.TargetBufferBP.Value())
	d.blank()
	d.line("Position book: stylized (not measured). The market totals in positions.yaml are placeholders of the right order of magnitude, spread over LTV buckets by rule; they are not what was borrowed on any date. Read every figure as a comparison of mechanisms on a stylized book, not as a measurement of a market.")
	d.blank()
	d.line("Run configuration: impact multipliers %s; Baseline B participation %d bp per one-minute slice; Baseline C cap %d bp; hedging cost swept over %s bp of the seized value (headline tables use %d bp); gas %s USD per liquidation. The impact curve is the Kraken order-book walk of the underlying market, interpolated so that it understates impact (D-33).",
		multiplierList(b), cfg.ParticipationBP.Value(), cfg.StaticCapBP.Value(), hedgeList(b.hedges), cfg.HedgeCostBP.Value(), usd(cfg.Gas))
	d.blank()
	d.line("Covered: %d real stressed weekend names (%d with a perp-reconstructed reference), %d stressed weeknight names (%d with one) and %d synthetic shocks. Stress is downside-only (D-99): a closure counts when the Monday gap or the perp drawdown is at or below -%d bp (primary) or -%d bp (top-up) (D-35); upside moves never count.",
		len(b.real), len(perpOf(b.real)), len(b.nights), len(perpOf(b.nights)), len(b.synthetic), b.cfg.Backtest.StressThresholdBP, b.cfg.Backtest.StressTopUpBP)
	d.blank()
}

func hedgeList(hs []shared.BasisPoints) string {
	parts := make([]string, len(hs))
	for i, h := range hs {
		parts[i] = strconv.FormatInt(h.Value(), 10)
	}
	return strings.Join(parts, ", ")
}

func perpOf(rs []*scenarioRun) []*scenarioRun {
	var out []*scenarioRun
	for _, r := range rs {
		if r.weekend.HasPerp {
			out = append(out, r)
		}
	}
	return out
}

func multiplierList(b *bench) string {
	parts := make([]string, len(b.sweep))
	for i, m := range b.sweep {
		parts[i] = m.String()
	}
	return strings.Join(parts, ", ")
}

// perpRuns are the real weekends with a perp-reconstructed reference: the ones where all six strategies run.
func (b *bench) perpRuns() []*scenarioRun {
	var out []*scenarioRun
	for _, r := range b.real {
		if r.weekend.HasPerp {
			out = append(out, r)
		}
	}
	return out
}

// comparable are the runs where all six strategies are available.
func (b *bench) comparable() []*scenarioRun {
	return append(b.perpRuns(), b.synthetic...)
}

func (b *bench) comparison(d *doc) {
	runs := b.comparable()
	d.line("## Comparison")
	d.blank()
	d.line("Positions are stylized (not measured): the totals below replay a stylized book (positions.yaml placeholders spread over LTV buckets), so they compare mechanisms, not markets. Totals over the %d weekends and shocks on which all six strategies run (real weekends with a perp-reconstructed reference, and both synthetic shocks), at multiplier 1x. Bad debt, fill count, fill volume (USD: seized value at the reference price for the baselines, quantity times fill price for D), borrower loss, provider P&L, unresolved and unresolved exposure are sums; borrower loss per $ repaid is the total loss over the total debt repaid; average discount is the mean over the runs; peak queue and time to resolution are the maximum; highest LTV with zero bad debt is the minimum, the level safe on every run.", len(runs))
	d.blank()
	d.line("Borrower loss is the liquidation penalty (seized value minus debt repaid) for A, A-partial, C, E and D (D: the discount paid to the provider). Impact slippage is the liquidator's cost there and decides only whether the liquidator acts. Baseline B sells into the market on the borrower's behalf, so B's borrower loss also carries its slippage (D-94). Unresolved exposure is the debt of every position still above its LLTV at the Monday open, times the hours from when it first became liquidatable to the open (D-97).")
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
}

func (b *bench) impactSweep(d *doc) {
	runs := b.comparable()
	d.line("## Impact sweep")
	d.blank()
	d.line("Totals over the same %d runs at each impact multiplier (0.5x, 1x and 2x of the measured impact; D-33). The facility has no impact model, so strategy D is identical on every row.", len(runs))
	d.blank()
	d.line("The sweep is non-monotonic for A, A-partial, C and E, and that is correct. A liquidator acts only when the liquidation bonus exceeds the impact cost of selling the seized collateral plus gas. A higher multiplier therefore does not just raise the cost of each liquidation: past a point it makes the liquidator walk away from positions it liquidated at a lower multiplier. Those positions then carry no penalty and no fill, so borrower loss can fall as the multiplier rises while unresolved positions and exposure grow (compare the 0.5x and 1x rows). The step comes from the liquidity cliff in the Kraken book (see the Liquidity cliff section): a sale that crosses it flips from cheap to costlier than the bonus. Baseline B sells into the market on the borrower's behalf, so its loss includes the slippage and rises with the multiplier.")
	d.blank()
	metrics := []struct {
		title string
		pick  func(baselines.Outcome) shared.Money
	}{
		{"Borrower loss (USD)", func(o baselines.Outcome) shared.Money { return o.BorrowerLoss }},
		{"Bad debt (USD)", func(o baselines.Outcome) shared.Money { return o.BadDebt }},
		{"Provider P&L (USD)", func(o baselines.Outcome) shared.Money { return o.ProviderPnL }},
	}
	for _, m := range metrics {
		d.line("%s", m.title)
		d.blank()
		d.header(append([]string{"Multiplier"}, labels()...)...)
		for i, mult := range b.sweep {
			cells := []string{mult.String()}
			for _, s := range baselines.All() {
				sum := shared.ZeroMoney()
				for _, r := range runs {
					sum = addMoney(sum, m.pick(find(r.rows[i].Outcomes, s)))
				}
				cells = append(cells, usd(sum))
			}
			d.row(cells...)
		}
		d.blank()
	}
}

func (b *bench) ltvSensitivity(d *doc) {
	runs := b.perpRuns()
	d.line("## LTV sensitivity")
	d.blank()
	d.line("The position book is spread evenly over %d LTV buckets from the start LTV to each market's maximum (D-36). Totals over the %d real weekends with a perp-reconstructed reference, at multiplier 1x, for each start LTV in basis points. The synthetic shocks carry fixed positions and are not part of this run.", b.cfg.Backtest.LTV.Buckets, len(runs))
	d.blank()
	for _, metric := range []struct {
		title string
		pick  func(baselines.Outcome) shared.Money
	}{
		{"Bad debt (USD)", func(o baselines.Outcome) shared.Money { return o.BadDebt }},
		{"Borrower loss (USD)", func(o baselines.Outcome) shared.Money { return o.BorrowerLoss }},
	} {
		d.line("%s", metric.title)
		d.blank()
		d.header(append([]string{"Start LTV (bp)"}, labels()...)...)
		for _, start := range b.cfg.Backtest.LTV.SensitivityStartBPs {
			cells := []string{strconv.Itoa(start)}
			for _, s := range baselines.All() {
				sum := shared.ZeroMoney()
				for _, r := range runs {
					sum = addMoney(sum, metric.pick(find(r.byStart[start], s)))
				}
				cells = append(cells, usd(sum))
			}
			d.row(cells...)
		}
		d.blank()
	}
}

func labels() []string {
	var out []string
	for _, s := range baselines.All() {
		out = append(out, s.Label())
	}
	return out
}

// find returns the outcome of s, or an unavailable placeholder for the strategy when absent.
func find(outs []baselines.Outcome, s baselines.Strategy) baselines.Outcome {
	for _, o := range outs {
		if o.Strategy == s {
			return o
		}
	}
	return baselines.Outcome{Strategy: s, Unavailable: "not run", BadDebt: shared.ZeroMoney(), FillVolume: shared.ZeroQuantity(),
		FillNotional: shared.ZeroMoney(), BorrowerLoss: shared.ZeroMoney(), ProviderPnL: shared.ZeroMoney(), FillVolumeUSD: shared.ZeroMoney(),
		DebtRepaid: shared.ZeroMoney(), UnresolvedExposure: shared.ZeroMoney()}
}

// addMoney adds b to a; amounts of an outcome are valid, so an error cannot occur and a is kept if it does.
func addMoney(a, b shared.Money) shared.Money {
	if !b.IsValid() {
		return a
	}
	sum, err := a.Add(b)
	if err != nil {
		return a
	}
	return sum
}

func (b *bench) realSection(d *doc, r *scenarioRun) {
	w, c := r.weekend, r.class
	d.line("### %s", r.title)
	d.blank()
	if r.kind == kindWeeknight {
		d.line("Closure %s %s: window %s to %s. Close %s, next open %s.", w.Weekday, w.FriDate.Format("2006-01-02"), stamp(w.WindowStart), stamp(w.WindowEnd), price(w.FriClose), price(w.MonOpen))
	} else {
		d.line("Window %s to %s. Friday close %s, Monday open %s.", stamp(w.WindowStart), stamp(w.WindowEnd), price(w.FriClose), price(w.MonOpen))
	}
	d.blank()
	d.line("Stress criterion: %s (%s)", c.Criterion, c.Tier)
	d.blank()
	d.line("Gap %s; perp drawdown %s.", percent(w.GapPPM), drawdown(w))
	d.blank()
	if isUnverified(w) {
		d.line("The Monday gap of this weekend is unverified: the perp-reconstructed reference and the official open agree, but a corporate action or a bad print cannot be ruled out offline (PROVISIONAL D-L7-04a).")
		d.blank()
	}
	if w.HasPerp {
		dev := deviationBP(r.input)
		step := (len(dev) + maxSpark - 1) / maxSpark
		d.line("Perp-reconstructed reference path: `%s`", Sparkline(sample(dev, step)))
		d.blank()
		d.line("The path runs %d candles of %s from %s; one character per %d candle(s); lowest %d bp, highest %d bp from the close.",
			len(r.path.Candles), r.path.Interval, stamp(r.path.Candles[0].Start), step, minOf(dev), maxOf(dev))
		d.blank()
	} else {
		d.line("This closure has no perp-reconstructed reference (it predates the perp listing); stress is judged on the gap alone.")
		d.blank()
	}
	b.table(d, r)
}

func (b *bench) syntheticSection(d *doc, r *scenarioRun) {
	d.line("### %s", r.title)
	d.blank()
	d.line("Window %s to %s. Reference price path of %s from %s to %s; official open %s.", stamp(r.input.WindowStart), stamp(r.input.WindowEnd),
		r.input.Symbol, price(r.input.FriClose), price(r.input.Path[len(r.input.Path)-1].Price), price(r.input.MonOpen))
	d.blank()
	b.table(d, r)
}

// table renders the 1x comparison of one run, with the other multipliers' borrower loss below it.
func (b *bench) table(d *doc, r *scenarioRun) {
	row := headline(r.rows)
	d.line("Multiplier %s, %d positions (stylized, not measured).", row.Multiplier, len(r.input.Positions))
	d.blank()
	d.header(columns...)
	for _, s := range baselines.All() {
		o := find(row.Outcomes, s)
		if s == baselines.StrategyD && !hasOutcome(row.Outcomes, s) && r.dReason != "" {
			d.row(naRow(s.Label(), r.dReason)...)
			continue
		}
		if o.Unavailable != "" {
			d.row(naRow(s.Label(), o.Unavailable)...)
			continue
		}
		d.row(outcomeCells(s.Label(), o)...)
	}
	d.blank()
}

func hasOutcome(outs []baselines.Outcome, s baselines.Strategy) bool {
	for _, o := range outs {
		if o.Strategy == s {
			return true
		}
	}
	return false
}

func naRow(label, reason string) []string {
	cells := []string{label, "n/a (" + reason + ")"}
	for len(cells) < len(columns) {
		cells = append(cells, "-")
	}
	return cells
}

func outcomeCells(label string, o baselines.Outcome) []string {
	return []string{
		label, usd(o.BadDebt), strconv.Itoa(o.FillCount), usd(o.FillVolumeUSD), strconv.FormatInt(o.AvgDiscountBP, 10),
		strconv.Itoa(o.PeakQueue), strconv.FormatInt(o.HighestLTVZeroBadDebtBP, 10), usd(o.BorrowerLoss), strconv.FormatInt(o.LossPerRepaidBP, 10),
		usd(o.ProviderPnL), o.TimeToResolution.String(), strconv.Itoa(o.Unresolved), usd(o.UnresolvedExposure),
	}
}

// agg sums outcomes across runs.
type agg struct {
	n                                        int
	bad, volume, loss, repaid, pnl, exposure shared.Money
	fills, peak, unresolved                  int
	discount                                 int64
	lowestLTV                                int64
	longest                                  time.Duration
}

func newAgg() *agg {
	z := shared.ZeroMoney()
	return &agg{bad: z, volume: z, loss: z, repaid: z, pnl: z, exposure: z}
}

func (a *agg) add(o baselines.Outcome) {
	if o.Unavailable != "" {
		return
	}
	if a.n == 0 || o.HighestLTVZeroBadDebtBP < a.lowestLTV {
		a.lowestLTV = o.HighestLTVZeroBadDebtBP
	}
	a.n++
	a.bad, a.loss, a.pnl = addMoney(a.bad, o.BadDebt), addMoney(a.loss, o.BorrowerLoss), addMoney(a.pnl, o.ProviderPnL)
	a.volume, a.repaid, a.exposure = addMoney(a.volume, o.FillVolumeUSD), addMoney(a.repaid, o.DebtRepaid), addMoney(a.exposure, o.UnresolvedExposure)
	a.fills += o.FillCount
	a.unresolved += o.Unresolved
	a.peak = max(a.peak, o.PeakQueue)
	a.discount += o.AvgDiscountBP
	a.longest = max(a.longest, o.TimeToResolution)
}

// lossPerRepaid is floor(loss * 10000 / repaid) in basis points, zero when nothing was repaid.
func (a *agg) lossPerRepaid() int64 {
	if !a.repaid.IsValid() || a.repaid.Sign() <= 0 {
		return 0
	}
	v := new(big.Int).Mul(a.loss.Micros(), big.NewInt(shared.BasisPointsDenominator))
	return v.Quo(v, a.repaid.Micros()).Int64()
}

func (a *agg) cells(label string) []string {
	if a.n == 0 {
		return naRow(label, "no run")
	}
	return []string{
		label, usd(a.bad), strconv.Itoa(a.fills), usd(a.volume), strconv.FormatInt(a.discount/int64(a.n), 10), strconv.Itoa(a.peak),
		strconv.FormatInt(a.lowestLTV, 10), usd(a.loss), strconv.FormatInt(a.lossPerRepaid(), 10), usd(a.pnl), a.longest.String(),
		strconv.Itoa(a.unresolved), usd(a.exposure),
	}
}

func (b *bench) chainlink(d *doc) {
	d.line("## Chainlink comparison")
	d.blank()
	if b.chainlinks == 0 {
		d.line("No comparison with Chainlink can be made: no Chainlink 24/7 data was collected, and testdata holds no Chainlink series. Every 24/7 price in this report is the perp-reconstructed reference.")
	} else {
		d.line("testdata holds %d file(s) that mention Chainlink, but this benchmark does not yet compare them with the perp-reconstructed reference.", b.chainlinks)
	}
	d.blank()
}

func (b *bench) caveats(d *doc) {
	ph := b.positions.Placeholders()
	d.line("## Caveats")
	d.blank()
	d.line("- Honest framing: today's position book is replayed on historical weekends. It is not what was borrowed on those dates, and some of the weekends predate the markets (before the perp listings and before the tokenized-equity lending markets existed).")
	d.line("- The position book is stylized (not measured): %d of %d positions.yaml entries are UNVERIFIED placeholders (market totals and maximum LTVs written without network access; PROVISIONAL D-L7-04). The COIN and MSTR totals are stylized too, of the same order of magnitude as the others (PROVISIONAL D-100). Replace them with measured totals in positions.yaml before any number here is quoted.", len(ph), entries(b.positions))
	d.line("- Stress selection is downside-only (D-99): a closure is stressed when the gap or the perp drawdown is at or below the threshold. The upside moves that the first capture counted (for example TSLA +6.87%% on 2025-09-12 and NVDA +33%% on 2026-11-20) no longer qualify. The Monday gap of %s is flagged unverified: it cannot be confirmed as a real market move offline (possible corporate action or bad print; PROVISIONAL D-L7-04a).", strings.Join(unverifiedGaps, ", "))
	d.line("- One impact snapshot (the Kraken order-book walk captured when the data was collected) is applied to every closure; the interpolation understates impact, so baselines are favoured (D-33). Depth beyond the largest measured sale is held flat, never extrapolated upward. The cliff in that book is real data (see Liquidity cliff).")
	d.line("- Baseline C treats every borrower of a market whose cap is below the liquidation LTV as sitting at the cap; a cap at or above the liquidation LTV leaves the book unchanged (PROVISIONAL D-L15-03).")
	d.line("- Strategies E and D need a perp-reconstructed reference; closures without one show n/a and are left out of the totals. Weekends before 2026-05-02 use 4h candles that leave the first hours after the Friday close and the last hours before the open uncovered.")
	d.line("- A position's token quantity is rounded up to the token unit by one shared rule for every strategy, so its collateral is worth at least its collateral_usd at the Friday close and the bucket at the maximum LTV is not liquidatable by rounding dust (D-94, PROVISIONAL D-L15-04).")
	d.line("- Weeknight closures (Monday to Thursday, regular close to the next regular open) are additional closures. A's feed resumption on a weeknight is 20:00 New York of the close date, the start of the overnight session, the analogue of Sunday 20:00 (PROVISIONAL D-101). The facility acts overnight because the overnight phase is Closed (D-08).")
	d.line("- The facility sells only what restores a position to LLTV minus %d bp (D-95), and A-partial does the same at Morpho's LIF (D-96); a full sale happens only when restoring is impossible or the position is underwater. D's unresolved count is the positions still above their LLTV at the Monday open price, including every request returned to the venue at the open.", b.bcfg.TargetBufferBP.Value())
	d.line("- The COIN and MSTR order books are thin: the COIN book fills only about 60%% of a $250k sale and about 15%% of $1M, and the MSTR book fills the whole $1M sale only at about 12%% impact, so baselines that sell into them walk away or lose heavily; read COIN and MSTR rows as the worst case of the exit depth.")
	d.line("- The COIN and MSTR books were captured on 2026-11-27 at about 17:56 UTC, a different moment from the TSLA, NVDA and META snapshots (2026-11-26 evening UTC): that Friday is the half-day session after Thanksgiving, so its depth is not that of a normal session, and one snapshot per symbol stands for every closure of the run.")
	d.line("- Weeknight perp paths use 4h candles for the older closures and 1h or 15m candles for recent ones; a 4h path leaves intra-night extremes uncovered, so the weeknight drawdowns, triggers and unresolved exposure are understated for those closures.")
	d.line("- Coverage (FR-BL-13) is computed from the benchmark's own book at the window start at two stress drops, the asset's calibrated drop and the 15%% sensitivity (D-130); the capacity is the committed share of the asset's total collateral with nothing reserved, and each position's stress sale uses the benchmark's discount cap, backtest.stress_discount_cap_bp = %d bp (D-135), clipped by D-106 to below 10000 - (lltvBoost - buffer); the same coverage at the cap's D-106 maximum, the old assumption, is kept as the sensitivity \"worst case (cap at its D-106 maximum)\" (PROVISIONAL D-122). D+coverage cuts debts to lltvBase only when coverage is below the minimum; existing boost positions are never forced to de-risk (FR-COV-09), which is the residual risk of section 5. The required capacity of section 6 is the lowest capacity level at which the gate opened in every scenario and the three headline conditions held, with the lowest qualifying discount (PROVISIONAL D-122, D-130).", b.cfg.Backtest.StressDiscountCapBP)
	d.line("- Highest LTV with zero bad debt is read at the closing price with the LTV rounded down; a bucket built at exactly its LLTV reads one basis point below it (5999 for a 6000 bp market) because the debt is rounded down and the token quantity is rounded up.")
	d.line("- The book holds long collateral, so a Monday gap up is not adverse to it. USD amounts are shown truncated to cents and token amounts to four decimals.")
	d.blank()
}

// entries counts the positions.yaml entries that can be placeholders: each market's maximum LTV and each asset total.
func entries(p runner.PositionsFile) int {
	n := 0
	for _, m := range p.Markets {
		n += 1 + len(m.Assets)
	}
	return n
}

func isUnverified(w *runner.Weekend) bool {
	id := w.Symbol + " " + w.FriDate.Format("2006-01-02")
	for _, u := range unverifiedGaps {
		if u == id {
			return true
		}
	}
	return false
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }

// percent renders parts per million as a signed percentage with four decimals.
func percent(ppm int64) string {
	sign := "+"
	if ppm < 0 {
		sign, ppm = "-", -ppm
	}
	return fmt.Sprintf("%s%d.%04d%%", sign, ppm/10000, ppm%10000)
}

func drawdown(w *runner.Weekend) string {
	if !w.HasPerp {
		return "n/a"
	}
	return percent(w.DrawdownPPM)
}

func sample(v []int64, step int) []int64 {
	if step <= 1 {
		return v
	}
	var out []int64
	for i := 0; i < len(v); i += step {
		out = append(out, v[i])
	}
	return out
}

func minOf(v []int64) int64 {
	m := v[0]
	for _, x := range v {
		m = min(m, x)
	}
	return m
}

func maxOf(v []int64) int64 {
	m := v[0]
	for _, x := range v {
		m = max(m, x)
	}
	return m
}

// usd renders money truncated toward zero to cents.
func usd(m shared.Money) string {
	if !m.IsValid() {
		return "-"
	}
	q := new(big.Int).Quo(m.Micros(), big.NewInt(10_000))
	sign := ""
	if q.Sign() < 0 {
		sign, q = "-", q.Neg(q)
	}
	h := new(big.Int)
	h.DivMod(q, big.NewInt(100), q)
	return fmt.Sprintf("%s%s.%02d", sign, h, q.Int64())
}

// tokens renders a quantity truncated to four decimals.
func tokens(q shared.Quantity) string {
	if !q.IsValid() {
		return "-"
	}
	scaled := new(big.Int).Quo(q.Units(), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)-4), nil))
	whole := new(big.Int)
	whole.DivMod(scaled, big.NewInt(10_000), scaled)
	return fmt.Sprintf("%s.%04d", whole, scaled.Int64())
}

// price renders a price with two decimals when exact to cents, else six.
func price(p shared.Price) string { return p.String() }
