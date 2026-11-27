package shared_test

import (
	"math/big"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func bi(n int64) *big.Int { return big.NewInt(n) }

func pow10(n uint) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

func bs(t tb, s string) *big.Int {
	t.Helper()
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		t.Fatalf("bad big literal %q", s)
	}
	return v
}

func mustPrice(t tb, micros int64) shared.Price {
	t.Helper()
	p, err := shared.NewPrice(bi(micros))
	if err != nil {
		t.Fatalf("NewPrice(%d): %v", micros, err)
	}
	return p
}

func mustQty(t tb, units *big.Int) shared.Quantity {
	t.Helper()
	q, err := shared.NewQuantity(units)
	if err != nil {
		t.Fatalf("NewQuantity(%v): %v", units, err)
	}
	return q
}

func mustMoney(t tb, micros int64) shared.Money {
	t.Helper()
	m, err := shared.NewMoney(bi(micros))
	if err != nil {
		t.Fatalf("NewMoney(%d): %v", micros, err)
	}
	return m
}

func mustBP(t tb, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatalf("NewBasisPoints(%d): %v", v, err)
	}
	return b
}

// floorDiv returns floor(num/den) for den > 0.
func floorDiv(num, den *big.Int) *big.Int {
	q, m := new(big.Int).DivMod(num, den, new(big.Int)) // Euclidean; den>0 => floor
	_ = m
	return q
}

// ceilDiv returns ceil(num/den) for den > 0.
func ceilDiv(num, den *big.Int) *big.Int {
	q, m := new(big.Int).DivMod(num, den, new(big.Int))
	if m.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	return q
}

func expectedRound(num, den *big.Int, mode shared.RoundingMode) *big.Int {
	if mode == shared.RoundUp {
		return ceilDiv(num, den)
	}
	return floorDiv(num, den)
}

// assertRounded checks got == round(num/den) in the given direction using exact integer maths.
func assertRounded(t tb, num, den, got *big.Int, mode shared.RoundingMode) {
	t.Helper()
	want := expectedRound(num, den, mode)
	if got.Cmp(want) != 0 {
		t.Fatalf("%s: %v/%v = got %v, want %v", mode, num, den, got, want)
	}
	// Direction invariants, independent of the helper above.
	scaled := new(big.Int).Mul(got, den)
	switch mode {
	case shared.RoundDown:
		if scaled.Cmp(num) > 0 || new(big.Int).Add(scaled, den).Cmp(num) <= 0 {
			t.Fatalf("RoundDown bound violated: got %v for %v/%v", got, num, den)
		}
	case shared.RoundUp:
		if scaled.Cmp(num) < 0 || new(big.Int).Sub(scaled, den).Cmp(num) >= 0 {
			t.Fatalf("RoundUp bound violated: got %v for %v/%v", got, num, den)
		}
	}
}

// genBig draws a non-negative big.Int of up to 40 bytes (roughly 320 bits).
func genBig(label string) *rapid.Generator[*big.Int] {
	return rapid.Custom(func(t *rapid.T) *big.Int {
		b := rapid.SliceOfN(rapid.Byte(), 0, 40).Draw(t, label)
		return new(big.Int).SetBytes(b)
	})
}

func genPositiveBig(label string) *rapid.Generator[*big.Int] {
	return rapid.Custom(func(t *rapid.T) *big.Int {
		return new(big.Int).Add(genBig(label).Draw(t, label), big.NewInt(1))
	})
}

func genSignedBig(label string) *rapid.Generator[*big.Int] {
	return rapid.Custom(func(t *rapid.T) *big.Int {
		v := genBig(label).Draw(t, label)
		if rapid.Bool().Draw(t, label+"_neg") {
			v.Neg(v)
		}
		return v
	})
}

func genMode() *rapid.Generator[shared.RoundingMode] {
	return rapid.SampledFrom([]shared.RoundingMode{shared.RoundDown, shared.RoundUp})
}

func genBPValue() *rapid.Generator[int64] { return rapid.Int64Range(0, 10000) }

func genPrice() *rapid.Generator[shared.Price] {
	return rapid.Custom(func(t *rapid.T) shared.Price {
		p, err := shared.NewPrice(genPositiveBig("price").Draw(t, "price"))
		if err != nil {
			t.Fatalf("NewPrice: %v", err)
		}
		return p
	})
}

func genQty() *rapid.Generator[shared.Quantity] {
	return rapid.Custom(func(t *rapid.T) shared.Quantity {
		q, err := shared.NewQuantity(genBig("qty").Draw(t, "qty"))
		if err != nil {
			t.Fatalf("NewQuantity: %v", err)
		}
		return q
	})
}

func genMoney() *rapid.Generator[shared.Money] {
	return rapid.Custom(func(t *rapid.T) shared.Money {
		m, err := shared.NewMoney(genSignedBig("money").Draw(t, "money"))
		if err != nil {
			t.Fatalf("NewMoney: %v", err)
		}
		return m
	})
}

// tb is the subset of testing.TB shared by *testing.T and *rapid.T.
type tb interface {
	Helper()
	Fatalf(format string, args ...any)
}
