package filecalendar

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const nyseFile = "../../../../testdata/calendars/nyse.yaml"

var _ ports.MarketCalendar = (*Calendar)(nil)

var nyc = func() *time.Location {
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return l
}()

func ny(y int, mo time.Month, d, h, mi int) time.Time { return time.Date(y, mo, d, h, mi, 0, 0, nyc) }

func load(t *testing.T) *Calendar {
	t.Helper()
	c, err := Load(nyseFile, nyc)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return c
}

const minimal = `version: "t-1"
years: [2026]
holidays:
  - {date: "2026-01-01", name: "New Year's Day"}
early_closes:
  - {date: "2026-11-27", close: "13:00", name: "Day after Thanksgiving"}
`

func mustParse(t *testing.T, y string) *Calendar {
	t.Helper()
	c, err := Parse([]byte(y), nyc)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return c
}

func dates(ts []time.Time) []string {
	var out []string
	for _, x := range ts {
		out = append(out, x.In(nyc).Format("2006-01-02"))
	}
	return out
}

func eq(a, b []string) bool {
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

// TestD05_CommittedFileIsVersionedAndCitesTheSource: the committed YAML carries
// a version field and cites the official NYSE schedule.
func TestD05_CommittedFileIsVersionedAndCitesTheSource(t *testing.T) {
	raw, err := os.ReadFile(nyseFile)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "version:") || !strings.Contains(strings.ToLower(s), "nyse.com") || !strings.Contains(s, "#") {
		t.Fatal("the file needs a version field and a comment citing nyse.com")
	}
	c := load(t)
	if c.Version() == "" {
		t.Fatal("empty version")
	}
}

// TestFR_MKT_02_NYSEHolidays2025To2027: the official full-day holidays.
func TestFR_MKT_02_NYSEHolidays2025To2027(t *testing.T) {
	c := load(t)
	want := map[int][]string{
		2025: {"2025-01-01", "2025-01-09", "2025-01-20", "2025-02-17", "2025-04-18", "2025-05-26", "2025-06-19", "2025-07-04", "2025-09-01", "2025-11-27", "2025-12-25"},
		2026: {"2026-01-01", "2026-01-19", "2026-02-16", "2026-04-03", "2026-05-25", "2026-06-19", "2026-07-03", "2026-09-07", "2026-11-26", "2026-12-25"},
		2027: {"2027-01-01", "2027-01-18", "2027-02-15", "2027-03-26", "2027-05-31", "2027-06-18", "2027-07-05", "2027-09-06", "2027-11-25", "2027-12-24"},
	}
	for y, w := range want {
		got, err := c.Holidays(context.Background(), y)
		if err != nil {
			t.Fatalf("Holidays(%d): %v", y, err)
		}
		if !eq(dates(got), w) {
			t.Fatalf("Holidays(%d) = %v, want %v", y, dates(got), w)
		}
		for i, h := range got {
			if !h.Equal(time.Date(h.In(nyc).Year(), h.In(nyc).Month(), h.In(nyc).Day(), 0, 0, 0, 0, nyc)) {
				t.Fatalf("holiday %d is not midnight New York: %s", i, h)
			}
		}
	}
}

// TestFR_MKT_02_HolidaysOutOfCoverage: years outside 2025-2027 are not found.
func TestFR_MKT_02_HolidaysOutOfCoverage(t *testing.T) {
	c := load(t)
	for _, y := range []int{2024, 2028, 0, -1} {
		if _, err := c.Holidays(context.Background(), y); !errors.Is(err, shared.ErrNotFound) {
			t.Fatalf("Holidays(%d): %v, want ErrNotFound", y, err)
		}
	}
}

// TestD10_SessionRegularDay: Session(day) (open, close, ok, err).
func TestD10_SessionRegularDay(t *testing.T) {
	c := load(t)
	ctx := context.Background()
	for _, day := range []time.Time{ny(2026, 1, 12, 0, 0), ny(2026, 1, 12, 12, 0), ny(2026, 1, 12, 23, 59), time.Date(2026, 1, 12, 15, 0, 0, 0, time.UTC)} {
		o, cl, ok, err := c.Session(ctx, day)
		if err != nil || !ok {
			t.Fatalf("Session(%s): ok=%v err=%v", day, ok, err)
		}
		if !o.Equal(ny(2026, 1, 12, 9, 30)) || !cl.Equal(ny(2026, 1, 12, 16, 0)) {
			t.Fatalf("Session(%s) = %s..%s", day, o.In(nyc), cl.In(nyc))
		}
	}
}

// TestD06_SessionUsesInjectedZoneAndDST: the session is New York wall-clock time
// on both sides of the DST changes.
func TestD06_SessionUsesInjectedZoneAndDST(t *testing.T) {
	c := load(t)
	ctx := context.Background()
	cases := []struct {
		day           time.Time
		openZ, closeZ time.Time
	}{
		{ny(2026, 3, 6, 12, 0), time.Date(2026, 3, 6, 14, 30, 0, 0, time.UTC), time.Date(2026, 3, 6, 21, 0, 0, 0, time.UTC)},
		{ny(2026, 3, 9, 12, 0), time.Date(2026, 3, 9, 13, 30, 0, 0, time.UTC), time.Date(2026, 3, 9, 20, 0, 0, 0, time.UTC)},
		{ny(2026, 10, 30, 12, 0), time.Date(2026, 10, 30, 13, 30, 0, 0, time.UTC), time.Date(2026, 10, 30, 20, 0, 0, 0, time.UTC)},
		{ny(2026, 11, 2, 12, 0), time.Date(2026, 11, 2, 14, 30, 0, 0, time.UTC), time.Date(2026, 11, 2, 21, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		o, cl, ok, err := c.Session(ctx, tc.day)
		if err != nil || !ok || !o.Equal(tc.openZ) || !cl.Equal(tc.closeZ) {
			t.Fatalf("Session(%s) = %s %s ok=%v err=%v, want %s %s", tc.day, o, cl, ok, err, tc.openZ, tc.closeZ)
		}
	}
	// 03:00Z on Monday 2026-01-12 is still Sunday evening in New York: not a trading day.
	if _, _, ok, err := c.Session(ctx, time.Date(2026, 1, 12, 3, 0, 0, 0, time.UTC)); err != nil || ok {
		t.Fatalf("Sunday evening New York must not be a trading day: ok=%v err=%v", ok, err)
	}
	// The zone is injected: a UTC-zone calendar puts the same session at 09:30 UTC.
	cu, err := Load(nyseFile, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	o, _, ok, err := cu.Session(ctx, time.Date(2026, 1, 12, 12, 0, 0, 0, time.UTC))
	if err != nil || !ok || !o.Equal(time.Date(2026, 1, 12, 9, 30, 0, 0, time.UTC)) {
		t.Fatalf("UTC-zone session open %s ok=%v err=%v", o, ok, err)
	}
}

// TestD10_SessionNonTradingDays: weekends and holidays give ok=false, no error;
// Good Friday, July 3 and Christmas observed days included.
func TestD10_SessionNonTradingDays(t *testing.T) {
	c := load(t)
	ctx := context.Background()
	for _, d := range []time.Time{ny(2026, 1, 10, 12, 0), ny(2026, 1, 11, 12, 0), ny(2026, 4, 3, 12, 0), ny(2026, 7, 3, 12, 0),
		ny(2026, 11, 26, 12, 0), ny(2025, 1, 9, 12, 0), ny(2027, 6, 18, 12, 0), ny(2027, 12, 24, 12, 0), ny(2026, 12, 25, 0, 0)} {
		o, cl, ok, err := c.Session(ctx, d)
		if err != nil || ok {
			t.Fatalf("Session(%s): ok=%v err=%v, want non-trading", d.In(nyc).Format("2006-01-02"), ok, err)
		}
		if !o.IsZero() || !cl.IsZero() {
			t.Fatalf("non-trading day must return zero times, got %s %s", o, cl)
		}
	}
	// 2025 Dec 31 and 2027 Dec 31 trade (no Saturday-holiday observance).
	for _, d := range []time.Time{ny(2027, 12, 31, 12, 0), ny(2025, 12, 31, 12, 0), ny(2025, 12, 26, 12, 0)} {
		if _, _, ok, err := c.Session(ctx, d); err != nil || !ok {
			t.Fatalf("Session(%s) should trade: ok=%v err=%v", d, ok, err)
		}
	}
}

// TestD10_SessionHalfDays: early closes at 13:00 (FR-MKT-02).
func TestD10_SessionHalfDays(t *testing.T) {
	c := load(t)
	ctx := context.Background()
	for _, d := range []time.Time{ny(2025, 7, 3, 12, 0), ny(2025, 11, 28, 12, 0), ny(2025, 12, 24, 12, 0), ny(2026, 11, 27, 12, 0), ny(2026, 12, 24, 12, 0), ny(2027, 11, 26, 12, 0)} {
		o, cl, ok, err := c.Session(ctx, d)
		y, m, dd := d.Date()
		if err != nil || !ok || !o.Equal(ny(y, m, dd, 9, 30)) || !cl.Equal(ny(y, m, dd, 13, 0)) {
			t.Fatalf("Session(%s) = %s %s ok=%v err=%v, want 09:30-13:00", d.Format("2006-01-02"), o.In(nyc), cl.In(nyc), ok, err)
		}
	}
	// Holiday eves that are NOT early closes: 2026-07-02, 2027-07-02, 2027-12-23.
	for _, d := range []time.Time{ny(2026, 7, 2, 12, 0), ny(2027, 7, 2, 12, 0), ny(2027, 12, 23, 12, 0), ny(2026, 11, 25, 12, 0)} {
		_, cl, ok, _ := c.Session(ctx, d)
		y, m, dd := d.Date()
		if !ok || !cl.Equal(ny(y, m, dd, 16, 0)) {
			t.Fatalf("Session(%s) must be a full day, close %s", d.Format("2006-01-02"), cl.In(nyc))
		}
	}
}

// TestFR_MKT_02_SessionOutOfCoverage: days outside the covered years are an
// error wrapping ErrNotFound, not a silent trading day.
func TestFR_MKT_02_SessionOutOfCoverage(t *testing.T) {
	c := load(t)
	for _, d := range []time.Time{ny(2024, 12, 31, 12, 0), ny(2028, 1, 3, 12, 0), ny(2031, 6, 2, 12, 0)} {
		if _, _, _, err := c.Session(context.Background(), d); !errors.Is(err, shared.ErrNotFound) {
			t.Fatalf("Session(%s): %v, want ErrNotFound", d.Format("2006-01-02"), err)
		}
	}
	// Edges of coverage work.
	if _, _, ok, err := c.Session(context.Background(), ny(2025, 1, 2, 12, 0)); err != nil || !ok {
		t.Fatalf("first covered trading day: %v %v", ok, err)
	}
	if _, _, ok, err := c.Session(context.Background(), ny(2027, 12, 31, 12, 0)); err != nil || !ok {
		t.Fatalf("last covered day: %v %v", ok, err)
	}
}

// TestFR_MKT_02_LoadAcceptsCommittedFileDeterministically: two loads agree.
func TestFR_MKT_02_LoadIsDeterministic(t *testing.T) {
	a, b := load(t), load(t)
	if a.Version() != b.Version() {
		t.Fatal("version differs")
	}
	for y := 2025; y <= 2027; y++ {
		ha, _ := a.Holidays(context.Background(), y)
		hb, _ := b.Holidays(context.Background(), y)
		if !eq(dates(ha), dates(hb)) {
			t.Fatalf("year %d differs", y)
		}
	}
}

// TestD05_StrictParsing: every malformed document is rejected with ErrInvalidValue.
func TestD05_StrictParsing(t *testing.T) {
	bad := map[string]string{
		"unknown top-level key":        minimal + "extra: 1\n",
		"unknown holiday key":          strings.Replace(minimal, `name: "New Year's Day"}`, `name: "x", color: red}`, 1),
		"unknown early key":            strings.Replace(minimal, `close: "13:00"`, `close: "13:00", lunch: 1`, 1),
		"missing version":              strings.Replace(minimal, `version: "t-1"`+"\n", "", 1),
		"empty version":                strings.Replace(minimal, `"t-1"`, `""`, 1),
		"missing years":                strings.Replace(minimal, "years: [2026]\n", "", 1),
		"empty years":                  strings.Replace(minimal, "[2026]", "[]", 1),
		"bad date":                     strings.Replace(minimal, "2026-01-01", "2026-13-01", 1),
		"not a date":                   strings.Replace(minimal, "2026-01-01", "new year", 1),
		"duplicate holiday":            strings.Replace(minimal, "holidays:\n", "holidays:\n  - {date: \"2026-01-01\", name: \"dup\"}\n", 1),
		"weekend holiday":              strings.Replace(minimal, "2026-01-01", "2026-01-03", 1),
		"holiday outside years":        strings.Replace(minimal, "2026-01-01", "2027-01-01", 1),
		"early on holiday":             strings.Replace(minimal, "2026-11-27", "2026-01-01", 1),
		"early on weekend":             strings.Replace(minimal, "2026-11-27", "2026-11-28", 1),
		"early bad time":               strings.Replace(minimal, `"13:00"`, `"25:00"`, 1),
		"early before open":            strings.Replace(minimal, `"13:00"`, `"09:00"`, 1),
		"early at open":                strings.Replace(minimal, `"13:00"`, `"09:30"`, 1),
		"early at or after full close": strings.Replace(minimal, `"13:00"`, `"16:00"`, 1),
		"duplicate early close":        strings.Replace(minimal, "early_closes:\n", "early_closes:\n  - {date: \"2026-11-27\", close: \"12:00\", name: \"dup\"}\n", 1),
		"early outside years":          strings.Replace(minimal, "2026-11-27", "2027-11-26", 1),
		"year not number":              strings.Replace(minimal, "[2026]", "[twenty]", 1),
		"duplicate years":              strings.Replace(minimal, "[2026]", "[2026, 2026]", 1),
	}
	for name, y := range bad {
		t.Run(name, func(t *testing.T) {
			c, err := Parse([]byte(y), nyc)
			if err == nil {
				t.Fatalf("accepted")
			}
			if c != nil {
				t.Fatalf("calendar must be nil on error")
			}
			if name != "year not number" && !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("error %v does not wrap ErrInvalidValue", err)
			}
		})
	}
	for name, y := range map[string]string{"empty": "", "garbage": "{{{{", "list": "- a\n- b\n", "tabs": "version:\t[\n"} {
		if _, err := Parse([]byte(y), nyc); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	if _, err := Parse([]byte(minimal), nil); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("nil location: %v", err)
	}
}

// TestD05_MinimalDocumentParses: a small valid document works, with no early closes allowed to be absent.
func TestD05_MinimalDocumentParses(t *testing.T) {
	c := mustParse(t, minimal)
	if c.Version() != "t-1" {
		t.Fatalf("version %q", c.Version())
	}
	hs, err := c.Holidays(context.Background(), 2026)
	if err != nil || !eq(dates(hs), []string{"2026-01-01"}) {
		t.Fatalf("%v %v", dates(hs), err)
	}
	if _, err := c.Holidays(context.Background(), 2025); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("year not in file: %v", err)
	}
	noEarly := mustParse(t, "version: v\nyears: [2026]\nholidays: []\nearly_closes: []\n")
	if _, _, ok, err := noEarly.Session(context.Background(), ny(2026, 1, 1, 12, 0)); err != nil || !ok {
		t.Fatalf("no holidays: Thursday trades: %v %v", ok, err)
	}
	// Order of entries in the file does not matter; Holidays is ascending.
	rev := mustParse(t, "version: v\nyears: [2026]\nholidays:\n  - {date: \"2026-12-25\", name: b}\n  - {date: \"2026-01-01\", name: a}\nearly_closes: []\n")
	hs, _ = rev.Holidays(context.Background(), 2026)
	if !eq(dates(hs), []string{"2026-01-01", "2026-12-25"}) {
		t.Fatalf("not ascending: %v", dates(hs))
	}
}

// TestFR_MKT_02_LoadMissingFile: a missing file is reported, not an empty calendar.
func TestFR_MKT_02_LoadMissingFile(t *testing.T) {
	c, err := Load(nyseFile+".missing", nyc)
	if !errors.Is(err, fs.ErrNotExist) || c != nil {
		t.Fatalf("got %v %v", c, err)
	}
	dir := t.TempDir()
	bad := dir + "/bad.yaml"
	if err := os.WriteFile(bad, []byte(minimal+"surprise: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad, nyc); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("strict load: %v", err)
	}
}

// TestFR_MKT_01_CalendarDrivesSchedule: the file calendar plugged into the
// schedule gives Good Friday, half-day and DST behaviour end to end.
func TestFR_MKT_01_CalendarDrivesSchedule(t *testing.T) {
	c := load(t)
	m, err := schedule.NewMarket(schedule.Config{Location: nyc, AuctionDuration: 15 * time.Minute, Sessions: ctxless{c}})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := shared.NewAssetID("TSLA", "ethereum", "0xTSLA")
	cases := []struct {
		at    time.Time
		phase shared.MarketPhase
	}{
		{ny(2026, 4, 3, 10, 0), shared.MarketPhaseClosed},    // Good Friday
		{ny(2026, 4, 5, 20, 5), shared.MarketPhaseReopening}, // Sunday 20:00 window
		{ny(2026, 4, 6, 10, 0), shared.MarketPhaseOpen},
		{ny(2026, 11, 27, 12, 59), shared.MarketPhaseOpen}, // half day
		{ny(2026, 11, 27, 13, 0), shared.MarketPhaseClosed},
		{ny(2027, 3, 26, 11, 0), shared.MarketPhaseClosed}, // Good Friday 2027
		{time.Date(2026, 3, 9, 13, 30, 0, 0, time.UTC), shared.MarketPhaseReopening},
		{time.Date(2026, 11, 2, 14, 30, 0, 0, time.UTC), shared.MarketPhaseReopening},
	}
	for _, tc := range cases {
		p, err := m.PhaseAt(a, tc.at, nil)
		if err != nil || p.Phase != tc.phase {
			t.Fatalf("at %s: %v %v, want %s", tc.at, p.Phase, err, tc.phase)
		}
	}
	// 2026 has 251 trading days.
	ts, err := m.Transitions(a, ny(2025, 12, 31, 12, 0), ny(2026, 12, 31, 23, 59), nil)
	if err != nil {
		t.Fatal(err)
	}
	opens := 0
	for _, x := range ts {
		if x.Trigger == "regular_open" {
			opens++
		}
	}
	if opens != 251 {
		t.Fatalf("%d trading days in 2026, want 251", opens)
	}
}

type ctxless struct{ c *Calendar }

func (w ctxless) Session(day time.Time) (time.Time, time.Time, bool, error) {
	return w.c.Session(context.Background(), day)
}
