package scenario_test

import (
	"context"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// scenarioFiles are the seven golden scenarios of srs 9.4, in order, plus the D-140 holiday weekend.
var scenarioFiles = []string{
	"01_quiet_weekend", "02_moderate_shock", "03_severe_shock", "04_thin_auction",
	"05_cures", "06_trading_halt", "07_stale_price", "08_holiday_weekend",
}

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func scenarioPath(name string) string {
	return filepath.Join(repoRoot(), "testdata", "scenarios", name+".yaml")
}

func loadScenario(t testing.TB, name string) *scenario.Scenario {
	t.Helper()
	sc, err := scenario.Load(scenarioPath(name))
	if err != nil {
		t.Fatalf("Load(%s): %v", name, err)
	}
	return sc
}

// runScenario loads and runs a scenario file over HTTP.
func runScenario(t testing.TB, name string) *scenario.Report {
	t.Helper()
	rep, err := scenario.Run(context.Background(), loadScenario(t, name), scenario.Options{Root: repoRoot()})
	if err != nil {
		t.Fatalf("Run(%s): %v", name, err)
	}
	return rep
}

// at parses an RFC 3339 instant.
func at(t testing.TB, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v.UTC()
}

// Canonical decimal strings of the domain's value objects.
func qty(t testing.TB, s string) string {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q.String()
}

func price(t testing.TB, s string) string {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p.String()
}

func money(t testing.TB, s string) string {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m.String()
}

// priceCmp compares two price strings numerically.
func priceCmp(t testing.TB, a, b string) int {
	t.Helper()
	pa, err := shared.ParsePrice(a)
	if err != nil {
		t.Fatalf("price %q: %v", a, err)
	}
	pb, err := shared.ParsePrice(b)
	if err != nil {
		t.Fatalf("price %q: %v", b, err)
	}
	return pa.Cmp(pb)
}

// events returns the events of one name in log order.
func events(r *scenario.Report, name string) []scenario.EventRecord {
	var out []scenario.EventRecord
	for _, e := range r.Events {
		if e.Name == name {
			out = append(out, e)
		}
	}
	return out
}

// eventsFor returns the events of one name about one ref in log order.
func eventsFor(r *scenario.Report, name, ref string) []scenario.EventRecord {
	var out []scenario.EventRecord
	for _, e := range events(r, name) {
		if e.Ref == ref {
			out = append(out, e)
		}
	}
	return out
}

// firstEvent returns the first event of the name about the ref (any ref when ref is "").
func firstEvent(t testing.TB, r *scenario.Report, name, ref string) scenario.EventRecord {
	t.Helper()
	for _, e := range events(r, name) {
		if ref == "" || e.Ref == ref {
			return e
		}
	}
	t.Fatalf("no %s event for ref %q", name, ref)
	return scenario.EventRecord{}
}

// phaseChange returns the MarketPhaseChanged event of the asset with the given from and to at the instant.
func phaseChange(t testing.TB, r *scenario.Report, asset, from, to string, when time.Time) scenario.EventRecord {
	t.Helper()
	for _, e := range events(r, "MarketPhaseChanged") {
		if e.Asset == asset && e.Detail["from"] == from && e.Detail["to"] == to && e.At.Equal(when) {
			return e
		}
	}
	t.Fatalf("no MarketPhaseChanged %s %s->%s at %s", asset, from, to, when.Format(time.RFC3339))
	return scenario.EventRecord{}
}

func request(t testing.TB, r *scenario.Report, ref string) scenario.RequestRecord {
	t.Helper()
	for _, q := range r.Requests {
		if q.Ref == ref {
			return q
		}
	}
	t.Fatalf("no request %q in the report", ref)
	return scenario.RequestRecord{}
}

func fillsOf(r *scenario.Report, ref string) []scenario.FillRecord {
	var out []scenario.FillRecord
	for _, f := range r.Fills {
		if f.Ref == ref {
			out = append(out, f)
		}
	}
	return out
}

func provider(t testing.TB, r *scenario.Report, id string) scenario.ProviderRecord {
	t.Helper()
	for _, p := range r.Providers {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("no provider %q in the report", id)
	return scenario.ProviderRecord{}
}

// queueSizeAt is the sampled queue size of the asset in force at the instant.
func queueSizeAt(t testing.TB, r *scenario.Report, asset string, when time.Time) int {
	t.Helper()
	size, found := 0, false
	for _, s := range r.QueueSizes {
		if s.Asset == asset && !s.At.After(when) {
			size, found = s.Size, true
		}
	}
	if !found {
		t.Fatalf("no queue sample of %s at or before %s", asset, when.Format(time.RFC3339))
	}
	return size
}

func eventIndex(r *scenario.Report, name, ref string) int {
	for i, e := range r.Events {
		if e.Name == name && (ref == "" || e.Ref == ref) {
			return i
		}
	}
	return -1
}

func apiCalls(r *scenario.Report, ref string) []scenario.APICall {
	var out []scenario.APICall
	for _, c := range r.API {
		if c.Ref == ref {
			out = append(out, c)
		}
	}
	return out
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

func sortedCopy(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}

// expectTime fails unless got equals the RFC 3339 instant want.
func expectTime(t testing.TB, what string, got time.Time, want string) {
	t.Helper()
	if !got.Equal(at(t, want)) {
		t.Errorf("%s = %s, want %s", what, got.UTC().Format(time.RFC3339), want)
	}
}

// expectEq fails unless got equals want.
func expectEq[T comparable](t testing.TB, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// requireFinalStates checks the final state (and cancel reason) of requests by ref.
func requireStates(t testing.TB, r *scenario.Report, want map[string]string) {
	t.Helper()
	for ref, state := range want {
		if got := request(t, r, ref).State; got != state {
			t.Errorf("request %s state = %q, want %q", ref, got, state)
		}
	}
}
