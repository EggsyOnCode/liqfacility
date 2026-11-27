package runner_test

import (
	"bytes"
	"encoding/json"
	"io"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func btQty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// btResult is a hand-built result with many map keys, to catch map-order dependence.
func btResult(t testing.TB) *runner.Result {
	t.Helper()
	peak := map[string]int{}
	counts := 0
	for _, s := range []string{"ZZZx", "AAPLx", "TSLAx", "NVDAx", "METAx", "COINx", "MSTRx", "HOODx", "SPYx", "QQQx", "AMZNx", "GOOGLx"} {
		counts++
		peak[s] = counts % 4
	}
	start := time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)
	return &runner.Result{
		Scenario: "unit", Start: start, End: start.Add(72 * time.Hour), Ticks: 4321,
		Events: []runner.EventRecord{{Seq: 1, At: start, Name: "CommitmentPosted"}, {Seq: 2, At: start, Name: "AuctionOpened", Asset: "TSLAx"}, {Seq: 3, At: start, Name: "CommitmentPosted"}},
		Metrics: runner.Metrics{
			BadDebt: money(t, "1234.5"), FillCount: 7, FillVolume: btQty(t, "300"), FillNotional: money(t, "22860"), FillVolumeUSD: money(t, "22860"), AvgDiscountBP: 475,
			Auctions: []runner.AuctionOutcome{
				{Asset: "TSLAx", OpenedAt: start.Add(time.Hour), ClearedAt: start.Add(2 * time.Hour), ReferencePrice: "80.000000", Orders: 2, Outcome: "cleared", ClearingPrice: "75.000000", ExecutedQuantity: "100.000000000000000000"},
				{Asset: "NVDAx", OpenedAt: start.Add(3 * time.Hour), ClearedAt: start.Add(4 * time.Hour), ReferencePrice: "100.000000", Orders: 1, Outcome: "no_bids"},
			},
			PeakQueue: peak, HighestLTVZeroBadDebtBP: 6250,
		},
	}
}

// keysSorted walks one JSON document and fails when an object's keys are not in ascending bytewise order.
func keysSorted(t *testing.T, raw []byte) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	var walk func(path string)
	walk = func(path string) {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		switch tok {
		case json.Delim('{'):
			var keys []string
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					t.Fatal(err)
				}
				ks, ok := k.(string)
				if !ok {
					t.Fatalf("%s: object key token is %T, want string", path, k)
				}
				keys = append(keys, ks)
				walk(path + "." + ks)
			}
			if _, err := dec.Token(); err != nil {
				t.Fatal(err)
			}
			if !sort.StringsAreSorted(keys) {
				t.Errorf("%s: keys %v are not sorted", path, keys)
			}
		case json.Delim('['):
			for dec.More() {
				walk(path + "[]")
			}
			if _, err := dec.Token(); err != nil {
				t.Fatal(err)
			}
		}
	}
	walk("$")
	if _, err := dec.Token(); err != io.EOF {
		t.Fatalf("trailing data after the JSON document: %v", err)
	}
}

func keysOf(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// FR-BT-04: the JSON report has sorted keys, a fixed schema and no map-order dependence.
func TestFR_BT_04_JSONIsCanonical(t *testing.T) {
	first, err := btResult(t).JSON()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		again, err := btResult(t).JSON()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, again) {
			t.Fatalf("rendering %d differs from the first (byte %d)", i, firstDiff(first, again))
		}
	}
	keysSorted(t, first)
	if !bytes.HasSuffix(first, []byte("}\n")) || bytes.HasSuffix(first, []byte("\n\n")) {
		t.Errorf("report must end with exactly one newline after the closing brace")
	}
	if !bytes.Contains(first, []byte("\n  \"")) {
		t.Errorf("report is not indented with two spaces:\n%s", first)
	}
	var doc map[string]any
	if err := json.Unmarshal(first, &doc); err != nil {
		t.Fatal(err)
	}
	if got, want := keysOf(doc), []string{"end", "event_counts", "metrics", "scenario", "start", "ticks"}; !equalStrings(got, want) {
		t.Fatalf("top-level keys %v, want %v", got, want)
	}
	metrics := asMap(t, doc["metrics"])
	wantKeys := []string{"auctions", "avg_discount_bp", "bad_debt", "fill_count", "fill_notional", "fill_volume", "fill_volume_usd", "highest_ltv_zero_bad_debt_bp", "peak_queue"}
	if got := keysOf(metrics); !equalStrings(got, wantKeys) {
		t.Fatalf("metrics keys %v, want %v", got, wantKeys)
	}
	if doc["scenario"] != "unit" || doc["start"] != "2026-02-06T15:00:00Z" || doc["end"] != "2026-02-09T15:00:00Z" || doc["ticks"] != float64(4321) {
		t.Errorf("header %v %v %v %v", doc["scenario"], doc["start"], doc["end"], doc["ticks"])
	}
	counts := asMap(t, doc["event_counts"])
	if counts["CommitmentPosted"] != float64(2) || counts["AuctionOpened"] != float64(1) || len(counts) != 2 {
		t.Errorf("event_counts %v", counts)
	}
	if metrics["bad_debt"] != "1234.500000" || metrics["fill_volume"] != "300.000000000000000000" || metrics["fill_notional"] != "22860.000000" || metrics["fill_volume_usd"] != "22860.000000" ||
		metrics["fill_count"] != float64(7) || metrics["avg_discount_bp"] != float64(475) || metrics["highest_ltv_zero_bad_debt_bp"] != float64(6250) {
		t.Errorf("metrics %v", metrics)
	}
	if pq := asMap(t, metrics["peak_queue"]); len(pq) != 12 || pq["ZZZx"] == nil {
		t.Errorf("peak_queue %v", pq)
	}
	auctions := asSlice(t, metrics["auctions"])
	if len(auctions) != 2 {
		t.Fatalf("auctions %v", auctions)
	}
	a0 := asMap(t, auctions[0])
	wantAuction := []string{"asset", "cleared_at", "clearing_price", "executed_quantity", "opened_at", "orders", "outcome", "reference_price"}
	if got := keysOf(a0); !equalStrings(got, wantAuction) {
		t.Errorf("auction keys %v, want %v", got, wantAuction)
	}
	if a0["asset"] != "TSLAx" || a0["opened_at"] != "2026-02-06T16:00:00Z" || a0["cleared_at"] != "2026-02-06T17:00:00Z" || a0["clearing_price"] != "75.000000" || a0["orders"] != float64(2) {
		t.Errorf("auction %v", a0)
	}
	if a1 := asMap(t, auctions[1]); a1["outcome"] != "no_bids" || a1["clearing_price"] != "" {
		t.Errorf("auction %v", a1)
	}
}

// FR-BT-04: no wall-clock value and no floating-point rendering in either report.
func TestFR_BT_04_ReportsHaveNoWallClockOrFloats(t *testing.T) {
	r := btResult(t)
	j, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	md, err := r.Markdown()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range [][]byte{j, md} {
		s := string(b)
		for _, bad := range []string{"generated", "timestamp", "wall", "e+0", "e-0", "NaN", "Inf"} {
			if strings.Contains(s, bad) {
				t.Errorf("report contains %q", bad)
			}
		}
	}
	// Every instant in the JSON is one of the scenario's own UTC instants.
	if strings.Contains(string(j), "+00:00") || strings.Contains(string(j), "monotonic") {
		t.Error("instants must be RFC 3339 UTC with a Z suffix")
	}
}

// FR-BT-04: the Markdown report is deterministic and carries the metric table.
func TestFR_BT_04_MarkdownReport(t *testing.T) {
	first, err := btResult(t).Markdown()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		again, err := btResult(t).Markdown()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, again) {
			t.Fatalf("rendering %d differs from the first (byte %d)", i, firstDiff(first, again))
		}
	}
	s := string(first)
	if !strings.HasPrefix(s, "# Backtest report: unit\n") {
		t.Errorf("first line: %q", strings.SplitN(s, "\n", 2)[0])
	}
	for _, row := range []string{
		"| Bad debt | 1234.500000 |",
		"| Fill count | 7 |",
		"| Fill volume | 300.000000000000000000 |",
		"| Fill notional | 22860.000000 |",
		"| Average discount (bp) | 475 |",
		"| Highest LTV with zero bad debt (bp) | 6250 |",
		"| Peak queue TSLAx |",
		"## Auctions",
		"| TSLAx | cleared | 75.000000 | 100.000000000000000000 |",
		"| NVDAx | no_bids |",
	} {
		if !strings.Contains(s, row) {
			t.Errorf("Markdown lacks %q:\n%s", row, s)
		}
	}
	// Peak queue rows ascend by symbol.
	var syms []string
	for _, line := range strings.Split(s, "\n") {
		if rest, ok := strings.CutPrefix(line, "| Peak queue "); ok {
			syms = append(syms, strings.SplitN(rest, " ", 2)[0])
		}
	}
	if len(syms) != 12 || !sort.StringsAreSorted(syms) {
		t.Errorf("peak queue rows %v, want 12 in ascending order", syms)
	}
	if strings.Index(s, "| TSLAx | cleared") > strings.Index(s, "| NVDAx | no_bids") {
		t.Error("auctions are not in order of opening")
	}
	if !strings.HasSuffix(s, "\n") {
		t.Error("report must end with a newline")
	}
}

// A result without auctions or queues still renders both formats.
func TestFR_BT_04_EmptyResultRenders(t *testing.T) {
	r := &runner.Result{Scenario: "empty", Start: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), End: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Metrics: runner.Metrics{BadDebt: money(t, "0"), FillVolume: btQty(t, "0"), FillNotional: money(t, "0")}}
	j, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	keysSorted(t, j)
	var doc map[string]any
	if err := json.Unmarshal(j, &doc); err != nil {
		t.Fatal(err)
	}
	m := asMap(t, doc["metrics"])
	if a, ok := m["auctions"].([]any); !ok || len(a) != 0 {
		t.Errorf("auctions = %v, want an empty array (not null)", m["auctions"])
	}
	if pq, ok := m["peak_queue"].(map[string]any); !ok || len(pq) != 0 {
		t.Errorf("peak_queue = %v, want an empty object (not null)", m["peak_queue"])
	}
	if _, err := r.Markdown(); err != nil {
		t.Fatal(err)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func asMap(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("value is %T, want a JSON object", v)
	}
	return m
}

func asSlice(t *testing.T, v any) []any {
	t.Helper()
	a, ok := v.([]any)
	if !ok {
		t.Fatalf("value is %T, want a JSON array", v)
	}
	return a
}
