package watcher_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/watcher"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func wantCounts(t *testing.T, r *rig, cures, cancels int) {
	t.Helper()
	if c, x := r.svc.counts(); c != cures || x != cancels {
		t.Fatalf("%d Cure and %d Cancel calls, want %d and %d", c, x, cures, cancels)
	}
}

// ---- FR-LIQ-15: acting only after N confirmations ----

func TestFR_LIQ_15_ACuredEventIsActedOnOnlyAfterNConfirmations(t *testing.T) {
	defer unimpl(t)
	const n = 3
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateQueued))
	w := r.watcher(t, n)
	b := r.cure(t, vRef, posA) // Cured is emitted in block b
	for _, head := range []uint64{b, b + n - 1} {
		r.mineTo(t, head)
		noErr(t, w.Poll(ctx))
		wantCounts(t, r, 0, 0)
	}
	r.mineTo(t, b+n)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 1, 0)
	c := r.svc.cures[0]
	if c.VenueID != vRef || c.RequestID != "r-1" || c.IdempotencyKey == "" {
		t.Fatalf("Cure = %+v, want venue %s request r-1 and a key", c, vRef)
	}
	noErr(t, w.Poll(ctx)) // the same event is not handled twice
	wantCounts(t, r, 1, 0)
}

func TestFR_LIQ_15_TheDefaultNumberOfConfirmationsIsTen(t *testing.T) {
	defer unimpl(t)
	if watcher.DefaultConfirmations != 10 {
		t.Fatalf("DefaultConfirmations = %d, want 10 (Base)", watcher.DefaultConfirmations)
	}
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateQueued))
	w := r.watcher(t, 0) // zero means the default
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+9)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0)
	r.mineTo(t, b+10)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 1, 0)
}

func TestFR_LIQ_15_AnEventReorganisedOutBeforeNConfirmationsIsNeverActedOn(t *testing.T) {
	defer unimpl(t)
	const n = 4
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateQueued))
	w := r.watcher(t, n)
	var snap string
	if err := r.chain.RPC.CallContext(ctx, &snap, "evm_snapshot"); err != nil {
		t.Fatal(err)
	}
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+n-1)
	noErr(t, w.Poll(ctx))
	var ok bool
	if err := r.chain.RPC.CallContext(ctx, &ok, "evm_revert", snap); err != nil || !ok {
		t.Fatalf("evm_revert: %v %v", ok, err)
	}
	r.chain.Mine(t, n+5)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0)
}

func TestFR_LIQ_15_AnEventOfAnUnfollowedContractIsIgnored(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, vRef, vMor)
	r.open(t, vMor, posA)
	r.mark(t, vMor, posA)
	r.svc.set(vMor, posA, view("r-mor", vMor, posA, shared.RequestStateQueued))
	cfg := r.config(2)
	cfg.Venues = cfg.Venues[:1] // only vRef is followed
	w, err := watcher.New(cfg)
	noErr(t, err)
	b := r.cure(t, vMor, posA)
	r.mineTo(t, b+5)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0)
}

func TestFR_LIQ_15_EventsAreAttributedToTheVenueIDOfTheirContract(t *testing.T) {
	defer unimpl(t)
	r := newRig(t, vRef, vMor)
	for _, v := range []shared.VenueID{vRef, vMor} {
		r.open(t, v, posA)
		r.mark(t, v, posA)
		r.svc.set(v, posA, view("r-"+string(v), v, posA, shared.RequestStateQueued))
	}
	w := r.watcher(t, 2)
	b := r.cure(t, vMor, posA)
	r.mineTo(t, b+2)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 1, 0)
	if c := r.svc.cures[0]; c.VenueID != vMor || c.RequestID != "r-venue-morpho" {
		t.Fatalf("Cure = %+v, want the request of %s", c, vMor)
	}
}

func TestFR_LIQ_15_OnlyLiveRequestsAreCured(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA,
		view("pending", vRef, posA, shared.RequestStatePending),
		view("reserved", vRef, posA, shared.RequestStateReserved),
		view("queued", vRef, posA, shared.RequestStateQueued),
		view("auction", vRef, posA, shared.RequestStateInAuction),
		view("filled", vRef, posA, shared.RequestStateFilled),
		view("auctioned", vRef, posA, shared.RequestStateAuctioned),
		view("returned", vRef, posA, shared.RequestStateReturnedToVenue),
		view("cured", vRef, posA, shared.RequestStateCured),
		view("cancelled", vRef, posA, shared.RequestStateCancelled),
	)
	w := r.watcher(t, 1)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	noErr(t, w.Poll(ctx))
	if got := strings.Join(r.svc.order, ","); got != "cure:pending,cure:reserved,cure:queued,cure:auction" {
		t.Fatalf("calls = %s, want a Cure for each live request in order and none for final ones", got)
	}
}

func TestFR_LIQ_15_APositionWithoutRequestsCausesNoCommand(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	w := r.watcher(t, 1)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0)
}

func TestFR_LIQ_15_ALiquidationElsewhereCancelsWithLiquidatedElsewhere(t *testing.T) {
	defer unimpl(t)
	const n = 2
	r := newRig(t)
	r.open(t, vRef, posA) // unhealthy, not marked, phase Open (no publication): open-market liquidation is allowed
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStatePending), view("r-done", vRef, posA, shared.RequestStateFilled))
	w := r.watcher(t, n)
	r.f.Liquidate(t, vRef, r.a, posA, qty(t, "1"))
	b := r.head(t)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0)
	r.mineTo(t, b+n)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 1)
	c := r.svc.cancels[0]
	if c.VenueID != vRef || c.RequestID != "r-1" || c.Reason != shared.CancelReasonLiquidatedElsewhere || c.IdempotencyKey == "" {
		t.Fatalf("Cancel = %+v", c)
	}
}

func TestFR_LIQ_15_ARepayThatMakesAnUnmarkedPositionHealthyCures(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA) // not queue-marked: RefVenue emits no Cured, the position poll must see the repay
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStatePending))
	w := r.watcher(t, 1)
	b := r.cure(t, vRef, posA) // 5000 -> 4000 debt, capacity 4300: healthy
	r.mineTo(t, b+1)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 1, 0)
}

func TestFR_LIQ_15_ARepayThatLeavesThePositionUnhealthyDoesNotCure(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStatePending))
	w := r.watcher(t, 1)
	r.f.Repay(t, vRef, r.a, posA, money(t, "100")) // 5000 -> 4900, capacity 4300: still unhealthy
	r.chain.Mine(t, 3)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0)
}

func TestFR_LIQ_15_CommandsFollowTheOrderOfTheEvents(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	for _, p := range []shared.PositionID{posA, posB} {
		r.open(t, vRef, p)
		r.mark(t, vRef, p)
		r.svc.set(vRef, p, view("r-"+string(p[len(p)-2:]), vRef, p, shared.RequestStateQueued))
	}
	w := r.watcher(t, 1)
	r.cure(t, vRef, posB)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	noErr(t, w.Poll(ctx))
	if got := strings.Join(r.svc.order, ","); got != "cure:r-bb,cure:r-aa" {
		t.Fatalf("calls = %s, want chain order", got)
	}
}

// ---- D-26 / D-68: retries, restart safety ----

func TestD26_ASettlingRequestHoldsTheEventUntilItResolves(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateSettling))
	w := r.watcher(t, 1)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	_ = w.Poll(ctx) // may report that the event is held
	wantCounts(t, r, 0, 0)
	if blk, found, _ := r.cursor.Load(ctx); found && blk >= b {
		t.Fatalf("the cursor passed the held event: %d >= %d", blk, b)
	}
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateQueued)) // settlement failed, requeued at the head
	r.chain.Mine(t, 1)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 1, 0)
}

func TestD26_AnInvalidTransitionIsRetriedOnTheNextPassWithTheSameKey(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateInAuction))
	r.svc.errs = []error{shared.ErrInvalidTransition} // D-68: the auction cleared, not yet resolved
	w := r.watcher(t, 1)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	err := w.Poll(ctx)
	if !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("Poll = %v, want it to report ErrInvalidTransition", err)
	}
	if blk, found, _ := r.cursor.Load(ctx); found && blk >= b {
		t.Fatalf("the cursor passed the unhandled event: %d >= %d", blk, b)
	}
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 2, 0)
	if r.svc.cures[0].IdempotencyKey != r.svc.cures[1].IdempotencyKey || r.svc.cures[0].RequestID != r.svc.cures[1].RequestID {
		t.Fatalf("the retry used another command: %+v vs %+v", r.svc.cures[0], r.svc.cures[1])
	}
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 2, 0)
	if blk, found, _ := r.cursor.Load(ctx); !found || blk < b {
		t.Fatalf("the cursor = %d, %v after success, want >= %d", blk, found, b)
	}
}

func TestD26_AnyOtherErrorAlsoHoldsTheCursorAndIsReturned(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStatePending))
	boom := errors.New("boom")
	r.svc.errs = []error{boom}
	w := r.watcher(t, 1)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	if err := w.Poll(ctx); !errors.Is(err, boom) {
		t.Fatalf("Poll = %v, want boom", err)
	}
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 2, 0)
}

func TestD26_TheCursorIsPersistedAndARestartDoesNotRepeatCommands(t *testing.T) {
	defer unimpl(t)
	const n = 2
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.open(t, vRef, posB)
	r.mark(t, vRef, posB)
	r.svc.set(vRef, posA, view("r-a", vRef, posA, shared.RequestStateQueued))
	r.svc.set(vRef, posB, view("r-b", vRef, posB, shared.RequestStateQueued))
	path := filepath.Join(t.TempDir(), "cursor.json")
	cfg := r.config(n)
	cfg.Cursor = watcher.NewFileCursor(path)
	w1, err := watcher.New(cfg)
	noErr(t, err)
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+n)
	noErr(t, w1.Poll(ctx))
	wantCounts(t, r, 1, 0)
	blk, found, err := watcher.NewFileCursor(path).Load(ctx)
	noErr(t, err)
	if !found || blk != b {
		t.Fatalf("persisted cursor = %d, %v, want the confirmed head %d", blk, found, b)
	}
	// process restart: a new watcher over the same cursor file
	w2, err := watcher.New(cfg)
	noErr(t, err)
	noErr(t, w2.Poll(ctx))
	wantCounts(t, r, 1, 0)
	b2 := r.cure(t, vRef, posB)
	r.mineTo(t, b2+n)
	noErr(t, w2.Poll(ctx))
	wantCounts(t, r, 2, 0)
	if r.svc.cures[1].RequestID != "r-b" {
		t.Fatalf("second Cure = %+v", r.svc.cures[1])
	}
}

func TestD26_WithoutACursorTheFirstPassStartsAtStartBlock(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateQueued))
	b := r.cure(t, vRef, posA)
	r.chain.Mine(t, 3)
	cfg := r.config(1)
	cfg.StartBlock = b + 1
	w, err := watcher.New(cfg)
	noErr(t, err)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 0, 0) // the event is before StartBlock
	cfg.StartBlock = b
	cfg.Cursor = &memCursor{}
	w, err = watcher.New(cfg)
	noErr(t, err)
	noErr(t, w.Poll(ctx))
	wantCounts(t, r, 1, 0)
}

func TestNFR_02_TheCommandsAreAPureFunctionOfTheChainEvents(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	for _, p := range []shared.PositionID{posA, posB} {
		r.open(t, vRef, p)
		r.mark(t, vRef, p)
	}
	set := func(s *fakeLiq) {
		s.set(vRef, posA, view("r-a", vRef, posA, shared.RequestStateQueued))
		s.set(vRef, posB, view("r-b", vRef, posB, shared.RequestStateQueued))
	}
	r.cure(t, vRef, posA)
	b := r.cure(t, vRef, posB)
	r.mineTo(t, b+1)
	var keys [2][]string
	for i := range keys {
		svc := newFakeLiq()
		set(svc)
		cfg := r.config(1)
		cfg.Liquidation, cfg.Cursor = svc, &memCursor{}
		w, err := watcher.New(cfg)
		noErr(t, err)
		noErr(t, w.Poll(ctx))
		for _, c := range svc.cures {
			keys[i] = append(keys[i], string(c.RequestID)+"="+c.IdempotencyKey)
		}
	}
	if len(keys[0]) != 2 || strings.Join(keys[0], ";") != strings.Join(keys[1], ";") {
		t.Fatalf("two watchers issued different commands: %v vs %v", keys[0], keys[1])
	}
	if keys[0][0][strings.Index(keys[0][0], "=")+1:] == keys[0][1][strings.Index(keys[0][1], "=")+1:] {
		t.Fatal("two different commands share one idempotency key")
	}
}

func TestD26_RunPollsUntilTheContextIsDone(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	r.open(t, vRef, posA)
	r.mark(t, vRef, posA)
	r.svc.set(vRef, posA, view("r-1", vRef, posA, shared.RequestStateQueued))
	cfg := r.config(1)
	cfg.PollInterval = 20 * time.Millisecond
	w, err := watcher.New(cfg)
	noErr(t, err)
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				done <- errors.New("panic in Run")
			}
		}()
		done <- w.Run(runCtx)
	}()
	b := r.cure(t, vRef, posA)
	r.mineTo(t, b+1)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if c, _ := r.svc.counts(); c > 0 {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("Run ended early: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
	}
	if c, _ := r.svc.counts(); c != 1 {
		t.Fatalf("%d Cure calls from Run, want 1", c)
	}
	cancel()
	select {
	case err := <-done:
		noErr(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the context was cancelled")
	}
	if c, _ := r.svc.counts(); c != 1 {
		t.Fatalf("%d Cure calls after Run, want still 1", c)
	}
}

func TestD26_NewValidatesItsConfig(t *testing.T) {
	defer unimpl(t)
	r := newRig(t)
	good := r.config(1)
	for name, mut := range map[string]func(*watcher.Config){
		"nil client":      func(c *watcher.Config) { c.Client = nil },
		"nil liquidation": func(c *watcher.Config) { c.Liquidation = nil },
		"nil cursor":      func(c *watcher.Config) { c.Cursor = nil },
		"no venues":       func(c *watcher.Config) { c.Venues = nil },
		"blank venue id":  func(c *watcher.Config) { c.Venues = []watcher.Venue{{ID: "", RefVenue: good.Venues[0].RefVenue}} },
		"duplicate contract": func(c *watcher.Config) {
			c.Venues = []watcher.Venue{good.Venues[0], {ID: "other", RefVenue: good.Venues[0].RefVenue}}
		},
	} {
		cfg := good
		mut(&cfg)
		if _, err := watcher.New(cfg); !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("%s: error = %v, want ErrInvalidValue", name, err)
		}
	}
	// the same venue ID may own several contracts
	cfg := good
	cfg.Venues = []watcher.Venue{good.Venues[0], {ID: good.Venues[0].ID, RefVenue: common.HexToAddress("0x00000000000000000000000000000000000000d1")}}
	if _, err := watcher.New(cfg); err != nil {
		t.Fatalf("one venue ID with two contracts: %v", err)
	}
}

func TestD26_FileCursorRoundTripsAndSurvivesAReopen(t *testing.T) {
	defer unimpl(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "cursor")
	c := watcher.NewFileCursor(path)
	if _, found, err := c.Load(ctx); err != nil || found {
		t.Fatalf("Load of a missing file = %v, %v", found, err)
	}
	noErr(t, c.Save(ctx, 42))
	noErr(t, c.Save(ctx, 4_000_000_000)) // beyond 32 bits
	blk, found, err := watcher.NewFileCursor(path).Load(ctx)
	if err != nil || !found || blk != 4_000_000_000 {
		t.Fatalf("Load after reopen = %d, %v, %v", blk, found, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("%d files in the cursor directory, want only the cursor (atomic write leaves no temp file)", len(entries))
	}
}

func TestD26_FileCursorRejectsAMalformedFile(t *testing.T) {
	defer unimpl(t)
	path := filepath.Join(t.TempDir(), "cursor")
	if err := os.WriteFile(path, []byte("not a block number"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := watcher.NewFileCursor(path).Load(ctx)
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("Load of a malformed file = %v, want ErrInvalidValue", err)
	}
}
