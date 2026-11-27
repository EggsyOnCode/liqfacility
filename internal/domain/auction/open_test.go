package auction

import (
	"math/big"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestFR_AUC_01_NewAuctionIsScheduledAndEmpty(t *testing.T) {
	a := newAuc(t)
	if a.State() != shared.AuctionStateScheduled {
		t.Fatalf("State = %s, want scheduled", a.State())
	}
	if a.ID() != shared.AuctionID(aucID) || !a.Asset().Equal(testAsset()) {
		t.Fatalf("ID/Asset = %s/%s", a.ID(), a.Asset())
	}
	if len(a.Orders()) != 0 || len(a.Bids()) != 0 {
		t.Fatal("a Scheduled auction has no orders and no bids")
	}
	if a.ReferencePrice().IsValid() {
		t.Fatal("a Scheduled auction has no reference price yet")
	}
	if !a.CollectUntil().IsZero() {
		t.Fatal("a Scheduled auction has no cutoff yet")
	}
}

func TestFR_AUC_01_NewRejectsInvalidInput(t *testing.T) {
	cases := map[string]struct {
		id    shared.AuctionID
		asset shared.AssetID
		cfg   Config
	}{
		"empty id":          {"", testAsset(), cfg},
		"zero asset":        {aucID, shared.AssetID{}, cfg},
		"zero duration":     {aucID, testAsset(), Config{Duration: 0, IndicativeInterval: time.Second}},
		"negative duration": {aucID, testAsset(), Config{Duration: -time.Minute, IndicativeInterval: time.Second}},
		"zero interval":     {aucID, testAsset(), Config{Duration: time.Minute, IndicativeInterval: 0}},
		"negative interval": {aucID, testAsset(), Config{Duration: time.Minute, IndicativeInterval: -time.Second}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a, err := New(c.id, c.asset, c.cfg)
			wantErr(t, err, shared.ErrInvalidValue)
			if a != nil {
				t.Fatal("a failed New returns no auction")
			}
		})
	}
}

func TestFR_AUC_01_OpenMovesToCollectingAndRaisesAuctionOpened(t *testing.T) {
	a := newAuc(t)
	evs, err := a.Open(t0, px(t, "100"), []QueuedOrder{ord(t, "r1", "10", 500), ord(t, "r2", "5", 0)})
	if err != nil {
		t.Fatal(err)
	}
	wantNames(t, evs, events.NameAuctionOpened)
	if a.State() != shared.AuctionStateCollecting {
		t.Fatalf("State = %s, want collecting", a.State())
	}
	ev, ok := evs[0].(events.AuctionOpened)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.AuctionOpened", evs[0])
	}
	if ev.AuctionID != aucID || !ev.Asset.Equal(testAsset()) {
		t.Fatalf("event ids = %s/%s", ev.AuctionID, ev.Asset)
	}
	if ev.ReferencePrice.Cmp(px(t, "100")) != 0 {
		t.Fatalf("event ReferencePrice = %s", ev.ReferencePrice)
	}
	if !ev.CollectUntil.Equal(cutoff) || !a.CollectUntil().Equal(cutoff) {
		t.Fatalf("CollectUntil = %v / %v, want %v", ev.CollectUntil, a.CollectUntil(), cutoff)
	}
	wantList(t, "event orders", sells(ev.Orders), []string{"r1:10@95", "r2:5@100"})
	wantList(t, "aggregate orders", sells(a.Orders()), []string{"r1:10@95", "r2:5@100"})
	if a.ReferencePrice().Cmp(px(t, "100")) != 0 {
		t.Fatalf("ReferencePrice = %s", a.ReferencePrice())
	}
}

func TestFR_AUC_01_EventEnvelope(t *testing.T) {
	a := newAuc(t)
	now := t0.In(time.FixedZone("X", 3600))
	evs, err := a.Open(now, px(t, "100"), []QueuedOrder{ord(t, "r1", "1", 0)})
	if err != nil {
		t.Fatal(err)
	}
	e := evs[0]
	if e.AggregateID() != aucID {
		t.Fatalf("AggregateID = %q, want the auction ID", e.AggregateID())
	}
	if e.EventID() == "" {
		t.Fatal("EventID must be non-empty")
	}
	if !e.OccurredAt().Equal(t0) || e.OccurredAt().Location() != time.UTC {
		t.Fatalf("OccurredAt = %v, want %v in UTC", e.OccurredAt(), t0)
	}
}

func TestFR_AUC_01_OpenTwiceFailsAndChangesNothing(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	evs, err := a.Open(t0.Add(time.Minute), px(t, "50"), []QueuedOrder{ord(t, "r9", "1", 0)})
	wantErr(t, err, shared.ErrInvalidTransition)
	if evs != nil {
		t.Fatal("a failed call returns no events")
	}
	wantList(t, "orders", sells(a.Orders()), []string{"r1:10@95"})
	if !a.CollectUntil().Equal(cutoff) || a.ReferencePrice().Cmp(px(t, "100")) != 0 {
		t.Fatal("a failed Open must not change the auction")
	}
}

func TestFR_AUC_01_OpenRejectsEmptyQueue(t *testing.T) {
	// FR-AUC-01: an auction exists only for an asset with a non-empty queue.
	for name, q := range map[string][]QueuedOrder{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			a := newAuc(t)
			evs, err := a.Open(t0, px(t, "100"), q)
			wantErr(t, err, shared.ErrInvalidValue)
			if evs != nil || a.State() != shared.AuctionStateScheduled {
				t.Fatal("a failed Open leaves the auction Scheduled with no events")
			}
		})
	}
}

func TestFR_AUC_01_OpenRejectsInvalidInput(t *testing.T) {
	good := ord(t, "r1", "10", 500)
	cases := map[string]struct {
		ref   shared.Price
		queue []QueuedOrder
		want  error
	}{
		"zero reference price": {shared.Price{}, []QueuedOrder{good}, shared.ErrInvalidValue},
		"unset quantity":       {px(t, "100"), []QueuedOrder{{RequestID: rid("r1"), Quantity: shared.Quantity{}, MaxDiscount: bps(t, 500)}}, shared.ErrInvalidValue},
		"zero quantity":        {px(t, "100"), []QueuedOrder{{RequestID: rid("r1"), Quantity: shared.ZeroQuantity(), MaxDiscount: bps(t, 500)}}, shared.ErrInvalidValue},
		"empty request id":     {px(t, "100"), []QueuedOrder{{RequestID: "", Quantity: qty(t, "1"), MaxDiscount: bps(t, 500)}}, shared.ErrInvalidValue},
		// Provisional D-L5-02: a 100% maximum discount gives a zero floor, which is not a valid Price.
		"discount of 10000":    {px(t, "100"), []QueuedOrder{ord(t, "r1", "1", 10000)}, shared.ErrInvalidValue},
		"duplicate request id": {px(t, "100"), []QueuedOrder{good, ord(t, "r1", "3", 0)}, shared.ErrConflict},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a := newAuc(t)
			evs, err := a.Open(t0, c.ref, c.queue)
			wantErr(t, err, c.want)
			if evs != nil {
				t.Fatal("a failed call returns no events")
			}
			if a.State() != shared.AuctionStateScheduled || len(a.Orders()) != 0 {
				t.Fatal("a failed Open leaves the auction Scheduled and empty")
			}
		})
	}
}

func TestFR_AUC_02_CollectionPeriodIsTheConfiguredDuration(t *testing.T) {
	a, err := New(aucID, testAsset(), Config{Duration: 5 * time.Minute, IndicativeInterval: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	evs, err := a.Open(t0, px(t, "100"), []QueuedOrder{ord(t, "r1", "1", 0)})
	if err != nil {
		t.Fatal(err)
	}
	want := t0.Add(5 * time.Minute)
	opened, ok := evs[0].(events.AuctionOpened)
	if !ok {
		t.Fatalf("evs[0] is %T, want events.AuctionOpened", evs[0])
	}
	if got := opened.CollectUntil; !got.Equal(want) {
		t.Fatalf("CollectUntil = %v, want %v", got, want)
	}
}

// ceilFloor is the independent oracle of the FR-AUC-03 floor.
func ceilFloor(ref string, discount int64) string {
	r, _ := shared.ParsePrice(ref)
	num := new(big.Int).Mul(r.Micros(), big.NewInt(10000-discount))
	den := big.NewInt(10000)
	q, m := new(big.Int).DivMod(num, den, new(big.Int))
	if m.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	p, err := shared.NewPrice(q)
	if err != nil {
		panic(err)
	}
	return p.String()
}

func TestFR_AUC_03_FloorIsReferenceTimesOneMinusMaxDiscount(t *testing.T) {
	a := openAuc(t, "200", ord(t, "r1", "1", 0), ord(t, "r2", "2", 500), ord(t, "r3", "3", 2500))
	wantList(t, "orders", sells(a.Orders()), []string{"r1:1@200", "r2:2@190", "r3:3@150"})
}

func TestFR_AUC_03_D13_FloorRoundsUpInTheFacilitysFavour(t *testing.T) {
	cases := []struct {
		ref      string
		discount int64
		want     string
	}{
		{"100.000001", 5000, "50.000001"}, // 50.0000005 rounds up, not down
		{"0.000001", 1, "0.000001"},       // 0.9999 micro rounds up to 1 micro, never to zero
		{"100", 5000, "50"},               // exact: no rounding
		{"123.456789", 1234, ""},          // checked against the big.Int oracle
		{"999.999999", 9999, ""},
		{"1.000003", 3333, ""},
	}
	for _, c := range cases {
		want := c.want
		if want == "" {
			want = trim(ceilFloor(c.ref, c.discount))
		}
		a := openAuc(t, c.ref, ord(t, "r1", "1", c.discount))
		got := trim(a.Orders()[0].Floor.String())
		if got != want {
			t.Fatalf("ref %s discount %d: floor = %s, want %s", c.ref, c.discount, got, want)
		}
		if exact := trim(ceilFloor(c.ref, c.discount)); got != exact {
			t.Fatalf("ref %s discount %d: floor = %s, oracle %s", c.ref, c.discount, got, exact)
		}
	}
}

func TestFR_AUC_03_SnapshotKeepsQueueOrderAndQuantities(t *testing.T) {
	queue := []QueuedOrder{ord(t, "r3", "7", 100), ord(t, "r1", "1", 900), ord(t, "r2", "4", 0)}
	a := openAuc(t, "10", queue...)
	wantList(t, "orders", sells(a.Orders()), []string{"r3:7@9.9", "r1:1@9.1", "r2:4@10"})
}

func TestFR_AUC_03_SnapshotIsIndependentOfTheCallersSlice(t *testing.T) {
	queue := []QueuedOrder{ord(t, "r1", "10", 500), ord(t, "r2", "5", 0)}
	a := openAuc(t, "100", queue...)
	queue[0] = ord(t, "zz", "999", 0)
	wantList(t, "orders", sells(a.Orders()), []string{"r1:10@95", "r2:5@100"})
}

func TestFR_AUC_03_OrdersReturnsAFreshSlice(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500), ord(t, "r2", "5", 0))
	got := a.Orders()
	got[0] = events.SellOrder{}
	wantList(t, "orders", sells(a.Orders()), []string{"r1:10@95", "r2:5@100"})
}

func TestD69a_FloorsAreFixedAtOpenAndNeverRecomputed(t *testing.T) {
	// D-69(a): the price at AuctionOpened only fixes the floors; Clear takes no price.
	a := openAuc(t, "100", ord(t, "r1", "10", 500))
	opened := a.Orders()[0].Floor
	place(t, a, "b1", "p1", "90", "10", t0.Add(time.Minute)) // below the floor: nothing clears
	c := clearOnly(t, a)
	if len(c.Unfilled) != 1 || c.Unfilled[0].Floor.Cmp(opened) != 0 {
		t.Fatalf("Unfilled floor = %v, want the snapshot floor %s", c.Unfilled, opened)
	}
}

func TestFR_AUC_01_CloneIsIndependent(t *testing.T) {
	a := openAuc(t, "100", ord(t, "r1", "10", 500), ord(t, "r2", "5", 0))
	place(t, a, "b1", "p1", "100", "5", t0.Add(time.Second))
	c := a.Clone()
	place(t, c, "b2", "p2", "100", "5", t0.Add(2*time.Second))
	if _, err := c.Withdraw(rid("r1"), events.WithdrawReasonCured, t0.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Clear(cutoff); err != nil {
		t.Fatal(err)
	}
	if a.State() != shared.AuctionStateCollecting || len(a.Bids()) != 1 || len(a.Orders()) != 2 {
		t.Fatal("changes to a clone must not reach the original")
	}
	if c.State() != shared.AuctionStateCleared || len(c.Bids()) != 2 {
		t.Fatal("the clone must carry on from the copied state")
	}
}
