package impact_test

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func TestFR_BL_05_NewCurveAccessors(t *testing.T) {
	s := snap(t, pt(t, "50000", 30, 10000), pt(t, "250000", 132, 10000))
	c, err := impact.NewCurve(s)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Asset().Equal(s.Asset) || c.Source() != ports.ImpactSourceKrakenBook {
		t.Errorf("asset/source = %v/%v", c.Asset(), c.Source())
	}
	if !c.ReferencePrice().Equal(price(t, "100")) {
		t.Errorf("reference = %v", c.ReferencePrice())
	}
	if !c.LargestSale().Equal(money(t, "250000")) {
		t.Errorf("largest = %v", c.LargestSale())
	}
}

func TestFR_BL_05_NewCurveRejects(t *testing.T) {
	cases := map[string]func(s *ports.PoolSnapshot){
		"no points":       func(s *ports.PoolSnapshot) { s.Points = nil },
		"invalid source":  func(s *ports.PoolSnapshot) { s.Source = "bogus" },
		"zero reference":  func(s *ports.PoolSnapshot) { s.ReferencePrice = shared.Price{} },
		"invalid asset":   func(s *ports.PoolSnapshot) { s.Asset = shared.AssetID{} },
		"zero sale size":  func(s *ports.PoolSnapshot) { s.Points[0].SaleSize = money(t, "0") },
		"unset sale size": func(s *ports.PoolSnapshot) { s.Points[0].SaleSize = shared.Money{} },
		"duplicate size":  func(s *ports.PoolSnapshot) { s.Points[1].SaleSize = s.Points[0].SaleSize },
		"descending size": func(s *ports.PoolSnapshot) { s.Points[0], s.Points[1] = s.Points[1], s.Points[0] },
		"impact falls": func(s *ports.PoolSnapshot) {
			s.Points[1].Impact = bp(t, 10)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := snap(t, pt(t, "50000", 30, 10000), pt(t, "250000", 132, 10000))
			mutate(&s)
			if _, err := impact.NewCurve(s); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
}

func TestFR_BL_05_NewCurveAcceptsEqualImpacts(t *testing.T) {
	// Kraken META: the book is exhausted, so 250k and 1M carry the same impact.
	if _, err := impact.NewCurve(snap(t, pt(t, "250000", 3601, 5781), pt(t, "1000000", 3601, 1445))); err != nil {
		t.Fatalf("equal impacts must be accepted: %v", err)
	}
}

func TestFR_BL_05_NewCurveCopiesPoints(t *testing.T) {
	s := snap(t, pt(t, "50000", 30, 10000), pt(t, "250000", 132, 10000))
	c, err := impact.NewCurve(s)
	if err != nil {
		t.Fatal(err)
	}
	before := eval(t, c, "250000", 1000)
	s.Points[1].Impact = bp(t, 9000)
	s.Points[0] = pt(t, "1", 0, 10000)
	if after := eval(t, c, "250000", 1000); after.Impact.Value() != before.Impact.Value() {
		t.Fatalf("curve changed after the caller mutated the snapshot: %d -> %d", before.Impact.Value(), after.Impact.Value())
	}
}

func TestD33_AtMeasuredPointReturnsMeasuredImpact(t *testing.T) {
	c := curve(t)
	for sale, want := range map[string]int64{"50000": 30, "250000": 132, "1000000": 3077} {
		r := eval(t, c, sale, 1000)
		if r.Region != impact.RegionMeasured || r.BaseImpact.Value() != want || r.Impact.Value() != want {
			t.Errorf("sale %s: region %s base %d impact %d, want measured %d", sale, r.Region, r.BaseImpact.Value(), r.Impact.Value(), want)
		}
		if r.FilledFraction.Value() != 10000 {
			t.Errorf("sale %s filled = %d", sale, r.FilledFraction.Value())
		}
	}
}

func TestD33_BetweenPointsHoldsLowerPointImpact(t *testing.T) {
	c := curve(t)
	for sale, want := range map[string]int64{
		"50000.000001":  30, // just above the first point: still the lower impact
		"150000":        30, // chord would give 81
		"249999.999999": 30, // just below the second point
		"250000.000001": 132,
		"999999.999999": 132, // chord would give about 3070
	} {
		r := eval(t, c, sale, 1000)
		if r.Region != impact.RegionInterpolated || r.Impact.Value() != want {
			t.Errorf("sale %s: region %s impact %d, want interpolated %d", sale, r.Region, r.Impact.Value(), want)
		}
	}
}

func TestD33_InterpolationNeverExceedsChord(t *testing.T) {
	c := curve(t)
	type seg struct {
		lo, hi         int64 // sale in whole USD
		loImp, hiImp   int64
		mid1, mid2, m3 int64
	}
	for _, s := range []seg{{50000, 250000, 30, 132, 60000, 150000, 240000}, {250000, 1000000, 132, 3077, 300000, 600000, 990000}} {
		for _, sale := range []int64{s.mid1, s.mid2, s.m3} {
			chord := s.loImp + (s.hiImp-s.loImp)*(sale-s.lo)/(s.hi-s.lo)
			r := eval(t, c, itoa(sale), 1000)
			if r.Impact.Value() > chord || r.Impact.Value() < s.loImp {
				t.Errorf("sale %d: impact %d outside [%d, chord %d]", sale, r.Impact.Value(), s.loImp, chord)
			}
		}
	}
}

func TestD33_BelowFirstPointImpactIsZero(t *testing.T) {
	c := curve(t)
	for _, sale := range []string{"0.000001", "1", "1000", "49999.999999"} {
		r := eval(t, c, sale, 1000)
		if r.Region != impact.RegionBelowFirst || r.Impact.Value() != 0 || r.BaseImpact.Value() != 0 || r.FilledFraction.Value() != 10000 {
			t.Errorf("sale %s: %+v", sale, r)
		}
		if !r.AveragePrice.Equal(price(t, "100")) {
			t.Errorf("sale %s: average price = %v, want the reference 100", sale, r.AveragePrice)
		}
	}
}

func TestD33_BeyondLargestSizeHoldsLastImpactFlat(t *testing.T) {
	c := curve(t)
	for _, sale := range []string{"1000000.000001", "2000000", "50000000", "9000000000"} {
		r := eval(t, c, sale, 1000)
		if r.Region != impact.RegionExtrapolated || r.Impact.Value() != 3077 || r.BaseImpact.Value() != 3077 {
			t.Errorf("sale %s: region %s impact %d, want extrapolated flat 3077", sale, r.Region, r.Impact.Value())
		}
		if r.FilledFraction.Value() != 10000 {
			t.Errorf("sale %s: a fully filled last point stays fully filled, got %d", sale, r.FilledFraction.Value())
		}
	}
}

func TestD33_ExtrapolationOfPartialFillScalesFilledFraction(t *testing.T) {
	// Kraken META: 250k filled 5781bp; the visible depth is fixed, so 500k fills half as much.
	c, err := impact.NewCurve(snap(t, pt(t, "50000", 18, 10000), pt(t, "250000", 3601, 5781)))
	if err != nil {
		t.Fatal(err)
	}
	r := eval(t, c, "500000", 1000)
	if r.Region != impact.RegionExtrapolated || r.FilledFraction.Value() != 2890 {
		t.Fatalf("region %s filled %d, want extrapolated 2890", r.Region, r.FilledFraction.Value())
	}
	if r.Impact.Value() != 3601 {
		t.Errorf("impact = %d, want held 3601", r.Impact.Value())
	}
	at := eval(t, c, "250000", 1000)
	if at.FilledFraction.Value() != 5781 {
		t.Errorf("at the point filled = %d, want 5781", at.FilledFraction.Value())
	}
}

func TestD33_InterpolatedAfterFullPointStaysFilled(t *testing.T) {
	c, err := impact.NewCurve(snap(t, pt(t, "50000", 18, 10000), pt(t, "250000", 3601, 5781)))
	if err != nil {
		t.Fatal(err)
	}
	r := eval(t, c, "100000", 1000)
	if r.Region != impact.RegionInterpolated || r.FilledFraction.Value() != 10000 {
		t.Fatalf("region %s filled %d, want interpolated 10000 (hold the lower, full point)", r.Region, r.FilledFraction.Value())
	}
}

func TestD33_SweepMultipliersScaleImpactRoundingDown(t *testing.T) {
	c, err := impact.NewCurve(snap(t, pt(t, "50000", 25, 10000), pt(t, "250000", 133, 10000)))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sale     string
		permille int64
		base     int64
		want     int64
	}{
		{"50000", 500, 25, 12}, // 12.5 rounds down: understates
		{"50000", 1000, 25, 25},
		{"50000", 2000, 25, 50},
		{"250000", 500, 133, 66}, // 66.5
		{"250000", 2000, 133, 266},
		{"250000", 1500, 133, 199}, // 199.5
		{"250000", 1, 133, 0},      // 0.133 rounds down to 0
	}
	for _, tc := range cases {
		r := eval(t, c, tc.sale, tc.permille)
		if r.BaseImpact.Value() != tc.base || r.Impact.Value() != tc.want {
			t.Errorf("sale %s x%d: base %d impact %d, want base %d impact %d", tc.sale, tc.permille, r.BaseImpact.Value(), r.Impact.Value(), tc.base, tc.want)
		}
		if r.Multiplier.Permille() != tc.permille {
			t.Errorf("result multiplier = %d, want %d", r.Multiplier.Permille(), tc.permille)
		}
	}
}

func TestD33_MultipliedImpactCapsAtFullLoss(t *testing.T) {
	c, err := impact.NewCurve(snap(t, pt(t, "50000", 6000, 10000)))
	if err != nil {
		t.Fatal(err)
	}
	r := eval(t, c, "50000", 2000)
	if r.Impact.Value() != 10000 || r.BaseImpact.Value() != 6000 {
		t.Fatalf("impact %d base %d, want capped 10000 and base 6000", r.Impact.Value(), r.BaseImpact.Value())
	}
	if r.AveragePrice.IsValid() {
		t.Errorf("average price at 100%% impact must be the zero Price, got %v", r.AveragePrice)
	}
	if !r.Proceeds.IsZero() {
		t.Errorf("proceeds at 100%% impact = %v, want 0", r.Proceeds)
	}
}

func TestFR_BL_05_AveragePriceAndProceeds(t *testing.T) {
	c, err := impact.NewCurve(snap(t, pt(t, "50000", 50, 10000), pt(t, "250000", 200, 5000)))
	if err != nil {
		t.Fatal(err)
	}
	r := eval(t, c, "50000", 1000) // reference 100, 50bp
	if !r.AveragePrice.Equal(price(t, "99.5")) {
		t.Errorf("average price = %v, want 99.500000", r.AveragePrice)
	}
	if !r.Proceeds.Equal(money(t, "49750")) { // 50000 * 0.995
		t.Errorf("proceeds = %v, want 49750", r.Proceeds)
	}
	r2 := eval(t, c, "250000", 1000) // 200bp, half filled
	if !r2.AveragePrice.Equal(price(t, "98")) {
		t.Errorf("average price = %v, want 98", r2.AveragePrice)
	}
	if !r2.Proceeds.Equal(money(t, "122500")) { // 250000 * 0.5 * 0.98
		t.Errorf("proceeds = %v, want 122500", r2.Proceeds)
	}
	r3 := eval(t, c, "50000", 2000) // 100bp
	if !r3.AveragePrice.Equal(price(t, "99")) || !r3.Proceeds.Equal(money(t, "49500")) {
		t.Errorf("2x: price %v proceeds %v, want 99 / 49500", r3.AveragePrice, r3.Proceeds)
	}
}

func TestFR_BL_05_AveragePriceRoundsDown(t *testing.T) {
	c, err := impact.NewCurve(snap(t, pt(t, "50000", 33, 10000)))
	if err != nil {
		t.Fatal(err)
	}
	// 100 * (10000-33)/10000 = 99.67 exactly; use 1x on reference 100.
	if r := eval(t, c, "50000", 1000); !r.AveragePrice.Equal(price(t, "99.67")) {
		t.Errorf("price = %v", r.AveragePrice)
	}
	// Reference 33.333333 at 1bp: 33.333333 * 0.9999 = 33.32999967 -> 33.329999 (down).
	s := snap(t, pt(t, "50000", 1, 10000))
	s.ReferencePrice = price(t, "33.333333")
	c2, err := impact.NewCurve(s)
	if err != nil {
		t.Fatal(err)
	}
	if r := eval(t, c2, "50000", 1000); !r.AveragePrice.Equal(price(t, "33.329999")) {
		t.Errorf("price = %v, want 33.329999 (rounded down)", r.AveragePrice)
	}
}

func TestFR_BL_05_EvaluateRejectsBadSale(t *testing.T) {
	c := curve(t)
	for name, sale := range map[string]shared.Money{
		"zero":     money(t, "0"),
		"negative": money(t, "-1"),
		"unset":    {},
	} {
		if _, err := c.Evaluate(sale, mult(t, 1000)); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestD33_SweepReturnsAllThreeInOrder(t *testing.T) {
	c := curve(t)
	got, err := c.Sweep(money(t, "250000"), impact.DefaultSweep())
	if err != nil {
		t.Fatal(err)
	}
	wantImp := []int64{66, 132, 264}
	if len(got) != 3 {
		t.Fatalf("len = %d", len(got))
	}
	for i, r := range got {
		if r.Impact.Value() != wantImp[i] || r.Multiplier.Permille() != []int64{500, 1000, 2000}[i] {
			t.Errorf("sweep[%d] = x%d impact %d, want impact %d", i, r.Multiplier.Permille(), r.Impact.Value(), wantImp[i])
		}
	}
	if !(got[0].AveragePrice.Cmp(got[1].AveragePrice) > 0 && got[1].AveragePrice.Cmp(got[2].AveragePrice) > 0) {
		t.Error("average price must fall as the multiplier rises")
	}
	if !(got[0].Proceeds.Cmp(got[1].Proceeds) > 0 && got[1].Proceeds.Cmp(got[2].Proceeds) > 0) {
		t.Error("proceeds must fall as the multiplier rises")
	}
}

func TestD33_SweepRejectsEmptyAndBadInputs(t *testing.T) {
	c := curve(t)
	if _, err := c.Sweep(money(t, "50000"), nil); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("empty sweep err = %v", err)
	}
	if _, err := c.Sweep(money(t, "0"), impact.DefaultSweep()); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero sale err = %v", err)
	}
	if _, err := c.Sweep(money(t, "50000"), []impact.Multiplier{{}}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero multiplier err = %v", err)
	}
}

func TestFR_BL_05_ImpactIsDeterministic(t *testing.T) {
	a, b := curve(t), curve(t)
	for _, sale := range []string{"1", "50000", "123456.789", "250000", "700000", "5000000"} {
		for _, m := range impact.DefaultSweep() {
			r1, err1 := a.Evaluate(money(t, sale), m)
			r2, err2 := b.Evaluate(money(t, sale), m)
			if err1 != nil || err2 != nil {
				t.Fatal(err1, err2)
			}
			if r1.Impact.Value() != r2.Impact.Value() || r1.Region != r2.Region || !r1.Proceeds.Equal(r2.Proceeds) || !r1.AveragePrice.Equal(r2.AveragePrice) {
				t.Fatalf("sale %s %v: runs differ", sale, m)
			}
			if again, _ := a.Evaluate(money(t, sale), m); again.Impact.Value() != r1.Impact.Value() {
				t.Fatal("repeated Evaluate on one curve differs")
			}
		}
	}
}

func TestD33_PropertyImpactMonotoneAndNeverAboveChord(t *testing.T) {
	c := curve(t)
	rapid.Check(t, func(rt *rapid.T) {
		a := rapid.Int64Range(1, 3_000_000).Draw(rt, "a")
		b := rapid.Int64Range(a, 3_000_000).Draw(rt, "b")
		pm := rapid.SampledFrom([]int64{500, 1000, 2000}).Draw(rt, "permille")
		ra := eval(rt, c, itoa(a), pm)
		rb := eval(rt, c, itoa(b), pm)
		if ra.Impact.Value() > rb.Impact.Value() {
			rt.Fatalf("impact not monotone: sale %d -> %d, sale %d -> %d", a, ra.Impact.Value(), b, rb.Impact.Value())
		}
		if ra.Impact.Value() > 10000 {
			rt.Fatalf("impact above 100%%: %d", ra.Impact.Value())
		}
		// Understatement: never above the linear chord of the measured points, and
		// never above the next measured impact.
		if a > 1_000_000 && ra.Impact.Value() > 3077*pm/1000 {
			rt.Fatalf("extrapolated impact %d exceeds the held last point", ra.Impact.Value())
		}
		// Multipliers are ordered.
		lo, hi := eval(rt, c, itoa(a), 500), eval(rt, c, itoa(a), 2000)
		if lo.Impact.Value() > hi.Impact.Value() {
			rt.Fatalf("0.5x impact %d above 2x impact %d", lo.Impact.Value(), hi.Impact.Value())
		}
	})
}
