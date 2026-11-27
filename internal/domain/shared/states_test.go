package shared

import (
	"errors"
	"testing"
)

func TestD14_RequestStatesAreTenAndFiveAreFinal(t *testing.T) {
	all := []RequestState{
		RequestStatePending, RequestStateReserved, RequestStateQueued, RequestStateInAuction,
		RequestStateSettling, RequestStateFilled, RequestStateAuctioned,
		RequestStateReturnedToVenue, RequestStateCured, RequestStateCancelled,
	}
	final := 0
	for _, s := range all {
		if !s.IsValid() {
			t.Errorf("%q invalid", s)
		}
		got, err := ParseRequestState(s.String())
		if err != nil || got != s {
			t.Errorf("parse %q: %v %v", s, got, err)
		}
		if s.IsFinal() {
			final++
		}
	}
	if len(all) != 10 || final != 5 {
		t.Fatalf("states=%d final=%d, want 10 and 5", len(all), final)
	}
	if RequestState("").IsValid() || RequestState("").IsFinal() || RequestStateSettling.IsFinal() {
		t.Error("empty must be invalid and Settling must not be final")
	}
	if _, err := ParseRequestState("bogus"); !errors.Is(err, ErrInvalidValue) {
		t.Errorf("bogus parsed: %v", err)
	}
}

func TestD14_CancelReasonsAndAuctionStates(t *testing.T) {
	if !CancelReasonVenueCancelled.IsValid() || !CancelReasonLiquidatedElsewhere.IsValid() || CancelReason("").IsValid() {
		t.Error("cancel reason validity wrong")
	}
	if CancelReasonVenueCancelled.String() != "venue_cancelled" {
		t.Error("cancel reason string")
	}
	for _, s := range []AuctionState{AuctionStateScheduled, AuctionStateCollecting, AuctionStateCleared} {
		if !s.IsValid() || s.String() == "" {
			t.Errorf("auction state %q", s)
		}
	}
	if AuctionState("x").IsValid() {
		t.Error("unknown auction state valid")
	}
}
