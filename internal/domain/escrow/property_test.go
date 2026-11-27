package escrow

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func microsMoney(n int64) shared.Money {
	m, err := shared.ParseMoney(fmt.Sprintf("%d.%06d", n/1_000_000, n%1_000_000))
	if err != nil {
		panic(err)
	}
	return m
}

func micros(m shared.Money) int64 { return m.Micros().Int64() }

// TestI3_PropertyLockedNeverExceedsEscrowedAndLocksFollowFree drives random valid and invalid operations against
// an account and an independent integer model. After every step the account equals the model, locked <= total,
// and a lock is accepted exactly when it fits in free escrow.
func TestI3_PropertyLockedNeverExceedsEscrowedAndLocksFollowFree(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		a, _, err := NewProviderAccount(pid("p"), "P", "0x1", t0)
		if err != nil {
			rt.Fatal(err)
		}
		var total, locked int64
		remaining := map[string]int64{}
		released := map[string]bool{}
		fills := 0
		n := rapid.IntRange(1, 60).Draw(rt, "ops")
		for i := 0; i < n; i++ {
			amt := rapid.Int64Range(1, 500_000_000).Draw(rt, "amt")
			id := fmt.Sprintf("c-%d", rapid.IntRange(0, 4).Draw(rt, "id"))
			switch rapid.IntRange(0, 4).Draw(rt, "op") {
			case 0:
				if _, err := a.RecordDeposit(microsMoney(amt), "r", t0); err != nil {
					rt.Fatal(err)
				}
				total += amt
			case 1:
				_, err := a.RecordWithdrawal(microsMoney(amt), "r", t0)
				if amt <= total-locked {
					if err != nil {
						rt.Fatalf("withdraw %d of free %d rejected: %v", amt, total-locked, err)
					}
					total -= amt
				} else if !isErr(err, shared.ErrInsufficientEscrow) {
					rt.Fatalf("withdraw beyond free: %v", err)
				}
			case 2:
				_, err := a.RecordLock(cref(id), microsMoney(amt), "r", t0)
				if _, known := remaining[id]; known {
					// Repeats are idempotent only for the very same amount; keep the model simple: skip checks.
					continue
				}
				if amt <= total-locked {
					if err != nil {
						rt.Fatalf("lock %d of free %d rejected: %v", amt, total-locked, err)
					}
					locked += amt
					remaining[id] = amt
				} else if !isErr(err, shared.ErrInsufficientEscrow) {
					rt.Fatalf("lock beyond free: %v", err)
				}
			case 3:
				r, known := remaining[id]
				if !known || released[id] || r == 0 {
					continue
				}
				draw := amt % (r + 1)
				if draw == 0 {
					continue
				}
				fills++
				if _, err := a.RecordFillSettled(cref(id), shared.FillID(fmt.Sprintf("f-%d", fills)), microsMoney(draw), t0); err != nil {
					rt.Fatal(err)
				}
				remaining[id] -= draw
				locked -= draw
				total -= draw
			case 4:
				r, known := remaining[id]
				if !known || released[id] {
					continue
				}
				if _, err := a.RecordUnlock(cref(id), "r", t0); err != nil {
					rt.Fatal(err)
				}
				locked -= r
				remaining[id] = 0
				released[id] = true
			}
			if micros(a.Total()) != total || micros(a.Locked()) != locked || micros(a.Free()) != total-locked {
				rt.Fatalf("account (%s,%s,%s) != model (%d,%d,%d)", a.Total(), a.Locked(), a.Free(), total, locked, total-locked)
			}
			if locked < 0 || locked > total {
				rt.Fatalf("invariant broken: locked %d total %d", locked, total)
			}
		}
	})
}

func isErr(err, target error) bool { return err != nil && errorsIs(err, target) }

// TestI7_PropertyInstructionProceedsAreFlooredNotional checks the money leg of conservation for random legs.
func TestI7_PropertyInstructionProceedsAreFlooredNotional(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		qu := rapid.Int64Range(1, 1_000_000_000_000_000_000).Draw(rt, "qty units")
		pr := rapid.Int64Range(1, 1_000_000_000).Draw(rt, "price micros")
		q, err := shared.ParseQuantity(fmt.Sprintf("%d.%018d", qu/1_000_000_000_000_000_000, qu%1_000_000_000_000_000_000))
		if err != nil {
			rt.Fatal(err)
		}
		p, err := shared.ParsePrice(fmt.Sprintf("%d.%06d", pr/1_000_000, pr%1_000_000))
		if err != nil {
			rt.Fatal(err)
		}
		in := FillInput{
			VenueID: "venue-ref", PositionID: "pos-1", Asset: asset(t), ReferencePrice: p, MaxDiscount: shared.BasisPoints{},
			Leg: events.FillLeg{FillID: "fill-1", ProviderID: pid("prov-1"), CommitmentID: cid("c-1"), Quantity: q, Price: p},
		}
		ins, err := InstructionForFill(in)
		if err != nil {
			rt.Fatal(err)
		}
		want, err := shared.Notional(q, p, shared.RoundDown)
		if err != nil {
			rt.Fatal(err)
		}
		if !ins.Proceeds.Equal(want) || !ins.Quantity.Equal(q) {
			rt.Fatalf("proceeds %s quantity %s, want %s and %s", ins.Proceeds, ins.Quantity, want, q)
		}
	})
}
