package evm_test

import (
	"errors"
	"fmt"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"math/big"
	"reflect"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func at(d time.Duration) time.Time { return t0.Add(d) }

func (r *rig) setNow(t testing.TB, d time.Time) {
	t.Helper()
	r.clk.Set(d)
	r.chain.SetTime(t, d)
}

func TestD22_PositionViewCarriesTheChainValues(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, true)
	a := r.assets["TSLAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	v, err := r.gw.Position(ctx, vRef, posA)
	noErr(t, err)
	if v.VenueID != vRef || v.PositionID != posA || v.Asset != a || v.Queued {
		t.Fatalf("view = %+v", v)
	}
	if v.Collateral.String() != qty(t, "100").String() || v.Debt.String() != money(t, "20000").String() {
		t.Fatalf("collateral %s debt %s, want 100 and 20000", v.Collateral, v.Debt)
	}
	if v.LiquidationThreshold.Value() != lltv {
		t.Fatalf("LiquidationThreshold = %d bp, want the market's LLTV %d", v.LiquidationThreshold.Value(), lltv)
	}
	// the same position id at another venue is another position
	_, err = r.gw.Position(ctx, vMor, posA)
	wantErr(t, err, shared.ErrNotFound)
}

func TestD22_PositionsOfAnotherAssetAndVenueAreSeparate(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, true)
	a, other := r.assets["TSLAx"], r.assets["NVDAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	r.open(t, vRef, posB, other, "100", "20000")
	r.open(t, vMor, posA, a, "5", "100")
	got, err := r.gw.Positions(ctx, vRef, a)
	noErr(t, err)
	if len(got) != 1 || got[0].PositionID != posA || got[0].Asset != a {
		t.Fatalf("Positions(vRef, TSLAx) = %+v", got)
	}
	got, err = r.gw.Positions(ctx, vRef, other)
	noErr(t, err)
	if len(got) != 1 || got[0].PositionID != posB {
		t.Fatalf("Positions(vRef, NVDAx) = %+v", got)
	}
}

func TestD22_UnknownVenueAndAssetAreNotFound(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	wantErr(t, r.gw.MarkQueued(ctx, "venue-nowhere", posA, at(time.Hour)), shared.ErrNotFound)
	wantErr(t, r.gw.ClearQueued(ctx, "venue-nowhere", posA), shared.ErrNotFound)
	wantErr(t, r.gw.PublishPhase(ctx, mkAsset(t, "AAPLx"), shared.MarketPhaseClosed, at(time.Hour)), shared.ErrNotFound)
	_, err := r.gw.Positions(ctx, "venue-nowhere", a)
	if err != nil && !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("Positions of an unknown venue: %v", err)
	}
}

func TestD25_PublishPhaseUsesThePhaseOracleEnumAndTheAssetsToken(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, true)
	a, other := r.assets["TSLAx"], r.assets["NVDAx"]
	for phase, want := range map[shared.MarketPhase]uint8{shared.MarketPhaseClosed: 1, shared.MarketPhaseReopening: 2, shared.MarketPhaseOpen: 0} {
		noErr(t, r.gw.PublishPhase(ctx, a, phase, at(8*time.Hour)))
		rec := r.f.Phases.Call(t, "recordOf", r.f.Tokens[a].Addr)[0]
		got, isU8 := reflect.ValueOf(rec).FieldByName("Phase").Interface().(uint8)
		if !isU8 {
			t.Fatalf("recordOf Phase field is not a uint8")
		}
		if got != want {
			t.Fatalf("PublishPhase(%s) stored enum %d, want %d", phase, got, want)
		}
		if reflect.ValueOf(rec).FieldByName("ValidUntil").Uint() == 0 {
			t.Fatal("no validUntil stored")
		}
	}
	if phaseOnChain(t, r, other) != shared.MarketPhaseOpen {
		t.Fatal("another asset's token was touched")
	}
}

func TestD25_ValidUntilNotInTheFutureIsInvalidValue(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	wantErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseClosed, t0), shared.ErrInvalidValue)
	wantErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(-time.Hour)), shared.ErrInvalidValue)
	wantErr(t, r.gw.MarkQueued(ctx, vRef, posA, at(-time.Hour)), shared.ErrInvalidValue)
	if phaseOnChain(t, r, a) != shared.MarketPhaseOpen {
		t.Fatal("a rejected publication took effect")
	}
	if r.f.Market(t, vRef, a).RefVenue.Bool(t, "isQueued", evmtest.PositionBytes32(posA)) {
		t.Fatal("a rejected mark took effect")
	}
}

func TestD25_QueueMarksAreWrittenToTheRefVenueAndClearedFromIt(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	rv := r.f.Market(t, vRef, a).RefVenue
	id := [32]byte(evmtest.PositionBytes32(posA))
	noErr(t, r.gw.MarkQueued(ctx, vRef, posA, at(30*time.Minute)))
	if !rv.Bool(t, "isQueued", id) {
		t.Fatal("RefVenue does not show the position as queued")
	}
	until := rv.Big(t, "queuedUntil", id).Int64()
	if until < at(30*time.Minute).Unix()-1 || until > at(30*time.Minute).Unix() {
		t.Fatalf("queuedUntil = %d, want validUntil or one second earlier (PROVISIONAL D-L13-02)", until)
	}
	noErr(t, r.gw.ClearQueued(ctx, vRef, posA))
	wantBig(t, "queuedUntil after clear", rv.Big(t, "queuedUntil", id), "0")
}

func TestFR_VEN_03_AQueuedPositionBlocksBorrowAndWithdrawalButAllowsRepayAndSupply(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	rv := r.f.Market(t, vRef, a).RefVenue
	b := evmtest.BorrowerAddress(posA)
	noErr(t, r.gw.MarkQueued(ctx, vRef, posA, at(time.Hour)))
	if rv.CallFrom(b, "withdrawCollateral", big.NewInt(1), b) == nil {
		t.Fatal("withdrawCollateral is allowed for a queued position")
	}
	if rv.CallFrom(b, "borrow", big.NewInt(1), b) == nil {
		t.Fatal("borrow is allowed for a queued position")
	}
	r.f.Tokens[a].SendOperator(t, "mint", b, big.NewInt(5))
	r.f.Tokens[a].SendAs(t, b, "approve", rv.Addr, big.NewInt(5))
	if err := rv.CallFrom(b, "supplyCollateral", big.NewInt(1), b); err != nil {
		t.Fatalf("supplyCollateral is blocked for a queued position: %v", err)
	}
}

func TestFR_VEN_05_ClearQueuedEnablesWithdrawalsAgain(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.f.SetOraclePrice(t, a, price(t, "1000")) // healthy
	r.open(t, vRef, posA, a, "100", "20000")
	rv := r.f.Market(t, vRef, a).RefVenue
	b := evmtest.BorrowerAddress(posA)
	noErr(t, r.gw.MarkQueued(ctx, vRef, posA, at(time.Hour)))
	if rv.CallFrom(b, "withdrawCollateral", big.NewInt(1), b) == nil {
		t.Fatal("withdrawal allowed while queued")
	}
	noErr(t, r.gw.ClearQueued(ctx, vRef, posA)) // the request moved to ReturnedToVenue
	if err := rv.CallFrom(b, "withdrawCollateral", big.NewInt(1), b); err != nil {
		t.Fatalf("withdrawal still blocked after ClearQueued: %v", err)
	}
}

func TestFR_VEN_05_AMarkLapsesWithoutAnyTransactionSoABorrowerIsNeverTrapped(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.f.SetOraclePrice(t, a, price(t, "1000"))
	r.open(t, vRef, posA, a, "100", "20000")
	rv := r.f.Market(t, vRef, a).RefVenue
	b := evmtest.BorrowerAddress(posA)
	noErr(t, r.gw.MarkQueued(ctx, vRef, posA, at(10*time.Minute)))
	r.setNow(t, at(10*time.Minute))
	if err := rv.CallFrom(b, "withdrawCollateral", big.NewInt(1), b); err != nil {
		t.Fatalf("a lapsed mark still blocks withdrawal: %v", err)
	}
	v, err := r.gw.Position(ctx, vRef, posA)
	noErr(t, err)
	if v.Queued {
		t.Fatal("the view still shows the lapsed mark")
	}
}

func TestFR_VEN_05_OpenMarketLiquidationIsBlockedWhileClosedAndEnabledWhenThePhaseIsOpen(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	r.open(t, vRef, posA, a, "100", "20000")
	r.f.SetOraclePrice(t, a, price(t, "100")) // 100 tokens * 100 * 86% = 8600 < 20000: unhealthy
	rv := r.f.Market(t, vRef, a).RefVenue
	liquidator := addr("0x00000000000000000000000000000000000000c1")
	r.f.FundProvider(t, liquidator)
	r.f.USDC.SendAs(t, liquidator, "approve", rv.Addr, new(big.Int).Mul(big.NewInt(1e6), big.NewInt(1e6)))
	b := evmtest.BorrowerAddress(posA)
	seize := big.NewInt(1e18)

	noErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(8*time.Hour)))
	if rv.CallFrom(liquidator, "liquidate", b, seize, liquidator) == nil {
		t.Fatal("open-market liquidation is allowed while the phase is Closed")
	}
	// the phase lapses at validUntil: normal liquidation is enabled again (D-25)
	r.setNow(t, at(8*time.Hour))
	if err := rv.CallFrom(liquidator, "liquidate", b, seize, liquidator); err != nil {
		t.Fatalf("liquidation still blocked after the phase expired: %v", err)
	}
	// and by publishing Open
	r.setNow(t, at(9*time.Hour))
	noErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(20*time.Hour)))
	if rv.CallFrom(liquidator, "liquidate", b, seize, liquidator) == nil {
		t.Fatal("a fresh Closed publication does not block liquidation")
	}
	noErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseOpen, at(21*time.Hour)))
	if err := rv.CallFrom(liquidator, "liquidate", b, seize, liquidator); err != nil {
		t.Fatalf("liquidation blocked although the phase is Open: %v", err)
	}
}

func TestD22_NotifyIsRecordedWithoutSendingATransaction(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	head := r.chain.HeadNumber(t)
	ev := ports.RequestStateChanged{
		RequestID: "r-1", PositionID: posA, Asset: r.assets["TSLAx"], From: shared.RequestStatePending, To: shared.RequestStateQueued,
		Quantity: qty(t, "10"), Shortfall: shared.ZeroMoney(), At: t0,
	}
	noErr(t, r.gw.Notify(ctx, vRef, ev))
	if r.chain.HeadNumber(t) != head {
		t.Fatal("Notify mined a block")
	}
	if n := r.gw.Notifications(); len(n) != 1 || n[0].Venue != vRef || n[0].Change.RequestID != "r-1" {
		t.Fatalf("Notifications = %+v", n)
	}
	got := r.gw.Notifications()
	got[0].Venue = "mutated"
	if r.gw.Notifications()[0].Venue != vRef {
		t.Fatal("Notifications returns the internal slice, not a copy")
	}
}

func TestD22_TrackPositionRejectsAnUnknownVenue(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	wantErr(t, r.gw.TrackPosition("venue-nowhere", "pos-1"), shared.ErrNotFound)
}

func TestD22_NewVenueGatewayValidatesItsConfig(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	for name, mut := range map[string]func(*evm.Config){
		"nil client":       func(c *evm.Config) { c.Client = nil },
		"nil operator":     func(c *evm.Config) { c.Operator = nil },
		"nil clock":        func(c *evm.Config) { c.Clock = nil },
		"duplicate market": func(c *evm.Config) { c.Markets = append(c.Markets, c.Markets[0]) },
	} {
		cfg := r.cfg
		cfg.Markets = append([]evm.Market(nil), r.cfg.Markets...)
		mut(&cfg)
		if _, err := evm.NewVenueGateway(cfg); !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("%s: error = %v, want ErrInvalidValue", name, err)
		}
	}
}

// NFR-02 for the gateway: the same marks and publications on two fresh chains read back the same.
func TestNFR_02_TheEvmGatewayIsDeterministicForTheSameOperations(t *testing.T) {
	defer unimpl(t)
	run := func(t *testing.T) string {
		r := newRig(t, true)
		a := r.assets["TSLAx"]
		r.open(t, vRef, posB, a, "10", "100")
		r.open(t, vRef, posA, a, "100", "20000")
		noErr(t, r.gw.PublishPhase(ctx, a, shared.MarketPhaseReopening, at(2*time.Hour)))
		noErr(t, r.gw.MarkQueued(ctx, vRef, posB, at(time.Hour)))
		r.setNow(t, at(30*time.Minute))
		views, err := r.gw.Positions(ctx, vRef, a)
		noErr(t, err)
		out := string(phaseOnChain(t, r, a))
		for _, v := range views {
			out += "|" + v.PositionID.String() + "," + v.Collateral.String() + "," + v.Debt.String() + "," + fmt.Sprint(v.LiquidationThreshold.Value())
			if v.Queued {
				out += ",queued"
			}
		}
		return out
	}
	if a, b := run(t), run(t); a != b {
		t.Fatalf("two runs differ: %q vs %q", a, b)
	}
}
