package runner

// JSON renders the result as canonical JSON: two-space indentation, every
// object's keys in ascending bytewise order, a trailing newline, no wall-clock
// value and no dependence on map iteration order (FR-BT-04). Keys: the top
// level has scenario, start, end, ticks, event_counts (event name to count) and
// metrics; metrics has auctions (objects with asset, opened_at, cleared_at,
// reference_price, orders, outcome, clearing_price, executed_quantity),
// avg_discount_bp, bad_debt, fill_count, fill_notional, fill_volume,
// highest_ltv_zero_bad_debt_bp and peak_queue (symbol to size). Money, price and
// quantity values are the decimal strings of their types; instants are RFC 3339 UTC.
func (r *Result) JSON() ([]byte, error) { panic("unimplemented") }

// Markdown renders the result as Markdown, deterministic like JSON. The first
// line is "# Backtest report: <scenario>". Metrics are table rows of the form
// "| <label> | <value> |" with the labels "Bad debt", "Fill count", "Fill volume",
// "Fill notional", "Average discount (bp)", "Highest LTV with zero bad debt (bp)"
// and one "Peak queue <SYMBOL>" row per asset in ascending symbol order. Auctions
// follow under "## Auctions" as rows "| <asset> | <outcome> | <clearing price> |
// <executed quantity> |" in order of opening.
func (r *Result) Markdown() ([]byte, error) { panic("unimplemented") }
