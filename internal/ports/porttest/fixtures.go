package porttest

import (
	"fmt"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Aggregate fixtures: real domain aggregates driven through their behaviour
// methods, so the suites store what the use cases will store.

func newBook(t testing.TB, a shared.AssetID) *capacity.Book {
	t.Helper()
	b, err := capacity.NewBook(a, capacity.Config{ReservationTTL: 15 * time.Minute, MaxWindow: 72 * time.Hour, LeadTime: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// post adds commitment id (10 tokens) to the book; the window starts two hours after t0.
func post(t testing.TB, b *capacity.Book, id string) {
	t.Helper()
	start := t0.Add(2 * time.Hour)
	w, err := shared.NewCapacityWindow(start, start.Add(48*time.Hour), 100*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.Post(capacity.CommitmentSpec{
		ID: shared.CommitmentID(id), Provider: "prov-1", Window: w, Quantity: qty(t, "10"),
		Discount: bps(t, 300), Fee: bps(t, 10), Locked: money(t, "1000"),
	}, t0)
	noErr(t, err)
}

func commitmentIDs(b *capacity.Book) string {
	s := ""
	for _, c := range b.Commitments() {
		s += c.ID.String() + ","
	}
	return s
}

type seqIDs struct{ n int }

func (s *seqIDs) New() string { s.n++; return fmt.Sprintf("gen-%d", s.n) }

// reqSpec describes a request fixture.
type reqSpec struct {
	id, venue, pos string
	asset          shared.AssetID
	eligibleAt     time.Time
	seq            uint64
}

func newRequest(t testing.TB, s reqSpec) *liquidation.Request {
	t.Helper()
	if s.venue == "" {
		s.venue = "venue-1"
	}
	if s.pos == "" {
		s.pos = "0x00000000000000000000000000000000000000aa"
	}
	sq, err := shared.NewSequence(s.seq)
	if err != nil {
		t.Fatal(err)
	}
	r, _, err := liquidation.NewRequest(liquidation.NewRequestParams{
		ID: shared.RequestID(s.id), Venue: shared.VenueID(s.venue), Position: shared.PositionID(s.pos), Asset: s.asset,
		Quantity: qty(t, "10"), MaxDiscount: bps(t, 500), EligibleAt: s.eligibleAt, Sequence: sq,
		HealthFactor: bps(t, 9000), EstimatedShortfall: money(t, "100"), Phase: shared.MarketPhaseClosed,
	}, &seqIDs{}, t0)
	noErr(t, err)
	return r
}

func reqToQueued(t testing.TB, r *liquidation.Request) {
	t.Helper()
	_, err := r.Queue(events.QueueReasonQueueBusy, shared.MarketPhaseClosed, t0.Add(time.Minute))
	noErr(t, err)
}

func reqToCancelled(t testing.TB, r *liquidation.Request) {
	t.Helper()
	_, err := r.Cancel(shared.CancelReasonVenueCancelled, false, t0.Add(2*time.Minute))
	noErr(t, err)
}

// reqToReserved reserves `held` of the request's 10 tokens; a smaller amount splits a child, which is returned.
func reqToReserved(t testing.TB, r *liquidation.Request, held string) *liquidation.Request {
	t.Helper()
	child, _, err := r.Reserve([]events.ReservationSlice{{
		ReservationID: shared.ReservationID("res-" + r.ID().String()), CommitmentID: "c-1", ProviderID: "prov-1",
		Quantity: qty(t, held), Discount: bps(t, 300),
	}}, shared.MarketPhaseClosed, t0.Add(time.Minute))
	noErr(t, err)
	return child
}

func reqPrint(r *liquidation.Request) string {
	return fmt.Sprintf("%s/%s/%s", r.ID(), r.State(), r.Quantity())
}

func newQueue(t testing.TB, a shared.AssetID) *liquidation.Queue {
	t.Helper()
	q, err := liquidation.NewQueue(a, liquidation.DefaultQueueConfig())
	noErr(t, err)
	return q
}

func enqueue(t testing.TB, q *liquidation.Queue, id string, seq uint64) {
	t.Helper()
	sq, err := shared.NewSequence(seq)
	noErr(t, err)
	e, err := liquidation.NewQueueEntry(shared.RequestID(id), q.Asset(), t0.Add(time.Duration(seq)*time.Minute), sq, money(t, "50"), qty(t, "5"))
	noErr(t, err)
	noErr(t, q.Enqueue(e))
}

func queuePrint(q *liquidation.Queue) string {
	s := ""
	for _, e := range q.Snapshot() {
		s += e.ID().String() + ","
	}
	return s
}

func newAuction(t testing.TB, id string, a shared.AssetID) *auction.Auction {
	t.Helper()
	au, err := auction.New(shared.AuctionID(id), a, auction.Config{Duration: 10 * time.Minute, IndicativeInterval: time.Minute})
	noErr(t, err)
	return au
}

func openAuction(t testing.TB, au *auction.Auction) {
	t.Helper()
	_, err := au.Open(t0, price(t, "100"), []auction.QueuedOrder{{RequestID: "r-1", Quantity: qty(t, "5"), MaxDiscount: bps(t, 500)}})
	noErr(t, err)
}

func clearAuction(t testing.TB, au *auction.Auction) {
	t.Helper()
	_, err := au.Clear(t0.Add(10 * time.Minute))
	noErr(t, err)
}

func auctionPrint(au *auction.Auction) string {
	return fmt.Sprintf("%s/%s/%d", au.ID(), au.State(), len(au.Orders()))
}

func newProvider(t testing.TB, id string) *escrow.ProviderAccount {
	t.Helper()
	p, _, err := escrow.NewProviderAccount(shared.ProviderID(id), "Provider "+id, "0xA1", t0)
	noErr(t, err)
	return p
}

func deposit(t testing.TB, p *escrow.ProviderAccount, amount string) {
	t.Helper()
	_, err := p.RecordDeposit(money(t, amount), "rcpt", t0)
	noErr(t, err)
}

func providerPrint(p *escrow.ProviderAccount) string {
	return fmt.Sprintf("%s/%s", p.ID(), p.Total())
}

func capacitySpec(t testing.TB, w shared.CapacityWindow) capacity.CommitmentSpec {
	t.Helper()
	return capacity.CommitmentSpec{
		ID: "c-1", Provider: "prov-1", Window: w, Quantity: qty(t, "10"),
		Discount: bps(t, 300), Fee: bps(t, 10), Locked: money(t, "1000"),
	}
}
