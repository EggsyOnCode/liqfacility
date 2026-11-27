// Package filecalendar loads the versioned NYSE calendar YAML (D-05) and serves it as a ports.MarketCalendar.
package filecalendar

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	dateLayout = "2006-01-02"
	timeLayout = "15:04"
	// Regular session 09:30-16:00 New York wall-clock time.
	openMinutes      = 9*60 + 30
	fullCloseMinutes = 16 * 60
)

// Calendar is the loaded, immutable calendar.
type Calendar struct {
	loc      *time.Location
	version  string
	years    map[int]bool
	holidays map[int][]time.Time
	holiday  map[day]bool
	early    map[day]int // minutes after midnight of the early close
}

// day is a calendar date.
type day struct {
	y int
	m time.Month
	d int
}

type fileDoc struct {
	Version     string      `yaml:"version"`
	Years       []int       `yaml:"years"`
	Holidays    []fileEntry `yaml:"holidays"`
	EarlyCloses []fileEarly `yaml:"early_closes"`
}

type fileEntry struct {
	Date string `yaml:"date"`
	Name string `yaml:"name"`
}

type fileEarly struct {
	Date  string `yaml:"date"`
	Close string `yaml:"close"`
	Name  string `yaml:"name"`
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: filecalendar: %s", shared.ErrInvalidValue, fmt.Sprintf(format, args...))
}

// Parse strictly parses calendar YAML: unknown keys, a missing or empty
// version, bad dates or times, duplicates, weekend holidays, early closes on
// holidays or outside (09:30, 16:00), and years outside `years` all wrap
// shared.ErrInvalidValue (YAML syntax errors may be returned as is). loc is
// the reference zone.
func Parse(data []byte, loc *time.Location) (*Calendar, error) {
	if loc == nil {
		return nil, invalid("nil location")
	}
	var doc fileDoc
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, invalid("empty document")
		}
		return nil, invalid("yaml: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, invalid("trailing yaml document after the calendar")
	}
	c := &Calendar{loc: loc, version: doc.Version, years: map[int]bool{},
		holidays: map[int][]time.Time{}, holiday: map[day]bool{}, early: map[day]int{}}
	if err := c.loadYears(doc); err != nil {
		return nil, err
	}
	if err := c.loadHolidays(doc.Holidays); err != nil {
		return nil, err
	}
	if err := c.loadEarlyCloses(doc.EarlyCloses); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Calendar) loadYears(doc fileDoc) error {
	if doc.Version == "" {
		return invalid("missing version")
	}
	if len(doc.Years) == 0 {
		return invalid("missing years")
	}
	for _, y := range doc.Years {
		if c.years[y] {
			return invalid("duplicate year %d", y)
		}
		c.years[y] = true
	}
	return nil
}

// weekdayDate parses a date that must fall on a weekday of a covered year.
func (c *Calendar) weekdayDate(s string) (day, time.Time, error) {
	t, err := time.ParseInLocation(dateLayout, s, c.loc)
	if err != nil {
		return day{}, time.Time{}, invalid("bad date %q", s)
	}
	if !c.years[t.Year()] {
		return day{}, time.Time{}, invalid("date %s outside the listed years", s)
	}
	if wd := t.Weekday(); wd == time.Saturday || wd == time.Sunday {
		return day{}, time.Time{}, invalid("date %s is a weekend day", s)
	}
	return day{t.Year(), t.Month(), t.Day()}, t, nil
}

func (c *Calendar) loadHolidays(entries []fileEntry) error {
	for _, e := range entries {
		k, t, err := c.weekdayDate(e.Date)
		if err != nil {
			return err
		}
		if c.holiday[k] {
			return invalid("duplicate holiday %s", e.Date)
		}
		c.holiday[k] = true
		c.holidays[k.y] = append(c.holidays[k.y], t)
	}
	for _, hs := range c.holidays {
		sort.Slice(hs, func(i, j int) bool { return hs[i].Before(hs[j]) })
	}
	return nil
}

func (c *Calendar) loadEarlyCloses(entries []fileEarly) error {
	for _, e := range entries {
		k, _, err := c.weekdayDate(e.Date)
		if err != nil {
			return err
		}
		if c.holiday[k] {
			return invalid("early close %s is on a holiday", e.Date)
		}
		if _, dup := c.early[k]; dup {
			return invalid("duplicate early close %s", e.Date)
		}
		ct, err := time.Parse(timeLayout, e.Close)
		if err != nil {
			return invalid("bad early close time %q", e.Close)
		}
		mins := ct.Hour()*60 + ct.Minute()
		if mins <= openMinutes || mins >= fullCloseMinutes {
			return invalid("early close %s must be after 09:30 and before 16:00", e.Close)
		}
		c.early[k] = mins
	}
	return nil
}

// Load reads and parses the file; a missing file wraps fs.ErrNotExist.
func Load(path string, loc *time.Location) (*Calendar, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("filecalendar: %w", err)
	}
	return Parse(data, loc)
}

// Version returns the YAML version field.
func (c *Calendar) Version() string { return c.version }

// Holidays returns the full-day holidays of year, ascending, each as midnight of
// its date in the reference zone. A year outside the file wraps shared.ErrNotFound.
func (c *Calendar) Holidays(_ context.Context, year int) ([]time.Time, error) {
	if !c.years[year] {
		return nil, fmt.Errorf("%w: filecalendar: no calendar for %d", shared.ErrNotFound, year)
	}
	return append([]time.Time(nil), c.holidays[year]...), nil
}

// Session returns the regular session of the calendar day containing day in
// the reference zone (UTC instants). Weekends and holidays give ok false and a
// nil error; a day in a year outside the file wraps shared.ErrNotFound.
func (c *Calendar) Session(_ context.Context, at time.Time) (open, close time.Time, ok bool, err error) {
	y, m, d := at.In(c.loc).Date()
	if !c.years[y] {
		return time.Time{}, time.Time{}, false, fmt.Errorf("%w: filecalendar: no calendar for %d", shared.ErrNotFound, y)
	}
	k := day{y, m, d}
	if wd := time.Date(y, m, d, 12, 0, 0, 0, c.loc).Weekday(); wd == time.Saturday || wd == time.Sunday || c.holiday[k] {
		return time.Time{}, time.Time{}, false, nil
	}
	closeMin, early := c.early[k]
	if !early {
		closeMin = fullCloseMinutes
	}
	return c.wall(k, openMinutes), c.wall(k, closeMin), true, nil
}

func (c *Calendar) wall(k day, minutes int) time.Time {
	return time.Date(k.y, k.m, k.d, minutes/60, minutes%60, 0, 0, c.loc).UTC()
}
