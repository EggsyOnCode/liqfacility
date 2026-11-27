package auction

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func (a *Auction) placeBid(spec BidSpec, freeEscrow shared.Money, now time.Time) ([]events.Event, error) {
	if a.state != shared.AuctionStateCollecting || !now.Before(a.until) {
		return nil, fmt.Errorf("%w: auction %s is not accepting bids at %s", shared.ErrInvalidTransition, a.id, now.UTC().Format(time.RFC3339Nano))
	}
	limit, err := a.checkBid(spec, freeEscrow)
	if err != nil {
		return nil, err
	}
	need, err := shared.Notional(spec.Quantity, spec.LimitPrice, shared.RoundUp)
	if err != nil {
		return nil, fmt.Errorf("%w: bid notional: %v", shared.ErrInvalidValue, err)
	}
	if freeEscrow.Cmp(need) < 0 {
		return nil, fmt.Errorf("%w: bid %s needs %s, free escrow is %s", shared.ErrInsufficientEscrow, spec.ID, need, freeEscrow)
	}
	a.bidIDs[spec.ID] = struct{}{}
	nb := &bid{
		idx:  len(a.bids),
		view: BidView{ID: spec.ID, Provider: spec.Provider, LimitPrice: spec.LimitPrice, Quantity: spec.Quantity, PlacedAt: now.UTC()},
		qty:  spec.Quantity.Units(), limit: limit,
	}
	a.bids = append(a.bids, nb)
	pos := sort.Search(len(a.byLimit), func(i int) bool { return a.byLimit[i].limit < limit })
	a.byLimit = slices.Insert(a.byLimit, pos, nb)
	return []events.Event{events.BidPlaced{
		Meta: a.meta(now), AuctionID: a.id, BidID: spec.ID, ProviderID: spec.Provider,
		LimitPrice: spec.LimitPrice, Quantity: spec.Quantity,
	}}, nil
}

// checkBid validates the bid fields and returns the limit in micros.
func (a *Auction) checkBid(spec BidSpec, freeEscrow shared.Money) (int64, error) {
	if !spec.ID.IsValid() || !spec.Provider.IsValid() || !spec.Quantity.IsValid() || spec.Quantity.IsZero() || !freeEscrow.IsValid() {
		return 0, fmt.Errorf("%w: bid %q needs an id, provider, positive quantity and known escrow", shared.ErrInvalidValue, spec.ID)
	}
	limit, err := microsOf(spec.LimitPrice)
	if err != nil {
		return 0, err
	}
	if _, dup := a.bidIDs[spec.ID]; dup {
		return 0, fmt.Errorf("%w: bid %s already placed", shared.ErrConflict, spec.ID)
	}
	return limit, nil
}
