package liquidation_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func sizingOn(c *facility.Config) {
	c.TargetBufferBP = 500
	c.UnderwaterLTVBP = 10000
	// D-106: the market's discount cap must leave T < 1 - d (LLTV 8500, buffer 500: cap below 2000 bp).
	c.DiscountCapBPByMarket = map[string]int{apptest.Venue1: 1000}
}

// A position of 100 tokens with debt 8100 is at 81% at the reference price 100; its LLTV is 85%, so the target is 80%.
// The fill price is 97 (the commitment's 300 bp). q = (8100 - 0.8*100*100) / (97 - 0.8*100) = 100/17 tokens, rounded up.
func TestFR_LIQ_16_AppSizesTheFillToRestoreLLTVMinusTheBuffer(t *testing.T) {
	r, _ := weekend(t, apptest.WithConfig(sizingOn))
	r.Position(apptest.Venue1, "pos-s", "100", "8100", 8500)
	id := r.MustSubmit(apptest.Venue1, "pos-s", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || len(st[0].Legs) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantQty(t, "sized leg quantity", st[0].Legs[0].Quantity, "5.882352941176470589")
	apptest.WantPrice(t, "leg price", st[0].Legs[0].Price, "97")
	if !st[0].DebtCapped {
		t.Error("a sized-down fill is reported like a debt-capped one so the capacity book releases the unused tokens")
	}
	apptest.WantQty(t, "unsold quantity", st[0].UnsoldQuantity, "4.117647058823529411")
	r.Tick()
	r.WantState(id, shared.RequestStateFilled)
	filled := apptest.Of[events.LiquidationFilled](r)
	if len(filled) != 1 {
		t.Fatalf("LiquidationFilled = %+v", filled)
	}
	apptest.WantMoney(t, "proceeds", filled[0].Proceeds, "570.588235") // floor(5.882352941176470589 * 97)
}

func TestFR_LIQ_16_AppSellsEverythingWhenUnderwater(t *testing.T) {
	r, _ := weekend(t, apptest.WithConfig(sizingOn))
	r.Position(apptest.Venue1, "pos-uw", "10", "1200", 9000) // 120% LTV at 100
	r.MustSubmit(apptest.Venue1, "pos-uw", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantQty(t, "quantity", st[0].Legs[0].Quantity, "10")
	if !st[0].Underwater {
		t.Error("Underwater = false")
	}
}

func TestFR_LIQ_16_AppUsesTheConfiguredBuffer(t *testing.T) {
	// Buffer 0: target = LLTV 85%: q = (8700 - 0.85*10000) / (97 - 85) = 200 / 12 = 16.67 > 10 requested: the legs stay at 10.
	// Buffer 1000: target 75%: q = (8100 - 7500) / (97 - 75) = 27.27 > 10: the legs stay at 10.
	// Buffer 500 on a 81.4% position: q = (8140 - 8000) / 17 = 8.235294117647058824 tokens.
	r, _ := weekend(t, apptest.WithConfig(sizingOn))
	r.Position(apptest.Venue1, "pos-b", "100", "8140", 8500)
	r.MustSubmit(apptest.Venue1, "pos-b", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantQty(t, "buffer 500", st[0].Legs[0].Quantity, "8.235294117647058824")

	r2, _ := weekend(t, apptest.WithConfig(func(c *facility.Config) { sizingOn(c); c.TargetBufferBP = 1000 }))
	r2.Position(apptest.Venue1, "pos-b", "100", "8140", 8500)
	r2.MustSubmit(apptest.Venue1, "pos-b", "10", 500)
	st2 := apptest.Of[events.LiquidationSettling](r2)
	if len(st2) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st2)
	}
	// Target 75%: q = (8140 - 7500) / 22 = 29.09 > 10 requested: the whole request is sold.
	apptest.WantQty(t, "buffer 1000", st2[0].Legs[0].Quantity, "10")
}

func TestFR_LIQ_16_HealthyRigPositionsAreServedUnsized(t *testing.T) {
	// LTV 50% is already below the 80% target: the legacy rig positions keep filling the requested 10 tokens.
	r, _ := weekend(t, apptest.WithConfig(sizingOn))
	r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantQty(t, "quantity", st[0].Legs[0].Quantity, "10")
	if st[0].DebtCapped {
		t.Error("DebtCapped = true on an unsized fill")
	}
}
