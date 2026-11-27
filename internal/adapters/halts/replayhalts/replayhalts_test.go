package replayhalts

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/calendar/filecalendar"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var _ ports.HaltFeed = (*Feed)(nil)

const header = "symbol,chain,address,start,resumption\n"

func utc(d, h, m int) time.Time { return time.Date(2026, 1, d, h, m, 0, 0, time.UTC) }

func rfc(t time.Time) string { return t.Format(time.RFC3339) }

func asset(sym string) shared.AssetID {
	a, _ := shared.NewAssetID(sym, "ethereum", "0x"+sym)
	return a
}

func row(sym string, start, res time.Time) string {
	r := ""
	if !res.IsZero() {
		r = rfc(res)
	}
	return sym + ",ethereum,0x" + sym + "," + rfc(start) + "," + r + "\n"
}

func parse(t *testing.T, body string) *Feed {
	t.Helper()
	f, err := Parse(strings.NewReader(header + body))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return f
}

func sym(hs []schedule.Halt) []string {
	var out []string
	for _, h := range hs {
		out = append(out, h.Asset.Symbol()+"@"+h.Start.UTC().Format("02T15:04"))
	}
	return out
}

func same(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

// TestFR_MKT_03_ParseValidCSV: fields round trip, resumption may be empty.
func TestFR_MKT_03_ParseValidCSV(t *testing.T) {
	f := parse(t, row("TSLA", utc(12, 15, 0), utc(12, 15, 30))+row("AAPL", utc(13, 15, 0), time.Time{}))
	got, err := f.HaltsBetween(context.Background(), utc(12, 0, 0), utc(14, 0, 0))
	if err != nil || len(got) != 2 {
		t.Fatalf("%v %v", got, err)
	}
	h := got[0]
	if h.Asset != asset("TSLA") || !h.Start.Equal(utc(12, 15, 0)) || !h.Resumption.Equal(utc(12, 15, 30)) {
		t.Fatalf("halt %+v", h)
	}
	if got[1].Asset != asset("AAPL") || !got[1].Resumption.IsZero() {
		t.Fatalf("open-ended halt %+v", got[1])
	}
	// Offsets are normalised.
	f2 := parse(t, "TSLA,ethereum,0xTSLA,2026-01-12T10:00:00-05:00,2026-01-12T10:30:00-05:00\n")
	a2, _ := f2.ActiveHalts(context.Background(), utc(12, 15, 10))
	if len(a2) != 1 || !a2[0].Start.Equal(utc(12, 15, 0)) {
		t.Fatalf("offset times: %+v", a2)
	}
	// A header-only file is an empty feed.
	if e := parse(t, ""); e == nil {
		t.Fatal("nil feed")
	}
}

// TestFR_MKT_03_ParseRejectsBadInput: strict, ErrInvalidValue.
func TestFR_MKT_03_ParseRejectsBadInput(t *testing.T) {
	good := row("TSLA", utc(12, 15, 0), utc(12, 15, 30))
	bad := map[string]string{
		"no header":         good,
		"wrong header":      "asset,start,resumption\n" + good,
		"extra column":      header + "TSLA,ethereum,0xTSLA,2026-01-12T15:00:00Z,2026-01-12T15:30:00Z,x\n",
		"short row":         header + "TSLA,ethereum,0xTSLA,2026-01-12T15:00:00Z\n",
		"empty symbol":      header + ",ethereum,0xTSLA,2026-01-12T15:00:00Z,\n",
		"empty chain":       header + "TSLA,,0xTSLA,2026-01-12T15:00:00Z,\n",
		"empty address":     header + "TSLA,ethereum,,2026-01-12T15:00:00Z,\n",
		"bad start":         header + "TSLA,ethereum,0xTSLA,yesterday,\n",
		"empty start":       header + "TSLA,ethereum,0xTSLA,,\n",
		"bad resumption":    header + "TSLA,ethereum,0xTSLA,2026-01-12T15:00:00Z,soon\n",
		"resumption=start":  header + "TSLA,ethereum,0xTSLA,2026-01-12T15:00:00Z,2026-01-12T15:00:00Z\n",
		"resumption<start":  header + "TSLA,ethereum,0xTSLA,2026-01-12T15:00:00Z,2026-01-12T14:00:00Z\n",
		"date without zone": header + "TSLA,ethereum,0xTSLA,2026-01-12 15:00:00,\n",
	}
	for name, body := range bad {
		t.Run(name, func(t *testing.T) {
			f, err := Parse(strings.NewReader(body))
			if !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("got %v, want ErrInvalidValue", err)
			}
			if f != nil {
				t.Fatal("feed must be nil on error")
			}
		})
	}
	if _, err := Parse(strings.NewReader("")); err == nil {
		t.Fatal("empty input accepted")
	}
}

// TestFR_MKT_03_LoadFile: reads a file; a missing file is fs.ErrNotExist.
func TestFR_MKT_03_LoadFile(t *testing.T) {
	p := t.TempDir() + "/halts.csv"
	if err := os.WriteFile(p, []byte(header+row("TSLA", utc(12, 15, 0), utc(12, 15, 30))), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if hs, _ := f.ActiveHalts(context.Background(), utc(12, 15, 10)); len(hs) != 1 {
		t.Fatalf("%v", hs)
	}
	if _, err := Load(p + ".nope"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}

// TestFR_MKT_03_ActiveHalts: Start <= at and (no resumption or resumption > at),
// across assets, ordered by (Start, asset).
func TestFR_MKT_03_ActiveHalts(t *testing.T) {
	f := parse(t,
		row("TSLA", utc(12, 15, 0), utc(12, 16, 0))+
			row("AAPL", utc(12, 15, 0), utc(12, 15, 30))+
			row("MSFT", utc(12, 14, 0), time.Time{})+
			row("NVDA", utc(12, 17, 0), utc(12, 18, 0))+
			row("AMZN", utc(11, 10, 0), utc(11, 11, 0)))
	cases := []struct {
		at   time.Time
		want []string
	}{
		{utc(12, 13, 59), nil},
		{utc(12, 14, 0), []string{"MSFT@12T14:00"}},
		{utc(12, 15, 0), []string{"MSFT@12T14:00", "AAPL@12T15:00", "TSLA@12T15:00"}}, // start inclusive; (Start, asset)
		{utc(12, 15, 29), []string{"MSFT@12T14:00", "AAPL@12T15:00", "TSLA@12T15:00"}},
		{utc(12, 15, 30), []string{"MSFT@12T14:00", "TSLA@12T15:00"}}, // resumption exclusive
		{utc(12, 16, 0), []string{"MSFT@12T14:00"}},
		{utc(12, 17, 0), []string{"MSFT@12T14:00", "NVDA@12T17:00"}},
		{utc(12, 18, 0), []string{"MSFT@12T14:00"}},
	}
	for _, c := range cases {
		got, err := f.ActiveHalts(context.Background(), c.at)
		if err != nil || !same(sym(got), c.want) {
			t.Fatalf("at %s: %v %v, want %v", c.at, sym(got), err, c.want)
		}
	}
}

// TestD51_HaltsBetweenSemantics: halts overlapping (from, to], including those
// that started and resumed inside it, in force at from, or never resumed.
func TestD51_HaltsBetweenSemantics(t *testing.T) {
	// Window (12:00, 13:00].
	from, to := utc(12, 12, 0), utc(12, 13, 0)
	type c struct {
		name       string
		start, res time.Time
		in         bool
	}
	cases := []c{
		{"started and resumed inside", utc(12, 12, 20), utc(12, 12, 40), true},
		{"started inside, resumes after", utc(12, 12, 30), utc(12, 14, 0), true},
		{"started inside, never resumes", utc(12, 12, 30), time.Time{}, true},
		{"in force at from, resumes inside", utc(12, 11, 0), utc(12, 12, 30), true},
		{"in force at from, resumes after", utc(12, 11, 0), utc(12, 14, 0), true},
		{"in force at from, never resumes", utc(12, 11, 0), time.Time{}, true},
		{"resumption exactly at to belongs", utc(12, 11, 0), utc(12, 13, 0), true},
		{"start exactly at to belongs", utc(12, 13, 0), utc(12, 14, 0), true},
		{"start exactly at to, no resumption", utc(12, 13, 0), time.Time{}, true},
		{"start exactly at from, resumes inside (in force at from)", utc(12, 12, 0), utc(12, 12, 30), true},
		{"resumption exactly at from is excluded", utc(12, 11, 0), utc(12, 12, 0), false},
		{"resumed before from", utc(12, 10, 0), utc(12, 11, 0), false},
		{"starts after to", utc(12, 13, 0).Add(time.Second), utc(12, 14, 0), false},
		{"starts long after", utc(13, 9, 0), utc(13, 10, 0), false},
		{"spans the whole window", utc(12, 9, 0), utc(12, 20, 0), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := parse(t, row("TSLA", tc.start, tc.res))
			got, err := f.HaltsBetween(context.Background(), from, to)
			if err != nil {
				t.Fatal(err)
			}
			if (len(got) == 1) != tc.in || len(got) > 1 {
				t.Fatalf("got %v, in=%v", sym(got), tc.in)
			}
		})
	}
}

// TestD51_HaltsBetweenOrderAndCopy: ordered by (Start, asset); the returned
// slice is a copy the caller may modify.
func TestD51_HaltsBetweenOrderAndCopy(t *testing.T) {
	f := parse(t,
		row("TSLA", utc(12, 15, 0), utc(12, 16, 0))+
			row("AAPL", utc(12, 15, 0), utc(12, 15, 30))+
			row("MSFT", utc(12, 14, 0), utc(12, 14, 30))+
			row("NVDA", utc(12, 13, 0), time.Time{}))
	want := []string{"NVDA@12T13:00", "MSFT@12T14:00", "AAPL@12T15:00", "TSLA@12T15:00"}
	got, err := f.HaltsBetween(context.Background(), utc(12, 12, 0), utc(12, 20, 0))
	if err != nil || !same(sym(got), want) {
		t.Fatalf("%v %v", sym(got), err)
	}
	got[0], got[3] = got[3], got[0]
	again, _ := f.HaltsBetween(context.Background(), utc(12, 12, 0), utc(12, 20, 0))
	if !same(sym(again), want) {
		t.Fatalf("feed state was modified by the caller: %v", sym(again))
	}
	// File order does not matter.
	g := parse(t, row("TSLA", utc(12, 15, 0), utc(12, 16, 0))+row("NVDA", utc(12, 13, 0), time.Time{})+row("AAPL", utc(12, 15, 0), utc(12, 15, 30))+row("MSFT", utc(12, 14, 0), utc(12, 14, 30)))
	got2, _ := g.HaltsBetween(context.Background(), utc(12, 12, 0), utc(12, 20, 0))
	if !same(sym(got2), want) {
		t.Fatalf("order depends on file order: %v", sym(got2))
	}
}

// TestD51_HaltsBetweenErrors: a reversed window is ErrInvalidValue; an empty
// feed gives no halts; cancelled contexts are not required to matter.
func TestD51_HaltsBetweenErrors(t *testing.T) {
	f := parse(t, row("TSLA", utc(12, 15, 0), utc(12, 16, 0)))
	if _, err := f.HaltsBetween(context.Background(), utc(12, 20, 0), utc(12, 12, 0)); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("got %v", err)
	}
	e := parse(t, "")
	if hs, err := e.HaltsBetween(context.Background(), utc(12, 0, 0), utc(13, 0, 0)); err != nil || len(hs) != 0 {
		t.Fatalf("%v %v", hs, err)
	}
	if hs, err := e.ActiveHalts(context.Background(), utc(12, 0, 0)); err != nil || len(hs) != 0 {
		t.Fatalf("%v %v", hs, err)
	}
}

const auction = 15 * time.Minute

// TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks: the scheduler's two-tick
// use of HaltsBetween(cursor - auction, now) (D-90) feeds schedule.Transitions: the halt that
// began and resumed between ticks yields Closed then Reopening, once.
func TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks(t *testing.T) {
	nyc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	cal, err := filecalendar.Load("../../../../testdata/calendars/nyse.yaml", nyc)
	if err != nil {
		t.Fatal(err)
	}
	m, err := schedule.NewMarket(schedule.Config{Location: nyc, AuctionDuration: auction, Sessions: sess{cal}})
	if err != nil {
		t.Fatal(err)
	}
	a := asset("TSLA")
	// 10:00-10:10 New York on Monday 2026-01-12 is 15:00-15:10Z.
	f := parse(t, row("TSLA", utc(12, 15, 0), utc(12, 15, 10)))
	tick1, tick2, tick3 := utc(12, 14, 50), utc(12, 15, 20), utc(12, 15, 40)
	var all []schedule.Transition
	for _, w := range [][2]time.Time{{tick1, tick2}, {tick2, tick3}} {
		// D-90: look back one auction duration so a halt that resumed before
		// the window start still shapes the phase inside it.
		hs, err := f.HaltsBetween(context.Background(), w[0].Add(-auction), w[1])
		if err != nil {
			t.Fatal(err)
		}
		ts, err := m.Transitions(a, w[0], w[1], hs)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, ts...)
	}
	if len(all) != 3 || all[0].To != shared.MarketPhaseClosed || all[1].To != shared.MarketPhaseReopening || all[1].Trigger != "halt_resumption" || all[2].To != shared.MarketPhaseOpen {
		t.Fatalf("got %+v", all)
	}
}

type sess struct{ c *filecalendar.Calendar }

func (s sess) Session(day time.Time) (time.Time, time.Time, bool, error) {
	return s.c.Session(context.Background(), day)
}
