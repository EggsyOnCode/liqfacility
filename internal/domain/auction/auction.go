package auction

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Auction is the ReopeningAuction aggregate root: one per asset per reopening
// event. It snapshots the queue as sell orders, collects bids until cutoff and
// clears at one uniform price (I8) while respecting every floor (I9). Its state
// is a shared.AuctionState.
//
// The aggregate never reads the wall clock; every behaviour method takes `now`.
// Prices are held as int64 micros (see microsOf) and quantities as big.Int units.
type Auction struct {
	id    shared.AuctionID
	asset shared.AssetID
	cfg   Config
	state shared.AuctionState

	ref      shared.Price
	openedAt time.Time
	until    time.Time

	orders []*sellOrder
	bids   []*bid
	bidIDs map[shared.BidID]struct{}

	// byFloor and byLimit index the same entries for the clearing sweep (NFR-09):
	// sell orders by floor ascending, bids by limit descending then arrival.
	byFloor []*sellOrder
	byLimit []*bid

	eventSeq int
}

// sellOrder is one live sell-side entry.
type sellOrder struct {
	view  events.SellOrder
	qty   *big.Int
	floor int64
}

// bid is one accepted bid.
type bid struct {
	idx   int // arrival index
	view  BidView
	qty   *big.Int
	limit int64
}

func newAuction(id shared.AuctionID, asset shared.AssetID, cfg Config) (*Auction, error) {
	if !id.IsValid() || !asset.IsValid() {
		return nil, fmt.Errorf("%w: auction needs a valid id and asset", shared.ErrInvalidValue)
	}
	if cfg.Duration <= 0 || cfg.IndicativeInterval <= 0 {
		return nil, fmt.Errorf("%w: auction config durations must be positive", shared.ErrInvalidValue)
	}
	return &Auction{id: id, asset: asset, cfg: cfg, state: shared.AuctionStateScheduled, bidIDs: map[shared.BidID]struct{}{}}, nil
}

// microsOf returns the price in micros as an int64. Prices above the int64 range
// (9.2 trillion per token) are refused so the clearing sweep stays machine-word
// arithmetic (NFR-09).
func microsOf(p shared.Price) (int64, error) {
	if !p.IsValid() || !p.Micros().IsInt64() {
		return 0, fmt.Errorf("%w: price %s is not usable", shared.ErrInvalidValue, p)
	}
	return p.Micros().Int64(), nil
}

func priceOf(micros int64) shared.Price {
	p, err := shared.NewPrice(big.NewInt(micros))
	if err != nil {
		return shared.Price{}
	}
	return p
}

func quantityOf(units *big.Int) shared.Quantity {
	q, err := shared.NewQuantity(units)
	if err != nil {
		return shared.Quantity{}
	}
	return q
}

// meta builds the envelope of the next event.
func (a *Auction) meta(now time.Time) events.Meta {
	a.eventSeq++
	m, err := events.NewMeta(fmt.Sprintf("%s#e%d", a.id, a.eventSeq), a.id.String(), now)
	if err != nil {
		return events.Meta{}
	}
	return m
}

// floorOf is ref x (10 000 - maxDiscount) / 10 000 rounded up (D-13), in micros.
func floorOf(refMicros int64, d shared.BasisPoints) (int64, error) {
	num := new(big.Int).Mul(big.NewInt(refMicros), big.NewInt(shared.BasisPointsDenominator-d.Value()))
	den := big.NewInt(shared.BasisPointsDenominator)
	q, m := new(big.Int).DivMod(num, den, new(big.Int))
	if m.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	if q.Sign() <= 0 || !q.IsInt64() {
		return 0, fmt.Errorf("%w: floor is not a valid price", shared.ErrInvalidValue)
	}
	return q.Int64(), nil
}

func (a *Auction) buildOrders(refMicros int64, queue []QueuedOrder) ([]*sellOrder, error) {
	seen := make(map[shared.RequestID]struct{}, len(queue))
	out := make([]*sellOrder, 0, len(queue))
	for _, q := range queue {
		if !q.RequestID.IsValid() || !q.Quantity.IsValid() || q.Quantity.IsZero() {
			return nil, fmt.Errorf("%w: queued order %q needs an id and a positive quantity", shared.ErrInvalidValue, q.RequestID)
		}
		if _, dup := seen[q.RequestID]; dup {
			return nil, fmt.Errorf("%w: request %s is queued twice", shared.ErrConflict, q.RequestID)
		}
		seen[q.RequestID] = struct{}{}
		floor, err := floorOf(refMicros, q.MaxDiscount)
		if err != nil {
			return nil, err
		}
		out = append(out, &sellOrder{
			view:  events.SellOrder{RequestID: q.RequestID, Quantity: q.Quantity, Floor: priceOf(floor)},
			qty:   q.Quantity.Units(),
			floor: floor,
		})
	}
	return out, nil
}

func (a *Auction) open(now time.Time, ref shared.Price, queue []QueuedOrder) ([]events.Event, error) {
	if a.state != shared.AuctionStateScheduled {
		return nil, fmt.Errorf("%w: auction %s is %s, not scheduled", shared.ErrInvalidTransition, a.id, a.state)
	}
	refMicros, err := microsOf(ref)
	if err != nil {
		return nil, err
	}
	if len(queue) == 0 {
		return nil, fmt.Errorf("%w: auction needs a non-empty queue", shared.ErrInvalidValue)
	}
	orders, err := a.buildOrders(refMicros, queue)
	if err != nil {
		return nil, err
	}
	a.state, a.ref, a.openedAt, a.until, a.orders = shared.AuctionStateCollecting, ref, now.UTC(), now.UTC().Add(a.cfg.Duration), orders
	a.byFloor = slices.Clone(orders)
	slices.SortStableFunc(a.byFloor, func(x, y *sellOrder) int { return cmp.Compare(x.floor, y.floor) })
	return []events.Event{events.AuctionOpened{
		Meta: a.meta(now), AuctionID: a.id, Asset: a.asset, ReferencePrice: ref,
		Orders: a.orderViews(), CollectUntil: a.until,
	}}, nil
}

func (a *Auction) withdraw(req shared.RequestID, reason events.WithdrawReason, now time.Time) ([]events.Event, error) {
	if a.state != shared.AuctionStateCollecting {
		return nil, fmt.Errorf("%w: auction %s is %s, not collecting", shared.ErrInvalidTransition, a.id, a.state)
	}
	if !reason.IsValid() {
		return nil, fmt.Errorf("%w: withdraw reason %q", shared.ErrInvalidValue, reason)
	}
	for i, o := range a.orders {
		if o.view.RequestID != req {
			continue
		}
		a.orders = slices.Delete(a.orders, i, i+1)
		j := slices.Index(a.byFloor, o)
		a.byFloor = slices.Delete(a.byFloor, j, j+1)
		return []events.Event{events.AuctionOrderWithdrawn{
			Meta: a.meta(now), AuctionID: a.id, Asset: a.asset, RequestID: req, Quantity: o.view.Quantity, Reason: reason,
		}}, nil
	}
	return nil, fmt.Errorf("%w: no sell order for request %s", shared.ErrNotFound, req)
}

func (a *Auction) orderViews() []events.SellOrder {
	out := make([]events.SellOrder, len(a.orders))
	for i, o := range a.orders {
		out[i] = o.view
	}
	return out
}

func (a *Auction) bidViews() []BidView {
	out := make([]BidView, len(a.bids))
	for i, b := range a.bids {
		out[i] = b.view
	}
	return out
}

func (a *Auction) clone() *Auction {
	n := *a
	so := make(map[*sellOrder]*sellOrder, len(a.orders))
	n.orders = make([]*sellOrder, len(a.orders))
	for i, o := range a.orders {
		c := *o
		c.qty = new(big.Int).Set(o.qty)
		n.orders[i], so[o] = &c, &c
	}
	n.byFloor = make([]*sellOrder, len(a.byFloor))
	for i, o := range a.byFloor {
		n.byFloor[i] = so[o]
	}
	bm := make(map[*bid]*bid, len(a.bids))
	n.bids = make([]*bid, len(a.bids))
	n.bidIDs = make(map[shared.BidID]struct{}, len(a.bidIDs))
	for i, b := range a.bids {
		c := *b
		c.qty = new(big.Int).Set(b.qty)
		n.bids[i], bm[b] = &c, &c
		n.bidIDs[b.view.ID] = struct{}{}
	}
	n.byLimit = make([]*bid, len(a.byLimit))
	for i, b := range a.byLimit {
		n.byLimit[i] = bm[b]
	}
	return &n
}

// boundary is the latest indicative boundary at or before now.
func (a *Auction) boundary(now time.Time) time.Time {
	steps := now.Sub(a.openedAt) / a.cfg.IndicativeInterval
	return a.openedAt.Add(steps * a.cfg.IndicativeInterval)
}
