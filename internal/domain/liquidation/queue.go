package liquidation

import (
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
func DefaultQueueConfig() QueueConfig { panic("unimplemented") }

// QueueEntry is the queue's view of a Queued request.
type QueueEntry struct{ _ int }

// EntryOf returns the QueueEntry of a request. A request that is not Queued
// returns shared.ErrInvalidTransition.
func EntryOf(r *Request) (QueueEntry, error) { panic("unimplemented") }

// NewQueueEntry builds an entry from raw fields (used by repositories and tests);
// all fields must be valid and eligibleAt non-zero, otherwise shared.ErrInvalidValue.
func NewQueueEntry(id shared.RequestID, asset shared.AssetID, eligibleAt time.Time, seq shared.Sequence, shortfall shared.Money, qty shared.Quantity) (QueueEntry, error) {
	panic("unimplemented")
}

// ID returns the request ID.
func (e QueueEntry) ID() shared.RequestID { panic("unimplemented") }

// Asset returns the asset.
func (e QueueEntry) Asset() shared.AssetID { panic("unimplemented") }

// EligibleAt returns the eligibility time.
func (e QueueEntry) EligibleAt() time.Time { panic("unimplemented") }

// Sequence returns the sequence number.
func (e QueueEntry) Sequence() shared.Sequence { panic("unimplemented") }

// EstimatedShortfall returns the estimated shortfall.
func (e QueueEntry) EstimatedShortfall() shared.Money { panic("unimplemented") }

// Quantity returns the queued quantity.
func (e QueueEntry) Quantity() shared.Quantity { panic("unimplemented") }

// Queue is the LiquidationQueue aggregate root: one per asset. It orders queued
// requests by (eligibility time, sequence number), optionally with the
// shortfall tiebreak of FR-LIQ-07, and offers Enqueue, Remove, Drain and Snapshot.
// Ordering is a pure function of the entries, never of insertion order, so a
// request that rejoins "at the head" with its original sequence lands where I5
// puts it. The queue raises no events; the requests do.
type Queue struct{ _ int }

// NewQueue creates an empty queue for asset. An invalid asset or, with the
// tiebreak on, a non-positive slot returns shared.ErrInvalidValue.
func NewQueue(asset shared.AssetID, cfg QueueConfig) (*Queue, error) { panic("unimplemented") }

// Asset returns the queue's asset.
func (q *Queue) Asset() shared.AssetID { panic("unimplemented") }

// Len returns the number of queued entries.
func (q *Queue) Len() int { panic("unimplemented") }

// Contains reports whether the request is queued.
func (q *Queue) Contains(id shared.RequestID) bool { panic("unimplemented") }

// Enqueue inserts the entry at its ordered position. A duplicate request ID
// returns shared.ErrConflict; an entry of another asset shared.ErrInvalidValue.
func (q *Queue) Enqueue(e QueueEntry) error { panic("unimplemented") }

// Remove deletes the entry (cure, cancel, drain to reserve) and returns it; an
// unknown ID returns shared.ErrNotFound.
func (q *Queue) Remove(id shared.RequestID) (QueueEntry, error) { panic("unimplemented") }

// Peek returns the head entry and true, or false when empty.
func (q *Queue) Peek() (QueueEntry, bool) { panic("unimplemented") }

// Drain removes and returns up to n entries from the head, in order (FR-LIQ-09);
// n < 0 returns shared.ErrInvalidValue, n == 0 or an empty queue an empty slice.
func (q *Queue) Drain(n int) ([]QueueEntry, error) { panic("unimplemented") }

// Snapshot returns the entries in order without removing them (the auction's
// sell side, FR-AUC-03). The slice is a copy; mutating it never affects the queue.
func (q *Queue) Snapshot() []QueueEntry { panic("unimplemented") }

// Clone returns an independent copy.
func (q *Queue) Clone() *Queue { panic("unimplemented") }
