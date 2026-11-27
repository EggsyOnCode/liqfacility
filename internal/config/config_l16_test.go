package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

func TestD95_DefaultTargetBufferIs500AndDefaultsStayValid(t *testing.T) {
	c := config.Default()
	if c.Liquidation.TargetBufferBP != 500 {
		t.Errorf("liquidation.target_buffer_bp = %d, want 500 (D-95)", c.Liquidation.TargetBufferBP)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestD94_DefaultHedgeCostSweepIs0_50_150(t *testing.T) {
	if got, want := config.Default().Backtest.HedgeCostSweepBP, []int{0, 50, 150}; !reflect.DeepEqual(got, want) {
		t.Errorf("backtest.hedge_cost_sweep_bp = %v, want %v", got, want)
	}
}

func TestD98_DefaultLLTVSweepIs60To85WithThousandBPSpread(t *testing.T) {
	b := config.Default().Backtest
	if want := []int{6000, 7000, 7500, 8000, 8500}; !reflect.DeepEqual(b.LLTVSweepBP, want) {
		t.Errorf("backtest.lltv_sweep_bp = %v, want %v", b.LLTVSweepBP, want)
	}
	if b.LLTVSweepSpreadBP != 1000 {
		t.Errorf("backtest.lltv_sweep_spread_bp = %d, want 1000", b.LLTVSweepSpreadBP)
	}
}

func TestD95_D94_D98_ValidationRejectsBadValues(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config.Config)
		want   string
	}{
		{"negative buffer", func(c *config.Config) { c.Liquidation.TargetBufferBP = -1 }, "target_buffer_bp"},
		{"buffer above 100%", func(c *config.Config) { c.Liquidation.TargetBufferBP = 10001 }, "target_buffer_bp"},
		{"empty hedge sweep", func(c *config.Config) { c.Backtest.HedgeCostSweepBP = nil }, "hedge_cost_sweep_bp"},
		{"negative hedge", func(c *config.Config) { c.Backtest.HedgeCostSweepBP = []int{0, -5} }, "hedge_cost_sweep_bp[1]"},
		{"hedge above 100%", func(c *config.Config) { c.Backtest.HedgeCostSweepBP = []int{10001} }, "hedge_cost_sweep_bp[0]"},
		{"empty lltv sweep", func(c *config.Config) { c.Backtest.LLTVSweepBP = nil }, "lltv_sweep_bp"},
		{"zero lltv", func(c *config.Config) { c.Backtest.LLTVSweepBP = []int{0} }, "lltv_sweep_bp[0]"},
		{"lltv above 100%", func(c *config.Config) { c.Backtest.LLTVSweepBP = []int{6000, 10001} }, "lltv_sweep_bp[1]"},
		{"zero spread", func(c *config.Config) { c.Backtest.LLTVSweepSpreadBP = 0 }, "lltv_sweep_spread_bp"},
		{"spread reaches the lowest lltv", func(c *config.Config) { c.Backtest.LLTVSweepSpreadBP = 6000 }, "lltv_sweep_spread_bp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic: %v", r)
				}
			}()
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

func TestD95_YAMLOverridesTheTargetBufferAndSweeps(t *testing.T) {
	c, err := config.ParseBytes([]byte("liquidation:\n  target_buffer_bp: 300\nbacktest:\n  hedge_cost_sweep_bp: [0, 25]\n  lltv_sweep_bp: [7000]\n  lltv_sweep_spread_bp: 500\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Liquidation.TargetBufferBP != 300 || !reflect.DeepEqual(c.Backtest.HedgeCostSweepBP, []int{0, 25}) ||
		!reflect.DeepEqual(c.Backtest.LLTVSweepBP, []int{7000}) || c.Backtest.LLTVSweepSpreadBP != 500 {
		t.Fatalf("parsed %+v / %+v", c.Liquidation, c.Backtest)
	}
}

func TestD95_ExampleConfigDocumentsTheNewKeys(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "configs", "liqfacility.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"target_buffer_bp", "hedge_cost_sweep_bp", "lltv_sweep_bp", "lltv_sweep_spread_bp"} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("configs/liqfacility.example.yaml does not document %s", key)
		}
	}
}
