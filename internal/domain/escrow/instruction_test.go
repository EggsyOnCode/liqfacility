package escrow

import (
	"math/big"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func commitmentLeg(t testing.TB, fill, provider, commitment, q, p string) events.FillLeg {
	t.Helper()
	return events.FillLeg{
		FillID: shared.FillID(fill), RequestID: "req-1", ProviderID: pid(provider),
		CommitmentID: cid(commitment), ReservationID: "res-1", Quantity: qty(t, q), Price: price(t, p),
	}
}

func bidLeg(t testing.TB, fill, provider, bid, q, p string) events.FillLeg {
	t.Helper()
	return events.FillLeg{
		FillID: shared.FillID(fill), RequestID: "req-1", ProviderID: pid(provider),
		BidID: shared.BidID(bid), Quantity: qty(t, q), Price: price(t, p),
	}
}

func fillInput(t testing.TB, leg events.FillLeg) FillInput {
	t.Helper()
	return FillInput{
		VenueID: "venue-ref", PositionID: "0x00000000000000000000000000000000000000aa", Asset: asset(t),
		Leg: leg, ReferencePrice: price(t, "100"), MaxDiscount: bp(t, 500),
	}
}

func TestFR_ESC_03_CommitmentFillProducesOneInstructionDrawingOnTheCommitmentLock(t *testing.T) {
	in := fillInput(t, commitmentLeg(t, "fill-1", "prov-1", "c-1", "10", "95.123456"))
	ins, err := InstructionForFill(in)
	if err != nil {
		t.Fatal(err)
	}
	if ins.FillID != "fill-1" || ins.VenueID != "venue-ref" || ins.PositionID != in.PositionID || ins.Asset != in.Asset {
		t.Fatalf("routing fields = %+v", ins)
	}
	if ins.ProviderID != pid("prov-1") {
		t.Fatalf("provider = %s", ins.ProviderID)
	}
	if ins.Lock != cref("c-1") {
		t.Fatalf("lock = %+v, want commitment c-1", ins.Lock)
	}
	if !ins.Quantity.Equal(qty(t, "10")) || !ins.Price.Equal(price(t, "95.123456")) {
		t.Fatalf("quantity/price = %s %s", ins.Quantity, ins.Price)
	}
	eqMoney(t, "Proceeds", ins.Proceeds, "951.23456")
	if !ins.ReferencePrice.Equal(price(t, "100")) || !ins.MaxDiscount.Equal(bp(t, 500)) {
		t.Fatalf("reference/max discount = %s %v", ins.ReferencePrice, ins.MaxDiscount)
	}
}

func TestD55_AuctionFillDrawsOnTheBidLock(t *testing.T) {
	ins, err := InstructionForFill(fillInput(t, bidLeg(t, "fill-2", "liq-9", "bid-4", "2", "90")))
	if err != nil {
		t.Fatal(err)
	}
	if ins.Lock != bref("bid-4") || ins.ProviderID != pid("liq-9") {
		t.Fatalf("lock/provider = %+v %s", ins.Lock, ins.ProviderID)
	}
	eqMoney(t, "Proceeds", ins.Proceeds, "180")
}

func TestD13_InstructionProceedsRoundDown(t *testing.T) {
	// 0.5 x 95.123457 = 47.5617285 -> 47.561728 (down).
	ins, err := InstructionForFill(fillInput(t, commitmentLeg(t, "fill-1", "prov-1", "c-1", "0.5", "95.123457")))
	if err != nil {
		t.Fatal(err)
	}
	eqMoney(t, "Proceeds", ins.Proceeds, "47.561728")
}

func TestD22_InstructionCarriesVenueAndFillIDsForRouting(t *testing.T) {
	in := fillInput(t, commitmentLeg(t, "fill-77", "prov-1", "c-1", "1", "100"))
	in.VenueID = "morpho-wsteth"
	ins, err := InstructionForFill(in)
	if err != nil {
		t.Fatal(err)
	}
	if ins.VenueID != "morpho-wsteth" || ins.FillID != "fill-77" {
		t.Fatalf("instruction = %+v", ins)
	}
}

func TestFR_ESC_03_InstructionIsDeterministic(t *testing.T) {
	in := fillInput(t, commitmentLeg(t, "fill-1", "prov-1", "c-1", "3.3", "99.99"))
	a, _ := InstructionForFill(in)
	b, _ := InstructionForFill(in)
	if a.FillID != b.FillID || a.Lock != b.Lock || !a.Proceeds.Equal(b.Proceeds) || !a.Quantity.Equal(b.Quantity) {
		t.Fatal("same input gave different instructions")
	}
}

func TestFR_ESC_03_InstructionRejectsInvalidInput(t *testing.T) {
	good := func() FillInput { return fillInput(t, commitmentLeg(t, "fill-1", "prov-1", "c-1", "1", "100")) }
	mut := map[string]func(*FillInput){
		"empty venue":        func(i *FillInput) { i.VenueID = "" },
		"empty position":     func(i *FillInput) { i.PositionID = "" },
		"invalid asset":      func(i *FillInput) { i.Asset = shared.AssetID{} },
		"empty fill id":      func(i *FillInput) { i.Leg.FillID = "" },
		"empty provider":     func(i *FillInput) { i.Leg.ProviderID = "" },
		"zero quantity":      func(i *FillInput) { i.Leg.Quantity = qty(t, "0") },
		"unset quantity":     func(i *FillInput) { i.Leg.Quantity = shared.Quantity{} },
		"unset price":        func(i *FillInput) { i.Leg.Price = shared.Price{} },
		"neither lock owner": func(i *FillInput) { i.Leg.CommitmentID = "" },
		"both lock owners":   func(i *FillInput) { i.Leg.BidID = "bid-1" },
	}
	for name, f := range mut {
		t.Run(name, func(t *testing.T) {
			in := good()
			f(&in)
			_, err := InstructionForFill(in)
			wantErr(t, err, shared.ErrInvalidValue)
		})
	}
}

func TestI7_InstructionConservesQuantityAndSizesProceedsExactly(t *testing.T) {
	// Tokens leaving the position equal tokens credited to the provider (one Quantity field), and the stablecoin
	// leg is quantity x price rounded down: proceeds <= exact < proceeds + 1 raw unit.
	for _, c := range []struct{ q, p string }{
		{"1", "100"}, {"0.000000000000000001", "1000"}, {"123456.789012345678901234", "0.000001"},
		{"7.777777777777777777", "33.333333"}, {"1000000", "999999.999999"},
	} {
		in := fillInput(t, commitmentLeg(t, "fill-1", "prov-1", "c-1", c.q, c.p))
		ins, err := InstructionForFill(in)
		if err != nil {
			t.Fatalf("%s x %s: %v", c.q, c.p, err)
		}
		if !ins.Quantity.Equal(in.Leg.Quantity) {
			t.Fatalf("quantity not conserved: %s vs %s", ins.Quantity, in.Leg.Quantity)
		}
		exact := new(big.Int).Mul(in.Leg.Quantity.Units(), in.Leg.Price.Micros())
		scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
		lo := new(big.Int).Mul(ins.Proceeds.Micros(), scale)
		hi := new(big.Int).Mul(new(big.Int).Add(ins.Proceeds.Micros(), big.NewInt(1)), scale)
		if lo.Cmp(exact) > 0 || hi.Cmp(exact) <= 0 {
			t.Fatalf("%s x %s: proceeds %s is not floor(quantity x price)", c.q, c.p, ins.Proceeds)
		}
	}
}
