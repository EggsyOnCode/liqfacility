package escrow

import (
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Invariant-author property tests for L4 (SRS 3.5, 9.3): I3 (fully funded) and "locked <= escrowed at all
// times". They drive random command sequences through the exported ProviderAccount API and compare against an
// independent integer model.

type invModel struct {
	total, locked *big.Int
	locks         map[LockRef]*invLock
}

type invLock struct {
	amount, remaining *big.Int
	released          bool
}

func newInvModel() *invModel {
	return &invModel{total: new(big.Int), locked: new(big.Int), locks: map[LockRef]*invLock{}}
}

func invMoney(rt *rapid.T, micros *big.Int) shared.Money {
	m, err := shared.NewMoney(new(big.Int).Set(micros))
	if err != nil {
		rt.Fatalf("NewMoney(%s): %v", micros, err)
	}
	return m
}

func invFree(m *invModel) *big.Int { return new(big.Int).Sub(m.total, m.locked) }

// invRequired computes the I3 requirement independently of the escrow package: the discounted price rounds down,
// the product rounds up.
func invRequired(rt *rapid.T, q shared.Quantity, discBP int64, stress shared.Price) *big.Int {
	d, err := shared.NewBasisPoints(discBP)
	if err != nil {
		rt.Fatal(err)
	}
	dp, err := shared.NewDiscountedPrice(stress, d)
	if err != nil {
		rt.Fatal(err)
	}
	m, err := shared.Notional(q, dp.Price(), shared.RoundUp)
	if err != nil {
		rt.Fatal(err)
	}
	return m.Micros()
}

// invCheck asserts the account agrees with the model and that the structural invariants hold.
func invCheck(rt *rapid.T, a *ProviderAccount, m *invModel, step string) {
	rt.Helper()
	if a.Total().Micros().Cmp(m.total) != 0 {
		rt.Fatalf("%s: Total = %s, model %s", step, a.Total(), m.total)
	}
	if a.Locked().Micros().Cmp(m.locked) != 0 {
		rt.Fatalf("%s: Locked = %s, model %s", step, a.Locked(), m.locked)
	}
	if a.Locked().Cmp(a.Total()) > 0 {
		rt.Fatalf("%s: locked %s exceeds escrowed %s", step, a.Locked(), a.Total())
	}
	if a.Locked().Sign() < 0 || a.Total().Sign() < 0 {
		rt.Fatalf("%s: negative balance total=%s locked=%s", step, a.Total(), a.Locked())
	}
	if a.Free().Micros().Cmp(invFree(m)) != 0 {
		rt.Fatalf("%s: Free = %s, want total-locked %s", step, a.Free(), invFree(m))
	}
	lb := a.Ledger()
	if !lb.Total.Equal(a.Total()) || !lb.Locked.Equal(a.Locked()) {
		rt.Fatalf("%s: Ledger() disagrees with Total/Locked", step)
	}
	sum := new(big.Int)
	for _, lv := range a.Locks() {
		if lv.Released && lv.Remaining.Sign() != 0 {
			rt.Fatalf("%s: released lock %v has remainder %s", step, lv.Ref, lv.Remaining)
		}
		if lv.Remaining.Cmp(lv.Amount) > 0 {
			rt.Fatalf("%s: lock %v remainder %s above amount %s", step, lv.Ref, lv.Remaining, lv.Amount)
		}
		sum.Add(sum, lv.Remaining.Micros())
	}
	if sum.Cmp(m.locked) != 0 {
		rt.Fatalf("%s: sum of lock remainders %s != Locked %s", step, sum, m.locked)
	}
}

func invAccount(rt *rapid.T, at time.Time) *ProviderAccount {
	a, _, err := NewProviderAccount(shared.ProviderID("prov-inv"), "Inv", "0xA1", at)
	if err != nil {
		rt.Fatalf("NewProviderAccount: %v", err)
	}
	return a
}

// TestI3_PropertyAcceptedOnlyIfFreeCoversStressRequirement: a lock for a commitment or bid is accepted exactly
// when free escrow >= quantity x discounted stress price (rounded up); the lock amount is the requirement; a
// refused lock changes nothing. Withdrawals never touch locked funds. locked <= escrowed after every step.
func TestI3_PropertyAcceptedOnlyIfFreeCoversStressRequirement(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		now := time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
		a := invAccount(rt, now)
		m := newInvModel()
		invCheck(rt, a, m, "init")
		nextRef := 0
		n := rapid.IntRange(1, 60).Draw(rt, "steps")
		for i := 0; i < n; i++ {
			now = now.Add(time.Duration(rapid.IntRange(0, 3600).Draw(rt, "tick")) * time.Second)
			step := fmt.Sprintf("step %d", i)
			switch rapid.IntRange(0, 5).Draw(rt, "op") {
			case 0: // deposit
				amt := big.NewInt(rapid.Int64Range(1, 5_000_000_000_000).Draw(rt, "dep"))
				if _, err := a.RecordDeposit(invMoney(rt, amt), fmt.Sprintf("r-%d", i), now); err != nil {
					rt.Fatalf("%s deposit: %v", step, err)
				}
				m.total.Add(m.total, amt)
			case 1: // withdraw, possibly above free
				amt := big.NewInt(rapid.Int64Range(1, 6_000_000_000_000).Draw(rt, "wd"))
				_, err := a.RecordWithdrawal(invMoney(rt, amt), fmt.Sprintf("r-%d", i), now)
				if amt.Cmp(invFree(m)) > 0 {
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: withdrawing %s with free %s: err %v, want ErrInsufficientEscrow", step, amt, invFree(m), err)
					}
				} else {
					if err != nil {
						rt.Fatalf("%s: withdraw within free failed: %v", step, err)
					}
					m.total.Sub(m.total, amt)
				}
			case 2, 3: // I3 check then lock
				qu := new(big.Int).Mul(big.NewInt(rapid.Int64Range(1, 1_000_000).Draw(rt, "qunits")), big.NewInt(1_000_000_000_000))
				q, err := shared.NewQuantity(qu)
				if err != nil {
					rt.Fatal(err)
				}
				disc := rapid.Int64Range(0, 3000).Draw(rt, "disc")
				pr, err := shared.NewPrice(big.NewInt(rapid.Int64Range(1_000_000, 900_000_000).Draw(rt, "stress")))
				if err != nil {
					rt.Fatal(err)
				}
				db, _ := shared.NewBasisPoints(disc)
				want := invRequired(rt, q, disc, pr)

				got, err := a.CheckFunded(q, db, pr)
				if got.IsValid() && got.Micros().Cmp(want) != 0 {
					rt.Fatalf("%s: CheckFunded required %s, independent model %s", step, got, want)
				}
				if want.Cmp(invFree(m)) <= 0 {
					if err != nil {
						rt.Fatalf("%s: free %s covers %s but CheckFunded failed: %v", step, invFree(m), want, err)
					}
				} else if !errors.Is(err, shared.ErrInsufficientEscrow) {
					rt.Fatalf("%s: free %s below %s: err %v, want ErrInsufficientEscrow", step, invFree(m), want, err)
				}
				invCheck(rt, a, m, step+" after CheckFunded (must not mutate)")

				purpose := events.LockPurposeCommitment
				if rapid.Bool().Draw(rt, "isBid") {
					purpose = events.LockPurposeBid
				}
				nextRef++
				ref := LockRef{Purpose: purpose, ID: fmt.Sprintf("x-%d", nextRef)}
				if err == nil {
					if _, lerr := a.RecordLock(ref, got, "lk", now); lerr != nil {
						rt.Fatalf("%s: accepted lock of %s failed: %v", step, got, lerr)
					}
					m.locked.Add(m.locked, want)
					m.locks[ref] = &invLock{amount: new(big.Int).Set(want), remaining: new(big.Int).Set(want)}
				} else {
					// Forcing a lock beyond free must also be refused and leave the account untouched.
					_, lerr := a.RecordLock(ref, invMoney(rt, want), "lk", now)
					if !errors.Is(lerr, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: lock above free: err %v, want ErrInsufficientEscrow", step, lerr)
					}
				}
			case 4: // unlock a random existing lock
				if len(m.locks) == 0 {
					continue
				}
				refs := make([]LockRef, 0, len(m.locks))
				for r := range m.locks {
					refs = append(refs, r)
				}
				sortRefs(refs)
				ref := refs[rapid.IntRange(0, len(refs)-1).Draw(rt, "which")]
				if _, err := a.RecordUnlock(ref, "ul", now); err != nil {
					rt.Fatalf("%s: unlock: %v", step, err)
				}
				l := m.locks[ref]
				m.locked.Sub(m.locked, l.remaining)
				l.remaining = new(big.Int)
				l.released = true
			case 5: // fill draws on a live lock
				var live []LockRef
				for r, l := range m.locks {
					if !l.released && l.remaining.Sign() > 0 {
						live = append(live, r)
					}
				}
				if len(live) == 0 {
					continue
				}
				sortRefs(live)
				ref := live[rapid.IntRange(0, len(live)-1).Draw(rt, "liveRef")]
				l := m.locks[ref]
				p := new(big.Int).Add(big.NewInt(1), big.NewInt(rapid.Int64Range(0, 1<<40).Draw(rt, "pr")))
				p.Mod(p, new(big.Int).Add(l.remaining, big.NewInt(1)))
				if p.Sign() == 0 {
					p.SetInt64(1)
				}
				_, err := a.RecordFillSettled(ref, shared.FillID(fmt.Sprintf("f-%d", i)), invMoney(rt, p), now)
				if p.Cmp(l.remaining) > 0 {
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: proceeds above remainder: err %v", step, err)
					}
				} else {
					if err != nil {
						rt.Fatalf("%s: fill: %v", step, err)
					}
					l.remaining.Sub(l.remaining, p)
					m.locked.Sub(m.locked, p)
					m.total.Sub(m.total, p)
				}
			}
			invCheck(rt, a, m, step)
		}
	})
}

func sortRefs(refs []LockRef) {
	for i := 1; i < len(refs); i++ {
		for j := i; j > 0 && refKey(refs[j]) < refKey(refs[j-1]); j-- {
			refs[j], refs[j-1] = refs[j-1], refs[j]
		}
	}
}

func refKey(r LockRef) string { return string(r.Purpose) + "\x00" + r.ID }

// TestI3_PropertyRequiredEscrowMatchesIndependentModel: RequiredEscrow equals quantity x floor-discounted stress
// price rounded up, is never below the exact real-number product, and is monotone in the stress price.
func TestI3_PropertyRequiredEscrowMatchesIndependentModel(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		qu := new(big.Int).Mul(big.NewInt(rapid.Int64Range(1, 10_000_000).Draw(rt, "q")), big.NewInt(1_000_000_000_000))
		q, _ := shared.NewQuantity(qu)
		disc := rapid.Int64Range(0, 10000).Draw(rt, "disc")
		db, _ := shared.NewBasisPoints(disc)
		p1v := rapid.Int64Range(1, 1_000_000_000).Draw(rt, "p1")
		p2v := p1v + rapid.Int64Range(0, 1_000_000).Draw(rt, "dp")
		p1, _ := shared.NewPrice(big.NewInt(p1v))
		p2, _ := shared.NewPrice(big.NewInt(p2v))

		// A fully discounted price is not a valid Price; the model helper would fail the test, so skip it.
		dp1, err := shared.NewDiscountedPrice(p1, db)
		if err != nil || !dp1.IsValid() {
			rt.Skip("discounted price not representable")
		}
		dp2, err := shared.NewDiscountedPrice(p2, db)
		if err != nil || !dp2.IsValid() {
			rt.Skip("discounted price not representable")
		}
		r1, err := RequiredEscrow(q, db, p1)
		if err != nil {
			rt.Fatalf("RequiredEscrow: %v", err)
		}
		if want := invRequired(rt, q, disc, p1); r1.Micros().Cmp(want) != 0 {
			rt.Fatalf("RequiredEscrow = %s, model %s", r1, want)
		}
		// Never undershoots: required x 10^18 >= q x discountedPrice (price micros), scaled to money micros.
		exact := new(big.Int).Mul(qu, dp1.Price().Micros())
		got := new(big.Int).Mul(r1.Micros(), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
		if got.Cmp(exact) < 0 {
			rt.Fatalf("RequiredEscrow undershoots the exact product")
		}
		r2, err := RequiredEscrow(q, db, p2)
		if err != nil {
			rt.Fatal(err)
		}
		if r2.Cmp(r1) < 0 {
			rt.Fatalf("not monotone in stress price: %s at %s, %s at %s", r1, p1, r2, p2)
		}
	})
}

// TestI3_PropertyLockedNeverExceedsEscrowedUnderRawCommands drives deposit, withdraw, lock, unlock and fill
// commands with arbitrary (not pre-validated) amounts: every command either succeeds per the model or fails with
// no change, and locked <= escrowed holds after every step, including idempotent repeats of Lock and Unlock.
func TestI3_PropertyLockedLeEscrowedUnderRawCommands(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		now := time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
		a := invAccount(rt, now)
		m := newInvModel()
		ids := []string{"a", "b", "c"}
		n := rapid.IntRange(1, 80).Draw(rt, "steps")
		for i := 0; i < n; i++ {
			now = now.Add(time.Duration(rapid.IntRange(0, 600).Draw(rt, "tick")) * time.Second)
			ref := LockRef{Purpose: events.LockPurposeCommitment, ID: rapid.SampledFrom(ids).Draw(rt, "id")}
			if rapid.Bool().Draw(rt, "bid") {
				ref.Purpose = events.LockPurposeBid
			}
			amt := big.NewInt(rapid.Int64Range(1, 300).Draw(rt, "amt"))
			step := fmt.Sprintf("step %d", i)
			switch rapid.IntRange(0, 4).Draw(rt, "op") {
			case 0:
				if _, err := a.RecordDeposit(invMoney(rt, amt), "r", now); err != nil {
					rt.Fatalf("%s: %v", step, err)
				}
				m.total.Add(m.total, amt)
			case 1:
				_, err := a.RecordWithdrawal(invMoney(rt, amt), "r", now)
				if amt.Cmp(invFree(m)) > 0 {
					if err == nil {
						rt.Fatalf("%s: withdrew %s above free %s", step, amt, invFree(m))
					}
				} else if err != nil {
					rt.Fatalf("%s: %v", step, err)
				} else {
					m.total.Sub(m.total, amt)
				}
			case 2:
				_, err := a.RecordLock(ref, invMoney(rt, amt), "r", now)
				prev, exists := m.locks[ref]
				switch {
				case exists && prev.amount.Cmp(amt) == 0:
					if err != nil {
						rt.Fatalf("%s: idempotent lock failed: %v", step, err)
					}
				case exists:
					if !errors.Is(err, shared.ErrConflict) {
						rt.Fatalf("%s: relock with other amount: err %v, want ErrConflict", step, err)
					}
				case amt.Cmp(invFree(m)) > 0:
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: lock above free: err %v", step, err)
					}
				default:
					if err != nil {
						rt.Fatalf("%s: lock: %v", step, err)
					}
					m.locked.Add(m.locked, amt)
					m.locks[ref] = &invLock{amount: new(big.Int).Set(amt), remaining: new(big.Int).Set(amt)}
				}
			case 3:
				_, err := a.RecordUnlock(ref, "r", now)
				l, exists := m.locks[ref]
				if !exists {
					if !errors.Is(err, shared.ErrNotFound) {
						rt.Fatalf("%s: unlock unknown: err %v", step, err)
					}
				} else {
					if err != nil {
						rt.Fatalf("%s: unlock: %v", step, err)
					}
					m.locked.Sub(m.locked, l.remaining)
					l.remaining = new(big.Int)
					l.released = true
				}
			case 4:
				fill := shared.FillID(fmt.Sprintf("f-%d", i))
				_, err := a.RecordFillSettled(ref, fill, invMoney(rt, amt), now)
				l, exists := m.locks[ref]
				switch {
				case !exists:
					if !errors.Is(err, shared.ErrNotFound) {
						rt.Fatalf("%s: fill on unknown lock: err %v", step, err)
					}
				case amt.Cmp(l.remaining) > 0:
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: fill above remainder: err %v", step, err)
					}
				default:
					if err != nil {
						rt.Fatalf("%s: fill: %v", step, err)
					}
					l.remaining.Sub(l.remaining, amt)
					m.locked.Sub(m.locked, amt)
					m.total.Sub(m.total, amt)
					// A replay of the same fill ID changes nothing.
					if _, err := a.RecordFillSettled(ref, fill, invMoney(rt, amt), now); err != nil {
						rt.Fatalf("%s: fill replay: %v", step, err)
					}
				}
			}
			invCheck(rt, a, m, step)
		}
	})
}
