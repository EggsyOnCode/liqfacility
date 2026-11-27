package facility_test

import (
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func TestNFR_11_NewRejectsIncompleteDepsAndConfig(t *testing.T) {
	r := apptest.NewRig(t)
	if _, err := facility.New(r.Deps(), r.Cfg); err != nil {
		t.Fatalf("a complete wiring must be accepted: %v", err)
	}
	depCases := map[string]func(d *facility.Deps){
		"uow":        func(d *facility.Deps) { d.UoW = nil },
		"settlement": func(d *facility.Deps) { d.Settlement = nil },
		"venue":      func(d *facility.Deps) { d.Venue = nil },
		"prices":     func(d *facility.Deps) { d.Prices = nil },
		"calendar":   func(d *facility.Deps) { d.Calendar = nil },
		"halts":      func(d *facility.Deps) { d.Halts = nil },
		"assets":     func(d *facility.Deps) { d.Assets = nil },
		"clock":      func(d *facility.Deps) { d.Clock = nil },
		"ids":        func(d *facility.Deps) { d.IDs = nil },
		"sequences":  func(d *facility.Deps) { d.Sequences = nil },
	}
	for name, mut := range depCases {
		t.Run("missing "+name, func(t *testing.T) {
			d := r.Deps()
			mut(&d)
			_, err := facility.New(d, r.Cfg)
			apptest.WantErr(t, err, shared.ErrInvalidValue)
		})
	}
	cfgCases := map[string]func(c *facility.Config){
		"location":           func(c *facility.Config) { c.Location = nil },
		"reservation ttl":    func(c *facility.Config) { c.ReservationTTL = 0 },
		"max window":         func(c *facility.Config) { c.MaxWindow = 0 },
		"lead time":          func(c *facility.Config) { c.LeadTime = -time.Second },
		"staleness":          func(c *facility.Config) { c.StalenessLimit = 0 },
		"auction duration":   func(c *facility.Config) { c.AuctionDuration = 0 },
		"indicative":         func(c *facility.Config) { c.IndicativeInterval = 0 },
		"conflict retries":   func(c *facility.Config) { c.MaxConflictRetries = -1 },
		"settlement retries": func(c *facility.Config) { c.SettlementMaxRetries = -1 },
		"validUntil margin":  func(c *facility.Config) { c.PhaseValidUntilMargin = 0 },
		"reconciliation":     func(c *facility.Config) { c.ReconciliationInterval = 0 },
	}
	for name, mut := range cfgCases {
		t.Run("bad "+name, func(t *testing.T) {
			c := r.Cfg
			mut(&c)
			_, err := facility.New(r.Deps(), c)
			apptest.WantErr(t, err, shared.ErrInvalidValue)
		})
	}
}

func TestD22_HandleIgnoresEventsNoContextConsumes(t *testing.T) {
	r := apptest.NewRig(t)
	meta, err := events.NewMeta("e-1", "prov-1", r.Now())
	apptest.NoErr(t, err)
	ev := events.EscrowDeposited{Meta: meta, ProviderID: "prov-1", Amount: apptest.M(t, "1"), Receipt: "r"}
	apptest.NoErr(t, r.F.Handle(r.Ctx, ev))
}

// ---- NFR-04 ----

func TestNFR_04_ConflictsAreRetriedUpToTheConfiguredCountThenFail(t *testing.T) {
	cmd := app.RegisterProvider{IdempotencyKey: "k", DisplayName: "Alpha", SettlementAddress: "0xA"}

	r := apptest.NewRig(t)
	r.UoW.ForceConflicts(3)
	id, err := r.F.Capacity.RegisterProvider(r.Ctx, cmd)
	if err != nil {
		t.Fatalf("three conflicts are retried and then succeed: %v", err)
	}
	if r.Count(events.NameProviderRegistered) != 1 {
		t.Fatalf("ProviderRegistered count = %d, want 1: a rolled back attempt leaves nothing", r.Count(events.NameProviderRegistered))
	}
	_ = r.Balance(id)

	r2 := apptest.NewRig(t)
	r2.UoW.ForceConflicts(4)
	_, err = r2.F.Capacity.RegisterProvider(r2.Ctx, cmd)
	apptest.WantErr(t, err, shared.ErrConflict)
	if got := r2.UoW.Calls(); got != 4 {
		t.Fatalf("UnitOfWork.Do calls = %d, want 1 + 3 retries = 4", got)
	}
	if r2.Count(events.NameProviderRegistered) != 0 {
		t.Fatal("a failed use case leaves no event")
	}
	// the failure was not recorded as the key's result: the same command works once the conflicts stop
	if _, err := r2.F.Capacity.RegisterProvider(r2.Ctx, cmd); err != nil {
		t.Fatalf("retrying after ErrConflict: %v", err)
	}
}

func TestNFR_04_MaxConflictRetriesIsConfigurable(t *testing.T) {
	r := apptest.NewRig(t, apptest.WithConfig(func(c *facility.Config) { c.MaxConflictRetries = 1 }))
	r.UoW.ForceConflicts(2)
	_, err := r.F.Capacity.RegisterProvider(r.Ctx, app.RegisterProvider{IdempotencyKey: "k", DisplayName: "A", SettlementAddress: "0xA"})
	apptest.WantErr(t, err, shared.ErrConflict)
	if got := r.UoW.Calls(); got != 2 {
		t.Fatalf("Do calls = %d, want 1 + 1 retry", got)
	}
}

func TestNFR_04_NonConflictErrorsAreNotRetried(t *testing.T) {
	r := apptest.NewRig(t)
	boom := fmt.Errorf("storage exploded")
	r.UoW.FailNext(boom)
	_, err := r.F.Capacity.RegisterProvider(r.Ctx, app.RegisterProvider{IdempotencyKey: "k", DisplayName: "A", SettlementAddress: "0xA"})
	if err == nil {
		t.Fatal("the error must be returned")
	}
	if got := r.UoW.Calls(); got != 1 {
		t.Fatalf("Do calls = %d, want 1: only ErrConflict is retried", got)
	}
}

func TestNFR_04_RetriedPostCommitmentLocksTheEscrowOnce(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.UoW.ForceConflicts(2)
	_, err := r.F.Capacity.PostCommitment(r.Ctx, r.CommitCmd("k", p, r.Asset, "10", 300))
	apptest.NoErr(t, err)
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement locked once", bal.Locked, "1164")
	apptest.WantMoney(t, "ledger locked once", r.Balance(p).Locked, "1164")
	if r.Count(events.NameCommitmentPosted) != 1 {
		t.Fatalf("CommitmentPosted count = %d", r.Count(events.NameCommitmentPosted))
	}
}

func TestNFR_04_RetriedDepositDoesNotDepositTwiceOnTheSettlementLayer(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "")
	r.UoW.ForceConflicts(2)
	err := r.F.Escrow.Deposit(r.Ctx, app.Deposit{IdempotencyKey: "d", ProviderID: p, Amount: apptest.M(t, "500")})
	apptest.NoErr(t, err)
	bal, err := r.Settle.Balances(r.Ctx, p)
	apptest.NoErr(t, err)
	apptest.WantMoney(t, "settlement total (D-50: compare Balances before retrying)", bal.Total, "500")
	apptest.WantMoney(t, "ledger total", r.Balance(p).Total, "500")
}

func TestNFR_04_RetriedSubmitCreatesOneRequestWithOneSequence(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.UoW.ForceConflicts(2)
	id, err := r.F.Liquidation.Submit(r.Ctx, r.SubmitCmd("k", apptest.Venue1, "pos-1", "5", 500))
	apptest.NoErr(t, err)
	if r.Count(events.NameLiquidationRequested) != 1 {
		t.Fatalf("LiquidationRequested count = %d", r.Count(events.NameLiquidationRequested))
	}
	views, err := r.F.Liquidation.FindByPosition(r.Ctx, apptest.Venue1, "pos-1")
	apptest.NoErr(t, err)
	if len(views) != 1 || views[0].RequestID != id {
		t.Fatalf("views = %+v", views)
	}
}

// ---- NFR-05 ----

func TestNFR_05_RepeatedCommandsReturnTheOriginalResultWithoutNewSideEffects(t *testing.T) {
	r := apptest.NewRig(t)
	reg := app.RegisterProvider{IdempotencyKey: "reg", DisplayName: "Alpha", SettlementAddress: "0xA"}
	p1, err := r.F.Capacity.RegisterProvider(r.Ctx, reg)
	apptest.NoErr(t, err)
	p1b, err := r.F.Capacity.RegisterProvider(r.Ctx, reg)
	apptest.NoErr(t, err)
	if p1 != p1b || r.Count(events.NameProviderRegistered) != 1 {
		t.Fatalf("RegisterProvider repeated: %s vs %s, %d events", p1, p1b, r.Count(events.NameProviderRegistered))
	}

	dep := app.Deposit{IdempotencyKey: "dep", ProviderID: p1, Amount: apptest.M(t, "5000")}
	apptest.NoErr(t, r.F.Escrow.Deposit(r.Ctx, dep))
	apptest.NoErr(t, r.F.Escrow.Deposit(r.Ctx, dep))
	apptest.WantMoney(t, "deposited once", r.Balance(p1).Total, "5000")
	if len(r.Settle.Of(apptest.KindDeposit)) != 1 {
		t.Fatalf("Settlement.Deposit calls = %d, want 1", len(r.Settle.Of(apptest.KindDeposit)))
	}
	diff := app.Deposit{IdempotencyKey: "dep", ProviderID: p1, Amount: apptest.M(t, "1")}
	apptest.NoErr(t, r.F.Escrow.Deposit(r.Ctx, diff)) // same key, other payload: the original result, no effect
	apptest.WantMoney(t, "still deposited once", r.Balance(p1).Total, "5000")

	wd := app.Withdraw{IdempotencyKey: "wd", ProviderID: p1, Amount: apptest.M(t, "100")}
	apptest.NoErr(t, r.F.Escrow.Withdraw(r.Ctx, wd))
	apptest.NoErr(t, r.F.Escrow.Withdraw(r.Ctx, wd))
	apptest.WantMoney(t, "withdrawn once", r.Balance(p1).Total, "4900")

	post := r.CommitCmd("post", p1, r.Asset, "10", 300)
	c1, err := r.F.Capacity.PostCommitment(r.Ctx, post)
	apptest.NoErr(t, err)
	c1b, err := r.F.Capacity.PostCommitment(r.Ctx, post)
	apptest.NoErr(t, err)
	if c1 != c1b || len(r.Settle.Of(apptest.KindLock)) != 1 || r.Count(events.NameCommitmentPosted) != 1 {
		t.Fatalf("PostCommitment repeated: %s vs %s, %d locks, %d events", c1, c1b, len(r.Settle.Of(apptest.KindLock)), r.Count(events.NameCommitmentPosted))
	}
	apptest.WantMoney(t, "locked once", r.Balance(p1).Locked, "1164")

	cancel := app.CancelCommitment{IdempotencyKey: "cancel", ProviderID: p1, Asset: r.Asset, CommitmentID: c1}
	apptest.NoErr(t, r.F.Capacity.CancelCommitment(r.Ctx, cancel))
	apptest.NoErr(t, r.F.Capacity.CancelCommitment(r.Ctx, cancel))
	if len(r.Settle.Of(apptest.KindUnlock)) != 1 || r.Count(events.NameCommitmentCancelled) != 1 {
		t.Fatalf("CancelCommitment repeated: %d unlocks, %d events", len(r.Settle.Of(apptest.KindUnlock)), r.Count(events.NameCommitmentCancelled))
	}
}

func TestNFR_05_RepeatedLiquidationAndBidCommandsReturnTheOriginalResult(t *testing.T) {
	r := apptest.NewRig(t)
	r.GoClosed()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.Position(apptest.Venue1, "pos-2", "100", "5000", 8500)
	liq := r.Provider(apptest.Liq1, "10000")
	sub := r.SubmitCmd("sub", apptest.Venue1, "pos-1", "10", 500)
	a, err := r.F.Liquidation.Submit(r.Ctx, sub)
	apptest.NoErr(t, err)
	a2, err := r.F.Liquidation.Submit(r.Ctx, sub)
	apptest.NoErr(t, err)
	if a != a2 || r.Count(events.NameLiquidationRequested) != 1 {
		t.Fatalf("Submit repeated: %s vs %s, %d events", a, a2, r.Count(events.NameLiquidationRequested))
	}
	seq := r.Status(a).Sequence
	b := r.MustSubmit(apptest.Venue1, "pos-2", "5", 500)
	if r.Status(b).Sequence.Cmp(seq) <= 0 {
		t.Fatal("a repeated Submit must not consume a sequence number")
	}

	cure := app.CureLiquidation{IdempotencyKey: "cure", VenueID: apptest.Venue1, RequestID: b}
	apptest.NoErr(t, r.F.Liquidation.Cure(r.Ctx, cure))
	apptest.NoErr(t, r.F.Liquidation.Cure(r.Ctx, cure)) // the original (nil) result, not ErrInvalidTransition
	if r.Count(events.NameLiquidationCured) != 1 {
		t.Fatalf("LiquidationCured count = %d", r.Count(events.NameLiquidationCured))
	}
	cancel := app.CancelLiquidation{IdempotencyKey: "cancel", VenueID: apptest.Venue1, RequestID: a, Reason: shared.CancelReasonVenueCancelled}
	apptest.NoErr(t, r.F.Liquidation.Cancel(r.Ctx, cancel))
	apptest.NoErr(t, r.F.Liquidation.Cancel(r.Ctx, cancel))
	if r.Count(events.NameLiquidationCancelled) != 1 {
		t.Fatalf("LiquidationCancelled count = %d", r.Count(events.NameLiquidationCancelled))
	}

	r.Position(apptest.Venue1, "pos-3", "100", "5000", 8500)
	r.MustSubmit(apptest.Venue1, "pos-3", "5", 500)
	r.TickAt(apptest.SunReopen)
	r.At(apptest.SunReopen.Add(time.Minute))
	bid := app.PlaceBid{IdempotencyKey: "bid", ProviderID: liq, Asset: r.Asset, LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "5")}
	b1, err := r.F.Auction.PlaceBid(r.Ctx, bid)
	apptest.NoErr(t, err)
	b2, err := r.F.Auction.PlaceBid(r.Ctx, bid)
	apptest.NoErr(t, err)
	if b1 != b2 || r.Count(events.NameBidPlaced) != 1 {
		t.Fatalf("PlaceBid repeated: %s vs %s, %d events", b1, b2, r.Count(events.NameBidPlaced))
	}
	apptest.WantMoney(t, "bid locked once", r.Balance(liq).Locked, "490")
}

func TestNFR_05_KeysAreScopedByCommandTypeAndFailuresAreNotRecorded(t *testing.T) {
	r := apptest.NewRig(t)
	// a failed command records nothing: the key is reusable once the cause is fixed
	err := r.F.Escrow.Deposit(r.Ctx, app.Deposit{IdempotencyKey: "k", ProviderID: apptest.Prov1, Amount: apptest.M(t, "10")})
	apptest.WantErr(t, err, shared.ErrNotFound)
	p := r.Provider(apptest.Prov1, "")
	apptest.NoErr(t, r.F.Escrow.Deposit(r.Ctx, app.Deposit{IdempotencyKey: "k", ProviderID: p, Amount: apptest.M(t, "10")}))
	apptest.WantMoney(t, "deposit after the failed attempt", r.Balance(p).Total, "10")
	// the same key on another command type is another key
	apptest.NoErr(t, r.F.Escrow.Withdraw(r.Ctx, app.Withdraw{IdempotencyKey: "k", ProviderID: p, Amount: apptest.M(t, "4")}))
	apptest.WantMoney(t, "withdraw with the same key as the deposit", r.Balance(p).Total, "6")
}

func TestNFR_05_ResultsSurviveARestart(t *testing.T) {
	r := apptest.NewRig(t)
	cmd := app.RegisterProvider{IdempotencyKey: "reg", DisplayName: "Alpha", SettlementAddress: "0xA"}
	a, err := r.F.Capacity.RegisterProvider(r.Ctx, cmd)
	apptest.NoErr(t, err)
	r.Restart()
	b, err := r.F.Capacity.RegisterProvider(r.Ctx, cmd)
	apptest.NoErr(t, err)
	if a != b || r.Count(events.NameProviderRegistered) != 1 {
		t.Fatalf("after a restart: %s vs %s, %d events", a, b, r.Count(events.NameProviderRegistered))
	}
}

// ---- end to end ----

// weekend runs a full stress weekend through the services and returns the rig.
func weekend(t *testing.T) (*apptest.Rig, []shared.ProviderID) {
	t.Helper()
	r := apptest.NewRig(t)
	p1 := r.Provider(apptest.Prov1, "100000")
	p2 := r.Provider(apptest.Prov2, "100000")
	liq := r.Provider(apptest.Liq1, "10000")
	r.Commit(p1, "4", 300)
	r.Commit(p2, "6", 500)
	r.GoClosed()
	for _, pos := range []string{"pos-1", "pos-2", "pos-3", "pos-4"} {
		r.Position(apptest.Venue1, pos, "100", "5000", 8500)
	}
	a := r.MustSubmit(apptest.Venue1, "pos-1", "6", 600)
	b := r.MustSubmit(apptest.Venue1, "pos-2", "8", 600) // 4 reserved, a child of 4 queued
	c := r.MustSubmit(apptest.Venue1, "pos-3", "5", 600)
	d := r.MustSubmit(apptest.Venue1, "pos-4", "3", 600)
	apptest.NoErr(t, r.F.Liquidation.Cure(r.Ctx, app.CureLiquidation{IdempotencyKey: "cure-d", VenueID: apptest.Venue1, RequestID: d}))
	r.SettleAll(1)
	r.WantState(a, shared.RequestStateFilled)
	r.WantState(b, shared.RequestStateFilled)
	r.WantState(c, shared.RequestStateQueued)
	r.TickAt(apptest.SunReopen)
	r.At(apptest.SunReopen.Add(time.Minute))
	if _, err := r.F.Auction.PlaceBid(r.Ctx, app.PlaceBid{IdempotencyKey: "bid", ProviderID: liq, Asset: r.Asset, LimitPrice: apptest.P(t, "98"), Quantity: apptest.Q(t, "5")}); err != nil {
		t.Fatalf("PlaceBid: %v", err)
	}
	r.TickAt(apptest.SunReopenEnd) // clears: the child of b (4) is filled before c (1 of 5)
	r.SettleAll(1)
	r.TickAt(apptest.MonOpen)
	r.TickAt(apptest.MonOpenEnd) // no more bids: the remainder returns to the venue
	r.TickAt(apptest.MonOpenEnd.Add(time.Hour))
	return r, []shared.ProviderID{p1, p2, liq}
}

func TestFR_LIQ_11_FullWeekendRunsFromReservationsToAuctionToReturn(t *testing.T) {
	r, provs := weekend(t)
	if r.Count(events.NameLiquidationReturnedToVenue) < 1 || r.Count(events.NameAuctionCleared) != 2 || r.Count(events.NameCommitmentExpired)+r.Count(events.NameCommitmentExhausted) < 2 {
		t.Fatalf("event counts: returned %d cleared %d ended commitments %d (%v)", r.Count(events.NameLiquidationReturnedToVenue), r.Count(events.NameAuctionCleared), r.Count(events.NameCommitmentExpired)+r.Count(events.NameCommitmentExhausted), r.Names())
	}
	rep, err := r.F.Escrow.Reconcile(r.Ctx)
	apptest.NoErr(t, err)
	if len(rep.Breaks) != 0 {
		t.Fatalf("reconciliation breaks after the weekend: %+v", rep.Breaks)
	}
	for _, p := range provs {
		apptest.WantMoney(t, string(p)+" locked after the weekend", r.Balance(p).Locked, "0")
	}
}

func TestNFR_02_TheSameWeekendProducesTheSameStateAndEvents(t *testing.T) {
	ra, _ := weekend(t)
	rb, _ := weekend(t)
	a, b := ra.Fingerprint(), rb.Fingerprint()
	if a != b {
		t.Fatalf("two runs of the same scenario differ:\n%s\n---\n%s", a, b)
	}
}

func TestNFR_06_EveryStateChangeIsInTheAppendOnlyEventLog(t *testing.T) {
	r := apptest.NewRig(t)
	p := r.Provider(apptest.Prov1, "100000")
	r.Commit(p, "10", 300)
	r.GoClosed()
	snapshot := func() []string {
		var out []string
		for _, e := range r.Store.Events() {
			out = append(out, e.EventID()+"|"+e.Name()+"|"+e.AggregateID())
		}
		return out
	}
	early := snapshot()
	r.Position(apptest.Venue1, "pos-1", "100", "5000", 8500)
	r.MustSubmit(apptest.Venue1, "pos-1", "10", 500)
	r.TickAt(apptest.WindowEnd.Add(time.Hour))
	late := snapshot()
	if len(late) <= len(early) {
		t.Fatal("the log must grow")
	}
	for i := range early {
		if early[i] != late[i] {
			t.Fatalf("event %d changed: %q became %q (the log is append-only)", i, early[i], late[i])
		}
	}
	seen := map[string]bool{}
	for i, e := range r.Store.Events() {
		if e.EventID() == "" || e.AggregateID() == "" {
			t.Fatalf("event %d (%s) has an empty ID or aggregate ID", i, e.Name())
		}
		if seen[e.EventID()] {
			t.Fatalf("duplicate event ID %q", e.EventID())
		}
		seen[e.EventID()] = true
		at := e.OccurredAt()
		if at.IsZero() || at.Location() != time.UTC || at.Before(apptest.Fri1500) || at.After(r.Now()) {
			t.Fatalf("event %d (%s) occurred at %v: events carry clock time, never wall time", i, e.Name(), at)
		}
	}
}

// ---- NFR-09 ----

func seedBook(t testing.TB, r *apptest.Rig, n int) {
	t.Helper()
	b, err := capacity.NewBook(r.Asset, capacity.Config{ReservationTTL: r.Cfg.ReservationTTL, MaxWindow: r.Cfg.MaxWindow, LeadTime: r.Cfg.LeadTime})
	apptest.NoErr(t, err)
	w := apptest.Window(t, apptest.WindowStart, apptest.WindowEnd)
	for i := 0; i < n; i++ {
		_, err := b.Post(capacity.CommitmentSpec{
			ID: shared.CommitmentID(fmt.Sprintf("seed-%05d", i)), Provider: "seed-provider", Window: w,
			Quantity: apptest.Q(t, "100"), Discount: apptest.BP(t, int64(1+i%500)), Fee: apptest.BP(t, 10), Locked: apptest.M(t, "1"),
		}, apptest.Fri1500)
		apptest.NoErr(t, err)
	}
	_, err = b.Activate(apptest.WindowStart, apptest.P(t, "100"))
	apptest.NoErr(t, err)
	apptest.NoErr(t, r.Store.Do(r.Ctx, func(tx ports.Tx) error { return tx.CapacityBooks().Save(r.Ctx, b, r.Asset, 0) }))
}

func nfr09Setup(t testing.TB, commitments, positions int) *apptest.Rig {
	t.Helper()
	r := apptest.NewRig(t)
	seedBook(t, r, commitments)
	r.GoClosed()
	for i := 0; i < positions; i++ {
		r.Position(apptest.Venue1, fmt.Sprintf("pos-%04d", i), "1000", "50000", 8500)
	}
	return r
}

func p99(samples []time.Duration) time.Duration {
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	idx := (len(samples)*99+99)/100 - 1
	return samples[idx]
}

func TestNFR_09_SubmitAndReserveP99UnderFiveMillisecondsAtTenThousandCommitments(t *testing.T) {
	const commitments, requests = 10000, 300
	r := nfr09Setup(t, commitments, requests)
	curve, err := r.F.Capacity.CapacityCurve(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	if len(curve.Tiers) == 0 {
		t.Fatal("the seeded book must offer capacity")
	}
	samples := make([]time.Duration, 0, requests)
	for i := 0; i < requests; i++ {
		cmd := r.SubmitCmd(fmt.Sprintf("perf-%04d", i), apptest.Venue1, fmt.Sprintf("pos-%04d", i), "1", 500)
		start := time.Now()
		id, err := r.F.Liquidation.Submit(r.Ctx, cmd)
		elapsed := time.Since(start)
		apptest.NoErr(t, err)
		samples = append(samples, elapsed)
		if got := r.State(id); got != shared.RequestStateSettling && got != shared.RequestStateReserved {
			t.Fatalf("request %d is %s, want an immediate reservation and fill decision", i, got)
		}
	}
	limit := 5 * time.Millisecond * raceSlowdown
	if got := p99(samples); got >= limit {
		t.Fatalf("Submit and Reserve p99 = %v at %d commitments, want < %v (NFR-09)", got, commitments, limit)
	}
}

func BenchmarkNFR_09_SubmitAndReserveAtTenThousandCommitments(b *testing.B) {
	r := nfr09Setup(b, 10000, b.N)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cmd := r.SubmitCmd(fmt.Sprintf("bench-%06d", i), apptest.Venue1, fmt.Sprintf("pos-%04d", i), "1", 500)
		if _, err := r.F.Liquidation.Submit(r.Ctx, cmd); err != nil {
			b.Fatal(err)
		}
	}
}
