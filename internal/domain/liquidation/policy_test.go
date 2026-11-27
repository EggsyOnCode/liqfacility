package liquidation_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD65_QueueMarkRefreshedWhileAnyRequestOfPositionIsLive(t *testing.T) {
	defer guard(t)
	live := []shared.RequestState{shared.RequestStatePending, shared.RequestStateReserved, shared.RequestStateQueued,
		shared.RequestStateInAuction, shared.RequestStateSettling}
	for _, s := range live {
		if got := liquidation.QueueMarkAction([]shared.RequestState{s}); got != liquidation.MarkActionRefresh {
			t.Fatalf("%s alone: %s, want refresh", s, got)
		}
	}
}

func TestD65_FilledParentWithQueuedChildKeepsTheMark(t *testing.T) {
	defer guard(t)
	got := liquidation.QueueMarkAction([]shared.RequestState{shared.RequestStateFilled, shared.RequestStateQueued})
	if got != liquidation.MarkActionRefresh {
		t.Fatalf("got %s", got)
	}
	got = liquidation.QueueMarkAction([]shared.RequestState{shared.RequestStateAuctioned, shared.RequestStateCured, shared.RequestStateSettling})
	if got != liquidation.MarkActionRefresh {
		t.Fatalf("got %s", got)
	}
}

func TestD65_MarkClearedOnlyWhenNoRequestIsLeft(t *testing.T) {
	defer guard(t)
	finals := []shared.RequestState{shared.RequestStateFilled, shared.RequestStateAuctioned, shared.RequestStateReturnedToVenue,
		shared.RequestStateCured, shared.RequestStateCancelled}
	if got := liquidation.QueueMarkAction(finals); got != liquidation.MarkActionClear {
		t.Fatalf("all final: %s", got)
	}
	if got := liquidation.QueueMarkAction(nil); got != liquidation.MarkActionClear {
		t.Fatalf("no requests: %s", got)
	}
	if got := liquidation.QueueMarkAction([]shared.RequestState{shared.RequestStateCured}); got != liquidation.MarkActionClear {
		t.Fatalf("cured only: %s", got)
	}
}

func TestD65_MarkActionIsAStringEnum(t *testing.T) {
	defer guard(t)
	if liquidation.MarkActionRefresh == liquidation.MarkActionClear || liquidation.MarkActionRefresh == "" || liquidation.MarkActionClear == "" {
		t.Fatal("distinct non-empty enum values")
	}
}

func TestD65_MarkActionMatchesFinalityOfEveryState(t *testing.T) {
	defer guard(t)
	for _, s := range []shared.RequestState{shared.RequestStatePending, shared.RequestStateReserved, shared.RequestStateQueued,
		shared.RequestStateInAuction, shared.RequestStateSettling, shared.RequestStateFilled, shared.RequestStateAuctioned,
		shared.RequestStateReturnedToVenue, shared.RequestStateCured, shared.RequestStateCancelled} {
		want := liquidation.MarkActionRefresh
		if s.IsFinal() {
			want = liquidation.MarkActionClear
		}
		if got := liquidation.QueueMarkAction([]shared.RequestState{s}); got != want {
			t.Fatalf("%s: %s want %s", s, got, want)
		}
	}
}
