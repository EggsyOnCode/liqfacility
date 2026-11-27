package evmtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// This file is the Morpho fork harness of milestone M9 (D-29, D-31, PROVISIONAL D-L14-01). It starts anvil from the committed
// state dump with --load-state and never with --fork-url, so nothing here touches the network (FR-MOR-06).

// ForkManifest is testdata/fork/manifest.json, written by scripts/fork/setup.sh next to the dump.
type ForkManifest struct {
	// Block is the pinned Base block number the dump was taken at.
	Block uint64 `json:"block"`
	// Dump is the file name of the anvil --dump-state file inside testdata/fork, "base-<block>.json".
	Dump string `json:"dump"`
	// Morpho, USDC, Stock, Oracle, OracleOwner and IRM are addresses; LLTV is a decimal string scaled by 1e18; MarketID is
	// the 0x-prefixed Morpho market ID (keccak256 of the abi-encoded market parameters).
	Morpho      string `json:"morpho"`
	USDC        string `json:"usdc"`
	Stock       string `json:"stock"`
	Oracle      string `json:"oracle"`
	OracleOwner string `json:"oracleOwner"`
	IRM         string `json:"irm"`
	LLTV        string `json:"lltv"`
	MarketID    string `json:"marketId"`
}

// The real Base deployments the fork must contain (verified with cast code on the fork by setup.sh).
const (
	BaseMorphoBlue = "0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb"
	BaseUSDC       = "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"
)

// ForkDir is testdata/fork.
func ForkDir() string { return filepath.Join(RepoRoot(), "testdata", "fork") }

// LoadForkManifest reads the manifest; a missing or malformed file fails the test (it is the committed contract of FR-MOR-01).
func LoadForkManifest(t testing.TB) ForkManifest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ForkDir(), "manifest.json"))
	if err != nil {
		t.Fatalf("fork manifest: %v (scripts/fork/setup.sh writes it with the state dump)", err)
	}
	var m ForkManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("fork manifest: %v", err)
	}
	return m
}

// DumpPath is the state dump file of the manifest.
func (m ForkManifest) DumpPath() string { return filepath.Join(ForkDir(), m.Dump) }

// Lltv is the market's LLTV scaled by 1e18.
func (m ForkManifest) Lltv() *big.Int {
	v, ok := new(big.Int).SetString(m.LLTV, 10)
	if !ok {
		panic("evmtest: manifest lltv is not a decimal string: " + m.LLTV)
	}
	return v
}

// LltvBP is the market's LLTV in basis points.
func (m ForkManifest) LltvBP() int64 { return new(big.Int).Div(m.Lltv(), big.NewInt(1e14)).Int64() }

// StartForkAnvil starts anvil on the committed dump (--load-state, no --fork-url) and stops it when the test ends. Automine is on
// and gas is free, like StartAnvil. A missing anvil or dump fails the test.
func StartForkAnvil(t testing.TB, m ForkManifest) *Chain {
	t.Helper()
	if _, err := os.Stat(AnvilPath()); err != nil {
		t.Fatalf("anvil not found at %s (%v): the fork tests need Foundry's anvil; this is a failure, not a skip", AnvilPath(), err)
	}
	if _, err := os.Stat(m.DumpPath()); err != nil {
		t.Fatalf("state dump: %v (scripts/fork/setup.sh commits it)", err)
	}
	key, err := crypto.HexToECDSA(operatorKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		port, err := freePort()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(AnvilPath(), "--port", strconv.Itoa(port), "--load-state", m.DumpPath(),
			"--base-fee", "0", "--gas-price", "0", "--disable-code-size-limit", "--silent")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Start(); err != nil {
			t.Fatalf("starting anvil: %v", err)
		}
		c, err := waitReady("http://127.0.0.1:"+strconv.Itoa(port), cmd)
		if err != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
			lastErr = fmt.Errorf("%w: %s", err, stderr.String())
			continue
		}
		c.Operator, c.cmd = key, cmd
		t.Cleanup(c.Stop)
		// anvil mines with the wall clock; resume chain time at the dump's head block so a scenario clock that starts
		// shortly after it can move block time forward (block time never goes back).
		c.must(t, nil, "evm_setTime", c.HeadTime(t).Unix()+1)
		c.SetBalance(t, c.OperatorAddress(), oneEther)
		return c
	}
	t.Fatalf("anvil --load-state did not become ready: %v", lastErr)
	return nil
}

// Fork is the loaded Base state: the real Morpho Blue and USDC, the market of the manifest and its replay oracle.
type Fork struct {
	Chain  *Chain
	M      ForkManifest
	Morpho *Contract
	USDC   *Contract
	Stock  *Contract
	Oracle *Contract
	Params morphoParams
}

// morphoParams is Morpho's MarketParams tuple (the field names are the ABI component names in camel case).
type morphoParams struct {
	LoanToken       common.Address
	CollateralToken common.Address
	Oracle          common.Address
	Irm             common.Address
	Lltv            *big.Int
}

var (
	liquidatorAcc = common.HexToAddress("0x00000000000000000000000000000000000000c1")
	morphoLender  = common.HexToAddress("0x000000000000000000000000000000000000dE01")
)

// NewFork starts anvil on the dump and binds the contracts of the manifest.
func NewFork(t testing.TB) *Fork {
	t.Helper()
	m := LoadForkManifest(t)
	c := StartForkAnvil(t, m)
	f := &Fork{Chain: c, M: m}
	f.Morpho = c.Load(t, "IMorphoBlueMin", common.HexToAddress(m.Morpho))
	f.USDC = c.Load(t, "MockUSDC", common.HexToAddress(m.USDC)) // ERC-20 ABI only
	f.Stock = c.Load(t, "MockStockToken", common.HexToAddress(m.Stock))
	f.Oracle = c.Load(t, "ReplayPriceOracle", common.HexToAddress(m.Oracle))
	f.Params = morphoParams{common.HexToAddress(m.USDC), common.HexToAddress(m.Stock), common.HexToAddress(m.Oracle), common.HexToAddress(m.IRM), m.Lltv()}
	return f
}

// FundUSDC sets an account's balance of the real Base USDC by writing its storage (no network transfer): the balance mapping
// slot is searched among the first slots of the FiatToken layout and the write is kept only if balanceOf reads it back.
func (f *Fork) FundUSDC(t testing.TB, who common.Address, amount *big.Int) {
	t.Helper()
	for slot := int64(0); slot < 24; slot++ {
		key := crypto.Keccak256Hash(common.LeftPadBytes(who.Bytes(), 32), common.LeftPadBytes(big.NewInt(slot).Bytes(), 32))
		var old string
		f.Chain.must(t, &old, "eth_getStorageAt", f.USDC.Addr.Hex(), key.Hex(), "latest")
		f.Chain.must(t, nil, "anvil_setStorageAt", f.USDC.Addr.Hex(), key.Hex(), common.BytesToHash(amount.Bytes()).Hex())
		if f.USDC.Big(t, "balanceOf", who).Cmp(amount) == 0 {
			return
		}
		f.Chain.must(t, nil, "anvil_setStorageAt", f.USDC.Addr.Hex(), key.Hex(), old)
	}
	t.Fatalf("FundUSDC: found no balance slot of %s in the first 24 slots", f.USDC.Addr.Hex())
}

// SetOraclePrice moves the market oracle (the ReplayPriceOracle owner is impersonated).
func (f *Fork) SetOraclePrice(t testing.TB, p shared.Price) {
	t.Helper()
	owner := common.HexToAddress(f.M.OracleOwner)
	f.Chain.SetBalance(t, owner, oneEther)
	f.Oracle.SendAs(t, owner, "setPrice", OraclePrice(p))
}

// ForkFacility is the facility contracts deployed on the fork next to the market: PhaseOracle, FacilityEscrow and the
// MorphoClosedMarketAdapter bound to the market.
type ForkFacility struct {
	*Fork
	Phases  *Contract
	Escrow  *Contract
	Adapter *Contract
	Trigger *big.Int
	CapBps  uint16
}

// DeployForkFacility deploys PhaseOracle and FacilityEscrow (operator = the chain's operator) and the adapter with the given
// trigger LTV (1e18) and discount cap, and allows the adapter as a venue on the escrow.
func DeployForkFacility(t testing.TB, f *Fork, trigger *big.Int, capBps uint16) *ForkFacility {
	t.Helper()
	op := f.Chain.OperatorAddress()
	ff := &ForkFacility{Fork: f, Trigger: trigger, CapBps: capBps}
	ff.Phases = f.Chain.Deploy(t, "PhaseOracle", op)
	ff.Escrow = f.Chain.Deploy(t, "FacilityEscrow", f.USDC.Addr, op)
	ff.Adapter = f.Chain.Deploy(t, "MorphoClosedMarketAdapter", f.Morpho.Addr, ff.Phases.Addr, ff.Escrow.Addr, f.Params, trigger, capBps)
	ff.Escrow.SendOperator(t, "setVenue", ff.Adapter.Addr, true)
	return ff
}

// TriggerBelowLltv is the standard test trigger: the LLTV minus six percentage points.
func TriggerBelowLltv(m ForkManifest) *big.Int {
	return new(big.Int).Sub(m.Lltv(), big.NewInt(6e16))
}

// FullCapBps is the largest cap D-27 allows: 10 000 minus the LLTV in basis points.
func FullCapBps(m ForkManifest) uint16 { return uint16(10_000 - m.LltvBP()) }

// EVMConfig is the evm adapters' configuration for one Morpho venue ID and asset on this deployment.
func (ff *ForkFacility) EVMConfig(clock ports.Clock, beforeSend func(ctx context.Context) error, venue shared.VenueID, asset shared.AssetID) evm.Config {
	return evm.Config{
		Client: ff.Chain.Client, ChainID: ff.Chain.ChainID, Operator: ff.Chain.Operator, Clock: clock,
		USDC: ff.USDC.Addr, Escrow: ff.Escrow.Addr, PhaseOracle: ff.Phases.Addr, ProviderKey: ProviderKey, BeforeSend: beforeSend,
		Assets:        []evm.AssetToken{{Asset: asset, Token: ff.Stock.Addr}},
		MorphoMarkets: []evm.MorphoMarket{{Venue: venue, Asset: asset, Adapter: ff.Adapter.Addr}},
	}
}

// FundProvider gives an address gas money and a large USDC balance so its deposits can be signed.
func (f *Fork) FundProvider(t testing.TB, a common.Address) {
	t.Helper()
	f.Chain.SetBalance(t, a, oneEther)
	f.FundUSDC(t, a, new(big.Int).Mul(big.NewInt(1_000_000_000), big.NewInt(1e6)))
}

// OpenPosition creates a Morpho position at BorrowerAddress(pos): the lender supplies the liquidity, the borrower supplies the
// collateral, borrows the debt and authorises the adapter. The oracle is raised while the position opens, so a position that
// is already above the LLTV at the current price can be created, and restored afterwards. A zero debt opens collateral only.
func (ff *ForkFacility) OpenPosition(t testing.TB, pos shared.PositionID, collateral shared.Quantity, debt shared.Money) {
	t.Helper()
	b := BorrowerAddress(pos)
	coll, d := StockUnits(collateral), USDCUnits(debt)
	prev := ff.Oracle.Big(t, "price")
	owner := common.HexToAddress(ff.M.OracleOwner)
	ff.Chain.SetBalance(t, owner, oneEther)
	huge := new(big.Int).Mul(big.NewInt(1e6), new(big.Int).Exp(big.NewInt(10), big.NewInt(36), nil))
	ff.Oracle.SendAs(t, owner, "setPrice", huge)
	defer func() { ff.Oracle.SendAs(t, owner, "setPrice", prev) }()

	ff.Chain.SetBalance(t, b, oneEther)
	if d.Sign() > 0 {
		ff.Chain.SetBalance(t, morphoLender, oneEther)
		ff.FundUSDC(t, morphoLender, new(big.Int).Add(d, new(big.Int).Mul(big.NewInt(1_000), big.NewInt(1e6))))
		ff.USDC.SendAs(t, morphoLender, "approve", ff.Morpho.Addr, d)
		ff.Morpho.SendAs(t, morphoLender, "supply", ff.Params, d, new(big.Int), morphoLender, []byte{})
	}
	ff.Stock.SendOperator(t, "mint", b, coll)
	ff.Stock.SendAs(t, b, "approve", ff.Morpho.Addr, coll)
	ff.Morpho.SendAs(t, b, "supplyCollateral", ff.Params, coll, b, []byte{})
	if d.Sign() > 0 {
		ff.Morpho.SendAs(t, b, "borrow", ff.Params, d, new(big.Int), b, b)
	}
	ff.Morpho.SendAs(t, b, "setAuthorization", ff.Adapter.Addr, true)
}

// PositionRaw is a position's collateral and borrow shares on Morpho.
func (f *Fork) PositionRaw(t testing.TB, pos shared.PositionID) (collateral, borrowShares *big.Int) {
	t.Helper()
	out := f.Morpho.Call(t, "position", marketID(f.M), BorrowerAddress(pos))
	return toBig(t, out[2]), toBig(t, out[1])
}

func marketID(m ForkManifest) [32]byte { return common.HexToHash(m.MarketID) }

// MarketID is the Morpho market ID.
func (f *Fork) MarketID() [32]byte { return marketID(f.M) }

// PositionState is a position as Morpho's share maths gives it: collateral and debt (assets rounded up, virtual shares 1e6 and
// virtual assets 1), at the last accrual. ok is false when the position holds neither collateral nor debt.
func (f *Fork) PositionState(t testing.TB, pos shared.PositionID) (collateral shared.Quantity, debt shared.Money, ok bool) {
	t.Helper()
	coll, shares := f.PositionRaw(t, pos)
	mk := f.Morpho.Call(t, "market", f.MarketID())
	tBA, tBS := toBig(t, mk[2]), toBig(t, mk[3])
	num := new(big.Int).Mul(shares, new(big.Int).Add(tBA, big.NewInt(1)))
	den := new(big.Int).Add(tBS, big.NewInt(1_000_000))
	d := new(big.Int).Add(num, new(big.Int).Sub(den, big.NewInt(1)))
	d.Div(d, den)
	return QuantityOf(coll), MoneyOf(d), coll.Sign() > 0 || shares.Sign() > 0
}

// Liquidate has a third party liquidate a position through Morpho Blue's standard liquidation, seizing the given collateral. It
// emits Morpho's Liquidate event and works whatever the adapter or the phase says (FR-MOR-04).
func (f *Fork) Liquidate(t testing.TB, pos shared.PositionID, seized shared.Quantity) {
	t.Helper()
	f.Chain.SetBalance(t, liquidatorAcc, oneEther)
	f.FundUSDC(t, liquidatorAcc, new(big.Int).Mul(big.NewInt(1_000_000_000), big.NewInt(1e6)))
	f.USDC.SendAs(t, liquidatorAcc, "approve", f.Morpho.Addr, new(big.Int).Mul(big.NewInt(1e9), big.NewInt(1e6)))
	f.Morpho.SendAs(t, liquidatorAcc, "liquidate", f.Params, BorrowerAddress(pos), StockUnits(seized), new(big.Int), []byte{})
}

// FillSettledEvents decodes the escrow's FillSettled events in log order.
func (ff *ForkFacility) FillSettledEvents(t testing.TB) []FillEvent {
	t.Helper()
	ev := ff.Escrow.ABI.Events["FillSettled"]
	var out []FillEvent
	for _, l := range ff.Escrow.Logs(t, 0, ff.Chain.HeadNumber(t)) {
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

// EscrowOf returns the escrow balances (total, locked, free) of an address in USDC base units.
func (ff *ForkFacility) EscrowOf(t testing.TB, a common.Address) (total, locked, free *big.Int) {
	t.Helper()
	return ff.Escrow.Big(t, "totalBalanceOf", a), ff.Escrow.Big(t, "lockedBalanceOf", a), ff.Escrow.Big(t, "freeBalanceOf", a)
}

// ForkFundingSettlement decorates the evm Settlement so every registered provider's key gets gas money and USDC on the fork.
type ForkFundingSettlement struct {
	*evm.Settlement
	F         *ForkFacility
	T         testing.TB
	Addresses map[shared.ProviderID]common.Address
}

// RegisterProvider registers on the inner settlement, then funds the provider's key.
func (s *ForkFundingSettlement) RegisterProvider(ctx context.Context, p shared.ProviderID, settlementAddress string) error {
	if err := s.Settlement.RegisterProvider(ctx, p, settlementAddress); err != nil {
		return err
	}
	addr, ok := s.Settlement.ProviderAddress(p)
	if !ok {
		return fmt.Errorf("evmtest: registered provider %s has no address", p)
	}
	if _, seen := s.Addresses[p]; !seen {
		s.F.FundProvider(s.T, addr)
		s.Addresses[p] = addr
	}
	return nil
}

// ForkScenarioRun holds the handles of a scenario run on the fork.
type ForkScenarioRun struct {
	Facility  *ForkFacility
	Settle    *ForkFundingSettlement
	Gateway   *evm.VenueGateway
	Positions []scenario.Position
}

// NewForkScenarioBackend returns the Options.NewBackend of a scenario run on the fork and the ForkScenarioRun that is filled
// once Run has called it. The scenario must use one venue ID and one asset: the venue ID becomes the Morpho venue, the asset's
// token is the manifest's MockStockToken. The scenario's positions are opened on Morpho with the market's LLTV (the scenario's
// lltv_bp must equal it). Chain time follows the scenario clock, so the dump's head block must be older than the scenario start.
func NewForkScenarioBackend(t testing.TB, sc *scenario.Scenario) (func(clock ports.Clock) (*scenario.Backend, error), *ForkScenarioRun) {
	t.Helper()
	run := &ForkScenarioRun{Positions: sc.Positions}
	if len(sc.Assets) != 1 {
		t.Fatalf("scenario %s: the fork backend serves one asset, got %d", sc.Name, len(sc.Assets))
	}
	a := sc.Assets[0]
	asset, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address)
	if err != nil {
		t.Fatal(err)
	}
	venues := map[string]bool{}
	for _, p := range sc.Positions {
		venues[p.Venue] = true
	}
	names := make([]string, 0, len(venues))
	for v := range venues {
		names = append(names, v)
	}
	sort.Strings(names)
	if len(names) != 1 {
		t.Fatalf("scenario %s: the fork backend serves one venue ID, got %v", sc.Name, names)
	}
	venue := shared.VenueID(names[0])
	return func(clock ports.Clock) (*scenario.Backend, error) {
		f := NewFork(t)
		if got := f.M.LltvBP(); len(sc.Positions) > 0 && sc.Positions[0].LLTVBP != got {
			t.Fatalf("scenario %s: positions use lltv_bp %d, the fork market has %d", sc.Name, sc.Positions[0].LLTVBP, got)
		}
		ff := DeployForkFacility(t, f, TriggerBelowLltv(f.M), FullCapBps(f.M))
		cfg := ff.EVMConfig(clock, f.Chain.FollowClock(clock.Now), venue, asset)
		settle, err := evm.NewSettlement(cfg)
		if err != nil {
			return nil, err
		}
		gw, err := evm.NewVenueGateway(cfg)
		if err != nil {
			return nil, err
		}
		run.Facility = ff
		run.Settle = &ForkFundingSettlement{Settlement: settle, F: ff, T: t, Addresses: map[shared.ProviderID]common.Address{}}
		run.Gateway = gw
		var last shared.Price
		var haveLast bool
		return &scenario.Backend{
			Settlement: run.Settle,
			Venue:      gw,
			OpenPosition: func(v shared.VenueID, pos shared.PositionID, _ shared.AssetID, collateral shared.Quantity, debt shared.Money, _ shared.BasisPoints) error {
				ff.OpenPosition(t, pos, collateral, debt)
				return gw.TrackPosition(v, pos)
			},
			SetOraclePrice: func(_ shared.AssetID, p shared.Price) error {
				if haveLast && last.Equal(p) {
					return nil
				}
				last, haveLast = p, true
				f.SetOraclePrice(t, p)
				return nil
			},
		}, nil
	}, run
}
