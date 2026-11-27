package evm_test

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
)

const (
	vRef  = shared.VenueID("venue-ref")
	vMor  = shared.VenueID("venue-morpho")
	posA  = shared.PositionID("0x00000000000000000000000000000000000000aa")
	posB  = shared.PositionID("0x00000000000000000000000000000000000000bb")
	provA = shared.ProviderID("prov-1")
	addrA = "0xA1"
	lltv  = 8600
)

func mkAsset(t testing.TB, symbol string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, "base", "0x"+symbol) // the porttest suites' asset
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func money(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func qty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func price(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func bps(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func noErr(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func wantErr(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

func wantBig(t testing.TB, what string, got *big.Int, want string) {
	t.Helper()
	w, ok := new(big.Int).SetString(want, 10)
	if !ok {
		t.Fatalf("bad want %q", want)
	}
	if got.Cmp(w) != 0 {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

func wantMoney(t testing.TB, what string, got shared.Money, want string) {
	t.Helper()
	if got.String() != money(t, want).String() {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

func commitRef(id string) ports.LockRef {
	return ports.LockRef{Purpose: events.LockPurposeCommitment, ID: id}
}

func bidRef(id string) ports.LockRef { return ports.LockRef{Purpose: events.LockPurposeBid, ID: id} }

// rig is one Anvil with the facility deployed and the evm adapters over it. The fake clock reads t0; chain time follows
// the clock through the BeforeSend hook.
type rig struct {
	chain  *evmtest.Chain
	f      *evmtest.Facility
	clk    *fakeclock.Clock
	cfg    evm.Config
	settle *evmtest.FundingSettlement
	gw     *evm.VenueGateway
	assets map[string]shared.AssetID
}

// newRig deploys one market (vRef, TSLAx) plus, when full is set, the markets the venue suite needs (vRef/NVDAx, vMor/TSLAx).
func newRig(t testing.TB, full bool) *rig {
	t.Helper()
	r := newChain(t, full)
	s, err := evm.NewSettlement(r.cfg)
	noErr(t, err)
	r.settle = &evmtest.FundingSettlement{Settlement: s, F: r.f, T: t, Addresses: map[shared.ProviderID]common.Address{}}
	r.gw, err = evm.NewVenueGateway(r.cfg)
	noErr(t, err)
	return r
}

// newChain is newRig without the adapters: Anvil, the deployed contracts and the fake clock only.
func newChain(t testing.TB, full bool) *rig {
	t.Helper()
	c := evmtest.StartAnvil(t, t0.Add(-time.Hour))
	r := &rig{chain: c, clk: fakeclock.New(t0), assets: map[string]shared.AssetID{"TSLAx": mkAsset(t, "TSLAx"), "NVDAx": mkAsset(t, "NVDAx")}}
	spec := evmtest.Spec{Markets: []evmtest.MarketSpec{{Venue: vRef, Asset: r.assets["TSLAx"], LLTVBP: lltv}}}
	if full {
		spec.Markets = append(spec.Markets,
			evmtest.MarketSpec{Venue: vRef, Asset: r.assets["NVDAx"], LLTVBP: lltv},
			evmtest.MarketSpec{Venue: vMor, Asset: r.assets["TSLAx"], LLTVBP: lltv})
	}
	r.f = evmtest.Deploy(t, c, spec)
	c.SetTime(t, t0)
	r.cfg = r.f.EVMConfig(r.clk, c.FollowClock(r.clk.Now))
	return r
}

// open opens a position on the chain and, for IDs that are not addresses, tells the gateway about it.
func (r *rig) open(t testing.TB, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, coll, debt string) {
	t.Helper()
	r.f.OpenPosition(t, venue, pos, a, qty(t, coll), money(t, debt))
	noErr(t, r.gw.TrackPosition(venue, pos))
}

// provider registers and funds a provider and returns its address.
func (r *rig) provider(t testing.TB, p shared.ProviderID, settlementAddr string) common.Address {
	t.Helper()
	noErr(t, r.settle.RegisterProvider(ctx, p, settlementAddr))
	a, ok := r.settle.ProviderAddress(p)
	if !ok {
		t.Fatal("registered provider has no address")
	}
	return a
}

// unimpl turns the panic of an unimplemented stub into a failure of the test that hit it, so one missing method does
// not abort the whole package run.
func unimpl(t testing.TB) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}
