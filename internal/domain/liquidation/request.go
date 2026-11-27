package liquidation

import (
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// IDSource issues the unique identifiers the aggregates need for event IDs and
// child request IDs. ports.IDGenerator satisfies it; the domain does not import
// ports, so it declares the one method it needs. The simulation adapter is
// deterministic, so the aggregates must draw IDs only from this source.
type IDSource interface {
	// New returns a fresh unique identifier.
	New() string
}

// ErrDiscountExceedsMaximum is returned by Request.DecideFill when a commitment
// leg's discount at the fill's reference price exceeds the request's maximum
// acceptable discount (FR-LIQ-05). It wraps shared.ErrInvalidValue; the request
// stays Reserved and may be retried with a fresher price.
var ErrDiscountExceedsMaximum = fmt.Errorf("discount exceeds the request maximum: %w", shared.ErrInvalidValue)

// NewRequestParams are the submission fields of a LiquidationRequest (FR-LIQ-01).
type NewRequestParams struct {
	// ID identifies the request; must be valid.
	ID shared.RequestID
	// Venue is the submitting venue; must be valid.
	Venue shared.VenueID
	// Position is the borrower position; must be valid.
	Position shared.PositionID
	// Asset is the collateral asset; must be valid.
	Asset shared.AssetID
	// Quantity is the collateral quantity to sell; must be positive.
	Quantity shared.Quantity
	// MaxDiscount is the venue's maximum acceptable discount.
	MaxDiscount shared.BasisPoints
	// EligibleAt is the eligibility time; must be non-zero.
	EligibleAt time.Time
	// Sequence is the global sequence number; must be valid.
	Sequence shared.Sequence
	// HealthFactor is the venue-reported health factor, 10 000 is 1.0. The
	// submission sanity check (D-27, D-47) requires it below 10 000.
	HealthFactor shared.BasisPoints
	// EstimatedShortfall is the venue's estimated shortfall (FR-LIQ-07); a valid, non-negative Money.
	EstimatedShortfall shared.Money
	// Phase is the asset's phase last applied by the Scheduler (D-67); Open is rejected with ErrMarketOpen (FR-LIQ-02).
	Phase shared.MarketPhase
}

// Request is the LiquidationRequest aggregate root: one per request. It moves
// through the ten states of shared.RequestState (D-14, D-23) and carries its
// eligibility time and global Sequence, which together define FIFO order (I5).
//
// Every transition is a behaviour method that returns the events it raised and
// never reads the wall clock; invalid transitions return
// shared.ErrInvalidTransition and change nothing. There are no setters.
type Request struct {
	ids          IDSource
	id           shared.RequestID
	venue        shared.VenueID
	position     shared.PositionID
	asset        shared.AssetID
	qty          shared.Quantity
	maxDiscount  shared.BasisPoints
	eligibleAt   time.Time
	seq          shared.Sequence
	health       shared.BasisPoints
	shortfallEst shared.Money
	state        shared.RequestState
	cancelReason shared.CancelReason
	parent       shared.RequestID
	auction      shared.AuctionID
	slices       []events.ReservationSlice
	legs         []legRecord
	refusedAt    time.Time
	lastError    string
	updated      time.Time
}

// NewRequest validates the submission and returns a Pending request with its
// LiquidationRequested event (FR-LIQ-01, FR-LIQ-02, FR-LIQ-03). Invalid fields
// return shared.ErrInvalidValue; an Open phase returns shared.ErrMarketOpen.
func NewRequest(p NewRequestParams, ids IDSource, now time.Time) (*Request, []events.Event, error) {
	if ids == nil || now.IsZero() {
		return nil, nil, fmt.Errorf("%w: request needs an id source and a time", shared.ErrInvalidValue)
	}
	if err := validateParams(p); err != nil {
		return nil, nil, err
	}
	r := &Request{ids: ids, id: p.ID, venue: p.Venue, position: p.Position, asset: p.Asset, qty: p.Quantity,
		maxDiscount: p.MaxDiscount, eligibleAt: p.EligibleAt, seq: p.Sequence, health: p.HealthFactor,
		shortfallEst: p.EstimatedShortfall, state: shared.RequestStatePending}
	ev := events.LiquidationRequested{Meta: r.meta(now), RequestID: r.id, VenueID: r.venue, PositionID: r.position,
		Asset: r.asset, Quantity: r.qty, MaxDiscount: r.maxDiscount, EligibleAt: r.eligibleAt, Sequence: r.seq,
		HealthFactor: r.health, EstimatedShortfall: r.shortfallEst}
	return r, []events.Event{ev}, nil
}

// ID returns the request ID.
func (r *Request) ID() shared.RequestID {
	return r.id
}

// Venue returns the owning venue.
func (r *Request) Venue() shared.VenueID {
	return r.venue
}

// Position returns the borrower position.
func (r *Request) Position() shared.PositionID {
	return r.position
}

// Asset returns the collateral asset.
func (r *Request) Asset() shared.AssetID {
	return r.asset
}

// Quantity returns the quantity the request currently stands for (changes on split and debt cap, D-49, D-59).
func (r *Request) Quantity() shared.Quantity {
	return r.qty
}

// MaxDiscount returns the maximum acceptable discount.
func (r *Request) MaxDiscount() shared.BasisPoints {
	return r.maxDiscount
}

// EligibleAt returns the eligibility time.
func (r *Request) EligibleAt() time.Time {
	return r.eligibleAt
}

// Sequence returns the global sequence number.
func (r *Request) Sequence() shared.Sequence {
	return r.seq
}

// HealthFactor returns the venue-reported health factor given at submission.
func (r *Request) HealthFactor() shared.BasisPoints {
	return r.health
}

// EstimatedShortfall returns the venue's estimated shortfall (FR-LIQ-07).
func (r *Request) EstimatedShortfall() shared.Money {
	return r.shortfallEst
}

// State returns the lifecycle state.
func (r *Request) State() shared.RequestState {
	return r.state
}

// UpdatedAt returns the instant of the last state change: the instant of the last
// event the request raised, or of the reservation that raised none.
func (r *Request) UpdatedAt() time.Time {
	return r.updated
}

// CancelReason returns the cancel reason and true once the request is Cancelled.
func (r *Request) CancelReason() (shared.CancelReason, bool) {
	return r.cancelReason, r.cancelReason != ""
}

// ParentID returns the parent's ID and true for a child created by a split (D-49).
func (r *Request) ParentID() (shared.RequestID, bool) {
	return r.parent, r.parent != ""
}

// AuctionID returns the auction holding the request and true while InAuction or
// Settling after an auction fill, and after Auctioned.
func (r *Request) AuctionID() (shared.AuctionID, bool) {
	return r.auction, r.auction != ""
}

// Slices returns the reservation slices held while Reserved, empty otherwise.
func (r *Request) Slices() []events.ReservationSlice {
	return append([]events.ReservationSlice(nil), r.slices...)
}

// Legs returns the fill legs decided for the request (all legs while Settling,
// only the settled legs once Filled or Auctioned), in decision order.
func (r *Request) Legs() []events.FillLeg {
	out := make([]events.FillLeg, len(r.legs))
	for i, l := range r.legs {
		out[i] = l.fill
	}
	return out
}

// Proceeds returns the sum of the settled legs' paid amounts; ZeroMoney() before any leg settled.
func (r *Request) Proceeds() shared.Money {
	return sumMoney(r.legs, func(l legRecord) shared.Money { return l.paid })
}

// Shortfall returns the sum of the settled legs' BadDebt (D-53); ZeroMoney() before any leg settled.
func (r *Request) Shortfall() shared.Money {
	return sumMoney(r.legs, func(l legRecord) shared.Money { return l.bad })
}

// RefusedAt returns the instant of the last FillRefused and true when one occurred (D-59).
func (r *Request) RefusedAt() (time.Time, bool) {
	return r.refusedAt, !r.refusedAt.IsZero()
}

// Clone returns a deep, independent copy (the memstore needs independent
// copies on Load, see the OPEN note in docs/decisions.md).
func (r *Request) Clone() *Request {
	c := *r
	c.slices = append([]events.ReservationSlice(nil), r.slices...)
	c.legs = append([]legRecord(nil), r.legs...)
	return &c
}

// Reserve records a reservation of the request from the CapacityReserved slices
// (FR-LIQ-04, FR-LIQ-06, D-49): Pending or Queued to Reserved. When the slices
// cover the whole quantity it raises no event and returns a nil child. When they
// cover less, the parent keeps the reserved quantity and a child (new ID, the
// parent's sequence, eligibility, venue, position, asset and maximum discount)
// carries the remainder: events LiquidationSplit (SplitReasonPartialReservation)
// then LiquidationQueued for the child (QueueReasonPartialFill, head). Phase Open
// returns shared.ErrMarketOpen (I6); empty slices or slices summing to more than
// the quantity return shared.ErrInvalidValue; other states
// shared.ErrInvalidTransition.
func (r *Request) Reserve(slices []events.ReservationSlice, phase shared.MarketPhase, now time.Time) (*Request, []events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, nil, err
	}
	if r.state != shared.RequestStatePending && r.state != shared.RequestStateQueued {
		return nil, nil, invalidTransition(r.state, "reserve")
	}
	if err := checkNotOpen(phase); err != nil {
		return nil, nil, err
	}
	total, err := checkSlices(slices, r.qty)
	if err != nil {
		return nil, nil, err
	}
	rest, err := r.qty.Sub(total)
	if err != nil {
		return nil, nil, err
	}
	r.slices, r.state, r.updated = append([]events.ReservationSlice(nil), slices...), shared.RequestStateReserved, now.UTC()
	if rest.IsZero() {
		return nil, nil, nil
	}
	child := r.newChild(rest)
	split := r.splitEvent(child, total, events.SplitReasonPartialReservation, now)
	r.qty = total
	return child, []events.Event{split, r.route(child, events.QueueReasonPartialFill, phase, now)}, nil
}

// Queue moves the request into the queue and raises LiquidationQueued with the
// reason (FR-LIQ-03, FR-LIQ-04, FR-COM-07, FR-AUC-07). Allowed: Pending with
// QueueReasonQueueBusy or QueueReasonNoCapacity; Reserved with
// QueueReasonReservationExpired (slices cleared; a Settling request is rejected,
// D-23); InAuction with QueueReasonAuctionUnfilled. A reason that does not fit
// the state returns shared.ErrInvalidValue, any other state
// shared.ErrInvalidTransition. D-67: when phase is Open the request goes to
// ReturnedToVenue instead and only LiquidationReturnedToVenue is raised.
func (r *Request) Queue(reason events.QueueReason, phase shared.MarketPhase, now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if !phase.IsValid() {
		return nil, fmt.Errorf("%w: market phase %q", shared.ErrInvalidValue, phase)
	}
	allowed, ok := queueReasonFor(r.state)
	if !ok {
		return nil, invalidTransition(r.state, "queue")
	}
	if !allowed[reason] {
		return nil, fmt.Errorf("%w: queue reason %q does not fit state %s", shared.ErrInvalidValue, reason, r.state)
	}
	r.slices, r.auction = nil, ""
	return []events.Event{r.route(r, reason, phase, now)}, nil
}

// EnterAuction moves a Queued request to InAuction and raises
// LiquidationEnteredAuction (FR-AUC-03). An invalid auction ID returns
// shared.ErrInvalidValue; other states shared.ErrInvalidTransition.
func (r *Request) EnterAuction(id shared.AuctionID, now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if r.state != shared.RequestStateQueued {
		return nil, invalidTransition(r.state, "enter an auction")
	}
	if !id.IsValid() {
		return nil, fmt.Errorf("%w: auction id", shared.ErrInvalidValue)
	}
	r.state, r.auction = shared.RequestStateInAuction, id
	return []events.Event{events.LiquidationEnteredAuction{Meta: r.meta(now), RequestID: r.id, AuctionID: id,
		VenueID: r.venue, PositionID: r.position, Asset: r.asset}}, nil
}

// ReturnToVenue moves a Queued request to ReturnedToVenue and raises
// LiquidationReturnedToVenue (FR-LIQ-11, D-67 sweep at the transition to Open).
// Other states return shared.ErrInvalidTransition.
func (r *Request) ReturnToVenue(now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if r.state != shared.RequestStateQueued {
		return nil, invalidTransition(r.state, "return to the venue")
	}
	return []events.Event{r.returnEvent(r, now)}, nil
}

// Cure moves Pending, Reserved, Queued or InAuction to Cured and raises
// LiquidationCured with From (FR-LIQ-08). D-68: InAuction is curable only while
// the auction is collecting (auctionCollecting true); after the clear it returns
// shared.ErrInvalidTransition, as do Settling and every final state.
func (r *Request) Cure(auctionCollecting bool, now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if err := r.checkLeavable(auctionCollecting); err != nil {
		return nil, err
	}
	from := r.state
	r.state, r.slices = shared.RequestStateCured, nil
	return []events.Event{events.LiquidationCured{Meta: r.meta(now), RequestID: r.id, VenueID: r.venue,
		PositionID: r.position, Asset: r.asset, From: from}}, nil
}

// Cancel moves Pending, Reserved, Queued or InAuction to Cancelled and raises
// LiquidationCancelled with From and Reason (FR-LIQ-12). Same D-68 rule as Cure.
// An unknown reason returns shared.ErrInvalidValue.
func (r *Request) Cancel(reason shared.CancelReason, auctionCollecting bool, now time.Time) ([]events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, err
	}
	if !reason.IsValid() {
		return nil, fmt.Errorf("%w: cancel reason %q", shared.ErrInvalidValue, reason)
	}
	if err := r.checkLeavable(auctionCollecting); err != nil {
		return nil, err
	}
	from := r.state
	r.state, r.slices, r.cancelReason = shared.RequestStateCancelled, nil, reason
	return []events.Event{events.LiquidationCancelled{Meta: r.meta(now), RequestID: r.id, VenueID: r.venue,
		PositionID: r.position, Asset: r.asset, From: from, Reason: reason}}, nil
}

// PriceObservation is the reference price a fill decision uses (FR-LIQ-05); it
// mirrors ports.PriceObservation without importing ports.
type PriceObservation struct {
	// Price is the reference price in USD per token.
	Price shared.Price
	// ObservedAt is the instant the price was observed.
	ObservedAt time.Time
}

// PositionHealth is the venue's current view of the position at fill time (D-27, D-28).
type PositionHealth struct {
	// LTVBasisPoints is the loan-to-value ratio in basis points; 10 000 is 1.0 and
	// underwater positions exceed it, which is why it is not shared.BasisPoints (D-47). Non-negative.
	LTVBasisPoints int64
	// Debt is the remaining debt in USDC; must be positive. Fills are sized so USDC paid <= Debt (D-28).
	Debt shared.Money
	// Sizing, when non-nil, sizes the fill to restore the position's health
	// (D-95, FR-LIQ-16): DecideFill keeps legs, in order, up to RestoreQuantity
	// and drops or trims the rest exactly as the debt cap does (D-28), which still
	// applies. Nil keeps the sizing of D-28 only. A zero RestoreQuantity (the position is already at or below
	// the target) leaves the legs unsized, so the venue's request is served under D-28 alone.
	Sizing *RestoreSizing
}

// FillDecision is the input of Request.DecideFill: the legs decided by Capacity
// (Reserved) or by the auction clear (InAuction) with the fill-time facts.
type FillDecision struct {
	// Phase is the asset's phase last applied by the Scheduler; Open returns shared.ErrMarketOpen (I6).
	Phase shared.MarketPhase
	// Observation is the reference price read at the decision instant (D-69).
	Observation PriceObservation
	// StalenessLimit is the maximum age of Observation (FR-LIQ-05, default 60s); must be positive.
	StalenessLimit time.Duration
	// Health is the fill-time position health.
	Health PositionHealth
	// AuctionID is empty for a commitment fill (request Reserved) and the auction's ID for an auction fill (request InAuction).
	AuctionID shared.AuctionID
	// Legs are the decided legs. Each names this request, a valid FillID (unique)
	// and a positive quantity; commitment legs carry a ReservationID and
	// CommitmentID, auction legs a BidID. For a commitment fill the quantities
	// sum to the request quantity; for an auction fill they sum to at most it
	// (the rest is the unfilled remainder).
	Legs []events.FillLeg
}

// DecideFill takes the fill decision (FR-LIQ-05, FR-LIQ-14, D-23, D-27, D-28,
// D-49, D-59, D-63, D-69), Reserved (commitment fill) or InAuction (auction fill).
//
// Checks, each leaving the request unchanged on error: phase Open returns
// shared.ErrMarketOpen; a malformed decision shared.ErrInvalidValue; an
// observation older than the staleness limit, or not strictly later than
// RefusedAt, shared.ErrStalePrice; the wrong state or an AuctionID that does not
// match the request shared.ErrInvalidTransition.
//
// Health check (CheckFillHealth) runs before the discount-maximum check, so a
// leg below the health bound is refused rather than rejected. It is refused as a
// whole when any leg fails. A
// refusal returns no error: events FillRefused (all legs) then LiquidationQueued
// (QueueReasonFillRefused, quantity unchanged, head, sequence kept); the request
// is Queued, RefusedAt is set, no child is created.
//
// An allowed fill: an auction fill whose legs sum to less than the request
// quantity splits the remainder into a child queued at the head
// (LiquidationSplit with SplitReasonPartialAuctionFill, then LiquidationQueued
// with QueueReasonAuctionUnfilled; the child is returned). Then the D-28 debt
// cap sizes legs in order so the cumulative USDC paid (quantity x price, rounded
// down) stays <= Health.Debt: a leg is trimmed to shared.QuantityForMoney(remaining
// debt, price, RoundDown) and later legs with nothing left are dropped. The request
// becomes Settling, its quantity the sum of the kept legs, every leg pending with
// zero attempts and its next attempt due at now (D-61), and LiquidationSettling is
// raised. Events order: LiquidationSplit, LiquidationQueued (when a child), then LiquidationSettling.
func (r *Request) DecideFill(d FillDecision, now time.Time) (*Request, []events.Event, error) {
	if err := r.checkDecision(d, now); err != nil {
		return nil, nil, err
	}
	verdict, err := CheckFillHealth(d.Observation.Price, d.Legs, d.Health.LTVBasisPoints)
	if err != nil {
		return nil, nil, err
	}
	if !verdict.Allowed {
		return nil, r.refuse(d, now), nil
	}
	if d.AuctionID == "" && !verdict.Underwater {
		if err := r.checkDiscounts(d); err != nil {
			return nil, nil, err
		}
	}
	plan, err := planFill(d)
	if err != nil {
		return nil, nil, err
	}
	var child *Request
	var evs []events.Event
	if d.AuctionID != "" && plan.preCap.Cmp(r.qty) < 0 {
		rest, err := r.qty.Sub(plan.preCap)
		if err != nil {
			return nil, nil, err
		}
		child = r.newChild(rest)
		evs = append(evs, r.splitEvent(child, plan.preCap, events.SplitReasonPartialAuctionFill, now),
			r.route(child, events.QueueReasonAuctionUnfilled, d.Phase, now))
	}
	r.settle(d, plan, now)
	return child, append(evs, r.settlingEvent(d, plan, verdict, now)), nil
}

// LegState is the settlement state of one fill leg of a Settling request (D-49, D-61).
type LegState string

// Leg states.
const (
	// LegStatePending means the leg has not settled and has attempts left.
	LegStatePending LegState = "pending"
	// LegStateSettled means the leg's receipt arrived.
	LegStateSettled LegState = "settled"
	// LegStateFailed means the leg failed after 1 + MaxRetries attempts.
	LegStateFailed LegState = "failed"
)

// LegAttempt is the persisted per-leg attempt state (D-61).
type LegAttempt struct {
	// State is the leg's settlement state.
	State LegState
	// Attempts is the number of attempts made (successful or failed).
	Attempts int
	// NextAttemptAt is the instant the next attempt is due; meaningful while pending.
	NextAttemptAt time.Time
}

// RetryPolicy is the settlement retry configuration (settlement.max_retries, settlement.retry_backoff).
type RetryPolicy struct {
	// MaxRetries is N: a leg makes at most 1 + MaxRetries attempts; non-negative.
	MaxRetries int
	// Backoff is the delay between a failed attempt and the next; non-negative.
	Backoff time.Duration
}

// LegReceipt is the settlement receipt of one leg, without importing ports.
type LegReceipt struct {
	// FillID is the settled leg's fill ID.
	FillID shared.FillID
	// Amount is the USDC paid to the venue (SettlementReceipt.Amount); valid Money.
	Amount shared.Money
	// BadDebt is the venue-recognised write-off (D-53); valid Money, ZeroMoney() when none.
	BadDebt shared.Money
	// SettledAt is the instant the receipt became final.
	SettledAt time.Time
}

// LegAttempt returns the attempt state of a leg of the current decision and true when the fill ID is one of its legs.
func (r *Request) LegAttempt(id shared.FillID) (LegAttempt, bool) {
	for _, l := range r.legs {
		if l.fill.FillID == id {
			return l.att, true
		}
	}
	return LegAttempt{}, false
}

// DueLegs returns the pending legs whose next attempt is due at or before now,
// in ascending fill ID order; empty unless Settling (D-61).
func (r *Request) DueLegs(now time.Time) []shared.FillID {
	var due []shared.FillID
	if r.state != shared.RequestStateSettling {
		return due
	}
	for _, l := range r.legs {
		if l.att.State == LegStatePending && !l.att.NextAttemptAt.After(now) {
			due = append(due, l.fill.FillID)
		}
	}
	sort.Slice(due, func(i, j int) bool { return due[i] < due[j] })
	return due
}

// RecordSettled records the receipt of one leg (D-23, D-49, FR-LIQ-13). The leg
// counts one more attempt and becomes settled. When every leg is final the
// request is resolved, see resolve below. A request that is not Settling or a leg
// that is already final returns shared.ErrInvalidTransition; an unknown fill ID
// shared.ErrNotFound; invalid amounts shared.ErrInvalidValue.
//
// Resolution when every leg is final (the same for RecordFailed):
//   - all settled: Settling to Filled (commitment fill) with LiquidationFilled, or
//     to Auctioned (auction fill) with LiquidationAuctioned; Proceeds and
//     Shortfall are the sums over legs.
//   - none settled: Settling to Queued; events SettlementFailed (RequeuedRequestID
//     is the request's own ID, Attempts 1 + MaxRetries) then LiquidationQueued
//     (QueueReasonSettlementFailed), or LiquidationReturnedToVenue instead when phase is Open (D-67).
//   - mixed: the request keeps the settled legs (quantity becomes their sum) and
//     becomes Filled or Auctioned; the failed quantity moves to a child (returned).
//     Events in order SettlementFailed (SettledFillIDs set, RequeuedRequestID the
//     child), LiquidationSplit (SplitReasonSettlementFailed), LiquidationFilled or
//     LiquidationAuctioned (settled legs only), then LiquidationQueued for the
//     child (QueueReasonSettlementFailed) or LiquidationReturnedToVenue when phase is Open.
func (r *Request) RecordSettled(rc LegReceipt, phase shared.MarketPhase, now time.Time) (*Request, []events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, nil, err
	}
	i, err := r.pendingLeg(rc.FillID)
	if err != nil {
		return nil, nil, err
	}
	if !phase.IsValid() || !validReceiptMoney(rc.Amount) || !validReceiptMoney(rc.BadDebt) {
		return nil, nil, fmt.Errorf("%w: settlement receipt for %q", shared.ErrInvalidValue, rc.FillID)
	}
	l := &r.legs[i]
	l.att.State, l.att.Attempts = LegStateSettled, l.att.Attempts+1
	l.paid, l.bad = rc.Amount, rc.BadDebt
	return r.resolve(phase, now)
}

// RecordFailed records one failed settlement attempt of a leg (D-61). The leg
// counts one more attempt; below 1 + MaxRetries attempts it stays pending with
// NextAttemptAt = now + Backoff and no event is raised; at 1 + MaxRetries it is
// failed. When every leg is final the request is resolved as in RecordSettled.
// Errors as for RecordSettled; a negative policy returns shared.ErrInvalidValue.
func (r *Request) RecordFailed(id shared.FillID, lastError string, policy RetryPolicy, phase shared.MarketPhase, now time.Time) (*Request, []events.Event, error) {
	if err := checkNow(now); err != nil {
		return nil, nil, err
	}
	i, err := r.pendingLeg(id)
	if err != nil {
		return nil, nil, err
	}
	if policy.MaxRetries < 0 || policy.Backoff < 0 || !phase.IsValid() {
		return nil, nil, fmt.Errorf("%w: retry policy or phase", shared.ErrInvalidValue)
	}
	l := &r.legs[i]
	l.att.Attempts++
	r.lastError = lastError
	if l.att.Attempts >= 1+policy.MaxRetries {
		l.att.State = LegStateFailed
	} else {
		l.att.NextAttemptAt = now.Add(policy.Backoff)
	}
	return r.resolve(phase, now)
}
