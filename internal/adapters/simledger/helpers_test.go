package simledger

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var t0 = time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)

var ctx = context.Background()

const (
	prov1 shared.ProviderID = "prov-1"
	prov2 shared.ProviderID = "prov-2"
	venue shared.VenueID    = "venue-ref"
	posA  shared.PositionID = "0x00000000000000000000000000000000000000aa"
)

func money(t testing.TB, s string) shared.Money {
	t.Helper()
	m, err := shared.ParseMoney(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func price(t testing.TB, s string) shared.Price {
	t.Helper()
	p, err := shared.ParsePrice(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func qty(t testing.TB, s string) shared.Quantity {
	t.Helper()
	q, err := shared.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func bp(t testing.TB, v int64) shared.BasisPoints {
	t.Helper()
	b, err := shared.NewBasisPoints(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func asset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("TSLAx", "base", "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func otherAsset(t testing.TB) shared.AssetID {
	t.Helper()
	a, err := shared.NewAssetID("NVDAx", "base", "0xdef")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func cref(id string) ports.LockRef {
	return ports.LockRef{Purpose: events.LockPurposeCommitment, ID: id}
}
func bref(id string) ports.LockRef { return ports.LockRef{Purpose: events.LockPurposeBid, ID: id} }

// rig is a ledger with a controllable clock, provider prov-1 registered, oracle price 100 for TSLAx.
type rig struct {
	t   testing.TB
	l   *Ledger
	clk *fakeclock.Clock
}

func newRig(t testing.TB) *rig {
	t.Helper()
	clk := fakeclock.New(t0)
	l := New(clk)
	l.SetOraclePrice(asset(t), price(t, "100"))
	if err := l.RegisterProvider(ctx, prov1, "0xA1"); err != nil {
		t.Fatal(err)
	}
	return &rig{t: t, l: l, clk: clk}
}

// funded deposits `amount` for prov-1.
func fundedRig(t testing.TB, amount string) *rig {
	t.Helper()
	r := newRig(t)
	r.deposit(prov1, amount)
	return r
}

func (r *rig) deposit(p shared.ProviderID, amount string) ports.SettlementReceipt {
	r.t.Helper()
	rc, err := r.l.Deposit(ctx, p, money(r.t, amount))
	if err != nil {
		r.t.Fatalf("Deposit: %v", err)
	}
	return rc
}

func (r *rig) lock(ref ports.LockRef, p shared.ProviderID, amount string) ports.SettlementReceipt {
	r.t.Helper()
	rc, err := r.l.Lock(ctx, ref, p, money(r.t, amount))
	if err != nil {
		r.t.Fatalf("Lock: %v", err)
	}
	return rc
}

func (r *rig) bal(p shared.ProviderID) ports.EscrowBalances {
	r.t.Helper()
	b, err := r.l.Balances(ctx, p)
	if err != nil {
		r.t.Fatalf("Balances: %v", err)
	}
	return b
}

func (r *rig) wantBal(p shared.ProviderID, total, locked, free string) {
	r.t.Helper()
	b := r.bal(p)
	for _, c := range []struct {
		n   string
		got shared.Money
		w   string
	}{{"Total", b.Total, total}, {"Locked", b.Locked, locked}, {"Free", b.Free, free}} {
		if !c.got.IsValid() || !c.got.Equal(money(r.t, c.w)) {
			r.t.Fatalf("%s balance %s = %s, want %s", p, c.n, c.got, c.w)
		}
	}
}

// ins builds an instruction for prov-1 drawing on commitment lock c-1: quantity q at price p, proceeds as given.
func ins(t testing.TB, fill, q, p, proceeds string) ports.SettlementInstruction {
	t.Helper()
	return ports.SettlementInstruction{
		FillID: shared.FillID(fill), VenueID: venue, PositionID: posA, Asset: asset(t), ProviderID: prov1,
		Lock: cref("c-1"), Quantity: qty(t, q), Price: price(t, p), Proceeds: money(t, proceeds),
		ReferencePrice: price(t, "100"), MaxDiscount: bp(t, 500),
	}
}

func wantErr(t testing.TB, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is %v", err, target)
	}
}

func wantReceipt(t testing.TB, rc ports.SettlementReceipt, amount string, already bool, at time.Time) {
	t.Helper()
	if rc.Reference == "" {
		t.Fatal("receipt has no reference")
	}
	if !rc.Amount.IsValid() || !rc.Amount.Equal(money(t, amount)) {
		t.Fatalf("receipt Amount = %s, want %s", rc.Amount, amount)
	}
	if !rc.BadDebt.IsValid() {
		t.Fatal("receipt BadDebt must be a valid Money (D-62)")
	}
	if rc.AlreadySettled != already {
		t.Fatalf("AlreadySettled = %v, want %v", rc.AlreadySettled, already)
	}
	if !rc.SettledAt.Equal(at) {
		t.Fatalf("SettledAt = %v, want %v", rc.SettledAt, at)
	}
}

func wantMoney(t testing.TB, what string, got shared.Money, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(money(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}

func wantQty(t testing.TB, what string, got shared.Quantity, want string) {
	t.Helper()
	if !got.IsValid() || !got.Equal(qty(t, want)) {
		t.Fatalf("%s = %s, want %s", what, got, want)
	}
}
