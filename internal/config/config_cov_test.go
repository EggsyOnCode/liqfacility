package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
)

func TestFR_COV_11_DefaultsAndTheMaxBPPin(t *testing.T) {
	c := config.Default().Coverage
	if c.StressDropBP != 1500 || c.MinRatioBP != 10000 || c.PublishInterval != 15*time.Minute || c.ValidUntilMargin != 30*time.Minute {
		t.Errorf("coverage defaults = %+v", c)
	}
	if err := config.Default().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
	if coverage.MaxBP != 1_000_000 {
		t.Errorf("coverage.MaxBP = %d, want 1000000", coverage.MaxBP)
	}
	// min_ratio_bp at MaxBP is accepted, one above is rejected: pins config's copy to coverage.MaxBP.
	if _, err := config.ParseBytes([]byte("coverage:\n  min_ratio_bp: 1000000\n")); err != nil {
		t.Errorf("min_ratio_bp = MaxBP rejected: %v", err)
	}
}

func TestFR_COV_11_ValidationRejectsBadCoverageKeys(t *testing.T) {
	cases := map[string]string{
		"coverage.stress_drop_bp":     "coverage:\n  stress_drop_bp: 0\n",
		"coverage.stress_drop_bp ":    "coverage:\n  stress_drop_bp: 10000\n",
		"coverage.min_ratio_bp":       "coverage:\n  min_ratio_bp: 1000001\n",
		"coverage.min_ratio_bp ":      "coverage:\n  min_ratio_bp: -1\n",
		"coverage.publish_interval":   "coverage:\n  publish_interval: 0s\n",
		"coverage.valid_until_margin": "coverage:\n  valid_until_margin: -1m\n",
	}
	for key, y := range cases {
		_, err := config.ParseBytes([]byte(y))
		if err == nil || !strings.Contains(err.Error(), strings.TrimSpace(key)) {
			t.Errorf("%q: err = %v, want a rejection naming %s", y, err, key)
		}
	}
	for _, y := range []string{"coverage:\n  stress_drop_bp: 1\n", "coverage:\n  stress_drop_bp: 9999\n", "coverage:\n  min_ratio_bp: 0\n"} {
		if _, err := config.ParseBytes([]byte(y)); err != nil {
			t.Errorf("%q rejected: %v", y, err)
		}
	}
}

func TestFR_COV_11_UnknownCoverageKeyIsRejected(t *testing.T) {
	if _, err := config.ParseBytes([]byte("coverage:\n  stress_drop: 1500\n")); err == nil {
		t.Error("unknown coverage key accepted")
	}
}

const venueYAML = `evm:
  venues:
    - id: v1
      kind: %s
      address: "0x00000000000000000000000000000000000000aa"
%s`

// capFor adds a discount cap that leaves room for the target (D-106: cap < 10000 - (LLTV - buffer)) to a venue config.
func capFor(b []byte) []byte {
	return append([]byte("liquidation:\n  default_discount_cap_bp: 1000\n"), b...)
}

func venueCfg(kind, extra string) []byte {
	return []byte(strings.Replace(strings.Replace(venueYAML, "%s", kind, 1), "%s", extra, 1))
}

func TestFR_COV_11_RefVenueGateKeysValidate(t *testing.T) {
	ok := "      lltv_base: 7500\n      lltv_boost: 8000\n      min_coverage_bp: 10000\n"
	c, err := config.ParseBytes(capFor(venueCfg("ref", ok)))
	if err != nil {
		t.Fatalf("valid gate rejected: %v", err)
	}
	v := c.EVM.Venues[0]
	if v.LLTVBase != 7500 || v.LLTVBoost != 8000 || v.MinCoverageBP != 10000 {
		t.Errorf("venue = %+v", v)
	}
	if _, err := config.ParseBytes(venueCfg("ref", "")); err != nil {
		t.Errorf("unconfigured gate rejected: %v", err)
	}
	if _, err := config.ParseBytes(capFor(venueCfg("ref", "      lltv_base: 8000\n      lltv_boost: 8000\n      min_coverage_bp: 1000000\n"))); err != nil {
		t.Errorf("base == boost and min == MaxBP rejected: %v", err)
	}
	bad := map[string]string{
		"lltv_base":       "      lltv_base: 8001\n      lltv_boost: 8000\n      min_coverage_bp: 10000\n",
		"lltv_boost":      "      lltv_base: 7500\n      lltv_boost: 10000\n      min_coverage_bp: 10000\n",
		"min_coverage_bp": "      lltv_base: 7500\n      lltv_boost: 8000\n      min_coverage_bp: 1000001\n",
	}
	for key, extra := range bad {
		if _, err := config.ParseBytes(venueCfg("ref", extra)); err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("%s: err = %v, want a rejection", key, err)
		}
	}
	if _, err := config.ParseBytes(venueCfg("morpho", ok)); err == nil {
		t.Error("gate keys on a morpho venue accepted (FR-COV-10)")
	}
}
