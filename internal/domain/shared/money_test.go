package shared_test

import (
	"errors"
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestValueObjects_Money_Constructor(t *testing.T) {
	for _, n := range []*big.Int{bi(0), bi(1), bi(-1), pow10(70), new(big.Int).Neg(pow10(70))} {
		m, err := shared.NewMoney(n)
		if err != nil || !m.IsValid() || m.Micros().Cmp(n) != 0 || m.Sign() != n.Sign() {
			t.Errorf("NewMoney(%v): err=%v micros=%v", n, err, m.Micros())
		}
	}
	m, err := shared.NewMoney(nil)
	if !errors.Is(err, shared.ErrInvalidValue) || m.IsValid() {
		t.Fatalf("NewMoney(nil): err = %v", err)
	}
}

func TestValueObjects_Money_ZeroValueInvalid(t *testing.T) {
	var m shared.Money
	if m.IsValid() {
		t.Fatal("zero-value Money must be invalid (distinct from constructed zero)")
	}
	ok := mustMoney(t, 5)
	if _, err := m.Add(ok); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("Add err = %v", err)
	}
	if _, err := ok.Sub(m); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("Sub err = %v", err)
	}
	if _, err := m.Neg(); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("Neg err = %v", err)
	}
	if _, err := m.ScaleBP(mustBP(t, 1), shared.RoundUp); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("ScaleBP err = %v", err)
	}
	if _, err := shared.QuantityForMoney(m, mustPrice(t, 1), shared.RoundUp); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("QuantityForMoney err = %v", err)
	}
}

func TestValueObjects_Money_ParseAndString(t *testing.T) {
	ok := []struct {
		in     string
		micros int64
		out    string
	}{
		{"0", 0, "0.000000"},
		{"1.5", 1_500_000, "1.500000"},
		{"-1.5", -1_500_000, "-1.500000"},
		{"-0.000001", -1, "-0.000001"},
		{"1000000", 1_000_000_000_000, "1000000.000000"},
	}
	for _, c := range ok {
		m, err := shared.ParseMoney(c.in)
		if err != nil {
			t.Fatalf("ParseMoney(%q): %v", c.in, err)
		}
		if m.Micros().Cmp(bi(c.micros)) != 0 || m.String() != c.out {
			t.Errorf("%q => %v / %q", c.in, m.Micros(), m.String())
		}
	}
	for _, s := range []string{"", "x", "1.0000001", "--1", "1e3", " 1", "-"} {
		if _, err := shared.ParseMoney(s); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("ParseMoney(%q) err = %v, want ErrInvalidValue", s, err)
		}
	}
}

func TestD12_MoneyFromDecimal_Table(t *testing.T) {
	cases := []struct {
		name     string
		units    int64
		decimals uint32
		mode     shared.RoundingMode
		want     int64
	}{
		{"8dp positive down", 123_456_789, 8, shared.RoundDown, 1_234_567},
		{"8dp positive up", 123_456_789, 8, shared.RoundUp, 1_234_568},
		{"8dp negative down is floor", -123_456_789, 8, shared.RoundDown, -1_234_568},
		{"8dp negative up is ceiling", -123_456_789, 8, shared.RoundUp, -1_234_567},
		{"8dp negative exact", -150_000_000, 8, shared.RoundDown, -1_500_000},
		{"zero", 0, 8, shared.RoundUp, 0},
		{"6dp identity", -42, 6, shared.RoundDown, -42},
		{"2dp scale up", -5, 2, shared.RoundUp, -50_000},
		{"tiny negative down", -1, 8, shared.RoundDown, -1},
		{"tiny negative up", -1, 8, shared.RoundUp, 0},
		{"tiny positive down", 1, 8, shared.RoundDown, 0},
		{"tiny positive up", 1, 8, shared.RoundUp, 1},
	}
	for _, c := range cases {
		m, err := shared.MoneyFromDecimal(bi(c.units), c.decimals, c.mode)
		if err != nil || m.Micros().Cmp(bi(c.want)) != 0 {
			t.Errorf("%s: got %v err %v, want %d", c.name, m.Micros(), err, c.want)
		}
	}
	if _, err := shared.MoneyFromDecimal(nil, 8, shared.RoundDown); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("nil: err = %v", err)
	}
}

func TestD12_Property_MoneyFromDecimal(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		units := genSignedBig("units").Draw(t, "units")
		dec := rapid.Uint32Range(0, 40).Draw(t, "dec")
		mode := genMode().Draw(t, "mode")
		num := new(big.Int).Mul(units, pow10(6))
		den := pow10(uint(dec))
		m, err := shared.MoneyFromDecimal(units, dec, mode)
		if err != nil {
			t.Fatalf("err %v", err)
		}
		assertRounded(t, num, den, m.Micros(), mode)
	})
}

func TestValueObjects_Money_Arithmetic(t *testing.T) {
	a, b := mustMoney(t, 10), mustMoney(t, -4)
	if s, err := a.Add(b); err != nil || s.Micros().Cmp(bi(6)) != 0 {
		t.Errorf("Add: %v %v", s.Micros(), err)
	}
	if s, err := a.Sub(b); err != nil || s.Micros().Cmp(bi(14)) != 0 {
		t.Errorf("Sub: %v %v", s.Micros(), err)
	}
	if s, err := b.Sub(a); err != nil || s.Micros().Cmp(bi(-14)) != 0 {
		t.Errorf("signed Sub must not fail: %v %v", s.Micros(), err)
	}
	if n, err := b.Neg(); err != nil || n.Micros().Cmp(bi(4)) != 0 {
		t.Errorf("Neg: %v %v", n.Micros(), err)
	}
	if z, err := a.Sub(a); err != nil || z.Sign() != 0 || !z.IsValid() {
		t.Errorf("a-a: %v", err)
	}
}

func TestNFR_03_Property_MoneyArithmetic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a, b := genMoney().Draw(t, "a"), genMoney().Draw(t, "b")
		ab, err := a.Add(b)
		if err != nil {
			t.Fatalf("Add must never overflow: %v", err)
		}
		ba, _ := b.Add(a)
		if !ab.Equal(ba) {
			t.Fatal("not commutative")
		}
		if ab.Micros().Cmp(new(big.Int).Add(a.Micros(), b.Micros())) != 0 {
			t.Fatal("Add wrong")
		}
		back, err := ab.Sub(b)
		if err != nil || !back.Equal(a) {
			t.Fatal("(a+b)-b != a")
		}
		na, _ := a.Neg()
		nna, _ := na.Neg()
		if !nna.Equal(a) {
			t.Fatal("double negation")
		}
		if sum, _ := a.Add(na); sum.Sign() != 0 {
			t.Fatal("a + -a != 0")
		}
	})
}

func TestD13_Money_ScaleBP_Table(t *testing.T) {
	cases := []struct {
		micros int64
		bp     int64
		mode   shared.RoundingMode
		want   int64
	}{
		{10_000, 5_000, shared.RoundDown, 5_000},
		{1, 5_000, shared.RoundDown, 0},
		{1, 5_000, shared.RoundUp, 1},
		{-1, 5_000, shared.RoundDown, -1}, // floor
		{-1, 5_000, shared.RoundUp, 0},    // ceiling
		{-3, 3_333, shared.RoundDown, -1},
		{-3, 3_333, shared.RoundUp, 0},
		{-10_000, 2_500, shared.RoundUp, -2_500},
		{7, 0, shared.RoundUp, 0},
		{7, 10_000, shared.RoundDown, 7},
	}
	for _, c := range cases {
		got, err := mustMoney(t, c.micros).ScaleBP(mustBP(t, c.bp), c.mode)
		if err != nil || got.Micros().Cmp(bi(c.want)) != 0 {
			t.Errorf("%d x %dbp %s = %v (err %v), want %d", c.micros, c.bp, c.mode, got.Micros(), err, c.want)
		}
	}
}

func TestD13_Property_Money_ScaleBP(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		m := genMoney().Draw(t, "m")
		bp := genBPValue().Draw(t, "bp")
		mode := genMode().Draw(t, "mode")
		got, err := m.ScaleBP(mustBP(t, bp), mode)
		if err != nil {
			t.Fatalf("err %v", err)
		}
		assertRounded(t, new(big.Int).Mul(m.Micros(), bi(bp)), bi(10_000), got.Micros(), mode)
	})
}

func TestValueObjects_Money_Immutability(t *testing.T) {
	in := bi(100)
	m := mustMoney(t, 100)
	m2, _ := shared.NewMoney(in)
	in.SetInt64(1)
	if m2.Micros().Cmp(bi(100)) != 0 {
		t.Fatal("constructor aliases input")
	}
	m.Micros().SetInt64(1)
	if m.Micros().Cmp(bi(100)) != 0 {
		t.Fatal("Micros() leaks internal state")
	}
	b := mustMoney(t, 1)
	sum, _ := m.Add(b)
	sum.Micros().SetInt64(0)
	neg, _ := m.Neg()
	neg.Micros().SetInt64(0)
	if m.Micros().Cmp(bi(100)) != 0 || b.Micros().Cmp(bi(1)) != 0 {
		t.Fatal("results alias operands")
	}
}

func TestValueObjects_Money_Equality(t *testing.T) {
	a, b, c := mustMoney(t, -5), mustMoney(t, -5), mustMoney(t, 5)
	if !a.Equal(b) || a.Equal(c) || a.Cmp(c) >= 0 || c.Cmp(a) <= 0 || a.Cmp(b) != 0 {
		t.Fatal("equality/ordering broken")
	}
	z1, z2 := mustMoney(t, 0), mustMoney(t, 0)
	if !z1.Equal(z2) {
		t.Fatal("zero == zero")
	}
}

// ---- Notional and QuantityForMoney (cross-scale lossy ops) ----

func TestD13_Notional_Table(t *testing.T) {
	oneToken := pow10(18)
	cases := []struct {
		name  string
		qty   *big.Int
		price int64
		mode  shared.RoundingMode
		want  int64
	}{
		{"1 token @ $2", oneToken, 2_000_000, shared.RoundDown, 2_000_000},
		{"1 token @ $2 up", oneToken, 2_000_000, shared.RoundUp, 2_000_000},
		{"0.5 token @ $1.000001 down", new(big.Int).Div(oneToken, bi(2)), 1_000_001, shared.RoundDown, 500_000},
		{"0.5 token @ $1.000001 up", new(big.Int).Div(oneToken, bi(2)), 1_000_001, shared.RoundUp, 500_001},
		{"1 unit @ $1 down", bi(1), 1_000_000, shared.RoundDown, 0},
		{"1 unit @ $1 up", bi(1), 1_000_000, shared.RoundUp, 1},
		{"zero qty", bi(0), 1_000_000, shared.RoundUp, 0},
		{"exact 10 tokens @ $123.456789", new(big.Int).Mul(bi(10), oneToken), 123_456_789, shared.RoundUp, 1_234_567_890},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, err := shared.Notional(mustQty(t, c.qty), mustPrice(t, c.price), c.mode)
			if err != nil || m.Micros().Cmp(bi(c.want)) != 0 {
				t.Fatalf("got %v err %v, want %d", m.Micros(), err, c.want)
			}
		})
	}
}

func TestD13_Property_Notional(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		q, p := genQty().Draw(t, "q"), genPrice().Draw(t, "p")
		mode := genMode().Draw(t, "mode")
		m, err := shared.Notional(q, p, mode)
		if err != nil {
			t.Fatalf("err %v", err)
		}
		assertRounded(t, new(big.Int).Mul(q.Units(), p.Micros()), pow10(18), m.Micros(), mode)
		if m.Sign() < 0 {
			t.Fatal("notional of non-negative qty must be >= 0")
		}
	})
}

func TestD13_Property_Notional_UpDownDifferByAtMostOne(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		q, p := genQty().Draw(t, "q"), genPrice().Draw(t, "p")
		d, _ := shared.Notional(q, p, shared.RoundDown)
		u, _ := shared.Notional(q, p, shared.RoundUp)
		diff := new(big.Int).Sub(u.Micros(), d.Micros())
		exact := new(big.Int).Mod(new(big.Int).Mul(q.Units(), p.Micros()), pow10(18)).Sign() == 0
		if exact && diff.Sign() != 0 {
			t.Fatal("exact product must round identically")
		}
		if !exact && diff.Cmp(bi(1)) != 0 {
			t.Fatalf("inexact product: up-down = %v, want 1", diff)
		}
	})
}

func TestD13_QuantityForMoney_Table(t *testing.T) {
	cases := []struct {
		name   string
		micros int64
		price  int64
		mode   shared.RoundingMode
		want   *big.Int
	}{
		{"$2 @ $2", 2_000_000, 2_000_000, shared.RoundDown, pow10(18)},
		{"$1 @ $3 down", 1_000_000, 3_000_000, shared.RoundDown, bs(t, "333333333333333333")},
		{"$1 @ $3 up", 1_000_000, 3_000_000, shared.RoundUp, bs(t, "333333333333333334")},
		{"$0", 0, 3_000_000, shared.RoundUp, bi(0)},
		{"negative money invalid", -1, 3_000_000, shared.RoundDown, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, err := shared.QuantityForMoney(mustMoney(t, c.micros), mustPrice(t, c.price), c.mode)
			if c.want == nil {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				return
			}
			if err != nil || q.Units().Cmp(c.want) != 0 {
				t.Fatalf("got %v err %v want %v", q.Units(), err, c.want)
			}
		})
	}
}

func TestD13_Property_QuantityForMoney(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		micros := genBig("m").Draw(t, "m")
		m, _ := shared.NewMoney(micros)
		p := genPrice().Draw(t, "p")
		mode := genMode().Draw(t, "mode")
		q, err := shared.QuantityForMoney(m, p, mode)
		if err != nil {
			t.Fatalf("err %v", err)
		}
		assertRounded(t, new(big.Int).Mul(micros, pow10(18)), p.Micros(), q.Units(), mode)
	})
}

// Conservative-direction invariant: rounding the notional down never exceeds the true value,
// so converting back with RoundDown never yields more quantity than we started with.
func TestD13_Property_RoundTripNeverCreatesValue(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		q, p := genQty().Draw(t, "q"), genPrice().Draw(t, "p")
		m, _ := shared.Notional(q, p, shared.RoundDown)
		back, err := shared.QuantityForMoney(m, p, shared.RoundDown)
		if err != nil {
			t.Fatal(err)
		}
		if back.Cmp(q) > 0 {
			t.Fatalf("round trip created quantity: %v > %v", back.Units(), q.Units())
		}
	})
}
