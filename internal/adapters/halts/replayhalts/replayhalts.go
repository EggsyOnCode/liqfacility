// Package replayhalts is a HaltFeed that replays halts from a CSV file.
package replayhalts

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const columns = 5

var wantHeader = []string{"symbol", "chain", "address", "start", "resumption"}

// Feed serves a fixed list of halts.
type Feed struct{ halts []schedule.Halt }

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: replayhalts: %s", shared.ErrInvalidValue, fmt.Sprintf(format, args...))
}

// Parse reads CSV with the header `symbol,chain,address,start,resumption`;
// start and resumption are RFC 3339 instants, resumption may be empty (none
// known). A bad header, row width, asset, instant, or resumption not after
// start wraps shared.ErrInvalidValue.
func Parse(r io.Reader) (*Feed, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = columns
	head, err := cr.Read() // the header row
	if err != nil {
		return nil, invalid("header: %v", err)
	}
	if strings.Join(head, ",") != strings.Join(wantHeader, ",") {
		return nil, invalid("header must be %s", strings.Join(wantHeader, ","))
	}
	var halts []schedule.Halt
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, invalid("row: %v", err)
		}
		h, err := parseRow(rec)
		if err != nil {
			return nil, err
		}
		halts = append(halts, h)
	}
	sortHalts(halts)
	return &Feed{halts: halts}, nil
}

func parseRow(rec []string) (schedule.Halt, error) {
	asset, err := shared.NewAssetID(rec[0], rec[1], rec[2])
	if err != nil {
		return schedule.Halt{}, invalid("asset: %v", err)
	}
	start, err := time.Parse(time.RFC3339, rec[3])
	if err != nil {
		return schedule.Halt{}, invalid("start %q is not RFC 3339", rec[3])
	}
	h := schedule.Halt{Asset: asset, Start: start.UTC()}
	if rec[4] == "" {
		return h, nil
	}
	res, err := time.Parse(time.RFC3339, rec[4])
	if err != nil {
		return schedule.Halt{}, invalid("resumption %q is not RFC 3339", rec[4])
	}
	if !res.After(start) {
		return schedule.Halt{}, invalid("resumption %s is not after start %s", rec[4], rec[3])
	}
	h.Resumption = res.UTC()
	return h, nil
}

// sortHalts orders by (Start, asset), independent of file order.
func sortHalts(hs []schedule.Halt) {
	sort.SliceStable(hs, func(i, j int) bool {
		if !hs[i].Start.Equal(hs[j].Start) {
			return hs[i].Start.Before(hs[j].Start)
		}
		return hs[i].Asset.String() < hs[j].Asset.String()
	})
}

// Load reads the file; a missing file wraps fs.ErrNotExist.
func Load(path string) (*Feed, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("replayhalts: %w", err)
	}
	defer func() { _ = f.Close() }()
	return Parse(f)
}

// ActiveHalts implements ports.HaltFeed.ActiveHalts.
func (f *Feed) ActiveHalts(_ context.Context, at time.Time) ([]schedule.Halt, error) {
	return f.filter(func(h schedule.Halt) bool {
		return !h.Start.After(at) && (h.Resumption.IsZero() || h.Resumption.After(at))
	}), nil
}

// HaltsBetween implements ports.HaltFeed.HaltsBetween (D-51); from after to
// wraps shared.ErrInvalidValue.
func (f *Feed) HaltsBetween(_ context.Context, from, to time.Time) ([]schedule.Halt, error) {
	if from.After(to) {
		return nil, invalid("window from %s is after to %s", from, to)
	}
	return f.filter(func(h schedule.Halt) bool {
		return !h.Start.After(to) && (h.Resumption.IsZero() || h.Resumption.After(from))
	}), nil
}

// filter returns a copy of the matching halts in feed order.
func (f *Feed) filter(keep func(schedule.Halt) bool) []schedule.Halt {
	var out []schedule.Halt
	for _, h := range f.halts {
		if keep(h) {
			out = append(out, h)
		}
	}
	return out
}
