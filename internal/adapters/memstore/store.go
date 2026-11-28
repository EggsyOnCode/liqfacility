package memstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Store is the in-memory persistence adapter: every repository of ports.Tx, the
// Outbox, the IdempotencyStore, the SchedulerStateRepo and an append-only event
// log, behind one UnitOfWork (NFR-04, NFR-05, NFR-06, D-44, D-52). The contract
// the tests specify is recorded in docs/decisions.md (D-L8-01, D-L8-02, D-L8-09).
type Store struct {
	pub ports.EventPublisher

	mu        sync.Mutex // serialises transactions and guards everything below
	books     *table[shared.AssetID, *capacity.Book]
	queues    *table[shared.AssetID, *liquidation.Queue]
	requests  *table[shared.RequestID, *liquidation.Request]
	auctions  *table[shared.AuctionID, *auction.Auction]
	providers *table[shared.ProviderID, *escrow.ProviderAccount]
	sched     schedEntry
	idem      map[[2]string][]byte
	log       []events.DomainEvent
}

type schedEntry struct {
	state   ports.SchedulerState
	version uint64
}

var _ ports.UnitOfWork = (*Store)(nil)

// New returns an empty Store. After every committed Do the events appended
// through the Outbox are handed to pub in order; pub may be nil (nothing is
// published, the event log still records them).
func New(pub ports.EventPublisher) *Store {
	return &Store{
		pub:       pub,
		books:     newTable[shared.AssetID]((*capacity.Book).Clone),
		queues:    newTable[shared.AssetID]((*liquidation.Queue).Clone),
		requests:  newTable[shared.RequestID]((*liquidation.Request).Clone),
		auctions:  newTable[shared.AuctionID]((*auction.Auction).Clone),
		providers: newTable[shared.ProviderID]((*escrow.ProviderAccount).Clone),
		idem:      map[[2]string][]byte{},
	}
}

// Do implements ports.UnitOfWork.
func (s *Store) Do(ctx context.Context, fn func(tx ports.Tx) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	evs, err := s.run(fn)
	if err != nil {
		return err
	}
	if s.pub == nil || len(evs) == 0 {
		return nil
	}
	if err := s.pub.Publish(ctx, evs...); err != nil {
		return fmt.Errorf("memstore: publish after commit: %w", err)
	}
	return nil
}

// run executes fn and commits atomically; it returns the committed events.
func (s *Store) run(fn func(tx ports.Tx) error) ([]events.DomainEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.begin()
	if err := fn(t); err != nil {
		return nil, err
	}
	t.commit()
	return t.outbox.staged, nil
}

func (s *Store) begin() *tx {
	t := &tx{s: s}
	t.books, t.queues = newView(s.books), newView(s.queues)
	t.requests, t.auctions = newView(s.requests), newView(s.auctions)
	t.providers = newView(s.providers)
	t.sched = &schedRepo{s: s}
	t.idem = &idemStore{s: s, staged: map[[2]string][]byte{}}
	t.outbox = &outbox{}
	return t
}

// Events returns a copy of the append-only event log: every event of every
// committed transaction, in commit order and, within a transaction, in Append
// order (NFR-06). Events of rolled-back transactions never appear.
func (s *Store) Events() []events.DomainEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]events.DomainEvent(nil), s.log...)
}

// EventsFor returns the events of the log whose AggregateID is aggregateID, in log order.
func (s *Store) EventsFor(aggregateID string) []events.DomainEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []events.DomainEvent
	for _, e := range s.log {
		if e.AggregateID() == aggregateID {
			out = append(out, e)
		}
	}
	return out
}

// tx is one transaction: staged writes that reach the Store only on commit.
type tx struct {
	s         *Store
	books     *view[shared.AssetID, *capacity.Book]
	queues    *view[shared.AssetID, *liquidation.Queue]
	requests  *view[shared.RequestID, *liquidation.Request]
	auctions  *view[shared.AuctionID, *auction.Auction]
	providers *view[shared.ProviderID, *escrow.ProviderAccount]
	sched     *schedRepo
	idem      *idemStore
	outbox    *outbox
}

func (t *tx) CapacityBooks() ports.CapacityBookRepo    { return bookRepo{t.books} }
func (t *tx) Requests() ports.RequestRepo              { return requestRepo{t.requests} }
func (t *tx) Queues() ports.QueueRepo                  { return queueRepo{t.queues} }
func (t *tx) Auctions() ports.AuctionRepo              { return auctionRepo{t.auctions} }
func (t *tx) Providers() ports.ProviderAccountRepo     { return providerRepo{t.providers} }
func (t *tx) SchedulerState() ports.SchedulerStateRepo { return t.sched }
func (t *tx) Idempotency() ports.IdempotencyStore      { return t.idem }
func (t *tx) Outbox() ports.Outbox                     { return t.outbox }

func (t *tx) commit() {
	t.books.commit()
	t.queues.commit()
	t.requests.commit()
	t.auctions.commit()
	t.providers.commit()
	if t.sched.staged != nil {
		t.s.sched = *t.sched.staged
	}
	for k, v := range t.idem.staged {
		t.s.idem[k] = v
	}
	t.s.log = append(t.s.log, t.outbox.staged...)
}

func cloneSched(st ports.SchedulerState) ports.SchedulerState {
	st.Assets = append([]ports.AssetPhaseState(nil), st.Assets...)
	for i := range st.Assets {
		st.Assets[i].CoverageTriggers = append([]string(nil), st.Assets[i].CoverageTriggers...)
	}
	return st
}

// schedRepo is the single SchedulerState row (D-52).
type schedRepo struct {
	s      *Store
	staged *schedEntry
}

func (r *schedRepo) cur() schedEntry {
	if r.staged != nil {
		return *r.staged
	}
	return r.s.sched
}

func (r *schedRepo) Load(context.Context) (ports.SchedulerState, uint64, error) {
	c := r.cur()
	return cloneSched(c.state), c.version, nil
}

func (r *schedRepo) Save(_ context.Context, st ports.SchedulerState, expected uint64) error {
	c := r.cur()
	if c.version != expected {
		return fmt.Errorf("%w: scheduler state is at version %d, expected %d", shared.ErrConflict, c.version, expected)
	}
	r.staged = &schedEntry{state: cloneSched(st), version: c.version + 1}
	return nil
}

// idemStore is the idempotency record store (D-L8-02).
type idemStore struct {
	s      *Store
	staged map[[2]string][]byte
}

func idemKey(scope, key string) ([2]string, error) {
	if scope == "" || key == "" {
		return [2]string{}, fmt.Errorf("%w: idempotency scope and key must be non-empty", shared.ErrInvalidValue)
	}
	return [2]string{scope, key}, nil
}

func (i *idemStore) get(k [2]string) ([]byte, bool) {
	if v, ok := i.staged[k]; ok {
		return v, true
	}
	v, ok := i.s.idem[k]
	return v, ok
}

func (i *idemStore) Lookup(_ context.Context, scope, key string) ([]byte, bool, error) {
	k, err := idemKey(scope, key)
	if err != nil {
		return nil, false, err
	}
	v, ok := i.get(k)
	if !ok {
		return nil, false, nil
	}
	return append([]byte{}, v...), true, nil
}

func (i *idemStore) Record(_ context.Context, scope, key string, result []byte) error {
	k, err := idemKey(scope, key)
	if err != nil {
		return err
	}
	if old, ok := i.get(k); ok {
		if bytes.Equal(old, result) {
			return nil
		}
		return fmt.Errorf("%w: idempotency key %q already recorded with another result", shared.ErrConflict, key)
	}
	i.staged[k] = append([]byte{}, result...)
	return nil
}

// outbox stages the events of one transaction (NFR-05, NFR-06).
type outbox struct{ staged []events.DomainEvent }

func (o *outbox) Append(_ context.Context, evs ...events.DomainEvent) error {
	for _, e := range evs {
		if e == nil {
			return errors.Join(shared.ErrInvalidValue, errors.New("memstore: nil event"))
		}
	}
	o.staged = append(o.staged, evs...)
	return nil
}
