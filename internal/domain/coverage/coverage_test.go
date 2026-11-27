package coverage_test

import (
	"errors"
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// ---- helpers: an independent exact-rational oracle ----

var (
	e4  = big.NewInt(10_000)
	e18 = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
)

func bi(v int64) *big.Int { return big.NewInt(v) }

func bp(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func px(t testing.TB, micros int64) shared.Price {
	t.Helper()
	p, err := shared.NewPrice(bi(micros))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func qty(t testing.TB, units *big.Int) shared.Quantity {
	t.Helper()
	q, err := shared.NewQuantity(units)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// whole returns n whole units of collateral (n x 1e18).
func whole(t testing.TB, n int64) shared.Quantity {
	return qty(t, new(big.Int).Mul(bi(n), e18))
}

func usd(t testing.TB, micros int64) shared.Money {
	t.Helper()
	m, err := shared.NewMoney(bi(micros))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func ceilDiv(n, d *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(n, d, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, bi(1))
	}
	return q
}

func floorDiv(n, d *big.Int) *big.Int { return new(big.Int).Quo(n, d) }

// oracleStressPrice is floor(ref x (10000 - drop) / 10000) micros.
func oracleStressPrice(ref int64, drop int64) *big.Int {
	n := new(big.Int).Mul(bi(ref), bi(10_000-drop))
	return floorDiv(n, e4)
}

// oracleQty is the exact D-106 quantity for one position at stress price sp
// (micros), in 1e-18 units, rounded UP, with all caps. liquidatable reports
// the strict LTV > LLTV test.
func oracleQty(coll *big.Int, debt *big.Int, lltv, disc, tb int64, sp *big.Int) *big.Int {
	// value (micros x 1e18 scale): coll x sp ; debt scaled: debt x 1e18.
	v := new(big.Int).Mul(coll, sp)
	d := new(big.Int).Mul(debt, e18)
	// liquidatable iff D/V > LLTV/1e4  <=>  D x 1e4 > LLTV x V
	if new(big.Int).Mul(d, e4).Cmp(new(big.Int).Mul(bi(lltv), v)) <= 0 {
		return bi(0)
	}
	if d.Cmp(v) >= 0 { // underwater: LTV >= 1
		return new(big.Int).Set(coll)
	}
	T := lltv - tb
	// qty = (1e4 D - T V) / ((1e4 - disc - T) x sp)   (D, V at 1e18 scale gives units)
	num := new(big.Int).Sub(new(big.Int).Mul(e4, d), new(big.Int).Mul(bi(T), v))
	den := new(big.Int).Mul(bi(10_000-disc-T), sp)
	qP := ceilDiv(new(big.Int).Mul(num, bi(1)), den)
	// debt cap: qty <= D / (sp (1-d)) = 1e4 D / (sp (1e4 - disc))
	qCap := ceilDiv(new(big.Int).Mul(e4, d), new(big.Int).Mul(sp, bi(10_000-disc)))
	out := qP
	if qCap.Cmp(out) < 0 {
		out = qCap
	}
	if coll.Cmp(out) < 0 {
		out = new(big.Int).Set(coll)
	}
	if out.Sign() < 0 {
		out = bi(0)
	}
	return out
}

func pos(t testing.TB, coll *big.Int, debtMicros int64, lltv, disc int64) coverage.Position {
	return coverage.Position{
		Collateral:     qty(t, coll),
		Debt:           usd(t, debtMicros),
		LiquidationLTV: bp(t, lltv),
		DiscountCap:    bp(t, disc),
	}
}

func stressQ(t testing.TB, p coverage.Position, sp int64, tb int64) shared.Quantity {
	t.Helper()
	q, err := coverage.StressQuantity(p, px(t, sp), bp(t, tb))
	if err != nil {
		t.Fatalf("StressQuantity: %v", err)
	}
	return q
}

func mustCompute(t testing.TB, in coverage.Input) coverage.Result {
	t.Helper()
	r, err := coverage.Compute(in)
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	return r
}

func baseInput(t testing.TB) coverage.Input {
	return coverage.Input{
		Reference:      px(t, 100_000_000), // $100
		StressDropBP:   bp(t, 1500),
		TargetBufferBP: bp(t, 500),
		Available:      whole(t, 10),
		Positions:      nil,
	}
}

// ---- FR-COV-01: definition, ceiling, zero need ----

func TestFR_COV_01_MaxBPConstant(t *testing.T) {
	if coverage.MaxBP != 1_000_000 {
		t.Fatalf("MaxBP = %d, want 1000000", coverage.MaxBP)
	}
}

func TestFR_COV_01_ZeroNeedIsMaxBP(t *testing.T) {
	in := baseInput(t)
	r := mustCompute(t, in) // no positions
	if r.CoverageBP != coverage.MaxBP {
		t.Fatalf("no positions: coverage = %d, want MaxBP", r.CoverageBP)
	}
	if !r.StressSale.IsZero() {
		t.Fatalf("StressSale = %s, want 0", r.StressSale)
	}
	// zero available and zero need is still MaxBP (no stress sale at all)
	in.Available = shared.ZeroQuantity()
	if r := mustCompute(t, in); r.CoverageBP != coverage.MaxBP {
		t.Fatalf("zero available, zero need: coverage = %d, want MaxBP", r.CoverageBP)
	}
}

func TestFR_COV_01_HealthyPositionsContributeNothing(t *testing.T) {
	in := baseInput(t)
	// 10 units at $85 stress = $850; debt $500 -> LTV 58.8% < 80%
	in.Positions = []coverage.Position{pos(t, new(big.Int).Mul(bi(10), e18), 500_000_000, 8000, 500)}
	r := mustCompute(t, in)
	if r.CoverageBP != coverage.MaxBP || !r.StressSale.IsZero() {
		t.Fatalf("healthy position: coverage %d sale %s", r.CoverageBP, r.StressSale)
	}
}

func TestFR_COV_01_ExactRatio(t *testing.T) {
	in := baseInput(t)
	p := pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500)
	in.Positions = []coverage.Position{p}
	sp := oracleStressPrice(100_000_000, 1500)
	sale := oracleQty(new(big.Int).Mul(bi(100), e18), bi(7_000_000_000), 8000, 500, 500, sp)
	if sale.Sign() == 0 {
		t.Fatal("test setup: position must be liquidatable")
	}
	avail := floorDiv(new(big.Int).Mul(sale, bi(1)), bi(2)) // half the need
	in.Available = qty(t, avail)
	r := mustCompute(t, in)
	want := floorDiv(new(big.Int).Mul(avail, e4), sale)
	if r.CoverageBP != want.Int64() {
		t.Fatalf("coverage = %d, want %s", r.CoverageBP, want)
	}
	if got := r.StressSale.Units(); got.Cmp(sale) != 0 {
		t.Fatalf("StressSale = %s, want %s", got, sale)
	}
	if got := r.StressPrice.Micros(); got.Cmp(sp) != 0 {
		t.Fatalf("StressPrice = %s, want %s", got, sp)
	}
	if !r.Available.Equal(in.Available) {
		t.Fatalf("Available not echoed: %s", r.Available)
	}
}

func TestFR_COV_01_CapacityEqualsNeedIs10000(t *testing.T) {
	in := baseInput(t)
	p := pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500)
	sale := stressQ(t, p, 85_000_000, 500)
	in.Positions = []coverage.Position{p}
	in.Available = sale
	if r := mustCompute(t, in); r.CoverageBP != 10_000 {
		t.Fatalf("capacity == need: coverage = %d, want 10000", r.CoverageBP)
	}
}

func TestFR_COV_01_ZeroAvailableWithNeedIsZero(t *testing.T) {
	in := baseInput(t)
	in.Available = shared.ZeroQuantity()
	in.Positions = []coverage.Position{pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500)}
	if r := mustCompute(t, in); r.CoverageBP != 0 {
		t.Fatalf("coverage = %d, want 0", r.CoverageBP)
	}
}

func TestFR_COV_01_CeilingAppliesToLargeRatio(t *testing.T) {
	in := baseInput(t)
	// need is 1 unit of 1e-18 at best; make capacity huge so the ratio exceeds MaxBP.
	in.Positions = []coverage.Position{pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500)}
	in.Available = whole(t, 1_000_000_000)
	if r := mustCompute(t, in); r.CoverageBP != coverage.MaxBP {
		t.Fatalf("coverage = %d, want capped at MaxBP", r.CoverageBP)
	}
}

func TestFR_COV_01_SumsPositionsAcrossVenues(t *testing.T) {
	in := baseInput(t)
	p1 := pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500)
	p2 := pos(t, new(big.Int).Mul(bi(50), e18), 3_800_000_000, 8500, 300)
	p3 := pos(t, new(big.Int).Mul(bi(10), e18), 100_000_000, 8000, 500) // healthy
	in.Positions = []coverage.Position{p1, p2, p3}
	s1 := stressQ(t, p1, 85_000_000, 500)
	s2 := stressQ(t, p2, 85_000_000, 500)
	sum := new(big.Int).Add(s1.Units(), s2.Units())
	r := mustCompute(t, in)
	if r.StressSale.Units().Cmp(sum) != 0 {
		t.Fatalf("StressSale = %s, want %s", r.StressSale.Units(), sum)
	}
	if s1.IsZero() || s2.IsZero() {
		t.Fatal("test setup: both positions must be liquidatable")
	}
}

// ---- FR-COV-02 / D-107(a),(b): stress price and liquidatable-only ----

func TestFR_COV_02_StressPriceRoundsDown(t *testing.T) {
	cases := []struct{ ref, drop int64 }{
		{100_000_000, 1500},
		{333_333, 1},      // 333333*9999/10000 = 333299.6667 -> 333299
		{1_000_001, 3333}, // fractional
		{7, 5000},         // 3.5 -> 3
		{123_456_789, 9999},
	}
	for _, c := range cases {
		in := baseInput(t)
		in.Reference = px(t, c.ref)
		in.StressDropBP = bp(t, c.drop)
		want := oracleStressPrice(c.ref, c.drop)
		if want.Sign() == 0 {
			continue
		}
		r := mustCompute(t, in)
		if r.StressPrice.Micros().Cmp(want) != 0 {
			t.Errorf("ref %d drop %d: stress price %s, want %s", c.ref, c.drop, r.StressPrice.Micros(), want)
		}
	}
}

func TestFR_COV_02_StressPriceZeroIsInvalid(t *testing.T) {
	in := baseInput(t)
	in.Reference = px(t, 1)
	in.StressDropBP = bp(t, 9999) // floor(1 x 1 / 10000) = 0, not a valid price
	if _, err := coverage.Compute(in); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_COV_02_LiquidatableStrictlyAboveThreshold(t *testing.T) {
	// 100 units at $85 = $8500 value. LLTV 80% -> threshold debt $6800.
	coll := new(big.Int).Mul(bi(100), e18)
	at := pos(t, coll, 6_800_000_000, 8000, 500)
	if q := stressQ(t, at, 85_000_000, 500); !q.IsZero() {
		t.Fatalf("LTV exactly at LLTV must contribute 0, got %s", q)
	}
	above := pos(t, coll, 6_800_000_001, 8000, 500)
	if q := stressQ(t, above, 85_000_000, 500); q.IsZero() {
		t.Fatal("LTV one micro above LLTV must contribute")
	}
	below := pos(t, coll, 6_799_999_999, 8000, 500)
	if q := stressQ(t, below, 85_000_000, 500); !q.IsZero() {
		t.Fatalf("LTV below LLTV must contribute 0, got %s", q)
	}
}

func TestFR_COV_02_UsesStressedNotReferenceLTV(t *testing.T) {
	// Healthy at the reference ($100: LTV 70%), liquidatable at stress ($85: LTV 82.4%).
	in := baseInput(t)
	p := pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500)
	in.Positions = []coverage.Position{p}
	r := mustCompute(t, in)
	if r.StressSale.IsZero() {
		t.Fatal("position liquidatable only at stress price must count")
	}
}

func TestFR_COV_02_UnderwaterContributesFullCollateral(t *testing.T) {
	coll := new(big.Int).Mul(bi(100), e18)
	// value at $85 = $8500; debt $9000 -> LTV > 1
	p := pos(t, coll, 9_000_000_000, 8000, 500)
	if q := stressQ(t, p, 85_000_000, 500); q.Units().Cmp(coll) != 0 {
		t.Fatalf("underwater: %s, want full collateral", q)
	}
	// LTV exactly 1 is underwater (>= 1)
	p = pos(t, coll, 8_500_000_000, 8000, 500)
	if q := stressQ(t, p, 85_000_000, 500); q.Units().Cmp(coll) != 0 {
		t.Fatalf("LTV == 1: %s, want full collateral", q)
	}
	// just below 1 is not full-collateral unless caps say so
	p = pos(t, coll, 8_499_999_999, 8000, 500)
	if q := stressQ(t, p, 85_000_000, 500); q.Units().Cmp(coll) > 0 {
		t.Fatalf("LTV < 1 exceeds collateral: %s", q)
	}
}

func TestFR_COV_02_ZeroDebtOrZeroCollateral(t *testing.T) {
	coll := new(big.Int).Mul(bi(100), e18)
	if q := stressQ(t, pos(t, coll, 0, 8000, 500), 85_000_000, 500); !q.IsZero() {
		t.Fatalf("zero debt: %s", q)
	}
	if q := stressQ(t, pos(t, bi(0), 0, 8000, 500), 85_000_000, 500); !q.IsZero() {
		t.Fatalf("empty position: %s", q)
	}
	// debt with no collateral is underwater: full collateral = 0
	if q := stressQ(t, pos(t, bi(0), 1_000_000, 8000, 500), 85_000_000, 500); !q.IsZero() {
		t.Fatalf("no collateral: %s", q)
	}
}

func TestFR_COV_02_PerPositionOwnThresholdAndCap(t *testing.T) {
	coll := new(big.Int).Mul(bi(100), e18)
	// Same debt, different market thresholds: only the lower-LLTV market is liquidatable.
	debt := int64(7_000_000_000) // LTV 82.35% at $85
	if q := stressQ(t, pos(t, coll, debt, 8000, 500), 85_000_000, 500); q.IsZero() {
		t.Fatal("80% market should be liquidatable")
	}
	if q := stressQ(t, pos(t, coll, debt, 9000, 500), 85_000_000, 500); !q.IsZero() {
		t.Fatal("90% market should not be liquidatable")
	}
	// A larger discount cap needs more collateral for the same restore.
	lo := stressQ(t, pos(t, coll, debt, 8000, 100), 85_000_000, 500)
	hi := stressQ(t, pos(t, coll, debt, 8000, 1000), 85_000_000, 500)
	if hi.Cmp(lo) <= 0 {
		t.Fatalf("higher discount cap must sell more: %s vs %s", hi, lo)
	}
}

// ---- D-106 sizing (via StressQuantity) ----

func TestD106_FormulaExact(t *testing.T) {
	cases := []struct {
		coll        int64 // whole units
		debt        int64 // micros
		lltv, d, tb int64
		sp          int64
	}{
		{100, 7_000_000_000, 8000, 500, 500, 85_000_000},
		{100, 6_900_000_000, 8000, 300, 500, 85_000_000},
		{37, 2_500_000_000, 7500, 250, 0, 90_000_000},
		{1, 90_000_000, 8600, 100, 700, 100_000_000},
		{1000, 70_000_000_000, 9150, 400, 1000, 99_999_999},
	}
	for i, c := range cases {
		coll := new(big.Int).Mul(bi(c.coll), e18)
		p := pos(t, coll, c.debt, c.lltv, c.d)
		want := oracleQty(coll, bi(c.debt), c.lltv, c.d, c.tb, bi(c.sp))
		got := stressQ(t, p, c.sp, c.tb)
		if got.Units().Cmp(want) != 0 {
			t.Errorf("case %d: got %s want %s", i, got.Units(), want)
		}
	}
}

func TestD106_QuantityRoundsUpNeverShort(t *testing.T) {
	// For a non-underwater, non-debt-capped sale, selling the returned quantity must leave
	// LTV <= T: (D - q p (1-d)) <= T (V - q p), exact arithmetic.
	coll := new(big.Int).Mul(bi(100), e18)
	debt := int64(7_000_000_001)
	sp := int64(85_000_001)
	lltv, d, tb := int64(8000), int64(500), int64(500)
	q := stressQ(t, pos(t, coll, debt, lltv, d), sp, tb).Units()
	checkRestored(t, coll, bi(debt), q, lltv, d, tb, bi(sp))
	// and one unit less must fall short (round-up is tight)
	if q.Sign() > 0 {
		short := new(big.Int).Sub(q, bi(1))
		if restored(coll, bi(debt), short, lltv, d, tb, bi(sp)) {
			t.Fatal("quantity not minimal: one unit less also restores")
		}
	}
}

// restored: post-sale LTV <= T, exact (scale: units x micros / 1e18 -> cross-multiplied by 1e18).
func restored(coll, debt, q *big.Int, lltv, d, tb int64, sp *big.Int) bool {
	T := lltv - tb
	// proceeds (x1e18 scale) = q x sp x (1e4 - d) / 1e4
	proceeds := new(big.Int).Mul(q, sp)
	proceeds.Mul(proceeds, bi(10_000-d))
	// work at scale 1e4 x 1e18: remaining debt = debt x 1e4 x 1e18 - proceeds x 1
	remDebt := new(big.Int).Mul(debt, e18)
	remDebt.Mul(remDebt, e4)
	remDebt.Sub(remDebt, proceeds)
	remColl := new(big.Int).Sub(coll, q)
	remVal := new(big.Int).Mul(remColl, sp) // scale 1e18
	remVal.Mul(remVal, e4)                  // scale 1e4 x 1e18
	// LTV <= T/1e4  <=> remDebt x 1e4 <= T x remVal
	return new(big.Int).Mul(remDebt, e4).Cmp(new(big.Int).Mul(bi(T), remVal)) <= 0
}

func checkRestored(t *testing.T, coll, debt, q *big.Int, lltv, d, tb int64, sp *big.Int) {
	t.Helper()
	if !restored(coll, debt, q, lltv, d, tb, sp) {
		t.Fatalf("post-sale LTV above target: q=%s", q)
	}
}

func TestD106_CappedAtCollateral(t *testing.T) {
	// Very large discount cap and tiny collateral: formula would exceed holdings.
	coll := bi(1_000)
	p := pos(t, coll, 1_000_000, 8000, 500) // debt far above value of 1000 wei
	if q := stressQ(t, p, 85_000_000, 500); q.Units().Cmp(coll) > 0 {
		t.Fatalf("quantity %s exceeds collateral %s", q, coll)
	}
}

func TestD106_ProceedsCappedAtDebt(t *testing.T) {
	// LTV between 1-d and 1: restore formula wants more than the debt; sale is capped so
	// proceeds <= debt (D-28): q x p x (1-d) <= D (exact), and one more unit would exceed.
	coll := new(big.Int).Mul(bi(100), e18)
	sp := int64(85_000_000)
	d := int64(500)
	debt := int64(8_300_000_000) // LTV 97.6% > 1-d = 95%, < 1
	q := stressQ(t, pos(t, coll, debt, 8000, d), sp, 500).Units()
	want := oracleQty(coll, bi(debt), 8000, d, 500, bi(sp))
	if q.Cmp(want) != 0 {
		t.Fatalf("got %s want %s", q, want)
	}
	// round up: proceeds may exceed the debt only by less than one unit's worth.
	proceeds := new(big.Int).Mul(q, bi(sp))
	proceeds.Mul(proceeds, bi(10_000-d))
	cap := new(big.Int).Mul(bi(debt), e18)
	cap.Mul(cap, e4)
	one := new(big.Int).Mul(bi(sp), bi(10_000-d))
	if new(big.Int).Sub(proceeds, cap).Cmp(one) >= 0 {
		t.Fatal("proceeds exceed debt by a whole unit or more")
	}
}

func TestD106_AtOrBelowTargetSellsNothing(t *testing.T) {
	// Position liquidatable (LTV > LLTV) can never be at or below T = LLTV - buffer, but
	// with a negative buffer-free check: a position not liquidatable sells nothing.
	coll := new(big.Int).Mul(bi(100), e18)
	for _, debt := range []int64{0, 1, 4_000_000_000, 6_800_000_000} {
		if q := stressQ(t, pos(t, coll, debt, 8000, 500), 85_000_000, 500); !q.IsZero() {
			t.Errorf("debt %d: sold %s, want 0", debt, q)
		}
	}
}

func TestD106_TargetNotBelowOneMinusDiscountIsInvalid(t *testing.T) {
	coll := new(big.Int).Mul(bi(100), e18)
	// T = LLTV - buffer; invalid when T >= 10000 - d.
	cases := []struct{ lltv, d, tb int64 }{
		{9500, 500, 0},  // T = 9500 = 10000 - 500 (equal)
		{9500, 600, 0},  // T > 1-d
		{9000, 1000, 0}, // equal
		{9900, 100, 0},  // T = 9900 = 10000 - 100 (equal)
	}
	for _, c := range cases {
		p := pos(t, coll, 7_000_000_000, c.lltv, c.d)
		_, err := coverage.StressQuantity(p, px(t, 85_000_000), bp(t, c.tb))
		if !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%+v: err = %v, want ErrInvalidValue", c, err)
		}
	}
	// even a position that would sell nothing is rejected: the market is mis-configured.
	p := pos(t, coll, 0, 9500, 500)
	if _, err := coverage.StressQuantity(p, px(t, 85_000_000), bp(t, 0)); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("healthy position in invalid market: err = %v", err)
	}
	// control: T just below 1 - d is accepted
	p = pos(t, coll, 7_000_000_000, 9499, 500)
	if _, err := coverage.StressQuantity(p, px(t, 85_000_000), bp(t, 0)); err != nil {
		t.Errorf("T = 1-d-1bp must be valid: %v", err)
	}
	// control: a buffer pulls T = 9900-500 = 9400 below 1-d = 9900, so it is valid
	p = pos(t, coll, 7_000_000_000, 9900, 100)
	if _, err := coverage.StressQuantity(p, px(t, 85_000_000), bp(t, 500)); err != nil {
		t.Errorf("T = 9400 < 1-d = 9900 must be valid: %v", err)
	}
}

func TestD106_NonPositiveTargetIsInvalid(t *testing.T) {
	coll := new(big.Int).Mul(bi(100), e18)
	p := pos(t, coll, 7_000_000_000, 500, 100)
	// buffer >= LLTV leaves no positive target
	for _, tb := range []int64{500, 600} {
		if _, err := coverage.StressQuantity(p, px(t, 85_000_000), bp(t, tb)); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("buffer %d: err = %v, want ErrInvalidValue", tb, err)
		}
	}
}

func TestD106_InvalidInputsAreErrInvalidValue(t *testing.T) {
	coll := new(big.Int).Mul(bi(100), e18)
	good := pos(t, coll, 7_000_000_000, 8000, 500)
	sp := px(t, 85_000_000)
	tb := bp(t, 500)

	bad := []struct {
		name string
		p    coverage.Position
		sp   shared.Price
		tb   shared.BasisPoints
	}{
		{"zero-value position", coverage.Position{}, sp, tb},
		{"nil collateral", coverage.Position{Debt: usd(t, 1), LiquidationLTV: bp(t, 8000), DiscountCap: bp(t, 500)}, sp, tb},
		{"nil debt", coverage.Position{Collateral: whole(t, 1), LiquidationLTV: bp(t, 8000), DiscountCap: bp(t, 500)}, sp, tb},
		{"zero-value price", good, shared.Price{}, tb},
		{"zero LLTV", pos(t, coll, 1, 0, 500), sp, tb},
		{"LLTV 100%", pos(t, coll, 1, 10_000, 0), sp, tb},
	}
	neg, err := shared.NewMoney(bi(-1))
	if err != nil {
		t.Fatal(err)
	}
	negDebt := good
	negDebt.Debt = neg
	bad = append(bad, struct {
		name string
		p    coverage.Position
		sp   shared.Price
		tb   shared.BasisPoints
	}{"negative debt", negDebt, sp, tb})

	for _, c := range bad {
		if _, err := coverage.StressQuantity(c.p, c.sp, c.tb); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", c.name, err)
		}
	}
}

// ---- Compute: validation ----

func TestFR_COV_01_ComputeInvalidInputs(t *testing.T) {
	good := baseInput(t)
	mk := func(f func(*coverage.Input)) coverage.Input {
		in := good
		f(&in)
		return in
	}
	cases := map[string]coverage.Input{
		"zero input":        {},
		"no reference":      mk(func(in *coverage.Input) { in.Reference = shared.Price{} }),
		"stress drop 0":     mk(func(in *coverage.Input) { in.StressDropBP = bp(t, 0) }),
		"stress drop 10000": mk(func(in *coverage.Input) { in.StressDropBP = bp(t, 10_000) }),
		"nil available":     mk(func(in *coverage.Input) { in.Available = shared.Quantity{} }),
		"bad position": mk(func(in *coverage.Input) {
			in.Positions = []coverage.Position{{}}
		}),
		"market with T >= 1-d": mk(func(in *coverage.Input) {
			in.Positions = []coverage.Position{pos(t, whole(t, 1).Units(), 1, 9900, 600)}
		}),
	}
	for name, in := range cases {
		if _, err := coverage.Compute(in); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	// boundaries 1 and 9999 are valid
	for _, d := range []int64{1, 9999} {
		in := good
		in.StressDropBP = bp(t, d)
		if _, err := coverage.Compute(in); err != nil {
			t.Errorf("drop %d: %v", d, err)
		}
	}
}

func TestFR_COV_01_InvalidResultIsZeroValue(t *testing.T) {
	r, err := coverage.Compute(coverage.Input{})
	if err == nil {
		t.Fatal("want error")
	}
	if r.CoverageBP != 0 {
		t.Fatalf("error result carries coverage %d", r.CoverageBP)
	}
}

// ---- FR-COV-04 purity / determinism ----

func TestFR_COV_04_DeterministicAndInputsNotMutated(t *testing.T) {
	in := baseInput(t)
	in.Positions = []coverage.Position{
		pos(t, new(big.Int).Mul(bi(100), e18), 7_000_000_000, 8000, 500),
		pos(t, new(big.Int).Mul(bi(50), e18), 3_800_000_000, 8500, 300),
	}
	availBefore := in.Available.String()
	collBefore := in.Positions[0].Collateral.String()
	r1 := mustCompute(t, in)
	r2 := mustCompute(t, in)
	if r1.CoverageBP != r2.CoverageBP || !r1.StressSale.Equal(r2.StressSale) || !r1.StressPrice.Equal(r2.StressPrice) {
		t.Fatal("Compute is not deterministic")
	}
	if in.Available.String() != availBefore || in.Positions[0].Collateral.String() != collBefore {
		t.Fatal("Compute mutated its input")
	}
	// order of positions does not matter
	in.Positions[0], in.Positions[1] = in.Positions[1], in.Positions[0]
	if r3 := mustCompute(t, in); r3.CoverageBP != r1.CoverageBP || !r3.StressSale.Equal(r1.StressSale) {
		t.Fatal("Compute depends on position order")
	}
}

// ---- property tests (FR-COV-03, FR-COV-04) ----

func genPosition(t *rapid.T, label string) coverage.Position {
	collUnits := rapid.Int64Range(0, 1_000_000).Draw(t, label+"coll") // x 1e12 units
	coll := new(big.Int).Mul(bi(collUnits), bi(1_000_000_000_000))
	debt := rapid.Int64Range(0, 200_000_000_000).Draw(t, label+"debt")
	lltv := rapid.Int64Range(5000, 9400).Draw(t, label+"lltv")
	disc := rapid.Int64Range(0, 9999-lltv).Draw(t, label+"disc")
	if disc > 500 {
		disc = rapid.Int64Range(0, 500).Draw(t, label+"disc2")
	}
	return coverage.Position{
		Collateral:     mustQ(coll),
		Debt:           mustM(debt),
		LiquidationLTV: mustBP(lltv),
		DiscountCap:    mustBP(disc),
	}
}

func mustQ(u *big.Int) shared.Quantity  { q, _ := shared.NewQuantity(u); return q }
func mustM(m int64) shared.Money        { v, _ := shared.NewMoney(bi(m)); return v }
func mustBP(v int64) shared.BasisPoints { b, _ := shared.NewBasisPoints(v); return b }
func mustP(v int64) shared.Price        { p, _ := shared.NewPrice(bi(v)); return p }

func genInput(t *rapid.T) coverage.Input {
	n := rapid.IntRange(0, 5).Draw(t, "n")
	ps := make([]coverage.Position, n)
	for i := range ps {
		ps[i] = genPosition(t, "p")
	}
	avail := new(big.Int).Mul(bi(rapid.Int64Range(0, 2_000_000).Draw(t, "avail")), bi(1_000_000_000_000))
	return coverage.Input{
		Reference:      mustP(rapid.Int64Range(1_000_000, 500_000_000).Draw(t, "ref")),
		StressDropBP:   mustBP(rapid.Int64Range(1, 9999).Draw(t, "drop")),
		TargetBufferBP: mustBP(rapid.Int64Range(0, 400).Draw(t, "tb")),
		Available:      mustQ(avail),
		Positions:      ps,
	}
}

func TestFR_COV_03_PropertyNeverOverstated(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := genInput(t)
		r, err := coverage.Compute(in)
		if err != nil {
			t.Fatalf("Compute: %v", err)
		}
		if r.CoverageBP < 0 || r.CoverageBP > coverage.MaxBP {
			t.Fatalf("coverage %d outside [0, MaxBP]", r.CoverageBP)
		}
		if r.CoverageBP >= coverage.MaxBP {
			return
		}
		lhs := new(big.Int).Mul(bi(r.CoverageBP), r.StressSale.Units())
		rhs := new(big.Int).Mul(in.Available.Units(), e4)
		if lhs.Cmp(rhs) > 0 {
			t.Fatalf("overstated: %d x %s > %s x 10000", r.CoverageBP, r.StressSale, in.Available)
		}
		// and the floor is tight: one more bp would overstate
		lhs.Add(lhs, r.StressSale.Units())
		if lhs.Cmp(rhs) <= 0 {
			t.Fatalf("not the floor: %d could be one higher", r.CoverageBP)
		}
	})
}

func TestFR_COV_03_PropertyMatchesOracle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := genInput(t)
		r, err := coverage.Compute(in)
		if err != nil {
			t.Fatalf("Compute: %v", err)
		}
		sp := oracleStressPrice(in.Reference.Micros().Int64(), in.StressDropBP.Value())
		if sp.Sign() == 0 {
			t.Fatal("generator produced a zero stress price")
		}
		if r.StressPrice.Micros().Cmp(sp) != 0 {
			t.Fatalf("stress price %s want %s", r.StressPrice.Micros(), sp)
		}
		sum := new(big.Int)
		for _, p := range in.Positions {
			sum.Add(sum, oracleQty(p.Collateral.Units(), p.Debt.Micros(), p.LiquidationLTV.Value(),
				p.DiscountCap.Value(), in.TargetBufferBP.Value(), sp))
		}
		if r.StressSale.Units().Cmp(sum) != 0 {
			t.Fatalf("stress sale %s want %s", r.StressSale.Units(), sum)
		}
		want := int64(coverage.MaxBP)
		if sum.Sign() > 0 {
			c := floorDiv(new(big.Int).Mul(in.Available.Units(), e4), sum)
			if c.Cmp(bi(coverage.MaxBP)) < 0 {
				want = c.Int64()
			}
		}
		if r.CoverageBP != want {
			t.Fatalf("coverage %d want %d", r.CoverageBP, want)
		}
	})
}

func TestFR_COV_04_PropertyMoreCapacityNeverLowersCoverage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := genInput(t)
		lo, err := coverage.Compute(in)
		if err != nil {
			t.Fatal(err)
		}
		extra := new(big.Int).Mul(bi(rapid.Int64Range(0, 1_000_000).Draw(t, "extra")), bi(1_000_000_000_000))
		in.Available = mustQ(new(big.Int).Add(in.Available.Units(), extra))
		hi, err := coverage.Compute(in)
		if err != nil {
			t.Fatal(err)
		}
		if hi.CoverageBP < lo.CoverageBP {
			t.Fatalf("adding capacity lowered coverage: %d -> %d", lo.CoverageBP, hi.CoverageBP)
		}
	})
}

func TestFR_COV_04_PropertyDeeperDropNeverRaisesCoverage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := genInput(t)
		d1 := rapid.Int64Range(1, 9998).Draw(t, "d1")
		d2 := rapid.Int64Range(d1, 9999).Draw(t, "d2")
		in.StressDropBP = mustBP(d1)
		shallow, err := coverage.Compute(in)
		if err != nil {
			t.Fatal(err)
		}
		in.StressDropBP = mustBP(d2)
		deep, err := coverage.Compute(in)
		if err != nil {
			// a deeper drop may round the price to zero only at extreme refs; generator keeps ref >= 1e6
			t.Fatal(err)
		}
		if deep.CoverageBP > shallow.CoverageBP {
			t.Fatalf("deeper drop %d>%d raised coverage: %d -> %d", d1, d2, shallow.CoverageBP, deep.CoverageBP)
		}
	})
}

func TestFR_COV_04_PropertyRestoreLeavesLTVAtOrBelowTarget(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := genPosition(t, "p")
		tb := rapid.Int64Range(0, 400).Draw(t, "tb")
		sp := rapid.Int64Range(1_000_000, 500_000_000).Draw(t, "sp")
		q, err := coverage.StressQuantity(p, mustP(sp), mustBP(tb))
		if err != nil {
			t.Fatalf("StressQuantity: %v", err)
		}
		coll, debt := p.Collateral.Units(), p.Debt.Micros()
		lltv, d := p.LiquidationLTV.Value(), p.DiscountCap.Value()
		if q.Units().Cmp(coll) > 0 {
			t.Fatalf("quantity %s above collateral %s", q, p.Collateral)
		}
		want := oracleQty(coll, debt, lltv, d, tb, bi(sp))
		if q.Units().Cmp(want) != 0 {
			t.Fatalf("quantity %s want %s", q.Units(), want)
		}
		v := new(big.Int).Mul(coll, bi(sp))
		dd := new(big.Int).Mul(debt, e18)
		underwater := dd.Cmp(v) >= 0
		liquidatable := new(big.Int).Mul(dd, e4).Cmp(new(big.Int).Mul(bi(lltv), v)) > 0
		switch {
		case !liquidatable:
			if !q.IsZero() {
				t.Fatalf("non-liquidatable position sold %s", q)
			}
		case underwater:
			if q.Units().Cmp(coll) != 0 {
				t.Fatalf("underwater position sold %s, want full collateral", q)
			}
		default:
			// LTV <= target after the sale, unless the debt cap or the collateral cap bound it
			// (then the debt is fully repaid or nothing remains).
			if !restored(coll, debt, q.Units(), lltv, d, tb, bi(sp)) {
				proceeds := new(big.Int).Mul(q.Units(), bi(sp))
				proceeds.Mul(proceeds, bi(10_000-d))
				cap := new(big.Int).Mul(debt, e18)
				cap.Mul(cap, e4)
				if proceeds.Cmp(cap) < 0 && q.Units().Cmp(coll) < 0 {
					t.Fatalf("post-sale LTV above target without a cap binding (q=%s)", q)
				}
			}
		}
	})
}

func TestFR_COV_04_PropertyUnderwaterCountsFullCollateral(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		collUnits := rapid.Int64Range(1, 1_000_000).Draw(t, "c")
		coll := new(big.Int).Mul(bi(collUnits), bi(1_000_000_000_000))
		sp := rapid.Int64Range(1_000_000, 500_000_000).Draw(t, "sp")
		// debt >= value: ceil(coll x sp / 1e18)
		minDebt := ceilDiv(new(big.Int).Mul(coll, bi(sp)), e18)
		extra := rapid.Int64Range(0, 1_000_000_000).Draw(t, "extra")
		debt := new(big.Int).Add(minDebt, bi(extra))
		p := coverage.Position{Collateral: mustQ(coll), Debt: func() shared.Money { m, _ := shared.NewMoney(debt); return m }(),
			LiquidationLTV: mustBP(8000), DiscountCap: mustBP(500)}
		q, err := coverage.StressQuantity(p, mustP(sp), mustBP(500))
		if err != nil {
			t.Fatal(err)
		}
		if q.Units().Cmp(coll) != 0 {
			t.Fatalf("underwater: %s want %s", q.Units(), coll)
		}
	})
}
