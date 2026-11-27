package capacity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var errBoom = errors.New("boom: injected after the lock")

func TestFR_COM_01_RegisterProviderReturnsIDRaisesEventAndRegistersSettlement(t *testing.T) {
	r := apptest.NewRig(t)
	id, err := r.F.Capacity.RegisterProvider(r.Ctx, app.RegisterProvider{IdempotencyKey: "k1", DisplayName: "Alpha Capital", SettlementAddress: "0xAlpha"})
	apptest.NoErr(t, err)
	if !id.IsValid() {
		t.Fatal("provider ID must be valid")
	}
	evs := apptest.Of[events.ProviderRegistered](r)
	if len(evs) != 1 {
		t.Fatalf("ProviderRegistered events = %d, want 1", len(evs))
	}
	if evs[0].ProviderID != id || evs[0].DisplayName != "Alpha Capital" || evs[0].SettlementAddress != "0xAlpha" {
		t.Fatalf("event payload = %+v", evs[0])
	}
	if evs[0].AggregateID() != id.String() {
		t.Fatalf("aggregate ID = %q, want the provider ID", evs[0].AggregateID())
	}
	regs := r.Settle.Of(apptest.KindRegister)
	if len(regs) != 1 || regs[0].Provider != id || regs[0].Address != "0xAlpha" {
		t.Fatalf("Settlement.RegisterProvider calls = %+v (D-64)", regs)
	}
	b := r.Balance(id)
	apptest.WantMoney(t, "total", b.Total, "0")
	apptest.WantMoney(t, "locked", b.Locked, "0")
	apptest.WantMoney(t, "free", b.Free, "0")
	apptest.WantMoney(t, "accrued fees", b.AccruedFees, "0")
}

func TestFR_COM_01_RegisterProviderDistinctProvidersGetDistinctIDs(t *testing.T) {
	r := apptest.NewRig(t)
	a := r.Provider("a", "")
	b := r.Provider("b", "")
	if a == b {
		t.Fatalf("two providers share ID %s", a)
	}
}

func TestFR_COM_01_RegisterProviderRejectsBlankInput(t *testing.T) {
	for name, cmd := range map[string]app.RegisterProvider{
		"blank name":    {IdempotencyKey: "k", DisplayName: "", SettlementAddress: "0x1"},
		"blank address": {IdempotencyKey: "k", DisplayName: "X", SettlementAddress: ""},
		"blank key":     {IdempotencyKey: "", DisplayName: "X", SettlementAddress: "0x1"},
	} {
		t.Run(name, func(t *testing.T) {
			r := apptest.NewRig(t)
			_, err := r.F.Capacity.RegisterProvider(r.Ctx, cmd)
			apptest.WantErr(t, err, shared.ErrInvalidValue)
			if n := len(r.Settle.Calls()); n != 0 {
				t.Fatalf("settlement calls = %d, want 0", n)
			}
			if n := len(r.Store.Events()); n != 0 {
				t.Fatalf("events = %d, want 0", n)
			}
		})
	}
}

func TestFR_COM_02_PostCommitmentValidation(t *testing.T) {
	zeroQty := shared.ZeroQuantity()
	cases := []struct {
		name   string
		mutate func(r *apptest.Rig, c *app.PostCommitment)
		want   error
	}{
		{"zero quantity", func(_ *apptest.Rig, c *app.PostCommitment) { c.Quantity = zeroQty }, shared.ErrInvalidValue},
		{"discount zero", func(r *apptest.Rig, c *app.PostCommitment) { c.Discount = apptest.BP(r.TB, 0) }, shared.ErrInvalidValue},
		{"discount above 5000", func(r *apptest.Rig, c *app.PostCommitment) { c.Discount = apptest.BP(r.TB, 5001) }, shared.ErrInvalidValue},
		{"window longer than the maximum", func(r *apptest.Rig, c *app.PostCommitment) {
			c.Window = apptest.Window(r.TB, apptest.WindowStart, apptest.WindowStart.Add(72*time.Hour+time.Second))
		}, shared.ErrInvalidValue},
		{"lead time one second short", func(r *apptest.Rig, c *app.PostCommitment) {
			c.Window = apptest.Window(r.TB, r.Now().Add(time.Hour-time.Second), apptest.WindowEnd)
		}, shared.ErrInvalidValue},
		{"window already started", func(r *apptest.Rig, c *app.PostCommitment) {
			c.Window = apptest.Window(r.TB, r.Now().Add(-time.Minute), apptest.WindowEnd)
		}, shared.ErrInvalidValue},
		{"unknown asset", func(r *apptest.Rig, c *app.PostCommitment) { c.Asset = apptest.MustAsset(r.TB, "AAPLx") }, shared.ErrNotFound},
		{"unregistered provider", func(_ *apptest.Rig, c *app.PostCommitment) { c.ProviderID = "ghost" }, shared.ErrNotFound},
		{"blank key", func(_ *apptest.Rig, c *app.PostCommitment) { c.IdempotencyKey = "" }, shared.ErrInvalidValue},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := apptest.NewRig(t)
			p := r.Provider(apptest.Prov1, "100000")
			cmd := r.CommitCmd("k1", p, r.Asset, "10", 300)
			tc.mutate(r, &cmd)
			mark := r.Mark()
			_, err := r.F.Capacity.PostCommitment(r.Ctx, cmd)
			apptest.WantErr(t, err, tc.want)
			if n := len(r.Settle.Of(apptest.KindLock)); n != 0 {
				t.Fatalf("Settlement.Lock calls = %d, want 0: validation runs before the lock", n)
			}
			r.WantNone(mark, events.NameCommitmentPosted)
			apptest.WantMoney(t, "locked", r.Balance(p).Locked, "0")
		})
	}
}

func TestFR_COM_02_PostCommitmentAcceptsExactLeadTimeAndMaximumWindow(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	cmd := r.CommitCmd("k1", p, r.Asset, "10", 5000)
	cmd.Window = apptest.Window(t, r.Now().Add(time.Hour), r.Now().Add(time.Hour+72*time.Hour))
	if _, err := r.F.Capacity.PostCommitment(r.Ctx, cmd); err != nil {
		t.Fatalf("exact lead time and maximum window must be accepted: %v", err)
	}
	cmd = r.CommitCmd("k2", p, r.Asset, "10", 1)
	if _, err := r.F.Capacity.PostCommitment(r.Ctx, cmd); err != nil {
		t.Fatalf("discount of 1 bp must be accepted: %v", err)
	}
}

func TestFR_COM_03_PostCommitmentLocksStressRequirementAndRaisesCommitmentPosted(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300))
	apptest.NoErr(t, err)
	// stress price 100 x 1.20 = 120; discounted at 300 bp = 116.4; x 10 = 1164.
	b := r.Balance(p)
	apptest.WantMoney(t, "locked", b.Locked, "1164")
	apptest.WantMoney(t, "free", b.Free, "98836")
	apptest.WantMoney(t, "total", b.Total, "100000")
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement locked", bal.Locked, "1164")
	posted := apptest.Of[events.CommitmentPosted](r)
	if len(posted) != 1 || posted[0].CommitmentID != id || posted[0].ProviderID != p || posted[0].Asset != r.Asset {
		t.Fatalf("CommitmentPosted = %+v", posted)
	}
	apptest.WantMoney(t, "event locked", posted[0].Locked, "1164")
	apptest.WantQty(t, "event quantity", posted[0].Quantity, "10")
	if posted[0].Discount != apptest.BP(t, 300) || posted[0].Fee != apptest.BP(t, 10) {
		t.Fatalf("event discount/fee = %v/%v", posted[0].Discount, posted[0].Fee)
	}
}

func TestI3_PostCommitmentAcceptedOnlyIfFreeEscrowCoversStressRequirement(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "1163.999999")
	mark := r.Mark()
	_, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300))
	apptest.WantErr(t, err, shared.ErrInsufficientEscrow)
	r.WantNone(mark, events.NameCommitmentPosted)
	apptest.WantMoney(t, "locked", r.Balance(p).Locked, "0")
	r.Deposit(p, "0.000001") // free is now exactly the requirement
	if _, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k2", p, r.Asset, "10", 300)); err != nil {
		t.Fatalf("free escrow equal to the requirement must be accepted: %v", err)
	}
	apptest.WantMoney(t, "free", r.Balance(p).Free, "0")
}

func TestI3_PostCommitmentCountsAlreadyLockedEscrowAgainstFree(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "2000")
	r.Commit(p, "10", 300) // locks 1164, free 836
	_, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k2", p, r.Asset, "10", 300))
	apptest.WantErr(t, err, shared.ErrInsufficientEscrow)
}

func TestI3_PostCommitmentRejectedWhenSettlementHasLessFreeThanTheLedger(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "2000")
	// A withdrawal made on the settlement layer behind the facility's back (D-24):
	// the lock ledger still shows 2000, the settlement layer 1000.
	_, err := r.Ledger.Withdraw(r.Ctx, p, apptest.M(t, "1000"))
	apptest.NoErr(t, err)
	_, err = r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300))
	apptest.WantErr(t, err, shared.ErrInsufficientEscrow)
	r.WantNone(0, events.NameCommitmentPosted)
}

func TestD16_PostCommitmentUsesPerAssetStressMargin(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithConfig(func(c *facility.Config) {
		c.StressMarginBPByAsset = map[string]int{"TSLAx": 5000}
	}))
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	// 100 x 1.50 = 150; discounted 300 bp = 145.5; x 10 = 1455.
	apptest.WantMoney(t, "locked", r.Balance(p).Locked, "1455")
}

func TestD16_PostCommitmentStressPriceFollowsTheLatestObservation(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Price(r.Asset, "50")
	r.Commit(p, "10", 300)
	// 50 x 1.20 = 60; discounted 300 bp = 58.2; x 10 = 582.
	apptest.WantMoney(t, "locked", r.Balance(p).Locked, "582")
}

func TestD16_PostCommitmentRejectsStalePrice(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.PriceAt(r.Asset, "100", r.Now().Add(-61*time.Second))
	_, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300))
	apptest.WantErr(t, err, shared.ErrStalePrice)
	if n := len(r.Settle.Of(apptest.KindLock)); n != 0 {
		t.Fatalf("Settlement.Lock calls = %d, want 0", n)
	}
	apptest.WantMoney(t, "locked", r.Balance(p).Locked, "0")
}

func TestD16_PostCommitmentAcceptsPriceExactlyAtTheStalenessLimit(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.PriceAt(r.Asset, "100", r.Now().Add(-60*time.Second))
	if _, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300)); err != nil {
		t.Fatalf("a price exactly 60s old is fresh: %v", err)
	}
}

func TestD16_PostCommitmentWithoutAnyPriceIsNotFound(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithSecondAsset())
	p := r.Provider(apptest.Prov1, "100000")
	cmd := r.CommitCmd("k1", p, r.Asset2, "10", 300)
	_, err := r.F.Capacity.PostCommitment(r.Ctx, cmd)
	apptest.WantErr(t, err, shared.ErrNotFound)
}

func TestFR_ESC_06_PostCommitmentLocksBeforeItPosts(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	before := r.Mark()
	id := r.Commit(p, "10", 300)
	locks := r.Settle.Of(apptest.KindLock)
	if len(locks) != 1 {
		t.Fatalf("Settlement.Lock calls = %d, want 1", len(locks))
	}
	l := locks[0]
	if l.InsideTx {
		t.Fatal("Settlement.Lock ran inside a transaction; it must run outside any Tx")
	}
	if l.Ref.Purpose != events.LockPurposeCommitment || l.Ref.ID != id.String() || l.Provider != p {
		t.Fatalf("lock = %+v, want commitment ref %s for %s (D-55)", l, id, p)
	}
	apptest.WantMoney(t, "lock amount", l.Amount, "1164")
	if l.Err != nil {
		t.Fatalf("lock error: %v", l.Err)
	}
	if posted := r.Index(events.NameCommitmentPosted, 0); posted < l.Events || posted < before {
		t.Fatalf("CommitmentPosted at log index %d, but the lock was made with %d events in the log: lock first, then post", posted, l.Events)
	}
}

func TestFR_ESC_06_FailureAfterTheLockUnlocksAsCompensation(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Settle.OnLock(func(ports.LockRef) { r.UoW.FailNext(errBoom) })
	mark := r.Mark()
	_, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300))
	if !errors.Is(err, errBoom) {
		t.Fatalf("error = %v, want the injected failure", err)
	}
	locks, unlocks := r.Settle.Of(apptest.KindLock), r.Settle.Of(apptest.KindUnlock)
	if len(locks) != 1 || len(unlocks) != 1 || unlocks[0].Ref != locks[0].Ref {
		t.Fatalf("locks %+v unlocks %+v: the use case must unlock the reference it locked", locks, unlocks)
	}
	if unlocks[0].InsideTx {
		t.Fatal("compensating Unlock ran inside a transaction")
	}
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement locked after compensation", bal.Locked, "0")
	apptest.WantMoney(t, "ledger locked", r.Balance(p).Locked, "0")
	r.WantNone(mark, events.NameCommitmentPosted)
}

func TestFR_ESC_06_FailedLockPostsNothingAndNeedsNoCompensation(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Settle.FailLocks(apptest.ErrSettlementDown)
	_, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k1", p, r.Asset, "10", 300))
	apptest.WantErr(t, err, apptest.ErrSettlementDown)
	if n := len(r.Settle.Of(apptest.KindUnlock)); n != 0 {
		t.Fatalf("Unlock calls = %d, want 0 when the lock itself failed", n)
	}
	r.WantNone(0, events.NameCommitmentPosted)
}

func TestFR_COM_04_CancelBeforeWindowStartUnlocksEscrow(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	mark := r.Mark()
	err := r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c1", ProviderID: p, Asset: r.Asset, CommitmentID: id})
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "locked", r.Balance(p).Locked, "0")
	apptest.WantMoney(t, "free", r.Balance(p).Free, "100000")
	unlocks := r.Settle.Of(apptest.KindUnlock)
	if len(unlocks) != 1 || unlocks[0].Ref.ID != id.String() || unlocks[0].Ref.Purpose != events.LockPurposeCommitment {
		t.Fatalf("unlocks = %+v", unlocks)
	}
	r.WantSubsequence(mark, events.NameCommitmentCancelled)
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, apptest.WindowStart)
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 0 {
		t.Fatalf("curve after cancel = %+v", cur.Tiers)
	}
}

func TestFR_COM_04_CancelAfterWindowStartIsWindowBinding(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	r.GoClosed()
	mark := r.Mark()
	err := r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c1", ProviderID: p, Asset: r.Asset, CommitmentID: id})
	apptest.WantErr(t, err, shared.ErrWindowBinding)
	apptest.WantMoney(t, "locked", r.Balance(p).Locked, "1164")
	r.WantNone(mark, events.NameCommitmentCancelled)
	if n := len(r.Settle.Of(apptest.KindUnlock)); n != 0 {
		t.Fatalf("Unlock calls = %d, want 0", n)
	}
}

func TestI2_CancelAtTheWindowStartInstantIsWindowBindingEvenBeforeActivation(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	r.At(apptest.WindowStart) // the scheduler has not ticked: the commitment is still Posted
	err := r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c1", ProviderID: p, Asset: r.Asset, CommitmentID: id})
	apptest.WantErr(t, err, shared.ErrWindowBinding)
}

func TestNFR_07_CancelCommitmentOfAnotherProviderIsNotFound(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	id := r.Commit(p1, "10", 300)
	err := r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c1", ProviderID: p2, Asset: r.Asset, CommitmentID: id})
	apptest.WantErr(t, err, shared.ErrNotFound)
	apptest.WantMoney(t, "owner locked", r.Balance(p1).Locked, "1164")
}

func TestFR_COM_04_CancelUnknownCommitmentOrAssetIsNotFound(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	err := r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c1", ProviderID: p, Asset: r.Asset, CommitmentID: "nope"})
	apptest.WantErr(t, err, shared.ErrNotFound)
	err = r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c2", ProviderID: p, Asset: apptest.MustAsset(t, "AAPLx"), CommitmentID: "nope"})
	apptest.WantErr(t, err, shared.ErrNotFound)
}

func TestFR_COM_05_AddedCapacityJoinsTheBookUnderPricePriority(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	// during the weekend the provider adds a cheaper commitment starting in two hours
	start := r.Now().Add(2 * time.Hour)
	cmd := r.CommitCmd("add", p, r.Asset, "5", 100)
	cmd.Window = apptest.Window(t, start, apptest.WindowEnd)
	_, err := r.F.Capacity.PostCommitment(r.Ctx, cmd)
	apptest.NoErr(t, err)
	r.At(start)
	r.Price(r.Asset, "100")
	r.Tick()
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 2 {
		t.Fatalf("tiers = %+v, want 2", cur.Tiers)
	}
	if cur.Tiers[0].Discount != apptest.BP(t, 100) || cur.Tiers[1].Discount != apptest.BP(t, 300) {
		t.Fatalf("tiers not ascending by discount: %+v", cur.Tiers)
	}
}

func TestFR_COM_09_CapacityCurveIsCumulativePerDiscountTier(t *testing.T) {
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	r.Commit(p1, "10", 300)
	r.Commit(p2, "4", 100)
	r.Commit(p2, "6", 300)
	r.GoClosed()
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	if cur.Asset != r.Asset || !cur.At.Equal(r.Now()) || cur.At.Location() != time.UTC {
		t.Fatalf("curve header = %v %v", cur.Asset, cur.At)
	}
	if len(cur.Tiers) != 2 {
		t.Fatalf("tiers = %+v, want 2", cur.Tiers)
	}
	apptest.WantQty(t, "tier 1 quantity", cur.Tiers[0].Quantity, "4")
	apptest.WantQty(t, "tier 1 cumulative", cur.Tiers[0].Cumulative, "4")
	apptest.WantQty(t, "tier 2 quantity", cur.Tiers[1].Quantity, "16")
	apptest.WantQty(t, "tier 2 cumulative", cur.Tiers[1].Cumulative, "20")
}

func TestFR_COM_09_CapacityCurveExcludesPostedAndExpiredCapacity(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 0 {
		t.Fatalf("a Posted commitment is not capacity yet: %+v", cur.Tiers)
	}
	r.GoClosed()
	cur, err = r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, apptest.WindowEnd)
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 0 {
		t.Fatalf("capacity at the window end instant must be gone: %+v", cur.Tiers)
	}
}

func TestFR_COM_09_CapacityCurveOfUnknownAssetIsNotFoundAndEmptyBookIsEmpty(t *testing.T) {
	r := apptest.NewRig(t)
	_, err := r.F.Capacity.CapacityCurve(r.Ctx, apptest.MustAsset(t, "AAPLx"), r.Now())
	apptest.WantErr(t, err, shared.ErrNotFound)
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 0 || cur.Asset != r.Asset {
		t.Fatalf("empty book curve = %+v", cur)
	}
}

func TestFR_COM_09_CapacityCurveShrinksByReservedCapacity(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.Price(r.Asset, "100")
	r.MustSubmit(apptest.Venue1, "pos-1", "4", 500)
	cur, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	if len(cur.Tiers) != 1 {
		t.Fatalf("tiers = %+v", cur.Tiers)
	}
	apptest.WantQty(t, "available", cur.Tiers[0].Cumulative, "6")
}

func TestFR_ESC_02_CommitmentLockIsHeldUntilCancelOrExpiry(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	id := r.Commit(p, "10", 300)
	apptest.WantMoney(t, "locked after post", r.Balance(p).Locked, "1164")
	apptest.NoErr(t, r.F.Capacity.CancelCommitment(r.Ctx, app.CancelCommitment{IdempotencyKey: "c", ProviderID: p, Asset: r.Asset, CommitmentID: id}))
	apptest.WantMoney(t, "locked after cancel", r.Balance(p).Locked, "0")
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement locked after cancel", bal.Locked, "0")
}
