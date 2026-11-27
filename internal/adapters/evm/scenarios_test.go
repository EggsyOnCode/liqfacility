package evm_test

import (
	"bytes"
	"fmt"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// The M8 exit criterion: golden scenarios 2, 3 and 4 run with settlement on Anvil, through the same app services, with
// the evm Settlement and VenueGateway replacing simledger and simvenue (SRS 11 M8, D-22). The outcome must match the
// in-memory run: requests and their states, fills, provider balances, auctions, bad debt and the whole event log, and the
// on-chain balances must conserve tokens and USDC (I7).

func loadSc(t *testing.T, name string) *scenario.Scenario {
	t.Helper()
	sc, err := scenario.Load(filepath.Join(evmtest.RepoRoot(), "testdata", "scenarios", name+".yaml"))
	if err != nil {
		t.Fatalf("Load(%s): %v", name, err)
	}
	return sc
}

func runBoth(t *testing.T, name string) (mem, chain *scenario.Report, run *evmtest.ScenarioRun, sc *scenario.Scenario) {
	t.Helper()
	root := evmtest.RepoRoot()
	sc = loadSc(t, name)
	mem, err := scenario.Run(ctx, sc, scenario.Options{Root: root})
	if err != nil {
		t.Fatalf("in-memory run of %s: %v", name, err)
	}
	nb, run := evmtest.NewScenarioBackend(t, sc)
	chain, err = scenario.Run(ctx, loadSc(t, name), scenario.Options{Root: root, NewBackend: nb})
	if err != nil {
		t.Fatalf("run of %s on Anvil: %v", name, err)
	}
	return mem, chain, run, sc
}

func sameReport(t *testing.T, mem, chain *scenario.Report) {
	t.Helper()
	a, err := mem.JSON()
	noErr(t, err)
	b, err := chain.JSON()
	noErr(t, err)
	if bytes.Equal(a, b) {
		return
	}
	// name the first section that differs before dumping offsets
	for _, s := range []struct {
		name string
		x, y any
	}{
		{"requests", mem.Requests, chain.Requests}, {"fills", mem.Fills, chain.Fills}, {"providers", mem.Providers, chain.Providers},
		{"auctions", mem.Auctions, chain.Auctions}, {"bad_debt", mem.BadDebt, chain.BadDebt}, {"queue_sizes", mem.QueueSizes, chain.QueueSizes},
		{"events", mem.Events, chain.Events}, {"api", mem.API, chain.API},
	} {
		if fmt.Sprintf("%+v", s.x) != fmt.Sprintf("%+v", s.y) {
			t.Fatalf("the Anvil run differs from the in-memory run in %s:\n memory: %+v\n anvil:  %+v", s.name, s.x, s.y)
		}
	}
	t.Fatalf("the reports differ in %d vs %d bytes", len(a), len(b))
}

// conserved asserts I7 on the chain after a run: provider balances match the report, the escrow holds exactly the
// providers' balances, and the tokens that left the positions are the tokens the providers hold.
func conserved(t *testing.T, mem *scenario.Report, run *evmtest.ScenarioRun, sc *scenario.Scenario) {
	t.Helper()
	f := run.Facility
	totalProviders := new(big.Int)
	for _, rec := range mem.Providers {
		a, ok := run.Settle.Addresses[shared.ProviderID(idOf(t, sc, mem, rec.ID))]
		if !ok {
			t.Fatalf("provider %s was never registered on the chain", rec.ID)
		}
		total, locked, free := f.EscrowOf(t, a)
		for what, pair := range map[string][2]string{"total": {total.String(), rec.Total}, "locked": {locked.String(), rec.Locked}, "free": {free.String(), rec.Free}} {
			want := new(big.Int)
			want.SetString(microsOf(t, pair[1]), 10)
			if pair[0] != want.String() {
				t.Fatalf("provider %s on-chain %s = %s, report says %s", rec.ID, what, pair[0], pair[1])
			}
		}
		totalProviders.Add(totalProviders, total)
	}
	if got := f.USDCOf(t, f.Escrow.Addr); got.Cmp(totalProviders) != 0 {
		t.Fatalf("escrow holds %s USDC, the providers' balances add up to %s (I7)", got, totalProviders)
	}
	for _, asset := range sc.Assets {
		id, err := shared.NewAssetID(asset.Symbol, asset.Chain, asset.Address)
		noErr(t, err)
		initial, remaining, held := new(big.Int), new(big.Int), new(big.Int)
		for _, p := range sc.Positions {
			if p.Asset != asset.Symbol {
				continue
			}
			q, err := shared.ParseQuantity(p.Collateral)
			noErr(t, err)
			initial.Add(initial, q.Units())
			coll, _ := f.PositionRaw(t, shared.VenueID(p.Venue), id, shared.PositionID(p.ID))
			remaining.Add(remaining, coll)
		}
		for _, a := range run.Settle.Addresses {
			held.Add(held, f.StockOf(t, id, a))
		}
		if sum := new(big.Int).Add(remaining, held); sum.Cmp(initial) != 0 {
			t.Fatalf("%s: position collateral %s + provider tokens %s != initial %s (I7)", asset.Symbol, remaining, held, initial)
		}
	}
	events := f.FillSettledEvents(t)
	if len(events) != len(mem.Fills) {
		t.Fatalf("%d FillSettled events on chain, the report has %d fills", len(events), len(mem.Fills))
	}
	seen := map[string]bool{}
	for _, e := range events {
		if seen[e.FillID.Hex()] {
			t.Fatalf("fill ID %s settled twice on chain", e.FillID.Hex())
		}
		seen[e.FillID.Hex()] = true
	}
}

func microsOf(t *testing.T, s string) string {
	t.Helper()
	m, err := shared.ParseMoney(s)
	noErr(t, err)
	return m.Micros().String()
}

// idOf maps a scenario provider label to the provider ID the API assigned, which the report's providers list in file order.
func idOf(t *testing.T, sc *scenario.Scenario, rep *scenario.Report, label string) string {
	t.Helper()
	for _, p := range rep.API {
		if p.Ref == "setup:"+label && p.Method == "POST" && p.Path == "/v1/providers" {
			// the deposit call that follows carries the assigned ID in its path
			for _, q := range rep.API {
				if q.Ref == p.Ref && q.Seq == p.Seq+1 {
					return q.Path[len("/v1/escrow/") : len(q.Path)-len("/deposits")]
				}
			}
		}
	}
	t.Fatalf("no provider ID for label %s in the report", label)
	return ""
}

func TestFR_VEN_04_Scenario02ModerateShockOnAnvilMatchesTheInMemoryRun(t *testing.T) {
	defer unimpl(t)
	mem, chain, run, sc := runBoth(t, "02_moderate_shock")
	sameReport(t, mem, chain)
	conserved(t, mem, run, sc)
	if len(chain.Fills) == 0 {
		t.Fatal("scenario 2 settled no fills on Anvil")
	}
}

func TestFR_VEN_04_Scenario03SevereShockOnAnvilMatchesTheInMemoryRun(t *testing.T) {
	defer unimpl(t)
	mem, chain, run, sc := runBoth(t, "03_severe_shock")
	sameReport(t, mem, chain)
	conserved(t, mem, run, sc)
	if len(chain.Fills) == 0 {
		t.Fatal("scenario 3 settled no fills on Anvil")
	}
}

func TestFR_VEN_04_Scenario04ThinAuctionOnAnvilMatchesTheInMemoryRun(t *testing.T) {
	defer unimpl(t)
	mem, chain, run, sc := runBoth(t, "04_thin_auction")
	sameReport(t, mem, chain)
	conserved(t, mem, run, sc)
}

// NFR-02 for the evm settlement: two runs on two fresh chains give byte-identical reports.
func TestNFR_02_ARunOnAnvilIsDeterministic(t *testing.T) {
	defer unimpl(t)
	root := evmtest.RepoRoot()
	var reps [2]*scenario.Report
	for i := range reps {
		sc := loadSc(t, "02_moderate_shock")
		nb, _ := evmtest.NewScenarioBackend(t, sc)
		r, err := scenario.Run(ctx, sc, scenario.Options{Root: root, NewBackend: nb})
		noErr(t, err)
		reps[i] = r
	}
	sameReport(t, reps[0], reps[1])
}
