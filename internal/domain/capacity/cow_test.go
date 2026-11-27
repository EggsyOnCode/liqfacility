package capacity

import (
	"fmt"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
)

// snapshot is a text of everything a Book exposes.
func snapshot(b *Book, requests ...string) string {
	s := fmt.Sprintf("%v|live=%d|curve=%v", b.Commitments(), b.LiveCount(), b.Curve(winStart.Add(time.Hour)))
	for _, r := range requests {
		s += fmt.Sprintf("|%s=%v", r, b.ReservationsFor(rid(r)))
	}
	return s
}

// TestD15_CopyOnWriteCloneBehavesLikeAnIndependentBook (NFR-09) runs a long
// scenario twice: on one book, and on a chain in which every step first clones
// the book and applies the step to the clone. Events and views must agree, and
// every book left behind must be exactly what it was when it was cloned.
func TestD15_CopyOnWriteCloneBehavesLikeAnIndependentBook(t *testing.T) {
	reqs := []string{"r1", "r2", "r3"}
	slice := func(b *Book, req string) events.ReservationSlice {
		v := b.ReservationsFor(rid(req))
		return events.ReservationSlice{ReservationID: v[0].ID}
	}
	at := func(m int) time.Time { return winStart.Add(time.Duration(m) * time.Minute) }
	steps := []func(b *Book) ([]events.Event, error){
		func(b *Book) ([]events.Event, error) { return b.Post(spec(t, "c1", "alice", "100", 300), t0) },
		func(b *Book) ([]events.Event, error) { return b.Post(spec(t, "c2", "bob", "50", 100), t0) },
		func(b *Book) ([]events.Event, error) { return b.Post(spec(t, "c3", "carol", "10", 100), t0) },
		func(b *Book) ([]events.Event, error) { return b.Cancel(cid("c3"), t0.Add(time.Minute)) },
		func(b *Book) ([]events.Event, error) { return b.Activate(winStart, price(t, "100")) },
		func(b *Book) ([]events.Event, error) { return b.Reserve(rid("r1"), qty(t, "70"), at(1)) },
		func(b *Book) ([]events.Event, error) { return b.Reserve(rid("r2"), qty(t, "60"), at(2)) },
		func(b *Book) ([]events.Event, error) { return b.Pin(slice(b, "r1").ReservationID, qty(t, "40"), at(3)) },
		func(b *Book) ([]events.Event, error) {
			return b.Release(slice(b, "r2").ReservationID, events.ReleaseReasonCancelled, at(4))
		},
		func(b *Book) ([]events.Event, error) {
			return b.Consume(slice(b, "r1").ReservationID, qty(t, "40"), at(5))
		},
		func(b *Book) ([]events.Event, error) { return b.Reserve(rid("r3"), qty(t, "5"), at(6)) },
		func(b *Book) ([]events.Event, error) { return b.Tick(at(30)) },
		func(b *Book) ([]events.Event, error) { return b.Post(spec(t, "c4", "dave", "5", 200), at(31)) },
		func(b *Book) ([]events.Event, error) { return b.Tick(winEnd) },
	}
	plain, chain := newBook(t), newBook(t)
	type frozen struct {
		b    *Book
		want string
	}
	var left []frozen
	for i, step := range steps {
		want, werr := step(plain)
		before := chain
		clone := chain.Clone()
		got, gerr := step(clone)
		if (werr == nil) != (gerr == nil) || fmt.Sprint(sigs(want)) != fmt.Sprint(sigs(got)) {
			t.Fatalf("step %d: plain %v %v, clone %v %v", i, sigs(want), werr, sigs(got), gerr)
		}
		if a, b := snapshot(plain, reqs...), snapshot(clone, reqs...); a != b {
			t.Fatalf("step %d: views differ\nplain %s\nclone %s", i, a, b)
		}
		left = append(left, frozen{before, snapshot(before, reqs...)})
		if gerr == nil {
			chain = clone
		}
	}
	// the books left behind never saw the steps applied to their clones
	// (their own snapshot is taken again after all steps: it must not have moved)
	for i, f := range left {
		if got := snapshot(f.b, reqs...); got != f.want {
			t.Fatalf("book %d changed after it was cloned:\nwas %s\nnow %s", i, f.want, got)
		}
	}
}
