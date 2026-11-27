package shared_test

import (
	"errors"
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestValueObjects_Quantity_Constructor(t *testing.T) {
	cases := []struct {
		name    string
		in      *big.Int
		wantErr bool
	}{
		{"nil", nil, true},
		{"negative", bi(-1), true},
		{"zero allowed", bi(0), false},
		{"one wei-unit", bi(1), false},
		{"one token", pow10(18), false},
		{"10^70", pow10(70), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, err := shared.NewQuantity(c.in)
			if c.wantErr {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				if q.IsValid() {
					t.Fatal("Quantity must be invalid on error")
				}
				return
			}
			if err != nil || !q.IsValid() || q.Units().Cmp(c.in) != 0 {
				t.Fatalf("err=%v valid=%v units=%v", err, q.IsValid(), q.Units())
			}
			if q.IsZero() != (c.in.Sign() == 0) {
				t.Fatalf("IsZero = %v for %v", q.IsZero(), c.in)
			}
		})
	}
}

func TestValueObjects_Quantity_ZeroValueInvalid(t *testing.T) {
	var q shared.Quantity
	if q.IsValid() {
		t.Fatal("zero-value Quantity must be invalid (distinct from a constructed zero quantity)")
	}
	ok := mustQty(t, bi(5))
	if _, err := q.Add(ok); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero-value.Add err = %v", err)
	}
	if _, err := ok.Add(q); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("Add(zero-value) err = %v", err)
	}
	if _, err := ok.Sub(q); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("Sub(zero-value) err = %v", err)
	}
	if _, err := q.ScaleBP(mustBP(t, 1), shared.RoundDown); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero-value.ScaleBP err = %v", err)
	}
	if _, err := shared.Notional(q, mustPrice(t, 1), shared.RoundDown); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("Notional(zero-value) err = %v", err)
	}
}

func TestValueObjects_Quantity_ParseAndString(t *testing.T) {
	ok := []struct {
		in    string
		units *big.Int
		out   string
	}{
		{"0", bi(0), "0.000000000000000000"},
		{"1", pow10(18), "1.000000000000000000"},
		{"1.5", new(big.Int).Mul(bi(15), pow10(17)), "1.500000000000000000"},
		{"0.000000000000000001", bi(1), "0.000000000000000001"},
	}
	for _, c := range ok {
		q, err := shared.ParseQuantity(c.in)
		if err != nil {
			t.Fatalf("ParseQuantity(%q): %v", c.in, err)
		}
		if q.Units().Cmp(c.units) != 0 || q.String() != c.out {
			t.Errorf("%q => units %v string %q", c.in, q.Units(), q.String())
		}
	}
	for _, s := range []string{"", "-1", "-0.1", "x", "0.0000000000000000001", "1e18", " 1", "1."} {
		if _, err := shared.ParseQuantity(s); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("ParseQuantity(%q) err = %v, want ErrInvalidValue", s, err)
		}
	}
}

func TestD12_QuantityFromDecimal_Table(t *testing.T) {
	cases := []struct {
		name     string
		units    *big.Int
		decimals uint32
		mode     shared.RoundingMode
		want     *big.Int // nil => error
	}{
		{"18dp identity", bi(12345), 18, shared.RoundDown, bi(12345)},
		{"18dp identity up", bi(12345), 18, shared.RoundUp, bi(12345)},
		{"8dp scales up exactly", bi(1), 8, shared.RoundDown, pow10(10)},
		{"8dp scales up exactly (up)", bi(1), 8, shared.RoundUp, pow10(10)},
		{"6dp exact", bi(5), 6, shared.RoundUp, new(big.Int).Mul(bi(5), pow10(12))},
		{"0dp", bi(2), 0, shared.RoundDown, new(big.Int).Mul(bi(2), pow10(18))},
		{"20dp inexact down", bi(199), 20, shared.RoundDown, bi(1)},
		{"20dp inexact up", bi(199), 20, shared.RoundUp, bi(2)},
		{"20dp exact", bi(300), 20, shared.RoundUp, bi(3)},
		{"20dp tiny down is zero (valid)", bi(1), 20, shared.RoundDown, bi(0)},
		{"20dp tiny up is one", bi(1), 20, shared.RoundUp, bi(1)},
		{"zero", bi(0), 20, shared.RoundUp, bi(0)},
		{"negative", bi(-1), 18, shared.RoundDown, nil},
		{"nil", nil, 18, shared.RoundDown, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, err := shared.QuantityFromDecimal(c.units, c.decimals, c.mode)
			if c.want == nil {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				return
			}
			if err != nil || q.Units().Cmp(c.want) != 0 {
				t.Fatalf("units = %v err = %v, want %v", q.Units(), err, c.want)
			}
		})
	}
}

func TestD12_Property_QuantityFromDecimal(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		units := genBig("units").Draw(t, "units")
		dec := rapid.Uint32Range(0, 40).Draw(t, "dec")
		mode := genMode().Draw(t, "mode")
		num := new(big.Int).Mul(units, pow10(18))
		den := pow10(uint(dec))
		q, err := shared.QuantityFromDecimal(units, dec, mode)
		if err != nil {
			t.Fatalf("unexpected err %v", err)
		}
		assertRounded(t, num, den, q.Units(), mode)
	})
}

func TestValueObjects_Quantity_AddSub(t *testing.T) {
	a, b := mustQty(t, bi(10)), mustQty(t, bi(4))
	sum, err := a.Add(b)
	if err != nil || sum.Units().Cmp(bi(14)) != 0 {
		t.Fatalf("Add: %v %v", sum.Units(), err)
	}
	diff, err := a.Sub(b)
	if err != nil || diff.Units().Cmp(bi(6)) != 0 {
		t.Fatalf("Sub: %v %v", diff.Units(), err)
	}
	zero, err := a.Sub(a)
	if err != nil || !zero.IsZero() || !zero.IsValid() {
		t.Fatalf("a-a must be a valid zero: %v", err)
	}
	if _, err := b.Sub(a); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("negative result err = %v, want ErrInvalidValue", err)
	}
}

func TestNFR_03_Property_QuantityAddSub(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a, b := genQty().Draw(t, "a"), genQty().Draw(t, "b")
		ab, err := a.Add(b)
		if err != nil {
			t.Fatalf("Add must never overflow: %v", err)
		}
		ba, _ := b.Add(a)
		if !ab.Equal(ba) {
			t.Fatal("Add not commutative")
		}
		want := new(big.Int).Add(a.Units(), b.Units())
		if ab.Units().Cmp(want) != 0 {
			t.Fatal("Add wrong")
		}
		back, err := ab.Sub(b)
		if err != nil || !back.Equal(a) {
			t.Fatalf("(a+b)-b != a: %v", err)
		}
	})
}

func TestD13_Quantity_ScaleBP_Table(t *testing.T) {
	cases := []struct {
		units int64
		bp    int64
		mode  shared.RoundingMode
		want  int64
	}{
		{10_000, 5_000, shared.RoundDown, 5_000},
		{10_000, 5_000, shared.RoundUp, 5_000},
		{1, 5_000, shared.RoundDown, 0},
		{1, 5_000, shared.RoundUp, 1},
		{3, 3_333, shared.RoundDown, 0},
		{3, 3_333, shared.RoundUp, 1},
		{12_345, 10_000, shared.RoundDown, 12_345},
		{12_345, 0, shared.RoundUp, 0},
		{99_999, 1, shared.RoundDown, 9},
		{99_999, 1, shared.RoundUp, 10},
	}
	for _, c := range cases {
		got, err := mustQty(t, bi(c.units)).ScaleBP(mustBP(t, c.bp), c.mode)
		if err != nil || got.Units().Cmp(bi(c.want)) != 0 {
			t.Errorf("%d x %dbp %s = %v (err %v), want %d", c.units, c.bp, c.mode, got.Units(), err, c.want)
		}
	}
}

func TestD13_Property_Quantity_ScaleBP(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		q := genQty().Draw(t, "q")
		bp := genBPValue().Draw(t, "bp")
		mode := genMode().Draw(t, "mode")
		got, err := q.ScaleBP(mustBP(t, bp), mode)
		if err != nil {
			t.Fatalf("err %v", err)
		}
		assertRounded(t, new(big.Int).Mul(q.Units(), bi(bp)), bi(10_000), got.Units(), mode)
		if got.Cmp(q) > 0 {
			t.Fatal("scaling by <=100% must not increase quantity")
		}
	})
}

func TestValueObjects_Quantity_Immutability(t *testing.T) {
	in := bi(100)
	q := mustQty(t, in)
	in.SetInt64(1)
	if q.Units().Cmp(bi(100)) != 0 {
		t.Fatal("constructor aliases input")
	}
	q.Units().SetInt64(1)
	if q.Units().Cmp(bi(100)) != 0 {
		t.Fatal("Units() leaks internal state")
	}
	b := mustQty(t, bi(1))
	sum, _ := q.Add(b)
	sum.Units().SetInt64(0)
	if q.Units().Cmp(bi(100)) != 0 || b.Units().Cmp(bi(1)) != 0 {
		t.Fatal("Add result aliases operands")
	}
	// operations must not change operands
	_, _ = q.Sub(b)
	_, _ = q.ScaleBP(mustBP(t, 5000), shared.RoundUp)
	if q.Units().Cmp(bi(100)) != 0 {
		t.Fatal("operation mutated receiver")
	}
}

func TestValueObjects_Quantity_Equality(t *testing.T) {
	a, b, c := mustQty(t, bi(0)), mustQty(t, bi(0)), mustQty(t, bi(1))
	if !a.Equal(b) || a.Equal(c) || a.Cmp(c) >= 0 || c.Cmp(a) <= 0 || a.Cmp(b) != 0 {
		t.Fatal("equality/ordering broken")
	}
}
