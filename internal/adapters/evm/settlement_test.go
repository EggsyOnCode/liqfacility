package evm_test

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// fakeRoute is a pluggable venue route (what M9 registers for Morpho).
type fakeRoute struct {
	mu       sync.Mutex
	settled  map[shared.FillID]ports.SettlementReceipt
	settles  int
	lookups  int
	loseRcpt bool // Settle records the fill, then reports a failure (a lost receipt)
	seen     []ports.SettlementInstruction
}

func newFakeRoute() *fakeRoute {
	return &fakeRoute{settled: map[shared.FillID]ports.SettlementReceipt{}}
}

func (f *fakeRoute) Settle(_ context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.settles++
	f.seen = append(f.seen, ins)
	rc := ports.SettlementReceipt{Reference: "fake-" + string(ins.FillID), FillID: ins.FillID, Amount: ins.Proceeds, BadDebt: shared.ZeroMoney()}
	f.settled[ins.FillID] = rc
	if f.loseRcpt {
		f.loseRcpt = false
		return ports.SettlementReceipt{}, errors.New("receipt lost")
	}
	return rc, nil
}

func (f *fakeRoute) Lookup(_ context.Context, id shared.FillID) (ports.SettlementReceipt, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lookups++
	rc, ok := f.settled[id]
	rc.AlreadySettled = true
	return rc, ok, nil
}

// ready: provider registered and funded, 10000 deposited, 5000 locked under c-1, a position of 200 tokens with 20000 debt.
func ready(t *testing.T) (*rig, shared.AssetID, common.Address) {
	t.Helper()
	r := newRig(t, false)
	a := r.assets["TSLAx"]
	prov := r.provider(t, provA, addrA)
	r.f.SetOraclePrice(t, a, price(t, "100"))
	_, err := r.settle.Deposit(ctx, provA, money(t, "10000"))
	noErr(t, err)
	_, err = r.settle.Lock(ctx, commitRef("c-1"), provA, money(t, "5000"))
	noErr(t, err)
	r.open(t, vRef, posA, a, "200", "20000")
	return r, a, prov
}

func instr(t testing.TB, a shared.AssetID, fill, q, p, proceeds string) ports.SettlementInstruction {
	t.Helper()
	return ports.SettlementInstruction{
		FillID: shared.FillID(fill), VenueID: vRef, PositionID: posA, Asset: a, ProviderID: provA, Lock: commitRef("c-1"),
		Quantity: qty(t, q), Price: price(t, p), Proceeds: money(t, proceeds), ReferencePrice: price(t, "100"), MaxDiscount: bps(t, 500),
	}
}

func nonce(t testing.TB, r *rig) uint64 {
	t.Helper()
	n, err := r.chain.Client.PendingNonceAt(ctx, r.chain.OperatorAddress())
	noErr(t, err)
	return n
}

// ---- D-22: routing by venue ID ----

func TestD22_ExecuteRoutesByVenueIDToARegisteredRoute(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	route := newFakeRoute()
	noErr(t, r.settle.RegisterRoute(vMor, route))
	before := nonce(t, r)
	ins := instr(t, a, "f-mor", "10", "97", "970")
	ins.VenueID = vMor
	rc, err := r.settle.Execute(ctx, ins)
	noErr(t, err)
	if route.settles != 1 || route.seen[0].FillID != "f-mor" || route.seen[0].VenueID != vMor {
		t.Fatalf("route saw %d settles: %+v", route.settles, route.seen)
	}
	if rc.Reference != "fake-f-mor" || rc.FillID != "f-mor" || rc.AlreadySettled {
		t.Fatalf("receipt = %+v, want the route's", rc)
	}
	if nonce(t, r) != before || len(r.f.FillSettledEvents(t)) != 0 {
		t.Fatal("a fill of another venue ID reached FacilityEscrow.settleFill")
	}
	if done, err := r.settle.FillSettled(ctx, "f-mor"); err != nil || !done {
		t.Fatalf("FillSettled of a routed fill = %v, %v", done, err)
	}
}

func TestD22_RefVenueFillsGoToFacilityEscrowNotToOtherRoutes(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	route := newFakeRoute()
	noErr(t, r.settle.RegisterRoute(vMor, route))
	_, err := r.settle.Execute(ctx, instr(t, a, "f-1", "10", "97", "970"))
	noErr(t, err)
	if route.settles != 0 {
		t.Fatal("a RefVenue fill reached the Morpho route")
	}
	if n := len(r.f.FillSettledEvents(t)); n != 1 {
		t.Fatalf("%d FillSettled events on the escrow, want 1", n)
	}
}

func TestD22_ExecuteForAVenueIDWithoutARouteIsNotFound(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	before := nonce(t, r)
	ins := instr(t, a, "f-1", "10", "97", "970")
	ins.VenueID = "venue-nowhere"
	_, err := r.settle.Execute(ctx, ins)
	wantErr(t, err, shared.ErrNotFound)
	if nonce(t, r) != before {
		t.Fatal("a transaction was sent for an unrouted fill")
	}
}

func TestD22_ExecuteForAnAssetOutsideTheVenuesMarketsIsNotFound(t *testing.T) {
	defer unimpl(t)
	r, _, _ := ready(t)
	ins := instr(t, r.assets["NVDAx"], "f-1", "10", "97", "970")
	_, err := r.settle.Execute(ctx, ins)
	wantErr(t, err, shared.ErrNotFound)
}

func TestD22_ExecuteForAnUnregisteredProviderIsNotFound(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	ins := instr(t, a, "f-1", "10", "97", "970")
	ins.ProviderID = "nobody"
	_, err := r.settle.Execute(ctx, ins)
	wantErr(t, err, shared.ErrNotFound)
}

func TestD22_RegisterRouteTwiceOrOverABuiltInVenueIsConflict(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	noErr(t, r.settle.RegisterRoute(vMor, newFakeRoute()))
	wantErr(t, r.settle.RegisterRoute(vMor, newFakeRoute()), shared.ErrConflict)
	wantErr(t, r.settle.RegisterRoute(vRef, newFakeRoute()), shared.ErrConflict) // the RefVenue route is built in
}

func TestD22_ExecuteRejectsAnInvalidInstructionBeforeSendingAnything(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	before := nonce(t, r)
	zeroQty := instr(t, a, "f-1", "10", "97", "970")
	zeroQty.Quantity = shared.ZeroQuantity()
	zeroProceeds := instr(t, a, "f-2", "10", "97", "970")
	zeroProceeds.Proceeds = shared.ZeroMoney()
	noFill := instr(t, a, "", "10", "97", "970")
	for name, ins := range map[string]ports.SettlementInstruction{"zero quantity": zeroQty, "zero proceeds": zeroProceeds, "blank fill id": noFill} {
		_, err := r.settle.Execute(ctx, ins)
		if !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("%s: error = %v, want ErrInvalidValue", name, err)
		}
	}
	if nonce(t, r) != before {
		t.Fatal("an invalid instruction cost a transaction")
	}
}

// ---- D-23: fill IDs and "already settled?" before any retry ----

func TestD23_ExecuteAsksTheRouteIfTheFillIsSettledBeforeSettling(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	route := newFakeRoute()
	noErr(t, r.settle.RegisterRoute(vMor, route))
	route.settled["f-seen"] = ports.SettlementReceipt{Reference: "orig", FillID: "f-seen", Amount: money(t, "970"), BadDebt: money(t, "3")}
	ins := instr(t, a, "f-seen", "10", "97", "970")
	ins.VenueID = vMor
	rc, err := r.settle.Execute(ctx, ins)
	noErr(t, err)
	if route.settles != 0 {
		t.Fatal("Settle ran for a fill the route reports as settled")
	}
	if !rc.AlreadySettled || rc.Reference != "orig" || rc.FillID != "f-seen" || !rc.Amount.Equal(money(t, "970")) || !rc.BadDebt.Equal(money(t, "3")) {
		t.Fatalf("receipt = %+v, want the original with AlreadySettled", rc)
	}
}

func TestD23_ALostReceiptNeverSettlesTheFillTwice(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	route := newFakeRoute()
	route.loseRcpt = true
	noErr(t, r.settle.RegisterRoute(vMor, route))
	ins := instr(t, a, "f-lost", "10", "97", "970")
	ins.VenueID = vMor
	var rc ports.SettlementReceipt
	var err error
	for attempt := 0; attempt < 3; attempt++ { // the use case retries a failed Execute
		if rc, err = r.settle.Execute(ctx, ins); err == nil {
			break
		}
	}
	noErr(t, err)
	if route.settles != 1 {
		t.Fatalf("Settle ran %d times for one fill ID, want exactly 1 (the retry must check first)", route.settles)
	}
	if rc.FillID != "f-lost" || !rc.Amount.Equal(money(t, "970")) {
		t.Fatalf("receipt = %+v", rc)
	}
}

func TestD23_AFreshAdapterAnswersASettledFillFromChainEvents(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	first, err := r.settle.Execute(ctx, instr(t, a, "f-1", "10", "97", "970"))
	noErr(t, err)
	ev := r.f.FillSettledEvents(t)
	if len(ev) != 1 {
		t.Fatalf("%d fills on chain", len(ev))
	}
	// A restarted process: a new adapter with no memory of the receipt.
	fresh, err := evm.NewSettlement(r.cfg)
	noErr(t, err)
	noErr(t, fresh.RegisterProvider(ctx, provA, addrA))
	before, escrowBefore := nonce(t, r), r.f.USDCOf(t, r.f.Escrow.Addr)
	again, err := fresh.Execute(ctx, instr(t, a, "f-1", "10", "97", "970"))
	noErr(t, err)
	if !again.AlreadySettled || again.FillID != "f-1" || !again.Amount.Equal(first.Amount) || !again.BadDebt.Equal(first.BadDebt) {
		t.Fatalf("repeat = %+v, first = %+v", again, first)
	}
	if !strings.EqualFold(again.Reference, ev[0].TxHash.Hex()) || !strings.EqualFold(first.Reference, ev[0].TxHash.Hex()) {
		t.Fatalf("references %q and %q, want the settling transaction hash %s", first.Reference, again.Reference, ev[0].TxHash.Hex())
	}
	if nonce(t, r) != before || r.f.USDCOf(t, r.f.Escrow.Addr).Cmp(escrowBefore) != 0 {
		t.Fatal("the repeat sent a transaction")
	}
	if done, err := fresh.FillSettled(ctx, "f-1"); err != nil || !done {
		t.Fatalf("FillSettled = %v, %v", done, err)
	}
	wantBig(t, "provider stock", r.f.StockOf(t, a, prov), "10000000000000000000")
}

func TestD23_AFillSettledOnChainByAnotherPartyIsNotSettledAgain(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	lock := evmtest.LockRefID(commitRef("c-1"))
	fill := struct {
		FillId         [32]byte
		LockRef        [32]byte
		Venue          common.Address
		PositionId     [32]byte
		Provider       common.Address
		CollateralQty  *big.Int
		UsdcAmount     *big.Int
		MaxDiscountBps uint16
	}{evmtest.FillIDHash("f-ext"), lock, r.f.Market(t, vRef, a).RefVenue.Addr, evmtest.PositionBytes32(posA), prov,
		new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)), big.NewInt(970_000_000), 500}
	r.f.Escrow.SendOperator(t, "settleFill", fill)
	if done, err := r.settle.FillSettled(ctx, "f-ext"); err != nil || !done {
		t.Fatalf("FillSettled = %v, %v", done, err)
	}
	before := nonce(t, r)
	rc, err := r.settle.Execute(ctx, instr(t, a, "f-ext", "10", "97", "970"))
	noErr(t, err)
	if !rc.AlreadySettled || !rc.Amount.Equal(money(t, "970")) {
		t.Fatalf("receipt = %+v", rc)
	}
	if nonce(t, r) != before {
		t.Fatal("a fill already settled on chain cost another transaction")
	}
}

func TestD23_ConcurrentExecutesOfDistinctFillsAllSettle(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	var wg sync.WaitGroup
	errs := make([]error, 5)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("panic: %v", r)
				}
			}()
			_, errs[i] = r.settle.Execute(ctx, instr(t, a, fmt.Sprintf("f-%d", i), "10", "97", "970"))
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("fill %d: %v (operator transactions must be serialised, one nonce at a time)", i, err)
		}
	}
	wantBig(t, "provider stock", r.f.StockOf(t, a, prov), "50000000000000000000")
	if n := len(r.f.FillSettledEvents(t)); n != 5 {
		t.Fatalf("%d fills on chain, want 5", n)
	}
}

// ---- FR-VEN-04 from Go, I7 ----

func TestFR_VEN_04_ExecuteCallsSettleFillOnTheEscrowAndEmitsTheFill(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	rc, err := r.settle.Execute(ctx, instr(t, a, "f-1", "10", "97", "970"))
	noErr(t, err)
	ev := r.f.FillSettledEvents(t)
	if len(ev) != 1 {
		t.Fatalf("%d FillSettled events, want 1", len(ev))
	}
	e := ev[0]
	if common.Hash(evmtest.FillIDHash("f-1")) != e.FillID || e.Venue != r.f.Market(t, vRef, a).RefVenue.Addr || e.Provider != prov {
		t.Fatalf("event %+v does not carry the fill ID, venue and provider", e)
	}
	wantBig(t, "collateralQty", e.CollateralQty, "10000000000000000000")
	wantBig(t, "usdcPaid", e.USDCPaid, "970000000")
	wantBig(t, "debtRepaid", e.DebtRepaid, "970000000")
	wantBig(t, "excessToBorrower", e.ExcessToBorrower, "0")
	wantBig(t, "badDebt", e.BadDebt, "0")
	if !strings.EqualFold(rc.Reference, e.TxHash.Hex()) {
		t.Fatalf("Reference = %q, want the transaction hash %s", rc.Reference, e.TxHash.Hex())
	}
	if !r.f.Escrow.Bool(t, "isFillSettled", [32]byte(evmtest.FillIDHash("f-1"))) {
		t.Fatal("the escrow does not know the fill ID")
	}
}

func TestFR_VEN_04_OnlyTheEscrowCanCallSettleFillOnTheVenue(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	rv := r.f.Market(t, vRef, a).RefVenue
	for name, from := range map[string]common.Address{"operator": r.chain.OperatorAddress(), "provider": prov, "stranger": addr("0x00000000000000000000000000000000000000f1")} {
		if err := rv.CallFrom(from, "settleFill", evmtest.PositionBytes32(posA), big.NewInt(1), big.NewInt(1), prov); err == nil {
			t.Fatalf("%s could call RefVenue.settleFill", name)
		}
	}
}

func TestFR_VEN_04_TheEscrowRejectsAFillIDItAlreadySettled(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	_, err := r.settle.Execute(ctx, instr(t, a, "f-1", "10", "97", "970"))
	noErr(t, err)
	fill := struct {
		FillId         [32]byte
		LockRef        [32]byte
		Venue          common.Address
		PositionId     [32]byte
		Provider       common.Address
		CollateralQty  *big.Int
		UsdcAmount     *big.Int
		MaxDiscountBps uint16
	}{evmtest.FillIDHash("f-1"), evmtest.LockRefID(commitRef("c-1")), r.f.Market(t, vRef, a).RefVenue.Addr, evmtest.PositionBytes32(posA), prov,
		new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)), big.NewInt(970_000_000), 500}
	if err := r.f.Escrow.CallFrom(r.chain.OperatorAddress(), "settleFill", fill); err == nil {
		t.Fatal("the escrow accepted a fill ID twice")
	}
}

// Fills total 3934.875 USDC, within the 5000 USDC locked by ready().
func TestI7_FillsConserveUSDCAndTokensAcrossAllHoldersOnChain(t *testing.T) {
	defer unimpl(t)
	r, a, prov := ready(t)
	rv := r.f.Market(t, vRef, a).RefVenue.Addr
	borrower := evmtest.BorrowerAddress(posA)
	holders := []common.Address{r.f.Escrow.Addr, rv, prov, borrower, r.chain.OperatorAddress()}
	sumUSDC := func() *big.Int {
		s := new(big.Int)
		for _, h := range holders {
			s.Add(s, r.f.USDCOf(t, h))
		}
		return s
	}
	sumStock := func() *big.Int {
		s := new(big.Int)
		for _, h := range holders {
			s.Add(s, r.f.StockOf(t, a, h))
		}
		return s
	}
	usdc0, stock0 := sumUSDC(), sumStock()
	for i, c := range []struct{ q, p, proceeds string }{{"10", "97", "970"}, {"30", "98", "2940"}, {"0.25", "99.5", "24.875"}} {
		_, err := r.settle.Execute(ctx, instr(t, a, fmt.Sprintf("f-%d", i), c.q, c.p, c.proceeds))
		noErr(t, err)
		if sumUSDC().Cmp(usdc0) != 0 || sumStock().Cmp(stock0) != 0 {
			t.Fatalf("after fill %d USDC or tokens are not conserved (I7)", i)
		}
	}
	// the escrow holds exactly the providers' balances
	total, locked, free := r.f.EscrowOf(t, prov)
	if new(big.Int).Add(locked, free).Cmp(total) != 0 {
		t.Fatal("total != locked + free")
	}
	if r.f.USDCOf(t, r.f.Escrow.Addr).Cmp(total) != 0 {
		t.Fatalf("escrow USDC %s != provider total %s", r.f.USDCOf(t, r.f.Escrow.Addr), total)
	}
	// tokens out of the position equal tokens to the provider
	coll, _ := r.f.PositionRaw(t, vRef, a, posA)
	got := new(big.Int).Add(coll, r.f.StockOf(t, a, prov))
	wantBig(t, "position collateral + provider tokens", got, "200000000000000000000")
}

// ---- D-12 decimals, FR-ESC-05 money movements, D-50 custody ----

func TestD12_ExecuteConvertsEighteenDecimalQuantitiesExactly(t *testing.T) {
	defer unimpl(t)
	r, a, _ := ready(t)
	q := qty(t, "0.123456789012345678")
	p := price(t, "97")
	proceeds, err := shared.Notional(q, p, shared.RoundDown)
	noErr(t, err)
	ins := instr(t, a, "f-dec", "1", "97", "97")
	ins.Quantity, ins.Proceeds = q, proceeds
	_, err = r.settle.Execute(ctx, ins)
	noErr(t, err)
	e := r.f.FillSettledEvents(t)[0]
	wantBig(t, "collateralQty", e.CollateralQty, "123456789012345678")
	wantBig(t, "usdcPaid", e.USDCPaid, proceeds.Micros().String())
}

func TestFR_ESC_05_DepositAndWithdrawMoveUSDCBetweenTheProviderWalletAndTheEscrow(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	prov := r.provider(t, provA, addrA)
	wallet0 := r.f.USDCOf(t, prov)
	_, err := r.settle.Deposit(ctx, provA, money(t, "1500.5"))
	noErr(t, err)
	total, locked, free := r.f.EscrowOf(t, prov)
	wantBig(t, "escrow total", total, "1500500000")
	wantBig(t, "escrow locked", locked, "0")
	wantBig(t, "escrow free", free, "1500500000")
	if d := new(big.Int).Sub(wallet0, r.f.USDCOf(t, prov)); d.Cmp(big.NewInt(1_500_500_000)) != 0 {
		t.Fatalf("the provider's wallet paid %s", d)
	}
	_, err = r.settle.Withdraw(ctx, provA, money(t, "500.25"))
	noErr(t, err)
	total, _, _ = r.f.EscrowOf(t, prov)
	wantBig(t, "escrow total after withdraw", total, "1000250000")
	if d := new(big.Int).Sub(r.f.USDCOf(t, prov), wallet0); d.Cmp(big.NewInt(-1_000_250_000)) != 0 {
		t.Fatalf("wallet delta after withdraw = %s", d)
	}
	b, err := r.settle.Balances(ctx, provA)
	noErr(t, err)
	wantMoney(t, "Balances.Total", b.Total, "1000.25")
}

func TestFR_ESC_05_DepositOfANonPositiveAmountIsInvalidAndSendsNothing(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	r.provider(t, provA, addrA)
	for _, amount := range []shared.Money{shared.ZeroMoney(), mustNeg(t, money(t, "1"))} {
		_, err := r.settle.Deposit(ctx, provA, amount)
		wantErr(t, err, shared.ErrInvalidValue)
		_, err = r.settle.Withdraw(ctx, provA, amount)
		wantErr(t, err, shared.ErrInvalidValue)
		_, err = r.settle.Lock(ctx, commitRef("c"), provA, amount)
		wantErr(t, err, shared.ErrInvalidValue)
	}
}

func mustNeg(t testing.TB, m shared.Money) shared.Money {
	t.Helper()
	n, err := m.Neg()
	noErr(t, err)
	return n
}

func TestD50_TheProviderAddressIsTheAddressOfTheKeyFromConfig(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	got := r.provider(t, provA, addrA)
	if got != evmtest.ProviderAddress(addrA) {
		t.Fatalf("ProviderAddress = %s, want %s", got.Hex(), evmtest.ProviderAddress(addrA).Hex())
	}
	if _, ok := r.settle.ProviderAddress("nobody"); ok {
		t.Fatal("an unregistered provider has an address")
	}
}

func TestD50_RegisterProviderFailsWhenNoKeyIsConfigured(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	cfg := r.cfg
	cfg.ProviderKey = func(string) (*ecdsa.PrivateKey, error) { return nil, errors.New("no key") }
	s, err := evm.NewSettlement(cfg)
	noErr(t, err)
	wantErr(t, s.RegisterProvider(ctx, provA, addrA), shared.ErrInvalidValue)
	_, err = s.Balances(ctx, provA)
	wantErr(t, err, shared.ErrNotFound)
}

// ---- config, hook, determinism ----

func TestD22_NewSettlementValidatesItsConfig(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	for name, mut := range map[string]func(*evm.Config){
		"nil client":       func(c *evm.Config) { c.Client = nil },
		"nil operator":     func(c *evm.Config) { c.Operator = nil },
		"nil clock":        func(c *evm.Config) { c.Clock = nil },
		"nil provider key": func(c *evm.Config) { c.ProviderKey = nil },
		"duplicate market": func(c *evm.Config) { c.Markets = append(c.Markets, c.Markets[0]) },
	} {
		cfg := r.cfg
		cfg.Markets = append([]evm.Market(nil), r.cfg.Markets...)
		mut(&cfg)
		if _, err := evm.NewSettlement(cfg); !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("%s: error = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestD22_BeforeSendRunsBeforeEveryTransactionAndItsErrorAbortsTheSend(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	cfg := r.cfg
	calls := 0
	var failNext bool
	cfg.BeforeSend = func(c context.Context) error {
		calls++
		if failNext {
			return errors.New("sync failed")
		}
		return r.cfg.BeforeSend(c)
	}
	s, err := evm.NewSettlement(cfg)
	noErr(t, err)
	noErr(t, s.RegisterProvider(ctx, provA, addrA))
	addrP, _ := s.ProviderAddress(provA)
	r.f.FundProvider(t, addrP)
	_, err = s.Deposit(ctx, provA, money(t, "100"))
	noErr(t, err)
	_, err = s.Lock(ctx, commitRef("c-1"), provA, money(t, "10"))
	noErr(t, err)
	if calls < 3 { // approve, deposit, lock
		t.Fatalf("BeforeSend ran %d times for approve, deposit and lock", calls)
	}
	failNext = true
	before := nonce(t, r)
	if _, err = s.Lock(ctx, commitRef("c-2"), provA, money(t, "10")); err == nil {
		t.Fatal("a failing BeforeSend did not fail the call")
	}
	if nonce(t, r) != before {
		t.Fatal("a transaction was sent although BeforeSend failed")
	}
}

func TestD22_ReceiptsCarryTheClocksInstantNotTheChains(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, false)
	r.provider(t, provA, addrA)
	rc, err := r.settle.Deposit(ctx, provA, money(t, "1"))
	noErr(t, err)
	if !rc.SettledAt.Equal(t0) {
		t.Fatalf("SettledAt = %v, want the clock's %v", rc.SettledAt, t0)
	}
	if !strings.HasPrefix(rc.Reference, "0x") || len(rc.Reference) != 66 {
		t.Fatalf("Reference = %q, want a 0x-prefixed transaction hash", rc.Reference)
	}
}

// NFR-02: the same operations on two fresh chains give the same domain-visible results.
func TestNFR_02_TheEvmSettlementIsDeterministicForTheSameOperations(t *testing.T) {
	defer unimpl(t)
	type outcome struct {
		receipts []string
		balances string
		position string
		fills    []string
	}
	run := func(t *testing.T) outcome {
		r, a, prov := ready(t)
		var o outcome
		for i, c := range []struct{ q, p, proceeds string }{{"10", "97", "970"}, {"30", "98", "2940"}} {
			rc, err := r.settle.Execute(ctx, instr(t, a, fmt.Sprintf("f-%d", i), c.q, c.p, c.proceeds))
			noErr(t, err)
			o.receipts = append(o.receipts, fmt.Sprintf("%s|%s|%s|%v|%v", rc.FillID, rc.Amount, rc.BadDebt, rc.AlreadySettled, rc.SettledAt))
		}
		rc, err := r.settle.Unlock(ctx, commitRef("c-1"))
		noErr(t, err)
		o.receipts = append(o.receipts, fmt.Sprintf("%s|%v", rc.Amount, rc.AlreadySettled))
		b, err := r.settle.Balances(ctx, provA)
		noErr(t, err)
		o.balances = fmt.Sprintf("%s/%s/%s", b.Total, b.Locked, b.Free)
		col, debt, _ := r.f.PositionState(t, vRef, a, posA)
		o.position = fmt.Sprintf("%s/%s/%s", col, debt, r.f.StockOf(t, a, prov))
		for _, e := range r.f.FillSettledEvents(t) {
			o.fills = append(o.fills, fmt.Sprintf("%x|%s|%s|%s|%s", e.FillID, e.USDCPaid, e.DebtRepaid, e.CollateralQty, e.BadDebt))
		}
		return o
	}
	a, b := run(t), run(t)
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatalf("two runs differ:\n%+v\n%+v", a, b)
	}
}
