// Package simvenue is the in-memory VenueGateway: positions, the PhaseOracle, queue marks and the notification log (D-22, D-25, D-47, D-65).
package simvenue

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// PhasePublication is one PublishPhase call as recorded by the venue.
type PhasePublication struct {
	Asset      shared.AssetID
	Phase      shared.MarketPhase
	ValidUntil time.Time
	// At is the clock's Now when the phase was published.
	At time.Time
}

// Notification is one Notify call as recorded by the venue.
type Notification struct {
	Venue  shared.VenueID
	Change ports.RequestStateChanged
}

// Venue is a ports.VenueGateway over in-memory positions, driven by an injected
// clock for mark and phase expiry (D-L8-06). Safe for concurrent use.
type Venue struct {
	clock ports.Clock

	mu           sync.Mutex
	positions    map[posKey]*position
	marks        map[posKey]time.Time // validUntil of the queue mark
	phases       map[shared.AssetID]phaseEntry
	publications []PhasePublication
	coverage     map[shared.AssetID]coverageEntry
	coveragePubs []CoveragePublication
	notified     []Notification
}

type posKey struct {
	venue shared.VenueID
	pos   shared.PositionID
}

type coverageEntry struct {
	bp         int64
	validUntil time.Time
}

type phaseEntry struct {
	phase      shared.MarketPhase
	validUntil time.Time
}

type position struct {
	asset      shared.AssetID
	collateral *big.Int // quantity units
	debt       *big.Int // money micros
	badDebt    *big.Int
	lltv       shared.BasisPoints
}

var _ ports.VenueGateway = (*Venue)(nil)

// New returns an empty Venue.
func New(clock ports.Clock) *Venue {
	return &Venue{
		clock:     clock,
		positions: map[posKey]*position{},
		marks:     map[posKey]time.Time{},
		phases:    map[shared.AssetID]phaseEntry{},
		coverage:  map[shared.AssetID]coverageEntry{},
	}
}

// OpenPosition registers a borrower position. Invalid arguments wrap
// shared.ErrInvalidValue, an existing (venue, position) wraps shared.ErrConflict.
func (v *Venue) OpenPosition(venue shared.VenueID, pos shared.PositionID, asset shared.AssetID, collateral shared.Quantity, debt shared.Money, lltv shared.BasisPoints) error {
	if !venue.IsValid() || !pos.IsValid() || !asset.IsValid() || !collateral.IsValid() || !debt.IsValid() || debt.Sign() < 0 {
		return fmt.Errorf("%w: invalid position", shared.ErrInvalidValue)
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	k := posKey{venue, pos}
	if _, ok := v.positions[k]; ok {
		return fmt.Errorf("%w: position %s/%s exists", shared.ErrConflict, venue, pos)
	}
	v.positions[k] = &position{asset: asset, collateral: collateral.Units(), debt: debt.Micros(), badDebt: new(big.Int), lltv: lltv}
	return nil
}

// OraclePhase is the phase the PhaseOracle reads at the clock's Now: the last
// published phase while Now is before its validUntil, Open after expiry (D-25)
// and for an asset that was never published.
func (v *Venue) OraclePhase(asset shared.AssetID) shared.MarketPhase {
	now := v.clock.Now()
	v.mu.Lock()
	defer v.mu.Unlock()
	e, ok := v.phases[asset]
	if !ok || !now.Before(e.validUntil) {
		return shared.MarketPhaseOpen
	}
	return e.phase
}

// Publications returns every PublishPhase call in order (a copy).
func (v *Venue) Publications() []PhasePublication {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]PhasePublication(nil), v.publications...)
}

// Notifications returns every Notify call in order (a copy).
func (v *Venue) Notifications() []Notification {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]Notification(nil), v.notified...)
}

// BadDebt is the cumulative debt written off on the position by settled fills.
func (v *Venue) BadDebt(venue shared.VenueID, pos shared.PositionID) shared.Money {
	v.mu.Lock()
	defer v.mu.Unlock()
	p, ok := v.positions[posKey{venue, pos}]
	if !ok {
		return shared.ZeroMoney()
	}
	return moneyOf(p.badDebt)
}

func moneyOf(x *big.Int) shared.Money {
	m, err := shared.NewMoney(x)
	if err != nil {
		return shared.ZeroMoney()
	}
	return m
}

func quantityOf(x *big.Int) shared.Quantity {
	q, err := shared.NewQuantity(x)
	if err != nil {
		return shared.ZeroQuantity()
	}
	return q
}

// PublishPhase implements ports.VenueGateway.
func (v *Venue) PublishPhase(_ context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error {
	if !asset.IsValid() || !phase.IsValid() || validUntil.IsZero() {
		return fmt.Errorf("%w: phase publication needs asset, known phase and validUntil", shared.ErrInvalidValue)
	}
	now := v.clock.Now()
	v.mu.Lock()
	defer v.mu.Unlock()
	v.phases[asset] = phaseEntry{phase: phase, validUntil: validUntil}
	v.publications = append(v.publications, PhasePublication{Asset: asset, Phase: phase, ValidUntil: validUntil, At: now})
	return nil
}

// CoveragePublication is one PublishCoverage call as recorded by the venue.
type CoveragePublication struct {
	Asset      shared.AssetID
	CoverageBP int64
	ValidUntil time.Time
	// At is the clock's Now when the coverage was published.
	At time.Time
}

// CoverageOf is the coverage the venue reads for an asset now: the published value before its exclusive validUntil and
// 0 from validUntil on and for an asset with no publication (fail safe, FR-COV-07).
func (v *Venue) CoverageOf(asset shared.AssetID) int64 {
	now := v.clock.Now()
	v.mu.Lock()
	defer v.mu.Unlock()
	e, ok := v.coverage[asset]
	if !ok || !now.Before(e.validUntil) {
		return 0
	}
	return e.bp
}

// CoveragePublications returns a copy of the PublishCoverage log in call order.
func (v *Venue) CoveragePublications() []CoveragePublication {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]CoveragePublication(nil), v.coveragePubs...)
}

// PublishCoverage implements ports.VenueGateway: it stores the value and its exclusive validUntil for the asset.
func (v *Venue) PublishCoverage(_ context.Context, asset shared.AssetID, coverageBP int64, validUntil time.Time) error {
	if !asset.IsValid() || coverageBP < 0 || coverageBP > coverage.MaxBP || validUntil.IsZero() {
		return fmt.Errorf("%w: coverage publication needs asset, coverage in [0, MaxBP] and validUntil", shared.ErrInvalidValue)
	}
	now := v.clock.Now()
	if !validUntil.After(now) {
		return fmt.Errorf("%w: coverage validUntil is not in the future", shared.ErrInvalidValue)
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.coverage[asset] = coverageEntry{bp: coverageBP, validUntil: validUntil}
	v.coveragePubs = append(v.coveragePubs, CoveragePublication{Asset: asset, CoverageBP: coverageBP, ValidUntil: validUntil, At: now})
	return nil
}

// MarkQueued implements ports.VenueGateway.
func (v *Venue) MarkQueued(_ context.Context, venue shared.VenueID, pos shared.PositionID, validUntil time.Time) error {
	if validUntil.IsZero() {
		return fmt.Errorf("%w: queue mark needs validUntil", shared.ErrInvalidValue)
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.marks[posKey{venue, pos}] = validUntil
	return nil
}

// ClearQueued implements ports.VenueGateway.
func (v *Venue) ClearQueued(_ context.Context, venue shared.VenueID, pos shared.PositionID) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.marks, posKey{venue, pos})
	return nil
}

// view builds the PositionView; the caller holds v.mu.
func (v *Venue) view(k posKey, p *position, now time.Time) ports.PositionView {
	until, marked := v.marks[k]
	return ports.PositionView{
		VenueID: k.venue, PositionID: k.pos, Asset: p.asset,
		Collateral: quantityOf(p.collateral), Debt: moneyOf(p.debt),
		LiquidationThreshold: p.lltv, Queued: marked && now.Before(until),
	}
}

// Position implements ports.VenueGateway.
func (v *Venue) Position(_ context.Context, venue shared.VenueID, pos shared.PositionID) (ports.PositionView, error) {
	now := v.clock.Now()
	v.mu.Lock()
	defer v.mu.Unlock()
	k := posKey{venue, pos}
	p, ok := v.positions[k]
	if !ok {
		return ports.PositionView{}, fmt.Errorf("%w: position %s/%s", shared.ErrNotFound, venue, pos)
	}
	return v.view(k, p, now), nil
}

// Positions implements ports.VenueGateway: ascending by position ID (bytewise).
func (v *Venue) Positions(_ context.Context, venue shared.VenueID, asset shared.AssetID) ([]ports.PositionView, error) {
	now := v.clock.Now()
	v.mu.Lock()
	defer v.mu.Unlock()
	out := []ports.PositionView{}
	for k, p := range v.positions {
		if k.venue == venue && p.asset == asset {
			out = append(out, v.view(k, p, now))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PositionID < out[j].PositionID })
	return out, nil
}

// Notify implements ports.VenueGateway.
func (v *Venue) Notify(_ context.Context, venue shared.VenueID, ev ports.RequestStateChanged) error {
	if !ev.From.IsValid() || !ev.To.IsValid() {
		return fmt.Errorf("%w: unknown request state in notification", shared.ErrInvalidValue)
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.notified = append(v.notified, Notification{Venue: venue, Change: ev})
	return nil
}

// WithSettlement returns a ports.Settlement that forwards every call to inner and,
// after a successful Execute that was not AlreadySettled, moves the venue's own
// position consistently with the fill (I7, D-L8-06). Positions unknown to the
// venue are untouched.
func (v *Venue) WithSettlement(inner ports.Settlement) ports.Settlement {
	return &hooked{Settlement: inner, v: v}
}

type hooked struct {
	ports.Settlement
	v *Venue
}

func (h *hooked) Execute(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	rc, err := h.Settlement.Execute(ctx, ins)
	if err != nil || rc.AlreadySettled {
		return rc, err
	}
	h.v.applyFill(ins)
	return rc, nil
}

// applyFill takes the filled quantity out of the position and repays debt by
// min(proceeds, debt); debt left when the last collateral is gone is written off (D-53).
func (v *Venue) applyFill(ins ports.SettlementInstruction) {
	v.mu.Lock()
	defer v.mu.Unlock()
	p, ok := v.positions[posKey{ins.VenueID, ins.PositionID}]
	if !ok {
		return
	}
	qty := ins.Quantity.Units()
	if qty.Cmp(p.collateral) > 0 {
		qty = new(big.Int).Set(p.collateral)
	}
	p.collateral.Sub(p.collateral, qty)
	repaid := ins.Proceeds.Micros()
	if p.debt.Cmp(repaid) < 0 {
		repaid = new(big.Int).Set(p.debt)
	}
	p.debt.Sub(p.debt, repaid)
	if p.collateral.Sign() == 0 && p.debt.Sign() > 0 {
		p.badDebt.Add(p.badDebt, p.debt)
		p.debt = new(big.Int)
	}
}
