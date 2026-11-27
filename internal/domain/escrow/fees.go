package escrow

import (
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// AccruedFees returns the sum of every FeeLedger entry, accrued and finalised: fees owed to the provider.
func (a *ProviderAccount) AccruedFees() shared.Money {
	sum := shared.ZeroMoney()
	for _, f := range a.fees {
		sum = add(sum, f.fee)
	}
	return sum
}

// Fee returns the FeeLedger entry of a commitment.
func (a *ProviderAccount) Fee(id shared.CommitmentID) (FeeEntry, bool) {
	f, ok := a.fees[id]
	if !ok {
		return FeeEntry{}, false
	}
	return FeeEntry{CommitmentID: id, Fee: f.fee, State: f.state}, true
}

// AccrueFee records the commitment's fee in the FeeLedger at activation (FR-COM-10, D-17): fee bp x quantity x
// reference price, rounded UP. No balance changes. It raises FeeAccrued.
func (a *ProviderAccount) AccrueFee(spec FeeSpec, now time.Time) ([]events.Event, error) {
	if !spec.CommitmentID.IsValid() || !spec.Quantity.IsValid() || spec.Quantity.IsZero() || !spec.ReferencePrice.IsValid() {
		return nil, fmt.Errorf("%w: fee needs commitment, positive quantity and valid price", shared.ErrInvalidValue)
	}
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if _, ok := a.fees[spec.CommitmentID]; ok {
		return nil, fmt.Errorf("%w: fee of commitment %s already accrued", shared.ErrConflict, spec.CommitmentID)
	}
	fee := feeRoundedUpOnce(spec)
	a.fees[spec.CommitmentID] = &feeEntry{fee: fee, state: FeeStateAccrued}
	return []events.Event{events.FeeAccrued{Meta: a.nextMeta(now), ProviderID: a.id, CommitmentID: spec.CommitmentID, Fee: fee}}, nil
}

// FinalizeFee finalises the commitment's fee on CommitmentExpired or CommitmentExhausted (D-54, D-60). A
// commitment with no entry and an already finalised entry are no-ops (D-L4-03). It raises FeeFinalized.
func (a *ProviderAccount) FinalizeFee(id shared.CommitmentID, now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	f, ok := a.fees[id]
	if !ok || f.state == FeeStateFinalized {
		return nil, nil
	}
	f.state = FeeStateFinalized
	return []events.Event{events.FeeFinalized{Meta: a.nextMeta(now), ProviderID: a.id, CommitmentID: id, Fee: f.fee}}, nil
}

// feeRoundedUpOnce computes ceil(quantity x price x bp / (10^QuantityDecimals x 10^4)) in one exact step, so the
// fee is rounded UP exactly once (D-L4-05) and never exceeds the exact ceiling.
func feeRoundedUpOnce(spec FeeSpec) shared.Money {
	num := new(big.Int).Mul(spec.Quantity.Units(), spec.ReferencePrice.Micros())
	num.Mul(num, big.NewInt(spec.FeeBP.Value()))
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)
	den.Mul(den, big.NewInt(shared.BasisPointsDenominator))
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	m, _ := shared.NewMoney(q)
	return m
}
