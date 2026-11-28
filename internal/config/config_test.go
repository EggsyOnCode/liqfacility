package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

func TestNFR_11_DefaultsAreValid(t *testing.T) {
	if err := config.Default().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestNFR_11_DefaultsMatchSRS(t *testing.T) {
	c := config.Default()
	checks := []struct {
		name      string
		got, want any
	}{
		{"reservation ttl FR-COM-07", c.Capacity.ReservationTTL, 15 * time.Minute},
		{"staleness FR-LIQ-05", c.Pricing.StalenessLimit, 60 * time.Second},
		{"lead time FR-COM-02", c.Capacity.LeadTime, time.Hour},
		{"max window", c.Capacity.MaxWindow, 120 * time.Hour},
		{"auction duration FR-AUC-02", c.Auction.Duration, 15 * time.Minute},
		{"reopening phase D-07", c.Market.ReopeningAuctionDuration, 15 * time.Minute},
		{"indicative interval FR-AUC-02", c.Auction.IndicativeInterval, 30 * time.Second},
		{"stress margin I3", c.Capacity.StressMarginBP, 2000},
		{"eligibility slot", c.Liquidation.EligibilitySlot, 60 * time.Second},
		{"shortfall tiebreak flag", c.Auction.ShortfallTiebreak, false},
		{"watcher confirmations D-26", c.EVM.Confirmations, 10},
		{"conflict retries NFR-04", c.Concurrency.MaxConflictRetries, 3},
		{"stress threshold D-35", c.Backtest.StressThresholdBP, 500},
		{"stress top-up D-35", c.Backtest.StressTopUpBP, 300},
		{"impact sweep D-33", c.Backtest.ImpactSweepPermille, []int{500, 1000, 2000}},
		{"min discount FR-COM-02", c.Capacity.MinDiscountBP, 1},
		{"max discount FR-COM-02", c.Capacity.MaxDiscountBP, 5000},
		{"ltv start D-36", c.Backtest.LTV.StartBP, 5000},
	}
	for _, tc := range checks {
		if !reflect.DeepEqual(tc.got, tc.want) {
			t.Errorf("%s: got %v want %v", tc.name, tc.got, tc.want)
		}
	}
}

func TestNFR_11_EmptyFileYieldsDefaults(t *testing.T) {
	got, err := config.ParseBytes(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, config.Default()) {
		t.Fatal("empty config differs from defaults")
	}
}

func TestNFR_11_YAMLOverridesDefaults(t *testing.T) {
	got, err := config.ParseBytes([]byte("capacity:\n  reservation_ttl: 5m\n  stress_margin_bp_by_asset: {TSLA: 3000}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Capacity.ReservationTTL != 5*time.Minute {
		t.Errorf("ttl = %s", got.Capacity.ReservationTTL)
	}
	if got.Capacity.StressMarginBPByAsset["TSLA"] != 3000 {
		t.Errorf("per-asset margin not applied")
	}
	if got.Pricing.StalenessLimit != 60*time.Second {
		t.Errorf("untouched default lost: %s", got.Pricing.StalenessLimit)
	}
}

func TestNFR_11_UnknownKeysAreAnError(t *testing.T) {
	for _, doc := range []string{
		"bogus: 1\n",
		"capacity:\n  reservation_ttl_typo: 5m\n",
	} {
		if _, err := config.ParseBytes([]byte(doc)); err == nil {
			t.Errorf("accepted unknown key in %q", doc)
		}
	}
}

func TestNFR_11_MalformedValuesAreAnError(t *testing.T) {
	if _, err := config.ParseBytes([]byte("capacity:\n  reservation_ttl: soon\n")); err == nil {
		t.Fatal("accepted malformed duration")
	}
}

func TestNFR_11_ValidationRejectsBadValues(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config.Config)
		want   string
	}{
		{"zero ttl", func(c *config.Config) { c.Capacity.ReservationTTL = 0 }, "reservation_ttl"},
		{"zero staleness", func(c *config.Config) { c.Pricing.StalenessLimit = 0 }, "staleness_limit"},
		{"negative lead", func(c *config.Config) { c.Capacity.LeadTime = -1 }, "lead_time"},
		{"discount range", func(c *config.Config) { c.Capacity.MaxDiscountBP = 10001 }, "max_discount_bp"},
		{"discount order", func(c *config.Config) { c.Capacity.MinDiscountBP = 6000 }, "exceeds max_discount_bp"},
		{"bad timezone", func(c *config.Config) { c.Market.Timezone = "Mars/Olympus" }, "timezone"},
		{"indicative above duration", func(c *config.Config) { c.Auction.IndicativeInterval = time.Hour }, "indicative_interval"},
		{"auction/phase mismatch", func(c *config.Config) { c.Auction.Duration = 20 * time.Minute }, "reopening_auction_duration"},
		{"negative retries", func(c *config.Config) { c.Settlement.MaxRetries = -1 }, "max_retries"},
		{"negative confirmations", func(c *config.Config) { c.EVM.Confirmations = -1 }, "confirmations"},
		{"zero chain", func(c *config.Config) { c.EVM.ChainID = 0 }, "chain_id"},
		{"negative conflict retries", func(c *config.Config) { c.Concurrency.MaxConflictRetries = -1 }, "max_conflict_retries"},
		{"bad log level", func(c *config.Config) { c.Observability.LogLevel = "loud" }, "log_level"},
		{"empty sweep", func(c *config.Config) { c.Backtest.ImpactSweepPermille = nil }, "impact_sweep_permille"},
		{"non-positive sweep", func(c *config.Config) { c.Backtest.ImpactSweepPermille = []int{0} }, "impact_sweep_permille[0]"},
		{"top-up above threshold", func(c *config.Config) { c.Backtest.StressTopUpBP = 600 }, "stress_top_up_bp"},
		{"ltv inverted", func(c *config.Config) { c.Backtest.LTV.StartBP = 9000; c.Backtest.LTV.EndBP = 8000 }, "end_bp"},
		{"ltv buckets", func(c *config.Config) { c.Backtest.LTV.Buckets = 0 }, "buckets"},
		{"bad api key kind", func(c *config.Config) {
			c.Auth.APIKeys = []config.APIKey{{Kind: "root", Principal: "p", SHA256Hex: strings.Repeat("a", 64)}}
		}, "kind"},
		{"bad api key hash", func(c *config.Config) {
			c.Auth.APIKeys = []config.APIKey{{Kind: config.APIKeyProvider, Principal: "p", SHA256Hex: "plaintext"}}
		}, "sha256_hex"},
		{"bad market cap", func(c *config.Config) {
			c.Liquidation.DiscountCapBPByMarket = map[string]int{"m1": 0}
		}, "discount_cap_bp_by_market[m1]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := config.Default()
			tc.mutate(&c)
			err := c.Validate()
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}

func TestNFR_11_ValidationReportsAllViolations(t *testing.T) {
	c := config.Default()
	c.Capacity.ReservationTTL = 0
	c.Pricing.StalenessLimit = 0
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "reservation_ttl") || !strings.Contains(err.Error(), "staleness_limit") {
		t.Fatalf("want both violations, got %v", err)
	}
}

func TestNFR_11_ParseRejectsInvalidConfig(t *testing.T) {
	if _, err := config.ParseBytes([]byte("pricing:\n  staleness_limit: 0s\n")); err == nil {
		t.Fatal("Parse accepted an invalid config")
	}
}

func TestNFR_11_ExampleConfigIsStrictAndMatchesDefaults(t *testing.T) {
	got, err := config.Load(filepath.Join("..", "..", "configs", "liqfacility.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := config.Default()
	// An empty YAML map decodes to a non-nil empty map; normalise for comparison.
	if len(got.Capacity.StressMarginBPByAsset) == 0 {
		got.Capacity.StressMarginBPByAsset = nil
	}
	if len(got.Liquidation.DiscountCapBPByMarket) == 0 {
		got.Liquidation.DiscountCapBPByMarket = nil
	}
	if len(got.Auth.APIKeys) == 0 {
		got.Auth.APIKeys = nil
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("example config drifted from defaults:\n got  %+v\n want %+v", got, want)
	}
}

func TestNFR_11_LoadMissingFile(t *testing.T) {
	if _, err := config.Load(filepath.Join(t.TempDir(), "absent.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestNFR_11_LoadFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(p, []byte("evm:\n  confirmations: 12\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.EVM.Confirmations != 12 {
		t.Fatalf("confirmations = %d", c.EVM.Confirmations)
	}
}
