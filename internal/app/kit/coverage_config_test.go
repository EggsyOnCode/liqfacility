package kit_test

import (
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func coverageOn() kit.Config {
	c := apptest.DefaultConfig()
	apptest.CoverageConfig(&c)
	return c
}

func TestFR_COV_11_KitConfigAcceptsTheStandardCoverageSettingsAndTheBoundaries(t *testing.T) {
	if err := coverageOn().Validate(); err != nil {
		t.Fatalf("standard coverage config rejected: %v", err)
	}
	for _, drop := range []int{1, 9999} {
		c := coverageOn()
		c.CoverageStressDropBP = drop
		if err := c.Validate(); err != nil {
			t.Errorf("stress drop %d rejected: %v", drop, err)
		}
	}
	off := apptest.DefaultConfig() // publish interval zero: coverage off, the other keys are not looked at
	off.CoverageStressDropBP, off.CoverageValidUntilMargin = 0, 0
	if err := off.Validate(); err != nil {
		t.Errorf("coverage off rejected: %v", err)
	}
}

func TestFR_COV_11_KitConfigRejectsBadCoverageSettings(t *testing.T) {
	bad := map[string]func(c *kit.Config){
		"stress drop 0":     func(c *kit.Config) { c.CoverageStressDropBP = 0 },
		"stress drop 10000": func(c *kit.Config) { c.CoverageStressDropBP = 10000 },
		"stress drop -1":    func(c *kit.Config) { c.CoverageStressDropBP = -1 },
		"margin zero":       func(c *kit.Config) { c.CoverageValidUntilMargin = 0 },
		"margin negative":   func(c *kit.Config) { c.CoverageValidUntilMargin = -time.Minute },
		"interval negative": func(c *kit.Config) { c.CoveragePublishInterval = -time.Minute },
	}
	for name, mut := range bad {
		c := coverageOn()
		mut(&c)
		err := c.Validate()
		apptest.WantErr(t, err, shared.ErrInvalidValue)
		if err != nil && !strings.Contains(strings.ToLower(err.Error()), "coverage") {
			t.Errorf("%s: the error must name coverage: %v", name, err)
		}
	}
}

// D-106: T = LLTV - buffer; a market whose discount cap d does not leave T < 1 - d, that is
// cap >= 10000 - (LLTV - buffer), is rejected.
func TestD106_KitConfigRejectsAMarketWhoseDiscountCapLeavesNoRoom(t *testing.T) {
	mk := func(lltv, buffer, cap int) kit.Config {
		c := apptest.DefaultConfig()
		c.TargetBufferBP = buffer
		c.LiquidationLTVBPByMarket = map[string]int{"venue-1": lltv}
		c.DiscountCapBPByMarket = map[string]int{"venue-1": cap}
		return c
	}
	cases := []struct {
		lltv, buffer, cap int
		ok                bool
	}{
		{8000, 500, 2499, true}, // bound 10000 - 7500 = 2500
		{8000, 500, 2500, false},
		{8000, 500, 9000, false},
		{8000, 0, 1999, true}, // bound 2000
		{8000, 0, 2000, false},
		{8000, 1000, 2999, true}, // bound 3000
		{8000, 1000, 3000, false},
		{9500, 500, 999, true}, // bound 10000 - 9000 = 1000
		{9500, 500, 1000, false},
	}
	for _, c := range cases {
		err := mk(c.lltv, c.buffer, c.cap).Validate()
		if c.ok && err != nil {
			t.Errorf("lltv %d buffer %d cap %d rejected: %v", c.lltv, c.buffer, c.cap, err)
		}
		if !c.ok {
			apptest.WantErr(t, err, shared.ErrInvalidValue)
			if err != nil && !strings.Contains(err.Error(), "venue-1") {
				t.Errorf("lltv %d buffer %d cap %d: the error must name the market: %v", c.lltv, c.buffer, c.cap, err)
			}
		}
	}
}

func TestD106_KitConfigChecksTheDefaultCapForAMarketWithoutAnEntryAndSkipsMarketsWithoutALLTV(t *testing.T) {
	c := apptest.DefaultConfig() // default cap 5000
	c.TargetBufferBP = 500
	c.LiquidationLTVBPByMarket = map[string]int{"venue-9": 8000}
	apptest.WantErr(t, c.Validate(), shared.ErrInvalidValue) // 5000 >= 2500
	c.DefaultDiscountCapBP = 2499
	if err := c.Validate(); err != nil {
		t.Errorf("default cap 2499 rejected: %v", err)
	}
	none := apptest.DefaultConfig() // no market with a configured threshold: nothing to check
	if err := none.Validate(); err != nil {
		t.Errorf("default config rejected: %v", err)
	}
}
