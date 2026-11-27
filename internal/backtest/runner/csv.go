package runner

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// ReferenceSeriesName is the only name of the 24/7 price series in code,
// reports and docs (D-32). It is never an "oracle price".
const ReferenceSeriesName = "perp-reconstructed reference"

// Bounds shared by every loader: a field longer than MaxFieldLen bytes or a
// file with more than MaxRows data rows is ErrInvalidValue (no unbounded digit strings).
const (
	MaxFieldLen = 64
	MaxRows     = 200_000
)

// maxFileBytes caps what one CSV file may deliver: MaxRows rows of at most 24
// fields of MaxFieldLen bytes plus separators.
const maxFileBytes = int64(MaxRows+1) * (MaxFieldLen + 1) * 24

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{shared.ErrInvalidValue}, args...)...)
}

func conflict(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{shared.ErrConflict}, args...)...)
}

// readRecords reads a strict CSV: the exact header, rows of the header's
// width, every field at most MaxFieldLen bytes, at most MaxRows data rows.
// Field lengths are checked before any number parsing.
func readRecords(r io.Reader, header []string) ([][]string, error) {
	cr := csv.NewReader(io.LimitReader(r, maxFileBytes))
	cr.FieldsPerRecord = len(header)
	first, err := cr.Read()
	if err != nil {
		return nil, invalid("csv header: %v", err)
	}
	if strings.Join(first, ",") != strings.Join(header, ",") {
		return nil, invalid("unexpected csv header %q", strings.Join(first, ","))
	}
	var rows [][]string
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, invalid("csv row %d: %v", len(rows)+1, err)
		}
		if len(rows) >= MaxRows {
			return nil, invalid("more than %d rows", MaxRows)
		}
		for _, f := range rec {
			if len(f) > MaxFieldLen {
				return nil, invalid("csv row %d: field longer than %d bytes", len(rows)+1, MaxFieldLen)
			}
		}
		rows = append(rows, rec)
	}
}

// loadFile opens path and applies parse to its content.
func loadFile[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	var zero T
	f, err := os.Open(path) //nolint:gosec // operator supplied data path
	if err != nil {
		return zero, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	return parse(f)
}

func parseTimestamp(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, invalid("timestamp %q: %v", s, err)
	}
	return t.UTC(), nil
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, invalid("date %q: %v", s, err)
	}
	return t.UTC(), nil
}

// parseCount reads a non-negative decimal integer (digits only).
func parseCount(s string) (int64, error) {
	if s == "" {
		return 0, invalid("empty count")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, invalid("count %q", s)
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, invalid("count %q: %v", s, err)
	}
	return n, nil
}

// parsePPM reads a signed fraction with at most 6 decimals as parts per million.
func parsePPM(s string) (int64, error) {
	m, err := shared.ParseMoney(s)
	if err != nil {
		return 0, err
	}
	v := m.Micros()
	if !v.IsInt64() {
		return 0, invalid("fraction %q out of range", s)
	}
	return v.Int64(), nil
}

func priceOf(s string) (shared.Price, error) { return shared.ParsePrice(s) }

// ratioPPM is floor((num - den) x 1e6 / den) for two prices.
func ratioPPM(num, den shared.Price) int64 {
	d := new(big.Int).Sub(num.Micros(), den.Micros())
	d.Mul(d, big.NewInt(1_000_000))
	return d.Div(d, den.Micros()).Int64()
}
