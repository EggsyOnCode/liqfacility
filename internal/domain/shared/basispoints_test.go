package shared_test

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestValueObjects_BasisPoints_Constructor(t *testing.T) {
	cases := []struct {
		in      int64
		wantErr bool
	}{
		{-1, true}, {-10_000, true}, {0, false}, {1, false}, {5_000, false},
		{9_999, false}, {10_000, false}, {10_001, true}, {1 << 40, true}, {-(1 << 40), true},
	}
	for _, c := range cases {
		b, err := shared.NewBasisPoints(c.in)
		if c.wantErr {
			if !errors.Is(err, shared.ErrInvalidValue) {
				t.Errorf("NewBasisPoints(%d) err = %v, want ErrInvalidValue", c.in, err)
			}
			continue
		}
		if err != nil || b.Value() != c.in {
			t.Errorf("NewBasisPoints(%d) = %d err %v", c.in, b.Value(), err)
		}
	}
}

func TestValueObjects_BasisPoints_Complement(t *testing.T) {
	for _, v := range []int64{0, 1, 2500, 5000, 9999, 10000} {
		b := mustBP(t, v)
		if got := b.Complement().Value(); got != 10_000-v {
			t.Errorf("Complement(%d) = %d", v, got)
		}
	}
}

func TestValueObjects_Property_BasisPoints(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		v := genBPValue().Draw(t, "v")
		w := genBPValue().Draw(t, "w")
		a, b := mustBP(t, v), mustBP(t, w)
		if a.Complement().Complement().Value() != v {
			t.Fatal("complement involution")
		}
		if a.Equal(b) != (v == w) {
			t.Fatal("Equal")
		}
		switch {
		case v < w && a.Cmp(b) >= 0, v > w && a.Cmp(b) <= 0, v == w && a.Cmp(b) != 0:
			t.Fatal("Cmp")
		}
	})
}

func TestValueObjects_Property_BasisPoints_RejectsOutOfRange(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		v := rapid.OneOf(rapid.Int64Range(-1<<62, -1), rapid.Int64Range(10_001, 1<<62)).Draw(t, "v")
		if _, err := shared.NewBasisPoints(v); !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("NewBasisPoints(%d) err = %v", v, err)
		}
	})
}
