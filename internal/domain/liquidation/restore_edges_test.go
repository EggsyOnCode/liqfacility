package liquidation_test

import (
	"errors"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_LIQ_16_ZeroDebtIsRejected(t *testing.T) {
	defer guard(t)
	_, err := liquidation.RestoreQuantity(sizing(t, "80"), usd(t, "0"), px(t, "80"), px(t, "76"))
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero debt: err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_LIQ_16_NegativeDebtIsRejected(t *testing.T) {
	defer guard(t)
	_, err := liquidation.RestoreQuantity(sizing(t, "80"), usd(t, "-1"), px(t, "80"), px(t, "76"))
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("negative debt: err = %v, want ErrInvalidValue", err)
	}
}

func TestFR_LIQ_16_BoundaryParametersAreAccepted(t *testing.T) {
	defer guard(t)
	ok := func(name string, s liquidation.RestoreSizing) {
		t.Helper()
		if _, err := liquidation.RestoreQuantity(s, usd(t, "5000"), px(t, "80"), px(t, "76")); err != nil {
			t.Errorf("%s: unexpected error %v", name, err)
		}
	}
	base := sizing(t, "80")
	s := base
	s.LLTVBP = 1
	s.TargetBufferBP = 0
	ok("LLTV of 1 bp, no buffer", s)
	s = base
	s.LLTVBP = shared.BasisPointsDenominator
	ok("LLTV of 100%", s)
	s = base
	s.TargetBufferBP = 0
	ok("zero buffer", s)
	s = base
	s.TargetBufferBP = base.LLTVBP - 1
	ok("buffer of LLTV-1", s)
	s = base
	s.UnderwaterLTVBP = 1
	ok("underwater line of 1 bp", s)
}

func TestFR_LIQ_16_BoundaryDebtSmallestPositiveIsAccepted(t *testing.T) {
	defer guard(t)
	r, err := liquidation.RestoreQuantity(sizing(t, "80"), usd(t, "0.000001"), px(t, "80"), px(t, "76"))
	if err != nil {
		t.Fatalf("smallest debt: %v", err)
	}
	if !r.Quantity.IsZero() || r.Full {
		t.Errorf("smallest debt is far below the target: got %v full=%v, want no sale", r.Quantity, r.Full)
	}
}

func TestFR_LIQ_16_ZeroBufferTargetsTheLLTV(t *testing.T) {
	defer guard(t)
	s := sizing(t, "80")
	s.TargetBufferBP = 0
	// target 75%: q = (5000 - 0.75*80*80) / (76 - 0.75*80) = 200 / 16 = 12.5
	wantQty(t, restore(t, s, "5000", "80", "76").Quantity, "12.5")
}
