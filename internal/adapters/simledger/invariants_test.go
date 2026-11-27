package simledger

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Invariant-author property tests for the simledger adapter (SRS 3.5, 9.3): I7 conservation across fills and
// "locked <= escrowed for every provider at all times", under random command sequences with clock ticks.

type invFill struct {
	ins    ports.SettlementInstruction
	amount *big.Int
	qty    *big.Int
}

type invLockM struct {
	owner             shared.ProviderID
	amount, remaining *big.Int
	released          bool
}

type invWorld struct {
	provs     []shared.ProviderID
	total     map[shared.ProviderID]*big.Int
	locked    map[shared.ProviderID]*big.Int
	locks     map[ports.LockRef]*invLockM
	fills     map[shared.FillID]invFill
	venues    []shared.VenueID
	positions map[shared.VenueID]shared.PositionID
	startColl *big.Int
	sumVenue  map[shared.VenueID]*big.Int
	sumColl   map[shared.ProviderID]*big.Int
	depMinWd  *big.Int
	fillSum   *big.Int
}

func invBig(n int64) *big.Int { return big.NewInt(n) }

func invMoneyOf(rt *rapid.T, v *big.Int) shared.Money {
	m, err := shared.NewMoney(new(big.Int).Set(v))
	if err != nil {
		rt.Fatalf("NewMoney: %v", err)
	}
	return m
}

func invAsset(rt *rapid.T) shared.AssetID {
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		rt.Fatal(err)
	}
	return a
}

func invCheckWorld(rt *rapid.T, l *Ledger, w *invWorld, a shared.AssetID, step string) {
	rt.Helper()
	totalAll := new(big.Int)
	for _, p := range w.provs {
		b, err := l.Balances(ctx, p)
		if err != nil {
			rt.Fatalf("%s: Balances(%s): %v", step, p, err)
		}
		if b.Locked.Cmp(b.Total) > 0 {
			rt.Fatalf("%s: %s locked %s exceeds escrowed %s", step, p, b.Locked, b.Total)
		}
		if b.Total.Sign() < 0 || b.Locked.Sign() < 0 || b.Free.Sign() < 0 {
			rt.Fatalf("%s: %s negative balance %+v", step, p, b)
		}
		if sum, _ := b.Locked.Add(b.Free); !sum.Equal(b.Total) {
			rt.Fatalf("%s: %s locked %s + free %s != total %s", step, p, b.Locked, b.Free, b.Total)
		}
		if b.Total.Micros().Cmp(w.total[p]) != 0 || b.Locked.Micros().Cmp(w.locked[p]) != 0 {
			rt.Fatalf("%s: %s balances %s/%s, model %s/%s", step, p, b.Total, b.Locked, w.total[p], w.locked[p])
		}
		totalAll.Add(totalAll, b.Total.Micros())
	}
	// I7 money side: everything deposited and not withdrawn is either still in escrow or at the venue.
	venueAll := new(big.Int)
	for _, v := range w.venues {
		got := l.VenueReceived(v).Micros()
		if got.Cmp(w.sumVenue[v]) != 0 {
			rt.Fatalf("%s: venue %s received %s, model %s", step, v, got, w.sumVenue[v])
		}
		venueAll.Add(venueAll, got)
	}
	if venueAll.Cmp(w.fillSum) != 0 {
		rt.Fatalf("%s: venues received %s, escrow debited by fills %s", step, venueAll, w.fillSum)
	}
	if conserved := new(big.Int).Add(totalAll, venueAll); conserved.Cmp(w.depMinWd) != 0 {
		rt.Fatalf("%s: escrow %s + venue %s = %s, deposits - withdrawals %s", step, totalAll, venueAll, conserved, w.depMinWd)
	}
	// I7 token side: tokens out of positions == tokens credited to providers.
	out := new(big.Int)
	for _, v := range w.venues {
		ps, ok := l.Position(v, w.positions[v])
		if !ok {
			rt.Fatalf("%s: position of %s vanished", step, v)
		}
		out.Add(out, new(big.Int).Sub(w.startColl, ps.Collateral.Units()))
	}
	in := new(big.Int)
	for _, p := range w.provs {
		got := l.CollateralOf(p, a).Units()
		if got.Cmp(w.sumColl[p]) != 0 {
			rt.Fatalf("%s: %s collateral %s, model %s", step, p, got, w.sumColl[p])
		}
		in.Add(in, got)
	}
	if in.Cmp(out) != 0 {
		rt.Fatalf("%s: tokens credited to providers %s != tokens out of positions %s", step, in, out)
	}
}

func TestI7_PropertyLedgerConservationUnderRandomCommands(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		clk := fakeclock.New(t0)
		l := New(clk)
		a := invAsset(rt)
		oracle, _ := shared.ParsePrice("100")
		l.SetOraclePrice(a, oracle)
		w := &invWorld{
			provs:     []shared.ProviderID{"p-1", "p-2", "p-3"},
			total:     map[shared.ProviderID]*big.Int{},
			locked:    map[shared.ProviderID]*big.Int{},
			locks:     map[ports.LockRef]*invLockM{},
			fills:     map[shared.FillID]invFill{},
			venues:    []shared.VenueID{"venue-a", "venue-b"},
			positions: map[shared.VenueID]shared.PositionID{"venue-a": "0x00000000000000000000000000000000000000a1", "venue-b": "0x00000000000000000000000000000000000000b2"},
			sumVenue:  map[shared.VenueID]*big.Int{},
			sumColl:   map[shared.ProviderID]*big.Int{},
			depMinWd:  new(big.Int), fillSum: new(big.Int),
		}
		w.startColl, _ = new(big.Int).SetString("100000000000000000000000", 10) // 100000 tokens
		coll, _ := shared.NewQuantity(new(big.Int).Set(w.startColl))
		for _, p := range w.provs {
			if err := l.RegisterProvider(ctx, p, "0x"+string(p)); err != nil {
				rt.Fatal(err)
			}
			w.total[p], w.locked[p], w.sumColl[p] = new(big.Int), new(big.Int), new(big.Int)
		}
		hugeDebt, _ := shared.ParseMoney("1000000000")
		for _, v := range w.venues {
			w.sumVenue[v] = new(big.Int)
			if err := l.OpenPosition(v, w.positions[v], a, coll, hugeDebt); err != nil {
				rt.Fatal(err)
			}
		}
		invCheckWorld(rt, l, w, a, "init")

		refIDs := []string{"r1", "r2", "r3", "r4"}
		n := rapid.IntRange(1, 80).Draw(rt, "steps")
		fillSeq := 0
		for i := 0; i < n; i++ {
			clk.Advance(time.Duration(rapid.IntRange(0, 900).Draw(rt, "tick")) * time.Second)
			step := fmt.Sprintf("step %d", i)
			p := rapid.SampledFrom(w.provs).Draw(rt, "prov")
			ref := ports.LockRef{Purpose: events.LockPurposeCommitment, ID: rapid.SampledFrom(refIDs).Draw(rt, "ref")}
			if rapid.Bool().Draw(rt, "bid") {
				ref.Purpose = events.LockPurposeBid
			}
			switch rapid.IntRange(0, 6).Draw(rt, "op") {
			case 0:
				amt := invBig(rapid.Int64Range(1, 20_000_000_000).Draw(rt, "dep"))
				if _, err := l.Deposit(ctx, p, invMoneyOf(rt, amt)); err != nil {
					rt.Fatalf("%s deposit: %v", step, err)
				}
				w.total[p].Add(w.total[p], amt)
				w.depMinWd.Add(w.depMinWd, amt)
			case 1:
				amt := invBig(rapid.Int64Range(1, 25_000_000_000).Draw(rt, "wd"))
				_, err := l.Withdraw(ctx, p, invMoneyOf(rt, amt))
				if amt.Cmp(new(big.Int).Sub(w.total[p], w.locked[p])) > 0 {
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: withdraw above free: err %v", step, err)
					}
				} else if err != nil {
					rt.Fatalf("%s: withdraw: %v", step, err)
				} else {
					w.total[p].Sub(w.total[p], amt)
					w.depMinWd.Sub(w.depMinWd, amt)
				}
			case 2:
				amt := invBig(rapid.Int64Range(1, 15_000_000_000).Draw(rt, "lock"))
				_, err := l.Lock(ctx, ref, p, invMoneyOf(rt, amt))
				prev, exists := w.locks[ref]
				switch {
				case exists && (prev.owner != p || prev.amount.Cmp(amt) != 0):
					if !errors.Is(err, shared.ErrConflict) {
						rt.Fatalf("%s: relock differing: err %v", step, err)
					}
				case exists:
					if err != nil {
						rt.Fatalf("%s: idempotent lock: %v", step, err)
					}
				case amt.Cmp(new(big.Int).Sub(w.total[p], w.locked[p])) > 0:
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: lock above free: err %v", step, err)
					}
				default:
					if err != nil {
						rt.Fatalf("%s: lock: %v", step, err)
					}
					w.locked[p].Add(w.locked[p], amt)
					w.locks[ref] = &invLockM{owner: p, amount: new(big.Int).Set(amt), remaining: new(big.Int).Set(amt)}
				}
			case 3:
				rc, err := l.Unlock(ctx, ref)
				lm, exists := w.locks[ref]
				if !exists {
					if !errors.Is(err, shared.ErrNotFound) {
						rt.Fatalf("%s: unlock unknown: err %v", step, err)
					}
				} else {
					if err != nil {
						rt.Fatalf("%s: unlock: %v", step, err)
					}
					if rc.Amount.Micros().Cmp(lm.remaining) != 0 {
						rt.Fatalf("%s: unlock released %s, remainder %s", step, rc.Amount, lm.remaining)
					}
					w.locked[lm.owner].Sub(w.locked[lm.owner], lm.remaining)
					lm.remaining, lm.released = new(big.Int), true
				}
			case 4, 5: // execute a fill at a price within the floor, by the lock owner
				lm, exists := w.locks[ref]
				if !exists {
					continue
				}
				v := rapid.SampledFrom(w.venues).Draw(rt, "venue")
				qu := new(big.Int).Mul(invBig(rapid.Int64Range(1, 50_000).Draw(rt, "qthousandths")), invBig(1_000_000_000_000_000))
				q, _ := shared.NewQuantity(qu)
				pm := invBig(rapid.Int64Range(95_000_000, 100_000_000).Draw(rt, "px"))
				px, _ := shared.NewPrice(pm)
				proceeds, err := shared.Notional(q, px, shared.RoundDown)
				if err != nil {
					rt.Fatal(err)
				}
				fillSeq++
				fid := shared.FillID(fmt.Sprintf("fill-%d", fillSeq))
				mx, _ := shared.NewBasisPoints(500)
				ins := ports.SettlementInstruction{
					FillID: fid, VenueID: v, PositionID: w.positions[v], Asset: a, ProviderID: lm.owner, Lock: ref,
					Quantity: q, Price: px, Proceeds: proceeds, ReferencePrice: oracle, MaxDiscount: mx,
				}
				rc, err := l.Execute(ctx, ins)
				pmicros := proceeds.Micros()
				if lm.released || pmicros.Cmp(lm.remaining) > 0 {
					if !errors.Is(err, shared.ErrInsufficientEscrow) {
						rt.Fatalf("%s: fill above lock remainder: err %v", step, err)
					}
					if ok, _ := l.FillSettled(ctx, fid); ok {
						rt.Fatalf("%s: failed fill reported settled", step)
					}
				} else {
					if err != nil {
						rt.Fatalf("%s: execute: %v", step, err)
					}
					if rc.Amount.Micros().Cmp(pmicros) != 0 {
						rt.Fatalf("%s: receipt amount %s != proceeds %s", step, rc.Amount, proceeds)
					}
					lm.remaining.Sub(lm.remaining, pmicros)
					w.locked[lm.owner].Sub(w.locked[lm.owner], pmicros)
					w.total[lm.owner].Sub(w.total[lm.owner], pmicros)
					w.sumVenue[v].Add(w.sumVenue[v], pmicros)
					w.fillSum.Add(w.fillSum, pmicros)
					w.sumColl[lm.owner].Add(w.sumColl[lm.owner], qu)
					w.fills[fid] = invFill{ins: ins, amount: pmicros, qty: qu}
					if ok, err := l.FillSettled(ctx, fid); err != nil || !ok {
						rt.Fatalf("%s: settled fill not reported settled (%v, %v)", step, ok, err)
					}
				}
			case 6: // replay of an already settled fill: nothing moves
				if len(w.fills) == 0 {
					continue
				}
				ids := make([]string, 0, len(w.fills))
				for id := range w.fills {
					ids = append(ids, string(id))
				}
				sort.Strings(ids)
				f := w.fills[shared.FillID(rapid.SampledFrom(ids).Draw(rt, "replay"))]
				rc, err := l.Execute(ctx, f.ins)
				if err != nil {
					rt.Fatalf("%s: replay: %v", step, err)
				}
				if !rc.AlreadySettled || rc.Amount.Micros().Cmp(f.amount) != 0 {
					rt.Fatalf("%s: replay receipt %+v, want AlreadySettled with amount %s", step, rc, f.amount)
				}
			}
			invCheckWorld(rt, l, w, a, step)
		}
	})
}

func TestI7_PropertyLedgerFailedExecuteChangesNothing(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		clk := fakeclock.New(t0)
		l := New(clk)
		a := invAsset(rt)
		oracle, _ := shared.ParsePrice("100")
		l.SetOraclePrice(a, oracle)
		if err := l.RegisterProvider(ctx, "p-1", "0xp1"); err != nil {
			rt.Fatal(err)
		}
		coll, _ := shared.ParseQuantity("1000")
		debt, _ := shared.ParseMoney("1000000")
		if err := l.OpenPosition("venue-a", "0x00000000000000000000000000000000000000a1", a, coll, debt); err != nil {
			rt.Fatal(err)
		}
		lockAmt := invBig(rapid.Int64Range(1_000_000, 5_000_000_000).Draw(rt, "lock"))
		if _, err := l.Deposit(ctx, "p-1", invMoneyOf(rt, new(big.Int).Mul(lockAmt, invBig(2)))); err != nil {
			rt.Fatal(err)
		}
		ref := ports.LockRef{Purpose: events.LockPurposeCommitment, ID: "c-1"}
		if _, err := l.Lock(ctx, ref, "p-1", invMoneyOf(rt, lockAmt)); err != nil {
			rt.Fatal(err)
		}
		before, _ := l.Balances(ctx, "p-1")
		// Quantity deliberately large: proceeds usually exceed the lock.
		qu := new(big.Int).Mul(invBig(rapid.Int64Range(1, 100_000).Draw(rt, "q")), invBig(1_000_000_000_000_000))
		q, _ := shared.NewQuantity(qu)
		px, _ := shared.NewPrice(invBig(rapid.Int64Range(95_000_000, 100_000_000).Draw(rt, "px")))
		proceeds, _ := shared.Notional(q, px, shared.RoundDown)
		mx, _ := shared.NewBasisPoints(500)
		_, err := l.Execute(ctx, ports.SettlementInstruction{
			FillID: "f-1", VenueID: "venue-a", PositionID: "0x00000000000000000000000000000000000000a1", Asset: a,
			ProviderID: "p-1", Lock: ref, Quantity: q, Price: px, Proceeds: proceeds, ReferencePrice: oracle, MaxDiscount: mx,
		})
		if proceeds.Micros().Cmp(lockAmt) > 0 {
			if !errors.Is(err, shared.ErrInsufficientEscrow) {
				rt.Fatalf("err %v, want ErrInsufficientEscrow", err)
			}
			after, _ := l.Balances(ctx, "p-1")
			if after != before {
				rt.Fatalf("failed Execute moved balances: %+v -> %+v", before, after)
			}
			if !l.VenueReceived("venue-a").IsZero() || !l.CollateralOf("p-1", a).IsZero() {
				rt.Fatalf("failed Execute moved venue funds or tokens")
			}
			ps, _ := l.Position("venue-a", "0x00000000000000000000000000000000000000a1")
			if !ps.Collateral.Equal(coll) {
				rt.Fatalf("failed Execute changed position collateral")
			}
		} else if err != nil {
			rt.Fatalf("covered fill failed: %v", err)
		}
	})
}
