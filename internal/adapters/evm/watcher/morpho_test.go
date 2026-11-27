package watcher_test

import (
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/watcher"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// FR-MOR-04 (a position liquidated elsewhere cancels its request with LiquidatedElsewhere) and D-26 (the watcher issues the
// cancel after N confirmations), for Morpho Blue on the Base fork state of testdata/fork (D-29). Morpho has no queue mark, so
// anyone can liquidate an unhealthy position at any time; the watcher follows the market's Liquidate events.

// morphoRig is the fork with the facility deployed, a fake LiquidationService and a cursor.
type morphoRig struct {
	f      *evmtest.Fork
	ff     *evmtest.ForkFacility
	svc    *fakeLiq
	cursor *memCursor
}

func newMorphoRig(t *testing.T) *morphoRig {
	t.Helper()
	f := evmtest.NewFork(t)
	return &morphoRig{f: f, ff: evmtest.DeployForkFacility(t, f, evmtest.TriggerBelowLltv(f.M), evmtest.FullCapBps(f.M)), svc: newFakeLiq(), cursor: &memCursor{}}
}

func (r *morphoRig) config(n uint64) watcher.Config {
	return watcher.Config{
		Client: r.f.Chain.Client, Liquidation: r.svc, Cursor: r.cursor, Confirmations: n,
		MorphoVenues: []watcher.MorphoVenue{{ID: vMor, Morpho: r.f.Morpho.Addr, MarketID: r.f.MarketID()}},
	}
}

func (r *morphoRig) watcher(t *testing.T, n uint64) *watcher.Watcher {
	t.Helper()
	w, err := watcher.New(r.config(n))
	noErr(t, err)
	return w
}

func (r *morphoRig) head(t *testing.T) uint64 { return r.f.Chain.HeadNumber(t) }

func (r *morphoRig) mineTo(t *testing.T, block uint64) {
	t.Helper()
	if h := r.head(t); block > h {
		r.f.Chain.Mine(t, int(block-h))
	}
}

// openAndCrash opens a position of 100 tokens against 6000 debt at 100 per token (healthy) and then drops the price to 50,
// which puts it above the LLTV (ratio 1.2). It returns nothing; the position is liquidatable by anyone through Morpho.
func (r *morphoRig) openAndCrash(t *testing.T, pos shared.PositionID) {
	t.Helper()
	r.f.SetOraclePrice(t, price(t, "100"))
	r.ff.OpenPosition(t, pos, qty(t, "100"), money(t, "6000"))
	r.f.SetOraclePrice(t, price(t, "50"))
}

func TestFR_MOR_04_APositionLiquidatedElsewhereCancelsWithLiquidatedElsewhereAfterNConfirmations(t *testing.T) {
	defer unimpl(t)
	r := newMorphoRig(t)
	r.openAndCrash(t, posA)
	r.svc.set(vMor, posA, view("r1", vMor, posA, shared.RequestStateQueued))
	w := r.watcher(t, 5)

	r.f.Liquidate(t, posA, qty(t, "10"))
	b := r.head(t) // the Liquidate transaction's block
	noErr(t, w.Poll(ctx))
	if _, c := r.svc.counts(); c != 0 {
		t.Fatal("cancelled before any confirmation")
	}
	r.mineTo(t, b+4)
	noErr(t, w.Poll(ctx))
	if _, c := r.svc.counts(); c != 0 {
		t.Fatal("cancelled with N-1 confirmations")
	}
	r.mineTo(t, b+5)
	noErr(t, w.Poll(ctx))
	cures, cancels := r.svc.counts()
	if cures != 0 || cancels != 1 {
		t.Fatalf("cures %d cancels %d, want 0 and 1", cures, cancels)
	}
	c := r.svc.cancels[0]
	if c.Reason != shared.CancelReasonLiquidatedElsewhere || c.RequestID != "r1" || c.VenueID != vMor || c.IdempotencyKey == "" {
		t.Fatalf("cancel = %+v", c)
	}
	noErr(t, w.Poll(ctx))
	if _, c := r.svc.counts(); c != 1 {
		t.Fatalf("a second pass repeated the cancel (%d)", c)
	}
}

func TestFR_MOR_04_TheCancelIsAPureFunctionOfTheChainEvent(t *testing.T) {
	defer unimpl(t)
	var keys [2]string
	for i := range keys {
		r := newMorphoRig(t)
		r.openAndCrash(t, posA)
		r.svc.set(vMor, posA, view("r1", vMor, posA, shared.RequestStateQueued))
		r.f.Liquidate(t, posA, qty(t, "10"))
		r.mineTo(t, r.head(t)+3)
		noErr(t, r.watcher(t, 3).Poll(ctx))
		if _, c := r.svc.counts(); c != 1 {
			t.Fatalf("run %d: %d cancels", i, c)
		}
		keys[i] = r.svc.cancels[0].IdempotencyKey
	}
	// the transaction hashes differ between two chains only if the chains differ; the dump and the inputs are equal
	// and so are the keys, hash included
	if keys[0] != keys[1] {
		t.Fatalf("idempotency keys differ between identical runs: %s vs %s", keys[0], keys[1])
	}
}

func TestFR_MOR_04_OnlyLiveRequestsOfThePositionAreCancelled(t *testing.T) {
	defer unimpl(t)
	r := newMorphoRig(t)
	r.openAndCrash(t, posA)
	r.svc.set(vMor, posA,
		view("done", vMor, posA, shared.RequestStateFilled),
		view("q", vMor, posA, shared.RequestStateQueued),
		view("a", vMor, posA, shared.RequestStateInAuction))
	r.svc.set(vMor, posB, view("other", vMor, posB, shared.RequestStateQueued))
	r.f.Liquidate(t, posA, qty(t, "10"))
	r.mineTo(t, r.head(t)+2)
	noErr(t, r.watcher(t, 2).Poll(ctx))
	if len(r.svc.order) != 2 || r.svc.order[0] != "cancel:q" || r.svc.order[1] != "cancel:a" {
		t.Fatalf("commands = %v, want cancel q then a", r.svc.order)
	}
}

func TestFR_MOR_04_AMorphoLiquidationOfAnotherMarketIsIgnored(t *testing.T) {
	defer unimpl(t)
	r := newMorphoRig(t)
	r.openAndCrash(t, posA)
	r.svc.set(vMor, posA, view("r1", vMor, posA, shared.RequestStateQueued))
	cfg := r.config(2)
	cfg.MorphoVenues[0].MarketID = [32]byte{1} // another market ID
	w, err := watcher.New(cfg)
	noErr(t, err)
	r.f.Liquidate(t, posA, qty(t, "10"))
	r.mineTo(t, r.head(t)+2)
	noErr(t, w.Poll(ctx))
	if cures, cancels := r.svc.counts(); cures+cancels != 0 {
		t.Fatalf("cures %d cancels %d for a liquidation of another market", cures, cancels)
	}
}

func TestFR_MOR_04_AFillThroughTheAdapterIsNotMistakenForALiquidationElsewhere(t *testing.T) {
	defer unimpl(t)
	r := newMorphoRig(t)
	f, ff := r.f, r.ff
	f.SetOraclePrice(t, price(t, "100"))
	below := f.M.LltvBP() - 200
	debt := new(big.Int).Div(big.NewInt(20000*below), big.NewInt(10000))
	ff.OpenPosition(t, posA, qty(t, "200"), money(t, debt.String()))
	r.svc.set(vMor, posA, view("r1", vMor, posA, shared.RequestStateQueued))

	token := f.Stock.Addr
	head := f.Chain.HeadTime(t)
	ff.Phases.SendOperator(t, "setPhase", token, uint8(1), uint64(head.Unix()+86400))
	prov := evmtest.ProviderAddress("0xA1")
	pk, err := evmtest.ProviderKey("0xA1")
	noErr(t, err)
	f.FundProvider(t, prov)
	f.USDC.Send(t, pk, "approve", ff.Escrow.Addr, big.NewInt(2_000_000_000))
	ff.Escrow.Send(t, pk, "deposit", big.NewInt(2_000_000_000))
	lock := [32]byte(evmtest.LockRefID(commitRef("c-1")))
	ff.Escrow.SendOperator(t, "lock", lock, prov, big.NewInt(1_000_000_000))
	fill := struct {
		FillId         [32]byte
		LockRef        [32]byte
		Venue          common.Address
		PositionId     [32]byte
		Provider       common.Address
		CollateralQty  *big.Int
		UsdcAmount     *big.Int
		MaxDiscountBps uint16
	}{evmtest.FillIDHash("f-1"), lock, ff.Adapter.Addr, evmtest.PositionBytes32(posA), prov,
		new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)), big.NewInt(970_000_000), 500}
	ff.Escrow.SendOperator(t, "settleFill", fill)
	if coll, _ := f.PositionRaw(t, posA); coll.String() != "190000000000000000000" {
		t.Fatalf("collateral after the fill = %s", coll)
	}
	r.mineTo(t, r.head(t)+3)
	noErr(t, r.watcher(t, 3).Poll(ctx))
	if cures, cancels := r.svc.counts(); cures+cancels != 0 {
		t.Fatalf("the facility's own fill caused cures %d cancels %d", cures, cancels)
	}
}

func TestD26_NewAcceptsMorphoVenuesAloneAndValidatesThem(t *testing.T) {
	defer unimpl(t)
	r := newMorphoRig(t)
	if _, err := watcher.New(r.config(1)); err != nil {
		t.Fatalf("a config with only Morpho venues was rejected: %v", err)
	}
	cases := map[string]func(*watcher.Config){
		"blank venue ID":   func(c *watcher.Config) { c.MorphoVenues[0].ID = "" },
		"duplicate market": func(c *watcher.Config) { c.MorphoVenues = append(c.MorphoVenues, c.MorphoVenues[0]) },
	}
	for name, mutate := range cases {
		cfg := r.config(1)
		mutate(&cfg)
		if _, err := watcher.New(cfg); err == nil || !isInvalid(err) {
			t.Fatalf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
	cfg := r.config(1)
	cfg.MorphoVenues = nil
	if _, err := watcher.New(cfg); err == nil || !isInvalid(err) {
		t.Fatalf("no venues at all: err = %v, want ErrInvalidValue", err)
	}
}

// M9 exit criterion: scenario 02 runs on the fork state, then one position is liquidated elsewhere (through Morpho's own
// liquidation, by an unrelated account) and the watcher cancels its live request with LiquidatedElsewhere.
func TestFR_MOR_04_Scenario02OnTheForkThenAPositionLiquidatedElsewhereIsDetectedByTheWatcher(t *testing.T) {
	defer unimpl(t)
	root := evmtest.RepoRoot()
	load := func() *scenario.Scenario {
		sc, err := scenario.Load(filepath.Join(root, "testdata", "scenarios", "02_moderate_shock.yaml"))
		noErr(t, err)
		return sc
	}
	nb, run := evmtest.NewForkScenarioBackend(t, load())
	rep, err := scenario.Run(ctx, load(), scenario.Options{Root: root, NewBackend: nb})
	noErr(t, err)
	if len(rep.Fills) == 0 {
		t.Fatal("scenario 2 settled no fills on the fork")
	}
	ff := run.Facility
	pos := shared.PositionID("pos-3")
	coll, _ := ff.PositionRaw(t, pos)
	if coll.Sign() == 0 {
		t.Fatal("pos-3 has no collateral left after the scenario")
	}

	// the borrower's remaining collateral is now worth less than its debt: anyone may liquidate it on Morpho
	ff.SetOraclePrice(t, price(t, "30"))
	svc := newFakeLiq()
	borrower := evm.BorrowerAddress(pos)
	svc.set("venue-1", shared.PositionID(lower(borrower)), view("req-pos-3", "venue-1", shared.PositionID(lower(borrower)), shared.RequestStateQueued))
	w, err := watcher.New(watcher.Config{
		Client: ff.Chain.Client, Liquidation: svc, Cursor: &memCursor{}, Confirmations: 4,
		MorphoVenues: []watcher.MorphoVenue{{ID: "venue-1", Morpho: ff.Morpho.Addr, MarketID: ff.MarketID()}},
	})
	noErr(t, err)
	ff.Liquidate(t, pos, evmtest.QuantityOf(coll))
	if left, _ := ff.PositionRaw(t, pos); left.Sign() != 0 {
		t.Fatalf("Morpho left %s collateral after seizing it all", left)
	}
	ff.Chain.Mine(t, 4)
	noErr(t, w.Poll(ctx))
	_, cancels := svc.counts()
	if cancels != 1 || svc.cancels[0].Reason != shared.CancelReasonLiquidatedElsewhere || svc.cancels[0].RequestID != "req-pos-3" {
		t.Fatalf("cancels = %d %+v", cancels, svc.cancels)
	}
}
