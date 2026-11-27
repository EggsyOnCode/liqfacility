package watcher_test

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/evmtest"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/watcher"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
)

const (
	vRef = shared.VenueID("venue-ref")
	vMor = shared.VenueID("venue-morpho")
	posA = shared.PositionID("0x00000000000000000000000000000000000000aa")
	posB = shared.PositionID("0x00000000000000000000000000000000000000bb")
)

func mkAsset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xTSLAx")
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

func noErr(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func unimpl(t testing.TB) {
	if r := recover(); r != nil {
		t.Fatalf("panic: %v", r)
	}
}

// fakeLiq is a LiquidationService recording the watcher's commands.
type fakeLiq struct {
	mu      sync.Mutex
	views   map[string][]app.RequestView
	cures   []app.CureLiquidation
	cancels []app.CancelLiquidation
	// errs are returned, in order, by the next Cure/Cancel calls (nil entries succeed).
	errs []error
	// order records "cure:<request>" / "cancel:<request>" in call order.
	order []string
}

func newFakeLiq() *fakeLiq { return &fakeLiq{views: map[string][]app.RequestView{}} }

func key(v shared.VenueID, p shared.PositionID) string { return string(v) + "/" + string(p) }

func (f *fakeLiq) set(v shared.VenueID, p shared.PositionID, views ...app.RequestView) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.views[key(v, p)] = views
}

func view(id string, v shared.VenueID, p shared.PositionID, st shared.RequestState) app.RequestView {
	return app.RequestView{RequestID: shared.RequestID(id), VenueID: v, PositionID: p, State: st}
}

func (f *fakeLiq) next() error {
	if len(f.errs) == 0 {
		return nil
	}
	e := f.errs[0]
	f.errs = f.errs[1:]
	return e
}

func (f *fakeLiq) Submit(context.Context, app.SubmitLiquidation) (shared.RequestID, error) {
	return "", errors.New("the watcher never submits")
}

func (f *fakeLiq) Cure(_ context.Context, c app.CureLiquidation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cures = append(f.cures, c)
	f.order = append(f.order, "cure:"+string(c.RequestID))
	return f.next()
}

func (f *fakeLiq) Cancel(_ context.Context, c app.CancelLiquidation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancels = append(f.cancels, c)
	f.order = append(f.order, "cancel:"+string(c.RequestID))
	return f.next()
}

func (f *fakeLiq) Status(_ context.Context, id shared.RequestID) (app.RequestView, error) {
	return app.RequestView{}, fmt.Errorf("%w: %s", shared.ErrNotFound, id)
}

func (f *fakeLiq) FindByPosition(_ context.Context, v shared.VenueID, p shared.PositionID) ([]app.RequestView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]app.RequestView(nil), f.views[key(v, p)]...), nil
}

func (f *fakeLiq) counts() (cures, cancels int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.cures), len(f.cancels)
}

// memCursor is an in-memory CursorStore.
type memCursor struct {
	mu    sync.Mutex
	block uint64
	found bool
}

func (m *memCursor) Load(context.Context) (uint64, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.block, m.found, nil
}

func (m *memCursor) Save(_ context.Context, b uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.block, m.found = b, true
	return nil
}

// rig is one Anvil with the facility contracts, a fake LiquidationService and a watcher over the venue contracts.
type rig struct {
	chain  *evmtest.Chain
	f      *evmtest.Facility
	a      shared.AssetID
	svc    *fakeLiq
	cursor *memCursor
}

func newRig(t *testing.T, venues ...shared.VenueID) *rig {
	t.Helper()
	if len(venues) == 0 {
		venues = []shared.VenueID{vRef}
	}
	c := evmtest.StartAnvil(t, t0.Add(-time.Hour))
	a := mkAsset(t)
	var spec evmtest.Spec
	for _, v := range venues {
		spec.Markets = append(spec.Markets, evmtest.MarketSpec{Venue: v, Asset: a, LLTVBP: 8600})
	}
	return &rig{chain: c, f: evmtest.Deploy(t, c, spec), a: a, svc: newFakeLiq(), cursor: &memCursor{}}
}

func (r *rig) config(confirmations uint64) watcher.Config {
	cfg := watcher.Config{Client: r.chain.Client, Liquidation: r.svc, Cursor: r.cursor, Confirmations: confirmations}
	for _, m := range r.f.Markets {
		cfg.Venues = append(cfg.Venues, watcher.Venue{ID: m.Spec.Venue, RefVenue: m.RefVenue.Addr})
	}
	return cfg
}

func (r *rig) watcher(t *testing.T, confirmations uint64) *watcher.Watcher {
	t.Helper()
	w, err := watcher.New(r.config(confirmations))
	noErr(t, err)
	return w
}

// open creates an unhealthy position (100 tokens, 5000 debt, price 50: borrow capacity 4300).
func (r *rig) open(t *testing.T, v shared.VenueID, p shared.PositionID) {
	t.Helper()
	r.f.SetOraclePrice(t, r.a, price(t, "50"))
	r.f.OpenPosition(t, v, p, r.a, qty(t, "100"), money(t, "5000"))
}

// mark queue-marks the position on the venue contract, as the facility does.
func (r *rig) mark(t *testing.T, v shared.VenueID, p shared.PositionID) {
	t.Helper()
	until := uint64(t0.Unix())
	r.f.Market(t, v, r.a).RefVenue.SendOperator(t, "markQueued", [32]byte(evmtest.PositionBytes32(p)), until)
}

// cure repays enough to make the (marked) position healthy; RefVenue emits Cured. It returns the block of the event.
func (r *rig) cure(t *testing.T, v shared.VenueID, p shared.PositionID) uint64 {
	t.Helper()
	m := r.f.Market(t, v, r.a)
	b := evmtest.BorrowerAddress(p)
	d := evmtest.USDCUnits(money(t, "1000"))
	r.f.USDC.SendOperator(t, "mint", b, d)
	r.f.USDC.SendAs(t, b, "approve", m.RefVenue.Addr, d)
	return m.RefVenue.SendAs(t, b, "repay", d, big.NewInt(0), b).BlockNumber.Uint64()
}

func (r *rig) head(t *testing.T) uint64 { return r.chain.HeadNumber(t) }

// mineTo mines empty blocks until the head is block.
func (r *rig) mineTo(t *testing.T, block uint64) {
	t.Helper()
	h := r.head(t)
	if block < h {
		t.Fatalf("head %d is already past %d", h, block)
	}
	if block > h {
		r.chain.Mine(t, int(block-h))
	}
}

// commitRef is the lock reference of a commitment.
func commitRef(id string) ports.LockRef {
	return ports.LockRef{Purpose: events.LockPurposeCommitment, ID: id}
}

func isInvalid(err error) bool { return errors.Is(err, shared.ErrInvalidValue) }

func lower(a common.Address) string { return strings.ToLower(a.Hex()) }
