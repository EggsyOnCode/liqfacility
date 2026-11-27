package runner

import (
	"fmt"
	"io"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// BoatsWindowMinutes is the length of the Sunday 20:00-20:59 ET window in one-minute bars.
const BoatsWindowMinutes = 60

// BoatsBar is one one-minute overnight (Blue Ocean) bar.
type BoatsBar struct {
	Start  time.Time // UTC
	Open   shared.Price
	High   shared.Price
	Low    shared.Price
	Close  shared.Price
	Volume shared.Quantity
	Trades int64
	VWAP   shared.Price
}

// OvernightBoats holds overnight_boats.csv.
type OvernightBoats struct{ bars map[string][]BoatsBar }

var boatsHeader = []string{"symbol", "weekend_fri", "sunday", "t_utc", "t_et", "open", "high", "low", "close", "volume", "trades", "vwap"}

func boatsKey(symbol string, fri time.Time) string {
	return symbol + "|" + fri.UTC().Format("2006-01-02")
}

// ParseOvernightBoats parses overnight_boats.csv (header
// symbol,weekend_fri,sunday,t_utc,t_et,open,high,low,close,volume,trades,vwap).
// A repeated (symbol, weekend_fri, t_utc) is ErrConflict; other strict-format
// violations are ErrInvalidValue.
func ParseOvernightBoats(r io.Reader) (OvernightBoats, error) {
	records, err := readRecords(r, boatsHeader)
	if err != nil {
		return OvernightBoats{}, err
	}
	b := OvernightBoats{bars: map[string][]BoatsBar{}}
	seen := map[string]bool{}
	for i, rec := range records {
		key, bar, err := parseBoatsRow(rec)
		if err != nil {
			return OvernightBoats{}, fmt.Errorf("boats row %d: %w", i+1, err)
		}
		dup := key + "|" + bar.Start.Format(time.RFC3339)
		if seen[dup] {
			return OvernightBoats{}, conflict("duplicate boats bar %s", dup)
		}
		seen[dup] = true
		b.bars[key] = append(b.bars[key], bar)
	}
	for _, bars := range b.bars {
		sort.Slice(bars, func(i, j int) bool { return bars[i].Start.Before(bars[j].Start) })
	}
	return b, nil
}

func parseBoatsRow(rec []string) (string, BoatsBar, error) {
	var bar BoatsBar
	if rec[0] == "" {
		return "", bar, invalid("empty symbol")
	}
	fri, err := parseDate(rec[1])
	if err != nil {
		return "", bar, err
	}
	if bar.Start, err = parseTimestamp(rec[3]); err != nil {
		return "", bar, err
	}
	prices := []*shared.Price{&bar.Open, &bar.High, &bar.Low, &bar.Close}
	for i, dst := range prices {
		if *dst, err = priceOf(rec[5+i]); err != nil {
			return "", bar, err
		}
	}
	if bar.Volume, err = shared.ParseQuantity(rec[9]); err != nil {
		return "", bar, err
	}
	if bar.Trades, err = parseCount(rec[10]); err != nil {
		return "", bar, err
	}
	bar.VWAP, err = priceOf(rec[11])
	return boatsKey(rec[0], fri), bar, err
}

// LoadOvernightBoatsFile reads path and calls ParseOvernightBoats.
func LoadOvernightBoatsFile(path string) (OvernightBoats, error) {
	return loadFile(path, ParseOvernightBoats)
}

// Bars returns the bars of symbol for the weekend whose Friday is fri, ascending; empty when none.
func (b OvernightBoats) Bars(symbol string, fri time.Time) []BoatsBar {
	src := b.bars[boatsKey(symbol, fri)]
	out := make([]BoatsBar, len(src))
	copy(out, src)
	return out
}

// VWAP is floor(sum(vwap_i * volume_i) / sum(volume_i)) at price scale over the
// weekend's bars; no bars is ErrNotFound, zero total volume ErrInvalidValue.
func (b OvernightBoats) VWAP(symbol string, fri time.Time) (shared.Price, error) {
	bars := b.bars[boatsKey(symbol, fri)]
	if len(bars) == 0 {
		return shared.Price{}, fmt.Errorf("%w: no boats bars for %s", shared.ErrNotFound, boatsKey(symbol, fri))
	}
	num, vol := new(big.Int), new(big.Int)
	for _, bar := range bars {
		u := bar.Volume.Units()
		num.Add(num, new(big.Int).Mul(bar.VWAP.Micros(), u))
		vol.Add(vol, u)
	}
	if vol.Sign() == 0 {
		return shared.Price{}, invalid("boats volume is zero for %s", boatsKey(symbol, fri))
	}
	return shared.NewPrice(num.Div(num, vol))
}

// MissingMinutes is BoatsWindowMinutes - len(Bars); no bars is ErrNotFound.
func (b OvernightBoats) MissingMinutes(symbol string, fri time.Time) (int, error) {
	n := len(b.bars[boatsKey(symbol, fri)])
	if n == 0 {
		return 0, fmt.Errorf("%w: no boats bars for %s", shared.ErrNotFound, boatsKey(symbol, fri))
	}
	return BoatsWindowMinutes - n, nil
}
