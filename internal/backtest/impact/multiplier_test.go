package impact_test

import (
	"errors"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD33_DefaultSweepIsHalfOneTwo(t *testing.T) {
	got := impact.DefaultSweep()
	want := []int64{500, 1000, 2000}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i, m := range got {
		if m.Permille() != want[i] || !m.IsValid() {
			t.Errorf("sweep[%d] = %d (valid=%v), want %d", i, m.Permille(), m.IsValid(), want[i])
		}
	}
}

func TestD33_DefaultSweepStrings(t *testing.T) {
	var got []string
	for _, m := range impact.DefaultSweep() {
		got = append(got, m.String())
	}
	if got[0] != "0.5x" || got[1] != "1x" || got[2] != "2x" {
		t.Fatalf("labels = %v, want [0.5x 1x 2x]", got)
	}
}

func TestD33_MultiplierStringTrimsZeros(t *testing.T) {
	for permille, want := range map[int64]string{250: "0.25x", 1500: "1.5x", 3000: "3x", 1: "0.001x", 10: "0.01x"} {
		if got := mult(t, permille).String(); got != want {
			t.Errorf("permille %d = %q, want %q", permille, got, want)
		}
	}
}

func TestD33_NewMultiplierBounds(t *testing.T) {
	for _, bad := range []int64{0, -1, -1000, impact.MaxMultiplierPermille + 1} {
		if _, err := impact.NewMultiplier(bad); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("NewMultiplier(%d) err = %v, want ErrInvalidValue", bad, err)
		}
	}
	for _, ok := range []int64{1, 1000, impact.MaxMultiplierPermille} {
		if _, err := impact.NewMultiplier(ok); err != nil {
			t.Errorf("NewMultiplier(%d): %v", ok, err)
		}
	}
}

func TestD33_ZeroMultiplierIsInvalid(t *testing.T) {
	var m impact.Multiplier
	if m.IsValid() {
		t.Fatal("zero Multiplier must be invalid")
	}
	if _, err := curve(t).Evaluate(money(t, "50000"), m); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("Evaluate with zero multiplier err = %v, want ErrInvalidValue", err)
	}
}

func TestD33_SweepFromPermille(t *testing.T) {
	got, err := impact.SweepFromPermille([]int{500, 1000, 2000})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Permille() != 500 || got[2].Permille() != 2000 {
		t.Fatalf("got %v", got)
	}
}

func TestD33_SweepFromPermilleRejects(t *testing.T) {
	for name, in := range map[string][]int{
		"empty":        {},
		"nil":          nil,
		"zero":         {0, 1000},
		"negative":     {-500, 1000},
		"duplicate":    {1000, 1000},
		"descending":   {2000, 1000},
		"over maximum": {1000, int(impact.MaxMultiplierPermille) + 1},
	} {
		if _, err := impact.SweepFromPermille(in); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestD33_RegionIsValid(t *testing.T) {
	for _, r := range []impact.Region{impact.RegionBelowFirst, impact.RegionMeasured, impact.RegionInterpolated, impact.RegionExtrapolated} {
		if !r.IsValid() {
			t.Errorf("%q must be valid", r)
		}
	}
	if impact.Region("").IsValid() || impact.Region("other").IsValid() {
		t.Error("unknown regions must be invalid")
	}
}
