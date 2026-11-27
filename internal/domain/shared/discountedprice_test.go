package shared_test

import (
	"errors"
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD13_DiscountedPrice_Table(t *testing.T) {
	cases := []struct {
		name string
		ref  int64
		disc int64
		want int64 // micros; -1 => error
	}{
		{"25% off $1", 1_000_000, 2_500, 750_000},
		{"1bp off $100", 100_000_000, 1, 99_990_000},
		{"zero discount is identity", 123_456, 0, 123_456},
		{"rounds down 3 @ 3333bp", 3, 3_333, 2},                  // 3*6667/10000 = 2.0001
		{"rounds down 1 @ 1bp -> 0 invalid", 1, 1, -1},           // 0.9999 -> 0 -> not a Price
		{"floor not nearest: 999999 @ 1bp", 999_999, 1, 999_899}, // 999899.0001
		{"floor of .9999: 10001 @ 5000", 10_001, 5_000, 5_000},   // 5000.5
		{"50% of 1 micro invalid", 1, 5_000, -1},
		{"100% discount invalid (price 0)", 1_000_000, 10_000, -1},
		{"5000bp cap of $200.50", 200_500_000, 5_000, 100_250_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := shared.NewDiscountedPrice(mustPrice(t, c.ref), mustBP(t, c.disc))
			if c.want < 0 {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				if d.IsValid() {
					t.Fatal("must be invalid on error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err %v", err)
			}
			if d.Price().Micros().Cmp(bi(c.want)) != 0 {
				t.Fatalf("price = %v, want %d", d.Price().Micros(), c.want)
			}
			if d.Reference().Micros().Cmp(bi(c.ref)) != 0 || d.Discount().Value() != c.disc {
				t.Fatalf("accessors wrong: ref %v disc %d", d.Reference().Micros(), d.Discount().Value())
			}
		})
	}
}

func TestD13_Property_DiscountedPrice_RoundsDown(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ref := genPrice().Draw(t, "ref")
		disc := genBPValue().Draw(t, "disc")
		num := new(big.Int).Mul(ref.Micros(), bi(10_000-disc))
		want := floorDiv(num, bi(10_000))
		d, err := shared.NewDiscountedPrice(ref, mustBP(t, disc))
		if want.Sign() == 0 {
			if !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("zero result must be invalid, err = %v", err)
			}
			return
		}
		if err != nil {
			t.Fatalf("err %v", err)
		}
		assertRounded(t, num, bi(10_000), d.Price().Micros(), shared.RoundDown)
		if d.Price().Cmp(ref) > 0 {
			t.Fatal("discounted price must never exceed reference")
		}
	})
}

func TestD13_Property_DiscountedPrice_MonotoneInDiscount(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ref := genPrice().Draw(t, "ref")
		d1 := rapid.Int64Range(0, 9_999).Draw(t, "d1")
		d2 := rapid.Int64Range(d1, 9_999).Draw(t, "d2")
		a, errA := shared.NewDiscountedPrice(ref, mustBP(t, d1))
		b, errB := shared.NewDiscountedPrice(ref, mustBP(t, d2))
		if errA != nil || errB != nil {
			return // low-value price rounding to zero; covered elsewhere
		}
		if b.Price().Cmp(a.Price()) > 0 {
			t.Fatalf("larger discount gave higher price: %v > %v", b.Price().Micros(), a.Price().Micros())
		}
	})
}

func TestValueObjects_DiscountedPrice_ZeroValueInvalid(t *testing.T) {
	var d shared.DiscountedPrice
	if d.IsValid() {
		t.Fatal("zero DiscountedPrice must be invalid")
	}
}

func TestValueObjects_DiscountedPrice_Equality(t *testing.T) {
	a, _ := shared.NewDiscountedPrice(mustPrice(t, 1_000_000), mustBP(t, 100))
	b, _ := shared.NewDiscountedPrice(mustPrice(t, 1_000_000), mustBP(t, 100))
	c, _ := shared.NewDiscountedPrice(mustPrice(t, 1_000_000), mustBP(t, 101))
	if !a.Equal(b) || a.Equal(c) {
		t.Fatal("DiscountedPrice equality broken")
	}
}

func TestValueObjects_DiscountedPrice_Immutability(t *testing.T) {
	ref := mustPrice(t, 1_000_000)
	d, _ := shared.NewDiscountedPrice(ref, mustBP(t, 1_000))
	d.Price().Micros().SetInt64(1)
	d.Reference().Micros().SetInt64(1)
	ref.Micros().SetInt64(1)
	if d.Price().Micros().Cmp(bi(900_000)) != 0 || d.Reference().Micros().Cmp(bi(1_000_000)) != 0 {
		t.Fatal("DiscountedPrice state leaked")
	}
}

func TestNFR_03_DiscountedPrice_HugeReference(t *testing.T) {
	ref, _ := shared.NewPrice(pow10(70))
	d, err := shared.NewDiscountedPrice(ref, mustBP(t, 2_500))
	if err != nil {
		t.Fatal(err)
	}
	want := new(big.Int).Mul(pow10(70), bi(7_500))
	want.Div(want, bi(10_000))
	if d.Price().Micros().Cmp(want) != 0 {
		t.Fatal("wrong for 10^70")
	}
}
