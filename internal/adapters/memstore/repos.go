package memstore

import (
	"context"
	"fmt"
	"sort"

	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func nilAggregate(what string) error {
	return fmt.Errorf("%w: nil %s", shared.ErrInvalidValue, what)
}

type bookRepo struct {
	v *view[shared.AssetID, *capacity.Book]
}

func (r bookRepo) Load(_ context.Context, a shared.AssetID) (*capacity.Book, uint64, error) {
	return r.v.load(a)
}

func (r bookRepo) Save(_ context.Context, b *capacity.Book, a shared.AssetID, expected uint64) error {
	if b == nil {
		return nilAggregate("capacity book")
	}
	if b.Asset() != a {
		return fmt.Errorf("%w: book of %s saved under %s", shared.ErrInvalidValue, b.Asset(), a)
	}
	return r.v.save(a, b, expected)
}

type queueRepo struct {
	v *view[shared.AssetID, *liquidation.Queue]
}

func (r queueRepo) Load(_ context.Context, a shared.AssetID) (*liquidation.Queue, uint64, error) {
	return r.v.load(a)
}

func (r queueRepo) Save(_ context.Context, q *liquidation.Queue, a shared.AssetID, expected uint64) error {
	if q == nil {
		return nilAggregate("queue")
	}
	return r.v.save(a, q, expected)
}

type requestRepo struct {
	v *view[shared.RequestID, *liquidation.Request]
}

func (r requestRepo) Load(_ context.Context, id shared.RequestID) (*liquidation.Request, uint64, error) {
	return r.v.load(id)
}

func (r requestRepo) Save(_ context.Context, q *liquidation.Request, id shared.RequestID, expected uint64) error {
	if q == nil {
		return nilAggregate("request")
	}
	return r.v.save(id, q, expected)
}

// ByAsset is ascending by (eligibility time, sequence, creation order) (D-L8-09).
func (r requestRepo) ByAsset(_ context.Context, asset shared.AssetID, states ...shared.RequestState) ([]shared.RequestID, error) {
	return r.collect(func(q *liquidation.Request) bool {
		return q.Asset() == asset && stateIn(q.State(), states)
	}, func(a, b row) bool {
		if !a.req.EligibleAt().Equal(b.req.EligibleAt()) {
			return a.req.EligibleAt().Before(b.req.EligibleAt())
		}
		return a.req.Sequence().Cmp(b.req.Sequence()) < 0
	}), nil
}

// ByPosition is ascending by (sequence, creation order), final states included.
func (r requestRepo) ByPosition(_ context.Context, venue shared.VenueID, pos shared.PositionID) ([]shared.RequestID, error) {
	return r.collect(func(q *liquidation.Request) bool {
		return q.Venue() == venue && q.Position() == pos
	}, func(a, b row) bool { return a.req.Sequence().Cmp(b.req.Sequence()) < 0 }), nil
}

type row struct {
	id      shared.RequestID
	req     *liquidation.Request
	created uint64
}

func (r requestRepo) collect(keep func(*liquidation.Request) bool, less func(a, b row) bool) []shared.RequestID {
	var rows []row
	r.v.each(func(id shared.RequestID, e entry[*liquidation.Request]) {
		if keep(e.val) {
			rows = append(rows, row{id: id, req: e.val, created: e.created})
		}
	})
	sort.Slice(rows, func(i, j int) bool {
		if less(rows[i], rows[j]) {
			return true
		}
		if less(rows[j], rows[i]) {
			return false
		}
		return rows[i].created < rows[j].created
	})
	ids := make([]shared.RequestID, len(rows))
	for i, x := range rows {
		ids[i] = x.id
	}
	return ids
}

func stateIn(s shared.RequestState, states []shared.RequestState) bool {
	if len(states) == 0 {
		return true
	}
	for _, x := range states {
		if x == s {
			return true
		}
	}
	return false
}

type auctionRepo struct {
	v *view[shared.AuctionID, *auction.Auction]
}

func (r auctionRepo) Load(_ context.Context, id shared.AuctionID) (*auction.Auction, uint64, error) {
	return r.v.load(id)
}

func (r auctionRepo) Save(_ context.Context, a *auction.Auction, id shared.AuctionID, expected uint64) error {
	if a == nil {
		return nilAggregate("auction")
	}
	return r.v.save(id, a, expected)
}

// Open finds the not-yet-cleared auction of the asset; with several, the lowest ID.
func (r auctionRepo) Open(_ context.Context, asset shared.AssetID) (*auction.Auction, shared.AuctionID, uint64, error) {
	var best shared.AuctionID
	var found entry[*auction.Auction]
	ok := false
	r.v.each(func(id shared.AuctionID, e entry[*auction.Auction]) {
		if e.val.Asset() != asset || e.val.State() == shared.AuctionStateCleared {
			return
		}
		if !ok || id < best {
			best, found, ok = id, e, true
		}
	})
	if !ok {
		return nil, "", 0, fmt.Errorf("%w: no open auction for %s", shared.ErrNotFound, asset)
	}
	return r.v.base.clone(found.val), best, found.version, nil
}

type providerRepo struct {
	v *view[shared.ProviderID, *escrow.ProviderAccount]
}

func (r providerRepo) Load(_ context.Context, id shared.ProviderID) (*escrow.ProviderAccount, uint64, error) {
	return r.v.load(id)
}

func (r providerRepo) Save(_ context.Context, a *escrow.ProviderAccount, id shared.ProviderID, expected uint64) error {
	if a == nil {
		return nilAggregate("provider account")
	}
	return r.v.save(id, a, expected)
}

func (r providerRepo) List(_ context.Context) ([]shared.ProviderID, error) {
	ids := []shared.ProviderID{}
	r.v.each(func(id shared.ProviderID, _ entry[*escrow.ProviderAccount]) { ids = append(ids, id) })
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

var (
	_ ports.CapacityBookRepo    = bookRepo{}
	_ ports.QueueRepo           = queueRepo{}
	_ ports.RequestRepo         = requestRepo{}
	_ ports.AuctionRepo         = auctionRepo{}
	_ ports.ProviderAccountRepo = providerRepo{}
)
