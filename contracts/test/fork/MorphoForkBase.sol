// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test, Vm} from "forge-std/Test.sol";
import {IMorphoBlueMin} from "./IMorphoBlueMin.sol";
import {MorphoClosedMarketAdapter} from "../../src/MorphoClosedMarketAdapter.sol";
import {IMorphoClosedMarketAdapter} from "../../src/interfaces/IMorphoClosedMarketAdapter.sol";
import {PhaseOracle} from "../../src/PhaseOracle.sol";
import {FacilityEscrow} from "../../src/FacilityEscrow.sol";
import {IFacilityEscrow} from "../../src/interfaces/IFacilityEscrow.sol";
import {IPhaseOracle} from "../../src/interfaces/IPhaseOracle.sol";
import {MockStockToken} from "../../src/mocks/MockStockToken.sol";
import {ReplayPriceOracle} from "../../src/oracles/ReplayPriceOracle.sol";

interface IERC20Min {
    function balanceOf(address who) external view returns (uint256);
    function approve(address spender, uint256 amount) external returns (bool);
    function transfer(address to, uint256 amount) external returns (bool);
    function decimals() external view returns (uint8);
}

/// @dev Shared setup of the Morpho fork tests (L14-morpho, FR-MOR-01 to FR-MOR-06).
///
///      The tests run against the committed anvil state dump (D-29), served by a local anvil
///      started with `--load-state` (scripts/fork/forge-test.sh does it). They connect to the
///      RPC URL in `LIQ_FORK_RPC` (default http://127.0.0.1:8545). A missing anvil makes setUp
///      revert: the tests fail, they never skip.
///
///      The market parameters come from `testdata/fork/manifest.json`, written by
///      scripts/fork/setup.sh (PROVISIONAL D-L14-01). Fields: block (number), morpho, usdc,
///      stock, oracle, oracleOwner, irm (addresses), lltv (decimal string), marketId (bytes32 hex).
///
///      Units. USDC 6 decimals, stock 18. Oracle price follows Morpho: 75 USDC per whole stock is
///      75e24 (price of one raw collateral unit in raw loan units, scaled by 1e36).
abstract contract MorphoForkBase is Test {
    address internal constant BASE_USDC = 0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913;
    address internal constant BASE_MORPHO = 0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb;
    uint256 internal constant BASE_CHAIN_ID = 8453;

    bytes32 internal constant CLOSED_FILL_TOPIC =
        keccak256("ClosedMarketFill(address,address,uint256,uint256,uint256,uint256,uint256)");
    bytes32 internal constant FILL_SETTLED_TOPIC =
        keccak256("FillSettled(bytes32,address,uint256,uint256,uint256,uint256,uint256)");

    uint256 internal constant COLL = 100e18;
    uint256 internal constant WAD = 1e18;
    uint256 internal constant PRICE_UNIT = 1e24; // 1 USDC per whole stock

    // manifest
    uint256 internal manifestBlock;
    IMorphoBlueMin internal morpho;
    address internal usdc;
    MockStockToken internal stock;
    ReplayPriceOracle internal oracle;
    address internal oracleOwner;
    address internal irm;
    uint256 internal lltv;
    bytes32 internal marketId;
    string internal forkUrl;

    // facility
    PhaseOracle internal phases;
    FacilityEscrow internal escrow;
    MorphoClosedMarketAdapter internal adapter;
    uint256 internal trigger;
    uint16 internal cap;

    address internal operator = makeAddr("operator");
    address internal lender = makeAddr("lender");
    address internal borrower = makeAddr("borrower");
    address internal provider = makeAddr("provider");
    address internal liquidator = makeAddr("liquidator");
    address internal stranger = makeAddr("stranger");

    function setUp() public virtual {
        forkUrl = vm.envOr("LIQ_FORK_RPC", string("http://127.0.0.1:8545"));
        vm.createSelectFork(forkUrl);
        string memory json = vm.readFile("../testdata/fork/manifest.json");
        manifestBlock = vm.parseJsonUint(json, ".block");
        morpho = IMorphoBlueMin(vm.parseJsonAddress(json, ".morpho"));
        usdc = vm.parseJsonAddress(json, ".usdc");
        stock = MockStockToken(vm.parseJsonAddress(json, ".stock"));
        oracle = ReplayPriceOracle(vm.parseJsonAddress(json, ".oracle"));
        oracleOwner = vm.parseJsonAddress(json, ".oracleOwner");
        irm = vm.parseJsonAddress(json, ".irm");
        lltv = vm.parseJsonUint(json, ".lltv");
        marketId = vm.parseJsonBytes32(json, ".marketId");

        if (stock.allowlistMode()) {
            vm.prank(stock.owner());
            stock.setAllowlistMode(false);
        }

        trigger = lltv - 0.06e18;
        cap = uint16(10_000 - lltv / 1e14);
        phases = new PhaseOracle(operator);
        escrow = new FacilityEscrow(usdc, operator);
        adapter = _deploy(trigger, cap);
        vm.prank(operator);
        escrow.setVenue(address(adapter), true);

        // liquidity: the lender supplies 1,000,000 USDC
        deal(usdc, lender, 1_000_000e6);
        vm.startPrank(lender);
        IERC20Min(usdc).approve(address(morpho), type(uint256).max);
        morpho.supply(_params(), 1_000_000e6, 0, lender, "");
        vm.stopPrank();
    }

    // ---- deployment and market helpers ----

    function _params() internal view returns (IMorphoBlueMin.MarketParams memory) {
        return IMorphoBlueMin.MarketParams(usdc, address(stock), address(oracle), irm, lltv);
    }

    function _adapterParams()
        internal
        view
        returns (IMorphoClosedMarketAdapter.MarketParams memory)
    {
        return IMorphoClosedMarketAdapter.MarketParams(
            usdc, address(stock), address(oracle), irm, lltv
        );
    }

    function _deploy(uint256 trigger_, uint16 cap_) internal returns (MorphoClosedMarketAdapter) {
        return new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(escrow), _adapterParams(), trigger_, cap_
        );
    }

    function _setPrice(uint256 usdcPerStock) internal {
        vm.prank(oracleOwner);
        oracle.setPrice(usdcPerStock * PRICE_UNIT);
    }

    /// @dev Opens a position for `who`: COLL collateral and debt = COLL x priceUsdc x ltv. The
    ///      loan is taken at 100 USDC per stock, then the oracle moves to `priceUsdc`, so the
    ///      position has exactly `ltvWad` at `priceUsdc`. Returns the debt in USDC raw units.
    function _open(address who, uint256 priceUsdc, uint256 ltvWad)
        internal
        returns (uint256 debt)
    {
        debt = (COLL / 1e18) * priceUsdc * 1e6 * ltvWad / WAD;
        _setPrice(100);
        stock.mint(who, COLL);
        vm.startPrank(who);
        stock.approve(address(morpho), COLL);
        morpho.supplyCollateral(_params(), COLL, who, "");
        morpho.borrow(_params(), debt, 0, who, who);
        vm.stopPrank();
        _setPrice(priceUsdc);
    }

    function _authorize(address who, bool on) internal {
        vm.prank(who);
        morpho.setAuthorization(address(adapter), on);
    }

    function _phase(IPhaseOracle.Phase p) internal {
        vm.prank(operator);
        phases.setPhase(address(stock), p, uint64(block.timestamp + 1 days));
    }

    /// @dev The borrower's debt in USDC raw units, rounded up as Morpho does (virtual 1e6 / 1).
    function _debt(address who) internal returns (uint256) {
        morpho.accrueInterest(_params());
        (, uint128 borrowShares,) = morpho.position(marketId, who);
        (,, uint128 tBA, uint128 tBS,,) = morpho.market(marketId);
        uint256 num = uint256(borrowShares) * (uint256(tBA) + 1);
        uint256 den = uint256(tBS) + 1e6;
        return (num + den - 1) / den;
    }

    function _collateralOf(address who) internal view returns (uint256) {
        (,, uint128 c) = morpho.position(marketId, who);
        return c;
    }

    function _borrowShares(address who) internal view returns (uint256) {
        (, uint128 s,) = morpho.position(marketId, who);
        return s;
    }

    function pid(address who) internal pure returns (bytes32) {
        return bytes32(uint256(uint160(who)));
    }

    /// @dev USDC paid for `qty` stock units at the current oracle price less `discountBps`.
    function _paid(uint256 qty, uint256 discountBps) internal view returns (uint256) {
        uint256 value = qty * oracle.price() / 1e36;
        return value * (10_000 - discountBps) / 10_000;
    }

    /// @dev Funds the adapter with `usdcPaid` as FacilityEscrow does before calling settleFill.
    function _fund(uint256 usdcPaid) internal {
        deal(usdc, address(adapter), usdcPaid);
    }

    /// @dev Direct fill as the escrow (the adapter's only caller).
    function _fill(address who, uint256 qty, uint256 usdcPaid)
        internal
        returns (uint256 repaid, uint256 excess, uint256 bad)
    {
        _fund(usdcPaid);
        vm.prank(address(escrow));
        return adapter.settleFill(pid(who), qty, usdcPaid, provider);
    }

    /// @dev Ready state: borrower authorised, phase Closed.
    function _ready() internal {
        _authorize(borrower, true);
        _phase(IPhaseOracle.Phase.Closed);
    }

    function _absDiff(uint256 a, uint256 b) internal pure returns (uint256) {
        return a > b ? a - b : b - a;
    }

    function _firstLog(Vm.Log[] memory logs, address emitter, bytes32 topic0)
        internal
        pure
        returns (Vm.Log memory out, bool found)
    {
        for (uint256 i = 0; i < logs.length; i++) {
            if (
                logs[i].emitter == emitter && logs[i].topics.length > 0
                    && logs[i].topics[0] == topic0
            ) {
                return (logs[i], true);
            }
        }
    }
}
