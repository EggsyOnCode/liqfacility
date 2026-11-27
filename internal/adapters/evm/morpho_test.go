package evm_test

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Milestone M9 (L14-morpho): the Morpho adapter on the Base fork state. The state is the committed anvil --dump-state of
// testdata/fork (D-29), loaded with --load-state; nothing here uses the network (FR-MOR-06).
//
// Requirement IDs: FR-MOR-01 (market on the fork), FR-MOR-04 (limits stated in the README), FR-MOR-05 (Go bindings behind
// VenueGateway and Settlement), FR-MOR-06 (reproducible, offline). The Solidity side is specified by
// contracts/test/fork/MorphoAdapter.t.sol.

// ---- FR-MOR-01 and FR-MOR-06: the committed artefacts ----

func TestFR_MOR_01_TheManifestPinsABaseBlockAndTheRealBaseContracts(t *testing.T) {
	m := evmtest.LoadForkManifest(t)
	if m.Block == 0 {
		t.Fatal("manifest block is zero: the fork block must be pinned")
	}
	if want := fmt.Sprintf("base-%d.json", m.Block); m.Dump != want {
		t.Fatalf("dump = %q, want %q", m.Dump, want)
	}
	if !strings.EqualFold(m.Morpho, evmtest.BaseMorphoBlue) {
		t.Fatalf("morpho = %s, want the real Base Morpho Blue %s", m.Morpho, evmtest.BaseMorphoBlue)
	}
	if !strings.EqualFold(m.USDC, evmtest.BaseUSDC) {
		t.Fatalf("usdc = %s, want the real Base USDC %s", m.USDC, evmtest.BaseUSDC)
	}
	for name, a := range map[string]string{"stock": m.Stock, "oracle": m.Oracle, "oracleOwner": m.OracleOwner, "irm": m.IRM} {
		if !common.IsHexAddress(a) {
			t.Fatalf("%s = %q is not an address", name, a)
		}
	}
	if lltv := m.Lltv(); lltv.Sign() <= 0 || lltv.Cmp(big.NewInt(1e18)) >= 0 {
		t.Fatalf("lltv = %s, want in (0, 1e18)", lltv)
	}
	if id := common.HexToHash(m.MarketID); id == (common.Hash{}) || len(m.MarketID) != 66 {
		t.Fatalf("marketId = %q, want a 32-byte hex string", m.MarketID)
	}
}

// PROVISIONAL D-L14-01: scenario 02 positions declare lltv_bp 8000, so the fork market's LLTV is 0.80 (enabled on the fork
// by impersonating Morpho's owner, since 0.80 is not among Morpho's launch LLTVs).
func TestFR_MOR_01_TheMarketLltvMatchesTheGoldenScenariosPositions(t *testing.T) {
	m := evmtest.LoadForkManifest(t)
	sc := loadSc(t, "02_moderate_shock")
	for _, p := range sc.Positions {
		if int64(p.LLTVBP) != m.LltvBP() {
			t.Fatalf("position %s has lltv_bp %d, the fork market has %d", p.ID, p.LLTVBP, m.LltvBP())
		}
	}
}

func TestFR_MOR_01_TheDumpIsCommittedAndHoldsTheRealContractsAndTheMarket(t *testing.T) {
	m := evmtest.LoadForkManifest(t)
	raw, err := os.ReadFile(m.DumpPath())
	noErr(t, err)
	if len(raw) < 10_000 {
		t.Fatalf("dump is %d bytes: too small to hold Morpho Blue", len(raw))
	}
	var dump struct {
		Accounts map[string]struct {
			Code string `json:"code"`
		} `json:"accounts"`
	}
	noErr(t, json.Unmarshal(raw, &dump))
	code := func(addr string) int {
		for k, v := range dump.Accounts {
			if strings.EqualFold(k, addr) {
				return len(v.Code)
			}
		}
		return 0
	}
	for name, a := range map[string]string{"Morpho Blue": m.Morpho, "USDC": m.USDC, "MockStockToken": m.Stock, "ReplayPriceOracle": m.Oracle} {
		if code(a) < 10 {
			t.Fatalf("the dump has no code for %s at %s", name, a)
		}
	}
}

func TestFR_MOR_01_TheLoadedStateHoldsTheMarketWithItsLltvAndIrmEnabled(t *testing.T) {
	f := evmtest.NewFork(t)
	if code, err := f.Chain.Client.CodeAt(ctx, f.Morpho.Addr, nil); err != nil || len(code) < 1000 {
		t.Fatalf("Morpho Blue code at %s: %d bytes, %v", f.Morpho.Addr, len(code), err)
	}
	out := f.Morpho.Call(t, "idToMarketParams", f.MarketID())
	want := []common.Address{f.Params.LoanToken, f.Params.CollateralToken, f.Params.Oracle, f.Params.Irm}
	for i, w := range want {
		if got, _ := out[i].(common.Address); got != w {
			t.Fatalf("market param %d = %v, want %v", i, out[i], w)
		}
	}
	if got, ok := out[4].(*big.Int); !ok || got.Cmp(f.M.Lltv()) != 0 {
		t.Fatalf("market lltv = %v, want %s", out[4], f.M.Lltv())
	}
	if !f.Morpho.Bool(t, "isLltvEnabled", f.M.Lltv()) || !f.Morpho.Bool(t, "isIrmEnabled", f.Params.Irm) {
		t.Fatal("the market's LLTV or IRM is not enabled on Morpho")
	}
}

func TestFR_MOR_01_ThePinnedBlockPredatesTheGoldenScenarios(t *testing.T) {
	// Chain time follows the scenario clock forward only, so the dump's head must be older than the scenarios' start.
	f := evmtest.NewFork(t)
	limit := time.Date(2026, 2, 6, 14, 0, 0, 0, time.UTC) // scenario 02 starts at 15:00
	if !f.Chain.HeadTime(t).Before(limit) {
		t.Fatalf("dump head block is at %v, must be before %v", f.Chain.HeadTime(t), limit)
	}
	if f.Chain.HeadNumber(t) < f.M.Block {
		t.Fatalf("head %d is older than the pinned block %d", f.Chain.HeadNumber(t), f.M.Block)
	}
}

func TestFR_MOR_01_ASetupScriptPinsTheForkBlockAndDumpsTheState(t *testing.T) {
	m := evmtest.LoadForkManifest(t)
	path := filepath.Join(evmtest.RepoRoot(), "scripts", "fork", "setup.sh")
	info, err := os.Stat(path)
	noErr(t, err)
	if info.Mode()&0o111 == 0 {
		t.Fatalf("%s is not executable", path)
	}
	b, err := os.ReadFile(path)
	noErr(t, err)
	s := string(b)
	for _, want := range []string{"https://mainnet.base.org", "--fork-url", "--fork-block-number", "--dump-state", fmt.Sprint(m.Block), "testdata/fork"} {
		if !strings.Contains(s, want) {
			t.Fatalf("setup.sh does not contain %q", want)
		}
	}
}

func TestFR_MOR_06_OnlyTheRefreshScriptTouchesTheNetwork(t *testing.T) {
	root := evmtest.RepoRoot()
	files, err := filepath.Glob(filepath.Join(root, "scripts", "fork", "*.sh"))
	noErr(t, err)
	var sawForge bool
	for _, f := range files {
		b, err := os.ReadFile(f)
		noErr(t, err)
		if filepath.Base(f) == "setup.sh" {
			continue
		}
		if strings.Contains(string(b), "--fork-url") || strings.Contains(string(b), "mainnet.base.org") {
			t.Fatalf("%s uses the live RPC; only setup.sh (the refresh script) may", f)
		}
		if filepath.Base(f) == "forge-test.sh" {
			sawForge = true
			if !strings.Contains(string(b), "--load-state") {
				t.Fatalf("forge-test.sh must serve the forge fork tests from `anvil --load-state`")
			}
		}
	}
	if !sawForge {
		t.Fatal("scripts/fork/forge-test.sh is missing: it starts anvil --load-state and runs the forge fork tests (make forge-test calls it)")
	}
	b, err := os.ReadFile(filepath.Join(root, "internal", "adapters", "evm", "evmtest", "fork.go"))
	noErr(t, err)
	if strings.Contains(string(b), `"--fork-url"`) || !strings.Contains(string(b), `"--load-state"`) {
		t.Fatal("the Go fork harness must start anvil with --load-state and never --fork-url")
	}
}

func TestFR_MOR_06_TwoLoadsOfTheDumpGiveTheSameState(t *testing.T) {
	a, b := evmtest.NewFork(t), evmtest.NewFork(t)
	if a.Chain.HeadNumber(t) != b.Chain.HeadNumber(t) {
		t.Fatalf("heads differ: %d vs %d", a.Chain.HeadNumber(t), b.Chain.HeadNumber(t))
	}
	if !a.Chain.HeadTime(t).Equal(b.Chain.HeadTime(t)) {
		t.Fatalf("head times differ: %v vs %v", a.Chain.HeadTime(t), b.Chain.HeadTime(t))
	}
	ma, mb := a.Morpho.Call(t, "market", a.MarketID()), b.Morpho.Call(t, "market", b.MarketID())
	if fmt.Sprint(ma) != fmt.Sprint(mb) {
		t.Fatalf("market state differs: %v vs %v", ma, mb)
	}
	if a.Oracle.Big(t, "price").Cmp(b.Oracle.Big(t, "price")) != 0 {
		t.Fatal("oracle price differs")
	}
}

// ---- FR-MOR-04: the README states the limits ----

func TestFR_MOR_04_TheReadmeHasAMorphoSectionStatingTheLimits(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(evmtest.RepoRoot(), "README.md"))
	noErr(t, err)
	lines := strings.Split(string(b), "\n")
	var section []string
	in := false
	for _, l := range lines {
		if strings.HasPrefix(l, "## ") {
			in = strings.HasPrefix(l, "## Morpho")
			continue
		}
		if in {
			section = append(section, l)
		}
	}
	if len(section) == 0 {
		t.Fatal("README.md has no `## Morpho` section")
	}
	text := strings.ToLower(strings.Join(section, "\n"))
	for _, want := range []string{
		"above the lltv", "standard liquidation", "cannot block withdrawals", "liquidatedelsewhere",
		"authoriz", "fork", "--load-state",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the README's Morpho section does not mention %q", want)
		}
	}
}

// ---- FR-MOR-05: the Go adapter drives the contract ----

// forkRig is the fork with the facility deployed and the evm adapters over it. The fake clock starts an hour after the
// dump's head block; chain time follows the clock.
type forkRig struct {
	f      *evmtest.Fork
	ff     *evmtest.ForkFacility
	clk    *fakeclock.Clock
	cfg    evm.Config
	settle *evmtest.ForkFundingSettlement
	gw     *evm.VenueGateway
	asset  shared.AssetID
}

func newForkRig(t *testing.T) *forkRig {
	t.Helper()
	f := evmtest.NewFork(t)
	ff := evmtest.DeployForkFacility(t, f, evmtest.TriggerBelowLltv(f.M), evmtest.FullCapBps(f.M))
	clk := fakeclock.New(f.Chain.HeadTime(t).Add(time.Hour))
	asset := mkAsset(t, "TSLAx")
	cfg := ff.EVMConfig(clk, f.Chain.FollowClock(clk.Now), vMor, asset)
	s, err := evm.NewSettlement(cfg)
	noErr(t, err)
	gw, err := evm.NewVenueGateway(cfg)
	noErr(t, err)
	return &forkRig{f: f, ff: ff, clk: clk, cfg: cfg, asset: asset, gw: gw,
		settle: &evmtest.ForkFundingSettlement{Settlement: s, F: ff, T: t, Addresses: map[shared.ProviderID]common.Address{}}}
}

// debtAt is the debt of a 200-token position that sits `below` basis points under the LLTV at 100 per token.
func (r *forkRig) debtAt(below int64) string {
	return fmt.Sprint(20000 * (r.f.M.LltvBP() - below) / 10000)
}

// ready registers and funds provider prov-1 (10 000 deposited, 5 000 locked under c-1), sets the price to 100, opens posA
// with 200 tokens at LLTV-2% and publishes Closed.
func (r *forkRig) ready(t *testing.T) common.Address {
	t.Helper()
	prov := r.provider(t)
	r.f.SetOraclePrice(t, price(t, "100"))
	r.ff.OpenPosition(t, posA, qty(t, "200"), money(t, r.debtAt(200)))
	noErr(t, r.gw.TrackPosition(vMor, posA))
	noErr(t, r.gw.PublishPhase(ctx, r.asset, shared.MarketPhaseClosed, r.clk.Now().Add(24*time.Hour)))
	return prov
}

func (r *forkRig) provider(t *testing.T) common.Address {
	t.Helper()
	noErr(t, r.settle.RegisterProvider(ctx, provA, addrA))
	prov, ok := r.settle.ProviderAddress(provA)
	if !ok {
		t.Fatal("registered provider has no address")
	}
	_, err := r.settle.Deposit(ctx, provA, money(t, "10000"))
	noErr(t, err)
	_, err = r.settle.Lock(ctx, commitRef("c-1"), provA, money(t, "5000"))
	noErr(t, err)
	return prov
}

func (r *forkRig) instr(t *testing.T, fill, q, p, proceeds string) ports.SettlementInstruction {
	t.Helper()
	ins := instr(t, r.asset, fill, q, p, proceeds)
	ins.VenueID = vMor
	return ins
}

func approxMicros(t testing.TB, what string, got shared.Money, want *big.Int, tol int64) {
	t.Helper()
	diff := new(big.Int).Sub(got.Micros(), want)
	if diff.CmpAbs(big.NewInt(tol)) > 0 {
		t.Fatalf("%s = %s micros, want %s +-%d", what, got.Micros(), want, tol)
	}
}

func microsOfMoney(t testing.TB, s string) *big.Int { t.Helper(); return money(t, s).Micros() }

func TestFR_MOR_05_GeneratedBindingsDriveTheDeployedAdapter(t *testing.T) {
	r := newForkRig(t)
	r.ff.OpenPosition(t, posA, qty(t, "200"), money(t, r.debtAt(200)))
	c, err := bindings.NewMorphoClosedMarketAdapter(r.ff.Adapter.Addr, r.f.Chain.Client)
	noErr(t, err)
	opts := &bind.CallOpts{Context: ctx}
	id, err := c.MarketId(opts)
	noErr(t, err)
	if common.Hash(id) != common.HexToHash(r.f.M.MarketID) {
		t.Fatalf("marketId = %x, want %s", id, r.f.M.MarketID)
	}
	if morpho, err := c.Morpho(opts); err != nil || morpho != r.f.Morpho.Addr {
		t.Fatalf("morpho = %v, %v", morpho, err)
	}
	if tr, err := c.TriggerLtv(opts); err != nil || tr.Cmp(r.ff.Trigger) != 0 {
		t.Fatalf("triggerLtv = %v, %v", tr, err)
	}
	if capBps, err := c.MaxDiscountBps(opts); err != nil || capBps != r.ff.CapBps {
		t.Fatalf("maxDiscountBps = %v, %v", capBps, err)
	}
	if ok, err := c.IsBorrowerAuthorized(opts, evm.BorrowerAddress(posA)); err != nil || !ok {
		t.Fatalf("isBorrowerAuthorized = %v, %v", ok, err)
	}
	if ltv, err := c.LtvOf(opts, evm.BorrowerAddress(posA)); err != nil || ltv.Sign() <= 0 {
		t.Fatalf("ltvOf = %v, %v", ltv, err)
	}
}

func TestFR_MOR_05_ExecuteSettlesAMorphoFillThroughTheAdapter(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	prov := r.ready(t)
	_, debtBefore, _ := r.f.PositionState(t, posA)

	rc, err := r.settle.Execute(ctx, r.instr(t, "f-mor-1", "10", "97", "970"))
	noErr(t, err)
	if rc.FillID != "f-mor-1" || rc.AlreadySettled || !strings.HasPrefix(rc.Reference, "0x") {
		t.Fatalf("receipt = %+v", rc)
	}
	wantMoney(t, "receipt amount", rc.Amount, "970")
	wantMoney(t, "receipt bad debt", rc.BadDebt, "0")

	coll, debt, _ := r.f.PositionState(t, posA)
	if coll.String() != qty(t, "190").String() {
		t.Fatalf("collateral on Morpho = %s, want 190", coll)
	}
	approxMicros(t, "debt on Morpho", debt, new(big.Int).Sub(debtBefore.Micros(), microsOfMoney(t, "970")), 2)
	wantBig(t, "provider tokens", r.f.Stock.Big(t, "balanceOf", prov), "10000000000000000000")
	ev := r.ff.FillSettledEvents(t)
	if len(ev) != 1 || ev[0].Venue != r.ff.Adapter.Addr || ev[0].USDCPaid.String() != "970000000" || ev[0].BadDebt.Sign() != 0 {
		t.Fatalf("FillSettled events = %+v, want one from the adapter", ev)
	}
	total, locked, free := r.ff.EscrowOf(t, prov)
	wantBig(t, "escrow total", total, "9030000000")
	wantBig(t, "escrow locked", locked, "4030000000")
	wantBig(t, "escrow free", free, "5000000000")
}

func TestD23_AMorphoFillIsIdempotentPerFillID(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	first, err := r.settle.Execute(ctx, r.instr(t, "f-mor-2", "10", "97", "970"))
	noErr(t, err)
	n := r.f.Chain.HeadNumber(t)
	again, err := r.settle.Execute(ctx, r.instr(t, "f-mor-2", "10", "97", "970"))
	noErr(t, err)
	if !again.AlreadySettled || again.Reference != first.Reference || again.FillID != first.FillID {
		t.Fatalf("second receipt = %+v, first = %+v", again, first)
	}
	wantMoney(t, "second receipt amount", again.Amount, "970")
	if r.f.Chain.HeadNumber(t) != n || len(r.ff.FillSettledEvents(t)) != 1 {
		t.Fatal("the repeated fill sent a transaction or settled twice")
	}
	if done, err := r.settle.FillSettled(ctx, "f-mor-2"); err != nil || !done {
		t.Fatalf("FillSettled = %v, %v", done, err)
	}
	if done, err := r.settle.FillSettled(ctx, "never"); err != nil || done {
		t.Fatalf("FillSettled(never) = %v, %v", done, err)
	}
}

func TestFR_MOR_05_TheMorphoVenueRouteIsBuiltInSoItCannotBeRegisteredAgain(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	wantErr(t, r.settle.RegisterRoute(vMor, newFakeRoute()), shared.ErrConflict)
	noErr(t, r.settle.RegisterRoute(vRef, newFakeRoute())) // an unserved venue ID can still be registered
}

func TestFR_MOR_05_AnAssetWithoutAMorphoMarketIsNotFound(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	ins := r.instr(t, "f-nv", "10", "97", "970")
	ins.Asset = mkAsset(t, "NVDAx")
	_, err := r.settle.Execute(ctx, ins)
	wantErr(t, err, shared.ErrNotFound)
}

func TestFR_MOR_02_AFillWhileTheMarketIsOpenIsRefusedAndConsumesNothing(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	noErr(t, r.gw.PublishPhase(ctx, r.asset, shared.MarketPhaseOpen, r.clk.Now().Add(24*time.Hour)))
	_, err := r.settle.Execute(ctx, r.instr(t, "f-open", "10", "97", "970"))
	if err == nil {
		t.Fatal("a Morpho fill settled while the phase is Open")
	}
	if done, err := r.settle.FillSettled(ctx, "f-open"); err != nil || done {
		t.Fatalf("a refused fill consumed its ID: %v, %v", done, err)
	}
	if coll, _, _ := r.f.PositionState(t, posA); coll.String() != qty(t, "200").String() {
		t.Fatalf("collateral = %s, want 200", coll)
	}
	// the same fill goes through once the phase is Closed again
	noErr(t, r.gw.PublishPhase(ctx, r.asset, shared.MarketPhaseReopening, r.clk.Now().Add(24*time.Hour)))
	_, err = r.settle.Execute(ctx, r.instr(t, "f-open", "10", "97", "970"))
	noErr(t, err)
}

func TestFR_MOR_02_AFillForABorrowerWhoRevokedTheAuthorisationIsRefused(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	r.f.Morpho.SendAs(t, evm.BorrowerAddress(posA), "setAuthorization", r.ff.Adapter.Addr, false)
	_, err := r.settle.Execute(ctx, r.instr(t, "f-revoked", "10", "97", "970"))
	if err == nil {
		t.Fatal("a fill settled for a borrower who revoked the authorisation")
	}
	if done, _ := r.settle.FillSettled(ctx, "f-revoked"); done {
		t.Fatal("the refused fill consumed its ID")
	}
}

func TestD28_AMorphoFillBelowTheFloorIsRefused(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	_, err := r.settle.Execute(ctx, r.instr(t, "f-floor", "10", "90", "900")) // 10% under the oracle, request allows 5%
	if err == nil {
		t.Fatal("a fill below the floor settled on Morpho")
	}
}

func TestD28_AnUnderwaterMorphoPositionIsFilledAndTheShortfallIsReportedAsBadDebt(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	r.f.SetOraclePrice(t, price(t, "50")) // 200 tokens worth 10 000 against about 15 000 of debt
	_, debtBefore, _ := r.f.PositionState(t, posA)
	ins := r.instr(t, "f-bad", "100", "47.5", "4750") // 5% under the oracle of 50, above the 4700 Morpho liquidation cost of 100 tokens; the request allows 10%
	ins.MaxDiscount = bps(t, 1000)
	rc, err := r.settle.Execute(ctx, ins)
	noErr(t, err)
	wantMoney(t, "amount", rc.Amount, "4750")
	wantMoney(t, "bad debt while collateral remains", rc.BadDebt, "0")

	// now take the rest of the collateral: debt left exceeds what the collateral pays, the difference is bad debt
	_, err = r.settle.Lock(ctx, commitRef("c-3"), provA, money(t, "4750"))
	noErr(t, err)
	_, debtMid, _ := r.f.PositionState(t, posA)
	ins2 := r.instr(t, "f-bad-2", "100", "47.5", "4750")
	ins2.Lock = commitRef("c-3")
	ins2.MaxDiscount = bps(t, 1000)
	rc2, err := r.settle.Execute(ctx, ins2)
	noErr(t, err)
	wantMoney(t, "amount", rc2.Amount, "4750")
	// Morpho's liquidation clears the collateral and writes the rest of the debt off, so only its
	// liquidation cost (about 4700) is repaid and the USDC beyond it returns to the borrower:
	// the bad debt is the debt left less what was repaid, between debt - 4750 and debt - 4700.
	lo := new(big.Int).Sub(debtMid.Micros(), microsOfMoney(t, "4750"))
	hi := new(big.Int).Sub(debtMid.Micros(), microsOfMoney(t, "4700"))
	hi.Add(hi, big.NewInt(2))
	if rc2.BadDebt.Micros().Cmp(lo) < 0 || rc2.BadDebt.Micros().Cmp(hi) > 0 {
		t.Fatalf("bad debt = %s micros, want within [%s, %s]", rc2.BadDebt.Micros(), lo, hi)
	}
	if rc2.BadDebt.Micros().Sign() <= 0 || debtBefore.Micros().Cmp(debtMid.Micros()) <= 0 {
		t.Fatalf("expected positive bad debt, got %s (debt %s -> %s)", rc2.BadDebt, debtBefore, debtMid)
	}
	if coll, _, _ := r.f.PositionState(t, posA); coll.String() != qty(t, "0").String() {
		t.Fatalf("collateral left = %s", coll)
	}
}

// ---- FR-MOR-05: the VenueGateway over Morpho ----

func TestFR_MOR_05_GatewayReadsPositionsFromMorpho(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	v, err := r.gw.Position(ctx, vMor, posA)
	noErr(t, err)
	coll, debt, _ := r.f.PositionState(t, posA)
	if v.VenueID != vMor || v.PositionID != posA || v.Asset != r.asset || v.Collateral.String() != coll.String() || v.Debt.String() != debt.String() {
		t.Fatalf("position = %+v, want collateral %s debt %s", v, coll, debt)
	}
	if v.LiquidationThreshold.Value() != r.f.M.LltvBP() {
		t.Fatalf("threshold = %d, want the market LLTV %d", v.LiquidationThreshold.Value(), r.f.M.LltvBP())
	}
	if v.Queued {
		t.Fatal("a Morpho position is never queue-marked")
	}
	all, err := r.gw.Positions(ctx, vMor, r.asset)
	noErr(t, err)
	if len(all) != 1 || all[0].PositionID != posA {
		t.Fatalf("positions = %+v", all)
	}
	_, err = r.gw.Position(ctx, vMor, posB)
	wantErr(t, err, shared.ErrNotFound)
	_, err = r.gw.Position(ctx, "venue-nowhere", posA)
	wantErr(t, err, shared.ErrNotFound)
}

func TestFR_MOR_04_TheQueueIsSoftMarkAndClearAreNoOpsOnMorpho(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	r.ready(t)
	n := r.f.Chain.HeadNumber(t)
	noErr(t, r.gw.MarkQueued(ctx, vMor, posA, r.clk.Now().Add(time.Hour)))
	v, err := r.gw.Position(ctx, vMor, posA)
	noErr(t, err)
	if v.Queued {
		t.Fatal("Morpho has no queue mark: the position must not read as queued")
	}
	noErr(t, r.gw.ClearQueued(ctx, vMor, posA))
	if r.f.Chain.HeadNumber(t) != n {
		t.Fatal("MarkQueued/ClearQueued on Morpho sent a transaction")
	}
}

func TestFR_MOR_05_GatewayPublishesPhasesToThePhaseOracleOfTheMarketsToken(t *testing.T) {
	defer unimpl(t)
	r := newForkRig(t)
	phaseNow := func() uint8 {
		out := r.ff.Phases.Call(t, "phaseOf", r.f.Stock.Addr)
		v, ok := out[0].(uint8)
		if !ok {
			t.Fatalf("phaseOf returned %T", out[0])
		}
		return v
	}
	noErr(t, r.gw.PublishPhase(ctx, r.asset, shared.MarketPhaseClosed, r.clk.Now().Add(time.Hour)))
	if phaseNow() != 1 {
		t.Fatalf("phase = %d, want Closed (1)", phaseNow())
	}
	noErr(t, r.gw.PublishPhase(ctx, r.asset, shared.MarketPhaseReopening, r.clk.Now().Add(time.Hour)))
	if phaseNow() != 2 {
		t.Fatalf("phase = %d, want Reopening (2)", phaseNow())
	}
	noErr(t, r.gw.PublishPhase(ctx, r.asset, shared.MarketPhaseOpen, r.clk.Now().Add(time.Hour)))
	if phaseNow() != 0 {
		t.Fatalf("phase = %d, want Open (0)", phaseNow())
	}
	wantErr(t, r.gw.PublishPhase(ctx, mkAsset(t, "AAPLx"), shared.MarketPhaseClosed, r.clk.Now().Add(time.Hour)), shared.ErrNotFound)
}

// ---- M9 exit: scenario 02 on the fork ----

func TestFR_MOR_05_Scenario02ModerateShockRunsOnTheForkAndMatchesTheInMemoryOutcome(t *testing.T) {
	defer unimpl(t)
	sc := loadSc(t, "02_moderate_shock")
	root := evmtest.RepoRoot()
	mem, err := runScenario(sc, root, nil)
	noErr(t, err)
	nb, run := evmtest.NewForkScenarioBackend(t, loadSc(t, "02_moderate_shock"))
	chain, err := runScenario(loadSc(t, "02_moderate_shock"), root, nb)
	noErr(t, err)

	for _, s := range []struct {
		name string
		x, y any
	}{
		{"requests", mem.Requests, chain.Requests}, {"fills", mem.Fills, chain.Fills}, {"providers", mem.Providers, chain.Providers},
		{"auctions", mem.Auctions, chain.Auctions}, {"bad_debt", mem.BadDebt, chain.BadDebt},
	} {
		if fmt.Sprintf("%+v", s.x) != fmt.Sprintf("%+v", s.y) {
			t.Fatalf("the fork run differs from the in-memory run in %s:\n memory: %+v\n fork:   %+v", s.name, s.x, s.y)
		}
	}
	if len(chain.Fills) == 0 {
		t.Fatal("scenario 2 settled no fills on the fork")
	}
	ff := run.Facility
	events := ff.FillSettledEvents(t)
	if len(events) != len(chain.Fills) {
		t.Fatalf("%d FillSettled events on chain, the report has %d fills", len(events), len(chain.Fills))
	}
	seen := map[string]bool{}
	for _, e := range events {
		if e.Venue != ff.Adapter.Addr {
			t.Fatalf("fill %s settled through %s, not the Morpho adapter %s", e.FillID, e.Venue, ff.Adapter.Addr)
		}
		if seen[e.FillID.Hex()] {
			t.Fatalf("fill ID %s settled twice", e.FillID.Hex())
		}
		seen[e.FillID.Hex()] = true
	}
	// I7: the escrow holds exactly the providers' balances, and the collateral is conserved.
	totalProviders, held := new(big.Int), new(big.Int)
	for _, a := range run.Settle.Addresses {
		total, _, _ := ff.EscrowOf(t, a)
		totalProviders.Add(totalProviders, total)
		held.Add(held, ff.Stock.Big(t, "balanceOf", a))
	}
	if got := ff.USDC.Big(t, "balanceOf", ff.Escrow.Addr); got.Cmp(totalProviders) != 0 {
		t.Fatalf("escrow holds %s USDC, providers' balances add up to %s (I7)", got, totalProviders)
	}
	initial, remaining := new(big.Int), new(big.Int)
	for _, p := range run.Positions {
		q, err := shared.ParseQuantity(p.Collateral)
		noErr(t, err)
		initial.Add(initial, q.Units())
		c, _ := ff.PositionRaw(t, shared.PositionID(p.ID))
		remaining.Add(remaining, c)
	}
	if sum := new(big.Int).Add(remaining, held); sum.Cmp(initial) != 0 {
		t.Fatalf("position collateral %s + provider tokens %s != initial %s (I7)", remaining, held, initial)
	}
}

// NFR-02 for the fork: two runs on two fresh loads of the dump give the same outcome.
func TestNFR_02_AForkRunIsDeterministic(t *testing.T) {
	defer unimpl(t)
	var reps [2]string
	for i := range reps {
		nb, _ := evmtest.NewForkScenarioBackend(t, loadSc(t, "02_moderate_shock"))
		r, err := runScenario(loadSc(t, "02_moderate_shock"), evmtest.RepoRoot(), nb)
		noErr(t, err)
		reps[i] = fmt.Sprintf("%+v|%+v|%+v|%+v", r.Requests, r.Fills, r.Providers, r.BadDebt)
	}
	if reps[0] != reps[1] {
		t.Fatalf("two fork runs differ:\n%s\n%s", reps[0], reps[1])
	}
}
