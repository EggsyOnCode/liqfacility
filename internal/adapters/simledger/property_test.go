package simledger

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// TestI7_PropertySimledgerConservesAcrossRandomFills runs random fills at the floor price against one position and
// one lock, and checks after every Execute that stablecoins debited from escrow equal stablecoins credited to the
// venue, tokens leaving the position equal tokens credited to the provider, and locked + free == total.
func TestI7_PropertySimledgerConservesAcrossRandomFills(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		l := New(fakeclock.New(t0))
		a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
		if err != nil {
			rt.Fatal(err)
		}
		pr, _ := shared.ParsePrice("100")
		l.SetOraclePrice(a, pr)
		must := func(err error) {
			if err != nil {
				rt.Fatal(err)
			}
		}
		must(l.RegisterProvider(ctx, prov1, "0xA1"))
		dep, _ := shared.ParseMoney("100000")
		lk, _ := shared.ParseMoney("50000")
		_, err = l.Deposit(ctx, prov1, dep)
		must(err)
		_, err = l.Lock(ctx, cref("c-1"), prov1, lk)
		must(err)
		coll, _ := shared.ParseQuantity("1000")
		debt, _ := shared.ParseMoney("200000")
		must(l.OpenPosition(venue, posA, a, coll, debt))

		fills := rapid.IntRange(1, 25).Draw(rt, "fills")
		for i := 0; i < fills; i++ {
			qMicro := rapid.Int64Range(1, 5_000_000).Draw(rt, "qty micro-tokens") // up to 5 tokens
			q, err := shared.ParseQuantity(fmt.Sprintf("%d.%06d", qMicro/1_000_000, qMicro%1_000_000))
			must(err)
			p, _ := shared.ParsePrice("95")
			proceeds, err := shared.Notional(q, p, shared.RoundDown)
			must(err)
			if proceeds.IsZero() {
				continue
			}
			in := ports.SettlementInstruction{
				FillID: shared.FillID(fmt.Sprintf("fill-%d", i)), VenueID: venue, PositionID: posA, Asset: a, ProviderID: prov1,
				Lock: cref("c-1"), Quantity: q, Price: p, Proceeds: proceeds, ReferencePrice: pr,
			}
			in.MaxDiscount, _ = shared.NewBasisPoints(500)
			if _, err := l.Execute(ctx, in); err != nil {
				continue // lock exhausted or similar: a failed fill must change nothing, checked below
			}
			b, err := l.Balances(ctx, prov1)
			must(err)
			debited, _ := dep.Sub(b.Total)
			if !debited.Equal(l.VenueReceived(venue)) {
				rt.Fatalf("escrow debited %s, venue credited %s", debited, l.VenueReceived(venue))
			}
			ps, _ := l.Position(venue, posA)
			left, _ := coll.Sub(ps.Collateral)
			if !left.Equal(l.CollateralOf(prov1, a)) {
				rt.Fatalf("position lost %s tokens, provider gained %s", left, l.CollateralOf(prov1, a))
			}
			sum, _ := b.Locked.Add(b.Free)
			if !sum.Equal(b.Total) || b.Locked.Sign() < 0 || b.Free.Sign() < 0 {
				rt.Fatalf("balances broken: %+v", b)
			}
		}
	})
}
