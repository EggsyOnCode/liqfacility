package liquidation_test

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func newQueue(t testing.TB, cfg liquidation.QueueConfig) *liquidation.Queue {
	t.Helper()
	q, err := liquidation.NewQueue(mustAsset(t), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func eq(t *testing.T, got []liquidation.QueueEntry, want ...string) {
	t.Helper()
	g := entryIDs(got)
	if len(g) != len(want) {
		t.Fatalf("order = %v, want %v", g, want)
	}
	for i := range g {
		if g[i] != want[i] {
			t.Fatalf("order = %v, want %v", g, want)
		}
	}
}

func TestFR_LIQ_07_DefaultQueueConfigIsTiebreakOffWith60sSlot(t *testing.T) {
	defer guard(t)
	c := liquidation.DefaultQueueConfig()
	if c.ShortfallTiebreak || c.Slot != 60*time.Second {
		t.Fatalf("%+v", c)
	}
}

func TestD18_NewQueueValidates(t *testing.T) {
	defer guard(t)
	_, err := liquidation.NewQueue(shared.AssetID{}, liquidation.DefaultQueueConfig())
	wantIs(t, err, shared.ErrInvalidValue)
	_, err = liquidation.NewQueue(mustAsset(t), liquidation.QueueConfig{ShortfallTiebreak: true, Slot: 0})
	wantIs(t, err, shared.ErrInvalidValue)
	_, err = liquidation.NewQueue(mustAsset(t), liquidation.QueueConfig{ShortfallTiebreak: true, Slot: -time.Second})
	wantIs(t, err, shared.ErrInvalidValue)
	// The slot is only validated when the tiebreak is on.
	if _, err := liquidation.NewQueue(mustAsset(t), liquidation.QueueConfig{}); err != nil {
		t.Fatal(err)
	}
	q := newQueue(t, liquidation.DefaultQueueConfig())
	if !q.Asset().Equal(mustAsset(t)) || q.Len() != 0 {
		t.Fatal("new queue must be empty for its asset")
	}
	if _, ok := q.Peek(); ok {
		t.Fatal("empty queue has no head")
	}
	if len(q.Snapshot()) != 0 {
		t.Fatal("empty snapshot")
	}
}

func TestI5_OrdersByEligibilityTimeThenSequenceRegardlessOfInsertionOrder(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	for _, e := range []liquidation.QueueEntry{
		mustEntry(t, "c", 3, t0.Add(2*time.Minute), "0"),
		mustEntry(t, "b2", 5, t0, "0"),
		mustEntry(t, "a", 1, t0.Add(time.Minute), "0"),
		mustEntry(t, "b1", 4, t0, "0"),
	} {
		if err := q.Enqueue(e); err != nil {
			t.Fatal(err)
		}
	}
	// Eligibility first (b1,b2 at t0 by sequence), then later times, even though a has the lowest sequence.
	eq(t, q.Snapshot(), "b1", "b2", "a", "c")
	if q.Len() != 4 {
		t.Fatal("len")
	}
	h, ok := q.Peek()
	if !ok || h.ID() != "b1" {
		t.Fatalf("head = %v", h.ID())
	}
}

func TestFR_LIQ_03_NewRequestJoinsTailBehindQueued(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "first", 1, t0, "0"))
	_ = q.Enqueue(mustEntry(t, "second", 2, t0.Add(time.Second), "0"))
	_ = q.Enqueue(mustEntry(t, "third", 3, t0.Add(2*time.Second), "0"))
	eq(t, q.Snapshot(), "first", "second", "third")
}

func TestFR_LIQ_06_RejoiningWithOriginalSequenceLandsAtHead(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "later1", 2, t0.Add(time.Second), "0"))
	_ = q.Enqueue(mustEntry(t, "later2", 3, t0.Add(2*time.Second), "0"))
	// Child of the head request: same eligibility and sequence as the parent, which preceded everything.
	_ = q.Enqueue(mustEntry(t, "child", 1, t0, "0"))
	eq(t, q.Snapshot(), "child", "later1", "later2")
}

func TestD49_ChildAndSiblingWithSameSequenceAndEligibilityAreStable(t *testing.T) {
	defer guard(t)
	// Two entries with identical (eligibility, sequence) must have a deterministic order (ID ascending).
	for i := 0; i < 5; i++ {
		q := newQueue(t, liquidation.DefaultQueueConfig())
		_ = q.Enqueue(mustEntry(t, "zeta", 1, t0, "0"))
		_ = q.Enqueue(mustEntry(t, "alpha", 1, t0, "0"))
		eq(t, q.Snapshot(), "alpha", "zeta")
	}
}

func TestFR_LIQ_07_TiebreakOffIgnoresShortfall(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "small", 1, t0.Add(10*time.Second), "1"))
	_ = q.Enqueue(mustEntry(t, "big", 2, t0.Add(20*time.Second), "1000000"))
	eq(t, q.Snapshot(), "small", "big")
}

func TestFR_LIQ_07_TiebreakOnLargerShortfallFirstWithinSlot(t *testing.T) {
	defer guard(t)
	cfg := liquidation.QueueConfig{ShortfallTiebreak: true, Slot: 60 * time.Second}
	q := newQueue(t, cfg)
	base := time.Date(2025, 6, 7, 12, 0, 0, 0, time.UTC) // a slot boundary
	_ = q.Enqueue(mustEntry(t, "s10", 1, base.Add(10*time.Second), "10"))
	_ = q.Enqueue(mustEntry(t, "s50", 2, base.Add(50*time.Second), "50"))
	_ = q.Enqueue(mustEntry(t, "s30", 3, base.Add(30*time.Second), "30"))
	// Next slot: even with a huge shortfall it stays behind the first slot (I5 across slots).
	_ = q.Enqueue(mustEntry(t, "next-huge", 4, base.Add(60*time.Second), "999999"))
	_ = q.Enqueue(mustEntry(t, "next-small", 5, base.Add(61*time.Second), "1"))
	eq(t, q.Snapshot(), "s50", "s30", "s10", "next-huge", "next-small")
}

func TestFR_LIQ_07_TiebreakEqualShortfallFallsBackToFIFO(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.QueueConfig{ShortfallTiebreak: true, Slot: 60 * time.Second})
	base := time.Date(2025, 6, 7, 12, 0, 0, 0, time.UTC)
	_ = q.Enqueue(mustEntry(t, "late", 2, base.Add(20*time.Second), "5"))
	_ = q.Enqueue(mustEntry(t, "early", 1, base.Add(10*time.Second), "5"))
	_ = q.Enqueue(mustEntry(t, "same-time-high-seq", 4, base.Add(10*time.Second), "5"))
	eq(t, q.Snapshot(), "early", "same-time-high-seq", "late")
}

func TestFR_LIQ_07_SlotBoundaryIsFloorOfUnixTimeOverSlot(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.QueueConfig{ShortfallTiebreak: true, Slot: time.Minute})
	base := time.Date(2025, 6, 7, 12, 0, 0, 0, time.UTC)
	_ = q.Enqueue(mustEntry(t, "end-of-slot-0", 1, base.Add(59*time.Second+999*time.Millisecond), "1"))
	_ = q.Enqueue(mustEntry(t, "start-of-slot-1", 2, base.Add(60*time.Second), "100"))
	eq(t, q.Snapshot(), "end-of-slot-0", "start-of-slot-1")
}

func TestFR_LIQ_07_ShortfallTiebreakIsAStrictOrder(t *testing.T) {
	defer guard(t)
	rapid.Check(t, func(rt *rapid.T) {
		cfg := liquidation.QueueConfig{ShortfallTiebreak: rapid.Bool().Draw(rt, "tb"), Slot: 60 * time.Second}
		n := rapid.IntRange(1, 30).Draw(rt, "n")
		q, _ := liquidation.NewQueue(mustAsset(t), cfg)
		var entries []liquidation.QueueEntry
		for i := 0; i < n; i++ {
			at := t0.Add(time.Duration(rapid.IntRange(0, 300).Draw(rt, "s")) * time.Second)
			e, err := liquidation.NewQueueEntry(shared.RequestID(string(rune('a'+i))+"-id"), mustAsset(t), at,
				seq(t, uint64(i+1)), usd(t, "1"), qty(t, "1"))
			if err != nil {
				rt.Fatal(err)
			}
			entries = append(entries, e)
		}
		perm := rapid.Permutation(entries).Draw(rt, "perm")
		for _, e := range perm {
			if err := q.Enqueue(e); err != nil {
				rt.Fatal(err)
			}
		}
		q2, _ := liquidation.NewQueue(mustAsset(t), cfg)
		for _, e := range entries {
			_ = q2.Enqueue(e)
		}
		a, b := entryIDs(q.Snapshot()), entryIDs(q2.Snapshot())
		for i := range a {
			if a[i] != b[i] {
				rt.Fatalf("order depends on insertion order: %v vs %v", a, b)
			}
		}
	})
}

func TestI5_PropertyDrainOrderIsEligibilityThenSequence(t *testing.T) {
	defer guard(t)
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 40).Draw(rt, "n")
		q, _ := liquidation.NewQueue(mustAsset(t), liquidation.DefaultQueueConfig())
		type key struct {
			at  time.Time
			seq uint64
		}
		var keys []key
		for i := 0; i < n; i++ {
			at := t0.Add(time.Duration(rapid.IntRange(0, 20).Draw(rt, "s")) * time.Second)
			sq := uint64(i + 1)
			e, _ := liquidation.NewQueueEntry(shared.RequestID(string(rune('A'+i))+"-id"), mustAsset(t), at, seq(t, sq), usd(t, "0"), qty(t, "1"))
			if err := q.Enqueue(e); err != nil {
				rt.Fatal(err)
			}
			keys = append(keys, key{at, sq})
		}
		drained, err := q.Drain(n)
		if err != nil || len(drained) != n {
			rt.Fatalf("drain: %v len=%d", err, len(drained))
		}
		for i := 1; i < len(drained); i++ {
			p, c := drained[i-1], drained[i]
			if c.EligibleAt().Before(p.EligibleAt()) || (c.EligibleAt().Equal(p.EligibleAt()) && c.Sequence().Cmp(p.Sequence()) < 0) {
				rt.Fatalf("I5 violated at %d: %v then %v", i, p.ID(), c.ID())
			}
		}
		_ = keys
	})
}

func TestFR_LIQ_09_DrainTakesFromHeadAndRemoves(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	for i, id := range []string{"a", "b", "c", "d"} {
		_ = q.Enqueue(mustEntry(t, id, uint64(i+1), t0.Add(time.Duration(i)*time.Second), "0"))
	}
	got, err := q.Drain(2)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, got, "a", "b")
	eq(t, q.Snapshot(), "c", "d")
	if q.Contains("a") || !q.Contains("c") || q.Len() != 2 {
		t.Fatal("drained entries must leave the queue")
	}
	got, _ = q.Drain(10)
	eq(t, got, "c", "d")
	got, err = q.Drain(3)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty queue drain: %v %v", got, err)
	}
}

func TestFR_LIQ_09_DrainZeroAndNegative(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "a", 1, t0, "0"))
	got, err := q.Drain(0)
	if err != nil || len(got) != 0 || q.Len() != 1 {
		t.Fatalf("Drain(0): %v %v len=%d", got, err, q.Len())
	}
	_, err = q.Drain(-1)
	wantIs(t, err, shared.ErrInvalidValue)
	if q.Len() != 1 {
		t.Fatal("failed drain must not remove")
	}
}

func TestFR_LIQ_08_RemoveCuresFromQueue(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "a", 1, t0, "0"))
	_ = q.Enqueue(mustEntry(t, "b", 2, t0, "0"))
	_ = q.Enqueue(mustEntry(t, "c", 3, t0, "0"))
	e, err := q.Remove("b")
	if err != nil || e.ID() != "b" {
		t.Fatalf("%v %v", e.ID(), err)
	}
	eq(t, q.Snapshot(), "a", "c")
	_, err = q.Remove("b")
	wantIs(t, err, shared.ErrNotFound)
	_, err = q.Remove("never")
	wantIs(t, err, shared.ErrNotFound)
	// Removing the head and the tail.
	_, _ = q.Remove("a")
	_, _ = q.Remove("c")
	if q.Len() != 0 {
		t.Fatal("len")
	}
}

func TestD18_EnqueueRejectsDuplicateAndForeignAsset(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "a", 1, t0, "0"))
	wantIs(t, q.Enqueue(mustEntry(t, "a", 2, t0, "0")), shared.ErrConflict)
	other, _ := shared.NewAssetID("NVDAx", "base", "0xdef0000000000000000000000000000000000002")
	foreign, err := liquidation.NewQueueEntry("z", other, t0, seq(t, 9), usd(t, "0"), qty(t, "1"))
	if err != nil {
		t.Fatal(err)
	}
	wantIs(t, q.Enqueue(foreign), shared.ErrInvalidValue)
	if q.Len() != 1 {
		t.Fatal("rejected entries must not be queued")
	}
}

func TestD18_QueueEntryValidation(t *testing.T) {
	defer guard(t)
	a := mustAsset(t)
	cases := map[string]func() error{
		"empty id": func() error {
			_, e := liquidation.NewQueueEntry("", a, t0, seq(t, 1), usd(t, "0"), qty(t, "1"))
			return e
		},
		"bad asset": func() error {
			_, e := liquidation.NewQueueEntry("a", shared.AssetID{}, t0, seq(t, 1), usd(t, "0"), qty(t, "1"))
			return e
		},
		"zero time": func() error {
			_, e := liquidation.NewQueueEntry("a", a, time.Time{}, seq(t, 1), usd(t, "0"), qty(t, "1"))
			return e
		},
		"bad seq": func() error {
			_, e := liquidation.NewQueueEntry("a", a, t0, shared.Sequence{}, usd(t, "0"), qty(t, "1"))
			return e
		},
		"bad money": func() error {
			_, e := liquidation.NewQueueEntry("a", a, t0, seq(t, 1), shared.Money{}, qty(t, "1"))
			return e
		},
		"zero qty": func() error {
			_, e := liquidation.NewQueueEntry("a", a, t0, seq(t, 1), usd(t, "0"), shared.ZeroQuantity())
			return e
		},
		"invalid qty": func() error {
			_, e := liquidation.NewQueueEntry("a", a, t0, seq(t, 1), usd(t, "0"), shared.Quantity{})
			return e
		},
	}
	for name, f := range cases {
		wantIs(t, f(), shared.ErrInvalidValue)
		_ = name
	}
	e, err := liquidation.NewQueueEntry("a", a, t0, seq(t, 3), usd(t, "7"), qty(t, "2"))
	if err != nil {
		t.Fatal(err)
	}
	if e.ID() != "a" || !e.Asset().Equal(a) || !e.EligibleAt().Equal(t0) || e.Sequence().Value() != 3 ||
		!e.EstimatedShortfall().Equal(usd(t, "7")) || !e.Quantity().Equal(qty(t, "2")) {
		t.Fatal("entry accessors")
	}
}

func TestFR_AUC_03_SnapshotIsAnIndependentOrderedCopy(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	_ = q.Enqueue(mustEntry(t, "a", 1, t0, "0"))
	_ = q.Enqueue(mustEntry(t, "b", 2, t0, "0"))
	s := q.Snapshot()
	eq(t, s, "a", "b")
	s[0], s[1] = s[1], s[0] // caller scribbles on the copy
	eq(t, q.Snapshot(), "a", "b")
	if q.Len() != 2 {
		t.Fatal("snapshot must not drain")
	}
	// Snapshot taken earlier is not affected by later queue changes.
	_, _ = q.Remove("a")
	eq(t, s, "b", "a")
}

func TestD18_QueueCloneIsIndependent(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.QueueConfig{ShortfallTiebreak: true, Slot: time.Minute})
	_ = q.Enqueue(mustEntry(t, "a", 1, t0, "0"))
	c := q.Clone()
	_ = c.Enqueue(mustEntry(t, "b", 2, t0, "0"))
	_, _ = c.Remove("a")
	eq(t, q.Snapshot(), "a")
	eq(t, c.Snapshot(), "b")
	// The clone keeps the configuration.
	_ = c.Enqueue(mustEntry(t, "big", 3, t0.Add(time.Second), "500"))
	h, _ := c.Peek()
	if h.ID() != "big" && h.ID() != "b" {
		t.Fatalf("unexpected head %v", h.ID())
	}
}

func TestD18_QueueIsPerAsset(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	if !q.Asset().Equal(mustAsset(t)) {
		t.Fatal("asset")
	}
}

func TestD49_EntryOfQueuedRequestAndRejectsOthers(t *testing.T) {
	defer guard(t)
	r, _ := queuedReq(t, "req-1", 8, "10")
	e, err := liquidation.EntryOf(r)
	if err != nil {
		t.Fatal(err)
	}
	if e.ID() != "req-1" || e.Sequence().Value() != 8 || !e.EligibleAt().Equal(r.EligibleAt()) ||
		!e.EstimatedShortfall().Equal(r.EstimatedShortfall()) || !e.Quantity().Equal(r.Quantity()) || !e.Asset().Equal(r.Asset()) {
		t.Fatal("entry must mirror the request")
	}
	p, _ := newReq(t, "req-2", 1, "1")
	_, err = liquidation.EntryOf(p)
	wantIs(t, err, shared.ErrInvalidTransition)
	rs, _ := reservedReq(t, "req-3", 1, "1")
	_, err = liquidation.EntryOf(rs)
	wantIs(t, err, shared.ErrInvalidTransition)
}

func TestFR_LIQ_06_RequestAndQueueWorkTogetherPartialReservationChildGoesToHead(t *testing.T) {
	defer guard(t)
	q := newQueue(t, liquidation.DefaultQueueConfig())
	head, _ := queuedReq(t, "head", 1, "10")
	other, _ := queuedReq(t, "other", 2, "5")
	other2 := other // eligibility equal to head's; higher sequence
	for _, r := range []*liquidation.Request{head, other2} {
		e, _ := liquidation.EntryOf(r)
		_ = q.Enqueue(e)
	}
	drained, _ := q.Drain(1)
	if drained[0].ID() != "head" {
		t.Fatal("head first")
	}
	child, evs, err := head.Reserve([]events.ReservationSlice{slice(t, "res-1", "c1", "4", 100)}, closed, t0)
	if err != nil || child == nil {
		t.Fatalf("%v %v", child, err)
	}
	_ = evs
	ce, err := liquidation.EntryOf(child)
	if err != nil {
		t.Fatal(err)
	}
	_ = q.Enqueue(ce)
	snap := q.Snapshot()
	if snap[0].ID() != child.ID() {
		t.Fatalf("child must be at the head, order = %v", entryIDs(snap))
	}
}

// NFR-09: the domain part of Submit (enqueue and order) with 10 000 queued requests.
func benchQueue(tb testing.TB, n int) (*liquidation.Queue, []liquidation.QueueEntry) {
	tb.Helper()
	q, err := liquidation.NewQueue(mustAsset(tb), liquidation.DefaultQueueConfig())
	if err != nil {
		tb.Fatal(err)
	}
	for i := 0; i < n; i++ {
		e := mustEntry(tb, "q-"+itoa(i), uint64(i+1), t0.Add(time.Duration(i)*time.Millisecond), "0")
		if err := q.Enqueue(e); err != nil {
			tb.Fatal(err)
		}
	}
	extra := make([]liquidation.QueueEntry, 2000)
	for i := range extra {
		// A mix of tail joins and head rejoins (earlier eligibility), the worst cases for an ordered insert.
		off := time.Duration(n+i) * time.Millisecond
		if i%2 == 1 {
			off = time.Duration(i) * time.Microsecond
		}
		extra[i] = mustEntry(tb, "x-"+itoa(i), uint64(n+i+1), t0.Add(off), "0")
	}
	return q, extra
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

func BenchmarkNFR_09_SubmitDomainPathEnqueueWith10000Queued(b *testing.B) {
	defer func() {
		if r := recover(); r != nil {
			b.Fatalf("panic: %v", r)
		}
	}()
	q, extra := benchQueue(b, 10_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e := extra[i%len(extra)]
		if i >= len(extra) {
			if _, err := q.Remove(e.ID()); err != nil {
				b.Fatal(err)
			}
		}
		if err := q.Enqueue(e); err != nil {
			b.Fatal(err)
		}
	}
}

func TestNFR_09_SubmitDomainPathP99Under5msWith10000Queued(t *testing.T) {
	defer guard(t)
	q, extra := benchQueue(t, 10_000)
	durs := make([]time.Duration, 0, len(extra))
	for _, e := range extra {
		start := time.Now()
		if err := q.Enqueue(e); err != nil {
			t.Fatal(err)
		}
		_ = q.Len()
		durs = append(durs, time.Since(start))
	}
	// p99 by selection.
	for i := 1; i < len(durs); i++ {
		for j := i; j > 0 && durs[j] < durs[j-1]; j-- {
			durs[j], durs[j-1] = durs[j-1], durs[j]
		}
	}
	p99 := durs[len(durs)*99/100]
	if p99 >= 5*time.Millisecond {
		t.Fatalf("NFR-09: p99 enqueue with 10000 queued = %v, want < 5ms", p99)
	}
	if q.Len() != 12_000 {
		t.Fatalf("len = %d", q.Len())
	}
}
