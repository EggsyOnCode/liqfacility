package runner

import (
	"fmt"
	"io"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Session is one official trading day.
type Session struct {
	Open  shared.Price
	Close shared.Price
}

// OfficialPrices holds official_prices.csv.
type OfficialPrices struct{ sessions map[string]Session }

var officialHeader = []string{"date", "symbol", "open", "close"}

func sessionKey(symbol string, date time.Time) string {
	return symbol + "|" + date.UTC().Format("2006-01-02")
}

// ParseOfficialPrices parses official_prices.csv (header date,symbol,open,close).
// A repeated (date, symbol) is ErrConflict; other violations of the strict
// format are ErrInvalidValue.
func ParseOfficialPrices(r io.Reader) (OfficialPrices, error) {
	records, err := readRecords(r, officialHeader)
	if err != nil {
		return OfficialPrices{}, err
	}
	o := OfficialPrices{sessions: make(map[string]Session, len(records))}
	for i, rec := range records {
		date, err := parseDate(rec[0])
		if err != nil {
			return OfficialPrices{}, fmt.Errorf("official row %d: %w", i+1, err)
		}
		if rec[1] == "" {
			return OfficialPrices{}, invalid("official row %d: empty symbol", i+1)
		}
		s, err := parseSession(rec)
		if err != nil {
			return OfficialPrices{}, fmt.Errorf("official row %d: %w", i+1, err)
		}
		key := sessionKey(rec[1], date)
		if _, dup := o.sessions[key]; dup {
			return OfficialPrices{}, conflict("duplicate official session %s", key)
		}
		o.sessions[key] = s
	}
	return o, nil
}

func parseSession(rec []string) (Session, error) {
	open, err := priceOf(rec[2])
	if err != nil {
		return Session{}, err
	}
	closePrice, err := priceOf(rec[3])
	if err != nil {
		return Session{}, err
	}
	return Session{Open: open, Close: closePrice}, nil
}

// LoadOfficialPricesFile reads path and calls ParseOfficialPrices.
func LoadOfficialPricesFile(path string) (OfficialPrices, error) {
	return loadFile(path, ParseOfficialPrices)
}

// Session returns the session of symbol on the UTC calendar day of date, or ErrNotFound.
func (o OfficialPrices) Session(symbol string, date time.Time) (Session, error) {
	s, ok := o.sessions[sessionKey(symbol, date)]
	if !ok {
		return Session{}, fmt.Errorf("%w: no official session %s", shared.ErrNotFound, sessionKey(symbol, date))
	}
	return s, nil
}

// Len is the number of (date, symbol) sessions.
func (o OfficialPrices) Len() int { return len(o.sessions) }

// CheckOfficial verifies FriClose equals the official Friday close and MonOpen
// the official Monday open; a missing session is ErrNotFound, a difference ErrInvalidValue.
func (w Weekend) CheckOfficial(o OfficialPrices) error {
	fri, err := o.Session(w.Symbol, w.FriDate)
	if err != nil {
		return err
	}
	mon, err := o.Session(w.Symbol, w.MonDate)
	if err != nil {
		return err
	}
	if !fri.Close.Equal(w.FriClose) || !mon.Open.Equal(w.MonOpen) {
		return invalid("weekend %s %s differs from the official prices", w.Symbol, w.FriDate.Format("2006-01-02"))
	}
	return nil
}
