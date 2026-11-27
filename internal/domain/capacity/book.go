package capacity

import (
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Book is the CapacityBook aggregate root: one per asset (D-15). It holds the
// asset's live Commitments and their Reservations so that allocation is atomic
// and two requests can never reserve the same capacity. Expired, cancelled and
// fully consumed commitments are pruned from the live set (D-15).
//
// Internally the live set is kept three ways: posting order (all), price
// priority (order: discount ascending, then posting sequence, I4) and an ID
// index. The price-priority slice makes Reserve a short walk instead of a sort
// (NFR-09). The book never reads the wall clock; seen is the latest instant any
// successful call carried and only feeds the Available field of read views.
type Book struct {
	asset shared.AssetID
	cfg   Config

	all   []*commitment
	order []*commitment
	ids   *idIndex

	resByID  map[shared.ReservationID]*reservation
	resByReq map[shared.RequestID][]*reservation

	commitSeq int
	resSeq    int
	eventSeq  int
	seen      time.Time
}

// idIndex maps every commitment ID ever posted to its posting sequence; entries
// are never removed, so an ID is never reused after pruning (D-L2-04). A clone
// shares the index until one of the two posts, which copies it first.
type idIndex struct {
	seq    map[shared.CommitmentID]int
	shared bool
}

// commitment is the Commitment entity. reserved counts Held and Settling slices,
// consumed the Consumed ones and free is quantity - reserved - consumed.
type commitment struct {
	id       shared.CommitmentID
	provider shared.ProviderID
	window   shared.CapacityWindow
	quantity shared.Quantity
	discount shared.BasisPoints
	fee      shared.BasisPoints
	locked   shared.Money
	state    CommitmentState
	postedAt time.Time
	seq      int

	total    *big.Int
	reserved *big.Int
	consumed *big.Int
	free     *big.Int

	slices []*reservation
	heldN  int // slices in Held
	openN  int // slices in Held or Settling

	// shared is true while another Book (a clone) holds the same commitment:
	// it is then read-only here and Book.own copies it before any change.
	shared bool
}

// reservation is the Reservation slice entity.
type reservation struct {
	id        shared.ReservationID
	cm        *commitment
	request   shared.RequestID
	qty       *big.Int
	state     ReservationState
	createdAt time.Time
	expiresAt time.Time
	seq       int
}

// NewBook builds the empty CapacityBook of one asset (D-15). The asset must be
// valid and the config durations must be positive (LeadTime may be zero);
// otherwise the error wraps shared.ErrInvalidValue.
func NewBook(asset shared.AssetID, cfg Config) (*Book, error) {
	if !asset.IsValid() {
		return nil, fmt.Errorf("%w: capacity book needs a valid asset", shared.ErrInvalidValue)
	}
	if cfg.ReservationTTL <= 0 || cfg.MaxWindow <= 0 || cfg.LeadTime < 0 {
		return nil, fmt.Errorf("%w: capacity config durations must be positive", shared.ErrInvalidValue)
	}
	return &Book{
		asset:    asset,
		cfg:      cfg,
		ids:      &idIndex{seq: map[shared.CommitmentID]int{}},
		resByID:  map[shared.ReservationID]*reservation{},
		resByReq: map[shared.RequestID][]*reservation{},
	}, nil
}

// Asset returns the book's asset.
func (b *Book) Asset() shared.AssetID { return b.asset }

// LiveCount is the number of commitments in the live set.
func (b *Book) LiveCount() int { return len(b.all) }

// Clone returns an independent copy (repositories hand out copies on Load). It is
// copy-on-write: commitments, which dominate the size of a book, are shared with
// the original and flagged read-only on both sides, and a Book copies one only
// when it first changes it, so cloning a book of 10 000 commitments costs a few
// pointer copies (NFR-09). The caller may not clone concurrently.
func (b *Book) Clone() *Book {
	n := *b
	for _, c := range b.all {
		c.shared = true
	}
	b.ids.shared = true
	n.all = append([]*commitment(nil), b.all...)
	n.order = append([]*commitment(nil), b.order...)
	n.resByID = make(map[shared.ReservationID]*reservation, len(b.resByID))
	for id, r := range b.resByID {
		n.resByID[id] = r
	}
	n.resByReq = make(map[shared.RequestID][]*reservation, len(b.resByReq))
	for req, list := range b.resByReq {
		n.resByReq[req] = append([]*reservation(nil), list...)
	}
	return &n
}

// bySeq returns the live commitment with the posting sequence, or nil. The
// posting list is ascending by sequence.
func (b *Book) bySeq(seq int) *commitment {
	i := sort.Search(len(b.all), func(i int) bool { return b.all[i].seq >= seq })
	if i < len(b.all) && b.all[i].seq == seq {
		return b.all[i]
	}
	return nil
}

// current returns the commitment of this Book that c stands for.
func (b *Book) current(c *commitment) *commitment { return b.bySeq(c.seq) }

// own returns a commitment of this Book that may be changed: c itself when it is
// not shared with a clone, otherwise a private copy that replaces it in the
// posting list, the price-priority order and the reservation indexes.
func (b *Book) own(c *commitment) *commitment {
	if !c.shared {
		return c
	}
	cp := c.clone()
	cp.shared = false
	i := sort.Search(len(b.all), func(i int) bool { return b.all[i].seq >= c.seq })
	b.all[i] = cp
	j := sort.Search(len(b.order), func(j int) bool {
		o := b.order[j]
		if d := o.discount.Cmp(c.discount); d != 0 {
			return d > 0
		}
		return o.seq >= c.seq
	})
	b.order[j] = cp
	for k, old := range c.slices {
		b.resByID[old.id] = cp.slices[k]
		list := b.resByReq[old.request]
		for m := range list {
			if list[m] == old {
				list[m] = cp.slices[k]
			}
		}
	}
	return cp
}

// ownSlice returns the changeable reservation with r's ID, copying its
// commitment first when it is shared.
func (b *Book) ownSlice(r *reservation) *reservation {
	b.own(b.current(r.cm))
	return b.resByID[r.id]
}

// writableIDs returns the ID index of this Book, copied first when shared.
func (b *Book) writableIDs() *idIndex {
	if b.ids.shared {
		cp := &idIndex{seq: make(map[shared.CommitmentID]int, len(b.ids.seq)+1)}
		for id, seq := range b.ids.seq {
			cp.seq[id] = seq
		}
		b.ids = cp
	}
	return b.ids
}

func (c *commitment) clone() *commitment {
	cp := *c
	cp.total, cp.reserved = new(big.Int).Set(c.total), new(big.Int).Set(c.reserved)
	cp.consumed, cp.free = new(big.Int).Set(c.consumed), new(big.Int).Set(c.free)
	cp.slices = make([]*reservation, len(c.slices))
	for i, r := range c.slices {
		rc := *r
		rc.cm = &cp
		rc.qty = new(big.Int).Set(r.qty)
		cp.slices[i] = &rc
	}
	return &cp
}

// observe records the latest instant of a successful call; done wraps a
// behaviour method's result so a failed call leaves the book untouched.
func (b *Book) done(now time.Time, evs []events.Event, err error) ([]events.Event, error) {
	if err != nil {
		return nil, err
	}
	if now.After(b.seen) {
		b.seen = now
	}
	return evs, nil
}

// meta builds the next event envelope; IDs derive from the book's own history.
func (b *Book) meta(now time.Time) events.Meta {
	b.eventSeq++
	m, err := events.NewMeta(fmt.Sprintf("%s#e%d", b.asset, b.eventSeq), b.asset.String(), now)
	if err != nil {
		// Unreachable for a valid asset and a non-zero instant; keep the zero meta out of events.
		return events.Meta{}
	}
	return m
}

func (b *Book) nextReservationID() shared.ReservationID {
	b.resSeq++
	return shared.ReservationID(fmt.Sprintf("%s#r%d", b.asset, b.resSeq))
}

// insert adds a commitment to the posting list, the ID index and the price-priority order.
func (b *Book) insert(c *commitment) {
	b.all = append(b.all, c)
	b.writableIDs().seq[c.id] = c.seq
	i := sort.Search(len(b.order), func(i int) bool {
		o := b.order[i]
		if d := o.discount.Cmp(c.discount); d != 0 {
			return d > 0
		}
		return o.seq > c.seq
	})
	b.order = append(b.order, nil)
	copy(b.order[i+1:], b.order[i:])
	b.order[i] = c
}

// prune removes the given commitments and their slices from the live set in one pass.
func (b *Book) prune(gone map[*commitment]bool) {
	if len(gone) == 0 {
		return
	}
	b.all = keep(b.all, gone)
	b.order = keep(b.order, gone)
	for c := range gone {
		for _, r := range c.slices {
			delete(b.resByID, r.id)
			b.dropFromRequest(r)
		}
	}
}

func keep(list []*commitment, gone map[*commitment]bool) []*commitment {
	out := list[:0]
	for _, c := range list {
		if !gone[c] {
			out = append(out, c)
		}
	}
	for i := len(out); i < len(list); i++ {
		list[i] = nil
	}
	return out
}

func (b *Book) dropFromRequest(r *reservation) {
	list := b.resByReq[r.request]
	out := list[:0]
	for _, x := range list {
		if x != r {
			out = append(out, x)
		}
	}
	if len(out) == 0 {
		delete(b.resByReq, r.request)
		return
	}
	b.resByReq[r.request] = out
}
