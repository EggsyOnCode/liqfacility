package scenario

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// queueSizes counts, per asset, the requests in state queued or in_auction.
func (d *driver) queueSizes() (map[string]int, error) {
	sizes := map[string]int{}
	for _, p := range d.sc.Positions {
		views, err := d.g.requestsOf(p)
		if err != nil {
			return nil, err
		}
		for _, v := range views {
			if v.State == string(shared.RequestStateQueued) || v.State == string(shared.RequestStateInAuction) {
				sizes[p.Asset]++
			}
		}
	}
	return sizes, nil
}

// labels resolves ids to scenario labels while the event log is converted.
type labels struct {
	provider   map[string]string
	commitment map[string]string
	bid        map[string]string
	request    map[string]string
	children   map[string]int
	auctions   map[string]int
}

func (d *driver) newLabels() *labels {
	l := &labels{
		provider: map[string]string{}, commitment: map[string]string{}, bid: map[string]string{},
		request: map[string]string{}, children: map[string]int{}, auctions: map[string]int{},
	}
	for label, id := range d.g.providerIDs {
		l.provider[id] = label
	}
	for ref, id := range d.x.commits {
		l.commitment[id] = ref
	}
	for ref, id := range d.x.bids {
		l.bid[id] = ref
	}
	for ref, id := range d.x.requests {
		l.request[id] = ref
	}
	return l
}

// report assembles the final report.
func (d *driver) report() (*Report, error) {
	l := d.newLabels()
	r := &Report{
		Scenario: d.sc.Name, Start: d.sc.Start, End: d.sc.End, API: d.g.calls,
		Events: []EventRecord{}, Requests: []RequestRecord{}, Fills: []FillRecord{}, Auctions: []AuctionRecord{},
		PeakQueue: map[string]int{}, Providers: []ProviderRecord{},
	}
	bad := shared.ZeroMoney()
	for i, ev := range d.sys.Store.Events() {
		rec, err := l.convert(i+1, ev, r, &bad)
		if err != nil {
			return nil, err
		}
		r.Events = append(r.Events, rec)
	}
	r.BadDebt = bad.String()
	if err := d.finish(r, l); err != nil {
		return nil, err
	}
	return r, nil
}

// finish adds the requests, queue samples and balances read through the API.
func (d *driver) finish(r *Report, l *labels) error {
	for _, p := range d.sc.Positions {
		views, err := d.g.requestsOf(p)
		if err != nil {
			return err
		}
		for _, v := range views {
			ref, ok := l.request[v.RequestID]
			if !ok {
				return fmt.Errorf("scenario: request %s of position %s has no label", v.RequestID, p.ID)
			}
			rec := RequestRecord{
				Ref: ref, Position: v.PositionID, Asset: v.Asset.Symbol, State: v.State, CancelReason: v.CancelReason,
				Quantity: v.Quantity, Filled: v.FilledQuantity, Shortfall: v.Shortfall, Sequence: v.Sequence,
			}
			if err := canonRequest(&rec); err != nil {
				return err
			}
			r.Requests = append(r.Requests, rec)
		}
	}
	sort.Slice(r.Requests, func(i, j int) bool { return r.Requests[i].Ref < r.Requests[j].Ref })
	sort.SliceStable(d.samples, func(i, j int) bool {
		if d.samples[i].Asset != d.samples[j].Asset {
			return d.samples[i].Asset < d.samples[j].Asset
		}
		return d.samples[i].At.Before(d.samples[j].At)
	})
	r.QueueSizes = append([]QueueSample{}, d.samples...)
	for sym, q := range d.queue {
		r.PeakQueue[sym] = q.peak
	}
	for _, p := range d.sc.Providers {
		b, err := d.g.balance(p)
		if err != nil {
			return err
		}
		if err := canonProvider(&b); err != nil {
			return err
		}
		r.Providers = append(r.Providers, b)
	}
	return nil
}

func (l *labels) req(id shared.RequestID) string { return l.request[id.String()] }

func (l *labels) prov(id shared.ProviderID) string {
	if s, ok := l.provider[id.String()]; ok {
		return s
	}
	return id.String()
}

func (l *labels) lockRef(id string) string {
	if s, ok := l.commitment[id]; ok {
		return s
	}
	return l.bid[id]
}

func priceText(p shared.Price) string {
	if !p.IsValid() {
		return ""
	}
	return p.String()
}

// convert turns one domain event into its record and feeds the fill, auction
// and bad-debt tallies of the report.
func (l *labels) convert(seq int, ev events.DomainEvent, r *Report, bad *shared.Money) (EventRecord, error) {
	rec := EventRecord{Seq: seq, At: ev.OccurredAt().UTC(), Name: ev.Name(), Detail: map[string]string{}}
	switch e := ev.(type) {
	case events.MarketPhaseChanged:
		rec.Asset = e.Asset.Symbol()
		rec.Detail["from"], rec.Detail["to"], rec.Detail["trigger"] = e.From.String(), e.To.String(), string(e.Trigger)
	case events.ProviderRegistered, events.EscrowDeposited, events.EscrowWithdrawn:
	case events.EscrowLocked:
		rec.Ref = l.lockRef(e.Reference)
		l.escrow(&rec, e.ProviderID, e.Amount, e.Purpose)
	case events.EscrowUnlocked:
		rec.Ref = l.lockRef(e.Reference)
		l.escrow(&rec, e.ProviderID, e.Amount, e.Purpose)
	case events.FeeAccrued:
		rec.Ref = l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"], rec.Detail["fee"] = l.prov(e.ProviderID), e.Fee.String()
	case events.FeeFinalized:
		rec.Ref = l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"], rec.Detail["fee"] = l.prov(e.ProviderID), e.Fee.String()
	case events.CommitmentPosted:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"] = l.prov(e.ProviderID)
	case events.CommitmentActivated:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"] = l.prov(e.ProviderID)
	case events.CommitmentCancelled:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"] = l.prov(e.ProviderID)
	case events.CommitmentExpired:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"], rec.Detail["consumed_quantity"] = l.prov(e.ProviderID), e.ConsumedQuantity.String()
		rec.Detail["expired_quantity"] = e.ExpiredQuantity.String()
	case events.CommitmentExhausted:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.commitment[e.CommitmentID.String()]
		rec.Detail["provider"], rec.Detail["consumed_quantity"] = l.prov(e.ProviderID), e.ConsumedQuantity.String()
	default:
		return l.convertLiquidation(rec, ev, r, bad)
	}
	return rec, nil
}

func (l *labels) escrow(rec *EventRecord, p shared.ProviderID, amount shared.Money, purpose events.LockPurpose) {
	rec.Detail["provider"], rec.Detail["amount"], rec.Detail["purpose"] = l.prov(p), amount.String(), string(purpose)
}

// convertLiquidation handles the request, reservation and auction events.
func (l *labels) convertLiquidation(rec EventRecord, ev events.DomainEvent, r *Report, bad *shared.Money) (EventRecord, error) {
	switch e := ev.(type) {
	case events.CapacityReserved:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.CapacityExhausted:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.ReservationReleased:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		rec.Detail["reason"], rec.Detail["quantity"] = string(e.Reason), e.Quantity.String()
	case events.ReservationConsumed:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.LiquidationRequested:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.LiquidationQueued:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		rec.Detail["reason"], rec.Detail["quantity"] = string(e.Reason), e.Quantity.String()
	case events.LiquidationEnteredAuction:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.LiquidationSettling:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.LiquidationFilled:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		return l.settled(rec, e.Legs, e.Proceeds, e.Shortfall, FillSourceCommitment, r, bad)
	case events.LiquidationAuctioned:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		return l.settled(rec, e.Legs, e.Proceeds, e.Shortfall, FillSourceAuction, r, bad)
	case events.LiquidationCured:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		rec.Detail["from"] = e.From.String()
	case events.LiquidationCancelled:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		rec.Detail["from"], rec.Detail["reason"] = e.From.String(), string(e.Reason)
	case events.LiquidationReturnedToVenue:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		rec.Detail["quantity"] = e.Quantity.String()
	case events.LiquidationSplit:
		return l.split(rec, e), nil
	case events.SettlementFailed:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	case events.FillRefused:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
	default:
		return l.convertAuction(rec, ev, r)
	}
	return rec, nil
}

// split labels the child of a split: "<parent ref>/c<n>", n counting from 1.
func (l *labels) split(rec EventRecord, e events.LiquidationSplit) EventRecord {
	parent := l.req(e.ParentRequestID)
	l.children[parent]++
	child := parent + "/c" + strconv.Itoa(l.children[parent])
	l.request[e.ChildRequestID.String()] = child
	rec.Asset, rec.Ref = e.Asset.Symbol(), parent
	rec.Detail["child"], rec.Detail["reason"] = child, string(e.Reason)
	return rec
}

// settled records the legs of a filled or auctioned request and its shortfall.
func (l *labels) settled(rec EventRecord, legs []events.FillLeg, proceeds, shortfall shared.Money, src FillSource, r *Report, bad *shared.Money) (EventRecord, error) {
	rec.Detail["proceeds"], rec.Detail["shortfall"] = proceeds.String(), shortfall.String()
	for _, leg := range legs {
		r.Fills = append(r.Fills, FillRecord{
			At: rec.At, Ref: rec.Ref, Source: src, Provider: l.prov(leg.ProviderID),
			Quantity: leg.Quantity.String(), Price: leg.Price.String(),
		})
	}
	sum, err := bad.Add(shortfall)
	if err != nil {
		return rec, err
	}
	*bad = sum
	return rec, nil
}

// convertAuction handles the auction events and builds the auction records.
func (l *labels) convertAuction(rec EventRecord, ev events.DomainEvent, r *Report) (EventRecord, error) {
	switch e := ev.(type) {
	case events.AuctionOpened:
		rec.Asset = e.Asset.Symbol()
		rec.Detail["reference_price"] = priceText(e.ReferencePrice)
		l.auctions[e.AuctionID.String()] = len(r.Auctions)
		r.Auctions = append(r.Auctions, AuctionRecord{
			Asset: rec.Asset, OpenedAt: rec.At, ReferencePrice: priceText(e.ReferencePrice), Orders: len(e.Orders), Unfilled: []string{},
		})
	case events.BidPlaced:
		rec.Ref = l.bid[e.BidID.String()]
	case events.AuctionCleared:
		rec.Asset = e.Asset.Symbol()
		rec.Detail["outcome"], rec.Detail["clearing_price"] = string(e.Outcome), priceText(e.ClearingPrice)
		rec.Detail["executed_quantity"] = e.ExecutedQuantity.String()
		i, ok := l.auctions[e.AuctionID.String()]
		if !ok {
			return rec, fmt.Errorf("scenario: AuctionCleared of unknown auction %s", e.AuctionID)
		}
		a := &r.Auctions[i]
		a.ClearedAt, a.Outcome, a.ClearingPrice, a.ExecutedQuantity = rec.At, string(e.Outcome), priceText(e.ClearingPrice), e.ExecutedQuantity.String()
		for _, o := range e.Unfilled {
			a.Unfilled = append(a.Unfilled, l.req(o.RequestID))
		}
	case events.AuctionOrderWithdrawn:
		rec.Asset, rec.Ref = e.Asset.Symbol(), l.req(e.RequestID)
		rec.Detail["reason"] = string(e.Reason)
	default:
		return rec, fmt.Errorf("scenario: unhandled event %s", ev.Name())
	}
	return rec, nil
}

// canon re-renders a decimal the API served in its short form with the
// domain's fixed number of decimals.
func canonMoney(s *string) error {
	m, err := shared.ParseMoney(*s)
	if err != nil {
		return err
	}
	*s = m.String()
	return nil
}

func canonQuantity(s *string) error {
	q, err := shared.ParseQuantity(*s)
	if err != nil {
		return err
	}
	*s = q.String()
	return nil
}

func canonRequest(r *RequestRecord) error {
	if err := canonQuantity(&r.Quantity); err != nil {
		return err
	}
	if err := canonQuantity(&r.Filled); err != nil {
		return err
	}
	return canonMoney(&r.Shortfall)
}

func canonProvider(p *ProviderRecord) error {
	for _, f := range []*string{&p.Total, &p.Locked, &p.Free, &p.AccruedFees} {
		if err := canonMoney(f); err != nil {
			return err
		}
	}
	return nil
}
