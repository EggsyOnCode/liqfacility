package runner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// PlaceholderPrefix starts the source of every unverified positions.yaml entry (D-36).
const PlaceholderPrefix = "UNVERIFIED placeholder"

// maxPositionsBytes caps a positions.yaml document; maxSourceLen caps the
// free-text source fields (URLs and notes), which are longer than names.
const (
	maxPositionsBytes = 1 << 20
	maxSourceLen      = 1024
)

// MarketAsset is one asset's collateral total in a lending market.
type MarketAsset struct {
	Symbol        string
	CollateralUSD shared.Money // positive
	Source        string       // non-empty
}

// IsPlaceholder reports whether Source starts with PlaceholderPrefix.
func (a MarketAsset) IsPlaceholder() bool { return strings.HasPrefix(a.Source, PlaceholderPrefix) }

// LendingMarket is one venue market of positions.yaml.
type LendingMarket struct {
	ID           string // unique
	Protocol     string // for example kamino, aave-v4
	Chain        string
	MaxLTV       shared.BasisPoints // 1..10000
	MaxLTVSource string             // non-empty
	Assets       []MarketAsset      // non-empty, symbols unique within the market
}

// PositionsFile is testdata/weekends/positions.yaml (D-36).
type PositionsFile struct {
	Version int // must be 1
	AsOf    string
	Markets []LendingMarket // non-empty
}

// PlaceholderRef names one unverified entry: Asset is "" for a market's max LTV.
type PlaceholderRef struct {
	Market string
	Asset  string
}

// Placeholders lists every unverified entry in file order (market max LTV
// first, then its assets).
func (p PositionsFile) Placeholders() []PlaceholderRef {
	var out []PlaceholderRef
	for _, m := range p.Markets {
		if strings.HasPrefix(m.MaxLTVSource, PlaceholderPrefix) {
			out = append(out, PlaceholderRef{Market: m.ID})
		}
		for _, a := range m.Assets {
			if a.IsPlaceholder() {
				out = append(out, PlaceholderRef{Market: m.ID, Asset: a.Symbol})
			}
		}
	}
	return out
}

type rawPositions struct {
	Version int         `yaml:"version"`
	AsOf    string      `yaml:"as_of"`
	Markets []rawMarket `yaml:"markets"`
}

type rawMarket struct {
	ID           string     `yaml:"id"`
	Protocol     string     `yaml:"protocol"`
	Chain        string     `yaml:"chain"`
	MaxLTVBP     int64      `yaml:"max_ltv_bp"`
	MaxLTVSource string     `yaml:"max_ltv_source"`
	Assets       []rawAsset `yaml:"assets"`
}

type rawAsset struct {
	Symbol        string `yaml:"symbol"`
	CollateralUSD string `yaml:"collateral_usd"`
	Source        string `yaml:"source"`
}

// ParsePositions parses positions.yaml strictly (gopkg.in/yaml.v3,
// KnownFields): unknown keys, version != 1, no markets, duplicate market id or
// asset symbol (ErrConflict), non-positive collateral, max_ltv_bp outside
// 1..10000, empty source/max_ltv_source/id/protocol/chain/symbol, or a field
// over MaxFieldLen are errors (ErrInvalidValue unless stated). The free-text
// source fields are bounded by 1024 bytes instead, as they hold URLs and notes.
func ParsePositions(r io.Reader) (PositionsFile, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxPositionsBytes+1))
	if err != nil {
		return PositionsFile{}, fmt.Errorf("read positions: %w", err)
	}
	if len(data) > maxPositionsBytes {
		return PositionsFile{}, invalid("positions document larger than %d bytes", maxPositionsBytes)
	}
	var raw rawPositions
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return PositionsFile{}, invalid("empty positions document")
		}
		return PositionsFile{}, invalid("positions yaml: %v", err)
	}
	return buildPositions(raw)
}

func buildPositions(raw rawPositions) (PositionsFile, error) {
	if raw.Version != 1 {
		return PositionsFile{}, invalid("positions version %d, want 1", raw.Version)
	}
	if len(raw.Markets) == 0 {
		return PositionsFile{}, invalid("positions has no markets")
	}
	if len(raw.AsOf) > MaxFieldLen {
		return PositionsFile{}, invalid("as_of longer than %d bytes", MaxFieldLen)
	}
	p := PositionsFile{Version: raw.Version, AsOf: raw.AsOf}
	ids := map[string]bool{}
	for _, rm := range raw.Markets {
		m, err := buildMarket(rm)
		if err != nil {
			return PositionsFile{}, err
		}
		if ids[m.ID] {
			return PositionsFile{}, conflict("duplicate market id %q", m.ID)
		}
		ids[m.ID] = true
		p.Markets = append(p.Markets, m)
	}
	return p, nil
}

func checkName(label, v string) error {
	if v == "" || len(v) > MaxFieldLen {
		return invalid("%s must be 1..%d bytes", label, MaxFieldLen)
	}
	return nil
}

func checkSource(label, v string) error {
	if v == "" || len(v) > maxSourceLen {
		return invalid("%s must be 1..%d bytes", label, maxSourceLen)
	}
	return nil
}

func buildMarket(rm rawMarket) (LendingMarket, error) {
	for label, v := range map[string]string{"id": rm.ID, "protocol": rm.Protocol, "chain": rm.Chain} {
		if err := checkName("market "+label, v); err != nil {
			return LendingMarket{}, err
		}
	}
	if err := checkSource("max_ltv_source", rm.MaxLTVSource); err != nil {
		return LendingMarket{}, err
	}
	ltv, err := shared.NewBasisPoints(rm.MaxLTVBP)
	if err != nil || rm.MaxLTVBP < 1 {
		return LendingMarket{}, invalid("market %s: max_ltv_bp %d outside 1..10000", rm.ID, rm.MaxLTVBP)
	}
	if len(rm.Assets) == 0 {
		return LendingMarket{}, invalid("market %s has no assets", rm.ID)
	}
	m := LendingMarket{ID: rm.ID, Protocol: rm.Protocol, Chain: rm.Chain, MaxLTV: ltv, MaxLTVSource: rm.MaxLTVSource}
	seen := map[string]bool{}
	for _, ra := range rm.Assets {
		a, err := buildAsset(ra)
		if err != nil {
			return LendingMarket{}, fmt.Errorf("market %s: %w", rm.ID, err)
		}
		if seen[a.Symbol] {
			return LendingMarket{}, conflict("market %s: duplicate asset %q", rm.ID, a.Symbol)
		}
		seen[a.Symbol] = true
		m.Assets = append(m.Assets, a)
	}
	return m, nil
}

func buildAsset(ra rawAsset) (MarketAsset, error) {
	if err := checkName("asset symbol", ra.Symbol); err != nil {
		return MarketAsset{}, err
	}
	if err := checkSource("asset source", ra.Source); err != nil {
		return MarketAsset{}, err
	}
	if len(ra.CollateralUSD) > MaxFieldLen {
		return MarketAsset{}, invalid("collateral_usd longer than %d bytes", MaxFieldLen)
	}
	usd, err := shared.ParseMoney(ra.CollateralUSD)
	if err != nil {
		return MarketAsset{}, err
	}
	if usd.Sign() <= 0 {
		return MarketAsset{}, invalid("asset %s: collateral_usd must be positive", ra.Symbol)
	}
	return MarketAsset{Symbol: ra.Symbol, CollateralUSD: usd, Source: ra.Source}, nil
}

// LoadPositionsFile reads path and calls ParsePositions.
func LoadPositionsFile(path string) (PositionsFile, error) { return loadFile(path, ParsePositions) }

// BucketPosition is one synthetic position class replayed on a weekend.
type BucketPosition struct {
	Market     string
	Protocol   string
	Asset      string
	Bucket     int // 0-based
	LTV        shared.BasisPoints
	Collateral shared.Money
	Debt       shared.Money
}

// span is the effective LTV range of one market.
type span struct{ start, end int64 }

func checkDistribution(d config.LTVDistribution) error {
	if d.Buckets < 1 || d.StartBP < 1 || d.EndBP < 0 || d.StartBP > 10_000 || d.EndBP > 10_000 {
		return invalid("LTV distribution %+v out of range", d)
	}
	return nil
}

func effectiveSpan(m LendingMarket, d config.LTVDistribution) (span, error) {
	max := m.MaxLTV.Value()
	s := span{start: min(int64(d.StartBP), max), end: max}
	if d.EndBP != 0 {
		s.end = min(int64(d.EndBP), max)
	}
	if s.end < s.start {
		return span{}, invalid("market %s: LTV end %d below start %d", m.ID, s.end, s.start)
	}
	return s, nil
}

// DerivePositions spreads each asset's collateral over d.Buckets equal
// buckets whose LTVs run evenly from start to end. effective start =
// min(d.StartBP, market max); effective end = market max when d.EndBP == 0,
// else min(d.EndBP, market max); end < start after clamping is ErrInvalidValue.
// LTV_i = start + floor((end-start)*i/(Buckets-1)) (start when Buckets == 1).
// Collateral per bucket is floor(total/Buckets), the remainder added to the
// LAST bucket so the sum is exact. Debt = collateral * LTV / 10000 rounded
// down. Order: market, asset, bucket (file order). Buckets < 1, StartBP < 1,
// EndBP < 0 or StartBP/EndBP > 10000 is ErrInvalidValue (PROVISIONAL D-L7-05).
func DerivePositions(p PositionsFile, d config.LTVDistribution) ([]BucketPosition, error) {
	if err := checkDistribution(d); err != nil {
		return nil, err
	}
	var out []BucketPosition
	for _, m := range p.Markets {
		sp, err := effectiveSpan(m, d)
		if err != nil {
			return nil, err
		}
		for _, a := range m.Assets {
			rows, err := deriveAsset(m, a, sp, d.Buckets)
			if err != nil {
				return nil, err
			}
			out = append(out, rows...)
		}
	}
	return out, nil
}

func deriveAsset(m LendingMarket, a MarketAsset, sp span, buckets int) ([]BucketPosition, error) {
	total := a.CollateralUSD.Micros()
	n := big.NewInt(int64(buckets))
	each, rem := new(big.Int).QuoRem(total, n, new(big.Int))
	out := make([]BucketPosition, 0, buckets)
	for i := 0; i < buckets; i++ {
		coll := new(big.Int).Set(each)
		if i == buckets-1 {
			coll.Add(coll, rem)
		}
		pos, err := bucketPosition(m, a.Symbol, i, bucketLTV(sp, i, buckets), coll)
		if err != nil {
			return nil, err
		}
		out = append(out, pos)
	}
	return out, nil
}

func bucketLTV(sp span, i, buckets int) int64 {
	if buckets == 1 {
		return sp.start
	}
	return sp.start + (sp.end-sp.start)*int64(i)/int64(buckets-1)
}

func bucketPosition(m LendingMarket, asset string, i int, ltv int64, collMicros *big.Int) (BucketPosition, error) {
	bp, err := shared.NewBasisPoints(ltv)
	if err != nil {
		return BucketPosition{}, err
	}
	coll, err := shared.NewMoney(collMicros)
	if err != nil {
		return BucketPosition{}, err
	}
	debt, err := coll.ScaleBP(bp, shared.RoundDown)
	if err != nil {
		return BucketPosition{}, err
	}
	return BucketPosition{Market: m.ID, Protocol: m.Protocol, Asset: asset, Bucket: i, LTV: bp, Collateral: coll, Debt: debt}, nil
}

// SensitivityRun is the book derived with one alternative start LTV.
type SensitivityRun struct {
	StartBP   int
	Positions []BucketPosition
}

// SensitivityRuns derives one run per d.SensitivityStartBPs entry, in order,
// each with StartBP replaced; no entries is ErrInvalidValue.
func SensitivityRuns(p PositionsFile, d config.LTVDistribution) ([]SensitivityRun, error) {
	if len(d.SensitivityStartBPs) == 0 {
		return nil, invalid("no sensitivity start LTVs configured")
	}
	runs := make([]SensitivityRun, 0, len(d.SensitivityStartBPs))
	for _, start := range d.SensitivityStartBPs {
		alt := d
		alt.StartBP = start
		ps, err := DerivePositions(p, alt)
		if err != nil {
			return nil, err
		}
		runs = append(runs, SensitivityRun{StartBP: start, Positions: ps})
	}
	return runs, nil
}
