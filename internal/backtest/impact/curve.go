package impact

import (
	"fmt"
	"math/big"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Region says how a sale size relates to the measured points of a curve.
type Region string

// Regions.
const (
	// RegionBelowFirst: smaller than the smallest measured sale; impact is 0 (understates).
	RegionBelowFirst Region = "below_first"
	// RegionMeasured: exactly a measured sale size.
	RegionMeasured Region = "measured"
	// RegionInterpolated: strictly between two measured sales; holds the lower point's impact.
	RegionInterpolated Region = "interpolated"
	// RegionExtrapolated: larger than the largest measured sale; holds that point's impact.
	RegionExtrapolated Region = "extrapolated"
)

// IsValid reports whether r is a known region.
func (r Region) IsValid() bool {
	switch r {
	case RegionBelowFirst, RegionMeasured, RegionInterpolated, RegionExtrapolated:
		return true
	}
	return false
}

// Result is one evaluated sale at one multiplier.
type Result struct {
	Multiplier Multiplier
	Region     Region
	// BaseImpact is the 1x impact (before the multiplier), rounded down.
	BaseImpact shared.BasisPoints
	// Impact is min(10000, floor(BaseImpact * permille / 1000)).
	Impact shared.BasisPoints
	// FilledFraction is the share of the sale the depth absorbs.
	FilledFraction shared.BasisPoints
	// AveragePrice is floor(reference * (10000 - Impact) / 10000); the zero Price when Impact is 10000.
	AveragePrice shared.Price
	// Proceeds is floor(floor(sale * FilledFraction / 10000) * (10000 - Impact) / 10000).
	Proceeds shared.Money
}

// Curve is an immutable empirical impact curve built from a ports.PoolSnapshot (D-33).
type Curve struct {
	asset  shared.AssetID
	source ports.ImpactSource
	ref    shared.Price
	points []ports.ImpactPoint
}

// NewCurve validates and copies s. Errors (ErrInvalidValue): invalid source,
// asset or reference price; no points; a point with a non-positive SaleSize;
// SaleSizes not strictly ascending; Impact decreasing as SaleSize grows;
// an invalid Impact or FilledFraction. TokensSold, Proceeds and AveragePrice are
// carried for the report and not cross-checked against each other.
func NewCurve(s ports.PoolSnapshot) (Curve, error) {
	if !s.Source.IsValid() || !s.Asset.IsValid() || !s.ReferencePrice.IsValid() {
		return Curve{}, fmt.Errorf("%w: curve needs a valid source, asset and reference price", shared.ErrInvalidValue)
	}
	if len(s.Points) == 0 {
		return Curve{}, fmt.Errorf("%w: curve has no points", shared.ErrInvalidValue)
	}
	for i, p := range s.Points {
		if err := checkPoint(p, s.Points[:i]); err != nil {
			return Curve{}, err
		}
	}
	pts := make([]ports.ImpactPoint, len(s.Points))
	copy(pts, s.Points)
	return Curve{asset: s.Asset, source: s.Source, ref: s.ReferencePrice, points: pts}, nil
}

func checkPoint(p ports.ImpactPoint, prev []ports.ImpactPoint) error {
	if !p.SaleSize.IsValid() || p.SaleSize.Sign() <= 0 {
		return fmt.Errorf("%w: point sale size must be positive", shared.ErrInvalidValue)
	}
	if err := checkBP(p.Impact); err != nil {
		return err
	}
	if err := checkBP(p.FilledFraction); err != nil {
		return err
	}
	if len(prev) == 0 {
		return nil
	}
	last := prev[len(prev)-1]
	if p.SaleSize.Cmp(last.SaleSize) <= 0 {
		return fmt.Errorf("%w: point sale sizes must be strictly ascending", shared.ErrInvalidValue)
	}
	if p.Impact.Value() < last.Impact.Value() {
		return fmt.Errorf("%w: impact must not fall as the sale grows", shared.ErrInvalidValue)
	}
	return nil
}

func checkBP(b shared.BasisPoints) error {
	if _, err := shared.NewBasisPoints(b.Value()); err != nil {
		return err
	}
	return nil
}

// Asset returns the curve's asset.
func (c Curve) Asset() shared.AssetID { return c.asset }

// Source returns how the curve was measured.
func (c Curve) Source() ports.ImpactSource { return c.source }

// ReferencePrice returns the price impact is measured against.
func (c Curve) ReferencePrice() shared.Price { return c.ref }

// LargestSale returns the largest measured sale size.
func (c Curve) LargestSale() shared.Money { return c.points[len(c.points)-1].SaleSize }

// base is the 1x impact and fill of a sale before the multiplier.
type base struct {
	region Region
	impact shared.BasisPoints
	filled shared.BasisPoints
}

// locate applies the D-33 rules (PROVISIONAL D-L7-01): the step below the
// sale holds, nothing is extrapolated upward.
func (c Curve) locate(sale shared.Money) (base, error) {
	first := c.points[0]
	if sale.Cmp(first.SaleSize) < 0 {
		return base{region: RegionBelowFirst, filled: fullFill()}, nil
	}
	idx := 0
	for i, p := range c.points {
		if sale.Cmp(p.SaleSize) >= 0 {
			idx = i
		}
	}
	lower := c.points[idx]
	switch {
	case sale.Equal(lower.SaleSize):
		return base{region: RegionMeasured, impact: lower.Impact, filled: lower.FilledFraction}, nil
	case idx == len(c.points)-1:
		f, err := scaledFill(lower, sale)
		return base{region: RegionExtrapolated, impact: lower.Impact, filled: f}, err
	default:
		f, err := scaledFill(lower, sale)
		return base{region: RegionInterpolated, impact: lower.Impact, filled: f}, err
	}
}

func fullFill() shared.BasisPoints {
	return mustBP(shared.BasisPointsDenominator)
}

func mustBP(v int64) shared.BasisPoints {
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		return shared.BasisPoints{}
	}
	return b
}

// scaledFill keeps a fully filled point full and shrinks a partly filled
// point's fraction in proportion to how far the sale outgrew it (the visible
// depth is fixed).
func scaledFill(p ports.ImpactPoint, sale shared.Money) (shared.BasisPoints, error) {
	if p.FilledFraction.Value() >= shared.BasisPointsDenominator {
		return p.FilledFraction, nil
	}
	num := new(big.Int).Mul(big.NewInt(p.FilledFraction.Value()), p.SaleSize.Micros())
	num.Div(num, sale.Micros())
	return shared.NewBasisPoints(num.Int64())
}

// Evaluate returns the impact of selling sale at multiplier m. Rules (D-33,
// PROVISIONAL D-L7-01): below the first point 0; at a point its measured
// impact; between points the LOWER point's impact (a step, so interpolation
// never exceeds the chord); beyond the last point that point's impact held
// flat (never extrapolated upward). Sale <= 0, an invalid Money or an invalid
// multiplier is ErrInvalidValue.
func (c Curve) Evaluate(sale shared.Money, m Multiplier) (Result, error) {
	if !sale.IsValid() || sale.Sign() <= 0 || !m.IsValid() {
		return Result{}, fmt.Errorf("%w: evaluate needs a positive sale and a valid multiplier", shared.ErrInvalidValue)
	}
	b, err := c.locate(sale)
	if err != nil {
		return Result{}, err
	}
	scaled := b.impact.Value() * m.permille / 1000
	if scaled > shared.BasisPointsDenominator {
		scaled = shared.BasisPointsDenominator
	}
	imp := mustBP(scaled)
	r := Result{Multiplier: m, Region: b.region, BaseImpact: b.impact, Impact: imp, FilledFraction: b.filled}
	return c.price(r, sale)
}

// price fills AveragePrice and Proceeds of r.
func (c Curve) price(r Result, sale shared.Money) (Result, error) {
	keep := r.Impact.Complement()
	if keep.Value() > 0 {
		micros := new(big.Int).Mul(c.ref.Micros(), big.NewInt(keep.Value()))
		micros.Div(micros, big.NewInt(shared.BasisPointsDenominator))
		avg, err := shared.NewPrice(micros)
		if err != nil {
			return Result{}, err
		}
		r.AveragePrice = avg
	}
	filled, err := sale.ScaleBP(r.FilledFraction, shared.RoundDown)
	if err != nil {
		return Result{}, err
	}
	r.Proceeds, err = filled.ScaleBP(keep, shared.RoundDown)
	if err != nil {
		return Result{}, err
	}
	return r, nil
}

// Sweep evaluates sale at every multiplier, in the given order. An empty list is ErrInvalidValue.
func (c Curve) Sweep(sale shared.Money, ms []Multiplier) ([]Result, error) {
	if len(ms) == 0 {
		return nil, fmt.Errorf("%w: empty multiplier list", shared.ErrInvalidValue)
	}
	out := make([]Result, 0, len(ms))
	for _, m := range ms {
		r, err := c.Evaluate(sale, m)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
