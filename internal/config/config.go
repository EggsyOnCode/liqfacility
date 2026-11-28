package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the one typed configuration of the Committed Liquidation Capacity
// Facility (NFR-11, D-04). Every tunable named in the SRS and in decisions
// D-01..D-43 is declared here with a default. Fractions are integer basis
// points or permille; the configuration contains no floating-point values
// (NFR-03).
type Config struct {
	// Assets is the asset universe the facility serves (D-52, D-66); the default
	// adapter of ports.AssetUniverse reads it. An empty list serves no asset.
	Assets        []AssetConfig `yaml:"assets"`
	Market        Market        `yaml:"market"`
	Capacity      Capacity      `yaml:"capacity"`
	Pricing       Pricing       `yaml:"pricing"`
	Liquidation   Liquidation   `yaml:"liquidation"`
	Coverage      Coverage      `yaml:"coverage"`
	Auction       Auction       `yaml:"auction"`
	Settlement    Settlement    `yaml:"settlement"`
	PhaseOracle   PhaseOracle   `yaml:"phase_oracle"`
	EVM           EVM           `yaml:"evm"`
	Concurrency   Concurrency   `yaml:"concurrency"`
	Scheduler     Scheduler     `yaml:"scheduler"`
	HTTP          HTTP          `yaml:"http"`
	Auth          Auth          `yaml:"auth"`
	Observability Observability `yaml:"observability"`
	Backtest      Backtest      `yaml:"backtest"`
}

// AssetConfig names one served asset; it builds a shared.AssetID (D-66).
type AssetConfig struct {
	// Symbol is the token symbol, for example "NVDAx".
	Symbol string `yaml:"symbol"`
	// Chain is the chain name, for example "base".
	Chain string `yaml:"chain"`
	// Address is the token address on that chain.
	Address string `yaml:"address"`
}

// Market configures the reference market schedule (FR-MKT, D-05..D-11).
type Market struct {
	// Timezone is the IANA zone in which the reference market schedule is
	// computed (D-06).
	Timezone string `yaml:"timezone"`
	// CalendarFile is the versioned NYSE calendar YAML (D-05).
	CalendarFile string `yaml:"calendar_file"`
	// ReopeningAuctionDuration is the length of the Reopening market phase and
	// of the reopening auction collection period (D-07, FR-AUC-02).
	ReopeningAuctionDuration time.Duration `yaml:"reopening_auction_duration"`
}

// Capacity configures capacity windows and commitments (FR-COM, I3).
type Capacity struct {
	// ReservationTTL releases a reservation not consumed in time (FR-COM-07).
	ReservationTTL time.Duration `yaml:"reservation_ttl"`
	// MaxWindow is the longest permitted capacity window (FR-COM-02).
	MaxWindow time.Duration `yaml:"max_window"`
	// LeadTime is the minimum time between posting and window start (FR-COM-02).
	LeadTime time.Duration `yaml:"lead_time"`
	// MinDiscountBP and MaxDiscountBP bound a commitment's discount factor (FR-COM-02).
	MinDiscountBP int `yaml:"min_discount_bp"`
	MaxDiscountBP int `yaml:"max_discount_bp"`
	// StressMarginBP raises the latest reference price to the stress reference
	// price used by invariant I3 (D-16).
	StressMarginBP int `yaml:"stress_margin_bp"`
	// StressMarginBPByAsset overrides StressMarginBP per asset symbol (section 12.2).
	StressMarginBPByAsset map[string]int `yaml:"stress_margin_bp_by_asset"`
}

// Pricing configures reference price handling (FR-LIQ-05, D-16).
type Pricing struct {
	// StalenessLimit is the oldest acceptable reference price (FR-LIQ-05).
	StalenessLimit time.Duration `yaml:"staleness_limit"`
}

// Liquidation configures the liquidation queue and fill checks (FR-LIQ, D-27).
type Liquidation struct {
	// EligibilitySlot is the width of the eligibility-time slot that orders the
	// liquidation queue before the sequence number breaks ties (I5).
	EligibilitySlot time.Duration `yaml:"eligibility_slot"`
	// DefaultDiscountCapBP is the per-market discount cap applied when a market
	// has no entry in DiscountCapBPByMarket (D-27).
	DefaultDiscountCapBP int `yaml:"default_discount_cap_bp"`
	// DiscountCapBPByMarket maps a venue market ID to its discount cap; a
	// Morpho cap is at most 1 - LLTV (D-27).
	DiscountCapBPByMarket map[string]int `yaml:"discount_cap_bp_by_market"`
	// UnderwaterLTVBP is the LTV at or above which a position is underwater and
	// the fill-time health check lets a fill cap the loss (D-27, FR-LIQ-14).
	UnderwaterLTVBP int `yaml:"underwater_ltv_bp"`
	// TargetBufferBP is the buffer below the LLTV that a fill restores the
	// position to: LTV (LLTV - TargetBufferBP), default 500 (D-95, FR-LIQ-16).
	TargetBufferBP int `yaml:"target_buffer_bp"`
}

// Coverage configures the coverage rule and its publication (FR-COV-11, D-107).
type Coverage struct {
	// StressDropBP is the stress drop applied to the reference price, in [1, 9999]:
	// default 1500 (FR-COV-02).
	StressDropBP int `yaml:"stress_drop_bp"`
	// MinRatioBP is the minimum coverage that unlocks a RefVenue's boost LLTV: default
	// 10000, at most coverage.MaxBP (FR-COV-08). Deployed per market as min_coverage_bp.
	MinRatioBP int `yaml:"min_ratio_bp"`
	// PublishInterval is the period of interval publications, aligned to multiples
	// since the Unix epoch: default 15m (FR-COV-05).
	PublishInterval time.Duration `yaml:"publish_interval"`
	// ValidUntilMargin is added to PublishInterval to form a value's validity:
	// default 30m (FR-COV-06).
	ValidUntilMargin time.Duration `yaml:"valid_until_margin"`
}

// Auction configures the reopening auction (FR-AUC).
type Auction struct {
	// Duration is the bid collection period (FR-AUC-02, D-07).
	Duration time.Duration `yaml:"duration"`
	// IndicativeInterval is how often an indicative clearing price is published (FR-AUC-02).
	IndicativeInterval time.Duration `yaml:"indicative_interval"`
	// ShortfallTiebreak enables the shortfall tie-break feature flag.
	ShortfallTiebreak bool `yaml:"shortfall_tiebreak"`
}

// Settlement configures fill settlement (FR-LIQ-13, D-23, D-61).
type Settlement struct {
	// MaxRetries is N, the failed settlement retries before the reservation is
	// released and the request requeued at the head (D-23). A leg makes at most
	// 1 + MaxRetries attempts.
	MaxRetries int `yaml:"max_retries"`
	// RetryBackoff is the fixed delay between settlement attempts of one leg. The
	// next attempt is due this long after the failed one and is made by the first
	// scheduler Tick at or after that instant, so the effective delay is rounded
	// up to the tick interval (D-61).
	RetryBackoff time.Duration `yaml:"retry_backoff"`
}

// PhaseOracle configures market phase publication (D-25).
type PhaseOracle struct {
	// ValidUntilMargin is added to the next scheduled transition to form the
	// validUntil of a published phase; after expiry the phase reads Open.
	ValidUntilMargin time.Duration `yaml:"valid_until_margin"`
}

// VenueKind says which contract family an evm venue is (D-22, D-48).
type VenueKind string

// The permitted venue kinds.
const (
	// VenueKindRef is a RefVenue; fills go through FacilityEscrow.settleFill.
	VenueKindRef VenueKind = "ref"
	// VenueKindMorpho is a MorphoClosedMarketAdapter.
	VenueKindMorpho VenueKind = "morpho"
)

// EVMProvider maps a provider ID to its address and signing key (D-64). The
// evm adapter signs Deposit and Withdraw with this key (MVP sandbox custody).
type EVMProvider struct {
	// ID is the provider ID.
	ID string `yaml:"id"`
	// Address is the provider's on-chain address.
	Address string `yaml:"address"`
	// SignerKeyEnv names the environment variable holding the provider's private
	// key. The key itself is never written to the config file or the repository.
	SignerKeyEnv string `yaml:"signer_key_env"`
}

// EVMVenue maps a venue ID to its contract (D-64).
type EVMVenue struct {
	// ID is the venue ID carried on SettlementInstruction.VenueID.
	ID string `yaml:"id"`
	// Kind is the contract family.
	Kind VenueKind `yaml:"kind"`
	// Address is the venue contract: the RefVenue or the Morpho adapter.
	Address string `yaml:"address"`
	// LLTVBase is a ref venue's base LLTV in basis points: the LTV ceiling for new
	// borrowing while coverage is invalid or below MinCoverageBP (FR-COV-08, D-107).
	// Zero together with LLTVBoost and MinCoverageBP means "not configured".
	LLTVBase int `yaml:"lltv_base"`
	// LLTVBoost is a ref venue's boost LLTV in basis points: the liquidation
	// threshold and the ceiling while coverage is sufficient. LLTVBase <= LLTVBoost < 10000.
	LLTVBoost int `yaml:"lltv_boost"`
	// MinCoverageBP is the coverage that unlocks LLTVBoost, at most 1 000 000
	// (coverage.MaxBP).
	MinCoverageBP int `yaml:"min_coverage_bp"`
}

// EVM configures the evm adapters and the driving watcher (D-26, D-64).
type EVM struct {
	// EscrowAddress is the FacilityEscrow contract.
	EscrowAddress string `yaml:"escrow_address"`
	// StablecoinAddress is the settlement stablecoin (USDC) contract.
	StablecoinAddress string `yaml:"stablecoin_address"`
	// PhaseOracleAddress is the one PhaseOracle shared by all venues (D-66).
	PhaseOracleAddress string `yaml:"phase_oracle_address"`
	// OperatorKeyEnv names the environment variable holding the operator key that
	// signs settleFill, lock, unlock and setPhase; the key is never in the file.
	OperatorKeyEnv string `yaml:"operator_key_env"`
	// Providers is the provider table; the evm adapter resolves ProviderID
	// through it. Assets need no table: AssetID carries the token address.
	Providers []EVMProvider `yaml:"providers"`
	// Venues is the venue table; the evm adapter resolves VenueID through it.
	Venues []EVMVenue `yaml:"venues"`
	// ChainID identifies the chain; 8453 is Base.
	ChainID uint64 `yaml:"chain_id"`
	// Confirmations is N, the blocks before the watcher acts (FR-LIQ-15).
	Confirmations int `yaml:"confirmations"`
	// PollInterval is the watcher's position poll period.
	PollInterval time.Duration `yaml:"poll_interval"`
}

// Concurrency configures optimistic concurrency (NFR-04).
type Concurrency struct {
	// MaxConflictRetries is how often a use case is retried on a version
	// conflict before it fails with ErrConflict.
	MaxConflictRetries int `yaml:"max_conflict_retries"`
}

// Scheduler configures the clock-driven scheduler (D-11).
type Scheduler struct {
	// TickInterval is the scheduler's wake-up period. The scheduler's progress is
	// persisted in ports.SchedulerStateRepo, not in a file (D-52).
	TickInterval time.Duration `yaml:"tick_interval"`
	// ReconciliationInterval is the period of the lock-ledger reconciliation job
	// (FR-ESC-04, D-58, D-66).
	ReconciliationInterval time.Duration `yaml:"reconciliation_interval"`
}

// HTTP configures the driving HTTP API (FR-API-01).
type HTTP struct {
	// Listen is the listen address.
	Listen string `yaml:"listen"`
	// ShutdownTimeout bounds graceful shutdown.
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

// APIKeyKind says whether an API key belongs to a capital provider or a lending venue (NFR-07).
type APIKeyKind string

// The permitted API key kinds.
const (
	APIKeyProvider APIKeyKind = "provider"
	APIKeyVenue    APIKeyKind = "venue"
)

// APIKey is a hashed API key bound to one provider or venue (D-43).
type APIKey struct {
	Kind APIKeyKind `yaml:"kind"`
	// Principal is the provider or venue ID the key may act for.
	Principal string `yaml:"principal"`
	// SHA256Hex is the lower-case hex SHA-256 of the secret; secrets are never stored.
	SHA256Hex string `yaml:"sha256_hex"`
}

// Auth configures API authentication (NFR-07, D-43).
type Auth struct {
	APIKeys []APIKey `yaml:"api_keys"`
}

// Observability configures logs, metrics and traces (NFR-10, D-43).
type Observability struct {
	// LogLevel is one of debug, info, warn, error.
	LogLevel string `yaml:"log_level"`
	// MetricsEnabled exposes Prometheus metrics.
	MetricsEnabled bool `yaml:"metrics_enabled"`
	// TracesStdout enables the OpenTelemetry stdout exporter.
	TracesStdout bool `yaml:"traces_stdout"`
}

// Backtest configures the benchmark and its baselines (FR-BT, FR-BL, D-33..D-36).
type Backtest struct {
	// ImpactSweepPermille lists price-impact multipliers in permille
	// (500, 1000, 2000 are 0.5x, 1x, 2x; D-33).
	ImpactSweepPermille []int `yaml:"impact_sweep_permille"`
	// StressThresholdBP is the Monday gap or perp drawdown that labels a
	// weekend stressed (D-35).
	StressThresholdBP int `yaml:"stress_threshold_bp"`
	// StressTopUpBP is the lower threshold used to top up the stressed set (D-35).
	StressTopUpBP int `yaml:"stress_top_up_bp"`
	// BaselineBParticipationBP is Baseline B's participation rate in the
	// underlying market's depth (D-34).
	BaselineBParticipationBP int `yaml:"baseline_b_participation_bp"`
	// PositionsFile is the positions input of D-36.
	PositionsFile string `yaml:"positions_file"`
	// LTV is the LTV distribution assigned to replayed positions (D-36).
	LTV LTVDistribution `yaml:"ltv"`
	// HedgeCostSweepBP lists the hedging costs, in basis points of seized value,
	// of the provider P&L sweep: default 0, 50, 150 (D-94, FR-BL-06).
	HedgeCostSweepBP []int `yaml:"hedge_cost_sweep_bp"`
	// LLTVSweepBP lists the liquidation LTVs of the LLTV sweep: default 6000,
	// 7000, 7500, 8000, 8500 (D-98, FR-BL-12).
	LLTVSweepBP []int `yaml:"lltv_sweep_bp"`
	// LLTVSweepSpreadBP is how far below each LLTV the position book starts:
	// default 1000 (D-98).
	LLTVSweepSpreadBP int `yaml:"lltv_sweep_spread_bp"`
	// LLTVBoostSweepBP lists the lltvBoost values of the benchmark grid: default 6000,
	// 7000, 7500, 8000, 8500 (FR-BL-14, D-108). The book of each is spread per
	// LLTVSweepSpreadBP.
	LLTVBoostSweepBP []int `yaml:"lltv_boost_sweep_bp"`
	// LLTVBaseBP is lltvBase of the grid, fixed across it: default 6000 (FR-BL-13, FR-BL-14).
	LLTVBaseBP int `yaml:"lltv_base_bp"`
	// CapacitySweepBP lists the committed capacity levels as basis points of the
	// asset's total collateral: default 500, 1000, 2500, 5000, 7500, 10000, 15000
	// (FR-BL-14, D-130; levels from 7500 are labelled capital-heavy).
	CapacitySweepBP []int `yaml:"capacity_sweep_bp"`
	// DiscountSweepBP lists the providers' discounts of the grid: default 200, 300, 500 (FR-BL-14).
	DiscountSweepBP []int `yaml:"discount_sweep_bp"`
	// CalibratedStressMultiplierPermille scales the worst observed downside closure move of an asset into its
	// calibrated stress drop: default 1500, 1.5x (D-130). Only the benchmark's D+coverage reads it; the production
	// coverage uses the scalar coverage.stress_drop_bp (D-130 (d)).
	CalibratedStressMultiplierPermille int `yaml:"calibrated_stress_multiplier_permille"`
	// CalibratedStressFloorBP floors the calibrated stress drop: default 500 (D-130).
	CalibratedStressFloorBP int `yaml:"calibrated_stress_floor_bp"`
	// StressDiscountCapBP is the discount cap of the benchmark's markets: default 1000 (D-135), clipped per market by D-106
	// (below 10000 - (lltvBoost - liquidation.target_buffer_bp)). It sizes D+coverage's stress sale (FR-COV-02) and the
	// analytic required capacity. The production liquidation.default_discount_cap_bp is unchanged.
	StressDiscountCapBP int `yaml:"stress_discount_cap_bp"`
}

// LTVDistribution spreads replayed positions evenly across Buckets LTVs from
// StartBP up to EndBP (D-36).
type LTVDistribution struct {
	StartBP int `yaml:"start_bp"`
	// EndBP is the top of the range; 0 means each market's maximum LTV.
	EndBP   int `yaml:"end_bp"`
	Buckets int `yaml:"buckets"`
	// SensitivityStartBPs lists alternative StartBP values for the sensitivity run.
	SensitivityStartBPs []int `yaml:"sensitivity_start_bps"`
}

// Default returns the configuration with every default of the SRS and decisions applied.
func Default() Config {
	return Config{
		Market: Market{
			Timezone:                 "America/New_York",
			CalendarFile:             "testdata/calendars/nyse.yaml",
			ReopeningAuctionDuration: 15 * time.Minute,
		},
		Capacity: Capacity{
			ReservationTTL: 15 * time.Minute,
			MaxWindow:      120 * time.Hour,
			LeadTime:       time.Hour,
			MinDiscountBP:  1,
			MaxDiscountBP:  5000,
			StressMarginBP: 2000,
		},
		Pricing: Pricing{StalenessLimit: 60 * time.Second},
		Liquidation: Liquidation{
			EligibilitySlot:      60 * time.Second,
			DefaultDiscountCapBP: 5000,
			UnderwaterLTVBP:      10000,
			TargetBufferBP:       500,
		},
		Coverage: Coverage{
			StressDropBP:     1500,
			MinRatioBP:       10000,
			PublishInterval:  15 * time.Minute,
			ValidUntilMargin: 30 * time.Minute,
		},
		Auction: Auction{
			Duration:           15 * time.Minute,
			IndicativeInterval: 30 * time.Second,
			ShortfallTiebreak:  false,
		},
		Settlement:  Settlement{MaxRetries: 3, RetryBackoff: 2 * time.Second},
		PhaseOracle: PhaseOracle{ValidUntilMargin: 5 * time.Minute},
		EVM:         EVM{ChainID: 8453, Confirmations: 10, PollInterval: 2 * time.Second},
		Concurrency: Concurrency{MaxConflictRetries: 3},
		Scheduler:   Scheduler{TickInterval: time.Second, ReconciliationInterval: 5 * time.Minute},
		HTTP:        HTTP{Listen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second},
		Observability: Observability{
			LogLevel:       "info",
			MetricsEnabled: true,
			TracesStdout:   false,
		},
		Backtest: Backtest{
			ImpactSweepPermille:      []int{500, 1000, 2000},
			StressThresholdBP:        500,
			StressTopUpBP:            300,
			BaselineBParticipationBP: 1000,
			PositionsFile:            "testdata/weekends/positions.yaml",
			HedgeCostSweepBP:         []int{0, 50, 150},
			LLTVSweepBP:              []int{6000, 7000, 7500, 8000, 8500},
			LLTVSweepSpreadBP:        1000,
			LLTVBoostSweepBP:         []int{6000, 7000, 7500, 8000, 8500},
			LLTVBaseBP:               6000,
			CapacitySweepBP:          []int{500, 1000, 2500, 5000, 7500, 10000, 15000},
			DiscountSweepBP:          []int{200, 300, 500},

			CalibratedStressMultiplierPermille: 1500,
			CalibratedStressFloorBP:            500,
			StressDiscountCapBP:                1000,
			LTV: LTVDistribution{
				StartBP:             5000,
				EndBP:               0,
				Buckets:             5,
				SensitivityStartBPs: []int{3000, 5000, 7000},
			},
		},
	}
}

// Parse decodes YAML over the defaults. Unknown keys are an error (D-04). The
// result is validated.
func Parse(r io.Reader) (Config, error) {
	cfg := Default()
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config: decode: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// ParseBytes is Parse over a byte slice.
func ParseBytes(b []byte) (Config, error) { return Parse(bytes.NewReader(b)) }

// Load reads, strictly decodes and validates the YAML file at path.
func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	defer func() { _ = f.Close() }()
	return Parse(f)
}
