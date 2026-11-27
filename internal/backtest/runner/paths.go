package runner

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"path/filepath"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// PerpCandle is one Hyperliquid candle of the perp-reconstructed reference.
type PerpCandle struct {
	Start  time.Time // UTC
	Open   shared.Price
	High   shared.Price
	Low    shared.Price
	Close  shared.Price
	Volume shared.Quantity
	Trades int64
}

// PerpPath is the candle series of one symbol over one weekend (paths/SYMBOL_FRIDAY.csv).
type PerpPath struct {
	Interval PerpInterval
	Candles  []PerpCandle // strictly ascending Start
}

var pathHeader = []string{"t_utc", "t_et", "open", "high", "low", "close", "volume", "trades", "interval"}

// ParsePerpPath parses paths/*.csv (header t_utc,t_et,open,high,low,close,volume,trades,interval).
// Strict: the interval column must be the same valid value on every row,
// starts strictly ascending and aligned to the interval, high >= max(open,
// close), low <= min(open, close); otherwise ErrInvalidValue. An empty file
// (header only) is ErrInvalidValue.
func ParsePerpPath(r io.Reader) (PerpPath, error) {
	records, err := readRecords(r, pathHeader)
	if err != nil {
		return PerpPath{}, err
	}
	if len(records) == 0 {
		return PerpPath{}, invalid("perp path has no candles")
	}
	p := PerpPath{Interval: PerpInterval(records[0][8])}
	if !p.Interval.IsValid() {
		return PerpPath{}, invalid("perp interval %q", records[0][8])
	}
	for i, rec := range records {
		if PerpInterval(rec[8]) != p.Interval {
			return PerpPath{}, invalid("row %d: interval %q differs from %q", i+1, rec[8], p.Interval)
		}
		c, err := parseCandle(rec, p.Interval)
		if err != nil {
			return PerpPath{}, fmt.Errorf("perp path row %d: %w", i+1, err)
		}
		if i > 0 && !c.Start.After(p.Candles[i-1].Start) {
			return PerpPath{}, invalid("row %d: candle starts not strictly ascending", i+1)
		}
		p.Candles = append(p.Candles, c)
	}
	return p, nil
}

func parseCandle(rec []string, iv PerpInterval) (PerpCandle, error) {
	var c PerpCandle
	var err error
	if c.Start, err = parseTimestamp(rec[0]); err != nil {
		return c, err
	}
	if c.Start.Unix()%int64(iv.Duration()/time.Second) != 0 || c.Start.Nanosecond() != 0 {
		return c, invalid("candle start %s not aligned to %s", rec[0], iv)
	}
	prices := []*shared.Price{&c.Open, &c.High, &c.Low, &c.Close}
	for i, dst := range prices {
		if *dst, err = priceOf(rec[2+i]); err != nil {
			return c, err
		}
	}
	if c.High.Cmp(c.Open) < 0 || c.High.Cmp(c.Close) < 0 || c.Low.Cmp(c.Open) > 0 || c.Low.Cmp(c.Close) > 0 {
		return c, invalid("candle %s violates high/low bounds", rec[0])
	}
	if c.Volume, err = shared.ParseQuantity(rec[6]); err != nil {
		return c, err
	}
	c.Trades, err = parseCount(rec[7])
	return c, err
}

// LoadPerpPathFile reads path and calls ParsePerpPath.
func LoadPerpPathFile(path string) (PerpPath, error) { return loadFile(path, ParsePerpPath) }

// PathKey identifies one path file.
type PathKey struct {
	Symbol  string
	FriDate time.Time
}

// LoadPerpPaths loads dir/SYMBOL_YYYY-MM-DD.csv for every weekend with HasPerp
// and checks each with Weekend.CheckPath. A missing file is ErrNotFound.
func LoadPerpPaths(dir string, weekends []Weekend) (map[PathKey]PerpPath, error) {
	out := map[PathKey]PerpPath{}
	for _, w := range weekends {
		if !w.HasPerp {
			continue
		}
		name := w.Symbol + "_" + w.FriDate.Format("2006-01-02") + ".csv"
		if filepath.Base(name) != name {
			return nil, invalid("symbol %q is not a file name part", w.Symbol)
		}
		p, err := LoadPerpPathFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: perp path %s", shared.ErrNotFound, name)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := w.CheckPath(p); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[PathKey{Symbol: w.Symbol, FriDate: w.FriDate}] = p
	}
	return out, nil
}

// CheckPath verifies the path against the weekend row: same interval and
// len(Candles) == PerpCandles, else ErrInvalidValue.
func (w Weekend) CheckPath(p PerpPath) error {
	if p.Interval != w.PerpInterval || len(p.Candles) != w.PerpCandles {
		return invalid("path (%s, %d candles) differs from weekend row (%s, %d)", p.Interval, len(p.Candles), w.PerpInterval, w.PerpCandles)
	}
	return nil
}

// Gaps returns the Start of every missing candle between the first and last candle.
func (p PerpPath) Gaps() []time.Time {
	var gaps []time.Time
	step := p.Interval.Duration()
	for i := 1; i < len(p.Candles); i++ {
		for t := p.Candles[i-1].Start.Add(step); t.Before(p.Candles[i].Start); t = t.Add(step) {
			gaps = append(gaps, t)
		}
	}
	return gaps
}

// Coverage describes how well the candles span a window.
type Coverage struct {
	// Lead is max(0, firstCandle.Start - from): window time before the first candle.
	Lead time.Duration
	// Trail is max(0, to - lastCandle.End): window time after the last candle.
	Trail time.Duration
	// Missing is len(Gaps()).
	Missing int
}

// Coverage computes the coverage of [from, to) (D-32 interval/coverage flags).
func (p PerpPath) Coverage(from, to time.Time) Coverage {
	cov := Coverage{Missing: len(p.Gaps())}
	if len(p.Candles) == 0 {
		return cov
	}
	if lead := p.Candles[0].Start.Sub(from); lead > 0 {
		cov.Lead = lead
	}
	end := p.Candles[len(p.Candles)-1].Start.Add(p.Interval.Duration())
	if trail := to.Sub(end); trail > 0 {
		cov.Trail = trail
	}
	return cov
}

// WorstDrawdownPPM is floor((min low over candles overlapping [from, to)) /
// friClose - 1) in ppm. A candle overlaps when Start+interval > from and
// Start < to. No overlapping candle is ErrNotFound; invalid friClose or
// to <= from is ErrInvalidValue.
func (p PerpPath) WorstDrawdownPPM(friClose shared.Price, from, to time.Time) (int64, error) {
	if !friClose.IsValid() || !to.After(from) {
		return 0, invalid("drawdown needs a valid close and a non-empty window")
	}
	var low *big.Int
	step := p.Interval.Duration()
	for _, c := range p.Candles {
		if !c.Start.Add(step).After(from) || !c.Start.Before(to) {
			continue
		}
		if m := c.Low.Micros(); low == nil || m.Cmp(low) < 0 {
			low = m
		}
	}
	if low == nil {
		return 0, fmt.Errorf("%w: no perp candle overlaps the window", shared.ErrNotFound)
	}
	lowPrice, err := shared.NewPrice(low)
	if err != nil {
		return 0, err
	}
	return ratioPPM(lowPrice, friClose), nil
}
