package pooldepth

import (
	"io"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var bookHeader = []string{"snapshot_utc", "side", "price", "volume", "level_ts"}

// ParseKrakenBook parses a testdata/pools/kraken_*_book.csv file (header
// snapshot_utc,side,price,volume,level_ts). One snapshot_utc per file; side is
// "bids" or "asks"; the same bounds as NewFileDepth apply.
func ParseKrakenBook(r io.Reader) (impact.Book, error) {
	records, err := readRecords(r, bookHeader)
	if err != nil {
		return impact.Book{}, err
	}
	var (
		bids, asks []impact.Level
		at         time.Time
	)
	for i, rec := range records {
		t, err := parseTime(rec[0])
		if err != nil {
			return impact.Book{}, err
		}
		if i == 0 {
			at = t
		} else if !t.Equal(at) {
			return impact.Book{}, invalid("book file holds more than one snapshot")
		}
		lvl, err := parseLevel(rec)
		if err != nil {
			return impact.Book{}, err
		}
		switch rec[1] {
		case "bids":
			bids = append(bids, lvl)
		case "asks":
			asks = append(asks, lvl)
		default:
			return impact.Book{}, invalid("unknown book side %q", rec[1])
		}
	}
	return impact.NewBook(at, bids, asks)
}

func parseLevel(rec []string) (impact.Level, error) {
	p, err := shared.ParsePrice(rec[2])
	if err != nil {
		return impact.Level{}, err
	}
	v, err := shared.ParseQuantity(rec[3])
	if err != nil {
		return impact.Level{}, err
	}
	return impact.Level{Price: p, Volume: v}, nil
}

// OpenKrakenBook reads path and calls ParseKrakenBook.
func OpenKrakenBook(path string) (impact.Book, error) {
	return openFile(path, ParseKrakenBook)
}
