package runner_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// NFR-08: every loader bounds its input before big-number parsing (kernel verifier note
// on unbounded digit strings): a field over MaxFieldLen bytes is ErrInvalidValue, and it
// is rejected without time proportional to the digit count.
func TestNFR_08_EveryLoaderRejectsHugeDigitStringsQuickly(t *testing.T) {
	huge := strings.Repeat("8", 4<<20)
	loaders := map[string]func() error{
		"weekends": func() error {
			_, err := runner.ParseWeekends(strings.NewReader(weekendsCSV(setField(nvdaRow, 6, huge))))
			return err
		},
		"perp path": func() error {
			_, err := runner.ParsePerpPath(strings.NewReader(pathHeader + "\n2026-11-06T21:00:00+00:00,x," + huge + ",101,99,100,1,1,15m\n"))
			return err
		},
		"official prices": func() error {
			_, err := runner.ParseOfficialPrices(strings.NewReader("date,symbol,open,close\n2025-09-12,TSLA," + huge + ",2\n"))
			return err
		},
		"overnight boats": func() error {
			_, err := runner.ParseOvernightBoats(strings.NewReader("symbol,weekend_fri,sunday,t_utc,t_et,open,high,low,close,volume,trades,vwap\nTSLA,2025-09-12,2025-09-14,2025-09-15T00:00:00Z,x,1,1,1,1," + huge + ",1,1.000000\n"))
			return err
		},
		"positions": func() error {
			_, err := parsePositions(strings.Replace(goodPositions, "\"1000\"", "\""+huge+"\"", 1))
			return err
		},
	}
	for name, load := range loaders {
		start := time.Now()
		if err := load(); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("%s: took %v", name, d)
		}
	}
}

func TestNFR_08_FieldAtMaxLenIsNotRejectedForLength(t *testing.T) {
	// A symbol of exactly MaxFieldLen bytes passes the length bound (it is only a name).
	sym := strings.Repeat("A", runner.MaxFieldLen)
	ws, err := runner.ParseWeekends(strings.NewReader(weekendsCSV(setField(nvdaRow, 0, sym))))
	if err != nil || ws[0].Symbol != sym {
		t.Fatalf("err = %v", err)
	}
}
