package liquidation_test

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// D-106 (supersedes PROVISIONAL D-103(c) for this case): with restore sizing on, a position on a market whose
// discount cap leaves no room (cap >= 10000 - (LLTV - buffer)) is not left unsized: Submit returns ErrInvalidValue
// and creates nothing. LLTV 8500, buffer 500: T = 8000, so the cap must be below 2000 bp.
func capOf(cap int) func(*facility.Config) {
	return func(c *facility.Config) {
		sizingOn(c)
		c.DiscountCapBPByMarket = map[string]int{apptest.Venue1: cap}
	}
}

func TestD106_SubmitReturnsErrInvalidValueWhenTheMarketCapLeavesNoRoomForTheTarget(t *testing.T) {
	for _, cap := range []int{2000, 3000, 5000} {
		r, _ := weekend(t, apptest.WithConfig(capOf(cap)))
		r.Position(apptest.Venue1, "pos-d", "100", "8100", 8500)
		before := r.Mark()
		_, err := r.Submit(apptest.Venue1, "pos-d", "10", 500)
		apptest.WantErr(t, err, shared.ErrInvalidValue)
		if n := r.Count(events.NameLiquidationRequested); n != 0 {
			t.Fatalf("cap %d: LiquidationRequested = %d, want none for a rejected submission", cap, n)
		}
		r.WantNone(before, events.NameLiquidationRequested, events.NameLiquidationSettling)
	}
}

func TestD106_SubmitSizesNormallyOnTheLastCapThatLeavesRoom(t *testing.T) {
	r, _ := weekend(t, apptest.WithConfig(capOf(1999)))
	r.Position(apptest.Venue1, "pos-d", "100", "8100", 8500)
	r.MustSubmit(apptest.Venue1, "pos-d", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 || len(st[0].Legs) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantQty(t, "sized leg quantity", st[0].Legs[0].Quantity, "5.882352941176470589")
}

func TestD106_AnUnderwaterPositionOnAnInvalidMarketIsRejectedToo(t *testing.T) {
	r, _ := weekend(t, apptest.WithConfig(capOf(5000)))
	r.Position(apptest.Venue1, "pos-uw", "10", "1200", 8500)
	_, err := r.Submit(apptest.Venue1, "pos-uw", "10", 500)
	apptest.WantErr(t, err, shared.ErrInvalidValue)
}

func TestD106_RejectionIsRepeatableWithTheSameKey(t *testing.T) {
	r, _ := weekend(t, apptest.WithConfig(capOf(5000)))
	r.Position(apptest.Venue1, "pos-d", "100", "8100", 8500)
	cmd := r.SubmitCmd("k-d106", apptest.Venue1, "pos-d", "10", 500)
	for i := 0; i < 2; i++ {
		_, err := r.F.Liquidation.Submit(r.Ctx, cmd)
		apptest.WantErr(t, err, shared.ErrInvalidValue)
	}
}

func TestD106_WithSizingOffTheCapRuleDoesNotApply(t *testing.T) {
	// UnderwaterLTVBP zero: no restore sizing, the legacy D-28 sizing alone; the cap rule belongs to restore sizing.
	r, _ := weekend(t, apptest.WithConfig(func(c *facility.Config) { c.TargetBufferBP = 500 }))
	r.Position(apptest.Venue1, "pos-d", "100", "8100", 8500)
	r.MustSubmit(apptest.Venue1, "pos-d", "10", 500)
	st := apptest.Of[events.LiquidationSettling](r)
	if len(st) != 1 {
		t.Fatalf("LiquidationSettling = %+v", st)
	}
	apptest.WantQty(t, "unsized quantity", st[0].Legs[0].Quantity, "10")
}

func TestD106_AnotherMarketsCapDoesNotAffectThisOne(t *testing.T) {
	r, _ := weekend(t, apptest.WithConfig(func(c *facility.Config) {
		sizingOn(c)
		c.DiscountCapBPByMarket = map[string]int{apptest.Venue1: 1000, apptest.Venue2: 5000}
	}))
	r.Position(apptest.Venue1, "pos-d", "100", "8100", 8500)
	r.MustSubmit(apptest.Venue1, "pos-d", "10", 500)
	if n := r.Count(events.NameLiquidationSettling); n != 1 {
		t.Fatalf("LiquidationSettling = %d, want 1", n)
	}
}
