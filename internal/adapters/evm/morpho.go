package evm

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm/bindings"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Morpho Blue support of the evm adapters (FR-MOR-05, D-22, D-31). Fills reach a Morpho market through its
// MorphoClosedMarketAdapter, driven by FacilityEscrow.settleFill exactly like a RefVenue fill; the position ID on chain is the
// borrower address left-padded to 32 bytes. Reads go to Morpho Blue itself (position and market state).

// morphoABIJSON is the slice of Morpho Blue's ABI the gateway reads (v1.0.0, positions and markets by market ID).
const morphoABIJSON = `[
 {"type":"function","name":"position","stateMutability":"view",
  "inputs":[{"name":"id","type":"bytes32"},{"name":"user","type":"address"}],
  "outputs":[{"name":"supplyShares","type":"uint256"},{"name":"borrowShares","type":"uint128"},{"name":"collateral","type":"uint128"}]},
 {"type":"function","name":"market","stateMutability":"view",
  "inputs":[{"name":"id","type":"bytes32"}],
  "outputs":[{"name":"totalSupplyAssets","type":"uint128"},{"name":"totalSupplyShares","type":"uint128"},
   {"name":"totalBorrowAssets","type":"uint128"},{"name":"totalBorrowShares","type":"uint128"},
   {"name":"lastUpdate","type":"uint128"},{"name":"fee","type":"uint128"}]}
]`

// morphoSupplyCollateralTopic is Morpho's SupplyCollateral(bytes32 indexed id, address indexed caller, address indexed onBehalf,
// uint256 assets); the borrowers of a market are the onBehalf accounts of its events.
var morphoSupplyCollateralTopic = crypto.Keccak256Hash([]byte("SupplyCollateral(bytes32,address,address,uint256)"))

// morphoMarket is the Morpho Blue side of a gateway market.
type morphoMarket struct {
	morpho   common.Address
	id       [32]byte
	contract *bind.BoundContract
}

// newMorphoGwMarket binds a Morpho market through its adapter: the adapter names the Morpho Blue contract, the market ID and the
// LLTV, so the configuration cannot disagree with the deployment.
func newMorphoGwMarket(ctx context.Context, cfg Config, mm MorphoMarket) (*gwMarket, error) {
	adapter, err := bindings.NewMorphoClosedMarketAdapter(mm.Adapter, cfg.Client)
	if err != nil {
		return nil, fmt.Errorf("evm: Morpho adapter binding: %w", err)
	}
	opts := &bind.CallOpts{Context: ctx}
	morpho, err := adapter.Morpho(opts)
	if err != nil {
		return nil, fmt.Errorf("evm: adapter %s morpho: %w", mm.Adapter, err)
	}
	id, err := adapter.MarketId(opts)
	if err != nil {
		return nil, fmt.Errorf("evm: adapter %s marketId: %w", mm.Adapter, err)
	}
	params, err := adapter.MarketParams(opts)
	if err != nil {
		return nil, fmt.Errorf("evm: adapter %s marketParams: %w", mm.Adapter, err)
	}
	lltv, err := shared.NewBasisPoints(new(big.Int).Div(params.Lltv, lltvToBP).Int64())
	if err != nil {
		return nil, err
	}
	parsed, err := abi.JSON(strings.NewReader(morphoABIJSON))
	if err != nil {
		return nil, fmt.Errorf("evm: Morpho ABI: %w", err)
	}
	contract := bind.NewBoundContract(morpho, parsed, cfg.Client, cfg.Client, cfg.Client)
	return &gwMarket{
		Market: Market{Venue: mm.Venue, Asset: mm.Asset, RefVenue: mm.Adapter}, lltv: lltv, next: cfg.FromBlock,
		borrowers: map[common.Address]struct{}{}, mor: &morphoMarket{morpho: morpho, id: id, contract: contract},
	}, nil
}

// readMorpho is the view of a position on a Morpho market; ok is false when it holds neither collateral nor debt. The debt is
// Morpho's share maths at the last accrual, rounded up. A Morpho position is never queue-marked (FR-MOR-04).
func (g *VenueGateway) readMorpho(ctx context.Context, m *gwMarket, pos shared.PositionID) (ports.PositionView, bool, error) {
	opts := &bind.CallOpts{Context: ctx}
	var p, mk []any
	if err := m.mor.contract.Call(opts, &p, "position", m.mor.id, BorrowerAddress(pos)); err != nil {
		return ports.PositionView{}, false, fmt.Errorf("evm: morpho position: %w", err)
	}
	borrowShares, err := bigAt(p, 1)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	collateral, err := bigAt(p, 2)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	if collateral.Sign() == 0 && borrowShares.Sign() == 0 {
		return ports.PositionView{}, false, nil
	}
	if err := m.mor.contract.Call(opts, &mk, "market", m.mor.id); err != nil {
		return ports.PositionView{}, false, fmt.Errorf("evm: morpho market: %w", err)
	}
	totalAssets, err := bigAt(mk, 2)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	totalShares, err := bigAt(mk, 3)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	debt, err := debtOfShares(borrowShares, totalAssets, totalShares)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	coll, err := QuantityFromStock(collateral)
	if err != nil {
		return ports.PositionView{}, false, err
	}
	return ports.PositionView{
		VenueID: m.Venue, PositionID: pos, Asset: m.Asset, Collateral: coll, Debt: debt, LiquidationThreshold: m.lltv,
	}, true, nil
}

// scanMorpho reads the SupplyCollateral events of the market since the last scan.
func (g *VenueGateway) scanMorpho(ctx context.Context, m *gwMarket) error {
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
	logs, err := g.cfg.Client.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(start), ToBlock: new(big.Int).SetUint64(head),
		Addresses: []common.Address{m.mor.morpho},
		Topics:    [][]common.Hash{{morphoSupplyCollateralTopic}, {common.Hash(m.mor.id)}},
	})
	if err != nil {
		return fmt.Errorf("evm: SupplyCollateral events: %w", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, l := range logs {
		if len(l.Topics) == 4 && !l.Removed {
			m.borrowers[common.BytesToAddress(l.Topics[3].Bytes())] = struct{}{}
		}
	}
	m.next = head + 1
	return nil
}

// debtOfShares converts borrow shares to assets rounding up (Morpho's SharesMathLib with virtual shares 1e6 and assets 1).
func debtOfShares(shares, totalAssets, totalShares *big.Int) (shared.Money, error) {
	num := new(big.Int).Mul(shares, new(big.Int).Add(totalAssets, virtualAssets))
	den := new(big.Int).Add(totalShares, virtualShares)
	up := new(big.Int).Add(num, new(big.Int).Sub(den, big.NewInt(1)))
	return MoneyFromUSDC(up.Div(up, den))
}

// bigAt reads output i of a Morpho view call as a big integer.
func bigAt(out []any, i int) (*big.Int, error) {
	if i >= len(out) {
		return nil, fmt.Errorf("evm: morpho call returned %d values, want index %d", len(out), i)
	}
	v, ok := out[i].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("evm: morpho call returned %T at %d, want *big.Int", out[i], i)
	}
	return v, nil
}
