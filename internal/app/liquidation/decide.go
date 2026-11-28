package liquidation

import (
	"context"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/liquidation"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// inputs are the facts of a fill decision that come from outside the
// transaction: the reference price and the position's health at the venue (D-27).
type inputs struct {
	obs    liquidation.PriceObservation
	health liquidation.PositionHealth
}

// maxLTV stands for "far underwater" when the collateral is worth nothing.
const maxLTV = int64(1) << 40

// readInputs reads the reference price and the position. It returns nil when
// either is unavailable: the decision is then taken on a later tick.
func (s *Service) readInputs(ctx context.Context, venue shared.VenueID, pos shared.PositionID, asset shared.AssetID) *inputs {
	in, err := s.readSized(ctx, venue, pos, asset)
	if err != nil {
		return nil
	}
	return in
}

// readSized is readInputs that also reports the D-106 rejection: with restore sizing on, a market whose discount
// cap leaves no room for the target is an error wrapping shared.ErrInvalidValue instead of an unsized fill. An
// unavailable price or position is not an error (nil inputs, the decision waits).
func (s *Service) readSized(ctx context.Context, venue shared.VenueID, pos shared.PositionID, asset shared.AssetID) (*inputs, error) {
	po, err := s.env.Prices.Latest(ctx, asset)
	if err != nil {
		return nil, nil
	}
	pv, err := s.env.Venue.Position(ctx, venue, pos)
	if err != nil {
		return nil, nil
	}
	sizing, err := s.restoreSizing(venue, pv)
	if err != nil {
		return nil, err
	}
	return &inputs{
		obs:    liquidation.PriceObservation{Price: po.Price, ObservedAt: po.ObservedAt},
		health: liquidation.PositionHealth{LTVBasisPoints: ltvBP(pv, po.Price), Debt: pv.Debt, Sizing: sizing},
	}, nil
}

// restoreSizing is the fill sizing of D-95 (FR-LIQ-16) for the position, or nil
// when it is off (no underwater line configured) or cannot apply (no collateral,
// no LLTV, or a buffer that is not below the LLTV): the fill is then sized by D-28 alone.
func (s *Service) restoreSizing(venue shared.VenueID, pv ports.PositionView) (*liquidation.RestoreSizing, error) {
	cfg := s.env.Cfg
	lltv := pv.LiquidationThreshold.Value()
	if v, ok := cfg.LiquidationLTVBPByMarket[venue.String()]; ok {
		lltv = int64(v)
	}
	buffer := int64(cfg.TargetBufferBP)
	if cfg.UnderwaterLTVBP <= 0 || lltv < 1 || buffer < 0 || buffer >= lltv || !pv.Collateral.IsValid() || pv.Collateral.IsZero() {
		return nil, nil
	}
	limit, explicit := cfg.DefaultDiscountCapBP, false
	if v, ok := cfg.DiscountCapBPByMarket[venue.String()]; ok {
		limit, explicit = v, true
	}
	if bound := shared.BasisPointsDenominator - (lltv - buffer); int64(limit) >= bound {
		if !explicit {
			// PROVISIONAL D-121: only a market whose cap is configured explicitly is rejected at submit; the
			// unconfigured default cap is left to config validation, so the fill stays unsized (D-103(c)).
			return nil, nil
		}
		return nil, invalid("market %s: the discount cap %d bp leaves no room for the restore target (must be below %d bp, D-106)", venue, limit, bound)
	}
	return &liquidation.RestoreSizing{Collateral: pv.Collateral, LLTVBP: lltv, TargetBufferBP: buffer, UnderwaterLTVBP: int64(cfg.UnderwaterLTVBP)}, nil
}

// ltvBP is the loan-to-value of the position at the reference price in basis
// points, rounded up so a borderline position counts as the riskier one (D-27).
func ltvBP(pv ports.PositionView, ref shared.Price) int64 {
	value, err := shared.Notional(pv.Collateral, ref, shared.RoundDown)
	if err != nil || value.Sign() <= 0 || pv.Debt.Sign() < 0 {
		return maxLTV
	}
	num := new(big.Int).Mul(pv.Debt.Micros(), big.NewInt(shared.BasisPointsDenominator))
	q, r := new(big.Int).QuoRem(num, value.Micros(), new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() || q.Int64() > maxLTV {
		return maxLTV
	}
	return q.Int64()
}

// bookState is a CapacityBook loaded in a transaction.
type bookState struct {
	asset   shared.AssetID
	book    *capacity.Book
	version uint64
}

func (s *Service) loadBook(ctx context.Context, tx ports.Tx, asset shared.AssetID) (*bookState, error) {
	b, v, err := kit.LoadBook(ctx, tx, s.env.Cfg, asset)
	return &bookState{asset: asset, book: b, version: v}, err
}

func (b *bookState) save(ctx context.Context, tx ports.Tx) error {
	return tx.CapacityBooks().Save(ctx, b.book, b.asset, b.version)
}

// reserveFor reserves capacity for a Pending or Queued request and applies the
// result to it (FR-LIQ-04, FR-LIQ-06): the returned events are the book's
// followed by the request's. When nothing could be reserved, reserved is false,
// the request is unchanged and the events are the book's CapacityExhausted.
func (s *Service) reserveFor(b *bookState, req *liquidation.Request, phase shared.MarketPhase, now time.Time) (child *liquidation.Request, evs []events.DomainEvent, reserved bool, err error) {
	evs, err = b.book.Reserve(req.ID(), req.Quantity(), now)
	if err != nil {
		return nil, nil, false, err
	}
	r, ok := kit.First[events.CapacityReserved](evs)
	if !ok {
		return nil, evs, false, nil
	}
	child, rev, err := req.Reserve(r.Slices, phase, now)
	return child, append(evs, rev...), true, err
}

// decideFill takes the fill decision of a Reserved request (FR-LIQ-05,
// FR-LIQ-14, D-27, D-28, D-59, D-63): the legs are the reservation slices at the
// discounted reference price, the domain checks health, staleness and the
// maximum discount, and the book pins the slices Settling, releases the unused
// part of a debt-capped leg or releases everything when the fill is refused. It
// reports decided false, with nothing changed, when the decision must wait (a
// stale price, a discount above the request's maximum); an error means the
// request and the book are inconsistent.
func (s *Service) decideFill(req *liquidation.Request, book *capacity.Book, in *inputs, phase shared.MarketPhase, now time.Time) ([]events.DomainEvent, bool, error) {
	if now.Sub(in.obs.ObservedAt) > s.env.Cfg.StalenessLimit {
		return nil, false, nil
	}
	slices := req.Slices()
	legs := make([]events.FillLeg, len(slices))
	for i, sl := range slices {
		dp, err := shared.NewDiscountedPrice(in.obs.Price, sl.Discount)
		if err != nil {
			return nil, false, nil
		}
		legs[i] = events.FillLeg{
			FillID: shared.FillID(s.env.IDs.New()), RequestID: req.ID(), ProviderID: sl.ProviderID,
			CommitmentID: sl.CommitmentID, ReservationID: sl.ReservationID, Quantity: sl.Quantity, Price: dp.Price(),
		}
	}
	_, evs, err := req.DecideFill(liquidation.FillDecision{
		Phase: phase, Observation: in.obs, StalenessLimit: s.env.Cfg.StalenessLimit, Health: in.health, Legs: legs,
	}, now)
	if err != nil {
		return nil, false, nil
	}
	bev, err := pinOrRelease(book, slices, evs, now)
	if err != nil {
		return nil, false, err
	}
	return append(evs, bev...), true, nil
}

// pinOrRelease applies a decided fill to the slices of the request (D-59, D-63).
// A kept leg pins its slice Settling at the leg's quantity, which releases the
// unused part of a debt-capped slice; a leg dropped by the debt cap releases its
// slice (reason cancelled, D-L9-08); a refused fill releases every slice.
func pinOrRelease(book *capacity.Book, slices []events.ReservationSlice, evs []events.DomainEvent, now time.Time) ([]events.DomainEvent, error) {
	settling, decided := kit.First[events.LiquidationSettling](evs)
	var out []events.DomainEvent
	for _, sl := range slices {
		var bev []events.DomainEvent
		var err error
		switch qty, kept := keptQuantity(settling.Legs, sl.ReservationID); {
		case !decided:
			bev, err = book.Release(sl.ReservationID, events.ReleaseReasonFillRefused, now)
		case kept:
			bev, err = book.Pin(sl.ReservationID, qty, now)
		default:
			bev, err = book.Release(sl.ReservationID, events.ReleaseReasonCancelled, now)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, bev...)
	}
	return out, nil
}

func keptQuantity(legs []events.FillLeg, id shared.ReservationID) (shared.Quantity, bool) {
	for _, l := range legs {
		if l.ReservationID == id {
			return l.Quantity, true
		}
	}
	return shared.Quantity{}, false
}
