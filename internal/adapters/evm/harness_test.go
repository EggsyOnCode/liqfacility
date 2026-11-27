package evm_test

import (
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
)

// The harness tests use the contracts directly (no adapter code) so a red adapter cannot hide a harness defect: they
// pin the on-chain behaviour the adapter tests rely on.

func TestD22_Harness_AnvilDeploysAndFillsSettleOnChainAsTheSuitesExpect(t *testing.T) {
	r := newChain(t, false)
	a := r.assets["TSLAx"]
	prov := evmtest.ProviderAddress(addrA)
	pk, err := evmtest.ProviderKey(addrA)
	noErr(t, err)
	r.f.FundProvider(t, prov)
	r.f.SetOraclePrice(t, a, price(t, "100"))
	r.f.USDC.Send(t, pk, "approve", r.f.Escrow.Addr, big.NewInt(10_000_000_000))
	r.f.Escrow.Send(t, pk, "deposit", big.NewInt(10_000_000_000))
	lock := [32]byte(evmtest.LockRefID(commitRef("c-1")))
	r.f.Escrow.SendOperator(t, "lock", lock, prov, big.NewInt(5_000_000_000))
	r.f.OpenPosition(t, vRef, posA, a, qty(t, "200"), money(t, "20000"))

	col, debt, ok := r.f.PositionState(t, vRef, a, posA)
	if !ok || col.String() != qty(t, "200").String() || debt.String() != money(t, "20000").String() {
		t.Fatalf("position = %s, %s, %v", col, debt, ok)
	}
	fill := struct {
		FillId         [32]byte
		LockRef        [32]byte
		Venue          common.Address
		PositionId     [32]byte
		Provider       common.Address
		CollateralQty  *big.Int
		UsdcAmount     *big.Int
		MaxDiscountBps uint16
	}{evmtest.FillIDHash("f-1"), lock, r.f.Market(t, vRef, a).RefVenue.Addr, evmtest.PositionBytes32(posA), prov,
		new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)), big.NewInt(970_000_000), 500}
	r.f.Escrow.SendOperator(t, "settleFill", fill)

	col, debt, _ = r.f.PositionState(t, vRef, a, posA)
	if col.String() != qty(t, "190").String() || debt.String() != money(t, "19030").String() {
		t.Fatalf("position after fill = %s, %s", col, debt)
	}
	wantBig(t, "venue received", r.f.VenueReceived(t, vRef), "970000000")
	wantBig(t, "provider stock", r.f.StockOf(t, a, prov), "10000000000000000000")
	total, locked, free := r.f.EscrowOf(t, prov)
	wantBig(t, "total", total, "9030000000")
	wantBig(t, "locked", locked, "4030000000")
	wantBig(t, "free", free, "5000000000")
	if ev := r.f.FillSettledEvents(t); len(ev) != 1 || ev[0].USDCPaid.Cmp(big.NewInt(970_000_000)) != 0 || ev[0].BadDebt.Sign() != 0 {
		t.Fatalf("events = %+v", ev)
	}
}

// The contracts compare validUntil inclusively while the port's is exclusive; publishing validUntil-1 gives the port's
// semantics (PROVISIONAL D-L13-02), which the venue suite requires.
func TestD22_Harness_OnChainExpiryOfValidUntilMinusOneMatchesThePortsExclusiveExpiry(t *testing.T) {
	r := newChain(t, false)
	a := r.assets["TSLAx"]
	r.f.OpenPosition(t, vRef, posA, a, qty(t, "100"), money(t, "20000"))
	validUntil := at(30 * time.Minute)
	r.f.Phases.SendOperator(t, "setPhase", r.f.Tokens[a].Addr, uint8(1), uint64(validUntil.Unix()-1))
	rv := r.f.Market(t, vRef, a).RefVenue
	rv.SendOperator(t, "markQueued", [32]byte(evmtest.PositionBytes32(posA)), uint64(validUntil.Unix()-1))
	for _, c := range []struct {
		now  time.Duration
		open bool
	}{{29*time.Minute + 59*time.Second, false}, {30 * time.Minute, true}} {
		r.setNow(t, at(c.now))
		if got := phaseOnChain(t, r, a) == "open"; got != c.open {
			t.Fatalf("at +%v phase open = %v, want %v", c.now, got, c.open)
		}
		if q := rv.Bool(t, "isQueued", [32]byte(evmtest.PositionBytes32(posA))); q == c.open {
			t.Fatalf("at +%v queued = %v", c.now, q)
		}
	}
}

func TestD22_Harness_FollowClockMovesBlockTimeToTheClock(t *testing.T) {
	r := newChain(t, false)
	hook := r.chain.FollowClock(r.clk.Now)
	r.clk.Set(at(3 * time.Hour))
	noErr(t, hook(ctx))
	r.f.SetOraclePrice(t, r.assets["TSLAx"], price(t, "1"))
	if got := r.chain.HeadTime(t); got.Before(at(3 * time.Hour)) {
		t.Fatalf("head time = %v, want >= %v", got, at(3*time.Hour))
	}
}

// The venue tests assume these contract behaviours; checked here with direct calls.
func TestD22_Harness_ContractsBehaveAsTheVenueTestsAssume(t *testing.T) {
	r := newChain(t, false)
	a := r.assets["TSLAx"]
	r.f.SetOraclePrice(t, a, price(t, "1000"))
	r.f.OpenPosition(t, vRef, posA, a, qty(t, "100"), money(t, "20000"))
	rv := r.f.Market(t, vRef, a).RefVenue
	b := evmtest.BorrowerAddress(posA)
	id := [32]byte(evmtest.PositionBytes32(posA))
	rv.SendOperator(t, "markQueued", id, uint64(at(time.Hour).Unix()-1))
	if rv.CallFrom(b, "withdrawCollateral", big.NewInt(1), b) == nil || rv.CallFrom(b, "borrow", big.NewInt(1), b) == nil {
		t.Fatal("a queued position can withdraw or borrow")
	}
	r.f.Tokens[a].SendOperator(t, "mint", b, big.NewInt(5))
	r.f.Tokens[a].SendAs(t, b, "approve", rv.Addr, big.NewInt(5))
	if err := rv.CallFrom(b, "supplyCollateral", big.NewInt(1), b); err != nil {
		t.Fatalf("supplyCollateral blocked: %v", err)
	}
	rv.SendOperator(t, "clearQueued", id)
	if err := rv.CallFrom(b, "withdrawCollateral", big.NewInt(1), b); err != nil {
		t.Fatalf("withdrawal blocked after clear: %v", err)
	}

	r.f.SetOraclePrice(t, a, price(t, "100")) // 100 * 100 * 86% < 20000: unhealthy
	liq := addr("0x00000000000000000000000000000000000000c1")
	r.f.FundProvider(t, liq)
	r.f.USDC.SendAs(t, liq, "approve", rv.Addr, new(big.Int).Mul(big.NewInt(1e6), big.NewInt(1e6)))
	r.f.Phases.SendOperator(t, "setPhase", r.f.Tokens[a].Addr, uint8(1), uint64(at(8*time.Hour).Unix()-1))
	if rv.CallFrom(liq, "liquidate", b, big.NewInt(1e18), liq) == nil {
		t.Fatal("liquidation allowed while Closed")
	}
	r.setNow(t, at(8*time.Hour))
	if err := rv.CallFrom(liq, "liquidate", b, big.NewInt(1e18), liq); err != nil {
		t.Fatalf("liquidation blocked after expiry: %v", err)
	}
}
