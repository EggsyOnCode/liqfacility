package pooldepth

import (
	"context"
	"fmt"
	"io"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const (
	// MaxFieldLen is the longest accepted CSV field in bytes; longer fields are
	// rejected with ErrInvalidValue before any big-number parsing.
	MaxFieldLen = 64
	// MaxRows is the most data rows a file may hold; more is ErrInvalidValue.
	MaxRows = 100_000
)

var curvesHeader = []string{
	"snapshot_utc", "venue", "symbol", "market", "sale_usd", "tokens_sold", "filled_fraction",
	"proceeds_usd", "avg_price", "ref_price", "impact_pct", "venue_reported_impact", "route",
}

// Column indexes of the curves file.
const (
	colTime = iota
	colVenue
	colSymbol
	colMarket
	colSale
	colTokens
	colFilled
	colProceeds
	colAvg
	colRef
	colImpactPct
	colReported
	colRoute
)

// FileDepth serves the impact curves of one source (D-33) from
// testdata/pools/impact_curves.csv format files.
type FileDepth struct {
	// bySymbol holds each symbol's snapshots ascending by capture time.
	bySymbol map[string][]ports.PoolSnapshot
}

var _ ports.PoolDepth = (*FileDepth)(nil)

type snapKey struct {
	venue, symbol string
	at            time.Time
}

type rowKey struct {
	snapKey
	sale string
}

// curveRow is one parsed row of the curves file.
type curveRow struct {
	key    snapKey
	source ports.ImpactSource
	ref    shared.Price
	route  string
	point  ports.ImpactPoint
}

// NewFileDepth parses curves (strict CSV, header
// snapshot_utc,venue,symbol,market,sale_usd,tokens_sold,filled_fraction,proceeds_usd,avg_price,ref_price,impact_pct,venue_reported_impact,route)
// and keeps the rows of source. Venue "kraken" is ImpactSourceKrakenBook and
// "jupiter-solana" is ImpactSourceJupiterQuote; any other venue, a malformed
// field, a field over MaxFieldLen, more than MaxRows rows, or a wrong header is
// ErrInvalidValue; a repeated (venue, symbol, snapshot_utc, sale_usd) is ErrConflict.
func NewFileDepth(source ports.ImpactSource, curves io.Reader) (*FileDepth, error) {
	if !source.IsValid() {
		return nil, invalid("impact source %q", source)
	}
	records, err := readRecords(curves, curvesHeader)
	if err != nil {
		return nil, err
	}
	groups := map[snapKey][]curveRow{}
	seen := map[rowKey]bool{}
	for i, rec := range records {
		row, err := parseCurveRow(rec)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
		rk := rowKey{snapKey: row.key, sale: row.point.SaleSize.String()}
		if seen[rk] {
			return nil, fmt.Errorf("%w: duplicate curve row %s %s %s", shared.ErrConflict, row.key.venue, row.key.symbol, rk.sale)
		}
		seen[rk] = true
		if row.source == source {
			groups[row.key] = append(groups[row.key], row)
		}
	}
	return buildDepth(source, groups)
}

func buildDepth(source ports.ImpactSource, groups map[snapKey][]curveRow) (*FileDepth, error) {
	keys := make([]snapKey, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if !keys[i].at.Equal(keys[j].at) {
			return keys[i].at.Before(keys[j].at)
		}
		return keys[i].symbol < keys[j].symbol
	})
	d := &FileDepth{bySymbol: map[string][]ports.PoolSnapshot{}}
	for _, k := range keys {
		s, err := buildSnapshot(source, groups[k])
		if err != nil {
			return nil, err
		}
		d.bySymbol[k.symbol] = append(d.bySymbol[k.symbol], s)
	}
	return d, nil
}

// buildSnapshot orders a group by sale size and checks one reference price.
func buildSnapshot(source ports.ImpactSource, rows []curveRow) (ports.PoolSnapshot, error) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].point.SaleSize.Cmp(rows[j].point.SaleSize) < 0 })
	s := ports.PoolSnapshot{Source: source, CapturedAt: rows[0].key.at, ReferencePrice: rows[0].ref, Route: rows[0].route}
	for _, r := range rows {
		if !r.ref.Equal(s.ReferencePrice) {
			return ports.PoolSnapshot{}, invalid("snapshot %s %s has two reference prices", r.key.symbol, r.key.at.Format(time.RFC3339))
		}
		s.Points = append(s.Points, r.point)
	}
	return s, nil
}

func parseCurveRow(rec []string) (curveRow, error) {
	at, err := parseTime(rec[colTime])
	if err != nil {
		return curveRow{}, err
	}
	source, err := venueSource(rec[colVenue])
	if err != nil {
		return curveRow{}, err
	}
	if rec[colSymbol] == "" {
		return curveRow{}, invalid("empty symbol")
	}
	ref, err := shared.ParsePrice(rec[colRef])
	if err != nil {
		return curveRow{}, err
	}
	point, err := parsePoint(rec, ref)
	if err != nil {
		return curveRow{}, err
	}
	key := snapKey{venue: rec[colVenue], symbol: rec[colSymbol], at: at}
	return curveRow{key: key, source: source, ref: ref, route: rec[colRoute], point: point}, nil
}

func venueSource(venue string) (ports.ImpactSource, error) {
	switch venue {
	case "kraken":
		return ports.ImpactSourceKrakenBook, nil
	case "jupiter-solana":
		return ports.ImpactSourceJupiterQuote, nil
	}
	return "", invalid("unknown venue %q", venue)
}

// parsePoint converts the measurement columns. tokens_sold in the file is the
// intended quantity, so the point holds tokens x filled_fraction (rounded down).
func parsePoint(rec []string, ref shared.Price) (ports.ImpactPoint, error) {
	sale, err := shared.ParseMoney(rec[colSale])
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	if sale.Sign() <= 0 {
		return ports.ImpactPoint{}, invalid("sale_usd must be positive")
	}
	intended, err := shared.ParseQuantity(rec[colTokens])
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	fracMicros, err := parseFraction(rec[colFilled])
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	proceeds, err := shared.ParseMoney(rec[colProceeds])
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	if proceeds.Sign() < 0 {
		return ports.ImpactPoint{}, invalid("proceeds_usd must not be negative")
	}
	avg, err := shared.ParsePrice(rec[colAvg])
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	sold, err := soldQuantity(intended, fracMicros)
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	filled, err := shared.NewBasisPoints(fracMicros.Int64() / 100)
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	imp, err := shortfallBP(ref, avg)
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	return ports.ImpactPoint{SaleSize: sale, TokensSold: sold, FilledFraction: filled, Proceeds: proceeds, AveragePrice: avg, Impact: imp}, nil
}

// parseFraction reads a fraction in [0, 1] with at most 6 decimals as millionths.
func parseFraction(s string) (*big.Int, error) {
	m, err := shared.ParseMoney(s)
	if err != nil {
		return nil, err
	}
	micros := m.Micros()
	if micros.Sign() < 0 || micros.Cmp(big.NewInt(1_000_000)) > 0 {
		return nil, invalid("filled_fraction %q outside 0..1", s)
	}
	return micros, nil
}

func soldQuantity(intended shared.Quantity, fracMicros *big.Int) (shared.Quantity, error) {
	units := new(big.Int).Mul(intended.Units(), fracMicros)
	return shared.NewQuantity(units.Div(units, big.NewInt(1_000_000)))
}

// shortfallBP is max(0, floor((ref - avg) x 10000 / ref)).
func shortfallBP(ref, avg shared.Price) (shared.BasisPoints, error) {
	diff := new(big.Int).Sub(ref.Micros(), avg.Micros())
	if diff.Sign() < 0 {
		diff.SetInt64(0)
	}
	diff.Mul(diff, big.NewInt(shared.BasisPointsDenominator))
	diff.Div(diff, ref.Micros())
	return shared.NewBasisPoints(diff.Int64())
}

// OpenFileDepth reads path and calls NewFileDepth.
func OpenFileDepth(source ports.ImpactSource, path string) (*FileDepth, error) {
	return openFile(path, func(r io.Reader) (*FileDepth, error) { return NewFileDepth(source, r) })
}

// Snapshot returns the latest curve of the asset's symbol captured at or
// before at, with Asset set to the requested asset. Unknown symbol or none
// captured by at is ErrNotFound; an invalid asset is ErrInvalidValue; a
// cancelled ctx returns ctx.Err().
func (d *FileDepth) Snapshot(ctx context.Context, asset shared.AssetID, at time.Time) (ports.PoolSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return ports.PoolSnapshot{}, err
	}
	if !asset.IsValid() {
		return ports.PoolSnapshot{}, invalid("asset")
	}
	snaps := d.bySymbol[asset.Symbol()]
	for i := len(snaps) - 1; i >= 0; i-- {
		if !snaps[i].CapturedAt.After(at) {
			return cloneSnapshot(snaps[i], asset), nil
		}
	}
	return ports.PoolSnapshot{}, fmt.Errorf("%w: no %s curve captured by %s", shared.ErrNotFound, asset.Symbol(), at.UTC().Format(time.RFC3339))
}

func cloneSnapshot(s ports.PoolSnapshot, asset shared.AssetID) ports.PoolSnapshot {
	out := s
	out.Asset = asset
	out.Points = make([]ports.ImpactPoint, len(s.Points))
	copy(out.Points, s.Points)
	return out
}
