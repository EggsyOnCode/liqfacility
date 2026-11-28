package config

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"time"
)

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Validate checks every tunable and returns all violations joined (NFR-11).
func (c Config) Validate() error {
	v := &validator{}
	v.validate(c)
	return errors.Join(v.errs...)
}

type validator struct{ errs []error }

func (v *validator) failf(format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf("config: "+format, args...))
}

func (v *validator) positive(name string, d time.Duration) {
	if d <= 0 {
		v.failf("%s must be positive, got %s", name, d)
	}
}

func (v *validator) bpRange(name string, n, lo, hi int) {
	if n < lo || n > hi {
		v.failf("%s must be in [%d, %d], got %d", name, lo, hi, n)
	}
}

func (v *validator) nonEmpty(name, s string) {
	if s == "" {
		v.failf("%s must not be empty", name)
	}
}

var evmAddress = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// address checks an optional EVM address: empty is allowed (simledger runs
// need none), a non-empty value must be 0x plus 40 hex digits.
func (v *validator) address(name, s string) {
	if s != "" && !evmAddress.MatchString(s) {
		v.failf("%s must be 0x followed by 40 hex digits, got %q", name, s)
	}
}

func (v *validator) validate(c Config) {
	seenAsset := map[string]bool{}
	for i, a := range c.Assets {
		p := fmt.Sprintf("assets[%d]", i)
		v.nonEmpty(p+".symbol", a.Symbol)
		v.nonEmpty(p+".chain", a.Chain)
		v.nonEmpty(p+".address", a.Address)
		k := a.Symbol + "@" + a.Chain + ":" + a.Address
		if seenAsset[k] {
			v.failf("%s duplicates asset %s", p, k)
		}
		seenAsset[k] = true
	}

	v.nonEmpty("market.timezone", c.Market.Timezone)
	if c.Market.Timezone != "" {
		if _, err := time.LoadLocation(c.Market.Timezone); err != nil {
			v.failf("market.timezone: %v", err)
		}
	}
	v.nonEmpty("market.calendar_file", c.Market.CalendarFile)
	v.positive("market.reopening_auction_duration", c.Market.ReopeningAuctionDuration)

	v.positive("capacity.reservation_ttl", c.Capacity.ReservationTTL)
	v.positive("capacity.max_window", c.Capacity.MaxWindow)
	if c.Capacity.LeadTime < 0 {
		v.failf("capacity.lead_time must not be negative, got %s", c.Capacity.LeadTime)
	}
	v.bpRange("capacity.min_discount_bp", c.Capacity.MinDiscountBP, 1, 10000)
	v.bpRange("capacity.max_discount_bp", c.Capacity.MaxDiscountBP, 1, 10000)
	if c.Capacity.MinDiscountBP > c.Capacity.MaxDiscountBP {
		v.failf("capacity.min_discount_bp %d exceeds max_discount_bp %d", c.Capacity.MinDiscountBP, c.Capacity.MaxDiscountBP)
	}
	v.bpRange("capacity.stress_margin_bp", c.Capacity.StressMarginBP, 0, 100000)
	for _, asset := range sortedKeys(c.Capacity.StressMarginBPByAsset) {
		v.bpRange("capacity.stress_margin_bp_by_asset["+asset+"]", c.Capacity.StressMarginBPByAsset[asset], 0, 100000)
	}

	v.positive("pricing.staleness_limit", c.Pricing.StalenessLimit)

	v.positive("liquidation.eligibility_slot", c.Liquidation.EligibilitySlot)
	v.bpRange("liquidation.default_discount_cap_bp", c.Liquidation.DefaultDiscountCapBP, 1, 10000)
	for _, m := range sortedKeys(c.Liquidation.DiscountCapBPByMarket) {
		v.bpRange("liquidation.discount_cap_bp_by_market["+m+"]", c.Liquidation.DiscountCapBPByMarket[m], 1, 10000)
	}
	v.bpRange("liquidation.underwater_ltv_bp", c.Liquidation.UnderwaterLTVBP, 1, 100000)
	v.bpRange("liquidation.target_buffer_bp", c.Liquidation.TargetBufferBP, 0, 10000)

	v.bpRange("coverage.stress_drop_bp", c.Coverage.StressDropBP, 1, 9999)
	v.bpRange("coverage.min_ratio_bp", c.Coverage.MinRatioBP, 0, maxCoverageBP)
	v.positive("coverage.publish_interval", c.Coverage.PublishInterval)
	v.positive("coverage.valid_until_margin", c.Coverage.ValidUntilMargin)

	v.positive("auction.duration", c.Auction.Duration)
	v.positive("auction.indicative_interval", c.Auction.IndicativeInterval)
	if c.Auction.IndicativeInterval > c.Auction.Duration {
		v.failf("auction.indicative_interval %s exceeds auction.duration %s", c.Auction.IndicativeInterval, c.Auction.Duration)
	}
	if c.Auction.Duration != c.Market.ReopeningAuctionDuration {
		v.failf("auction.duration %s must equal market.reopening_auction_duration %s (D-07)", c.Auction.Duration, c.Market.ReopeningAuctionDuration)
	}

	if c.Settlement.MaxRetries < 0 {
		v.failf("settlement.max_retries must not be negative, got %d", c.Settlement.MaxRetries)
	}
	if c.Settlement.RetryBackoff < 0 {
		v.failf("settlement.retry_backoff must not be negative, got %s", c.Settlement.RetryBackoff)
	}
	v.positive("phase_oracle.valid_until_margin", c.PhaseOracle.ValidUntilMargin)

	if c.EVM.ChainID == 0 {
		v.failf("evm.chain_id must be non-zero")
	}
	if c.EVM.Confirmations < 0 {
		v.failf("evm.confirmations must not be negative, got %d", c.EVM.Confirmations)
	}
	v.positive("evm.poll_interval", c.EVM.PollInterval)
	v.address("evm.escrow_address", c.EVM.EscrowAddress)
	v.address("evm.stablecoin_address", c.EVM.StablecoinAddress)
	v.address("evm.phase_oracle_address", c.EVM.PhaseOracleAddress)
	seenProvider := map[string]bool{}
	for i, pr := range c.EVM.Providers {
		p := fmt.Sprintf("evm.providers[%d]", i)
		v.nonEmpty(p+".id", pr.ID)
		v.nonEmpty(p+".address", pr.Address)
		v.address(p+".address", pr.Address)
		v.nonEmpty(p+".signer_key_env", pr.SignerKeyEnv)
		if seenProvider[pr.ID] {
			v.failf("%s duplicates provider id %q", p, pr.ID)
		}
		seenProvider[pr.ID] = true
	}
	seenVenue := map[string]bool{}
	for i, ve := range c.EVM.Venues {
		p := fmt.Sprintf("evm.venues[%d]", i)
		v.nonEmpty(p+".id", ve.ID)
		if ve.Kind != VenueKindRef && ve.Kind != VenueKindMorpho {
			v.failf("%s.kind must be %q or %q, got %q", p, VenueKindRef, VenueKindMorpho, ve.Kind)
		}
		v.nonEmpty(p+".address", ve.Address)
		v.address(p+".address", ve.Address)
		v.venueLLTVs(p, ve)
		if seenVenue[ve.ID] {
			v.failf("%s duplicates venue id %q", p, ve.ID)
		}
		seenVenue[ve.ID] = true
		v.discountCapRoom(c, ve)
	}

	if c.Concurrency.MaxConflictRetries < 0 {
		v.failf("concurrency.max_conflict_retries must not be negative, got %d", c.Concurrency.MaxConflictRetries)
	}

	v.positive("scheduler.tick_interval", c.Scheduler.TickInterval)
	v.positive("scheduler.reconciliation_interval", c.Scheduler.ReconciliationInterval)
	v.nonEmpty("http.listen", c.HTTP.Listen)
	v.positive("http.shutdown_timeout", c.HTTP.ShutdownTimeout)

	for i, k := range c.Auth.APIKeys {
		p := fmt.Sprintf("auth.api_keys[%d]", i)
		if k.Kind != APIKeyProvider && k.Kind != APIKeyVenue {
			v.failf("%s.kind must be %q or %q, got %q", p, APIKeyProvider, APIKeyVenue, k.Kind)
		}
		v.nonEmpty(p+".principal", k.Principal)
		if !sha256Hex.MatchString(k.SHA256Hex) {
			v.failf("%s.sha256_hex must be 64 lower-case hex characters", p)
		}
	}

	switch c.Observability.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		v.failf("observability.log_level must be debug, info, warn or error, got %q", c.Observability.LogLevel)
	}

	if len(c.Backtest.ImpactSweepPermille) == 0 {
		v.failf("backtest.impact_sweep_permille must not be empty")
	}
	for i, m := range c.Backtest.ImpactSweepPermille {
		if m <= 0 {
			v.failf("backtest.impact_sweep_permille[%d] must be positive, got %d", i, m)
		}
	}
	v.bpRange("backtest.stress_threshold_bp", c.Backtest.StressThresholdBP, 1, 10000)
	v.bpRange("backtest.stress_top_up_bp", c.Backtest.StressTopUpBP, 1, 10000)
	if c.Backtest.StressTopUpBP > c.Backtest.StressThresholdBP {
		v.failf("backtest.stress_top_up_bp %d exceeds stress_threshold_bp %d", c.Backtest.StressTopUpBP, c.Backtest.StressThresholdBP)
	}
	v.bpRange("backtest.stress_discount_cap_bp", c.Backtest.StressDiscountCapBP, 1, 10000)
	v.bpRange("backtest.baseline_b_participation_bp", c.Backtest.BaselineBParticipationBP, 1, 10000)
	v.nonEmpty("backtest.positions_file", c.Backtest.PositionsFile)
	v.sweeps(c.Backtest)
	l := c.Backtest.LTV
	v.bpRange("backtest.ltv.start_bp", l.StartBP, 1, 10000)
	v.bpRange("backtest.ltv.end_bp", l.EndBP, 0, 10000)
	if l.EndBP != 0 && l.EndBP < l.StartBP {
		v.failf("backtest.ltv.end_bp %d is below start_bp %d", l.EndBP, l.StartBP)
	}
	if l.Buckets < 1 {
		v.failf("backtest.ltv.buckets must be at least 1, got %d", l.Buckets)
	}
	for i, s := range l.SensitivityStartBPs {
		v.bpRange(fmt.Sprintf("backtest.ltv.sensitivity_start_bps[%d]", i), s, 1, 10000)
	}
}

// sweeps validates the hedging-cost and LLTV sweeps (D-94, D-98).
func (v *validator) sweeps(b Backtest) {
	if len(b.HedgeCostSweepBP) == 0 {
		v.failf("backtest.hedge_cost_sweep_bp must not be empty")
	}
	for i, h := range b.HedgeCostSweepBP {
		v.bpRange(fmt.Sprintf("backtest.hedge_cost_sweep_bp[%d]", i), h, 0, 10000)
	}
	if len(b.LLTVSweepBP) == 0 {
		v.failf("backtest.lltv_sweep_bp must not be empty")
	}
	lowest := 10000
	for i, l := range b.LLTVSweepBP {
		v.bpRange(fmt.Sprintf("backtest.lltv_sweep_bp[%d]", i), l, 1, 10000)
		if l < lowest {
			lowest = l
		}
	}
	if b.LLTVSweepSpreadBP < 1 || b.LLTVSweepSpreadBP >= lowest {
		v.failf("backtest.lltv_sweep_spread_bp must be in [1, %d) (below the lowest lltv), got %d", lowest, b.LLTVSweepSpreadBP)
	}
	v.gridSweeps(b)
}

// maxCommitmentDiscountBP is the largest discount of a commitment (FR-COM-02).
const maxCommitmentDiscountBP = 5000

// maxCapacitySweepBP is the largest committed capacity of the benchmark grid, 500% of the asset's collateral (D-130).
const maxCapacitySweepBP = 50000

// gridSweeps validates the benchmark grid of FR-BL-14: the lltvBoost list (below 100%, since a venue's lltv is below
// 1e18), the fixed lltvBase (not above the lowest boost), the capacity levels and the provider discounts.
func (v *validator) gridSweeps(b Backtest) {
	if len(b.LLTVBoostSweepBP) == 0 {
		v.failf("backtest.lltv_boost_sweep_bp must not be empty")
	}
	lowest := 10000
	for i, l := range b.LLTVBoostSweepBP {
		v.bpRange(fmt.Sprintf("backtest.lltv_boost_sweep_bp[%d]", i), l, 1, 9999)
		lowest = min(lowest, l)
	}
	if b.LLTVSweepSpreadBP >= lowest {
		v.failf("backtest.lltv_sweep_spread_bp %d must be below the lowest lltv_boost_sweep_bp %d", b.LLTVSweepSpreadBP, lowest)
	}
	if b.LLTVBaseBP < 1 || (len(b.LLTVBoostSweepBP) > 0 && b.LLTVBaseBP > lowest) {
		v.failf("backtest.lltv_base_bp must be in [1, %d] (not above the lowest lltv_boost_sweep_bp), got %d", lowest, b.LLTVBaseBP)
	}
	if len(b.CapacitySweepBP) == 0 {
		v.failf("backtest.capacity_sweep_bp must not be empty")
	}
	for i, c := range b.CapacitySweepBP {
		v.bpRange(fmt.Sprintf("backtest.capacity_sweep_bp[%d]", i), c, 1, maxCapacitySweepBP)
	}
	if len(b.DiscountSweepBP) == 0 {
		v.failf("backtest.discount_sweep_bp must not be empty")
	}
	for i, d := range b.DiscountSweepBP {
		v.bpRange(fmt.Sprintf("backtest.discount_sweep_bp[%d]", i), d, 1, maxCommitmentDiscountBP)
	}
	if b.CalibratedStressMultiplierPermille < 1 || b.CalibratedStressMultiplierPermille > 100000 {
		v.failf("backtest.calibrated_stress_multiplier_permille must be in [1, 100000], got %d", b.CalibratedStressMultiplierPermille)
	}
	v.bpRange("backtest.calibrated_stress_floor_bp", b.CalibratedStressFloorBP, 1, 9999)
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// maxCoverageBP mirrors coverage.MaxBP (FR-COV-01); a test pins the two together,
// since config imports no domain package.
const maxCoverageBP = 1_000_000

// venueLLTVs validates the two-threshold gate parameters of a ref venue (FR-COV-08,
// D-107): lltv_base <= lltv_boost < 10000 and min_coverage_bp <= coverage.MaxBP.
// All three zero means the venue does not configure the gate.
func (v *validator) venueLLTVs(p string, ve EVMVenue) {
	if ve.LLTVBase == 0 && ve.LLTVBoost == 0 && ve.MinCoverageBP == 0 {
		return
	}
	if ve.Kind != VenueKindRef {
		v.failf("%s: lltv_base, lltv_boost and min_coverage_bp apply to kind %q only", p, VenueKindRef)
		return
	}
	v.bpRange(p+".lltv_boost", ve.LLTVBoost, 1, 9999)
	v.bpRange(p+".lltv_base", ve.LLTVBase, 1, 9999)
	if ve.LLTVBase > ve.LLTVBoost {
		v.failf("%s.lltv_base %d exceeds lltv_boost %d", p, ve.LLTVBase, ve.LLTVBoost)
	}
	v.bpRange(p+".min_coverage_bp", ve.MinCoverageBP, 0, maxCoverageBP)
}

// discountCapRoom applies D-106 to a ref venue with a configured gate: its discount cap d (the per-market entry,
// else the default) must be below 10000 - (lltv_boost - liquidation.target_buffer_bp), so that the restore target
// T stays below 1 - d. A venue whose LLTV the file does not carry is not checked.
func (v *validator) discountCapRoom(c Config, ve EVMVenue) {
	if ve.Kind != VenueKindRef || ve.LLTVBoost < 1 {
		return
	}
	name, limit := "liquidation.default_discount_cap_bp (market "+ve.ID+")", c.Liquidation.DefaultDiscountCapBP
	if m, ok := c.Liquidation.DiscountCapBPByMarket[ve.ID]; ok {
		name, limit = "liquidation.discount_cap_bp_by_market["+ve.ID+"]", m
	}
	if bound := 10000 - (ve.LLTVBoost - c.Liquidation.TargetBufferBP); limit >= bound {
		v.failf("%s is %d, must be below %d (10000 - (lltv_boost %d - liquidation.target_buffer_bp %d), D-106)", name, limit, bound, ve.LLTVBoost, c.Liquidation.TargetBufferBP)
	}
}
