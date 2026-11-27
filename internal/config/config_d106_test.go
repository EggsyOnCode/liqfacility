package config_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

// D-106: validation rejects a market whose discount cap is >= 10000 - (LLTV - liquidation.target_buffer_bp).
// The market's LLTV is known for a RefVenue with a configured gate (lltv_boost is its liquidation threshold,
// D-110); a market without an entry in discount_cap_bp_by_market uses liquidation.default_discount_cap_bp.

func d106YAML(buffer int, capLine string, venueExtra string) []byte {
	return []byte(fmt.Sprintf(`liquidation:
  target_buffer_bp: %d
%sevm:
  venues:
    - id: v1
      kind: ref
      address: "0x00000000000000000000000000000000000000aa"
%s`, buffer, capLine, venueExtra))
}

const gate8000 = "      lltv_base: 7500\n      lltv_boost: 8000\n      min_coverage_bp: 10000\n"

func capMap(cap int) string {
	return fmt.Sprintf("  discount_cap_bp_by_market:\n    v1: %d\n", cap)
}

func TestD106_ConfigRejectsAMarketCapAtOrAboveOneMinusTheTarget(t *testing.T) {
	cases := []struct {
		buffer, cap int
		ok          bool
	}{
		{500, 2499, true}, // bound 10000 - (8000 - 500) = 2500
		{500, 2500, false},
		{500, 4000, false},
		{0, 1999, true}, // bound 2000
		{0, 2000, false},
		{1000, 2999, true}, // bound 3000
		{1000, 3000, false},
	}
	for _, c := range cases {
		_, err := config.ParseBytes(d106YAML(c.buffer, capMap(c.cap), gate8000))
		if c.ok && err != nil {
			t.Errorf("buffer %d cap %d rejected: %v", c.buffer, c.cap, err)
		}
		if !c.ok {
			if err == nil {
				t.Errorf("buffer %d cap %d accepted, want a rejection", c.buffer, c.cap)
				continue
			}
			if !strings.Contains(err.Error(), "discount_cap_bp_by_market[v1]") {
				t.Errorf("buffer %d cap %d: error %q must name liquidation.discount_cap_bp_by_market[v1]", c.buffer, c.cap, err)
			}
		}
	}
}

func TestD106_ConfigChecksTheDefaultCapForARefVenueWithoutAnEntry(t *testing.T) {
	// The default cap is 5000 bp: 5000 >= 2500 for LLTV 8000 with the default buffer 500.
	_, err := config.ParseBytes(d106YAML(500, "", gate8000))
	if err == nil || !strings.Contains(err.Error(), "v1") {
		t.Fatalf("err = %v, want a rejection naming the market v1", err)
	}
	if _, err := config.ParseBytes(d106YAML(500, "  default_discount_cap_bp: 2499\n", gate8000)); err != nil {
		t.Errorf("default cap 2499 rejected: %v", err)
	}
	if _, err := config.ParseBytes(d106YAML(500, "  default_discount_cap_bp: 2500\n", gate8000)); err == nil {
		t.Error("default cap 2500 accepted")
	}
}

func TestD106_ConfigDoesNotCheckVenuesWhoseLLTVItDoesNotKnow(t *testing.T) {
	// A ref venue without gate keys and a morpho venue carry no LLTV in the file: nothing to check, defaults stay valid.
	if _, err := config.ParseBytes(d106YAML(500, "", "")); err != nil {
		t.Errorf("ref venue without gate keys rejected: %v", err)
	}
	if err := config.Default().Validate(); err != nil {
		t.Errorf("defaults rejected: %v", err)
	}
	morpho := `evm:
  venues:
    - id: m1
      kind: morpho
      address: "0x00000000000000000000000000000000000000bb"
`
	if _, err := config.ParseBytes([]byte(morpho)); err != nil {
		t.Errorf("morpho venue rejected: %v", err)
	}
}

func TestD106_ConfigChecksEveryRefVenueAndNamesTheOffender(t *testing.T) {
	y := `liquidation:
  discount_cap_bp_by_market:
    v1: 1000
    v2: 3000
evm:
  venues:
    - id: v1
      kind: ref
      address: "0x00000000000000000000000000000000000000aa"
      lltv_base: 7500
      lltv_boost: 8000
      min_coverage_bp: 10000
    - id: v2
      kind: ref
      address: "0x00000000000000000000000000000000000000bb"
      lltv_base: 7500
      lltv_boost: 8000
      min_coverage_bp: 10000
`
	_, err := config.ParseBytes([]byte(y))
	if err == nil {
		t.Fatal("v2's cap 3000 >= 2500 accepted")
	}
	if !strings.Contains(err.Error(), "v2") || strings.Contains(err.Error(), "discount_cap_bp_by_market[v1]") {
		t.Errorf("error %q must name v2 and not v1", err)
	}
}
