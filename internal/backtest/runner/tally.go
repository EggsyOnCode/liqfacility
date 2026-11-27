package runner

import (
	"fmt"
	"math/big"
	"reflect"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var assetIDType = reflect.TypeOf(shared.AssetID{})

// tally folds the event log into the facility metrics. Events are absorbed
// after the tick that committed them, so refs holds the reference prices in
// force when a decision event was raised.
type tally struct {
	ticks int
	log   []EventRecord
	refs  map[string]shared.Price

	auctionRef map[string]shared.Price
	auctionIdx map[shared.AuctionID]int
	legRef     map[shared.FillID]shared.Price
	auctions   []AuctionOutcome

	bad      shared.Money
	fills    int
	volume   shared.Quantity
	notional shared.Money
	discNum  *big.Int
	discDen  *big.Int
}

func newTally() *tally {
	return &tally{
		refs: map[string]shared.Price{}, auctionRef: map[string]shared.Price{}, auctionIdx: map[shared.AuctionID]int{},
		legRef: map[shared.FillID]shared.Price{}, bad: shared.ZeroMoney(), volume: shared.ZeroQuantity(), notional: shared.ZeroMoney(),
		discNum: new(big.Int), discDen: new(big.Int),
	}
}

// eventAsset is the asset symbol of an event, empty for events without one.
func eventAsset(ev events.DomainEvent) string {
	f := reflect.ValueOf(ev).FieldByName("Asset")
	if !f.IsValid() || f.Type() != assetIDType {
		return ""
	}
	id, ok := f.Interface().(shared.AssetID)
	if !ok {
		return ""
	}
	return id.Symbol()
}

func (t *tally) absorb(evs []events.DomainEvent) error {
	for _, ev := range evs {
		t.log = append(t.log, EventRecord{Seq: len(t.log) + 1, At: ev.OccurredAt().UTC(), Name: ev.Name(), Asset: eventAsset(ev)})
		if err := t.fold(ev); err != nil {
			return err
		}
	}
	return nil
}

func (t *tally) fold(ev events.DomainEvent) error {
	switch e := ev.(type) {
	case events.AuctionOpened:
		t.auctionRef[e.Asset.Symbol()] = e.ReferencePrice
		t.auctionIdx[e.AuctionID] = len(t.auctions)
		t.auctions = append(t.auctions, AuctionOutcome{
			Asset: e.Asset.Symbol(), OpenedAt: e.OccurredAt().UTC(), ReferencePrice: priceText(e.ReferencePrice), Orders: len(e.Orders),
		})
	case events.AuctionCleared:
		t.clear(e)
	case events.LiquidationSettling:
		t.decide(e)
	case events.LiquidationFilled:
		return t.settle(e.Asset.Symbol(), e.Legs, e.Shortfall)
	case events.LiquidationAuctioned:
		return t.settle(e.Asset.Symbol(), e.Legs, e.Shortfall)
	}
	return nil
}

func (t *tally) clear(e events.AuctionCleared) {
	i, ok := t.auctionIdx[e.AuctionID]
	if !ok {
		return
	}
	a := &t.auctions[i]
	a.ClearedAt, a.Outcome = e.OccurredAt().UTC(), string(e.Outcome)
	a.ClearingPrice, a.ExecutedQuantity = priceText(e.ClearingPrice), e.ExecutedQuantity.String()
}

// decide records the reference price of every leg at its decision instant.
func (t *tally) decide(e events.LiquidationSettling) {
	sym := e.Asset.Symbol()
	for _, leg := range e.Legs {
		ref := e.ReferencePrice
		if leg.CommitmentID == "" {
			if r, ok := t.auctionRef[sym]; ok {
				ref = r
			}
		} else if r, ok := t.refs[sym]; ok {
			ref = r
		}
		t.legRef[leg.FillID] = ref
	}
}

func priceText(p shared.Price) string {
	if !p.IsValid() {
		return ""
	}
	return p.String()
}

// settle adds the settled legs and the recognised shortfall of one request.
func (t *tally) settle(sym string, legs []events.FillLeg, shortfall shared.Money) error {
	var err error
	if t.bad, err = t.bad.Add(shortfall); err != nil {
		return err
	}
	for _, leg := range legs {
		ref, ok := t.legRef[leg.FillID]
		if !ok {
			ref = t.refs[sym]
		}
		if err := t.addLeg(leg, ref); err != nil {
			return err
		}
	}
	return nil
}

func (t *tally) addLeg(leg events.FillLeg, ref shared.Price) error {
	var err error
	t.fills++
	if t.volume, err = t.volume.Add(leg.Quantity); err != nil {
		return err
	}
	n, err := shared.Notional(leg.Quantity, leg.Price, shared.RoundDown)
	if err != nil {
		return err
	}
	if t.notional, err = t.notional.Add(n); err != nil {
		return err
	}
	if !ref.IsValid() {
		return fmt.Errorf("backtest: leg %s has no reference price", leg.FillID)
	}
	q := leg.Quantity.Units()
	diff := new(big.Int).Sub(ref.Micros(), leg.Price.Micros())
	t.discNum.Add(t.discNum, diff.Mul(diff, q))
	t.discDen.Add(t.discDen, new(big.Int).Mul(q, ref.Micros()))
	return nil
}

// metrics returns the metric set without the queue and LTV figures.
func (t *tally) metrics() (Metrics, error) {
	m := Metrics{BadDebt: t.bad, FillCount: t.fills, FillVolume: t.volume, FillNotional: t.notional, Auctions: t.auctions}
	if t.discDen.Sign() > 0 {
		num := new(big.Int).Mul(t.discNum, big.NewInt(10_000))
		m.AvgDiscountBP = num.Div(num, t.discDen).Int64()
	}
	return m, nil
}
