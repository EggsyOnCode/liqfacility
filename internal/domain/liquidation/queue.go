package liquidation

import (
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// QueueConfig configures a LiquidationQueue (FR-LIQ-07).
type QueueConfig struct {
	// ShortfallTiebreak enables the FR-LIQ-07 tiebreak: within one eligibility
	// slot a larger estimated shortfall is served first. Default off.
	ShortfallTiebreak bool
	// Slot is the eligibility slot length (default 60s); must be positive when
	// the tiebreak is enabled. Slot k holds the eligibility times t with
	// floor(t.UnixNano() / Slot) == k.
	Slot time.Duration
}

// DefaultQueueConfig returns the default configuration: tiebreak off, 60s slot.
func DefaultQueueConfig() QueueConfig { return QueueConfig{Slot: 60 * time.Second} }

// QueueEntry is the queue's view of a Queued request.
type QueueEntry struct {
	id         shared.RequestID
	asset      shared.AssetID
	eligibleAt time.Time
	seq        shared.Sequence
	shortfall  shared.Money
	qty        shared.Quantity
}

// EntryOf returns the QueueEntry of a request. A request that is not Queued
// returns shared.ErrInvalidTransition.
func EntryOf(r *Request) (QueueEntry, error) {
	if r.state != shared.RequestStateQueued {
		return QueueEntry{}, fmt.Errorf("%w: %s request is not queued", shared.ErrInvalidTransition, r.state)
	}
	return NewQueueEntry(r.id, r.asset, r.eligibleAt, r.seq, r.shortfallEst, r.qty)
}

// NewQueueEntry builds an entry from raw fields (used by repositories and tests);
// all fields must be valid and eligibleAt non-zero, otherwise shared.ErrInvalidValue.
func NewQueueEntry(id shared.RequestID, asset shared.AssetID, eligibleAt time.Time, seq shared.Sequence, shortfall shared.Money, qty shared.Quantity) (QueueEntry, error) {
	if !id.IsValid() || !asset.IsValid() || eligibleAt.IsZero() || !seq.IsValid() || !shortfall.IsValid() || !qty.IsValid() || qty.IsZero() {
		return QueueEntry{}, fmt.Errorf("%w: queue entry %q", shared.ErrInvalidValue, id)
	}
	return QueueEntry{id: id, asset: asset, eligibleAt: eligibleAt, seq: seq, shortfall: shortfall, qty: qty}, nil
}

// ID returns the request ID.
func (e QueueEntry) ID() shared.RequestID { return e.id }

// Asset returns the asset.
func (e QueueEntry) Asset() shared.AssetID { return e.asset }

// EligibleAt returns the eligibility time.
func (e QueueEntry) EligibleAt() time.Time { return e.eligibleAt }

// Sequence returns the sequence number.
func (e QueueEntry) Sequence() shared.Sequence { return e.seq }

// EstimatedShortfall returns the estimated shortfall.
func (e QueueEntry) EstimatedShortfall() shared.Money { return e.shortfall }

// Quantity returns the queued quantity.
func (e QueueEntry) Quantity() shared.Quantity { return e.qty }

// Queue is the LiquidationQueue aggregate root: one per asset. It orders queued
// requests by (eligibility time, sequence number), optionally with the
// shortfall tiebreak of FR-LIQ-07, and offers Enqueue, Remove, Drain and Snapshot.
// Ordering is a pure function of the entries, never of insertion order, so a
// request that rejoins "at the head" with its original sequence lands where I5
// puts it. The queue raises no events; the requests do.
type Queue struct {
	asset   shared.AssetID
	cfg     QueueConfig
	entries []QueueEntry
	byID    map[shared.RequestID]QueueEntry
}

// NewQueue creates an empty queue for asset. An invalid asset or, with the
// tiebreak on, a non-positive slot returns shared.ErrInvalidValue.
func NewQueue(asset shared.AssetID, cfg QueueConfig) (*Queue, error) {
	if !asset.IsValid() || (cfg.ShortfallTiebreak && cfg.Slot <= 0) {
		return nil, fmt.Errorf("%w: queue needs a valid asset and, with the tiebreak, a positive slot", shared.ErrInvalidValue)
	}
	return &Queue{asset: asset, cfg: cfg, byID: map[shared.RequestID]QueueEntry{}}, nil
}

// Asset returns the queue's asset.
func (q *Queue) Asset() shared.AssetID { return q.asset }

// Len returns the number of queued entries.
func (q *Queue) Len() int { return len(q.entries) }

// Contains reports whether the request is queued.
func (q *Queue) Contains(id shared.RequestID) bool { _, ok := q.byID[id]; return ok }

// slotOf is floor(t.UnixNano() / Slot), rounding toward negative infinity.
func (q *Queue) slotOf(t time.Time) int64 {
	n, s := t.UnixNano(), int64(q.cfg.Slot)
	k := n / s
	if n%s != 0 && n < 0 {
		k--
	}
	return k
}

// less is the strict total order of the queue: slot and shortfall first when
// the tiebreak is on, then eligibility time, sequence and request ID.
func (q *Queue) less(a, b QueueEntry) bool {
	if q.cfg.ShortfallTiebreak {
		if sa, sb := q.slotOf(a.eligibleAt), q.slotOf(b.eligibleAt); sa != sb {
			return sa < sb
		}
		if c := a.shortfall.Cmp(b.shortfall); c != 0 {
			return c > 0
		}
	}
	if !a.eligibleAt.Equal(b.eligibleAt) {
		return a.eligibleAt.Before(b.eligibleAt)
	}
	if c := a.seq.Cmp(b.seq); c != 0 {
		return c < 0
	}
	return a.id < b.id
}

// Enqueue inserts the entry at its ordered position. A duplicate request ID
// returns shared.ErrConflict; an entry of another asset shared.ErrInvalidValue.
func (q *Queue) Enqueue(e QueueEntry) error {
	if !e.asset.Equal(q.asset) {
		return fmt.Errorf("%w: entry %q is for asset %s, queue is for %s", shared.ErrInvalidValue, e.id, e.asset, q.asset)
	}
	if q.Contains(e.id) {
		return fmt.Errorf("%w: request %q is already queued", shared.ErrConflict, e.id)
	}
	i := sort.Search(len(q.entries), func(i int) bool { return q.less(e, q.entries[i]) })
	q.entries = append(q.entries, QueueEntry{})
	copy(q.entries[i+1:], q.entries[i:])
	q.entries[i] = e
	q.byID[e.id] = e
	return nil
}

// Remove deletes the entry (cure, cancel, drain to reserve) and returns it; an
// unknown ID returns shared.ErrNotFound.
func (q *Queue) Remove(id shared.RequestID) (QueueEntry, error) {
	e, ok := q.byID[id]
	if !ok {
		return QueueEntry{}, fmt.Errorf("%w: request %q is not queued", shared.ErrNotFound, id)
	}
	i := sort.Search(len(q.entries), func(i int) bool { return !q.less(q.entries[i], e) })
	q.entries = append(q.entries[:i], q.entries[i+1:]...)
	delete(q.byID, id)
	return e, nil
}

// Peek returns the head entry and true, or false when empty.
func (q *Queue) Peek() (QueueEntry, bool) {
	if len(q.entries) == 0 {
		return QueueEntry{}, false
	}
	return q.entries[0], true
}

// Drain removes and returns up to n entries from the head, in order (FR-LIQ-09);
// n < 0 returns shared.ErrInvalidValue, n == 0 or an empty queue an empty slice.
func (q *Queue) Drain(n int) ([]QueueEntry, error) {
	if n < 0 {
		return nil, fmt.Errorf("%w: cannot drain %d entries", shared.ErrInvalidValue, n)
	}
	k := min(n, len(q.entries))
	out := append([]QueueEntry(nil), q.entries[:k]...)
	q.entries = append(q.entries[:0], q.entries[k:]...)
	for _, e := range out {
		delete(q.byID, e.id)
	}
	return out, nil
}

// Snapshot returns the entries in order without removing them (the auction's
// sell side, FR-AUC-03). The slice is a copy; mutating it never affects the queue.
func (q *Queue) Snapshot() []QueueEntry { return append([]QueueEntry(nil), q.entries...) }

// Clone returns an independent copy.
func (q *Queue) Clone() *Queue {
	c := &Queue{asset: q.asset, cfg: q.cfg, entries: q.Snapshot(), byID: make(map[shared.RequestID]QueueEntry, len(q.byID))}
	for id, e := range q.byID {
		c.byID[id] = e
	}
	return c
}
