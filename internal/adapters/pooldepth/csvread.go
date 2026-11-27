package pooldepth

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// maxFileBytes bounds the bytes read from one file: every row may hold
// MaxFieldLen bytes per field for at most 16 fields plus separators.
const maxFileBytes = int64(MaxRows+1) * (MaxFieldLen + 1) * 16

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{shared.ErrInvalidValue}, args...)...)
}

// readRecords reads a strict CSV: the exact header, rows of the same width,
// every field at most MaxFieldLen bytes, at most MaxRows data rows.
func readRecords(r io.Reader, header []string) ([][]string, error) {
	cr := csv.NewReader(io.LimitReader(r, maxFileBytes))
	cr.FieldsPerRecord = len(header)
	cr.ReuseRecord = false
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

// openFile opens path and applies fn to its content.
func openFile[T any](path string, fn func(io.Reader) (T, error)) (T, error) {
	var zero T
	f, err := os.Open(path) //nolint:gosec // path is operator supplied test data
	if err != nil {
		return zero, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	return fn(f)
}

// parseTime parses an RFC 3339 timestamp with an explicit zone into UTC.
func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, invalid("timestamp %q: %v", s, err)
	}
	return t.UTC(), nil
}
