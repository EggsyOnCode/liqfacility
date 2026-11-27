package scenario_test

import (
	"encoding/json"
	"math/big"
	"net/http"
	"testing"

	domevents "github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// terminal request states: nothing may be left in flight at the end of a scenario.
var terminalStates = map[string]bool{
	"filled": true, "auctioned": true, "returned_to_venue": true, "cured": true, "cancelled": true,
}

// checkCommon asserts what must hold for every scenario report: the event log
// is a gapless ordered log of catalogue events, every call went over HTTP with
// an API key and an Idempotency-Key, every request ended in a final state,
// auction fills share the clearing price (I8), fills add up to the filled
// quantity (I7), no escrow stays locked and nothing is bad debt.
func checkCommon(t *testing.T, r *scenario.Report, name string) {
	t.Helper()
	sc := loadScenario(t, name)
	expectEq(t, "report scenario", r.Scenario, sc.Name)
	expectTime(t, "report start", r.Start, sc.Start.Format("2006-01-02T15:04:05Z"))
	expectTime(t, "report end", r.End, sc.End.Format("2006-01-02T15:04:05Z"))

	known := map[string]bool{}
	for _, n := range domevents.AllNames() {
		known[n] = true
	}
	if len(r.Events) == 0 {
		t.Fatal("empty event log")
	}
	for i, e := range r.Events {
		if e.Seq != i+1 {
			t.Fatalf("event %d has Seq %d, want %d (no gaps)", i, e.Seq, i+1)
		}
		if !known[e.Name] {
			t.Errorf("event %d: %q is not in the event catalogue", i, e.Name)
		}
		if i > 0 && e.At.Before(r.Events[i-1].At) {
			t.Errorf("event %d (%s) at %s is before event %d at %s", i, e.Name, e.At, i-1, r.Events[i-1].At)
		}
		if e.At.Before(sc.Start) || e.At.After(sc.End) {
			t.Errorf("event %d (%s) at %s is outside the run", i, e.Name, e.At)
		}
	}

	// API: every action and every setup step is an HTTP call.
	var posts int
	keyUses := map[string]int{}
	for i, c := range r.API {
		if c.Seq != i+1 {
			t.Errorf("api call %d has Seq %d", i, c.Seq)
		}
		if c.Status >= http.StatusInternalServerError {
			t.Errorf("api call %d %s %s: status %d", i, c.Method, c.Path, c.Status)
		}
		if c.Credential == "" {
			t.Errorf("api call %d %s %s: no credential recorded", i, c.Method, c.Path)
		}
		if c.Code == "" && (c.Status < 200 || c.Status > 299) {
			t.Errorf("api call %d %s %s: status %d without an error code", i, c.Method, c.Path, c.Status)
		}
		if c.Method == http.MethodPost {
			posts++
			if c.IdempotencyKey == "" {
				t.Errorf("api call %d POST %s: no Idempotency-Key", i, c.Path)
			}
			if !c.Replay {
				keyUses[c.IdempotencyKey]++
			}
		}
	}
	for k, n := range keyUses {
		if n != 1 {
			t.Errorf("Idempotency-Key %q is used by %d distinct commands", k, n)
		}
	}
	for _, p := range sc.Providers {
		calls := apiCalls(r, "setup:"+p.ID)
		if len(calls) < 2 || calls[0].Path != "/v1/providers" || calls[0].Status != http.StatusCreated {
			t.Errorf("provider %s: setup calls = %+v, want registration (201) then deposit", p.ID, calls)
		}
	}
	for _, a := range sc.Actions {
		if len(apiCalls(r, a.Ref)) == 0 {
			t.Errorf("action %s (%s) produced no HTTP call", a.Ref, a.Kind)
		}
	}
	if posts < len(sc.Actions)+2*len(sc.Providers) {
		t.Errorf("only %d POSTs for %d actions and %d providers", posts, len(sc.Actions), len(sc.Providers))
	}

	// Requests end in a final state and their fills add up.
	for _, q := range r.Requests {
		if !terminalStates[q.State] {
			t.Errorf("request %s ends in %q, which is not final", q.Ref, q.State)
		}
		sum := new(big.Int)
		for _, f := range fillsOf(r, q.Ref) {
			fq, err := shared.ParseQuantity(f.Quantity)
			if err != nil {
				t.Fatalf("fill quantity %q: %v", f.Quantity, err)
			}
			sum.Add(sum, fq.Units())
		}
		filled, err := shared.ParseQuantity(q.Filled)
		if err != nil {
			t.Fatalf("request %s filled %q: %v", q.Ref, q.Filled, err)
		}
		if sum.Cmp(filled.Units()) != 0 {
			t.Errorf("request %s: fills sum to %s, filled quantity is %s (I7)", q.Ref, sum, q.Filled)
		}
	}

	// I8: every fill of one auction executes at its clearing price.
	assetOf := map[string]string{}
	for _, q := range r.Requests {
		assetOf[q.Ref] = q.Asset
	}
	for _, f := range r.Fills {
		if f.Source != scenario.FillSourceAuction {
			continue
		}
		matched := false
		for _, a := range r.Auctions {
			if a.Asset == assetOf[f.Ref] && a.ClearedAt.Equal(f.At) {
				matched = true
				if f.Price != a.ClearingPrice {
					t.Errorf("auction fill of %s at %s: price %s, clearing price %s (I8)", f.Ref, f.At, f.Price, a.ClearingPrice)
				}
			}
		}
		if !matched {
			t.Errorf("auction fill of %s at %s matches no auction clear", f.Ref, f.At)
		}
	}

	// Nothing locked, nothing owed, nothing queued at the end.
	for _, p := range r.Providers {
		expectEq(t, "provider "+p.ID+" locked", p.Locked, money(t, "0"))
	}
	for sym := range sc.Prices {
		if n := queueSizeAt(t, r, sym, sc.End); n != 0 {
			t.Errorf("queue of %s holds %d at the end", sym, n)
		}
		if _, ok := r.PeakQueue[sym]; !ok {
			t.Errorf("PeakQueue has no entry for %s", sym)
		}
	}
	expectEq(t, "bad debt", r.BadDebt, money(t, "0"))

	// The canonical encoding is valid JSON.
	b, err := r.JSON()
	if err != nil {
		t.Fatalf("Report.JSON: %v", err)
	}
	if !json.Valid(b) || len(b) == 0 || b[len(b)-1] != '\n' {
		t.Error("Report.JSON is not valid JSON with a trailing newline")
	}
}

// noEvents fails when any of the named events occurred.
func noEvents(t *testing.T, r *scenario.Report, names ...string) {
	t.Helper()
	for _, n := range names {
		if got := len(events(r, n)); got != 0 {
			t.Errorf("%d %s events, want none", got, n)
		}
	}
}
