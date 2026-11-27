package porttest

import (
	"errors"
	"sync/atomic"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/auction"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/escrow"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// repoOps adapts one repository to the generic optimistic-concurrency suite.
type repoOps[A any, K comparable] struct {
	// key returns the i-th distinct key.
	key func(i int) K
	// fresh builds a new aggregate for the key.
	fresh func(t *testing.T, k K) A
	// steps are successive behaviour calls, each changing print(a).
	steps []func(t *testing.T, a A)
	print func(a A) string
	load  func(tx ports.Tx, k K) (A, uint64, error)
	save  func(tx ports.Tx, a A, k K, expected uint64) error
}

// stored loads the key in its own transaction.
func stored[A any, K comparable](t *testing.T, s Store, o repoOps[A, K], k K) (A, uint64, error) {
	t.Helper()
	var a A
	var v uint64
	err := s.do(func(tx ports.Tx) (err error) {
		a, v, err = o.load(tx, k)
		return err
	})
	return a, v, err
}

func mustStored[A any, K comparable](t *testing.T, s Store, o repoOps[A, K], k K) (A, uint64) {
	t.Helper()
	a, v, err := stored(t, s, o, k)
	noErr(t, err)
	return a, v
}

func saveNow[A any, K comparable](s Store, o repoOps[A, K], a A, k K, expected uint64) error {
	return s.do(func(tx ports.Tx) error { return o.save(tx, a, k, expected) })
}

// runRepoSuite is the contract every repository meets (D-44, NFR-04): Load
// returns an independent copy plus the stored version; Save succeeds only for
// the stored version, expectedVersion 0 creates, a mismatch is ErrConflict.
func runRepoSuite[A any, K comparable](t *testing.T, f StoreFactory, o repoOps[A, K]) {
	t.Helper()
	k1, k2 := o.key(1), o.key(2)

	sub(t, "LoadOfMissingKeyIsNotFound", func(t *testing.T) {
		s, _ := newStore(t, f)
		_, _, err := stored(t, s, o, k1)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "CreateWithVersionZeroThenLoadAtVersionOne", func(t *testing.T) {
		s, _ := newStore(t, f)
		a := o.fresh(t, k1)
		noErr(t, saveNow(s, o, a, k1, 0))
		got, v := mustStored(t, s, o, k1)
		if v != 1 {
			t.Fatalf("version after creation = %d, want 1", v)
		}
		if o.print(got) != o.print(a) {
			t.Fatalf("loaded %q, saved %q", o.print(got), o.print(a))
		}
	})
	sub(t, "CreateOfExistingKeyIsConflictAndChangesNothing", func(t *testing.T) {
		s, _ := newStore(t, f)
		a := o.fresh(t, k1)
		noErr(t, saveNow(s, o, a, k1, 0))
		other := o.fresh(t, k1)
		o.steps[0](t, other)
		wantErr(t, saveNow(s, o, other, k1, 0), shared.ErrConflict)
		got, v := mustStored(t, s, o, k1)
		if v != 1 || o.print(got) != o.print(a) {
			t.Fatalf("stored state changed by a conflicting create: v=%d %q", v, o.print(got))
		}
	})
	sub(t, "EverySaveIncrementsTheVersionByOne", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, o, o.fresh(t, k1), k1, 0))
		for i, step := range o.steps {
			a, v := mustStored(t, s, o, k1)
			if v != uint64(i+1) {
				t.Fatalf("version before step %d = %d, want %d", i, v, i+1)
			}
			step(t, a)
			noErr(t, saveNow(s, o, a, k1, v))
			got, v2 := mustStored(t, s, o, k1)
			if v2 != v+1 || o.print(got) != o.print(a) {
				t.Fatalf("after step %d: v=%d (want %d), state %q (want %q)", i, v2, v+1, o.print(got), o.print(a))
			}
		}
	})
	sub(t, "StaleExpectedVersionIsConflictAndKeepsTheWinner", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, o, o.fresh(t, k1), k1, 0))
		loserCopy, loserV := mustStored(t, s, o, k1)
		winner, winnerV := mustStored(t, s, o, k1)
		o.steps[0](t, winner)
		noErr(t, saveNow(s, o, winner, k1, winnerV))
		want := o.print(winner)
		if o.print(loserCopy) == want {
			t.Fatal("test fixture: the step must change the printed state")
		}
		o.steps[0](t, loserCopy) // the loser's own work: a different, longer history than the winner's
		o.steps[1](t, loserCopy)
		wantErr(t, saveNow(s, o, loserCopy, k1, loserV), shared.ErrConflict)
		got, v := mustStored(t, s, o, k1)
		if v != 2 || o.print(got) != want {
			t.Fatalf("stored state after the lost race: v=%d %q, want v=2 %q", v, o.print(got), want)
		}
	})
	sub(t, "ExpectedVersionAheadOfStoredIsConflict", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, o, o.fresh(t, k1), k1, 0))
		wantErr(t, saveNow(s, o, o.fresh(t, k1), k1, 2), shared.ErrConflict)
		_, v := mustStored(t, s, o, k1)
		if v != 1 {
			t.Fatalf("version = %d, want 1", v)
		}
	})
	sub(t, "NonZeroExpectedVersionOfMissingKeyIsConflictNotCreation", func(t *testing.T) {
		s, _ := newStore(t, f)
		wantErr(t, saveNow(s, o, o.fresh(t, k1), k1, 1), shared.ErrConflict)
		_, _, err := stored(t, s, o, k1)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "LoadReturnsAnIndependentCopy", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, o, o.fresh(t, k1), k1, 0))
		a, _ := mustStored(t, s, o, k1)
		before := o.print(a)
		o.steps[0](t, a) // changes the copy only
		b, _ := mustStored(t, s, o, k1)
		if o.print(b) != before {
			t.Fatalf("a change to a loaded copy reached the store: %q, want %q", o.print(b), before)
		}
		if any(a) == any(b) {
			t.Fatal("two Loads returned the same object")
		}
	})
	sub(t, "SaveStoresACopyOfTheAggregate", func(t *testing.T) {
		s, _ := newStore(t, f)
		a := o.fresh(t, k1)
		before := o.print(a)
		noErr(t, saveNow(s, o, a, k1, 0))
		o.steps[0](t, a) // the caller keeps working on its object without saving
		got, _ := mustStored(t, s, o, k1)
		if o.print(got) != before {
			t.Fatalf("a change after Save reached the store: %q, want %q", o.print(got), before)
		}
	})
	sub(t, "KeysHaveIndependentVersionsAndState", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, o, o.fresh(t, k1), k1, 0))
		noErr(t, saveNow(s, o, o.fresh(t, k2), k2, 0))
		a, v := mustStored(t, s, o, k1)
		o.steps[0](t, a)
		noErr(t, saveNow(s, o, a, k1, v))
		_, v1 := mustStored(t, s, o, k1)
		b, v2 := mustStored(t, s, o, k2)
		if v1 != 2 || v2 != 1 {
			t.Fatalf("versions = %d and %d, want 2 and 1", v1, v2)
		}
		if o.print(b) != o.print(o.fresh(t, k2)) {
			t.Fatalf("the second key changed: %q", o.print(b))
		}
	})
	sub(t, "ConcurrentSaversNeverLoseOrDuplicateAVersion", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, o, o.fresh(t, k1), k1, 0))
		const workers, rounds = 8, 5
		var conflicts atomic.Int64
		goAll(t, workers, func(int) error {
			for r := 0; r < rounds; r++ {
				for {
					err := s.do(func(tx ports.Tx) error {
						a, v, err := o.load(tx, k1)
						if err != nil {
							return err
						}
						return o.save(tx, a, k1, v)
					})
					if errors.Is(err, shared.ErrConflict) {
						conflicts.Add(1)
						continue
					}
					if err != nil {
						return err
					}
					break
				}
			}
			return nil
		})
		_, v := mustStored(t, s, o, k1)
		if want := uint64(1 + workers*rounds); v != want {
			t.Fatalf("final version = %d, want %d (%d conflicts retried)", v, want, conflicts.Load())
		}
	})
}

// RunCapacityBookRepoSuite runs the optimistic-concurrency contract (D-44, D-15, NFR-04) against ports.CapacityBookRepo, keyed by asset.
func RunCapacityBookRepoSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	assets := []shared.AssetID{asset(t, "A0"), asset(t, "TSLAx"), asset(t, "NVDAx")}
	step := func(id string) func(*testing.T, *capacity.Book) {
		return func(t *testing.T, b *capacity.Book) { post(t, b, id) }
	}
	runRepoSuite(t, f, repoOps[*capacity.Book, shared.AssetID]{
		key:   func(i int) shared.AssetID { return assets[i] },
		fresh: func(t *testing.T, k shared.AssetID) *capacity.Book { return newBook(t, k) },
		steps: []func(*testing.T, *capacity.Book){step("c-1"), step("c-2")},
		print: commitmentIDs,
		load: func(tx ports.Tx, k shared.AssetID) (*capacity.Book, uint64, error) {
			return tx.CapacityBooks().Load(ctx, k)
		},
		save: func(tx ports.Tx, a *capacity.Book, k shared.AssetID, e uint64) error {
			return tx.CapacityBooks().Save(ctx, a, k, e)
		},
	})
}

// RunRequestRepoSuite runs the optimistic-concurrency contract against ports.RequestRepo, keyed by request ID.
func RunRequestRepoSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	a := asset(t, "TSLAx")
	ids := []shared.RequestID{"r-0", "r-1", "r-2"}
	runRepoSuite(t, f, repoOps[*liquidation.Request, shared.RequestID]{
		key: func(i int) shared.RequestID { return ids[i] },
		fresh: func(t *testing.T, k shared.RequestID) *liquidation.Request {
			return newRequest(t, reqSpec{id: k.String(), asset: a, eligibleAt: t0, seq: 1})
		},
		steps: []func(*testing.T, *liquidation.Request){
			func(t *testing.T, r *liquidation.Request) { reqToQueued(t, r) },
			func(t *testing.T, r *liquidation.Request) { reqToCancelled(t, r) },
		},
		print: reqPrint,
		load: func(tx ports.Tx, k shared.RequestID) (*liquidation.Request, uint64, error) {
			return tx.Requests().Load(ctx, k)
		},
		save: func(tx ports.Tx, r *liquidation.Request, k shared.RequestID, e uint64) error {
			return tx.Requests().Save(ctx, r, k, e)
		},
	})
}

// RunQueueRepoSuite runs the optimistic-concurrency contract against ports.QueueRepo, keyed by asset.
func RunQueueRepoSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	assets := []shared.AssetID{asset(t, "A0"), asset(t, "TSLAx"), asset(t, "NVDAx")}
	runRepoSuite(t, f, repoOps[*liquidation.Queue, shared.AssetID]{
		key:   func(i int) shared.AssetID { return assets[i] },
		fresh: func(t *testing.T, k shared.AssetID) *liquidation.Queue { return newQueue(t, k) },
		steps: []func(*testing.T, *liquidation.Queue){
			func(t *testing.T, q *liquidation.Queue) { enqueue(t, q, "r-1", 1) },
			func(t *testing.T, q *liquidation.Queue) { enqueue(t, q, "r-2", 2) },
		},
		print: queuePrint,
		load: func(tx ports.Tx, k shared.AssetID) (*liquidation.Queue, uint64, error) {
			return tx.Queues().Load(ctx, k)
		},
		save: func(tx ports.Tx, q *liquidation.Queue, k shared.AssetID, e uint64) error {
			return tx.Queues().Save(ctx, q, k, e)
		},
	})
}

// RunAuctionRepoSuite runs the optimistic-concurrency contract against ports.AuctionRepo, keyed by auction ID, and the Open lookup.
func RunAuctionRepoSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	a := asset(t, "TSLAx")
	ids := []shared.AuctionID{"au-0", "au-1", "au-2"}
	ops := repoOps[*auction.Auction, shared.AuctionID]{
		key: func(i int) shared.AuctionID { return ids[i] },
		fresh: func(t *testing.T, k shared.AuctionID) *auction.Auction {
			return newAuction(t, k.String(), a)
		},
		steps: []func(*testing.T, *auction.Auction){
			func(t *testing.T, au *auction.Auction) { openAuction(t, au) },
			func(t *testing.T, au *auction.Auction) { clearAuction(t, au) },
		},
		print: auctionPrint,
		load: func(tx ports.Tx, k shared.AuctionID) (*auction.Auction, uint64, error) {
			return tx.Auctions().Load(ctx, k)
		},
		save: func(tx ports.Tx, au *auction.Auction, k shared.AuctionID, e uint64) error {
			return tx.Auctions().Save(ctx, au, k, e)
		},
	}
	runRepoSuite(t, f, ops)

	openOf := func(s Store, asset shared.AssetID) (shared.AuctionID, uint64, error) {
		var id shared.AuctionID
		var v uint64
		err := s.do(func(tx ports.Tx) error {
			au, i, ver, err := tx.Auctions().Open(ctx, asset)
			if err == nil && au.Asset() != asset {
				t.Errorf("Open returned an auction of %s for %s", au.Asset(), asset)
			}
			id, v = i, ver
			return err
		})
		return id, v, err
	}
	sub(t, "OpenWithNoAuctionIsNotFound", func(t *testing.T) {
		s, _ := newStore(t, f)
		_, _, err := openOf(s, a)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "OpenFindsAScheduledAuctionWithIDAndVersion", func(t *testing.T) {
		s, _ := newStore(t, f)
		noErr(t, saveNow(s, ops, newAuction(t, "au-1", a), "au-1", 0))
		id, v, err := openOf(s, a)
		noErr(t, err)
		if id != "au-1" || v != 1 {
			t.Fatalf("Open = (%s, v%d), want (au-1, v1)", id, v)
		}
	})
	sub(t, "OpenFindsACollectingAuctionAtItsLatestVersion", func(t *testing.T) {
		s, _ := newStore(t, f)
		au := newAuction(t, "au-1", a)
		noErr(t, saveNow(s, ops, au, "au-1", 0))
		openAuction(t, au)
		noErr(t, saveNow(s, ops, au, "au-1", 1))
		id, v, err := openOf(s, a)
		noErr(t, err)
		if id != "au-1" || v != 2 {
			t.Fatalf("Open = (%s, v%d), want (au-1, v2)", id, v)
		}
	})
	sub(t, "OpenIgnoresAClearedAuction", func(t *testing.T) {
		s, _ := newStore(t, f)
		au := newAuction(t, "au-1", a)
		noErr(t, saveNow(s, ops, au, "au-1", 0))
		openAuction(t, au)
		clearAuction(t, au)
		noErr(t, saveNow(s, ops, au, "au-1", 1))
		_, _, err := openOf(s, a)
		wantErr(t, err, shared.ErrNotFound)
	})
	sub(t, "OpenIsPerAssetAndPicksTheOpenAuctionAmongClearedOnes", func(t *testing.T) {
		s, _ := newStore(t, f)
		other := asset(t, "NVDAx")
		old := newAuction(t, "au-old", a)
		openAuction(t, old)
		clearAuction(t, old)
		noErr(t, saveNow(s, ops, old, "au-old", 0))
		noErr(t, saveNow(s, ops, newAuction(t, "au-new", a), "au-new", 0))
		noErr(t, saveNow(s, ops, newAuction(t, "au-nvda", other), "au-nvda", 0))
		id, _, err := openOf(s, a)
		noErr(t, err)
		if id != "au-new" {
			t.Fatalf("Open(TSLAx) = %s, want au-new", id)
		}
		id, _, err = openOf(s, other)
		noErr(t, err)
		if id != "au-nvda" {
			t.Fatalf("Open(NVDAx) = %s, want au-nvda", id)
		}
		_, _, err = openOf(s, asset(t, "METAx"))
		wantErr(t, err, shared.ErrNotFound)
	})
}

// RunProviderAccountRepoSuite runs the optimistic-concurrency contract against ports.ProviderAccountRepo, keyed by provider ID.
func RunProviderAccountRepoSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	ids := []shared.ProviderID{"prov-0", "prov-1", "prov-2"}
	step := func(amount string) func(*testing.T, *escrow.ProviderAccount) {
		return func(t *testing.T, p *escrow.ProviderAccount) { deposit(t, p, amount) }
	}
	runRepoSuite(t, f, repoOps[*escrow.ProviderAccount, shared.ProviderID]{
		key:   func(i int) shared.ProviderID { return ids[i] },
		fresh: func(t *testing.T, k shared.ProviderID) *escrow.ProviderAccount { return newProvider(t, k.String()) },
		steps: []func(*testing.T, *escrow.ProviderAccount){step("100"), step("250")},
		print: providerPrint,
		load: func(tx ports.Tx, k shared.ProviderID) (*escrow.ProviderAccount, uint64, error) {
			return tx.Providers().Load(ctx, k)
		},
		save: func(tx ports.Tx, p *escrow.ProviderAccount, k shared.ProviderID, e uint64) error {
			return tx.Providers().Save(ctx, p, k, e)
		},
	})
}
