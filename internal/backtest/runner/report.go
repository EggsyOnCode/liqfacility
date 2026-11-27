package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// JSON renders the result as canonical JSON: two-space indentation, every
// object's keys in ascending bytewise order, a trailing newline, no wall-clock
// value and no dependence on map iteration order (FR-BT-04). Keys: the top
// level has scenario, start, end, ticks, event_counts (event name to count) and
// metrics; metrics has auctions (objects with asset, opened_at, cleared_at,
// reference_price, orders, outcome, clearing_price, executed_quantity),
// avg_discount_bp, bad_debt, fill_count, fill_notional, fill_volume, fill_volume_usd,
// highest_ltv_zero_bad_debt_bp and peak_queue (symbol to size). Money, price and
// quantity values are the decimal strings of their types; instants are RFC 3339 UTC.
func (r *Result) JSON() ([]byte, error) {
	counts := map[string]int{}
	for _, e := range r.Events {
		counts[e.Name]++
	}
	peak := map[string]int{}
	for k, v := range r.Metrics.PeakQueue {
		peak[k] = v
	}
	m := r.Metrics
	doc := map[string]any{
		"scenario": r.Scenario, "start": instant(r.Start), "end": instant(r.End), "ticks": r.Ticks, "event_counts": counts,
		"metrics": map[string]any{
			"auctions": auctionDocs(m.Auctions), "avg_discount_bp": m.AvgDiscountBP, "bad_debt": m.BadDebt.String(),
			"fill_count": m.FillCount, "fill_notional": m.FillNotional.String(), "fill_volume": m.FillVolume.String(),
			"fill_volume_usd":              m.FillVolumeUSD.String(),
			"highest_ltv_zero_bad_debt_bp": m.HighestLTVZeroBadDebtBP, "peak_queue": peak,
		},
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func instant(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func auctionDocs(as []AuctionOutcome) []any {
	out := make([]any, 0, len(as))
	for _, a := range as {
		out = append(out, map[string]any{
			"asset": a.Asset, "opened_at": instant(a.OpenedAt), "cleared_at": instant(a.ClearedAt), "reference_price": a.ReferencePrice,
			"orders": a.Orders, "outcome": a.Outcome, "clearing_price": a.ClearingPrice, "executed_quantity": a.ExecutedQuantity,
		})
	}
	return out
}

// Markdown renders the result as Markdown, deterministic like JSON. The first
// line is "# Backtest report: <scenario>". Metrics are table rows of the form
// "| <label> | <value> |" with the labels "Bad debt", "Fill count", "Fill volume",
// "Fill volume (USD)", "Fill notional", "Average discount (bp)", "Highest LTV with zero bad debt (bp)"
// and one "Peak queue <SYMBOL>" row per asset in ascending symbol order. Auctions
// follow under "## Auctions" as rows "| <asset> | <outcome> | <clearing price> |
// <executed quantity> |" in order of opening.
func (r *Result) Markdown() ([]byte, error) {
	var b bytes.Buffer
	m := r.Metrics
	fmt.Fprintf(&b, "# Backtest report: %s\n\n", r.Scenario)
	fmt.Fprintf(&b, "Window %s to %s, %d ticks.\n\n", instant(r.Start), instant(r.End), r.Ticks)
	b.WriteString("## Metrics\n\n| Metric | Value |\n| --- | --- |\n")
	fmt.Fprintf(&b, "| Bad debt | %s |\n| Fill count | %d |\n| Fill volume | %s |\n| Fill volume (USD) | %s |\n| Fill notional | %s |\n", m.BadDebt, m.FillCount, m.FillVolume, m.FillVolumeUSD, m.FillNotional)
	fmt.Fprintf(&b, "| Average discount (bp) | %d |\n| Highest LTV with zero bad debt (bp) | %d |\n", m.AvgDiscountBP, m.HighestLTVZeroBadDebtBP)
	syms := make([]string, 0, len(m.PeakQueue))
	for s := range m.PeakQueue {
		syms = append(syms, s)
	}
	sort.Strings(syms)
	for _, s := range syms {
		fmt.Fprintf(&b, "| Peak queue %s | %d |\n", s, m.PeakQueue[s])
	}
	b.WriteString("\n## Auctions\n\n| Asset | Outcome | Clearing price | Executed quantity |\n| --- | --- | --- | --- |\n")
	for _, a := range m.Auctions {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", a.Asset, a.Outcome, a.ClearingPrice, a.ExecutedQuantity)
	}
	return b.Bytes(), nil
}
