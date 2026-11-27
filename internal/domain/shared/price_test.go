package shared_test

import (
	"errors"
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestValueObjects_Price_Constructor(t *testing.T) {
	huge := bs(t, "115792089237316195423570985008687907853269984665640564039457584007913129639936") // 2^256
	cases := []struct {
		name    string
		in      *big.Int
		wantErr bool
	}{
		{"nil", nil, true},
		{"zero", bi(0), true},
		{"negative", bi(-1), true},
		{"large negative", bi(-1_000_000_000), true},
		{"one micro", bi(1), false},
		{"one dollar", bi(1_000_000), false},
		{"2^256", huge, false},
		{"10^80", pow10(80), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := shared.NewPrice(c.in)
			if c.wantErr {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				if p.IsValid() {
					t.Fatal("returned Price must be invalid on error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err %v", err)
			}
			if !p.IsValid() || p.Micros().Cmp(c.in) != 0 {
				t.Fatalf("Micros = %v, want %v", p.Micros(), c.in)
			}
		})
	}
}

func TestValueObjects_Price_ZeroValueInvalid(t *testing.T) {
	var p shared.Price
	if p.IsValid() {
		t.Fatal("zero Price must be invalid")
	}
	q := mustQty(t, bi(1))
	if _, err := shared.Notional(q, p, shared.RoundDown); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("Notional with zero Price: err = %v, want ErrInvalidValue", err)
	}
	if _, err := shared.QuantityForMoney(mustMoney(t, 1), p, shared.RoundDown); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("QuantityForMoney with zero Price: err = %v, want ErrInvalidValue", err)
	}
	if _, err := shared.NewDiscountedPrice(p, mustBP(t, 100)); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("NewDiscountedPrice with zero Price: err = %v, want ErrInvalidValue", err)
	}
}

func TestValueObjects_Price_ParseAndString(t *testing.T) {
	ok := []struct {
		in     string
		micros int64
		out    string
	}{
		{"1", 1_000_000, "1.000000"},
		{"1.5", 1_500_000, "1.500000"},
		{"0.000001", 1, "0.000001"},
		{"123.456789", 123_456_789, "123.456789"},
		{"0.5", 500_000, "0.500000"},
		{"1.500000", 1_500_000, "1.500000"},
	}
	for _, c := range ok {
		p, err := shared.ParsePrice(c.in)
		if err != nil {
			t.Fatalf("ParsePrice(%q): %v", c.in, err)
		}
		if p.Micros().Cmp(bi(c.micros)) != 0 {
			t.Errorf("ParsePrice(%q) micros = %v, want %d", c.in, p.Micros(), c.micros)
		}
		if p.String() != c.out {
			t.Errorf("String() = %q, want %q", p.String(), c.out)
		}
	}
	bad := []string{"", "0", "0.000000", "-1", "-0.5", "abc", "1.0000001", "1e3", "1,5", " 1", "1 ", "1.", "NaN", "Inf", "0x10"}
	for _, s := range bad {
		if _, err := shared.ParsePrice(s); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("ParsePrice(%q) err = %v, want ErrInvalidValue (no implicit rounding, no zero)", s, err)
		}
	}
}

// D-12: external decimals convert with an explicit rounding mode.
func TestD12_PriceFromDecimal_Table(t *testing.T) {
	cases := []struct {
		name     string
		units    *big.Int
		decimals uint32
		mode     shared.RoundingMode
		want     int64 // micros; -1 means error
	}{
		{"chainlink8 inexact down", bi(123_456_789), 8, shared.RoundDown, 1_234_567},
		{"chainlink8 inexact up", bi(123_456_789), 8, shared.RoundUp, 1_234_568},
		{"chainlink8 exact down", bi(150_000_000), 8, shared.RoundDown, 1_500_000},
		{"chainlink8 exact up", bi(150_000_000), 8, shared.RoundUp, 1_500_000},
		{"xstocks8 half down", bi(100_000_050), 8, shared.RoundDown, 1_000_000},
		{"xstocks8 half up", bi(100_000_050), 8, shared.RoundUp, 1_000_001},
		{"6dp identity", bi(42), 6, shared.RoundDown, 42},
		{"6dp identity up", bi(42), 6, shared.RoundUp, 42},
		{"4dp scale up exact", bi(12_345), 4, shared.RoundDown, 1_234_500},
		{"0dp", bi(3), 0, shared.RoundUp, 3_000_000},
		{"18dp exact", new(big.Int).Mul(bi(15), pow10(17)), 18, shared.RoundDown, 1_500_000},
		{"18dp inexact up", bi(1), 18, shared.RoundUp, 1},
		{"rounds to zero down -> invalid", bi(1), 8, shared.RoundDown, -1},
		{"rounds to zero up -> 1", bi(1), 8, shared.RoundUp, 1},
		{"zero input", bi(0), 8, shared.RoundUp, -1},
		{"negative input", bi(-1), 8, shared.RoundUp, -1},
		{"nil input", nil, 8, shared.RoundUp, -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := shared.PriceFromDecimal(c.units, c.decimals, c.mode)
			if c.want < 0 {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err %v", err)
			}
			if p.Micros().Cmp(bi(c.want)) != 0 {
				t.Fatalf("micros = %v, want %d", p.Micros(), c.want)
			}
		})
	}
}

func TestD12_PriceFromDecimal_DoesNotMutateInput(t *testing.T) {
	in := bi(123_456_789)
	if _, err := shared.PriceFromDecimal(in, 8, shared.RoundUp); err != nil {
		t.Fatal(err)
	}
	if in.Cmp(bi(123_456_789)) != 0 {
		t.Fatalf("input mutated: %v", in)
	}
}

func TestD12_Property_PriceFromDecimal(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		units := genBig("units").Draw(t, "units")
		dec := rapid.Uint32Range(0, 40).Draw(t, "dec")
		mode := genMode().Draw(t, "mode")
		num := new(big.Int).Mul(units, pow10(6))
		den := pow10(uint(dec))
		want := expectedRound(num, den, mode)
		p, err := shared.PriceFromDecimal(units, dec, mode)
		if want.Sign() <= 0 {
			if !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("want ErrInvalidValue for non-positive result, got %v", err)
			}
			return
		}
		if err != nil {
			t.Fatalf("unexpected err %v", err)
		}
		assertRounded(t, num, den, p.Micros(), mode)
	})
}

func TestD13_Property_PriceFromDecimal_UpNeverBelowDown(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		units := genPositiveBig("units").Draw(t, "units")
		dec := rapid.Uint32Range(0, 40).Draw(t, "dec")
		up, errU := shared.PriceFromDecimal(units, dec, shared.RoundUp)
		if errU != nil {
			t.Fatalf("RoundUp of positive units must be valid: %v", errU)
		}
		down, errD := shared.PriceFromDecimal(units, dec, shared.RoundDown)
		if errD != nil {
			return // rounded to zero: only RoundUp survives
		}
		diff := new(big.Int).Sub(up.Micros(), down.Micros())
		if diff.Sign() < 0 || diff.Cmp(bi(1)) > 0 {
			t.Fatalf("up-down = %v, want 0 or 1", diff)
		}
	})
}

func TestValueObjects_Price_EqualityAndOrdering(t *testing.T) {
	a, b, c := mustPrice(t, 5), mustPrice(t, 5), mustPrice(t, 6)
	if !a.Equal(b) || !b.Equal(a) {
		t.Error("equal values must be Equal both ways")
	}
	if a.Equal(c) {
		t.Error("different values must not be Equal")
	}
	if a.Cmp(b) != 0 || a.Cmp(c) >= 0 || c.Cmp(a) <= 0 {
		t.Error("Cmp inconsistent")
	}
	// Value equality across independent big.Int instances.
	x, _ := shared.NewPrice(bs(t, "1000000000000000000000000"))
	y, _ := shared.NewPrice(bs(t, "1000000000000000000000000"))
	if !x.Equal(y) {
		t.Error("equal big values must be Equal")
	}
}

func TestValueObjects_Property_Price_EqualCmpConsistent(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a := genPositiveBig("a").Draw(t, "a")
		b := genPositiveBig("b").Draw(t, "b")
		pa, _ := shared.NewPrice(a)
		pb, _ := shared.NewPrice(new(big.Int).Set(b))
		if pa.Cmp(pb) != a.Cmp(b) {
			t.Fatalf("Cmp mismatch")
		}
		if pa.Equal(pb) != (a.Cmp(b) == 0) {
			t.Fatalf("Equal mismatch")
		}
		if !pa.Equal(pa) {
			t.Fatalf("reflexivity")
		}
	})
}

func TestValueObjects_Price_Immutability(t *testing.T) {
	in := bi(1_500_000)
	p, err := shared.NewPrice(in)
	if err != nil {
		t.Fatal(err)
	}
	in.SetInt64(7) // mutating the constructor argument must not affect p
	if p.Micros().Cmp(bi(1_500_000)) != 0 {
		t.Fatalf("constructor aliases input: %v", p.Micros())
	}
	out := p.Micros()
	out.SetInt64(9) // mutating the returned value must not affect p
	if p.Micros().Cmp(bi(1_500_000)) != 0 {
		t.Fatalf("Micros() leaks internal state: %v", p.Micros())
	}
	out2 := p.Micros()
	if out == out2 {
		t.Fatal("Micros() must return a fresh copy each call")
	}
}

func TestNFR_03_Price_BigValuesNoOverflow(t *testing.T) {
	big1 := new(big.Int).Lsh(bi(1), 300)
	p, err := shared.NewPrice(big1)
	if err != nil {
		t.Fatal(err)
	}
	q := mustQty(t, new(big.Int).Lsh(bi(1), 300))
	m, err := shared.Notional(q, p, shared.RoundDown)
	if err != nil {
		t.Fatal(err)
	}
	want := floorDiv(new(big.Int).Lsh(bi(1), 600), pow10(18))
	if m.Micros().Cmp(want) != 0 {
		t.Fatalf("Notional wrong for 2^300 x 2^300")
	}
}
