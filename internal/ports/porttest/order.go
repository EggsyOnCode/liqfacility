package porttest

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

func saveRequest(t *testing.T, s Store, r *liquidation.Request, expected uint64) {
	t.Helper()
	s.mustDo(t, func(tx ports.Tx) error { return tx.Requests().Save(ctx, r, r.ID(), expected) })
}

func byAsset(t *testing.T, s Store, a shared.AssetID, states ...shared.RequestState) []string {
	t.Helper()
	var ids []shared.RequestID
	s.mustDo(t, func(tx ports.Tx) (err error) {
		ids, err = tx.Requests().ByAsset(ctx, a, states...)
		return err
	})
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func byPosition(t *testing.T, s Store, venue, pos string) []string {
	t.Helper()
	var ids []shared.RequestID
	s.mustDo(t, func(tx ports.Tx) (err error) {
		ids, err = tx.Requests().ByPosition(ctx, shared.VenueID(venue), shared.PositionID(pos))
		return err
	})
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

// RunListOrderSuite runs the list-method contracts of the repositories: RequestRepo.ByAsset and ByPosition and
// ProviderAccountRepo.List, with their documented, deterministic orders (D-66c, NFR-02, D-61, D-L8-09).
func RunListOrderSuite(t *testing.T, f StoreFactory) {
	t.Helper()
	a, other := asset(t, "TSLAx"), asset(t, "NVDAx")
	min := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Minute) }

	sub(t, "ProviderListIsEmptyWithoutError", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error {
			ids, err := tx.Providers().List(ctx)
			noErr(t, err)
			if len(ids) != 0 {
				t.Fatalf("List = %v", ids)
			}
			return nil
		})
	})
	sub(t, "ProviderListIsAscendingByIDBytewiseWhateverTheSaveOrder", func(t *testing.T) {
		s, _ := newStore(t, f)
		for _, id := range []string{"prov-b", "prov-a", "prov-B", "prov-9", "prov-10"} {
			s.mustDo(t, func(tx ports.Tx) error { return tx.Providers().Save(ctx, newProvider(t, id), shared.ProviderID(id), 0) })
		}
		want := []string{"prov-10", "prov-9", "prov-B", "prov-a", "prov-b"}
		for i := 0; i < 2; i++ {
			s.mustDo(t, func(tx ports.Tx) error {
				ids, err := tx.Providers().List(ctx)
				noErr(t, err)
				got := make([]string, len(ids))
				for j, id := range ids {
					got[j] = id.String()
				}
				wantIDs(t, "List", got, want...)
				return nil
			})
		}
	})
	sub(t, "ProviderListShowsOnlyCommittedProviders", func(t *testing.T) {
		s, _ := newStore(t, f)
		s.mustDo(t, func(tx ports.Tx) error { return tx.Providers().Save(ctx, newProvider(t, "prov-1"), "prov-1", 0) })
		_ = s.do(func(tx ports.Tx) error {
			noErr(t, tx.Providers().Save(ctx, newProvider(t, "prov-2"), "prov-2", 0))
			return errBoom
		})
		s.mustDo(t, func(tx ports.Tx) error {
			ids, err := tx.Providers().List(ctx)
			noErr(t, err)
			if len(ids) != 1 || ids[0] != "prov-1" {
				t.Fatalf("List = %v, want [prov-1]", ids)
			}
			return nil
		})
	})

	sub(t, "ByAssetOfUnknownAssetIsEmptyWithoutError", func(t *testing.T) {
		s, _ := newStore(t, f)
		if got := byAsset(t, s, a); len(got) != 0 {
			t.Fatalf("ByAsset = %v", got)
		}
	})
	sub(t, "ByAssetIsOrderedByEligibilityTimeThenSequenceNotByIDOrSaveOrder", func(t *testing.T) {
		s, _ := newStore(t, f)
		for _, r := range []reqSpec{
			{id: "r-z", eligibleAt: min(3), seq: 5}, {id: "r-a", eligibleAt: min(1), seq: 9},
			{id: "r-m", eligibleAt: min(1), seq: 2}, {id: "r-q", eligibleAt: min(2), seq: 1},
		} {
			r.asset = a
			saveRequest(t, s, newRequest(t, r), 0)
		}
		wantIDs(t, "ByAsset", byAsset(t, s, a), "r-m", "r-a", "r-q", "r-z")
		wantIDs(t, "ByAsset again", byAsset(t, s, a), "r-m", "r-a", "r-q", "r-z")
	})
	sub(t, "ByAssetListsAParentAndItsChildInCreationOrder", func(t *testing.T) {
		s, _ := newStore(t, f)
		parent := newRequest(t, reqSpec{id: "r-p", asset: a, eligibleAt: min(1), seq: 7})
		child := reqToReserved(t, parent, "4") // splits: the child shares eligibility time and sequence
		if child == nil || child.ID() == "r-p" {
			t.Fatal("test fixture: expected a child request")
		}
		saveRequest(t, s, parent, 0)
		saveRequest(t, s, child, 0)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-0", asset: a, eligibleAt: min(5), seq: 8}), 0)
		wantIDs(t, "ByAsset", byAsset(t, s, a), "r-p", child.ID().String(), "r-0")
	})
	sub(t, "ByAssetFiltersByStateAndReflectsLaterSaves", func(t *testing.T) {
		s, _ := newStore(t, f)
		pending := newRequest(t, reqSpec{id: "r-1", asset: a, eligibleAt: min(1), seq: 1})
		queued := newRequest(t, reqSpec{id: "r-2", asset: a, eligibleAt: min(2), seq: 2})
		reqToQueued(t, queued)
		cancelled := newRequest(t, reqSpec{id: "r-3", asset: a, eligibleAt: min(3), seq: 3})
		reqToCancelled(t, cancelled)
		for _, r := range []*liquidation.Request{pending, queued, cancelled} {
			saveRequest(t, s, r, 0)
		}
		wantIDs(t, "all states", byAsset(t, s, a), "r-1", "r-2", "r-3")
		wantIDs(t, "pending", byAsset(t, s, a, shared.RequestStatePending), "r-1")
		wantIDs(t, "pending+queued", byAsset(t, s, a, shared.RequestStatePending, shared.RequestStateQueued), "r-1", "r-2")
		wantIDs(t, "queued+pending (argument order is irrelevant)", byAsset(t, s, a, shared.RequestStateQueued, shared.RequestStatePending), "r-1", "r-2")
		wantIDs(t, "settling", byAsset(t, s, a, shared.RequestStateSettling))
		reqToQueued(t, pending)
		saveRequest(t, s, pending, 1)
		wantIDs(t, "pending after r-1 was queued", byAsset(t, s, a, shared.RequestStatePending))
		wantIDs(t, "queued after r-1 was queued", byAsset(t, s, a, shared.RequestStateQueued), "r-1", "r-2")
	})
	sub(t, "ByAssetIsPerAsset", func(t *testing.T) {
		s, _ := newStore(t, f)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-1", asset: a, eligibleAt: min(1), seq: 1}), 0)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-2", asset: other, eligibleAt: min(1), seq: 2}), 0)
		wantIDs(t, "TSLAx", byAsset(t, s, a), "r-1")
		wantIDs(t, "NVDAx", byAsset(t, s, other), "r-2")
	})

	const posA, posB = "0x00000000000000000000000000000000000000aa", "0x00000000000000000000000000000000000000bb"
	sub(t, "ByPositionOfUnknownPositionIsEmptyWithoutError", func(t *testing.T) {
		s, _ := newStore(t, f)
		if got := byPosition(t, s, "venue-1", posA); len(got) != 0 {
			t.Fatalf("ByPosition = %v", got)
		}
	})
	sub(t, "ByPositionIsOldestFirstBySequenceThenCreationOrderChildrenIncluded", func(t *testing.T) {
		s, _ := newStore(t, f)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-m", asset: a, pos: posA, eligibleAt: min(9), seq: 3}), 0)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-a", asset: a, pos: posA, eligibleAt: min(1), seq: 2}), 0)
		parent := newRequest(t, reqSpec{id: "r-z", asset: a, pos: posA, eligibleAt: min(5), seq: 1})
		child := reqToReserved(t, parent, "4")
		saveRequest(t, s, parent, 0)
		saveRequest(t, s, child, 0)
		want := []string{"r-z", child.ID().String(), "r-a", "r-m"}
		wantIDs(t, "ByPosition", byPosition(t, s, "venue-1", posA), want...)
		wantIDs(t, "ByPosition again", byPosition(t, s, "venue-1", posA), want...)
	})
	sub(t, "ByPositionIncludesFinalRequestsAndIsPerVenueAndPosition", func(t *testing.T) {
		s, _ := newStore(t, f)
		done := newRequest(t, reqSpec{id: "r-1", asset: a, pos: posA, eligibleAt: min(1), seq: 1})
		reqToCancelled(t, done)
		saveRequest(t, s, done, 0)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-2", asset: a, pos: posA, eligibleAt: min(2), seq: 2}), 0)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-3", asset: a, pos: posB, eligibleAt: min(3), seq: 3}), 0)
		saveRequest(t, s, newRequest(t, reqSpec{id: "r-4", venue: "venue-2", asset: a, pos: posA, eligibleAt: min(4), seq: 4}), 0)
		wantIDs(t, "venue-1/posA", byPosition(t, s, "venue-1", posA), "r-1", "r-2")
		wantIDs(t, "venue-1/posB", byPosition(t, s, "venue-1", posB), "r-3")
		wantIDs(t, "venue-2/posA", byPosition(t, s, "venue-2", posA), "r-4")
	})
}
