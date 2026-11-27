package evm

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// refRoute is the built-in Route of a venue ID served by RefVenue contracts: fills go to FacilityEscrow.settleFill.
type refRoute struct {
	s       *Settlement
	venue   shared.VenueID
	markets map[shared.AssetID]Market
}

var _ Route = (*refRoute)(nil)

// Settle implements Route: FacilityEscrow.settleFill(fill) signed by the operator.
func (r *refRoute) Settle(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	market, ok := r.markets[ins.Asset]
	if !ok {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: venue %s has no market for asset %s", shared.ErrNotFound, r.venue, ins.Asset)
	}
	pr, err := r.s.provider(ins.ProviderID)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	fill, err := fillOf(ins, market, pr)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	data, err := r.s.abis.escrow.Pack("settleFill", fill)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: packing settleFill: %w", err)
	}
	rc, err := r.settle(ctx, data, ins.FillID)
	if errors.Is(err, errFillAlreadySettled) { // lost the race with another settlement of the same fill ID (D-23)
		return r.answerFromChain(ctx, ins.FillID, err)
	}
	return rc, err
}

func (r *refRoute) settle(ctx context.Context, data []byte, id shared.FillID) (ports.SettlementReceipt, error) {
	rcpt, err := r.s.snd.send(ctx, r.s.cfg.Operator, r.s.cfg.Escrow, data)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	for _, l := range rcpt.Logs {
		if l.Address != r.s.cfg.Escrow {
			continue
		}
		ev, perr := r.s.escrow.ParseFillSettled(*l)
		if perr != nil {
			continue
		}
		return r.fillReceipt(ev, r.s.cfg.Clock.Now(), id)
	}
	return ports.SettlementReceipt{}, fmt.Errorf("evm: transaction %s emitted no FillSettled", rcpt.TxHash)
}

func (r *refRoute) answerFromChain(ctx context.Context, id shared.FillID, cause error) (ports.SettlementReceipt, error) {
	rc, found, err := r.Lookup(ctx, id)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	if !found {
		return ports.SettlementReceipt{}, cause
	}
	return rc, nil
}

// fillOf converts a domain instruction to the escrow's Fill struct (D-12: both conversions are exact).
func fillOf(ins ports.SettlementInstruction, m Market, pr *provider) (bindings.IFacilityEscrowFill, error) {
	qty, err := StockUnits(ins.Quantity)
	if err != nil {
		return bindings.IFacilityEscrowFill{}, err
	}
	usdc, err := USDCUnits(ins.Proceeds)
	if err != nil {
		return bindings.IFacilityEscrowFill{}, err
	}
	return bindings.IFacilityEscrowFill{
		FillId: FillIDHash(ins.FillID), LockRef: LockRefID(ins.Lock), Venue: m.RefVenue, PositionId: PositionBytes32(ins.PositionID),
		Provider: pr.address, CollateralQty: qty, UsdcAmount: usdc, MaxDiscountBps: uint16(ins.MaxDiscount.Value()),
	}, nil
}

// fillReceipt builds the receipt of a FillSettled event. The reference is the transaction hash of the event.
func (r *refRoute) fillReceipt(ev *bindings.FacilityEscrowFillSettled, at time.Time, id shared.FillID) (ports.SettlementReceipt, error) {
	paid, err := MoneyFromUSDC(ev.UsdcPaid)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	bad, err := MoneyFromUSDC(ev.BadDebt)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	return ports.SettlementReceipt{Reference: ev.Raw.TxHash.Hex(), FillID: id, SettledAt: at, Amount: paid, BadDebt: bad}, nil
}

// Lookup implements Route: FacilityEscrow.isFillSettled by the fill ID's hash, the receipt rebuilt from FillSettled.
func (r *refRoute) Lookup(ctx context.Context, id shared.FillID) (ports.SettlementReceipt, bool, error) {
	hash := FillIDHash(id)
	settled, err := r.s.escrow.IsFillSettled(&bind.CallOpts{Context: ctx}, hash)
	if err != nil {
		return ports.SettlementReceipt{}, false, fmt.Errorf("evm: isFillSettled: %w", err)
	}
	if !settled {
		return ports.SettlementReceipt{}, false, nil
	}
	it, err := r.s.escrow.FilterFillSettled(&bind.FilterOpts{Start: r.s.cfg.FromBlock, Context: ctx}, [][32]byte{hash}, nil, nil)
	if err != nil {
		return ports.SettlementReceipt{}, false, fmt.Errorf("evm: FillSettled events: %w", err)
	}
	defer func() { _ = it.Close() }()
	if !it.Next() {
		if err := it.Error(); err != nil {
			return ports.SettlementReceipt{}, false, fmt.Errorf("evm: FillSettled events: %w", err)
		}
		return ports.SettlementReceipt{}, false, fmt.Errorf("evm: fill %q is settled but has no FillSettled event after block %d", id, r.s.cfg.FromBlock)
	}
	at, err := r.blockTime(ctx, it.Event.Raw)
	if err != nil {
		return ports.SettlementReceipt{}, false, err
	}
	rc, err := r.fillReceipt(it.Event, at, id)
	if err != nil {
		return ports.SettlementReceipt{}, false, err
	}
	rc.AlreadySettled = true
	return rc, true, nil
}

// blockTime is the timestamp of the block that holds a log.
func (r *refRoute) blockTime(ctx context.Context, l types.Log) (time.Time, error) {
	h, err := r.s.cfg.Client.HeaderByHash(ctx, l.BlockHash)
	if err != nil {
		return time.Time{}, fmt.Errorf("evm: block %s: %w", l.BlockHash, err)
	}
	return time.Unix(int64(h.Time), 0).UTC(), nil
}
