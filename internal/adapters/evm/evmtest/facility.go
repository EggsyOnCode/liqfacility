package evmtest

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"reflect"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// MarketSpec is one RefVenue market to deploy.
type MarketSpec struct {
	Venue shared.VenueID
	Asset shared.AssetID
	// LLTVBP is the market's liquidation LTV in basis points (immutable on RefVenue).
	LLTVBP int64
}

// Spec lists what Deploy builds: one MockStockToken per distinct asset, one ReplayPriceOracle and RefVenue per market.
type Spec struct {
	Markets []MarketSpec
}

// Market is a deployed market.
type Market struct {
	Spec     MarketSpec
	RefVenue *Contract
	Oracle   *Contract
}

// Facility is a deployment of the facility contracts on a chain.
type Facility struct {
	Chain   *Chain
	USDC    *Contract
	Escrow  *Contract
	Phases  *Contract
	Tokens  map[shared.AssetID]*Contract
	Markets []*Market
	// assets keeps the distinct assets in deployment order.
	assets []shared.AssetID
}

var (
	oneEther  = new(big.Int).Mul(big.NewInt(1000), big.NewInt(1e18))
	lenderAcc = common.HexToAddress("0x000000000000000000000000000000000000dEaD")
)

// Deploy deploys MockUSDC, FacilityEscrow, PhaseOracle (operator = the chain's operator), then per asset a
// MockStockToken and per market a ReplayPriceOracle and a RefVenue allowed on the escrow.
func Deploy(t testing.TB, c *Chain, spec Spec) *Facility {
	t.Helper()
	op := c.OperatorAddress()
	f := &Facility{Chain: c, Tokens: map[shared.AssetID]*Contract{}}
	f.USDC = c.Deploy(t, "MockUSDC")
	f.Escrow = c.Deploy(t, "FacilityEscrow", f.USDC.Addr, op)
	f.Phases = c.Deploy(t, "PhaseOracle", op)
	for _, m := range spec.Markets {
		if _, ok := f.Tokens[m.Asset]; !ok {
			f.Tokens[m.Asset] = c.Deploy(t, "MockStockToken", "Mock "+m.Asset.String(), "m"+m.Asset.String())
			f.assets = append(f.assets, m.Asset)
		}
		oracle := c.Deploy(t, "ReplayPriceOracle", op)
		lltv := new(big.Int).Mul(big.NewInt(m.LLTVBP), big.NewInt(1e14)) // bp to 1e18 WAD
		rv := c.Deploy(t, "RefVenue", f.USDC.Addr, f.Tokens[m.Asset].Addr, lltv, lltv, uint32(10000), oracle.Addr, f.Phases.Addr, op, f.Escrow.Addr)
		f.Escrow.SendOperator(t, "setVenue", rv.Addr, true)
		f.Markets = append(f.Markets, &Market{Spec: m, RefVenue: rv, Oracle: oracle})
	}
	c.SetBalance(t, lenderAcc, oneEther)
	return f
}

// EVMConfig is the evm adapters' configuration for this deployment. The clock is the adapters' time; the signer
// derives provider keys with ProviderKey; BeforeSend is optional.
func (f *Facility) EVMConfig(clock ports.Clock, beforeSend func(ctx context.Context) error) evm.Config {
	cfg := evm.Config{
		Client: f.Chain.Client, ChainID: f.Chain.ChainID, Operator: f.Chain.Operator, Clock: clock,
		USDC: f.USDC.Addr, Escrow: f.Escrow.Addr, PhaseOracle: f.Phases.Addr, ProviderKey: ProviderKey, BeforeSend: beforeSend,
	}
	for _, a := range f.assets {
		cfg.Assets = append(cfg.Assets, evm.AssetToken{Asset: a, Token: f.Tokens[a].Addr})
	}
	for _, m := range f.Markets {
		cfg.Markets = append(cfg.Markets, evm.Market{Venue: m.Spec.Venue, Asset: m.Spec.Asset, RefVenue: m.RefVenue.Addr})
	}
	return cfg
}

// ProviderKey derives a provider's signing key deterministically from its settlement address string.
func ProviderKey(settlementAddress string) (*ecdsa.PrivateKey, error) {
	return crypto.ToECDSA(crypto.Keccak256([]byte("evmtest-provider-key:" + settlementAddress)))
}

// ProviderAddress is the on-chain address of the provider key derived from a settlement address string.
func ProviderAddress(settlementAddress string) common.Address {
	k, err := ProviderKey(settlementAddress)
	if err != nil {
		panic(err)
	}
	return crypto.PubkeyToAddress(k.PublicKey)
}

// FundProvider gives an address gas money and a large USDC balance (MockUSDC mints freely) so its deposits can be signed.
func (f *Facility) FundProvider(t testing.TB, a common.Address) {
	t.Helper()
	f.Chain.SetBalance(t, a, oneEther)
	f.USDC.SendOperator(t, "mint", a, new(big.Int).Mul(big.NewInt(1_000_000_000), big.NewInt(1e6)))
}

// Market returns the deployed market of a venue and asset.
func (f *Facility) Market(t testing.TB, venue shared.VenueID, asset shared.AssetID) *Market {
	t.Helper()
	for _, m := range f.Markets {
		if m.Spec.Venue == venue && m.Spec.Asset == asset {
			return m
		}
	}
	t.Fatalf("no market for venue %s asset %s", venue, asset)
	return nil
}

// SetOraclePrice sets the price of every market of the asset (the price the escrow's floor check reads, I9).
func (f *Facility) SetOraclePrice(t testing.TB, asset shared.AssetID, p shared.Price) {
	t.Helper()
	v := OraclePrice(p)
	for _, m := range f.Markets {
		if m.Spec.Asset == asset {
			m.Oracle.SendOperator(t, "setPrice", v)
		}
	}
}

// OpenPosition creates a borrower position on the RefVenue of (venue, asset): the lender supplies the liquidity, the
// borrower (impersonated, at BorrowerAddress(pos)) supplies the collateral and borrows the debt. The oracle price is
// raised while the position opens, so a position that is already unhealthy at the current price can be created, and
// restored afterwards.
func (f *Facility) OpenPosition(t testing.TB, venue shared.VenueID, pos shared.PositionID, asset shared.AssetID, collateral shared.Quantity, debt shared.Money) {
	t.Helper()
	m := f.Market(t, venue, asset)
	borrower := BorrowerAddress(pos)
	coll, d := StockUnits(collateral), USDCUnits(debt)
	prev := m.Oracle.Big(t, "price")
	huge := new(big.Int).Mul(big.NewInt(1e6), new(big.Int).Exp(big.NewInt(10), big.NewInt(36), nil))
	m.Oracle.SendOperator(t, "setPrice", huge)
	defer func() { m.Oracle.SendOperator(t, "setPrice", prev) }()

	f.Chain.SetBalance(t, borrower, oneEther)
	if d.Sign() > 0 {
		f.USDC.SendOperator(t, "mint", lenderAcc, d)
		f.USDC.SendAs(t, lenderAcc, "approve", m.RefVenue.Addr, d)
		m.RefVenue.SendAs(t, lenderAcc, "supply", d, lenderAcc)
	}
	token := f.Tokens[asset]
	token.SendOperator(t, "mint", borrower, coll)
	token.SendAs(t, borrower, "approve", m.RefVenue.Addr, coll)
	m.RefVenue.SendAs(t, borrower, "supplyCollateral", coll, borrower)
	if d.Sign() > 0 {
		m.RefVenue.SendAs(t, borrower, "borrow", d, borrower)
	}
}

// PositionRaw reads a position's raw collateral and borrow shares from the market's RefVenue.
func (f *Facility) PositionRaw(t testing.TB, venue shared.VenueID, asset shared.AssetID, pos shared.PositionID) (collateral, borrowShares *big.Int) {
	t.Helper()
	out := f.Market(t, venue, asset).RefVenue.Call(t, "position", BorrowerAddress(pos))
	v := reflect.ValueOf(out[0])
	return toBig(t, v.FieldByName("Collateral").Interface()), toBig(t, v.FieldByName("BorrowShares").Interface())
}

// EscrowOf returns the escrow balances (total, locked, free) of an address in USDC base units.
func (f *Facility) EscrowOf(t testing.TB, a common.Address) (total, locked, free *big.Int) {
	t.Helper()
	return f.Escrow.Big(t, "totalBalanceOf", a), f.Escrow.Big(t, "lockedBalanceOf", a), f.Escrow.Big(t, "freeBalanceOf", a)
}

// USDCOf is an address's USDC balance in base units.
func (f *Facility) USDCOf(t testing.TB, a common.Address) *big.Int {
	t.Helper()
	return f.USDC.Big(t, "balanceOf", a)
}

// StockOf is an address's balance of the asset's token in base units.
func (f *Facility) StockOf(t testing.TB, asset shared.AssetID, a common.Address) *big.Int {
	t.Helper()
	tok, ok := f.Tokens[asset]
	if !ok { // an asset with no market on chain has no token and nobody holds any of it
		return new(big.Int)
	}
	return tok.Big(t, "balanceOf", a)
}

// PositionState reads a position as the port sees it: collateral, and debt as the venue's share maths gives it (assets
// rounded up, Morpho SharesMathLib with virtual shares 1e6 and virtual assets 1). ok is false when the position holds
// neither collateral nor debt.
func (f *Facility) PositionState(t testing.TB, venue shared.VenueID, asset shared.AssetID, pos shared.PositionID) (collateral shared.Quantity, debt shared.Money, ok bool) {
	t.Helper()
	m := f.Market(t, venue, asset)
	coll, shares := f.PositionRaw(t, venue, asset, pos)
	tb := m.RefVenue.Call(t, "totalBorrow")
	assets, tShares := toBig(t, tb[0]), toBig(t, tb[1])
	num := new(big.Int).Mul(shares, new(big.Int).Add(assets, big.NewInt(1)))
	den := new(big.Int).Add(tShares, big.NewInt(1_000_000))
	d := new(big.Int).Add(num, new(big.Int).Sub(den, big.NewInt(1)))
	d.Div(d, den)
	return QuantityOf(coll), MoneyOf(d), coll.Sign() > 0 || shares.Sign() > 0
}

// VenueReceived is the USDC the escrow has paid to the RefVenue contracts of a venue ID, summed over the FillSettled
// events of the escrow.
func (f *Facility) VenueReceived(t testing.TB, venue shared.VenueID) *big.Int {
	t.Helper()
	mine := map[common.Address]bool{}
	for _, m := range f.Markets {
		if m.Spec.Venue == venue {
			mine[m.RefVenue.Addr] = true
		}
	}
	ev := f.Escrow.ABI.Events["FillSettled"]
	total := new(big.Int)
	for _, l := range f.Escrow.Logs(t, 0, f.Chain.HeadNumber(t)) {
		if len(l.Topics) == 0 || l.Topics[0] != ev.ID || !mine[common.BytesToAddress(l.Topics[2].Bytes())] {
			continue
		}
		out, err := ev.Inputs.NonIndexed().Unpack(l.Data)
		if err != nil {
			t.Fatal(err)
		}
		total.Add(total, toBig(t, out[2])) // positionId, collateralQty, usdcPaid, ...
	}
	return total
}

// FillSettledEvents returns the decoded FillSettled events of the escrow in log order.
func (f *Facility) FillSettledEvents(t testing.TB) []FillEvent {
	t.Helper()
	ev := f.Escrow.ABI.Events["FillSettled"]
	var out []FillEvent
	for _, l := range f.Escrow.Logs(t, 0, f.Chain.HeadNumber(t)) {
		if len(l.Topics) == 0 || l.Topics[0] != ev.ID {
			continue
		}
		v, err := ev.Inputs.NonIndexed().Unpack(l.Data)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, FillEvent{
			FillID: l.Topics[1], Venue: common.BytesToAddress(l.Topics[2].Bytes()), Provider: common.BytesToAddress(l.Topics[3].Bytes()),
			CollateralQty: toBig(t, v[1]), USDCPaid: toBig(t, v[2]), DebtRepaid: toBig(t, v[3]),
			ExcessToBorrower: toBig(t, v[4]), BadDebt: toBig(t, v[5]), TxHash: l.TxHash,
		})
	}
	return out
}

// FillEvent is a decoded FacilityEscrow.FillSettled.
type FillEvent struct {
	FillID                                                         common.Hash
	Venue, Provider                                                common.Address
	CollateralQty, USDCPaid, DebtRepaid, ExcessToBorrower, BadDebt *big.Int
	TxHash                                                         common.Hash
}

// Repay has the borrower of a position repay assets of USDC (the borrower is impersonated and funded with USDC first).
// On a queue-marked position that becomes healthy RefVenue emits Cured.
func (f *Facility) Repay(t testing.TB, venue shared.VenueID, asset shared.AssetID, pos shared.PositionID, amount shared.Money) {
	t.Helper()
	m := f.Market(t, venue, asset)
	b := BorrowerAddress(pos)
	d := USDCUnits(amount)
	f.USDC.SendOperator(t, "mint", b, d)
	f.USDC.SendAs(t, b, "approve", m.RefVenue.Addr, d)
	m.RefVenue.SendAs(t, b, "repay", d, new(big.Int), b)
}

// Liquidate has a third party liquidate a position on the venue contract (open-market liquidation, which RefVenue allows
// only when the phase is Open and the position is not queue-marked and unhealthy); the position's borrower address is
// the liquidator's counterpart. It emits RefVenue.Liquidated.
func (f *Facility) Liquidate(t testing.TB, venue shared.VenueID, asset shared.AssetID, pos shared.PositionID, seized shared.Quantity) {
	t.Helper()
	m := f.Market(t, venue, asset)
	liq := common.HexToAddress("0x00000000000000000000000000000000000000c1")
	f.FundProvider(t, liq)
	f.USDC.SendAs(t, liq, "approve", m.RefVenue.Addr, new(big.Int).Mul(big.NewInt(1e6), big.NewInt(1e6)))
	m.RefVenue.SendAs(t, liq, "liquidate", BorrowerAddress(pos), StockUnits(seized), liq)
}
