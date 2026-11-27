package shared_test

import (
	"errors"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD13_RoundingMode_Validity(t *testing.T) {
	cases := []struct {
		mode  shared.RoundingMode
		valid bool
	}{
		{shared.RoundDown, true},
		{shared.RoundUp, true},
		{shared.RoundingMode(""), false},
		{shared.RoundingMode("nearest"), false},
		{shared.RoundingMode("ROUND_DOWN"), false},
	}
	for _, c := range cases {
		if got := c.mode.IsValid(); got != c.valid {
			t.Errorf("%q IsValid = %v, want %v", string(c.mode), got, c.valid)
		}
	}
}

func TestD13_RoundingMode_ZeroValueInvalid(t *testing.T) {
	var m shared.RoundingMode
	if m.IsValid() {
		t.Fatal("zero RoundingMode must be invalid")
	}
}

func TestD13_RoundingMode_Parse(t *testing.T) {
	for _, m := range []shared.RoundingMode{shared.RoundDown, shared.RoundUp} {
		got, err := shared.ParseRoundingMode(m.String())
		if err != nil || got != m {
			t.Errorf("round trip %q: got %q err %v", m.String(), got, err)
		}
	}
	for _, s := range []string{"", "nearest", "down", " round_down"} {
		if _, err := shared.ParseRoundingMode(s); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("ParseRoundingMode(%q) err = %v, want ErrInvalidValue", s, err)
		}
	}
}

func TestD13_RoundingMode_DistinctStrings(t *testing.T) {
	if shared.RoundDown.String() == shared.RoundUp.String() {
		t.Fatal("RoundDown and RoundUp must have distinct string forms")
	}
}

// Every lossy op must refuse a missing/invalid rounding mode: no implicit default (D-13).
func TestD13_LossyOpsRejectInvalidMode(t *testing.T) {
	bad := shared.RoundingMode("")
	q := mustQty(t, bi(1000))
	p := mustPrice(t, 1_000_000)
	m := mustMoney(t, 1000)
	bp := mustBP(t, 5000)

	checks := map[string]func() error{
		"Notional":          func() error { _, e := shared.Notional(q, p, bad); return e },
		"QuantityForMoney":  func() error { _, e := shared.QuantityForMoney(m, p, bad); return e },
		"Quantity.ScaleBP":  func() error { _, e := q.ScaleBP(bp, bad); return e },
		"Money.ScaleBP":     func() error { _, e := m.ScaleBP(bp, bad); return e },
		"PriceFromDecimal":  func() error { _, e := shared.PriceFromDecimal(bi(1), 8, bad); return e },
		"QuantityFromDec":   func() error { _, e := shared.QuantityFromDecimal(bi(1), 8, bad); return e },
		"MoneyFromDecimal":  func() error { _, e := shared.MoneyFromDecimal(bi(1), 8, bad); return e },
		"PriceFromDecimal6": func() error { _, e := shared.PriceFromDecimal(bi(1), 6, bad); return e }, // even when exact
	}
	for name, f := range checks {
		if err := f(); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s with invalid mode: err = %v, want ErrInvalidValue", name, err)
		}
	}
}
