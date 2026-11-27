package kit_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/apptest"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func newEnv(t *testing.T) (*kit.Env, *apptest.Rig) {
	t.Helper()
	r := apptest.NewRig(t)
	env, err := kit.NewEnv(r.Deps(), r.Cfg)
	apptest.NoErr(t, err)
	return env, r
}

func TestNFR_11_ConfigAndDepsValidationNamesTheProblem(t *testing.T) {
	r := apptest.NewRig(t)
	bad := map[string]func(c *kit.Config){
		"zone":      func(c *kit.Config) { c.Location = nil },
		"lead":      func(c *kit.Config) { c.LeadTime = -1 },
		"backoff":   func(c *kit.Config) { c.SettlementRetryBackoff = -1 },
		"retries":   func(c *kit.Config) { c.MaxConflictRetries = -1 },
		"stress":    func(c *kit.Config) { c.StressMarginBP = -1 },
		"cap":       func(c *kit.Config) { c.DefaultDiscountCapBP = -1 },
		"tiebreak":  func(c *kit.Config) { c.ShortfallTiebreak, c.EligibilitySlot = true, 0 },
		"staleness": func(c *kit.Config) { c.StalenessLimit = 0 },
	}
	for name, mut := range bad {
		c := r.Cfg
		mut(&c)
		apptest.WantErr(t, c.Validate(), shared.ErrInvalidValue)
		if _, err := kit.NewEnv(r.Deps(), c); err == nil {
			t.Fatalf("%s: NewEnv accepted the configuration", name)
		}
	}
	d := r.Deps()
	d.Clock = nil
	err := d.Validate()
	apptest.WantErr(t, err, shared.ErrInvalidValue)
	if !strings.Contains(err.Error(), "clock") {
		t.Fatalf("the error must name the missing port: %v", err)
	}
	if _, err := kit.NewEnv(d, r.Cfg); err == nil {
		t.Fatal("NewEnv accepted the missing clock")
	}
}

func TestNFR_04_DoRetriesConflictsButNotDeliveryErrors(t *testing.T) {
	env, r := newEnv(t)
	noop := func(ports.Tx) error { return nil }
	r.UoW.ForceConflicts(2)
	apptest.NoErr(t, env.Do(r.Ctx, noop))
	before := r.UoW.Calls()
	r.UoW.FailNext(errors.Join(kit.ErrDelivery, shared.ErrConflict))
	apptest.NoErr(t, env.Do(r.Ctx, noop))
	if got := r.UoW.Calls() - before; got != 1 {
		t.Fatalf("a delivery error that wraps a conflict was retried: %d calls", got)
	}
	r.UoW.ForceConflicts(10)
	apptest.WantErr(t, env.Do(r.Ctx, noop), shared.ErrConflict)
	if env.Now().Location() != time.UTC {
		t.Fatal("Env.Now must be UTC")
	}
}

func TestNFR_05_RecordAndLookupRoundTripAndReportBadData(t *testing.T) {
	env, r := newEnv(t)
	err := env.Do(r.Ctx, func(tx ports.Tx) error {
		if _, found, err := kit.Lookup[string](r.Ctx, tx, "scope", "k"); err != nil || found {
			t.Fatalf("empty store: found %v err %v", found, err)
		}
		if err := kit.Record(r.Ctx, tx, "scope", "k", "answer"); err != nil {
			return err
		}
		got, found, err := kit.Lookup[string](r.Ctx, tx, "scope", "k")
		if err != nil || !found || got != "answer" {
			t.Fatalf("lookup = %q %v %v", got, found, err)
		}
		if err := kit.Record(r.Ctx, tx, "scope", "bad", make(chan int)); err == nil {
			t.Fatal("a result that cannot be encoded must be reported")
		}
		if err := tx.Idempotency().Record(r.Ctx, "scope", "raw", []byte("{")); err != nil {
			return err
		}
		if _, _, err := kit.Lookup[string](r.Ctx, tx, "scope", "raw"); err == nil {
			t.Fatal("a stored result that cannot be decoded must be reported")
		}
		return nil
	})
	apptest.NoErr(t, err)
}

func TestD16_ReferenceAndStressPrice(t *testing.T) {
	env, r := newEnv(t)
	if _, err := env.Reference(r.Ctx, r.Asset2, r.Now()); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("no price: %v", err)
	}
	obs, err := env.Reference(r.Ctx, r.Asset, r.Now())
	apptest.NoErr(t, err)
	stress, err := env.StressPrice(r.Asset, obs.Price)
	apptest.NoErr(t, err)
	apptest.WantPrice(t, "stress price", stress, "120")
	r.PriceAt(r.Asset, "100", r.Now().Add(-61*time.Second))
	_, err = env.Reference(r.Ctx, r.Asset, r.Now())
	apptest.WantErr(t, err, shared.ErrStalePrice)
	// rounded up: 33.333333 x 1.2 = 39.9999996
	p, err := shared.ParsePrice("33.333333")
	apptest.NoErr(t, err)
	stress, err = env.StressPrice(r.Asset, p)
	apptest.NoErr(t, err)
	apptest.WantPrice(t, "rounded up", stress, "40")
}

func TestD52_PhaseOfIsOpenUntilTheSchedulerPublishedOne(t *testing.T) {
	env, r := newEnv(t)
	phase := func() shared.MarketPhase {
		var p shared.MarketPhase
		apptest.NoErr(t, env.UoW.Do(r.Ctx, func(tx ports.Tx) error {
			var err error
			p, err = kit.PhaseOf(r.Ctx, tx, r.Asset)
			return err
		}))
		return p
	}
	if phase() != shared.MarketPhaseOpen {
		t.Fatal("an asset the scheduler never ticked is Open")
	}
	r.GoClosed()
	if phase() != shared.MarketPhaseClosed {
		t.Fatal("the published phase is read back")
	}
	apptest.NoErr(t, env.InUniverse(r.Ctx, r.Asset))
	apptest.WantErr(t, env.InUniverse(r.Ctx, r.Asset2), shared.ErrNotFound)
}

func TestFR_LIQ_03_SyncQueueFollowsTheStatesOfTheRequests(t *testing.T) {
	env, r := newEnv(t)
	req, _, err := liquidation.NewRequest(liquidation.NewRequestParams{
		ID: "req-1", Venue: apptest.Venue1, Position: "pos-1", Asset: r.Asset, Quantity: apptest.Q(t, "5"),
		MaxDiscount: apptest.BP(t, 500), EligibleAt: r.Now(), Sequence: mustSeq(t), HealthFactor: apptest.BP(t, 9000),
		EstimatedShortfall: shared.ZeroMoney(), Phase: shared.MarketPhaseClosed,
	}, r.IDs, r.Now())
	apptest.NoErr(t, err)
	q, ver, err := func() (*liquidation.Queue, uint64, error) {
		var q *liquidation.Queue
		var v uint64
		err := env.UoW.Do(r.Ctx, func(tx ports.Tx) error {
			var err error
			q, v, err = kit.LoadQueue(r.Ctx, tx, env.Cfg, r.Asset)
			return err
		})
		return q, v, err
	}()
	apptest.NoErr(t, err)
	if ver != 0 || q.Len() != 0 {
		t.Fatalf("a new queue is empty at version 0: %d %d", q.Len(), ver)
	}
	apptest.NoErr(t, kit.SyncQueue(q, nil, req)) // Pending: not queued
	if q.Len() != 0 {
		t.Fatal("a pending request is not in the queue")
	}
	_, err = req.Queue(events.QueueReasonNoCapacity, shared.MarketPhaseClosed, r.Now())
	apptest.NoErr(t, err)
	apptest.NoErr(t, kit.SyncQueue(q, req))
	apptest.NoErr(t, kit.SyncQueue(q, req)) // idempotent
	if q.Len() != 1 {
		t.Fatalf("queue length = %d", q.Len())
	}
	_, err = req.Cure(false, r.Now())
	apptest.NoErr(t, err)
	apptest.NoErr(t, kit.SyncQueue(q, req))
	if q.Len() != 0 {
		t.Fatal("a cured request leaves the queue")
	}
	if _, ok := kit.First[events.LiquidationQueued](nil); ok {
		t.Fatal("no event, no match")
	}
}

func mustSeq(t *testing.T) shared.Sequence {
	t.Helper()
	s, err := shared.NewSequence(1)
	apptest.NoErr(t, err)
	return s
}
