package evm

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/domain/coverage"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Notification is one Notify call as recorded by the gateway.
type Notification struct {
	Venue  shared.VenueID
	Change ports.RequestStateChanged
}

// virtualShares and virtualAssets are RefVenue's (Morpho's SharesMathLib) virtual offsets of the debt share maths.
var (
	virtualShares = big.NewInt(1_000_000)
	virtualAssets = big.NewInt(1)
	lltvToBP      = new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil)
)

// phaseEnum is PhaseOracle.Phase (IPhaseOracle): Open 0, Closed 1, Reopening 2.
var phaseEnum = map[shared.MarketPhase]uint8{shared.MarketPhaseOpen: 0, shared.MarketPhaseClosed: 1, shared.MarketPhaseReopening: 2}

// gwMarket is one RefVenue market with its discovery state.
type gwMarket struct {
	Market
	rv *bindings.RefVenue
	// lltv is the market's immutable LLTV in basis points, read once.
	lltv shared.BasisPoints
	// next is the first block not yet scanned for borrowers; borrowers are the accounts that supplied collateral.
	next      uint64
	borrowers map[common.Address]struct{}
	// mor is set for a Morpho Blue market (then rv is nil): reads go to Morpho and the queue is soft.
	mor *morphoMarket
}

// VenueGateway is the evm ports.VenueGateway: PhaseOracle publication, RefVenue queue marks and position reads.
type VenueGateway struct {
	cfg    Config
	snd    *sender
	oracle *bindings.PhaseOracle
	abis   struct{ oracle, venue *abi.ABI }
	tokens map[shared.AssetID]common.Address

	mu       sync.Mutex
	markets  []*gwMarket
	byVenue  map[shared.VenueID][]*gwMarket
	tracked  map[shared.VenueID]map[common.Address]shared.PositionID
	notified []Notification
}

var _ ports.VenueGateway = (*VenueGateway)(nil)

// NewVenueGateway builds the gateway over cfg's PhaseOracle, assets and markets.
func NewVenueGateway(cfg Config) (*VenueGateway, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	snd, err := newSender(cfg)
	if err != nil {
		return nil, err
	}
	oracle, err := bindings.NewPhaseOracle(cfg.PhaseOracle, cfg.Client)
	if err != nil {
		return nil, fmt.Errorf("evm: phase oracle binding: %w", err)
	}
	g := &VenueGateway{
		cfg: cfg, snd: snd, oracle: oracle, tokens: map[shared.AssetID]common.Address{},
		byVenue: map[shared.VenueID][]*gwMarket{}, tracked: map[shared.VenueID]map[common.Address]shared.PositionID{},
	}
	if g.abis.oracle, err = bindings.PhaseOracleMetaData.GetAbi(); err != nil {
		return nil, fmt.Errorf("evm: phase oracle ABI: %w", err)
	}
	if g.abis.venue, err = bindings.RefVenueMetaData.GetAbi(); err != nil {
		return nil, fmt.Errorf("evm: RefVenue ABI: %w", err)
	}
	for _, a := range cfg.Assets {
		g.tokens[a.Asset] = a.Token
	}
	for _, m := range cfg.Markets {
		rv, err := bindings.NewRefVenue(m.RefVenue, cfg.Client)
		if err != nil {
			return nil, fmt.Errorf("evm: RefVenue binding: %w", err)
		}
		gm := &gwMarket{Market: m, rv: rv, next: cfg.FromBlock, borrowers: map[common.Address]struct{}{}}
		g.markets = append(g.markets, gm)
		g.byVenue[m.Venue] = append(g.byVenue[m.Venue], gm)
	}
	for _, mm := range cfg.MorphoMarkets {
		gm, err := newMorphoGwMarket(context.Background(), cfg, mm)
		if err != nil {
			return nil, err
		}
		g.markets = append(g.markets, gm)
		g.byVenue[mm.Venue] = append(g.byVenue[mm.Venue], gm)
	}
	return g, nil
}

// TrackPosition teaches the gateway a position ID that is not in the 0x+40-hex address form, so Positions can list it
// (its borrower address is a hash and cannot be turned back into the ID). Address-form IDs are discovered from chain
// events and need no tracking.
func (g *VenueGateway) TrackPosition(venue shared.VenueID, pos shared.PositionID) error {
	if !pos.IsValid() {
		return fmt.Errorf("%w: invalid position ID", shared.ErrInvalidValue)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.byVenue[venue]; !ok {
		return fmt.Errorf("%w: unknown venue %q", shared.ErrNotFound, venue)
	}
	if g.tracked[venue] == nil {
		g.tracked[venue] = map[common.Address]shared.PositionID{}
	}
	b := BorrowerAddress(pos)
	if _, ok := g.tracked[venue][b]; !ok {
		g.tracked[venue][b] = pos
	}
	return nil
}

// Notifications returns a copy of every Notify call in order.
func (g *VenueGateway) Notifications() []Notification {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]Notification(nil), g.notified...)
}

func (g *VenueGateway) marketsOf(venue shared.VenueID) ([]*gwMarket, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	ms, ok := g.byVenue[venue]
	if !ok {
		return nil, fmt.Errorf("%w: unknown venue %q", shared.ErrNotFound, venue)
	}
	return ms, nil
}

// validUntilOnChain checks the port's exclusive validUntil against the clock and shifts it to the contracts'
// inclusive comparison (PROVISIONAL D-L13-02 d).
func (g *VenueGateway) validUntilOnChain(validUntil time.Time) (uint64, error) {
	if validUntil.IsZero() || !validUntil.After(g.cfg.Clock.Now()) {
		return 0, fmt.Errorf("%w: validUntil %s is not in the future", shared.ErrInvalidValue, validUntil.Format(time.RFC3339))
	}
	return uint64(validUntil.Unix() - 1), nil
}

// PublishPhase implements ports.VenueGateway: PhaseOracle.setPhase for the asset's token. The port's validUntil is
// exclusive (the phase reads Open from validUntil on) while the contracts compare inclusively, so the adapter publishes
// validUntil minus one second (PROVISIONAL D-L13-02).
func (g *VenueGateway) PublishPhase(ctx context.Context, asset shared.AssetID, phase shared.MarketPhase, validUntil time.Time) error {
	enum, ok := phaseEnum[phase]
	if !ok {
		return fmt.Errorf("%w: unknown market phase %q", shared.ErrInvalidValue, phase)
	}
	token, ok := g.tokens[asset]
	if !ok {
		return fmt.Errorf("%w: no token for asset %s", shared.ErrNotFound, asset)
	}
	until, err := g.validUntilOnChain(validUntil)
	if err != nil {
		return err
	}
	data, err := g.abis.oracle.Pack("setPhase", token, enum, until)
	if err != nil {
		return fmt.Errorf("evm: packing setPhase: %w", err)
	}
	_, err = g.snd.send(ctx, g.cfg.Operator, g.cfg.PhaseOracle, data)
	return err
}

// MarkQueued implements ports.VenueGateway: RefVenue.markQueued, with the same one-second shift as PublishPhase.
func (g *VenueGateway) MarkQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID, validUntil time.Time) error {
	ms, err := g.marketsOf(venue)
	if err != nil {
		return err
	}
	until, err := g.validUntilOnChain(validUntil)
	if err != nil {
		return err
	}
	id := PositionBytes32(pos)
	held := false
	for _, m := range ms {
		_, ok, err := g.read(ctx, m, pos)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		held = true
		if m.mor != nil { // Morpho has no queue mark: the queue is soft (FR-MOR-04)
			continue
		}
		data, err := g.abis.venue.Pack("markQueued", id, until)
		if err != nil {
			return fmt.Errorf("evm: packing markQueued: %w", err)
		}
		if _, err := g.snd.send(ctx, g.cfg.Operator, m.RefVenue, data); err != nil {
			return err
		}
	}
	if !held {
		return fmt.Errorf("%w: position %s/%s", shared.ErrNotFound, venue, pos)
	}
	return nil
}

// PublishCoverage implements ports.VenueGateway: PhaseOracle.setCoverage for the asset's token with the same
// one-second shift as PublishPhase (D-L13-02 d). A value outside [0, coverage.MaxBP] is ErrInvalidValue.
func (g *VenueGateway) PublishCoverage(ctx context.Context, asset shared.AssetID, coverageBP int64, validUntil time.Time) error {
	if coverageBP < 0 || coverageBP > coverage.MaxBP {
		return fmt.Errorf("%w: coverage %d outside [0, %d]", shared.ErrInvalidValue, coverageBP, coverage.MaxBP)
	}
	token, ok := g.tokens[asset]
	if !ok {
		return fmt.Errorf("%w: no token for asset %s", shared.ErrNotFound, asset)
	}
	until, err := g.validUntilOnChain(validUntil)
	if err != nil {
		return err
	}
	data, err := g.abis.oracle.Pack("setCoverage", token, uint32(coverageBP), until)
	if err != nil {
		return fmt.Errorf("evm: packing setCoverage: %w", err)
	}
	_, err = g.snd.send(ctx, g.cfg.Operator, g.cfg.PhaseOracle, data)
	return err
}

// ClearQueued implements ports.VenueGateway: RefVenue.clearQueued; clearing an unmarked position is a no-op.
func (g *VenueGateway) ClearQueued(ctx context.Context, venue shared.VenueID, pos shared.PositionID) error {
	ms, err := g.marketsOf(venue)
	if err != nil {
		return err
	}
	id := PositionBytes32(pos)
	for _, m := range ms {
		if m.mor != nil {
			continue
		}
		until, err := m.rv.QueuedUntil(&bind.CallOpts{Context: ctx}, id)
		if err != nil {
			return fmt.Errorf("evm: queuedUntil: %w", err)
		}
		if until == 0 {
			continue
		}
		data, err := g.abis.venue.Pack("clearQueued", id)
		if err != nil {
			return fmt.Errorf("evm: packing clearQueued: %w", err)
		}
		if _, err := g.snd.send(ctx, g.cfg.Operator, m.RefVenue, data); err != nil {
			return err
		}
	}
	return nil
}

// read returns the view of a position on one market; ok is false when it holds neither collateral nor debt.
func (g *VenueGateway) read(ctx context.Context, m *gwMarket, pos shared.PositionID) (ports.PositionView, bool, error) {
	if m.mor != nil {
		return g.readMorpho(ctx, m, pos)
	}
	opts := &bind.CallOpts{Context: ctx}
	raw, err := m.rv.Position(opts, BorrowerAddress(pos))
	if err != nil {
		return ports.PositionView{}, false, fmt.Errorf("evm: position: %w", err)
	}
	if raw.Collateral.Sign() == 0 && raw.BorrowShares.Sign() == 0 {
		return ports.PositionView{}, false, nil
	}
	debt, err := g.debtOf(ctx, m, raw.BorrowShares)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	collateral, err := QuantityFromStock(raw.Collateral)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	threshold, err := g.threshold(ctx, m)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	until, err := m.rv.QueuedUntil(opts, PositionBytes32(pos))
	if err != nil {
		return ports.PositionView{}, false, fmt.Errorf("evm: queuedUntil: %w", err)
	}
	return ports.PositionView{
		VenueID: m.Venue, PositionID: pos, Asset: m.Asset, Collateral: collateral, Debt: debt, LiquidationThreshold: threshold,
		Queued: until != 0 && g.cfg.Clock.Now().Unix() <= int64(until),
	}, true, nil
}

// debtOf converts borrow shares to assets rounding up, as RefVenue does (SharesMathLib with virtual shares and assets).
func (g *VenueGateway) debtOf(ctx context.Context, m *gwMarket, shares *big.Int) (shared.Money, error) {
	assets, totalShares, err := m.rv.TotalBorrow(&bind.CallOpts{Context: ctx})
	if err != nil {
		return shared.Money{}, fmt.Errorf("evm: totalBorrow: %w", err)
	}
	return debtOfShares(shares, assets, totalShares)
}

// threshold reads the market's LLTV (WAD) once and converts it to basis points.
func (g *VenueGateway) threshold(ctx context.Context, m *gwMarket) (shared.BasisPoints, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if m.lltv != (shared.BasisPoints{}) {
		return m.lltv, nil
	}
	wad, err := m.rv.Lltv(&bind.CallOpts{Context: ctx})
	if err != nil {
		return shared.BasisPoints{}, fmt.Errorf("evm: lltv: %w", err)
	}
	bp, err := shared.NewBasisPoints(new(big.Int).Div(wad, lltvToBP).Int64())
	if err != nil {
		return shared.BasisPoints{}, err
	}
	m.lltv = bp
	return bp, nil
}

// Position implements ports.VenueGateway.
func (g *VenueGateway) Position(ctx context.Context, venue shared.VenueID, pos shared.PositionID) (ports.PositionView, error) {
	ms, err := g.marketsOf(venue)
	if err != nil {
		return ports.PositionView{}, err
	}
	for _, m := range ms {
		v, ok, err := g.read(ctx, m, pos)
		if err != nil {
			return ports.PositionView{}, err
		}
		if ok {
			return v, nil
		}
	}
	return ports.PositionView{}, fmt.Errorf("%w: position %s/%s", shared.ErrNotFound, venue, pos)
}

// Positions implements ports.VenueGateway: ascending by position ID bytewise, filtered by venue and asset.
func (g *VenueGateway) Positions(ctx context.Context, venue shared.VenueID, asset shared.AssetID) ([]ports.PositionView, error) {
	ms, err := g.marketsOf(venue)
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		if m.Asset == asset {
			return g.positionsOf(ctx, m)
		}
	}
	return nil, fmt.Errorf("%w: venue %s has no market for asset %s", shared.ErrNotFound, venue, asset)
}

func (g *VenueGateway) positionsOf(ctx context.Context, m *gwMarket) ([]ports.PositionView, error) {
	ids, err := g.candidates(ctx, m)
	if err != nil {
		return nil, err
	}
	out := []ports.PositionView{}
	for _, id := range ids {
		v, ok, err := g.read(ctx, m, id)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, v)
		}
	}
	return out, nil
}

// candidates are the position IDs that may hold a position on the market: the borrowers seen in CollateralSupplied events
// (as lower-case address-form IDs) overlaid with the tracked IDs, ascending bytewise.
func (g *VenueGateway) candidates(ctx context.Context, m *gwMarket) ([]shared.PositionID, error) {
	if err := g.scan(ctx, m); err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	byBorrower := map[common.Address]shared.PositionID{}
	for b := range m.borrowers {
		byBorrower[b] = shared.PositionID(strings.ToLower(b.Hex()))
	}
	for b, id := range g.tracked[m.Venue] {
		byBorrower[b] = id
	}
	ids := make([]shared.PositionID, 0, len(byBorrower))
	for _, id := range byBorrower {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

// scan reads the CollateralSupplied events since the last scan of the market.
func (g *VenueGateway) scan(ctx context.Context, m *gwMarket) error {
	if m.mor != nil {
		return g.scanMorpho(ctx, m)
	}
	head, err := g.cfg.Client.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("evm: head block: %w", err)
	}
	g.mu.Lock()
	start := m.next
	g.mu.Unlock()
	if start > head {
		return nil
	}
	end := head
	it, err := m.rv.FilterCollateralSupplied(&bind.FilterOpts{Start: start, End: &end, Context: ctx}, nil)
	if err != nil {
		return fmt.Errorf("evm: CollateralSupplied events: %w", err)
	}
	defer func() { _ = it.Close() }()
	found := []common.Address{}
	for it.Next() {
		found = append(found, it.Event.OnBehalf)
	}
	if err := it.Error(); err != nil {
		return fmt.Errorf("evm: CollateralSupplied events: %w", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, b := range found {
		m.borrowers[b] = struct{}{}
	}
	m.next = end + 1
	return nil
}

// Notify implements ports.VenueGateway: it validates and records the change (no contract call).
func (g *VenueGateway) Notify(ctx context.Context, venue shared.VenueID, ev ports.RequestStateChanged) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !ev.From.IsValid() || !ev.To.IsValid() {
		return fmt.Errorf("%w: unknown request state in notification", shared.ErrInvalidValue)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.notified = append(g.notified, Notification{Venue: venue, Change: ev})
	return nil
}
