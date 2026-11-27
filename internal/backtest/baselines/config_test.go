package baselines_test

import (
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/baselines"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_BL_07_StrategiesAreSixInOrderWithLabels(t *testing.T) {
	got := baselines.All()
	want := []baselines.Strategy{"A", "A-partial", "B", "C", "D", "E"} // D-96: A-partial is a sixth strategy
	if len(got) != 6 {
		t.Fatalf("All() = %v", got)
	}
	labels := []string{"A frozen feed", "A-partial restore-to-target", "B blocked until open", "C static LTV cap", "D facility", "E 24/7 continuous"}
	for i, s := range want {
		if got[i] != s || !s.IsValid() || s.Label() != labels[i] {
			t.Errorf("strategy %d: %q valid=%v label=%q", i, got[i], s.IsValid(), s.Label())
		}
	}
	if baselines.Strategy("a-partial").IsValid() || baselines.Strategy("A-Partial").IsValid() || baselines.Strategy("F").IsValid() || baselines.Strategy("").IsValid() || baselines.Strategy("a").IsValid() {
		t.Error("unknown strategies must be invalid")
	}
	if baselines.Strategy("F").Label() != "" {
		t.Error("invalid strategy has an empty label")
	}
}

func TestFR_BL_03_DefaultConfig(t *testing.T) {
	c := baselines.DefaultConfig()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.StaticCapBP.Value() != 6000 {
		t.Errorf("default static cap = %d, want 6000", c.StaticCapBP.Value())
	}
	if c.Multiplier.Permille() != 1000 || c.ParticipationBP.Value() != 1000 || c.HedgeCostBP.Value() != 0 || !c.Gas.IsZero() {
		t.Errorf("defaults: %+v", c)
	}
}

func TestFR_BL_06_ConfigValidateRejects(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*baselines.Config)
	}{
		{"participation zero", func(c *baselines.Config) { c.ParticipationBP = bp(t, 0) }},
		{"cap zero", func(c *baselines.Config) { c.StaticCapBP = bp(t, 0) }},
		{"negative gas", func(c *baselines.Config) { c.Gas = money(t, "-1") }},
		{"invalid gas", func(c *baselines.Config) { c.Gas = shared.Money{} }},
	}
	for _, tc := range cases {
		c := baselines.DefaultConfig()
		tc.mut(&c)
		if err := c.Validate(); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", tc.name, err)
		}
	}
	if err := (baselines.Config{}).Validate(); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero Config err = %v", err)
	}
}

func TestD33_ConfigWithMultiplierCopies(t *testing.T) {
	c := baselines.DefaultConfig()
	d := c.WithMultiplier(mult(t, 2000))
	if d.Multiplier.Permille() != 2000 || c.Multiplier.Permille() != 1000 {
		t.Errorf("WithMultiplier changed the receiver or did not apply: %d %d", d.Multiplier.Permille(), c.Multiplier.Permille())
	}
}

func TestFR_BL_01_LIFBP(t *testing.T) {
	cases := []struct{ lltv, want int64 }{{7500, 10810}, {8600, 10438}, {9000, 10309}, {10000, 10000}, {0, 11500}, {5000, 11500}}
	for _, tc := range cases {
		if got := baselines.LIFBP(bp(t, tc.lltv)); got != tc.want {
			t.Errorf("LIFBP(%d) = %d, want %d", tc.lltv, got, tc.want)
		}
	}
}

func TestFR_BL_01_FeedResumeIsSundayTwentyNewYork(t *testing.T) {
	cases := []struct{ from, want time.Time }{
		{ws, resume},
		{time.Date(2026, 7, 17, 20, 0, 0, 0, time.UTC), time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC)},
		{time.Date(2025, 11, 14, 21, 0, 0, 0, time.UTC), time.Date(2025, 11, 17, 1, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		if got := baselines.FeedResume(tc.from); !got.Equal(tc.want) {
			t.Errorf("FeedResume(%s) = %s, want %s", tc.from, got, tc.want)
		}
	}
}

func TestFR_BL_01_InputPriceAtIsAStepFunction(t *testing.T) {
	in := s1(t, flatCurve(t))
	cases := []struct {
		at   time.Time
		want string
	}{
		{ws.Add(-time.Hour), "100"}, {ws, "100"}, {sat12.Add(-time.Second), "100"}, {sat12, "80"}, {we, "80"},
	}
	for _, tc := range cases {
		if got := in.PriceAt(tc.at); !got.Equal(price(t, tc.want)) {
			t.Errorf("PriceAt(%s) = %s, want %s", tc.at, got, tc.want)
		}
	}
	in.Path = nil
	if got := in.PriceAt(we); !got.Equal(price(t, "100")) {
		t.Errorf("empty path PriceAt = %s, want FriClose", got)
	}
}

func TestFR_BL_01_PositionInitialLTV(t *testing.T) {
	p := pos(t, "p", "80", "5000", 7500)
	got, err := p.InitialLTVBP(price(t, "100"))
	if err != nil || got != 6250 {
		t.Fatalf("InitialLTVBP = %d, %v; want 6250", got, err)
	}
	if _, err := p.InitialLTVBP(shared.Price{}); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero price err = %v", err)
	}
	zero := p
	zero.Quantity = qty(t, "0")
	if _, err := zero.InitialLTVBP(price(t, "100")); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("zero quantity err = %v", err)
	}
}
