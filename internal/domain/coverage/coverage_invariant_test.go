package coverage_test

// Invariant-author property tests (FR-COV-03, FR-COV-04, SRS 9.3). Written
// independently of the test author and of the implementation: every check uses
// exact big.Int arithmetic from the SRS formulas only, and this file shares no
// helper with coverage_test.go.

import (
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var (
	invE4  = big.NewInt(10_000)
	invE18 = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
)

func invI(v int64) *big.Int { return big.NewInt(v) }

func invQ(t *rapid.T, u *big.Int) shared.Quantity {
	q, err := shared.NewQuantity(u)
	if err != nil {
		t.Fatalf("NewQuantity: %v", err)
	}
	return q
}

func invM(t *rapid.T, m *big.Int) shared.Money {
	v, err := shared.NewMoney(m)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	return v
}

func invBP(t *rapid.T, v int64) shared.BasisPoints {
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatalf("NewBasisPoints: %v", err)
	}
	return b
}

func invP(t *rapid.T, v int64) shared.Price {
	p, err := shared.NewPrice(invI(v))
	if err != nil {
		t.Fatalf("NewPrice: %v", err)
	}
	return p
}

// invValue is collateral value at price in debt scale x 1e18: coll x price.
func invValue(coll *big.Int, price *big.Int) *big.Int { return new(big.Int).Mul(coll, price) }

// invDebt18 is debt scaled to the same x 1e18 scale.
func invDebt18(debt *big.Int) *big.Int { return new(big.Int).Mul(debt, invE18) }

// invUnderwater: LTV >= 1 at price (debt >= value), for a position with collateral.
func invUnderwater(coll, debt, price *big.Int) bool {
	return invDebt18(debt).Cmp(invValue(coll, price)) >= 0
}

// invLiquidatable: LTV > lltv/1e4 strictly.
func invLiquidatable(coll, debt, price *big.Int, lltv int64) bool {
	lhs := new(big.Int).Mul(invDebt18(debt), invE4)
	rhs := new(big.Int).Mul(invI(lltv), invValue(coll, price))
	return lhs.Cmp(rhs) > 0
}

// invPositionParams draws collateral, debt, thresholds around a known price so a
// good share of positions sit near or beyond the liquidation threshold.
type invPos struct {
	coll, debt *big.Int
	lltv, disc int64
}

func drawInvPos(t *rapid.T, label string, price *big.Int) invPos {
	collUnits := rapid.Int64Range(1, 5_000_000).Draw(t, label+"collUnits")
	coll := new(big.Int).Mul(invI(collUnits), invI(1_000_000_000_000)) // x 1e12 raw units
	lltv := rapid.Int64Range(5000, 9400).Draw(t, label+"lltv")
	disc := rapid.Int64Range(0, 500).Draw(t, label+"disc")
	// debt as a ratio of the collateral value at `price`, 0 .. 130% in bp.
	ratioBP := rapid.Int64Range(0, 13_000).Draw(t, label+"ratioBP")
	val := invValue(coll, price) // x 1e18
	debt := new(big.Int).Mul(val, invI(ratioBP))
	debt.Quo(debt, new(big.Int).Mul(invE4, invE18))
	return invPos{coll: coll, debt: debt, lltv: lltv, disc: disc}
}

func (p invPos) toPosition(t *rapid.T) coverage.Position {
	return coverage.Position{
		Collateral:     invQ(t, p.coll),
		Debt:           invM(t, p.debt),
		LiquidationLTV: invBP(t, p.lltv),
		DiscountCap:    invBP(t, p.disc),
	}
}

// invScenario is a full Compute input drawn against the exact stress price.
type invScenario struct {
	ref, drop, tb int64
	avail         *big.Int
	poss          []invPos
}

func invStressPrice(ref, drop int64) *big.Int {
	n := new(big.Int).Mul(invI(ref), invI(10_000-drop))
	return n.Quo(n, invE4)
}

func drawInvScenario(t *rapid.T) invScenario {
	ref := rapid.Int64Range(1_000_000, 800_000_000).Draw(t, "ref")
	drop := rapid.Int64Range(1, 9_999).Draw(t, "drop")
	tb := rapid.Int64Range(0, 400).Draw(t, "tb")
	sp := invStressPrice(ref, drop)
	if sp.Sign() == 0 {
		t.Skip()
	}
	n := rapid.IntRange(0, 6).Draw(t, "n")
	poss := make([]invPos, n)
	for i := range poss {
		// Anchor on the stress price so positions land around their threshold at
		// the stressed (not the reference) price.
		poss[i] = drawInvPos(t, "p", sp)
	}
	avail := new(big.Int).Mul(invI(rapid.Int64Range(0, 10_000_000).Draw(t, "avail")), invI(1_000_000_000_000))
	return invScenario{ref: ref, drop: drop, tb: tb, avail: avail, poss: poss}
}

func (s invScenario) input(t *rapid.T) coverage.Input {
	ps := make([]coverage.Position, len(s.poss))
	for i, p := range s.poss {
		ps[i] = p.toPosition(t)
	}
	return coverage.Input{
		Reference:      invP(t, s.ref),
		StressDropBP:   invBP(t, s.drop),
		TargetBufferBP: invBP(t, s.tb),
		Available:      invQ(t, s.avail),
		Positions:      ps,
	}
}

func invCompute(t *rapid.T, in coverage.Input) coverage.Result {
	r, err := coverage.Compute(in)
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	return r
}

// ---- FR-COV-03: never overstated under rounding ----

func TestFR_COV_03_PropertyInvariantNeverOverstated(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := drawInvScenario(t)
		in := s.input(t)
		r := invCompute(t, in)

		if r.CoverageBP < 0 || r.CoverageBP > coverage.MaxBP {
			t.Fatalf("coverage %d outside [0, MaxBP]", r.CoverageBP)
		}
		sale := r.StressSale.Units()
		cap10k := new(big.Int).Mul(s.avail, invE4)

		// The headline invariant, below the ceiling.
		if r.CoverageBP < coverage.MaxBP {
			lhs := new(big.Int).Mul(invI(r.CoverageBP), sale)
			if lhs.Cmp(cap10k) > 0 {
				t.Fatalf("overstated: %d x %s > %s x 10000", r.CoverageBP, r.StressSale, in.Available)
			}
		}
		// Zero need reads exactly at the ceiling.
		if sale.Sign() == 0 && r.CoverageBP != coverage.MaxBP {
			t.Fatalf("zero stress sale must read MaxBP, got %d", r.CoverageBP)
		}
		// Whenever the exact ratio reaches the ceiling, the value is the ceiling.
		if sale.Sign() > 0 {
			ceil := new(big.Int).Mul(invI(coverage.MaxBP), sale)
			if cap10k.Cmp(ceil) >= 0 && r.CoverageBP != coverage.MaxBP {
				t.Fatalf("exact ratio >= MaxBP but coverage %d", r.CoverageBP)
			}
		}
		// Echoed capacity is the input capacity, never rounded up.
		if r.Available.Units().Cmp(s.avail) > 0 {
			t.Fatalf("result Available %s exceeds input %s", r.Available, in.Available)
		}
	})
}

func TestFR_COV_03_PropertyInvariantStressPriceNeverRoundsUp(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := drawInvScenario(t)
		r := invCompute(t, s.input(t))
		sp := r.StressPrice.Micros()
		// sp <= exact ref x (1e4 - drop) / 1e4, cross-multiplied.
		exactNum := new(big.Int).Mul(invI(s.ref), invI(10_000-s.drop))
		if new(big.Int).Mul(sp, invE4).Cmp(exactNum) > 0 {
			t.Fatalf("stress price %s rounded up (ref %d drop %d)", sp, s.ref, s.drop)
		}
		// and it is the floor, not lower: sp+1 exceeds the exact value.
		next := new(big.Int).Add(sp, invI(1))
		if new(big.Int).Mul(next, invE4).Cmp(exactNum) <= 0 {
			t.Fatalf("stress price %s is below the floor (ref %d drop %d)", sp, s.ref, s.drop)
		}
	})
}

func TestFR_COV_03_PropertyInvariantStressSaleIsSumOfPositions(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := drawInvScenario(t)
		in := s.input(t)
		r := invCompute(t, in)
		sum := new(big.Int)
		for _, p := range in.Positions {
			q, err := coverage.StressQuantity(p, r.StressPrice, in.TargetBufferBP)
			if err != nil {
				t.Fatalf("StressQuantity: %v", err)
			}
			sum.Add(sum, q.Units())
		}
		if sum.Cmp(r.StressSale.Units()) != 0 {
			t.Fatalf("StressSale %s != sum of per-position quantities %s", r.StressSale.Units(), sum)
		}
	})
}

// ---- FR-COV-04: monotonicity ----

func TestFR_COV_04_PropertyInvariantMoreCapacityNeverLowersCoverage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := drawInvScenario(t)
		lo := invCompute(t, s.input(t))
		extra := new(big.Int).Mul(invI(rapid.Int64Range(0, 10_000_000).Draw(t, "extra")), invI(1_000_000_000_000))
		more := s
		more.avail = new(big.Int).Add(s.avail, extra)
		hi := invCompute(t, more.input(t))
		if hi.CoverageBP < lo.CoverageBP {
			t.Fatalf("capacity %s -> %s lowered coverage %d -> %d", s.avail, more.avail, lo.CoverageBP, hi.CoverageBP)
		}
		if hi.StressSale.Units().Cmp(lo.StressSale.Units()) != 0 {
			t.Fatalf("capacity changed the stress sale: %s vs %s", lo.StressSale, hi.StressSale)
		}
	})
}

func TestFR_COV_04_PropertyInvariantDeeperDropNeverRaisesCoverage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := drawInvScenario(t)
		shallow := invCompute(t, s.input(t))
		deeperDrop := rapid.Int64Range(s.drop, 9_999).Draw(t, "deeperDrop")
		deep := s
		deep.drop = deeperDrop
		if invStressPrice(deep.ref, deep.drop).Sign() == 0 {
			t.Skip()
		}
		d := invCompute(t, deep.input(t))
		if d.CoverageBP > shallow.CoverageBP {
			t.Fatalf("drop %d -> %d raised coverage %d -> %d", s.drop, deeperDrop, shallow.CoverageBP, d.CoverageBP)
		}
		if d.StressSale.Units().Cmp(shallow.StressSale.Units()) < 0 {
			t.Fatalf("drop %d -> %d lowered the stress sale %s -> %s", s.drop, deeperDrop, shallow.StressSale, d.StressSale)
		}
	})
}

// ---- FR-COV-04: restore-to-target and underwater ----

func TestFR_COV_04_PropertyInvariantRestoreToTarget(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		price := rapid.Int64Range(1_000_000, 800_000_000).Draw(t, "price")
		p := drawInvPos(t, "p", invI(price))
		tb := rapid.Int64Range(0, 400).Draw(t, "tb")
		q, err := coverage.StressQuantity(p.toPosition(t), invP(t, price), invBP(t, tb))
		if err != nil {
			t.Fatalf("StressQuantity: %v", err)
		}
		u := q.Units()
		pr := invI(price)

		if u.Cmp(p.coll) > 0 {
			t.Fatalf("quantity %s exceeds collateral %s", u, p.coll)
		}
		if !invLiquidatable(p.coll, p.debt, pr, p.lltv) {
			if u.Sign() != 0 {
				t.Fatalf("not liquidatable (strict LTV > LLTV) but sells %s", u)
			}
			return
		}
		if invUnderwater(p.coll, p.debt, pr) {
			if u.Cmp(p.coll) != 0 {
				t.Fatalf("underwater must sell full collateral, sold %s of %s", u, p.coll)
			}
			return
		}
		// Liquidatable, not underwater: a real restore. Quantity must be positive.
		if u.Sign() <= 0 {
			t.Fatalf("liquidatable position sells nothing (lltv %d)", p.lltv)
		}
		// A full sale because of the collateral cap leaves nothing to test.
		if u.Cmp(p.coll) == 0 {
			return
		}
		// Exact post-sale position. Proceeds = q x price x (1e4 - disc) / 1e4,
		// capped at the debt (D-28). Compare in scale x 1e18 x 1e4:
		//   remDebt/remValue <= T/1e4  with T = lltv - tb.
		proceeds := new(big.Int).Mul(u, pr)
		proceeds.Mul(proceeds, invI(10_000-p.disc)) // x 1e18 x 1e4
		remDebt := new(big.Int).Mul(invDebt18(p.debt), invE4)
		remDebt.Sub(remDebt, proceeds)
		if remDebt.Sign() < 0 {
			remDebt.SetInt64(0)
		}
		remValue := invValue(new(big.Int).Sub(p.coll, u), pr)
		remValue.Mul(remValue, invE4)
		target := p.lltv - tb
		lhs := new(big.Int).Mul(remDebt, invE4)
		rhs := new(big.Int).Mul(invI(target), remValue)
		if lhs.Cmp(rhs) > 0 {
			t.Fatalf("post-sale LTV above target %d bp: coll %s debt %s lltv %d disc %d tb %d price %d sold %s",
				target, p.coll, p.debt, p.lltv, p.disc, tb, price, u)
		}
	})
}

func TestFR_COV_04_PropertyInvariantUnderwaterCountsFullCollateral(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		price := rapid.Int64Range(1_000_000, 800_000_000).Draw(t, "price")
		pr := invI(price)
		collUnits := rapid.Int64Range(1, 5_000_000).Draw(t, "collUnits")
		coll := new(big.Int).Mul(invI(collUnits), invI(1_000_000_000_000))
		// debt >= ceil(coll x price / 1e18): LTV >= 1.
		floor := invValue(coll, pr)
		debt := new(big.Int).Add(floor, new(big.Int).Sub(invE18, invI(1)))
		debt.Quo(debt, invE18)
		debt.Add(debt, invI(rapid.Int64Range(0, 1_000_000_000).Draw(t, "extraDebt")))
		if !invUnderwater(coll, debt, pr) {
			t.Fatalf("generator bug: not underwater")
		}
		lltv := rapid.Int64Range(5000, 9400).Draw(t, "lltv")
		disc := rapid.Int64Range(0, 500).Draw(t, "disc")
		tb := rapid.Int64Range(0, 400).Draw(t, "tb")
		pos := invPos{coll: coll, debt: debt, lltv: lltv, disc: disc}

		q, err := coverage.StressQuantity(pos.toPosition(t), invP(t, price), invBP(t, tb))
		if err != nil {
			t.Fatalf("StressQuantity: %v", err)
		}
		if q.Units().Cmp(coll) != 0 {
			t.Fatalf("underwater position sold %s, want full collateral %s", q.Units(), coll)
		}
	})
}

func TestFR_COV_04_PropertyInvariantComputeCountsUnderwaterAtStressPrice(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ref := rapid.Int64Range(1_000_000, 800_000_000).Draw(t, "ref")
		drop := rapid.Int64Range(1, 9_999).Draw(t, "drop")
		sp := invStressPrice(ref, drop)
		if sp.Sign() == 0 {
			t.Skip()
		}
		collUnits := rapid.Int64Range(1, 5_000_000).Draw(t, "collUnits")
		coll := new(big.Int).Mul(invI(collUnits), invI(1_000_000_000_000))
		// Healthy at the reference price (LTV <= 50%), underwater at the stress
		// price only when the drop is deep enough: choose debt from the stress value.
		debt := new(big.Int).Add(invValue(coll, sp), new(big.Int).Sub(invE18, invI(1)))
		debt.Quo(debt, invE18) // ceil(value at stress price): LTV >= 1 there
		in := coverage.Input{
			Reference:      invP(t, ref),
			StressDropBP:   invBP(t, drop),
			TargetBufferBP: invBP(t, rapid.Int64Range(0, 400).Draw(t, "tb")),
			Available:      invQ(t, new(big.Int).Mul(invI(rapid.Int64Range(0, 1_000_000).Draw(t, "avail")), invI(1_000_000_000_000))),
			Positions: []coverage.Position{{
				Collateral:     invQ(t, coll),
				Debt:           invM(t, debt),
				LiquidationLTV: invBP(t, rapid.Int64Range(5000, 9400).Draw(t, "lltv")),
				DiscountCap:    invBP(t, rapid.Int64Range(0, 500).Draw(t, "disc")),
			}},
		}
		r := invCompute(t, in)
		if r.StressSale.Units().Cmp(coll) != 0 {
			t.Fatalf("underwater at stress price: stress sale %s, want full collateral %s", r.StressSale.Units(), coll)
		}
	})
}
