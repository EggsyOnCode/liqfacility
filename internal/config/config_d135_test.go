package config_test

import (
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

// D-135: the benchmark's discount cap is backtest.stress_discount_cap_bp, default 1000 bp; the production default
// liquidation.default_discount_cap_bp stays 5000.
func TestD135_StressDiscountCapDefaultsTo1000AndLeavesProductionAlone(t *testing.T) {
	c := config.Default()
	if c.Backtest.StressDiscountCapBP != 1000 {
		t.Errorf("backtest.stress_discount_cap_bp = %d, want 1000", c.Backtest.StressDiscountCapBP)
	}
	if c.Liquidation.DefaultDiscountCapBP != 5000 {
		t.Errorf("liquidation.default_discount_cap_bp = %d, want 5000 (unchanged)", c.Liquidation.DefaultDiscountCapBP)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestD135_StressDiscountCapYAMLIsStrictAndValidated(t *testing.T) {
	c, err := config.ParseBytes([]byte("backtest:\n  stress_discount_cap_bp: 750\n"))
	if err != nil || c.Backtest.StressDiscountCapBP != 750 {
		t.Fatalf("parsed %d, %v, want 750", c.Backtest.StressDiscountCapBP, err)
	}
	for _, bad := range []string{"0", "-5", "10001"} {
		_, err := config.ParseBytes([]byte("backtest:\n  stress_discount_cap_bp: " + bad + "\n"))
		if err == nil || !strings.Contains(err.Error(), "backtest.stress_discount_cap_bp") {
			t.Errorf("stress_discount_cap_bp %s: err %v, want a validation error naming the key", bad, err)
		}
	}
	if _, err := config.ParseBytes([]byte("backtest:\n  stress_discount_cap: 1000\n")); err == nil {
		t.Error("an unknown key was accepted")
	}
}
