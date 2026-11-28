package evm_test

import (
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// coverageOnChain reads PhaseOracle.coverageOf for the asset's token at the head block.
func coverageOnChain(t testing.TB, r *rig, a shared.AssetID) int64 {
	t.Helper()
	tok, ok := r.f.Tokens[a]
	if !ok {
		t.Fatalf("no token for %s", a)
	}
	return r.f.Phases.Big(t, "coverageOf", tok.Addr).Int64()
}

func wantCoverage(t testing.TB, what string, r *rig, a shared.AssetID, want int64) {
	t.Helper()
	if got := coverageOnChain(t, r, a); got != want {
		t.Fatalf("%s: coverageOf = %d, want %d", what, got, want)
	}
}

func TestFR_COV_07_GatewayWritesTheValueToTheAssetsTokenAndWaitsForTheReceipt(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, true)
	a, other := r.assets["TSLAx"], r.assets["NVDAx"]
	noErr(t, r.gw.PublishCoverage(ctx, a, 12345, at(30*time.Minute)))
	wantCoverage(t, "right after the call returns", r, a, 12345) // the write is mined when the call returns
	wantCoverage(t, "another asset's token", r, other, 0)
	if r.chain.HeadNumber(t) == 0 {
		t.Fatal("no block mined")
	}
}

func TestFR_COV_07_GatewayEmitsCoverageSetWithValidUntilMinusOneSecond(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	until := at(30 * time.Minute)
	noErr(t, r.gw.PublishCoverage(ctx, a, 4321, until))
	topic := crypto.Keccak256Hash([]byte("CoverageSet(address,uint32,uint64,uint64)"))
	var found int
	for _, l := range r.f.Phases.Logs(t, 0, r.chain.HeadNumber(t)) {
		if len(l.Topics) != 2 || l.Topics[0] != topic {
			continue
		}
		found++
		if common.BytesToAddress(l.Topics[1].Bytes()) != r.f.Tokens[a].Addr {
			t.Fatalf("CoverageSet token = %s, want %s", l.Topics[1].Hex(), r.f.Tokens[a].Addr.Hex())
		}
		if len(l.Data) != 96 {
			t.Fatalf("CoverageSet data is %d bytes", len(l.Data))
		}
		word := func(i int) int64 { return new(big.Int).SetBytes(l.Data[32*i : 32*i+32]).Int64() }
		if word(0) != 4321 {
			t.Fatalf("event coverageBps = %d", word(0))
		}
		if word(1) != until.Unix()-1 {
			t.Fatalf("event validUntil = %d, want validUntil-1s = %d (D-L13-02 d)", word(1), until.Unix()-1)
		}
		if word(2) != t0.Unix() {
			t.Fatalf("event publishedAt = %d, want the clock instant %d", word(2), t0.Unix())
		}
	}
	if found != 1 {
		t.Fatalf("%d CoverageSet events, want exactly 1", found)
	}
}

func TestFR_COV_07_GatewayPortExpiryIsExclusiveAndMatchesTheContract(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	until := at(30 * time.Minute)
	noErr(t, r.gw.PublishCoverage(ctx, a, 9000, until))
	for _, c := range []struct {
		now  time.Duration
		want int64
	}{
		{time.Minute, 9000},
		{29*time.Minute + 59*time.Second, 9000}, // the last instant before validUntil
		{30 * time.Minute, 0},                   // validUntil itself reads 0 (exclusive)
		{30*time.Minute + time.Second, 0},
		{5 * time.Hour, 0},
	} {
		r.setNow(t, at(c.now))
		wantCoverage(t, "at +"+c.now.String(), r, a, c.want)
	}
}

func TestFR_COV_07_GatewayExpiryReadsZeroWhilePhaseExpiryReadsOpen(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	until := at(time.Hour)
	noErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseClosed, until))
	noErr(t, r.gw.PublishCoverage(ctx, a, 15000, until))
	r.setNow(t, at(59*time.Minute))
	if phaseOnChain(t, r, a) != shared.MarketPhaseClosed {
		t.Fatal("phase not closed before expiry")
	}
	wantCoverage(t, "before expiry", r, a, 15000)
	r.setNow(t, until)
	if phaseOnChain(t, r, a) != shared.MarketPhaseOpen {
		t.Fatal("phase not open at expiry")
	}
	wantCoverage(t, "at expiry", r, a, 0)
}

func TestFR_COV_07_GatewayOneSecondHorizonIsTheShortestValidPublication(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	// validUntil = now+1s would be written as now, which the contract rejects (ValidUntilNotInFuture): ErrInvalidValue.
	wantErr(t, r.gw.PublishCoverage(ctx, a, 100, at(time.Second)), shared.ErrInvalidValue)
	wantCoverage(t, "after the rejected call", r, a, 0)
	// validUntil = now+2s is written as now+1s: valid at now, expired at now+2s.
	noErr(t, r.gw.PublishCoverage(ctx, a, 100, at(2*time.Second)))
	wantCoverage(t, "at publication time", r, a, 100)
	r.setNow(t, at(time.Second))
	wantCoverage(t, "at now+1s", r, a, 100)
	r.setNow(t, at(2*time.Second))
	wantCoverage(t, "at now+2s", r, a, 0)
}

func TestFR_COV_07_GatewayANewPublicationReplacesTheOldOne(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	noErr(t, r.gw.PublishCoverage(ctx, a, 20000, at(time.Hour)))
	noErr(t, r.gw.PublishCoverage(ctx, a, 3000, at(2*time.Hour)))
	wantCoverage(t, "lower value replaces the higher one", r, a, 3000)
	r.setNow(t, at(90*time.Minute))
	wantCoverage(t, "second expiry governs", r, a, 3000)
	noErr(t, r.gw.PublishCoverage(ctx, a, 0, at(3*time.Hour)))
	wantCoverage(t, "an explicit zero is stored", r, a, 0)
	noErr(t, r.gw.PublishCoverage(ctx, a, 7000, at(100*time.Minute)))
	wantCoverage(t, "shorter expiry replaces the longer one", r, a, 7000)
	r.setNow(t, at(100*time.Minute))
	wantCoverage(t, "shorter expiry governs", r, a, 0)
}

func TestFR_COV_05_GatewayAcceptsBothBoundsOfTheValueRange(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	noErr(t, r.gw.PublishCoverage(ctx, a, coverage.MaxBP, at(time.Hour)))
	wantCoverage(t, "at the ceiling (fits uint32)", r, a, coverage.MaxBP)
	noErr(t, r.gw.PublishCoverage(ctx, a, 0, at(time.Hour)))
	wantCoverage(t, "at zero", r, a, 0)
}

func TestFR_COV_05_GatewayRejectsOutOfRangeValuesWithoutAWrite(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	noErr(t, r.gw.PublishCoverage(ctx, a, 7000, at(time.Hour)))
	head := r.chain.HeadNumber(t)
	for _, bp := range []int64{-1, coverage.MaxBP + 1, 1 << 32, 1<<32 + 5, -(1 << 40)} { // 2^32+5 must not wrap to 5
		wantErr(t, r.gw.PublishCoverage(ctx, a, bp, at(2*time.Hour)), shared.ErrInvalidValue)
	}
	wantCoverage(t, "after the rejected calls", r, a, 7000)
	if got := r.chain.HeadNumber(t); got != head {
		t.Fatalf("a rejected publication mined %d block(s)", got-head)
	}
}

func TestFR_COV_05_GatewayRejectsAValidUntilNotAfterTheChainTime(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	noErr(t, r.gw.PublishCoverage(ctx, a, 7000, at(time.Hour)))
	head := r.chain.HeadNumber(t)
	for name, until := range map[string]time.Time{"zero time": {}, "now": t0, "past": at(-time.Hour)} {
		if err := r.gw.PublishCoverage(ctx, a, 100, until); err == nil || !isErrInvalid(err) {
			t.Fatalf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	wantCoverage(t, "the old value is untouched", r, a, 7000)
	if got := r.chain.HeadNumber(t); got != head {
		t.Fatalf("a rejected publication mined %d block(s)", got-head)
	}
}

func TestFR_COV_05_GatewayUnknownAssetIsNotFound(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	wantErr(t, r.gw.PublishCoverage(ctx, mkAsset(t, "AAPLx"), 100, at(time.Hour)), shared.ErrNotFound)
}

func TestFR_COV_05_GatewayCoverageAndPhaseAreIndependentRecords(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	noErr(t, r.gw.PublishCoverage(ctx, a, 5000, at(time.Hour)))
	if phaseOnChain(t, r, a) != shared.MarketPhaseOpen {
		t.Fatal("publishing coverage changed the phase")
	}
	noErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(time.Hour)))
	wantCoverage(t, "publishing a phase leaves coverage", r, a, 5000)
}

func TestFR_COV_05_GatewayConcurrentPublicationsSerialiseOnTheOperatorNonce(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, true)
	a, b := r.assets["TSLAx"], r.assets["NVDAx"]
	done := make(chan error, 2)
	go func() { done <- r.gw.PublishCoverage(ctx, a, 111, at(time.Hour)) }()
	go func() { done <- r.gw.PublishCoverage(ctx, b, 222, at(time.Hour)) }()
	noErr(t, <-done)
	noErr(t, <-done)
	wantCoverage(t, "TSLAx", r, a, 111)
	wantCoverage(t, "NVDAx", r, b, 222)
}

func TestNFR_02_GatewayPublishCoverageIsDeterministicAcrossRuns(t *testing.T) {
	defer unimpl(t)
	run := func() [3]int64 {
		r := newRig(t, false)
		a := r.assets["TSLAx"]
		noErr(t, r.gw.PublishCoverage(ctx, a, 8888, at(30*time.Minute)))
		before := coverageOnChain(t, r, a)
		r.setNow(t, at(30*time.Minute))
		return [3]int64{before, coverageOnChain(t, r, a), r.chain.HeadTime(t).Unix()}
	}
	if x, y := run(), run(); x != y {
		t.Fatalf("runs differ: %v vs %v", x, y)
	}
}

// gatedMarket deploys a RefVenue over the TSLAx market's oracle with lltvBase 60%, lltvBoost 86% and minCoverageBps
// 10000, a lender with liquidity and a borrower holding collateral worth 20000 at price 200 (100 units).
// Borrowing 15000 is above lltvBase x value (12000) and below lltvBoost x value (17200).
type gatedMarket struct {
	rv       *evmtest.Contract
	borrower common.Address
}

func deployGated(t testing.TB, r *rig) gatedMarket {
	t.Helper()
	a := r.assets["TSLAx"]
	m := r.f.Market(t, vRef, a)
	r.f.SetOraclePrice(t, a, price(t, "200"))
	wad := func(bp int64) *big.Int { return new(big.Int).Mul(big.NewInt(bp), big.NewInt(1e14)) }
	rv := r.chain.Deploy(t, "RefVenue", r.f.USDC.Addr, r.f.Tokens[a].Addr, wad(6000), wad(8600), uint32(10000),
		m.Oracle.Addr, r.f.Phases.Addr, r.chain.OperatorAddress(), r.f.Escrow.Addr)
	lender := common.HexToAddress("0x000000000000000000000000000000000000dEaD")
	liquidity := evmtest.USDCUnits(money(t, "50000"))
	r.f.USDC.SendOperator(t, "mint", lender, liquidity)
	r.f.USDC.SendAs(t, lender, "approve", rv.Addr, liquidity)
	rv.SendAs(t, lender, "supply", liquidity, lender)
	borrower := common.HexToAddress("0x00000000000000000000000000000000000000c1")
	r.chain.SetBalance(t, borrower, new(big.Int).Mul(big.NewInt(1000), big.NewInt(1e18)))
	coll := evmtest.StockUnits(qty(t, "100"))
	r.f.Tokens[a].SendOperator(t, "mint", borrower, coll)
	r.f.Tokens[a].SendAs(t, borrower, "approve", rv.Addr, coll)
	rv.SendAs(t, borrower, "supplyCollateral", coll, borrower)
	return gatedMarket{rv: rv, borrower: borrower}
}

func (g gatedMarket) canBorrow(amount string, t testing.TB) bool {
	t.Helper()
	return g.rv.CallFrom(g.borrower, "borrow", evmtest.USDCUnits(money(t, amount)), g.borrower) == nil
}

func TestFR_COV_07_GatewayPublishedCoverageFlipsTheRefVenueGateAndItsExpiryFlipsItBack(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	g := deployGated(t, r)
	if !g.canBorrow("11000", t) {
		t.Fatal("a borrow under lltvBase must always be allowed")
	}
	if g.canBorrow("15000", t) {
		t.Fatal("a borrow above lltvBase must revert without coverage")
	}
	until := at(30 * time.Minute)
	noErr(t, r.gw.PublishCoverage(ctx, a, 10000, until)) // exactly the minimum
	if !g.canBorrow("15000", t) {
		t.Fatal("a borrow between lltvBase and lltvBoost must pass with coverage at the minimum")
	}
	if g.canBorrow("18000", t) {
		t.Fatal("a borrow above lltvBoost must revert even with coverage")
	}
	r.setNow(t, at(29*time.Minute+59*time.Second))
	if !g.canBorrow("15000", t) {
		t.Fatal("the gate closed before validUntil")
	}
	r.setNow(t, until)
	if g.canBorrow("15000", t) {
		t.Fatal("the gate stayed open at validUntil (expired coverage reads 0)")
	}
	if !g.canBorrow("11000", t) {
		t.Fatal("a borrow under lltvBase must stay allowed after expiry")
	}
}

func TestFR_COV_07_GatewayCoverageBelowTheMinimumKeepsTheGateClosed(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	g := deployGated(t, r)
	noErr(t, r.gw.PublishCoverage(ctx, a, 9999, at(time.Hour)))
	if g.canBorrow("15000", t) {
		t.Fatal("coverage one below the minimum must not open the gate")
	}
	noErr(t, r.gw.PublishCoverage(ctx, a, 10000, at(time.Hour)))
	if !g.canBorrow("15000", t) {
		t.Fatal("coverage at the minimum must open the gate")
	}
	noErr(t, r.gw.PublishCoverage(ctx, a, 0, at(time.Hour)))
	if g.canBorrow("15000", t) {
		t.Fatal("publishing zero must close the gate immediately")
	}
}

func TestFR_COV_07_GatewayCoverageOfAnotherAssetDoesNotOpenTheGate(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, true)
	g := deployGated(t, r)
	noErr(t, r.gw.PublishCoverage(ctx, r.assets["NVDAx"], coverage.MaxBP, at(time.Hour)))
	if g.canBorrow("15000", t) {
		t.Fatal("the gate read another asset's coverage")
	}
}

func isErrInvalid(err error) bool { return errorsIsInvalid(err) }

func errorsIsInvalid(err error) bool { return errors.Is(err, shared.ErrInvalidValue) }

// The gate tests assume these contract behaviours; checked here with direct operator calls (no gateway involved).
func TestFR_COV_07_Harness_GatedMarketOpensWithDirectCoverageAndClosesAtExpiry(t *testing.T) {
	r := newChain(t, false)
	a := r.assets["TSLAx"]
	g := deployGated(t, r)
	if g.canBorrow("15000", t) || !g.canBorrow("11000", t) {
		t.Fatal("without coverage only borrows under lltvBase may pass")
	}
	r.f.Phases.SendOperator(t, "setCoverage", r.f.Tokens[a].Addr, uint32(10000), uint64(at(time.Hour).Unix()-1))
	if !g.canBorrow("15000", t) {
		t.Fatal("coverage at the minimum must open the gate")
	}
	r.setNow(t, at(time.Hour))
	if g.canBorrow("15000", t) {
		t.Fatal("the gate must close once the coverage expired")
	}
}
