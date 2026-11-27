package apptest

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/calendar/filecalendar"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/idgen"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/membus"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/memstore"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/pricefeed/staticfeed"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simledger"
	"github.com/EggsyOnCode/liqfacility/internal/adapters/simvenue"
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// The calendar of every rig is the committed NYSE file. All instants below are
// in February 2026, standard time (EST = UTC-5), so no DST arithmetic is needed:
//
//	Fri 2026-02-06 21:00Z  regular close (16:00 NY)
//	Mon 2026-02-09 01:00Z  Sunday 20:00 NY: weekend_resumption, Reopening until 01:15Z, then Closed
//	Mon 2026-02-09 14:30Z  regular open (09:30 NY): Reopening until 14:45Z, then Open
var (
	// Fri1500 is the rig's start: Friday 10:00 NY, the market is Open.
	Fri1500 = time.Date(2026, 2, 6, 15, 0, 0, 0, time.UTC)
	// WindowStart is the standard commitment window start: the Friday close.
	WindowStart = time.Date(2026, 2, 6, 21, 0, 0, 0, time.UTC)
	// WindowEnd is the standard commitment window end: the Monday regular open.
	WindowEnd = time.Date(2026, 2, 9, 14, 30, 0, 0, time.UTC)
	// Sat1200 is Saturday noon UTC: Closed.
	Sat1200 = time.Date(2026, 2, 7, 12, 0, 0, 0, time.UTC)
	// SunReopen is the Sunday 20:00 NY reopening event.
	SunReopen = time.Date(2026, 2, 9, 1, 0, 0, 0, time.UTC)
	// SunReopenEnd is the end of the Sunday Reopening window and of its auction.
	SunReopenEnd = SunReopen.Add(15 * time.Minute)
	// MonOpen is the regular open reopening event.
	MonOpen = time.Date(2026, 2, 9, 14, 30, 0, 0, time.UTC)
	// MonOpenEnd is the end of the regular-open Reopening window and of its auction.
	MonOpenEnd = MonOpen.Add(15 * time.Minute)
)

// Standard identifiers.
const (
	Venue1 = "venue-1"
	Venue2 = "venue-2"
	Prov1  = "prov-1"
	Prov2  = "prov-2"
	Liq1   = "liquidator-1"
)

// Rig is a fully wired facility over the real in-memory adapters.
type Rig struct {
	TB     testing.TB
	Ctx    context.Context
	Clock  *fakeclock.Clock
	Bus    *membus.Bus
	Store  *memstore.Store
	UoW    *UoW
	Ledger *simledger.Ledger
	Venue  *simvenue.Venue
	// Cov and Obs are set by WithCoverageVenue (stage 6): the recording venue gateway and coverage observer.
	Cov      *CoverageVenue
	Obs      *CoverageRecorder
	Settle   *Settle
	Prices   *staticfeed.Feed
	Halts    *Halts
	Universe *Universe
	Calendar *filecalendar.Calendar
	IDs      *idgen.Generator
	Seq      *idgen.SequenceSource
	Cfg      facility.Config
	F        *facility.Facility
	Asset    shared.AssetID
	Asset2   shared.AssetID
}

// Option tweaks a rig before the facility is built.
type Option func(*Rig)

// WithConfig edits the facility configuration.
func WithConfig(fn func(*facility.Config)) Option { return func(r *Rig) { fn(&r.Cfg) } }

// WithSecondAsset adds NVDAx to the asset universe.
func WithSecondAsset() Option { return func(r *Rig) { r.Universe.Set(r.Asset, r.Asset2) } }

// DefaultConfig is the facility configuration of the rig (the defaults of internal/config).
func DefaultConfig() facility.Config {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return facility.Config{
		Location: loc, ReservationTTL: 15 * time.Minute, MaxWindow: 72 * time.Hour, LeadTime: time.Hour,
		StressMarginBP: 2000, StalenessLimit: 60 * time.Second, EligibilitySlot: 60 * time.Second,
		DefaultDiscountCapBP: 5000, AuctionDuration: 15 * time.Minute, IndicativeInterval: 30 * time.Second,
		SettlementMaxRetries: 3, SettlementRetryBackoff: 2 * time.Second, PhaseValidUntilMargin: 5 * time.Minute,
		MaxConflictRetries: 3, ReconciliationInterval: 5 * time.Minute,
	}
}

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// NewRig builds a rig at Fri1500 with TSLAx in the universe, a fresh price of
// 100 for it and the scheduler not yet ticked.
func NewRig(t testing.TB, opts ...Option) *Rig {
	t.Helper()
	r := &Rig{TB: t, Ctx: context.Background(), Cfg: DefaultConfig()}
	r.Asset = MustAsset(t, "TSLAx")
	r.Asset2 = MustAsset(t, "NVDAx")
	r.Clock = fakeclock.New(Fri1500)
	r.Bus = membus.New()
	r.Store = memstore.New(r.Bus)
	r.UoW = NewUoW(r.Store)
	r.Ledger = simledger.New(r.Clock)
	r.Venue = simvenue.New(r.Clock)
	r.Settle = NewSettle(r.Venue.WithSettlement(r.Ledger), InsideTxProbe(func() int { return len(r.Store.Events()) }))
	r.Prices = staticfeed.New()
	r.Halts = &Halts{}
	r.Universe = &Universe{}
	r.Universe.Set(r.Asset)
	cal, err := filecalendar.Load(filepath.Join(repoRoot(), "testdata", "calendars", "nyse.yaml"), r.Cfg.Location)
	if err != nil {
		t.Fatalf("load calendar: %v", err)
	}
	r.Calendar = cal
	r.IDs = idgen.New("id")
	r.Seq = idgen.NewSequenceSource()
	for _, o := range opts {
		o(r)
	}
	r.build()
	r.Bus.Subscribe(func(ctx context.Context, ev events.DomainEvent) error { return r.F.Handle(ctx, ev) })
	r.Price(r.Asset, "100")
	return r
}

// Deps are the ports the rig wires into the facility.
func (r *Rig) Deps() facility.Deps {
	var gateway ports.VenueGateway = r.Venue
	if r.Cov != nil {
		gateway = r.Cov
	}
	d := facility.Deps{
		UoW: r.UoW, Settlement: r.Settle, Venue: gateway, Prices: r.Prices, Calendar: r.Calendar, Halts: r.Halts,
		Assets: r.Universe, Clock: r.Clock, IDs: r.IDs, Sequences: r.Seq,
	}
	if r.Obs != nil {
		d.CoverageObserver = r.Obs
	}
	return d
}

func (r *Rig) build() {
	f, err := facility.New(r.Deps(), r.Cfg)
	if err != nil {
		r.TB.Fatalf("facility.New: %v", err)
	}
	r.F = f
}

// Restart replaces the facility with a new one over the same store, ledger,
// venue and feeds, as a process restart does.
func (r *Rig) Restart() {
	r.TB.Helper()
	r.build()
}

// MustAsset builds an asset on chain "base".
func MustAsset(t testing.TB, symbol string) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID(symbol, "base", "0x"+symbol)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// M is a Money from a decimal string.
func M(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Q is a Quantity from a decimal string.
func Q(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// P is a Price from a decimal string.
func P(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// BP is a BasisPoints.
func BP(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Window builds a capacity window with a generous maximum length.
func Window(t testing.TB, start, end time.Time) shared.CapacityWindow {
	t.Helper()
	w, err := shared.NewCapacityWindow(start, end, 24*365*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// At sets the clock.
func (r *Rig) At(t time.Time) { r.Clock.Set(t) }

// Now is the clock's instant.
func (r *Rig) Now() time.Time { return r.Clock.Now() }

// Price sets the reference price of asset, observed now, on the feed and on the
// ledger's oracle (the settlement floor of I9 reads the oracle).
func (r *Rig) Price(asset shared.AssetID, s string) { r.PriceAt(asset, s, r.Clock.Now()) }

// PriceAt sets the reference price of asset observed at the given instant.
func (r *Rig) PriceAt(asset shared.AssetID, s string, observed time.Time) {
	r.TB.Helper()
	p := P(r.TB, s)
	if err := r.Prices.Set(asset, ports.PriceObservation{Price: p, ObservedAt: observed, Source: "test"}); err != nil {
		r.TB.Fatal(err)
	}
	r.Ledger.SetOraclePrice(asset, p)
}

// Tick runs Scheduler.Tick at the clock's now and fails the test on error.
func (r *Rig) Tick() {
	r.TB.Helper()
	if err := r.TickErr(); err != nil {
		r.TB.Fatalf("Tick(%s): %v", r.Clock.Now().Format(time.RFC3339), err)
	}
}

// TickErr runs Scheduler.Tick at the clock's now.
func (r *Rig) TickErr() error { return r.F.Scheduler.Tick(r.Ctx, r.Clock.Now()) }

// TickAt sets the clock to t, refreshes every asset's price at t and ticks.
func (r *Rig) TickAt(t time.Time) {
	r.TB.Helper()
	r.At(t)
	for _, a := range []shared.AssetID{r.Asset, r.Asset2} {
		if obs, err := r.Prices.Latest(r.Ctx, a); err == nil {
			r.Price(a, obs.Price.String())
		}
	}
	r.Tick()
}

func (r *Rig) lastPrice(a shared.AssetID) string {
	obs, err := r.Prices.Latest(r.Ctx, a)
	if err != nil {
		r.TB.Fatal(err)
	}
	return obs.Price.String()
}

// Provider registers a provider (address 0xaddr-<id>) and deposits the amount.
func (r *Rig) Provider(id, deposit string) shared.ProviderID {
	r.TB.Helper()
	pid, err := r.F.Capacity.RegisterProvider(r.Ctx, app.RegisterProvider{
		IdempotencyKey: "reg-" + id, DisplayName: "Provider " + id, SettlementAddress: "0xaddr-" + id,
	})
	if err != nil {
		r.TB.Fatalf("RegisterProvider(%s): %v", id, err)
	}
	if deposit != "" {
		r.Deposit(pid, deposit)
	}
	return pid
}

// Deposit deposits into a provider's escrow.
func (r *Rig) Deposit(p shared.ProviderID, amount string) {
	r.TB.Helper()
	if err := r.F.Escrow.Deposit(r.Ctx, app.Deposit{IdempotencyKey: fmt.Sprintf("dep-%s-%s-%d", p, amount, r.UoW.Calls()), ProviderID: p, Amount: M(r.TB, amount)}); err != nil {
		r.TB.Fatalf("Deposit(%s,%s): %v", p, amount, err)
	}
}

// CommitCmd is the standard PostCommitment command: the weekend window
// (WindowStart to WindowEnd), fee 10 bp.
func (r *Rig) CommitCmd(key string, prov shared.ProviderID, asset shared.AssetID, qty string, discountBP int64) app.PostCommitment {
	return app.PostCommitment{
		IdempotencyKey: key, ProviderID: prov, Asset: asset, Window: Window(r.TB, WindowStart, WindowEnd),
		Quantity: Q(r.TB, qty), Discount: BP(r.TB, discountBP), Fee: BP(r.TB, 10),
	}
}

// Commit posts a standard weekend commitment on the rig's main asset.
func (r *Rig) Commit(prov shared.ProviderID, qty string, discountBP int64) shared.CommitmentID {
	r.TB.Helper()
	id, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd(fmt.Sprintf("cmt-%s-%s-%d-%d", prov, qty, discountBP, r.UoW.Calls()), prov, r.Asset, qty, discountBP))
	if err != nil {
		r.TB.Fatalf("PostCommitment: %v", err)
	}
	return id
}

// GoClosed moves the rig to Saturday noon with a fresh price of 100 and ticks:
// the first tick records the Closed phase without a transition and activates the
// commitments whose window started at the Friday close (FR-COM-10, D-17).
func (r *Rig) GoClosed() {
	r.TB.Helper()
	r.At(Sat1200)
	for _, a := range []shared.AssetID{r.Asset, r.Asset2} {
		r.Price(a, "100")
	}
	r.Tick()
}

// Position opens a venue position on both the simulated venue and the ledger.
func (r *Rig) Position(venue, pos string, collateral, debt string, lltvBP int64) {
	r.TB.Helper()
	r.PositionOn(r.Asset, venue, pos, collateral, debt, lltvBP)
}

// PositionOn opens a position on the given asset.
func (r *Rig) PositionOn(asset shared.AssetID, venue, pos, collateral, debt string, lltvBP int64) {
	r.TB.Helper()
	v, p := shared.VenueID(venue), shared.PositionID(pos)
	if err := r.Venue.OpenPosition(v, p, asset, Q(r.TB, collateral), M(r.TB, debt), BP(r.TB, lltvBP)); err != nil {
		r.TB.Fatal(err)
	}
	if err := r.Ledger.OpenPosition(v, p, asset, Q(r.TB, collateral), M(r.TB, debt)); err != nil {
		r.TB.Fatal(err)
	}
}

// SubmitCmd is a standard submission: eligible now, health 0.9, no shortfall estimate.
func (r *Rig) SubmitCmd(key, venue, pos, qty string, maxDiscountBP int64) app.SubmitLiquidation {
	return app.SubmitLiquidation{
		IdempotencyKey: key, VenueID: shared.VenueID(venue), PositionID: shared.PositionID(pos), Asset: r.Asset,
		Quantity: Q(r.TB, qty), MaxDiscount: BP(r.TB, maxDiscountBP), EligibleAt: r.Clock.Now(),
		HealthFactor: BP(r.TB, 9000), EstimatedShortfall: shared.ZeroMoney(),
	}
}

// Submit submits a standard request with a key derived from its arguments.
func (r *Rig) Submit(venue, pos, qty string, maxDiscountBP int64) (shared.RequestID, error) {
	r.TB.Helper()
	return r.F.Liquidation.Submit(r.Ctx, r.SubmitCmd(fmt.Sprintf("sub-%s-%s-%s-%d", venue, pos, r.Clock.Now().Format(time.RFC3339Nano), r.UoW.Calls()), venue, pos, qty, maxDiscountBP))
}

// MustSubmit is Submit that fails the test on error.
func (r *Rig) MustSubmit(venue, pos, qty string, maxDiscountBP int64) shared.RequestID {
	r.TB.Helper()
	id, err := r.Submit(venue, pos, qty, maxDiscountBP)
	if err != nil {
		r.TB.Fatalf("Submit(%s,%s,%s): %v", venue, pos, qty, err)
	}
	return id
}

// Status is LiquidationService.Status that fails the test on error.
func (r *Rig) Status(id shared.RequestID) app.RequestView {
	r.TB.Helper()
	v, err := r.F.Liquidation.Status(r.Ctx, id)
	if err != nil {
		r.TB.Fatalf("Status(%s): %v", id, err)
	}
	return v
}

// State is the request's current state.
func (r *Rig) State(id shared.RequestID) shared.RequestState {
	r.TB.Helper()
	return r.Status(id).State
}

// Balance is EscrowService.Balance that fails the test on error.
func (r *Rig) Balance(p shared.ProviderID) app.BalanceView {
	r.TB.Helper()
	b, err := r.F.Escrow.Balance(r.Ctx, p)
	if err != nil {
		r.TB.Fatalf("Balance(%s): %v", p, err)
	}
	return b
}

// Names are the names of every event in the store's log, in commit order.
func (r *Rig) Names() []string {
	evs := r.Store.Events()
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Name()
	}
	return out
}

// Count is the number of events of the given name in the log.
func (r *Rig) Count(name string) int {
	n := 0
	for _, e := range r.Store.Events() {
		if e.Name() == name {
			n++
		}
	}
	return n
}

// Index is the position of the first event of the given name at or after from, or -1.
func (r *Rig) Index(name string, from int) int {
	for i, e := range r.Store.Events() {
		if i >= from && e.Name() == name {
			return i
		}
	}
	return -1
}

// Of returns the events of type T in the log, in order.
func Of[T events.DomainEvent](r *Rig) []T {
	var out []T
	for _, e := range r.Store.Events() {
		if v, ok := e.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

// Fingerprint is a canonical text of the whole event log (names, aggregate IDs,
// instants, event IDs) plus the settlement calls, for NFR-02 comparisons.
func (r *Rig) Fingerprint() string {
	var b strings.Builder
	for _, e := range r.Store.Events() {
		fmt.Fprintf(&b, "%s|%s|%s|%s\n", e.Name(), e.AggregateID(), e.OccurredAt().UTC().Format(time.RFC3339Nano), e.EventID())
	}
	for _, c := range r.Settle.Calls() {
		fmt.Fprintf(&b, "settle|%s|%s|%s|%s\n", c.Kind, c.Ref.ID, c.Fill, c.Provider)
	}
	return b.String()
}

// VenuePosition returns the venue's view of a position.
func (r *Rig) VenuePosition(venue, pos string) ports.PositionView {
	r.TB.Helper()
	v, err := r.Venue.Position(r.Ctx, shared.VenueID(venue), shared.PositionID(pos))
	if err != nil {
		r.TB.Fatal(err)
	}
	return v
}

// CommitFrom posts a commitment on the main asset whose window runs from start
// to WindowEnd (start must be at least the lead time after now).
func (r *Rig) CommitFrom(prov shared.ProviderID, qty string, discountBP int64, start time.Time) shared.CommitmentID {
	r.TB.Helper()
	cmd := r.CommitCmd(fmt.Sprintf("cmtf-%s-%s-%d-%d", prov, qty, discountBP, r.UoW.Calls()), prov, r.Asset, qty, discountBP)
	cmd.Window = Window(r.TB, start, WindowEnd)
	id, err := r.F.Capacity.PostCommitment(r.Ctx, cmd)
	if err != nil {
		r.TB.Fatalf("PostCommitment from %s: %v", start, err)
	}
	return id
}

// StalePrice makes the main asset's reference price older than the staleness
// limit at the clock's now.
func (r *Rig) StalePrice() { r.PriceAt(r.Asset, "100", r.Now().Add(-61*time.Second)) }

// Executes returns the settlement instructions Execute was called with, in order.
func (r *Rig) Executes() []Call { return r.Settle.Of(KindExecute) }

// Notifications returns the venue notifications of one request, in order.
func (r *Rig) Notifications(id shared.RequestID) []ports.RequestStateChanged {
	var out []ports.RequestStateChanged
	for _, n := range r.Venue.Notifications() {
		if n.Change.RequestID == id {
			out = append(out, n.Change)
		}
	}
	return out
}

// SettleAll ticks at the clock's instant and then every 2s (the default retry
// backoff) up to n more times, keeping the price fresh, so settlement attempts
// that are due run.
func (r *Rig) SettleAll(n int) {
	r.TB.Helper()
	for i := 0; i <= n; i++ {
		if i > 0 {
			r.At(r.Now().Add(2 * time.Second))
		}
		r.Price(r.Asset, r.lastPrice(r.Asset))
		r.Tick()
	}
}

// SchedulerState reads the persisted scheduler state (D-52).
func (r *Rig) SchedulerState() ports.SchedulerState {
	r.TB.Helper()
	var st ports.SchedulerState
	err := r.Store.Do(r.Ctx, func(tx ports.Tx) error {
		var e error
		st, _, e = tx.SchedulerState().Load(r.Ctx)
		return e
	})
	if err != nil {
		r.TB.Fatalf("load scheduler state: %v", err)
	}
	return st
}

// PhaseOf is the phase the scheduler last published for asset, from the persisted state.
func (r *Rig) PhaseOf(asset shared.AssetID) (ports.AssetPhaseState, bool) {
	for _, a := range r.SchedulerState().Assets {
		if a.Asset == asset {
			return a, true
		}
	}
	return ports.AssetPhaseState{}, false
}
