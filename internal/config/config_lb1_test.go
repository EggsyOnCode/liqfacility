package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

// FR-BL-14: the defaults of the sweeps are the grid of the SRS: lltvBoost 60..85% with lltvBase 60%,
// committed capacity 5, 10, 25, 50, 75, 100 and 150% of the asset's collateral (D-130), provider discount 200, 300 and 500 bp.
func TestFR_BL_14_DefaultGridIsTheSRSGrid(t *testing.T) {
	b := config.Default().Backtest
	if want := []int{6000, 7000, 7500, 8000, 8500}; !reflect.DeepEqual(b.LLTVBoostSweepBP, want) {
		t.Errorf("backtest.lltv_boost_sweep_bp = %v, want %v", b.LLTVBoostSweepBP, want)
	}
	if b.LLTVBaseBP != 6000 {
		t.Errorf("backtest.lltv_base_bp = %d, want 6000", b.LLTVBaseBP)
	}
	if want := []int{500, 1000, 2500, 5000, 7500, 10000, 15000}; !reflect.DeepEqual(b.CapacitySweepBP, want) {
		t.Errorf("backtest.capacity_sweep_bp = %v, want %v", b.CapacitySweepBP, want)
	}
	if want := []int{200, 300, 500}; !reflect.DeepEqual(b.DiscountSweepBP, want) {
		t.Errorf("backtest.discount_sweep_bp = %v, want %v", b.DiscountSweepBP, want)
	}
	if want := []int{0, 50, 150}; !reflect.DeepEqual(b.HedgeCostSweepBP, want) {
		t.Errorf("backtest.hedge_cost_sweep_bp = %v, want %v", b.HedgeCostSweepBP, want)
	}
	if want := []int{500, 1000, 2000}; !reflect.DeepEqual(b.ImpactSweepPermille, want) {
		t.Errorf("backtest.impact_sweep_permille = %v, want %v", b.ImpactSweepPermille, want)
	}
	if err := config.Default().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestFR_BL_14_YAMLOverridesTheGridKeys(t *testing.T) {
	y := "backtest:\n  lltv_boost_sweep_bp: [7000, 8000]\n  lltv_base_bp: 5500\n  capacity_sweep_bp: [1000]\n  discount_sweep_bp: [250, 400]\n"
	c, err := config.ParseBytes([]byte(y))
	if err != nil {
		t.Fatal(err)
	}
	b := c.Backtest
	if !reflect.DeepEqual(b.LLTVBoostSweepBP, []int{7000, 8000}) || b.LLTVBaseBP != 5500 ||
		!reflect.DeepEqual(b.CapacitySweepBP, []int{1000}) || !reflect.DeepEqual(b.DiscountSweepBP, []int{250, 400}) {
		t.Fatalf("parsed %+v", b)
	}
}

func TestFR_BL_14_GridKeysAreStrictYAML(t *testing.T) {
	if _, err := config.ParseBytes([]byte("backtest:\n  capacity_sweep_percent: [10]\n")); err == nil {
		t.Fatal("an unknown backtest key must be rejected")
	}
	if _, err := config.ParseBytes([]byte("backtest:\n  capacity_sweep_bp: [ten]\n")); err == nil {
		t.Fatal("a non-numeric capacity must be rejected")
	}
}

func TestFR_BL_14_ValidationRejectsBadGridValues(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config.Config)
		want   string
	}{
		{"empty boost sweep", func(c *config.Config) { c.Backtest.LLTVBoostSweepBP = nil }, "lltv_boost_sweep_bp"},
		{"zero boost", func(c *config.Config) { c.Backtest.LLTVBoostSweepBP = []int{0} }, "lltv_boost_sweep_bp[0]"},
		{"boost at 100%", func(c *config.Config) { c.Backtest.LLTVBoostSweepBP = []int{6000, 10000} }, "lltv_boost_sweep_bp[1]"},
		{"zero base", func(c *config.Config) { c.Backtest.LLTVBaseBP = 0 }, "lltv_base_bp"},
		{"base above the lowest boost", func(c *config.Config) { c.Backtest.LLTVBaseBP = 6001 }, "lltv_base_bp"},
		{"empty capacity sweep", func(c *config.Config) { c.Backtest.CapacitySweepBP = nil }, "capacity_sweep_bp"},
		{"zero capacity", func(c *config.Config) { c.Backtest.CapacitySweepBP = []int{0, 500} }, "capacity_sweep_bp[0]"},
		{"capacity above 500%", func(c *config.Config) { c.Backtest.CapacitySweepBP = []int{500, 50001} }, "capacity_sweep_bp[1]"},
		{"empty discount sweep", func(c *config.Config) { c.Backtest.DiscountSweepBP = nil }, "discount_sweep_bp"},
		{"zero discount", func(c *config.Config) { c.Backtest.DiscountSweepBP = []int{0} }, "discount_sweep_bp[0]"},
		{"discount above the 5000 bp commitment limit", func(c *config.Config) { c.Backtest.DiscountSweepBP = []int{200, 5001} }, "discount_sweep_bp[1]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := config.Default()
			tc.mutate(&c)
			err := c.Validate()
			if err == nil {
				t.Fatal("expected a validation error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}

func TestFR_BL_14_ExampleConfigDocumentsTheGridKeys(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "configs", "liqfacility.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"lltv_boost_sweep_bp", "lltv_base_bp", "capacity_sweep_bp", "discount_sweep_bp"} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("configs/liqfacility.example.yaml does not document %s", key)
		}
	}
}

// D-130: capacity above 100% is allowed (capital-heavy levels 75, 100 and 150%), up to 500%.
func TestFR_BL_14_CapacityAbove100PercentIsValidUpTo500Percent(t *testing.T) {
	c := config.Default()
	c.Backtest.CapacitySweepBP = []int{500, 15000, 50000}
	if err := c.Validate(); err != nil {
		t.Fatalf("capacity 150%% and 500%% rejected: %v", err)
	}
}

// D-130 (4): the calibrated stress drop is 1.5 x the worst observed downside closure move, floored at 500 bp; the 15%
// of coverage.stress_drop_bp stays as the sensitivity.
func TestFR_BL_14_CalibratedStressDefaultsAndValidation(t *testing.T) {
	d := config.Default()
	b := d.Backtest
	if b.CalibratedStressMultiplierPermille != 1500 || b.CalibratedStressFloorBP != 500 {
		t.Errorf("calibrated stress defaults = %d permille, %d bp, want 1500 and 500", b.CalibratedStressMultiplierPermille, b.CalibratedStressFloorBP)
	}
	if d.Coverage.StressDropBP != 1500 {
		t.Errorf("coverage.stress_drop_bp = %d, the 15%% sensitivity, want 1500", d.Coverage.StressDropBP)
	}
	bad := []struct {
		name   string
		mutate func(*config.Config)
		want   string
	}{
		{"zero multiplier", func(c *config.Config) { c.Backtest.CalibratedStressMultiplierPermille = 0 }, "calibrated_stress_multiplier_permille"},
		{"zero floor", func(c *config.Config) { c.Backtest.CalibratedStressFloorBP = 0 }, "calibrated_stress_floor_bp"},
		{"floor at 100%", func(c *config.Config) { c.Backtest.CalibratedStressFloorBP = 10000 }, "calibrated_stress_floor_bp"},
	}
	for _, tc := range bad {
		c := config.Default()
		tc.mutate(&c)
		err := c.Validate()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v does not mention %q", tc.name, err, tc.want)
		}
	}
	c, err := config.ParseBytes([]byte("backtest:\n  calibrated_stress_multiplier_permille: 2000\n  calibrated_stress_floor_bp: 300\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Backtest.CalibratedStressMultiplierPermille != 2000 || c.Backtest.CalibratedStressFloorBP != 300 {
		t.Errorf("parsed %+v", c.Backtest)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "configs", "liqfacility.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"calibrated_stress_multiplier_permille", "calibrated_stress_floor_bp"} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("configs/liqfacility.example.yaml does not document %s", key)
		}
	}
}
