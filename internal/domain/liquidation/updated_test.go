package liquidation_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
)

// TestFR_LIQ_01_UpdatedAtIsTheInstantOfTheLastStateChange: the read model of the
// request reports when it last changed state (RequestView.UpdatedAt).
func TestFR_LIQ_01_UpdatedAtIsTheInstantOfTheLastStateChange(t *testing.T) {
	r, _ := newReq(t, "req-1", 1, "10")
	if !r.UpdatedAt().Equal(t0) {
		t.Fatalf("a new request changed at %v, want %v", r.UpdatedAt(), t0)
	}
	t1 := t0.Add(time.Minute)
	if _, err := r.Queue(events.QueueReasonNoCapacity, closed, t1); err != nil {
		t.Fatal(err)
	}
	if !r.UpdatedAt().Equal(t1) {
		t.Fatalf("Queue at %v left UpdatedAt %v", t1, r.UpdatedAt())
	}
	// a reservation that raises no event is a state change too
	q, _ := queuedReq(t, "req-2", 2, "10")
	t2 := t0.Add(2 * time.Minute)
	if _, _, err := q.Reserve([]events.ReservationSlice{slice(t, "res-2", "c1", "10", 500)}, closed, t2); err != nil {
		t.Fatal(err)
	}
	if !q.UpdatedAt().Equal(t2) {
		t.Fatalf("Reserve at %v left UpdatedAt %v", t2, q.UpdatedAt())
	}
	// the queued child of a split carries the instant of the split
	p, _ := newReq(t, "req-3", 3, "10")
	t3 := t0.Add(3 * time.Minute)
	child, _, err := p.Reserve([]events.ReservationSlice{slice(t, "res-3", "c1", "4", 500)}, closed, t3)
	if err != nil || child == nil {
		t.Fatalf("Reserve: %v %v", child, err)
	}
	if !child.UpdatedAt().Equal(t3) {
		t.Fatalf("child UpdatedAt %v, want %v", child.UpdatedAt(), t3)
	}
	// ReturnToVenue moves a queued request out
	t4 := t0.Add(4 * time.Minute)
	if _, err := child.ReturnToVenue(t4); err != nil {
		t.Fatal(err)
	}
	if !child.UpdatedAt().Equal(t4) {
		t.Fatalf("ReturnToVenue left UpdatedAt %v", child.UpdatedAt())
	}
}
