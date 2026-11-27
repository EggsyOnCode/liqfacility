package apptest

import (
	"context"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/schedule"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// ErrInjected is the error a Fault injects.
var ErrInjected = errors.New("injected port failure")

// Fault counts the calls the application layer makes to its driven ports and can
// fail one of them: the first call made from one source line of the application
// code. A clean run records the lines (Sites); one run per line then fails it, so
// every error path of every port call of a scenario is taken once (robustness of
// the use cases to infrastructure failures, SRS 9.2).
type Fault struct {
	mu     sync.Mutex
	target string
	hit    bool
	sites  []string
	seen   map[string]bool
}

// Sites returns the application source lines that called a port, in order of first call.
func (f *Fault) Sites() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sites...)
}

// Hit reports whether the targeted call happened and was failed.
func (f *Fault) Hit() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hit
}

// check is called by every wrapped port method; it returns ErrInjected for the targeted call.
func (f *Fault) check() error {
	site := callSite()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seen == nil {
		f.seen = map[string]bool{}
	}
	if !f.seen[site] {
		f.seen[site] = true
		f.sites = append(f.sites, site)
	}
	if f.target != "" && site == f.target && !f.hit {
		f.hit = true
		return ErrInjected
	}
	return nil
}

// helperFrames are the application functions that only forward to a port: a
// failure of a call made through one of them is attributed to the call site of
// the helper as well, so every caller of the helper gets its error path taken.
var helperFrames = []string{"/internal/app/kit.", ".loadBook", "bookState).save"}

func isHelper(fn string) bool {
	for _, h := range helperFrames {
		if strings.Contains(fn, h) {
			return true
		}
	}
	return false
}

// callSite is the source line in application code that made the port call,
// followed by the lines of the helpers it went through.
func callSite() string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(3, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var site []string
	for {
		fr, more := frames.Next()
		if strings.Contains(fr.Function, "/internal/app/") && !strings.Contains(fr.Function, "apptest") && !strings.Contains(fr.Function, "_test.") {
			site = append(site, fr.File+":"+strconv.Itoa(fr.Line))
			if !isHelper(fr.Function) {
				return strings.Join(site, "<")
			}
		}
		if !more {
			break
		}
	}
	if len(site) == 0 {
		return "unknown"
	}
	return strings.Join(site, "<")
}

// faultUoW wraps a UnitOfWork so that its repositories fail on demand.
type faultUoW struct {
	inner ports.UnitOfWork
	f     *Fault
}

func (u faultUoW) Do(ctx context.Context, fn func(tx ports.Tx) error) error {
	if err := u.f.check(); err != nil {
		return err
	}
	return u.inner.Do(ctx, func(tx ports.Tx) error { return fn(faultTx{Tx: tx, f: u.f}) })
}

type faultTx struct {
	ports.Tx
	f *Fault
}

func (t faultTx) CapacityBooks() ports.CapacityBookRepo { return faultBooks{t.Tx.CapacityBooks(), t.f} }
func (t faultTx) Requests() ports.RequestRepo           { return faultRequests{t.Tx.Requests(), t.f} }
func (t faultTx) Queues() ports.QueueRepo               { return faultQueues{t.Tx.Queues(), t.f} }
func (t faultTx) Auctions() ports.AuctionRepo           { return faultAuctions{t.Tx.Auctions(), t.f} }
func (t faultTx) Providers() ports.ProviderAccountRepo  { return faultProviders{t.Tx.Providers(), t.f} }
func (t faultTx) SchedulerState() ports.SchedulerStateRepo {
	return faultSched{t.Tx.SchedulerState(), t.f}
}
func (t faultTx) Idempotency() ports.IdempotencyStore { return faultIdem{t.Tx.Idempotency(), t.f} }
func (t faultTx) Outbox() ports.Outbox                { return faultOutbox{t.Tx.Outbox(), t.f} }

type faultBooks struct {
	ports.CapacityBookRepo
	f *Fault
}

func (r faultBooks) Load(ctx context.Context, a shared.AssetID) (*capacity.Book, uint64, error) {
	if err := r.f.check(); err != nil {
		return nil, 0, err
	}
	return r.CapacityBookRepo.Load(ctx, a)
}

func (r faultBooks) Save(ctx context.Context, b *capacity.Book, a shared.AssetID, v uint64) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.CapacityBookRepo.Save(ctx, b, a, v)
}

type faultRequests struct {
	ports.RequestRepo
	f *Fault
}

func (r faultRequests) Load(ctx context.Context, id shared.RequestID) (*liquidation.Request, uint64, error) {
	if err := r.f.check(); err != nil {
		return nil, 0, err
	}
	return r.RequestRepo.Load(ctx, id)
}

func (r faultRequests) Save(ctx context.Context, q *liquidation.Request, id shared.RequestID, v uint64) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.RequestRepo.Save(ctx, q, id, v)
}

func (r faultRequests) ByAsset(ctx context.Context, a shared.AssetID, s ...shared.RequestState) ([]shared.RequestID, error) {
	if err := r.f.check(); err != nil {
		return nil, err
	}
	return r.RequestRepo.ByAsset(ctx, a, s...)
}

func (r faultRequests) ByPosition(ctx context.Context, v shared.VenueID, p shared.PositionID) ([]shared.RequestID, error) {
	if err := r.f.check(); err != nil {
		return nil, err
	}
	return r.RequestRepo.ByPosition(ctx, v, p)
}

type faultQueues struct {
	ports.QueueRepo
	f *Fault
}

func (r faultQueues) Load(ctx context.Context, a shared.AssetID) (*liquidation.Queue, uint64, error) {
	if err := r.f.check(); err != nil {
		return nil, 0, err
	}
	return r.QueueRepo.Load(ctx, a)
}

func (r faultQueues) Save(ctx context.Context, q *liquidation.Queue, a shared.AssetID, v uint64) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.QueueRepo.Save(ctx, q, a, v)
}

type faultAuctions struct {
	ports.AuctionRepo
	f *Fault
}

func (r faultAuctions) Load(ctx context.Context, id shared.AuctionID) (*auction.Auction, uint64, error) {
	if err := r.f.check(); err != nil {
		return nil, 0, err
	}
	return r.AuctionRepo.Load(ctx, id)
}

func (r faultAuctions) Save(ctx context.Context, a *auction.Auction, id shared.AuctionID, v uint64) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.AuctionRepo.Save(ctx, a, id, v)
}

func (r faultAuctions) Open(ctx context.Context, a shared.AssetID) (*auction.Auction, shared.AuctionID, uint64, error) {
	if err := r.f.check(); err != nil {
		return nil, "", 0, err
	}
	return r.AuctionRepo.Open(ctx, a)
}

type faultProviders struct {
	ports.ProviderAccountRepo
	f *Fault
}

func (r faultProviders) Load(ctx context.Context, id shared.ProviderID) (*escrow.ProviderAccount, uint64, error) {
	if err := r.f.check(); err != nil {
		return nil, 0, err
	}
	return r.ProviderAccountRepo.Load(ctx, id)
}

func (r faultProviders) Save(ctx context.Context, a *escrow.ProviderAccount, id shared.ProviderID, v uint64) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.ProviderAccountRepo.Save(ctx, a, id, v)
}

func (r faultProviders) List(ctx context.Context) ([]shared.ProviderID, error) {
	if err := r.f.check(); err != nil {
		return nil, err
	}
	return r.ProviderAccountRepo.List(ctx)
}

type faultSched struct {
	ports.SchedulerStateRepo
	f *Fault
}

func (r faultSched) Load(ctx context.Context) (ports.SchedulerState, uint64, error) {
	if err := r.f.check(); err != nil {
		return ports.SchedulerState{}, 0, err
	}
	return r.SchedulerStateRepo.Load(ctx)
}

func (r faultSched) Save(ctx context.Context, s ports.SchedulerState, v uint64) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.SchedulerStateRepo.Save(ctx, s, v)
}

type faultIdem struct {
	ports.IdempotencyStore
	f *Fault
}

func (r faultIdem) Lookup(ctx context.Context, scope, key string) ([]byte, bool, error) {
	if err := r.f.check(); err != nil {
		return nil, false, err
	}
	return r.IdempotencyStore.Lookup(ctx, scope, key)
}

func (r faultIdem) Record(ctx context.Context, scope, key string, result []byte) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.IdempotencyStore.Record(ctx, scope, key, result)
}

type faultOutbox struct {
	ports.Outbox
	f *Fault
}

func (r faultOutbox) Append(ctx context.Context, evs ...events.DomainEvent) error {
	if err := r.f.check(); err != nil {
		return err
	}
	return r.Outbox.Append(ctx, evs...)
}

type faultSettlement struct {
	ports.Settlement
	f *Fault
}

func (s faultSettlement) RegisterProvider(ctx context.Context, p shared.ProviderID, addr string) error {
	if err := s.f.check(); err != nil {
		return err
	}
	return s.Settlement.RegisterProvider(ctx, p, addr)
}

func (s faultSettlement) Execute(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	if err := s.f.check(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.Settlement.Execute(ctx, ins)
}

func (s faultSettlement) FillSettled(ctx context.Context, id shared.FillID) (bool, error) {
	if err := s.f.check(); err != nil {
		return false, err
	}
	return s.Settlement.FillSettled(ctx, id)
}

func (s faultSettlement) Balances(ctx context.Context, p shared.ProviderID) (ports.EscrowBalances, error) {
	if err := s.f.check(); err != nil {
		return ports.EscrowBalances{}, err
	}
	return s.Settlement.Balances(ctx, p)
}

func (s faultSettlement) Deposit(ctx context.Context, p shared.ProviderID, a shared.Money) (ports.SettlementReceipt, error) {
	if err := s.f.check(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.Settlement.Deposit(ctx, p, a)
}

func (s faultSettlement) Withdraw(ctx context.Context, p shared.ProviderID, a shared.Money) (ports.SettlementReceipt, error) {
	if err := s.f.check(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.Settlement.Withdraw(ctx, p, a)
}

func (s faultSettlement) Lock(ctx context.Context, ref ports.LockRef, p shared.ProviderID, a shared.Money) (ports.SettlementReceipt, error) {
	if err := s.f.check(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.Settlement.Lock(ctx, ref, p, a)
}

func (s faultSettlement) Unlock(ctx context.Context, ref ports.LockRef) (ports.SettlementReceipt, error) {
	if err := s.f.check(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.Settlement.Unlock(ctx, ref)
}

type faultVenue struct {
	ports.VenueGateway
	f *Fault
}

func (v faultVenue) PublishPhase(ctx context.Context, a shared.AssetID, p shared.MarketPhase, until time.Time) error {
	if err := v.f.check(); err != nil {
		return err
	}
	return v.VenueGateway.PublishPhase(ctx, a, p, until)
}

func (v faultVenue) PublishCoverage(ctx context.Context, a shared.AssetID, bp int64, until time.Time) error {
	if err := v.f.check(); err != nil {
		return err
	}
	return v.VenueGateway.PublishCoverage(ctx, a, bp, until)
}

func (v faultVenue) MarkQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID, until time.Time) error {
	if err := v.f.check(); err != nil {
		return err
	}
	return v.VenueGateway.MarkQueued(ctx, venue, pos, until)
}

func (v faultVenue) ClearQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error {
	if err := v.f.check(); err != nil {
		return err
	}
	return v.VenueGateway.ClearQueued(ctx, venue, pos)
}

func (v faultVenue) Notify(ctx context.Context, venue shared.VenueID, ev ports.RequestStateChanged) error {
	if err := v.f.check(); err != nil {
		return err
	}
	return v.VenueGateway.Notify(ctx, venue, ev)
}

type faultPrices struct {
	ports.PriceFeed
	f *Fault
}

func (p faultPrices) Latest(ctx context.Context, a shared.AssetID) (ports.PriceObservation, error) {
	if err := p.f.check(); err != nil {
		return ports.PriceObservation{}, err
	}
	return p.PriceFeed.Latest(ctx, a)
}

type faultHalts struct {
	ports.HaltFeed
	f *Fault
}

func (h faultHalts) HaltsBetween(ctx context.Context, from, to time.Time) ([]schedule.Halt, error) {
	if err := h.f.check(); err != nil {
		return nil, err
	}
	return h.HaltFeed.HaltsBetween(ctx, from, to)
}

type faultAssets struct {
	ports.AssetUniverse
	f *Fault
}

func (a faultAssets) Assets(ctx context.Context) ([]shared.AssetID, error) {
	if err := a.f.check(); err != nil {
		return nil, err
	}
	return a.AssetUniverse.Assets(ctx)
}

type faultCalendar struct {
	ports.MarketCalendar
	f *Fault
}

func (c faultCalendar) Session(ctx context.Context, day time.Time) (time.Time, time.Time, bool, error) {
	if err := c.f.check(); err != nil {
		return time.Time{}, time.Time{}, false, err
	}
	return c.MarketCalendar.Session(ctx, day)
}

type faultSequences struct {
	ports.SequenceSource
	f *Fault
}

func (s faultSequences) Next(ctx context.Context) (shared.Sequence, error) {
	if err := s.f.check(); err != nil {
		return shared.Sequence{}, err
	}
	return s.SequenceSource.Next(ctx)
}

// NewFaultRig builds a rig whose facility reaches every driven port through f.
func NewFaultRig(t testing.TB, f *Fault, opts ...Option) *Rig {
	t.Helper()
	r := NewRig(t, opts...)
	d := r.Deps()
	d.UoW = faultUoW{inner: r.UoW, f: f}
	d.Settlement = faultSettlement{Settlement: r.Settle, f: f}
	d.Venue = faultVenue{VenueGateway: d.Venue, f: f}
	d.Prices = faultPrices{PriceFeed: r.Prices, f: f}
	d.Halts = faultHalts{HaltFeed: r.Halts, f: f}
	d.Assets = faultAssets{AssetUniverse: r.Universe, f: f}
	d.Calendar = faultCalendar{MarketCalendar: r.Calendar, f: f}
	d.Sequences = faultSequences{SequenceSource: r.Seq, f: f}
	fac, err := facility.New(d, r.Cfg)
	if err != nil {
		t.Fatalf("facility.New: %v", err)
	}
	r.F = fac
	return r
}

// Scenario drives a facility through a flow and ignores every error: it is run
// once clean and then once per port call site with that call failed.
type Scenario func(mk func() *Rig)

// SweepFaults runs the scenario clean, then once per application source line that
// called a port with the first call from that line failed, the runs in parallel.
// A use case must fail or recover cleanly: no panic, no hang.
func SweepFaults(t *testing.T, scenario Scenario) {
	t.Helper()
	clean := &Fault{}
	scenario(func() *Rig { return NewFaultRig(t, clean) })
	for i, site := range clean.Sites() {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			f := &Fault{target: site}
			scenario(func() *Rig { return NewFaultRig(t, f) })
		})
	}
}
