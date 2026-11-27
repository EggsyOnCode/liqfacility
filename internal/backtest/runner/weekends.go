package runner

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// PerpInterval is the candle interval of a perp path (enum, not a free string).
type PerpInterval string

// Perp intervals.
const (
	Interval15m PerpInterval = "15m"
	Interval1h  PerpInterval = "1h"
	Interval4h  PerpInterval = "4h"
)

// IsValid reports whether i is a known interval.
func (i PerpInterval) IsValid() bool { return i.Duration() > 0 }

// Duration returns the candle length; 0 for an invalid interval.
func (i PerpInterval) Duration() time.Duration {
	switch i {
	case Interval15m:
		return 15 * time.Minute
	case Interval1h:
		return time.Hour
	case Interval4h:
		return 4 * time.Hour
	}
	return 0
}

// Weekend is one row of weekends.csv: one symbol over one weekend.
type Weekend struct {
	Symbol      string
	FriDate     time.Time // UTC midnight of the Friday session date
	MonDate     time.Time // UTC midnight of the next session date (may be Tuesday after a holiday)
	WindowStart time.Time // Friday close, UTC
	WindowEnd   time.Time // Monday open, UTC
	FriClose    shared.Price
	MonOpen     shared.Price
	// GapPPM is the signed Monday gap, (open/close - 1), in parts per million, parsed exactly from gap_pct.
	GapPPM int64
	// HasPerp is false for weekends before the perp listing (perp_interval empty).
	HasPerp      bool
	PerpInterval PerpInterval // empty when !HasPerp
	PerpCandles  int
	PerpExpected int
	PerpLow      shared.Price // zero Price when !HasPerp
	// DrawdownPPM is the signed worst perp drawdown from the Friday close
	// (low/close - 1) in ppm, parsed exactly from max_drawdown_pct; 0 when !HasPerp.
	DrawdownPPM  int64
	BoatsBars    int
	SunBoatsVWAP shared.Price // zero Price when no boats data
	Flags        []string     // the ';'-separated flags column, in file order
	// Weeknight is true for a weeknight closure (D-99): FriDate is the close date,
	// MonDate the next open date, WindowStart the regular close, WindowEnd the next regular open.
	Weeknight bool
	// Weekday is the weekday column of weeknights.csv ("Mon".."Thu"); empty for weekends.
	Weekday string
}

// HasFlag reports whether flag is present.
func (w Weekend) HasFlag(flag string) bool {
	for _, f := range w.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

var weekendsHeader = strings.Split("symbol,fri_date,mon_date,window_start_utc,window_end_utc,fri_close,mon_open,gap_pct,perp_interval,perp_candles,perp_expected,perp_low,max_drawdown_pct,boats_bars,sun_boats_vwap,basis_fri_perp_vs_close,basis_sun_perp_vs_boats,basis_mon_perp_vs_open,tag,srs_gap5,flags", ",")

// weekends.csv columns that are read.
const (
	wSymbol = iota
	wFri
	wMon
	wStart
	wEnd
	wClose
	wOpen
	wGap
	wInterval
	wCandles
	wExpected
	wLow
	wDrawdown
	wBoats
	wVWAP
	wFlags = 20
)

// ParseWeekends parses weekends.csv (header exactly as the collector writes
// it: symbol,fri_date,mon_date,window_start_utc,window_end_utc,fri_close,mon_open,gap_pct,perp_interval,perp_candles,perp_expected,perp_low,max_drawdown_pct,boats_bars,sun_boats_vwap,basis_fri_perp_vs_close,basis_sun_perp_vs_boats,basis_mon_perp_vs_open,tag,srs_gap5,flags).
// Strict: a wrong header, wrong field count, malformed value, field over
// MaxFieldLen, or more than MaxRows rows is ErrInvalidValue; a repeated
// (symbol, fri_date) is ErrConflict. Further checks (ErrInvalidValue): window end
// after window start; boats_bars within 0..BoatsWindowMinutes; perp_interval empty
// requires perp_candles, perp_expected 0 and perp_low, max_drawdown_pct empty,
// while a valid perp_interval requires perp_low and max_drawdown_pct; gap_pct must
// equal mon_open/fri_close-1 within 1 ppm. Rows come back sorted by (FriDate, Symbol).
func ParseWeekends(r io.Reader) ([]Weekend, error) {
	records, err := readRecords(r, weekendsHeader)
	if err != nil {
		return nil, err
	}
	out := make([]Weekend, 0, len(records))
	seen := map[string]bool{}
	for i, rec := range records {
		w, err := parseWeekendRow(rec)
		if err != nil {
			return nil, fmt.Errorf("weekends row %d: %w", i+1, err)
		}
		key := w.Symbol + "|" + w.FriDate.Format("2006-01-02")
		if seen[key] {
			return nil, conflict("duplicate weekend %s", key)
		}
		seen[key] = true
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].FriDate.Equal(out[j].FriDate) {
			return out[i].FriDate.Before(out[j].FriDate)
		}
		return out[i].Symbol < out[j].Symbol
	})
	return out, nil
}

func parseWeekendRow(rec []string) (Weekend, error) {
	w := Weekend{Symbol: rec[wSymbol]}
	if w.Symbol == "" {
		return Weekend{}, invalid("empty symbol")
	}
	if err := parseWeekendDates(&w, rec); err != nil {
		return Weekend{}, err
	}
	if err := parseWeekendPrices(&w, rec); err != nil {
		return Weekend{}, err
	}
	if err := parseWeekendPerp(&w, rec); err != nil {
		return Weekend{}, err
	}
	if err := parseWeekendBoats(&w, rec); err != nil {
		return Weekend{}, err
	}
	if rec[wFlags] != "" {
		w.Flags = strings.Split(rec[wFlags], ";")
	}
	return w, nil
}

func parseWeekendDates(w *Weekend, rec []string) (err error) {
	if w.FriDate, err = parseDate(rec[wFri]); err != nil {
		return err
	}
	if w.MonDate, err = parseDate(rec[wMon]); err != nil {
		return err
	}
	if w.WindowStart, err = parseTimestamp(rec[wStart]); err != nil {
		return err
	}
	if w.WindowEnd, err = parseTimestamp(rec[wEnd]); err != nil {
		return err
	}
	if !w.WindowEnd.After(w.WindowStart) {
		return invalid("window end %s not after start", rec[wEnd])
	}
	return nil
}

func parseWeekendPrices(w *Weekend, rec []string) (err error) {
	if w.FriClose, err = priceOf(rec[wClose]); err != nil {
		return err
	}
	if w.MonOpen, err = priceOf(rec[wOpen]); err != nil {
		return err
	}
	if w.GapPPM, err = parsePPM(rec[wGap]); err != nil {
		return err
	}
	if d := ratioPPM(w.MonOpen, w.FriClose) - w.GapPPM; d < -1 || d > 1 {
		return invalid("gap_pct %s disagrees with the prices", rec[wGap])
	}
	return nil
}

func parseWeekendPerp(w *Weekend, rec []string) error {
	candles, err := parseCount(rec[wCandles])
	if err != nil {
		return err
	}
	expected, err := parseCount(rec[wExpected])
	if err != nil {
		return err
	}
	w.PerpCandles, w.PerpExpected = int(candles), int(expected) //nolint:gosec // bounded by the 64 byte field and MaxRows scale
	if rec[wInterval] == "" {
		if candles != 0 || expected != 0 || rec[wLow] != "" || rec[wDrawdown] != "" {
			return invalid("row without a perp interval carries perp data")
		}
		return nil
	}
	w.PerpInterval = PerpInterval(rec[wInterval])
	if !w.PerpInterval.IsValid() || rec[wLow] == "" || rec[wDrawdown] == "" {
		return invalid("perp interval %q needs a low and a drawdown", rec[wInterval])
	}
	w.HasPerp = true
	if w.PerpLow, err = priceOf(rec[wLow]); err != nil {
		return err
	}
	w.DrawdownPPM, err = parsePPM(rec[wDrawdown])
	return err
}

func parseWeekendBoats(w *Weekend, rec []string) error {
	bars, err := parseCount(rec[wBoats])
	if err != nil {
		return err
	}
	if bars > BoatsWindowMinutes {
		return invalid("boats_bars %d above %d", bars, BoatsWindowMinutes)
	}
	w.BoatsBars = int(bars)
	if rec[wVWAP] == "" {
		return nil
	}
	w.SunBoatsVWAP, err = priceOf(rec[wVWAP])
	return err
}

// LoadWeekendsFile reads path and calls ParseWeekends.
func LoadWeekendsFile(path string) ([]Weekend, error) { return loadFile(path, ParseWeekends) }
