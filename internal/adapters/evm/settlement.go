package evm

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"sort"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Route settles the fills of one venue ID. The evm Settlement routes by SettlementInstruction.VenueID (D-22); the
// RefVenue route is built in, the Morpho route is registered by M9 through RegisterRoute.
type Route interface {
	// Settle executes the fill on chain and waits for the receipt.
	Settle(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error)
	// Lookup answers "already settled?" by fill ID: found is true when the fill is settled on chain, with the receipt
	// rebuilt from chain data (AlreadySettled true). It is what keeps a retry idempotent after a lost receipt (D-23).
	Lookup(ctx context.Context, fillID shared.FillID) (receipt ports.SettlementReceipt, found bool, err error)
}

// provider is a registered liquidity provider: the lookup string of its key and the key's address.
type provider struct {
	settlementAddress string
	key               *ecdsa.PrivateKey
	address           common.Address
}

// Settlement is the evm ports.Settlement: escrow movements through FacilityEscrow, fills through the Route of the
// instruction's venue ID.
type Settlement struct {
	cfg    Config
	snd    *sender
	escrow *bindings.FacilityEscrow
	usdc   *bindings.MockUSDC
	abis   contractABIs

	mu        sync.Mutex
	providers map[shared.ProviderID]*provider
	routes    map[shared.VenueID]Route
}

// contractABIs are the parsed ABIs the adapter packs calldata with.
type contractABIs struct {
	escrow, usdc *abi.ABI
}

var _ ports.Settlement = (*Settlement)(nil)

// NewSettlement builds the adapter and registers a RefVenue route for every venue ID of cfg.Markets. A config with a
// nil client, operator, clock or ProviderKey, or a duplicate market, is shared.ErrInvalidValue.
func NewSettlement(cfg Config) (*Settlement, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	if cfg.ProviderKey == nil {
		return nil, fmt.Errorf("%w: evm config has no provider key source", shared.ErrInvalidValue)
	}
	snd, err := newSender(cfg)
	if err != nil {
		return nil, err
	}
	escrow, err := bindings.NewFacilityEscrow(cfg.Escrow, cfg.Client)
	if err != nil {
		return nil, fmt.Errorf("evm: escrow binding: %w", err)
	}
	usdc, err := bindings.NewMockUSDC(cfg.USDC, cfg.Client)
	if err != nil {
		return nil, fmt.Errorf("evm: USDC binding: %w", err)
	}
	escrowABI, err := bindings.FacilityEscrowMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("evm: escrow ABI: %w", err)
	}
	usdcABI, err := bindings.MockUSDCMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("evm: USDC ABI: %w", err)
	}
	s := &Settlement{
		cfg: cfg, snd: snd, escrow: escrow, usdc: usdc, abis: contractABIs{escrow: escrowABI, usdc: usdcABI},
		providers: map[shared.ProviderID]*provider{}, routes: map[shared.VenueID]Route{},
	}
	byVenue := map[shared.VenueID]map[shared.AssetID]Market{}
	for _, m := range cfg.Markets {
		if byVenue[m.Venue] == nil {
			byVenue[m.Venue] = map[shared.AssetID]Market{}
		}
		byVenue[m.Venue][m.Asset] = m
	}
	// A Morpho market settles through FacilityEscrow.settleFill with its MorphoClosedMarketAdapter as the venue: the same
	// route as RefVenue, whose Market names the contract the escrow routes to (FR-MOR-05).
	for _, mm := range cfg.MorphoMarkets {
		if byVenue[mm.Venue] == nil {
			byVenue[mm.Venue] = map[shared.AssetID]Market{}
		}
		byVenue[mm.Venue][mm.Asset] = Market{Venue: mm.Venue, Asset: mm.Asset, RefVenue: mm.Adapter}
	}
	for venue, markets := range byVenue {
		s.routes[venue] = &refRoute{s: s, venue: venue, markets: markets}
	}
	return s, nil
}

// RegisterRoute adds the route of a venue ID not served yet; a venue ID that already has a route (built in or
// registered) is shared.ErrConflict.
func (s *Settlement) RegisterRoute(venue shared.VenueID, r Route) error {
	if !venue.IsValid() || r == nil {
		return fmt.Errorf("%w: a route needs a venue ID and an implementation", shared.ErrInvalidValue)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routes[venue]; ok {
		return fmt.Errorf("%w: venue %s already has a route", shared.ErrConflict, venue)
	}
	s.routes[venue] = r
	return nil
}

func (s *Settlement) route(venue shared.VenueID) (Route, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.routes[venue]
	if !ok {
		return nil, fmt.Errorf("%w: no settlement route for venue %q", shared.ErrNotFound, venue)
	}
	return r, nil
}

// ProviderAddress is the on-chain address of a registered provider (the address of its signing key).
func (s *Settlement) ProviderAddress(p shared.ProviderID) (common.Address, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pr, ok := s.providers[p]
	if !ok {
		return common.Address{}, false
	}
	return pr.address, true
}

func (s *Settlement) provider(p shared.ProviderID) (*provider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pr, ok := s.providers[p]
	if !ok {
		return nil, fmt.Errorf("%w: provider %q is not registered", shared.ErrNotFound, p)
	}
	return pr, nil
}

// RegisterProvider implements ports.Settlement.
func (s *Settlement) RegisterProvider(ctx context.Context, p shared.ProviderID, settlementAddress string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !p.IsValid() || settlementAddress == "" {
		return fmt.Errorf("%w: provider needs an ID and a settlement address", shared.ErrInvalidValue)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.providers[p]; ok {
		if old.settlementAddress != settlementAddress {
			return fmt.Errorf("%w: provider %s is registered with another address", shared.ErrConflict, p)
		}
		return nil
	}
	key, err := s.cfg.ProviderKey(settlementAddress)
	if err != nil || key == nil {
		return fmt.Errorf("%w: no signing key for settlement address %q: %v", shared.ErrInvalidValue, settlementAddress, err)
	}
	s.providers[p] = &provider{settlementAddress: settlementAddress, key: key, address: crypto.PubkeyToAddress(key.PublicKey)}
	return nil
}

// Execute implements ports.Settlement. A venue ID without a route is shared.ErrNotFound; the route's Lookup runs before
// Settle so an already settled fill moves nothing and answers its original receipt.
func (s *Settlement) Execute(ctx context.Context, ins ports.SettlementInstruction) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	if !ins.FillID.IsValid() {
		return ports.SettlementReceipt{}, fmt.Errorf("%w: empty fill ID", shared.ErrInvalidValue)
	}
	route, err := s.route(ins.VenueID)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	rc, found, err := route.Lookup(ctx, ins.FillID)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	if found {
		rc.AlreadySettled = true
		return rc, nil
	}
	if err := validInstruction(ins); err != nil {
		return ports.SettlementReceipt{}, err
	}
	return route.Settle(ctx, ins)
}

func validInstruction(ins ports.SettlementInstruction) error {
	if !ins.VenueID.IsValid() || !ins.PositionID.IsValid() || !ins.ProviderID.IsValid() || !ins.Asset.IsValid() ||
		!ins.Quantity.IsValid() || ins.Quantity.IsZero() || !ins.Price.IsValid() ||
		!ins.Proceeds.IsValid() || ins.Proceeds.Sign() <= 0 || ins.MaxDiscount.Value() < 0 ||
		ins.MaxDiscount.Value() > shared.BasisPointsDenominator {
		return fmt.Errorf("%w: invalid settlement instruction", shared.ErrInvalidValue)
	}
	return validRef(ins.Lock)
}

func validRef(ref ports.LockRef) error {
	if !ref.Purpose.IsValid() || ref.ID == "" {
		return fmt.Errorf("%w: invalid lock reference", shared.ErrInvalidValue)
	}
	return nil
}

func requirePositive(amount shared.Money) (*big.Int, error) {
	if !amount.IsValid() || amount.Sign() <= 0 {
		return nil, fmt.Errorf("%w: amount must be strictly positive", shared.ErrInvalidValue)
	}
	return USDCUnits(amount)
}

// FillSettled implements ports.Settlement: true when any route knows the fill as settled.
func (s *Settlement) FillSettled(ctx context.Context, fillID shared.FillID) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.Lock()
	venues := make([]shared.VenueID, 0, len(s.routes))
	for v := range s.routes {
		venues = append(venues, v)
	}
	s.mu.Unlock()
	sort.Slice(venues, func(i, j int) bool { return venues[i] < venues[j] })
	for _, v := range venues {
		route, err := s.route(v)
		if err != nil {
			return false, err
		}
		_, found, err := route.Lookup(ctx, fillID)
		if err != nil {
			return false, err
		}
		if found {
			return true, nil
		}
	}
	return false, nil
}

// Balances implements ports.Settlement from FacilityEscrow's balances.
func (s *Settlement) Balances(ctx context.Context, p shared.ProviderID) (ports.EscrowBalances, error) {
	pr, err := s.provider(p)
	if err != nil {
		return ports.EscrowBalances{}, err
	}
	opts := &bind.CallOpts{Context: ctx}
	total, err := s.escrow.TotalBalanceOf(opts, pr.address)
	if err != nil {
		return ports.EscrowBalances{}, fmt.Errorf("evm: total balance: %w", err)
	}
	locked, err := s.escrow.LockedBalanceOf(opts, pr.address)
	if err != nil {
		return ports.EscrowBalances{}, fmt.Errorf("evm: locked balance: %w", err)
	}
	free, err := s.escrow.FreeBalanceOf(opts, pr.address)
	if err != nil {
		return ports.EscrowBalances{}, fmt.Errorf("evm: free balance: %w", err)
	}
	var out ports.EscrowBalances
	for _, f := range []struct {
		dst *shared.Money
		src *big.Int
	}{{&out.Total, total}, {&out.Locked, locked}, {&out.Free, free}} {
		if *f.dst, err = MoneyFromUSDC(f.src); err != nil {
			return ports.EscrowBalances{}, err
		}
	}
	return out, nil
}

// receipt builds the receipt of a transaction; the clock gives SettledAt.
func (s *Settlement) receipt(r *types.Receipt, amount shared.Money) ports.SettlementReceipt {
	return ports.SettlementReceipt{Reference: r.TxHash.Hex(), SettledAt: s.cfg.Clock.Now(), Amount: amount, BadDebt: shared.ZeroMoney()}
}

// Deposit implements ports.Settlement: approve and FacilityEscrow.deposit signed with the provider's key.
func (s *Settlement) Deposit(ctx context.Context, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	units, pr, err := s.providerAmount(ctx, p, amount)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	defer s.snd.lock(pr.key)()
	approve, err := s.abis.usdc.Pack("approve", s.cfg.Escrow, units)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: packing approve: %w", err)
	}
	if _, err := s.snd.sendLocked(ctx, pr.key, s.cfg.USDC, approve); err != nil {
		return ports.SettlementReceipt{}, err
	}
	data, err := s.abis.escrow.Pack("deposit", units)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: packing deposit: %w", err)
	}
	r, err := s.snd.sendLocked(ctx, pr.key, s.cfg.Escrow, data)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.receipt(r, amount), nil
}

// Withdraw implements ports.Settlement: FacilityEscrow.withdraw signed with the provider's key.
func (s *Settlement) Withdraw(ctx context.Context, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	units, pr, err := s.providerAmount(ctx, p, amount)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	data, err := s.abis.escrow.Pack("withdraw", units)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: packing withdraw: %w", err)
	}
	r, err := s.snd.send(ctx, pr.key, s.cfg.Escrow, data)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.receipt(r, amount), nil
}

func (s *Settlement) providerAmount(ctx context.Context, p shared.ProviderID, amount shared.Money) (*big.Int, *provider, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	units, err := requirePositive(amount)
	if err != nil {
		return nil, nil, err
	}
	pr, err := s.provider(p)
	if err != nil {
		return nil, nil, err
	}
	return units, pr, nil
}

// Lock implements ports.Settlement: FacilityEscrow.lock, idempotent per reference.
func (s *Settlement) Lock(ctx context.Context, ref ports.LockRef, p shared.ProviderID, amount shared.Money) (ports.SettlementReceipt, error) {
	if err := validRef(ref); err != nil {
		return ports.SettlementReceipt{}, err
	}
	units, pr, err := s.providerAmount(ctx, p, amount)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	id := LockRefID(ref)
	data, err := s.abis.escrow.Pack("lock", id, pr.address, units)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: packing lock: %w", err)
	}
	defer s.snd.lock(s.cfg.Operator)()
	entry, err := s.escrow.LockOf(&bind.CallOpts{Context: ctx}, id)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: lock lookup: %w", err)
	}
	if entry.Provider != (common.Address{}) {
		return s.repeatLock(ctx, id, data, amount)
	}
	r, err := s.snd.sendLocked(ctx, s.cfg.Operator, s.cfg.Escrow, data)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.receipt(r, amount), nil
}

// repeatLock answers a Lock of an existing reference: the escrow accepts the same provider and amount as a no-op and
// refuses anything else with LockConflict, which the simulation reports; the receipt is the original lock's.
func (s *Settlement) repeatLock(ctx context.Context, id [32]byte, data []byte, amount shared.Money) (ports.SettlementReceipt, error) {
	if err := s.snd.simulate(ctx, operatorAddress(s.cfg), s.cfg.Escrow, data); err != nil {
		return ports.SettlementReceipt{}, err
	}
	hash, err := s.lockTx(ctx, id)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	rc := s.receipt(&types.Receipt{TxHash: hash}, amount)
	rc.AlreadySettled = true
	return rc, nil
}

// lockTx finds the transaction that created a lock from the Locked event.
func (s *Settlement) lockTx(ctx context.Context, id [32]byte) (common.Hash, error) {
	it, err := s.escrow.FilterLocked(&bind.FilterOpts{Start: s.cfg.FromBlock, Context: ctx}, [][32]byte{id}, nil)
	if err != nil {
		return common.Hash{}, fmt.Errorf("evm: Locked events: %w", err)
	}
	defer func() { _ = it.Close() }()
	if it.Next() {
		return it.Event.Raw.TxHash, nil
	}
	if err := it.Error(); err != nil {
		return common.Hash{}, fmt.Errorf("evm: Locked events: %w", err)
	}
	return common.Hash{}, fmt.Errorf("evm: lock %x exists but has no Locked event after block %d", id, s.cfg.FromBlock)
}

// unlockTx finds the transaction that released a lock, or the one that created it when it was drawn down by fills only.
func (s *Settlement) unlockTx(ctx context.Context, id [32]byte) (common.Hash, error) {
	it, err := s.escrow.FilterUnlocked(&bind.FilterOpts{Start: s.cfg.FromBlock, Context: ctx}, [][32]byte{id}, nil)
	if err != nil {
		return common.Hash{}, fmt.Errorf("evm: Unlocked events: %w", err)
	}
	defer func() { _ = it.Close() }()
	if it.Next() {
		return it.Event.Raw.TxHash, nil
	}
	if err := it.Error(); err != nil {
		return common.Hash{}, fmt.Errorf("evm: Unlocked events: %w", err)
	}
	return s.lockTx(ctx, id)
}

// Unlock implements ports.Settlement: FacilityEscrow.unlock, idempotent per reference.
func (s *Settlement) Unlock(ctx context.Context, ref ports.LockRef) (ports.SettlementReceipt, error) {
	if err := ctx.Err(); err != nil {
		return ports.SettlementReceipt{}, err
	}
	if err := validRef(ref); err != nil {
		return ports.SettlementReceipt{}, err
	}
	id := LockRefID(ref)
	data, err := s.abis.escrow.Pack("unlock", id)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: packing unlock: %w", err)
	}
	defer s.snd.lock(s.cfg.Operator)()
	entry, err := s.escrow.LockOf(&bind.CallOpts{Context: ctx}, id)
	if err != nil {
		return ports.SettlementReceipt{}, fmt.Errorf("evm: lock lookup: %w", err)
	}
	switch {
	case entry.Provider == (common.Address{}):
		return ports.SettlementReceipt{}, fmt.Errorf("%w: lock %s/%s", shared.ErrNotFound, ref.Purpose, ref.ID)
	case entry.Amount.Sign() == 0:
		hash, err := s.unlockTx(ctx, id)
		if err != nil {
			return ports.SettlementReceipt{}, err
		}
		rc := s.receipt(&types.Receipt{TxHash: hash}, shared.ZeroMoney())
		rc.AlreadySettled = true
		return rc, nil
	}
	r, err := s.snd.sendLocked(ctx, s.cfg.Operator, s.cfg.Escrow, data)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	released, err := MoneyFromUSDC(entry.Amount)
	if err != nil {
		return ports.SettlementReceipt{}, err
	}
	return s.receipt(r, released), nil
}
