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
	"Strategy", "Bad debt", "Fill count", "Fill volume", "Average discount (bp)", "Peak queue",
	"Highest LTV with zero bad debt (bp)", "Borrower loss", "Provider P&L", "Time to resolution", "Unresolved",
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
	b.comparison(d)
	b.impactSweep(d)
	b.ltvSensitivity(d)
	d.line("## Weekends")
	d.blank()
	for _, r := range b.real {
		b.realSection(d, r)
	}
	for _, r := range b.synthetic {
		b.syntheticSection(d, r)
	}
	b.chainlink(d)
	b.caveats(d)
	return []byte(d.sb.String())
}

func (b *bench) intro(d *doc) {
	cfg := b.bcfg
	d.line("# Benchmark report")
	d.blank()
	d.line("Five strategies read identical scenario inputs and are deterministic: A frozen feed, B blocked until open, C static LTV cap, D facility (the production application services driven through the backtest runner) and E 24/7 continuous. Every 24/7 price is the perp-reconstructed reference. All arithmetic is fixed point.")
	d.blank()
	d.line("Run configuration: impact multipliers %s; Baseline B participation %d bp per one-minute slice; Baseline C cap %d bp; hedging cost %d bp of the seized value; gas %s USD per liquidation. The impact curve is the Kraken order-book walk of the underlying market, interpolated so that it understates impact (D-33).",
		multiplierList(b), cfg.ParticipationBP.Value(), cfg.StaticCapBP.Value(), cfg.HedgeCostBP.Value(), usd(cfg.Gas))
	d.blank()
	d.line("Covered: %d real stressed weekends (%d with a perp-reconstructed reference) and %d synthetic shocks. Stress thresholds %d bp primary and %d bp top-up (D-35).",
		len(b.real), len(b.perpRuns()), len(b.synthetic), b.cfg.Backtest.StressThresholdBP, b.cfg.Backtest.StressTopUpBP)
	d.blank()
}

func multiplierList(b *bench) string {
	parts := make([]string, len(b.sweep))
	for i, m := range b.sweep {
		parts[i] = m.String()
	}
	return strings.Join(parts, ", ")
}

// perpRuns are the real weekends with a perp-reconstructed reference: the ones where all five strategies run.
func (b *bench) perpRuns() []*scenarioRun {
	var out []*scenarioRun
	for _, r := range b.real {
		if r.weekend.HasPerp {
			out = append(out, r)
		}
	}
	return out
}

// comparable are the runs where all five strategies are available.
func (b *bench) comparable() []*scenarioRun {
	return append(b.perpRuns(), b.synthetic...)
}

func (b *bench) comparison(d *doc) {
	runs := b.comparable()
	d.line("## Comparison")
	d.blank()
	d.line("Totals over the %d weekends and shocks on which all five strategies run (real weekends with a perp-reconstructed reference, and both synthetic shocks), at multiplier 1x. Bad debt, fill count, fill volume, borrower loss, provider P&L and unresolved are sums; average discount is the mean over the runs; peak queue and time to resolution are the maximum; highest LTV with zero bad debt is the minimum, the level safe on every run.", len(runs))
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
		FillNotional: shared.ZeroMoney(), BorrowerLoss: shared.ZeroMoney(), ProviderPnL: shared.ZeroMoney()}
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
	d.line("Window %s to %s. Friday close %s, Monday open %s.", stamp(w.WindowStart), stamp(w.WindowEnd), price(w.FriClose), price(w.MonOpen))
	d.blank()
	d.line("Stress criterion: %s (%s)", c.Criterion, c.Tier)
	d.blank()
	d.line("Monday gap %s; perp drawdown %s.", percent(w.GapPPM), drawdown(w))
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
		d.line("The path runs %d candles of %s from %s; one character per %d candle(s); lowest %d bp, highest %d bp from the Friday close.",
			len(r.path.Candles), r.path.Interval, stamp(r.path.Candles[0].Start), step, minOf(dev), maxOf(dev))
		d.blank()
	} else {
		d.line("This weekend has no perp-reconstructed reference (it predates the perp listing); stress is judged on the Monday gap alone.")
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
	d.line("Multiplier %s, %d positions.", row.Multiplier, len(r.input.Positions))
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
		label, usd(o.BadDebt), strconv.Itoa(o.FillCount), tokens(o.FillVolume), strconv.FormatInt(o.AvgDiscountBP, 10),
		strconv.Itoa(o.PeakQueue), strconv.FormatInt(o.HighestLTVZeroBadDebtBP, 10), usd(o.BorrowerLoss), usd(o.ProviderPnL),
		o.TimeToResolution.String(), strconv.Itoa(o.Unresolved),
	}
}

// agg sums outcomes across runs.
type agg struct {
	n                        int
	bad, notional, loss, pnl shared.Money
	volume                   shared.Quantity
	fills, peak, unresolved  int
	discount                 int64
	lowestLTV                int64
	longest                  time.Duration
}

func newAgg() *agg {
	return &agg{bad: shared.ZeroMoney(), notional: shared.ZeroMoney(), loss: shared.ZeroMoney(), pnl: shared.ZeroMoney(), volume: shared.ZeroQuantity()}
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
	if v, err := a.volume.Add(o.FillVolume); err == nil {
		a.volume = v
	}
	a.fills += o.FillCount
	a.unresolved += o.Unresolved
	a.peak = max(a.peak, o.PeakQueue)
	a.discount += o.AvgDiscountBP
	a.longest = max(a.longest, o.TimeToResolution)
}

func (a *agg) cells(label string) []string {
	if a.n == 0 {
		return naRow(label, "no run")
	}
	return []string{
		label, usd(a.bad), strconv.Itoa(a.fills), tokens(a.volume), strconv.FormatInt(a.discount/int64(a.n), 10), strconv.Itoa(a.peak),
		strconv.FormatInt(a.lowestLTV, 10), usd(a.loss), usd(a.pnl), a.longest.String(), strconv.Itoa(a.unresolved),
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
	d.line("- %d of %d positions.yaml entries are UNVERIFIED placeholders (market totals and maximum LTVs written without network access; PROVISIONAL D-L7-04). Replace them with measured totals in positions.yaml before any number here is quoted.", len(ph), entries(b.positions))
	d.line("- The Monday gap of %s is flagged unverified: it cannot be confirmed as a real market move offline (possible corporate action or bad print; PROVISIONAL D-L7-04a).", strings.Join(unverifiedGaps, ", "))
	d.line("- One impact snapshot (the Kraken order-book walk captured when the data was collected) is applied to every weekend; the interpolation understates impact, so baselines are favoured (D-33). Depth beyond the largest measured sale is held flat, never extrapolated upward.")
	d.line("- Baseline C treats every borrower of a market whose cap is below the liquidation LTV as sitting at the cap; a cap at or above the liquidation LTV leaves the book unchanged (PROVISIONAL D-L15-03).")
	d.line("- Strategies E and D need a perp-reconstructed reference; weekends without one show n/a and are left out of the totals. Weekends before 2026-05-02 use 4h candles that leave the first hours after the Friday close and the last hours before the open uncovered.")
	d.line("- A position's token quantity is rounded up to the token unit, so its collateral is worth exactly its collateral_usd at the Friday close and the bucket at the maximum LTV is not liquidatable by rounding dust (PROVISIONAL D-L15-04).")
	d.line("- The book holds long collateral, so a Monday gap up is not adverse to it: weekends labelled stressed by a gap up show few or no liquidations. USD amounts are shown truncated to cents and token amounts to four decimals.")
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
