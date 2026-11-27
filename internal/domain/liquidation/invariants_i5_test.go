package liquidation_test

import (
	"fmt"
	"math/big"
	"sort"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// I5 (FIFO fairness): a request with an earlier (eligibility time, sequence) is
// never served after a later one for the same asset, except through the
// shortfall tiebreak within one eligibility slot (FR-LIQ-07, flag, default off).
//
// The reference model below is an independent oracle built only from the
// documented ordering contract; it never looks at queue internals.

type i5Entry struct {
	id        shared.RequestID
	eligible  time.Time
	seq       uint64
	shortfall int64 // micro-USD
	e         liquidation.QueueEntry
}

type i5Model struct {
	tiebreak bool
	slot     time.Duration
	entries  map[string]i5Entry
}

func (m *i5Model) slotOf(t time.Time) int64 {
	n := t.UnixNano()
	s := int64(m.slot)
	k := n / s
	if n%s != 0 && n < 0 {
		k--
	}
	return k
}

// before reports whether a must be served before b.
func (m *i5Model) before(a, b i5Entry) bool {
	if m.tiebreak && m.slotOf(a.eligible) == m.slotOf(b.eligible) && a.shortfall != b.shortfall {
		return a.shortfall > b.shortfall
	}
	if !a.eligible.Equal(b.eligible) {
		return a.eligible.Before(b.eligible)
	}
	return a.seq < b.seq
}

func (m *i5Model) sorted() []i5Entry {
	out := make([]i5Entry, 0, len(m.entries))
	for _, e := range m.entries {
		out = append(out, e)
	}
	// Total order: slot (when tiebreak) first, then within-slot rule. With the
	// flag on, slot order coincides with eligibility order across slots.
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if m.tiebreak {
			sa, sb := m.slotOf(a.eligible), m.slotOf(b.eligible)
			if sa != sb {
				return sa < sb
			}
		}
		return m.before(a, b)
	})
	return out
}

func i5Ids(es []liquidation.QueueEntry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.ID().String()
	}
	return out
}

func i5ModelIds(es []i5Entry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.id.String()
	}
	return out
}

func i5Equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// i5Check asserts I5 on the queue snapshot directly (pairwise, without the
// oracle's sort) and against the oracle's full order.
func i5Check(t *rapid.T, q *liquidation.Queue, m *i5Model) {
	snap := q.Snapshot()
	if q.Len() != len(m.entries) || len(snap) != len(m.entries) {
		t.Fatalf("len: queue %d snapshot %d model %d", q.Len(), len(snap), len(m.entries))
	}
	// Pairwise: no later-ordered entry precedes an earlier-ordered one.
	for i := 0; i < len(snap); i++ {
		for j := i + 1; j < len(snap); j++ {
			a, b := m.entries[snap[i].ID().String()], m.entries[snap[j].ID().String()]
			if m.before(b, a) && !m.before(a, b) {
				// b strictly precedes a by the contract, yet a is served first.
				// Cross-slot with the tiebreak on is governed by slot order.
				if m.tiebreak && m.slotOf(a.eligible) != m.slotOf(b.eligible) {
					if m.slotOf(a.eligible) < m.slotOf(b.eligible) {
						continue
					}
				}
				t.Fatalf("I5 violated: %s (elig %v seq %d sf %d) served before %s (elig %v seq %d sf %d)",
					a.id, a.eligible, a.seq, a.shortfall, b.id, b.eligible, b.seq, b.shortfall)
			}
		}
	}
	want := i5ModelIds(m.sorted())
	if got := i5Ids(snap); !i5Equal(got, want) {
		t.Fatalf("snapshot order %v != model order %v", got, want)
	}
	head, ok := q.Peek()
	if ok != (len(want) > 0) {
		t.Fatalf("Peek ok=%v with %d entries", ok, len(want))
	}
	if ok && head.ID().String() != want[0] {
		t.Fatalf("Peek %s != model head %s", head.ID(), want[0])
	}
}

func i5Run(t *rapid.T, tiebreak bool) {
	asset := i5Asset(t)
	slot := time.Duration(rapid.SampledFrom([]int{10, 60, 90}).Draw(t, "slotSeconds")) * time.Second
	cfg := liquidation.QueueConfig{ShortfallTiebreak: tiebreak, Slot: slot}
	q, err := liquidation.NewQueue(asset, cfg)
	if err != nil {
		t.Fatalf("NewQueue: %v", err)
	}
	m := &i5Model{tiebreak: tiebreak, slot: slot, entries: map[string]i5Entry{}}
	now := t0
	var nextSeq uint64
	var nextID int
	var removed []i5Entry // candidates for requeue "at the head" with original keys

	t.Repeat(map[string]func(*rapid.T){
		"": func(t *rapid.T) { i5Check(t, q, m) },
		"tick": func(t *rapid.T) {
			now = now.Add(time.Duration(rapid.IntRange(0, 120).Draw(t, "dt")) * time.Second)
		},
		"enqueue": func(t *rapid.T) {
			nextSeq += uint64(rapid.IntRange(1, 3).Draw(t, "seqGap"))
			nextID++
			// Eligibility at or just after "now": submits and cures arrive over time,
			// with deliberate collisions on exact timestamps.
			elig := now.Add(time.Duration(rapid.IntRange(0, 3).Draw(t, "eligOff")) * time.Second)
			sf := int64(rapid.IntRange(0, 5).Draw(t, "shortfall")) * 1_000_000
			sfm, _ := shared.NewMoney(bigInt(sf))
			sq, _ := shared.NewSequence(nextSeq)
			id, _ := shared.NewRequestID(fmt.Sprintf("req-%04d", nextID))
			e, err := liquidation.NewQueueEntry(id, asset, elig, sq, sfm, i5Qty(t))
			if err != nil {
				t.Fatalf("NewQueueEntry: %v", err)
			}
			if err := q.Enqueue(e); err != nil {
				t.Fatalf("Enqueue: %v", err)
			}
			m.entries[id.String()] = i5Entry{id: id, eligible: elig, seq: nextSeq, shortfall: sf, e: e}
		},
		"remove": func(t *rapid.T) { // cure / cancel
			if len(m.entries) == 0 {
				t.Skip("empty")
			}
			ids := i5ModelIds(m.sorted())
			id := rapid.SampledFrom(ids).Draw(t, "victim")
			rid, _ := shared.NewRequestID(id)
			got, err := q.Remove(rid)
			if err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if got.ID().String() != id {
				t.Fatalf("Remove returned %s want %s", got.ID(), id)
			}
			removed = append(removed, m.entries[id])
			delete(m.entries, id)
		},
		"requeue": func(t *rapid.T) { // settlement failure: rejoin with original keys
			if len(removed) == 0 {
				t.Skip("nothing removed")
			}
			i := rapid.IntRange(0, len(removed)-1).Draw(t, "idx")
			r := removed[i]
			if _, dup := m.entries[r.id.String()]; dup {
				t.Skip("already back")
			}
			if err := q.Enqueue(r.e); err != nil {
				t.Fatalf("requeue Enqueue: %v", err)
			}
			m.entries[r.id.String()] = r
			removed = append(removed[:i], removed[i+1:]...)
		},
		"drain": func(t *rapid.T) {
			n := rapid.IntRange(0, 6).Draw(t, "n")
			want := m.sorted()
			if n < len(want) {
				want = want[:n]
			}
			got, err := q.Drain(n)
			if err != nil {
				t.Fatalf("Drain: %v", err)
			}
			if !i5Equal(i5Ids(got), i5ModelIds(want)) {
				t.Fatalf("Drain(%d) served %v, I5 order requires %v", n, i5Ids(got), i5ModelIds(want))
			}
			for _, e := range want {
				removed = append(removed, e)
				delete(m.entries, e.id.String())
			}
		},
	})
}

func TestI5_FIFOFairness_NoTiebreak(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) { i5Run(t, false) })
}

func TestI5_FIFOFairness_ShortfallTiebreakWithinSlot(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) { i5Run(t, true) })
}

// With the flag off, shortfall must never influence order (default off).
func TestI5_FIFOFairness_ShortfallIgnoredWhenFlagOff(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		asset := i5Asset(t)
		q, err := liquidation.NewQueue(asset, liquidation.DefaultQueueConfig())
		if err != nil {
			t.Fatalf("NewQueue: %v", err)
		}
		n := rapid.IntRange(2, 12).Draw(t, "n")
		type k struct {
			el  time.Time
			seq uint64
			id  string
		}
		var keys []k
		for i := 1; i <= n; i++ {
			el := t0.Add(time.Duration(rapid.IntRange(0, 5).Draw(t, "el")) * time.Second)
			sf := int64(rapid.IntRange(0, 1000).Draw(t, "sf")) * 1_000_000
			sfm, _ := shared.NewMoney(bigInt(sf))
			sq, _ := shared.NewSequence(uint64(i))
			id, _ := shared.NewRequestID(fmt.Sprintf("r-%03d", i))
			e, err := liquidation.NewQueueEntry(id, asset, el, sq, sfm, i5Qty(t))
			if err != nil {
				t.Fatalf("entry: %v", err)
			}
			if err := q.Enqueue(e); err != nil {
				t.Fatalf("enqueue: %v", err)
			}
			keys = append(keys, k{el, uint64(i), id.String()})
			// invariant after each step
			sorted := append([]k(nil), keys...)
			sort.Slice(sorted, func(a, b int) bool {
				if !sorted[a].el.Equal(sorted[b].el) {
					return sorted[a].el.Before(sorted[b].el)
				}
				return sorted[a].seq < sorted[b].seq
			})
			got := i5Ids(q.Snapshot())
			for j := range sorted {
				if got[j] != sorted[j].id {
					t.Fatalf("flag off: order %v, want (eligibility, sequence) order", got)
				}
			}
		}
	})
}

func bigInt(v int64) *big.Int { return big.NewInt(v) }

func i5Asset(t *rapid.T) shared.AssetID {
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc0000000000000000000000000000000000001")
	if err != nil {
		t.Fatalf("asset: %v", err)
	}
	return a
}

func i5Qty(t *rapid.T) shared.Quantity {
	q, err := shared.ParseQuantity("1")
	if err != nil {
		t.Fatalf("quantity: %v", err)
	}
	return q
}
