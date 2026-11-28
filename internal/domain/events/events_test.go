package events

import (
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func testMeta(t *testing.T) Meta {
	t.Helper()
	m, err := NewMeta("ev-1", "agg-1", time.Date(2026, 11, 28, 12, 0, 0, 0, time.FixedZone("x", 3600)))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestNFR_06_MetaCarriesEventAggregateAndUTCTime(t *testing.T) {
	m := testMeta(t)
	if m.EventID() != "ev-1" || m.AggregateID() != "agg-1" || !m.IsValid() {
		t.Fatalf("meta %+v", m)
	}
	if m.OccurredAt().Location() != time.UTC || m.OccurredAt().Hour() != 11 {
		t.Errorf("not normalised to UTC: %v", m.OccurredAt())
	}
	if (Meta{}).IsValid() {
		t.Error("zero meta valid")
	}
	for _, c := range []struct {
		e, a string
		at   time.Time
	}{{"", "a", time.Unix(1, 0)}, {"e", "", time.Unix(1, 0)}, {"e", "a", time.Time{}}} {
		if _, err := NewMeta(c.e, c.a, c.at); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("NewMeta(%q,%q,%v) = %v", c.e, c.a, c.at, err)
		}
	}
}

// TestNFR_06_EveryEventImplementsDomainEventWithUniqueName builds one of each
// event, checks it satisfies DomainEvent, and checks the name registry is
// complete and unique (so serialisers and handlers can rely on it).
func TestNFR_06_EveryEventImplementsDomainEventWithUniqueName(t *testing.T) {
	m := testMeta(t)
	all := []DomainEvent{
		MarketPhaseChanged{Meta: m}, ProviderRegistered{Meta: m}, EscrowDeposited{Meta: m},
		EscrowWithdrawn{Meta: m}, EscrowLocked{Meta: m}, EscrowUnlocked{Meta: m},
		FeeAccrued{Meta: m}, FeeFinalized{Meta: m}, CommitmentPosted{Meta: m},
		CommitmentActivated{Meta: m}, CommitmentCancelled{Meta: m}, CommitmentExpired{Meta: m},
		CommitmentExhausted{Meta: m},
		CapacityReserved{Meta: m}, CapacityExhausted{Meta: m}, ReservationReleased{Meta: m},
		ReservationConsumed{Meta: m}, LiquidationRequested{Meta: m}, LiquidationQueued{Meta: m},
		LiquidationEnteredAuction{Meta: m}, LiquidationSettling{Meta: m}, LiquidationFilled{Meta: m},
		LiquidationAuctioned{Meta: m}, LiquidationCured{Meta: m}, LiquidationCancelled{Meta: m},
		LiquidationReturnedToVenue{Meta: m}, LiquidationSplit{Meta: m}, SettlementFailed{Meta: m}, FillRefused{Meta: m},
		AuctionOpened{Meta: m}, BidPlaced{Meta: m}, AuctionCleared{Meta: m}, AuctionOrderWithdrawn{Meta: m},
		CoveragePublished{Meta: m},
	}
	names := AllNames()
	if len(all) != len(names) {
		t.Fatalf("%d events but %d registered names", len(all), len(names))
	}
	seen := map[string]bool{}
	for i, e := range all {
		if e.Name() != names[i] {
			t.Errorf("event %d: Name %q, registry %q", i, e.Name(), names[i])
		}
		if seen[e.Name()] {
			t.Errorf("duplicate name %q", e.Name())
		}
		seen[e.Name()] = true
		if e.EventID() != "ev-1" || e.AggregateID() != "agg-1" || e.OccurredAt().IsZero() {
			t.Errorf("%s: envelope not exposed", e.Name())
		}
	}
	var _ Event = all[0] // alias of DomainEvent (SRS 6.4)
}

func TestNFR_06_PayloadsUseSharedValueObjects(t *testing.T) {
	q, err := shared.NewQuantity(big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}
	ev := CapacityReserved{Meta: testMeta(t), Quantity: q, Slices: []ReservationSlice{{Quantity: q}}}
	if !ev.Quantity.Equal(ev.Slices[0].Quantity) || !ev.Meta.IsValid() {
		t.Error("quantities differ or meta lost")
	}
}

func TestD23_QueueReasonsDistinguishHeadFromTail(t *testing.T) {
	head := []QueueReason{QueueReasonPartialFill, QueueReasonReservationExpired, QueueReasonAuctionUnfilled, QueueReasonSettlementFailed, QueueReasonFillRefused}
	tail := []QueueReason{QueueReasonQueueBusy, QueueReasonNoCapacity}
	for _, r := range head {
		if !r.IsValid() || !r.IsHead() {
			t.Errorf("%q should be a valid head reason", r)
		}
	}
	for _, r := range tail {
		if !r.IsValid() || r.IsHead() {
			t.Errorf("%q should be a valid tail reason", r)
		}
	}
	if QueueReason("").IsValid() || QueueReason("").IsHead() {
		t.Error("empty queue reason valid")
	}
}

func TestNFR_06_EventEnumsValidate(t *testing.T) {
	for _, ok := range []bool{
		ReopeningTriggerNone.IsValid(), ReopeningTriggerRegularOpen.IsValid(),
		ReopeningTriggerWeekendResumption.IsValid(), ReopeningTriggerHaltResumption.IsValid(),
		ReleaseReasonCured.IsValid(), ReleaseReasonCancelled.IsValid(),
		ReleaseReasonTTLExpired.IsValid(), ReleaseReasonSettlementFailed.IsValid(),
		ReleaseReasonFillRefused.IsValid(), ReleaseReasonDebtCapped.IsValid(), ReleaseReasonWindowEnded.IsValid(),
		QueueReasonFillRefused.IsValid(),
		LockPurposeCommitment.IsValid(), LockPurposeBid.IsValid(),
		AuctionOutcomeCleared.IsValid(), AuctionOutcomeNoOrders.IsValid(),
		AuctionOutcomeNoBids.IsValid(), AuctionOutcomeNoCrossing.IsValid(),
		SplitReasonPartialReservation.IsValid(), SplitReasonPartialAuctionFill.IsValid(),
		SplitReasonSettlementFailed.IsValid(), WithdrawReasonCured.IsValid(), WithdrawReasonCancelled.IsValid(),
	} {
		if !ok {
			t.Error("known enum value reported invalid")
		}
	}
	for _, bad := range []bool{
		ReopeningTrigger("x").IsValid(), ReleaseReason("").IsValid(),
		LockPurpose("").IsValid(), AuctionOutcome("").IsValid(),
		SplitReason("").IsValid(), WithdrawReason("").IsValid(),
	} {
		if bad {
			t.Error("unknown enum value reported valid")
		}
	}
}
