package porttest

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Notified is one Notify call as recorded by the venue adapter.
type Notified struct {
	Venue  shared.VenueID
	Change ports.RequestStateChanged
}

// VenueHarness is a VenueGateway together with the adapter-specific hooks the suite needs.
type VenueHarness struct {
	Gateway ports.VenueGateway
	// OpenPosition creates a borrower position at the venue.
	OpenPosition func(t *testing.T, venue shared.VenueID, pos shared.PositionID, a shared.AssetID, collateral shared.Quantity, debt shared.Money, lltv shared.BasisPoints)
	// SetNow moves the clock the adapter reads for mark and phase expiry.
	SetNow func(at time.Time)
	// OraclePhase is the phase the venue's PhaseOracle reads for the asset at the clock's Now (D-25).
	OraclePhase func(a shared.AssetID) shared.MarketPhase
	// Notifications returns every Notify call in order.
	Notifications func() []Notified
}

// VenueFactory builds a fresh venue whose clock reads t0 (the suite's fixed instant, 2026-03-06T12:00:00Z).
type VenueFactory func(t *testing.T) VenueHarness

const (
	posA = shared.PositionID("0x00000000000000000000000000000000000000aa")
	posB = shared.PositionID("0x00000000000000000000000000000000000000bb")
	posC = shared.PositionID("0x00000000000000000000000000000000000000cc")
	vRef = shared.VenueID("venue-ref")
	vMor = shared.VenueID("venue-morpho")
)

// RunVenueGatewaySuite runs the ports.VenueGateway contract (D-22, D-25, D-47, D-65, D-66c, FR-VEN-02, FR-VEN-03,
// FR-VEN-05): phase publication with validUntil expiry, per-(venue, position) queue marks that lapse, position reads
// in a documented order and the ordered notification record.
func RunVenueGatewaySuite(t *testing.T, f VenueFactory) {
	t.Helper()
	a, other := asset(t, "TSLAx"), asset(t, "NVDAx")
	open := func(t *testing.T, h VenueHarness, v shared.VenueID, p shared.PositionID, as shared.AssetID) {
		t.Helper()
		h.OpenPosition(t, v, p, as, qty(t, "100"), money(t, "20000"), bps(t, 8600))
	}
	queued := func(t *testing.T, h VenueHarness, v shared.VenueID, p shared.PositionID) bool {
		t.Helper()
		view, err := h.Gateway.Position(ctx, v, p)
		noErr(t, err)
		return view.Queued
	}
	at := func(d time.Duration) time.Time { return t0.Add(d) }

	sub(t, "PositionOfUnknownPositionIsNotFound", func(t *testing.T) {
		h := f(t)
		_, err := h.Gateway.Position(ctx, vRef, posA)
		wantErr(t, err, shared.ErrNotFound)
		open(t, h, vRef, posA, a)
		_, err = h.Gateway.Position(ctx, vRef, posB)
		wantErr(t, err, shared.ErrNotFound)
		_, err = h.Gateway.Position(ctx, vMor, posA)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "PositionReturnsCollateralDebtThresholdAndNoMark", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		v, err := h.Gateway.Position(ctx, vRef, posA)
		noErr(t, err)
		if v.VenueID != vRef || v.PositionID != posA || v.Asset != a || v.Queued || v.LiquidationThreshold.Value() != 8600 {
			t.Fatalf("view = %+v", v)
		}
		wantQty(t, "Collateral", v.Collateral, "100")
		wantMoney(t, "Debt", v.Debt, "20000")
	})
	sub(t, "PositionsAreAscendingByPositionIDBytewiseAndFilteredByVenueAndAsset", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posC, a)
		open(t, h, vRef, posA, a)
		open(t, h, vRef, posB, a)
		open(t, h, vRef, "0xBB", a) // "0xB" sorts after "0x0" bytewise, so this is not an alphabetical-by-hex order
		open(t, h, vRef, "0x0000000000000000000000000000000000000001", other)
		open(t, h, vMor, "0x0000000000000000000000000000000000000002", a)
		got, err := h.Gateway.Positions(ctx, vRef, a)
		noErr(t, err)
		ids := make([]string, len(got))
		for i, v := range got {
			ids[i] = v.PositionID.String()
			if v.VenueID != vRef || v.Asset != a {
				t.Fatalf("Positions returned %+v", v)
			}
		}
		wantIDs(t, "Positions", ids, "0x00000000000000000000000000000000000000aa", "0x00000000000000000000000000000000000000bb",
			"0x00000000000000000000000000000000000000cc", "0xBB")
	})
	sub(t, "PositionsOfAnEmptyVenueIsEmptyWithoutError", func(t *testing.T) {
		h := f(t)
		got, err := h.Gateway.Positions(ctx, vRef, a)
		noErr(t, err)
		if len(got) != 0 {
			t.Fatalf("Positions = %v", got)
		}
	})

	sub(t, "MarkQueuedBlocksUntilValidUntilThenLapses", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(30*time.Minute)))
		for _, c := range []struct {
			now  time.Duration
			want bool
		}{{0, true}, {29*time.Minute + 59*time.Second, true}, {30 * time.Minute, false}, {time.Hour, false}} {
			h.SetNow(at(c.now))
			if got := queued(t, h, vRef, posA); got != c.want {
				t.Fatalf("at +%v: Queued = %v, want %v", c.now, got, c.want)
			}
		}
	})
	sub(t, "MarkQueuedAgainExtendsTheMark", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(30*time.Minute)))
		h.SetNow(at(20 * time.Minute))
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(50*time.Minute)))
		h.SetNow(at(40 * time.Minute))
		if !queued(t, h, vRef, posA) {
			t.Fatal("the extended mark lapsed at the old validUntil")
		}
		h.SetNow(at(50 * time.Minute))
		if queued(t, h, vRef, posA) {
			t.Fatal("the extended mark outlived its new validUntil")
		}
	})
	sub(t, "MarkAfterLapseMarksAgain", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(10*time.Minute)))
		h.SetNow(at(20 * time.Minute))
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(40*time.Minute)))
		if !queued(t, h, vRef, posA) {
			t.Fatal("a fresh mark after a lapse is not in force")
		}
	})
	sub(t, "ClearQueuedRemovesTheMarkAndIsIdempotent", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		noErr(t, h.Gateway.ClearQueued(ctx, vRef, posA)) // unmarked: not an error
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(time.Hour)))
		noErr(t, h.Gateway.ClearQueued(ctx, vRef, posA))
		if queued(t, h, vRef, posA) {
			t.Fatal("mark survived ClearQueued")
		}
		noErr(t, h.Gateway.ClearQueued(ctx, vRef, posA))
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(time.Hour)))
		if !queued(t, h, vRef, posA) {
			t.Fatal("mark after a clear is not in force")
		}
	})
	sub(t, "MarksArePerVenueAndPosition", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		open(t, h, vRef, posB, a)
		open(t, h, vMor, posA, a)
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, at(time.Hour)))
		if !queued(t, h, vRef, posA) || queued(t, h, vRef, posB) || queued(t, h, vMor, posA) {
			t.Fatalf("marks leaked: refA=%v refB=%v morA=%v", queued(t, h, vRef, posA), queued(t, h, vRef, posB), queued(t, h, vMor, posA))
		}
		noErr(t, h.Gateway.ClearQueued(ctx, vMor, posA)) // clearing another venue's position keeps this one marked
		if !queued(t, h, vRef, posA) {
			t.Fatal("ClearQueued of another venue removed the mark")
		}
	})
	sub(t, "PositionsReflectTheMark", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		open(t, h, vRef, posB, a)
		noErr(t, h.Gateway.MarkQueued(ctx, vRef, posB, at(time.Hour)))
		got, err := h.Gateway.Positions(ctx, vRef, a)
		noErr(t, err)
		if len(got) != 2 || got[0].Queued || !got[1].Queued {
			t.Fatalf("Positions = %+v", got)
		}
	})
	sub(t, "MarkQueuedWithoutValidUntilIsInvalid", func(t *testing.T) {
		h := f(t)
		open(t, h, vRef, posA, a)
		wantErr(t, h.Gateway.MarkQueued(ctx, vRef, posA, time.Time{}), shared.ErrInvalidValue)
		if queued(t, h, vRef, posA) {
			t.Fatal("a rejected mark took effect")
		}
	})

	sub(t, "UnpublishedAssetReadsOpen", func(t *testing.T) {
		h := f(t)
		if got := h.OraclePhase(a); got != shared.MarketPhaseOpen {
			t.Fatalf("phase = %s, want open", got)
		}
	})
	sub(t, "PublishedPhaseHoldsUntilValidUntilThenReadsOpen", func(t *testing.T) {
		h := f(t)
		noErr(t, h.Gateway.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(8*time.Hour)))
		for _, c := range []struct {
			now  time.Duration
			want shared.MarketPhase
		}{{0, shared.MarketPhaseClosed}, {8*time.Hour - time.Second, shared.MarketPhaseClosed}, {8 * time.Hour, shared.MarketPhaseOpen}, {9 * time.Hour, shared.MarketPhaseOpen}} {
			h.SetNow(at(c.now))
			if got := h.OraclePhase(a); got != c.want {
				t.Fatalf("at +%v: phase = %s, want %s", c.now, got, c.want)
			}
		}
	})
	sub(t, "RepublishReplacesPhaseAndValidUntil", func(t *testing.T) {
		h := f(t)
		noErr(t, h.Gateway.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(time.Hour)))
		h.SetNow(at(30 * time.Minute))
		noErr(t, h.Gateway.PublishPhase(ctx, a, shared.MarketPhaseReopening, at(3*time.Hour)))
		h.SetNow(at(2 * time.Hour))
		if got := h.OraclePhase(a); got != shared.MarketPhaseReopening {
			t.Fatalf("phase = %s, want reopening", got)
		}
	})
	sub(t, "PhasesArePerAsset", func(t *testing.T) {
		h := f(t)
		noErr(t, h.Gateway.PublishPhase(ctx, a, shared.MarketPhaseClosed, at(time.Hour)))
		if h.OraclePhase(a) != shared.MarketPhaseClosed || h.OraclePhase(other) != shared.MarketPhaseOpen {
			t.Fatalf("phases = %s and %s", h.OraclePhase(a), h.OraclePhase(other))
		}
	})
	sub(t, "PublishPhaseRejectsUnknownPhaseOrMissingValidUntil", func(t *testing.T) {
		h := f(t)
		wantErr(t, h.Gateway.PublishPhase(ctx, a, shared.MarketPhase("bogus"), at(time.Hour)), shared.ErrInvalidValue)
		wantErr(t, h.Gateway.PublishPhase(ctx, a, shared.MarketPhaseClosed, time.Time{}), shared.ErrInvalidValue)
		if got := h.OraclePhase(a); got != shared.MarketPhaseOpen {
			t.Fatalf("a rejected publication took effect: %s", got)
		}
	})

	sub(t, "NotifyRecordsEveryChangeInOrderWithAllFields", func(t *testing.T) {
		h := f(t)
		first := ports.RequestStateChanged{
			RequestID: "r-1", PositionID: posA, Asset: a, From: shared.RequestStatePending, To: shared.RequestStateQueued,
			Quantity: qty(t, "10"), Shortfall: shared.ZeroMoney(), At: at(time.Minute),
		}
		second := ports.RequestStateChanged{
			RequestID: "r-1", PositionID: posA, Asset: a, From: shared.RequestStateSettling, To: shared.RequestStateFilled,
			Quantity: qty(t, "10"), Shortfall: money(t, "12.5"), At: at(2 * time.Minute),
		}
		third := ports.RequestStateChanged{
			RequestID: "r-2", PositionID: posB, Asset: a, From: shared.RequestStateQueued, To: shared.RequestStateCancelled,
			CancelReason: shared.CancelReasonVenueCancelled, Quantity: qty(t, "5"), Shortfall: shared.ZeroMoney(), At: at(3 * time.Minute),
		}
		noErr(t, h.Gateway.Notify(ctx, vRef, first))
		noErr(t, h.Gateway.Notify(ctx, vMor, second))
		noErr(t, h.Gateway.Notify(ctx, vRef, third))
		noErr(t, h.Gateway.Notify(ctx, vRef, first)) // delivery is at-least-once: a repeat is recorded again
		got := h.Notifications()
		want := []Notified{{vRef, first}, {vMor, second}, {vRef, third}, {vRef, first}}
		if len(got) != len(want) {
			t.Fatalf("%d notifications recorded, want %d", len(got), len(want))
		}
		for i := range want {
			g, w := got[i], want[i]
			if g.Venue != w.Venue || g.Change.RequestID != w.Change.RequestID || g.Change.PositionID != w.Change.PositionID ||
				g.Change.Asset != w.Change.Asset || g.Change.From != w.Change.From || g.Change.To != w.Change.To ||
				g.Change.CancelReason != w.Change.CancelReason || !g.Change.Quantity.Equal(w.Change.Quantity) ||
				!g.Change.Shortfall.Equal(w.Change.Shortfall) || !g.Change.At.Equal(w.Change.At) {
				t.Fatalf("notification %d = %+v, want %+v", i, g, w)
			}
		}
	})
	sub(t, "NotifyWithAnUnknownStateIsInvalidAndNotRecorded", func(t *testing.T) {
		h := f(t)
		bad := ports.RequestStateChanged{RequestID: "r-1", PositionID: posA, Asset: a, From: shared.RequestStatePending, To: shared.RequestState("bogus"), Quantity: qty(t, "1"), Shortfall: shared.ZeroMoney(), At: t0}
		wantErr(t, h.Gateway.Notify(ctx, vRef, bad), shared.ErrInvalidValue)
		if n := len(h.Notifications()); n != 0 {
			t.Fatalf("%d notification(s) recorded", n)
		}
	})
}
