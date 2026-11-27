package schedule

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	pOpen    = shared.MarketPhaseOpen
	pClosed  = shared.MarketPhaseClosed
	pReopen  = shared.MarketPhaseReopening
	trNone   = events.ReopeningTriggerNone
	trOpen   = events.ReopeningTriggerRegularOpen
	trWeek   = events.ReopeningTriggerWeekendResumption
	trHalt   = events.ReopeningTriggerHaltResumption
	auction  = 15 * time.Minute
	dateFmt  = "2006-01-02"
	noExpect = ""
)

var nyc = func() *time.Location {
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return l
}()

// ny builds an instant in New York time.
func ny(y int, mo time.Month, d, h, mi int) time.Time { return time.Date(y, mo, d, h, mi, 0, 0, nyc) }

// at builds an instant in New York time with seconds.
func nys(y int, mo time.Month, d, h, mi, s int) time.Time {
	return time.Date(y, mo, d, h, mi, s, 0, nyc)
}

func utcT(y int, mo time.Month, d, h, mi int) time.Time {
	return time.Date(y, mo, d, h, mi, 0, 0, time.UTC)
}

func mustAsset(t testing.TB, sym string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(sym, "ethereum", "0x"+sym)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// NYSE data 2025-2027, the same facts as testdata/calendars/nyse.yaml.
var testHolidays = map[string]bool{
	"2025-01-01": true, "2025-01-09": true, "2025-01-20": true, "2025-02-17": true, "2025-04-18": true,
	"2025-05-26": true, "2025-06-19": true, "2025-07-04": true, "2025-09-01": true, "2025-11-27": true, "2025-12-25": true,
	"2026-01-01": true, "2026-01-19": true, "2026-02-16": true, "2026-04-03": true, "2026-05-25": true,
	"2026-06-19": true, "2026-07-03": true, "2026-09-07": true, "2026-11-26": true, "2026-12-25": true,
	"2027-01-01": true, "2027-01-18": true, "2027-02-15": true, "2027-03-26": true, "2027-05-31": true,
	"2027-06-18": true, "2027-07-05": true, "2027-09-06": true, "2027-11-25": true, "2027-12-24": true,
}

var testEarly = map[string]bool{
	"2025-07-03": true, "2025-11-28": true, "2025-12-24": true, "2026-11-27": true, "2026-12-24": true, "2027-11-26": true,
}

// fakeCal is a SessionSource over the NYSE test data; it counts calls and can fail.
type fakeCal struct {
	err   error
	calls int
}

func (f *fakeCal) Session(day time.Time) (open, close time.Time, ok bool, err error) {
	f.calls++
	if f.err != nil {
		return time.Time{}, time.Time{}, false, f.err
	}
	d := day.In(nyc)
	if d.Year() < 2025 || d.Year() > 2027 {
		return time.Time{}, time.Time{}, false, fmt.Errorf("%w: no calendar for %d", shared.ErrNotFound, d.Year())
	}
	key := d.Format(dateFmt)
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday || testHolidays[key] {
		return time.Time{}, time.Time{}, false, nil
	}
	o := time.Date(d.Year(), d.Month(), d.Day(), 9, 30, 0, 0, nyc).UTC()
	c := time.Date(d.Year(), d.Month(), d.Day(), 16, 0, 0, 0, nyc).UTC()
	if testEarly[key] {
		c = time.Date(d.Year(), d.Month(), d.Day(), 13, 0, 0, 0, nyc).UTC()
	}
	return o, c, true, nil
}

func newMarket(t testing.TB, dur time.Duration) *Market {
	t.Helper()
	m, err := NewMarket(Config{Location: nyc, AuctionDuration: dur, Sessions: &fakeCal{}})
	if err != nil {
		t.Fatalf("NewMarket: %v", err)
	}
	return m
}

func halt(a shared.AssetID, start, resume time.Time) Halt {
	return Halt{Asset: a, Start: start.UTC(), Resumption: resume.UTC()}
}

// tr is an expected transition.
type tr struct {
	at      time.Time
	from    shared.MarketPhase
	to      shared.MarketPhase
	trigger events.ReopeningTrigger
	until   time.Time // zero: not checked
}

func checkTransitions(t *testing.T, got []Transition, want []tr) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d transitions, want %d:\n%s", len(got), len(want), fmtTransitions(got))
	}
	for i, w := range want {
		g := got[i]
		if !g.At.Equal(w.at) || g.From != w.from || g.To != w.to || g.Trigger != w.trigger {
			t.Fatalf("transition %d: got %s, want {%s %s->%s %q}\nall:\n%s", i, fmtTr(g),
				w.at.In(nyc).Format(time.RFC3339), w.from, w.to, w.trigger, fmtTransitions(got))
		}
		if !w.until.IsZero() && !g.ValidUntil.Equal(w.until) {
			t.Fatalf("transition %d (%s): ValidUntil %s, want %s", i, fmtTr(g),
				g.ValidUntil.In(nyc).Format(time.RFC3339), w.until.In(nyc).Format(time.RFC3339))
		}
	}
}

func fmtTr(g Transition) string {
	return fmt.Sprintf("{%s %s->%s %q until %s}", g.At.In(nyc).Format("2006-01-02T15:04:05Z07:00"), g.From, g.To, g.Trigger,
		g.ValidUntil.In(nyc).Format("2006-01-02T15:04:05Z07:00"))
}

func fmtTransitions(ts []Transition) string {
	s := ""
	for _, g := range ts {
		s += "  " + fmtTr(g) + "\n"
	}
	return s
}

func mustTransitions(t testing.TB, m *Market, a shared.AssetID, from, to time.Time, h []Halt) []Transition {
	t.Helper()
	ts, err := m.Transitions(a, from, to, h)
	if err != nil {
		t.Fatalf("Transitions(%s, %s]: %v", from, to, err)
	}
	return ts
}

func mustPhase(t testing.TB, m *Market, a shared.AssetID, at time.Time, h []Halt) PhaseState {
	t.Helper()
	p, err := m.PhaseAt(a, at, h)
	if err != nil {
		t.Fatalf("PhaseAt(%s): %v", at, err)
	}
	return p
}

func errorsIs(err, target error) bool { return err != nil && errors.Is(err, target) }

func osReadDir(dir string) ([]string, error) {
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es {
		n := e.Name()
		if strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") {
			out = append(out, n)
		}
	}
	return out, nil
}

func osReadFile(t testing.TB, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func containsOutsideComments(src, needle string) bool {
	for _, line := range strings.Split(src, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		if strings.Contains(line, needle) {
			return true
		}
	}
	return false
}
