package runner_test

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const (
	realDir = "../../../testdata/weekends"

	weekendsHeader = "symbol,fri_date,mon_date,window_start_utc,window_end_utc,fri_close,mon_open,gap_pct,perp_interval,perp_candles,perp_expected,perp_low,max_drawdown_pct,boats_bars,sun_boats_vwap,basis_fri_perp_vs_close,basis_sun_perp_vs_boats,basis_mon_perp_vs_open,tag,srs_gap5,flags"
	// nvdaRow is a real row (NVDA, Friday 2026-11-06, 15m perp path, Monday gap -7.2734%).
	nvdaRow    = "NVDA,2026-11-06,2026-11-09,2026-11-06T21:00:00+00:00,2026-11-09T14:30:00+00:00,186.640000,173.065000,-0.072734,15m,262,262,173.100000,-0.072546,60,180.0767,0.000268,-0.007090,0.001185,stress,gap5,"
	pathHeader = "t_utc,t_et,open,high,low,close,volume,trades,interval"
)

type tb interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

func money(t tb, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatalf("ParseMoney(%q): %v", s, err)
	}
	return m
}

func price(t tb, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatalf("ParsePrice(%q): %v", s, err)
	}
	return p
}

func utc(s string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if v, err := time.Parse(layout, s); err == nil {
			return v.UTC()
		}
	}
	panic("bad time " + s)
}

// setField replaces the idx-th comma separated field of row.
func setField(row string, idx int, val string) string {
	f := strings.Split(row, ",")
	f[idx] = val
	return strings.Join(f, ",")
}

func weekendsCSV(rows ...string) string {
	return weekendsHeader + "\n" + strings.Join(rows, "\n") + "\n"
}

func mustWeekends(t *testing.T, content string) []runner.Weekend {
	t.Helper()
	ws, err := runner.ParseWeekends(strings.NewReader(content))
	if err != nil {
		t.Fatalf("ParseWeekends: %v", err)
	}
	return ws
}

func realWeekends(t *testing.T) []runner.Weekend {
	t.Helper()
	ws, err := runner.LoadWeekendsFile(realDir + "/weekends.csv")
	if err != nil {
		t.Fatalf("LoadWeekendsFile: %v", err)
	}
	return ws
}

// pathCSV builds a perp path of 15 minute candles from (start, low) pairs; open=close=100.
func pathCSV(interval string, rows ...[2]string) string {
	var b strings.Builder
	b.WriteString(pathHeader + "\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "%s,x,100,101,%s,100,1,1,%s\n", r[0], r[1], interval)
	}
	return b.String()
}

type bigInt = big.Int

func bigOf(n int64) *big.Int { return big.NewInt(n) }

func itoa(n int) string { return strconv.Itoa(n) }
