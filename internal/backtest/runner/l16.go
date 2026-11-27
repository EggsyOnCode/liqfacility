package runner

import (
	"fmt"
	"io"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// CollateralQuantity is the one rounding rule for turning a USD collateral
// amount into a token quantity at a price (D-94 (1-2), FR-BL-07): usd / price
// in token units rounded UP, so the collateral is worth at least its USD
// amount and a position built at exactly its LLTV is not liquidatable by
// rounding dust. Both BuildScenario and baselines.InputFromWeekend use it.
// An invalid amount or price is shared.ErrInvalidValue.
func CollateralQuantity(usd shared.Money, price shared.Price) (shared.Quantity, error) {
	if !usd.IsValid() || usd.Sign() < 0 || !price.IsValid() {
		return shared.Quantity{}, invalid("collateral quantity needs a non-negative amount and a positive price")
	}
	num := new(big.Int).Mul(usd.Micros(), big.NewInt(weiPerToken))
	q, rem := new(big.Int).QuoRem(num, price.Micros(), new(big.Int))
	if rem.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return shared.NewQuantity(q)
}

// Liquidatable is the one liquidation trigger of every strategy (D-94 (1-2),
// Morpho convention): true iff debt/(collateral*price) > lltv strictly, in
// exact integer arithmetic (debt*10000*10^18 > units*priceMicros*lltvBP, no
// rounding of the collateral value). A zero collateral with a positive debt is
// liquidatable; a zero debt never is. Invalid inputs are shared.ErrInvalidValue.
func Liquidatable(collateral shared.Quantity, debt shared.Money, lltv shared.BasisPoints, price shared.Price) (bool, error) {
	if !collateral.IsValid() || !debt.IsValid() || debt.Sign() < 0 || !price.IsValid() {
		return false, invalid("liquidatable needs a valid collateral, a non-negative debt and a positive price")
	}
	lhs := new(big.Int).Mul(debt.Micros(), big.NewInt(bpDenominator))
	lhs.Mul(lhs, big.NewInt(weiPerToken))
	rhs := new(big.Int).Mul(collateral.Units(), price.Micros())
	rhs.Mul(rhs, big.NewInt(lltv.Value()))
	return lhs.Cmp(rhs) > 0, nil
}

// PositionStatus is the end state of one position in a run (D-97).
type PositionStatus string

// Position statuses.
const (
	// PositionHealthy: never liquidatable, or restored above the LLTV with no
	// request left open.
	PositionHealthy PositionStatus = "healthy"
	// PositionLiquidated: at least one liquidation was executed (or one fill
	// settled) and the position is no longer above its LLTV at the Monday open.
	PositionLiquidated PositionStatus = "liquidated"
	// PositionUnresolved: the position was liquidatable but is still above its
	// LLTV at the Monday open price (the liquidator walked away, or the request
	// was returned to the venue at the open).
	PositionUnresolved PositionStatus = "unresolved"
)

// IsValid reports whether s is a known status.
func (s PositionStatus) IsValid() bool {
	return s == PositionHealthy || s == PositionLiquidated || s == PositionUnresolved
}

// PositionReport is one row of the per-position breakdown (D-97, FR-BL-11).
// Amounts are fixed-point, LTVs are basis points rounded down.
type PositionReport struct {
	ID     string
	Market string
	// LTVBeforeBP is the position's LTV at the window-start price, before any liquidation.
	LTVBeforeBP int64
	// TriggerAt is the first instant the strategy found the position liquidatable
	// (the decision instant; for the facility the instant the liquidation was
	// submitted). Zero when the position never was.
	TriggerAt time.Time
	// Quantity is the collateral quantity seized or sold in total; zero when none.
	Quantity shared.Quantity
	// Price is the reference price at the trigger; zero Price when never triggered.
	Price shared.Price
	// Penalty is the liquidation penalty paid by the borrower: seized value minus
	// debt repaid for the baselines, the discount cost sum(q*(ref-fill price)) for the facility.
	Penalty shared.Money
	// Slippage is the impact cost (seized value minus proceeds): the liquidator's
	// cost for A, A-partial, C and E, the borrower's for B; zero for the facility.
	Slippage shared.Money
	// BadDebt is the shortfall recognised on this position.
	BadDebt shared.Money
	Status  PositionStatus
	// LTVAtOpenBP is the LTV of what is left of the position (debt minus debt
	// repaid, collateral minus collateral seized) at the Monday open price;
	// 0 when no debt is left.
	LTVAtOpenBP int64
	// DebtAtOpen is the debt left at the Monday open.
	DebtAtOpen shared.Money
	// Exposure is the unresolved exposure in USD x hours: DebtAtOpen times the
	// hours from TriggerAt to the Monday open, floor(micros * seconds / 3600);
	// zero unless Status is PositionUnresolved (D-97).
	Exposure shared.Money
}

// ParseWeeknights parses weeknights.csv (D-99): the header is
// symbol,weekday,close_date,open_date,window_start_utc,window_end_utc,close_price,open_price,gap_pct,perp_interval,perp_candles,perp_expected,perp_low,max_drawdown_pct,basis_close_perp_vs_close,basis_open_perp_vs_open,tag,flags.
// Each row becomes a Weekend with Weeknight true, Weekday set, FriDate the
// close date, MonDate the open date, FriClose the close price and MonOpen the
// open price, GapPPM from gap_pct and the perp columns as in ParseWeekends.
// Validation is as strict as ParseWeekends (wrong header, field count or value
// is shared.ErrInvalidValue; a repeated (symbol, close_date) is shared.ErrConflict).
// Rows come back sorted by (FriDate, Symbol).
func ParseWeeknights(r io.Reader) ([]Weekend, error) {
	records, err := readRecords(r, weeknightsHeader)
	if err != nil {
		return nil, err
	}
	out := make([]Weekend, 0, len(records))
	seen := map[string]bool{}
	for i, rec := range records {
		w, err := parseWeeknightRow(rec)
		if err != nil {
			return nil, fmt.Errorf("weeknights row %d: %w", i+1, err)
		}
		key := w.Symbol + "|" + w.FriDate.Format("2006-01-02")
		if seen[key] {
			return nil, conflict("duplicate weeknight %s", key)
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

var weeknightsHeader = strings.Split("symbol,weekday,close_date,open_date,window_start_utc,window_end_utc,close_price,open_price,gap_pct,perp_interval,perp_candles,perp_expected,perp_low,max_drawdown_pct,basis_close_perp_vs_close,basis_open_perp_vs_open,tag,flags", ",")

// weeknights.csv columns that are read.
const (
	nSymbol = iota
	nWeekday
	nClose
	nOpen
	nStart
	nEnd
	nClosePrice
	nOpenPrice
	nGap
	nInterval
	nCandles
	nExpected
	nLow
	nDrawdown
	nFlags = 17
)

func parseWeeknightRow(rec []string) (Weekend, error) {
	if rec[nSymbol] == "" {
		return Weekend{}, invalid("empty symbol")
	}
	switch rec[nWeekday] {
	case "Mon", "Tue", "Wed", "Thu":
	default:
		return Weekend{}, invalid("weekday %q is not Mon..Thu", rec[nWeekday])
	}
	// The weeknight columns map onto the weekend parsers through a weekend-shaped record.
	wk := make([]string, len(weekendsHeader))
	wk[wSymbol], wk[wFri], wk[wMon], wk[wStart], wk[wEnd] = rec[nSymbol], rec[nClose], rec[nOpen], rec[nStart], rec[nEnd]
	wk[wClose], wk[wOpen], wk[wGap] = rec[nClosePrice], rec[nOpenPrice], rec[nGap]
	wk[wInterval], wk[wCandles], wk[wExpected], wk[wLow], wk[wDrawdown] = rec[nInterval], rec[nCandles], rec[nExpected], rec[nLow], rec[nDrawdown]
	wk[wBoats], wk[wFlags] = "0", rec[nFlags]
	w, err := parseWeekendRow(wk)
	if err != nil {
		return Weekend{}, err
	}
	if !w.MonDate.After(w.FriDate) {
		return Weekend{}, invalid("open date %s not after close date %s", rec[nOpen], rec[nClose])
	}
	w.Weeknight, w.Weekday = true, rec[nWeekday]
	return w, nil
}

// LoadWeeknightsFile reads and parses a weeknights.csv file.
func LoadWeeknightsFile(path string) ([]Weekend, error) { return loadFile(path, ParseWeeknights) }

// LLTVRun is the position book of one LLTV of the sweep (D-98, FR-BL-12).
type LLTVRun struct {
	// LLTVBP is the liquidation LTV applied to every market of File.
	LLTVBP int
	// File is the positions file with every market's MaxLTV set to LLTVBP.
	File PositionsFile
	// LTV is the distribution that spreads the book: StartBP = LLTVBP - spread,
	// EndBP = LLTVBP, Buckets as given.
	LTV config.LTVDistribution
	// Positions is DerivePositions(File, LTV).
	Positions []BucketPosition
}

// LLTVSweepRuns derives one LLTVRun per entry of lltvBPs, in order. The book of
// a run is spread evenly from (lltv - spreadBP) to lltv with d.Buckets buckets.
// An empty list, a spread that is not in 1..lltv-1, an lltv outside 1..10000 or
// an invalid distribution is shared.ErrInvalidValue.
func LLTVSweepRuns(p PositionsFile, d config.LTVDistribution, lltvBPs []int, spreadBP int) ([]LLTVRun, error) {
	if len(lltvBPs) == 0 {
		return nil, invalid("no LLTVs to sweep")
	}
	runs := make([]LLTVRun, 0, len(lltvBPs))
	for _, lltv := range lltvBPs {
		if lltv < 1 || lltv > bpDenominator || spreadBP < 1 || spreadBP >= lltv {
			return nil, invalid("LLTV %d with spread %d outside 1 <= spread < LLTV <= 10000", lltv, spreadBP)
		}
		run, err := lltvRun(p, d, lltv, spreadBP)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func lltvRun(p PositionsFile, d config.LTVDistribution, lltv, spreadBP int) (LLTVRun, error) {
	bp, err := shared.NewBasisPoints(int64(lltv))
	if err != nil {
		return LLTVRun{}, err
	}
	file := p
	file.Markets = make([]LendingMarket, len(p.Markets))
	for i, m := range p.Markets {
		m.MaxLTV = bp
		file.Markets[i] = m
	}
	dist := config.LTVDistribution{StartBP: lltv - spreadBP, EndBP: lltv, Buckets: d.Buckets}
	ps, err := DerivePositions(file, dist)
	if err != nil {
		return LLTVRun{}, err
	}
	return LLTVRun{LLTVBP: lltv, File: file, LTV: dist, Positions: ps}, nil
}
