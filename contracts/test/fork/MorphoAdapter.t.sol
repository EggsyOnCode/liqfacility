// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Vm} from "forge-std/Test.sol";
import {MorphoForkBase, IERC20Min} from "./MorphoForkBase.sol";
import {IMorphoBlueMin} from "./IMorphoBlueMin.sol";
import {MorphoClosedMarketAdapter} from "../../src/MorphoClosedMarketAdapter.sol";
import {IMorphoClosedMarketAdapter} from "../../src/interfaces/IMorphoClosedMarketAdapter.sol";
import {IFacilityVenue} from "../../src/interfaces/IFacilityVenue.sol";
import {IFacilityEscrow} from "../../src/interfaces/IFacilityEscrow.sol";
import {IPhaseOracle} from "../../src/interfaces/IPhaseOracle.sol";

/// @dev L14-morpho forge tests, against the committed Base fork state (D-29, D-31).
///      FR-MOR-01 (market on the fork), FR-MOR-02 (authorised borrowers, Closed/Reopening only),
///      FR-MOR-03 (trigger, health, discount cap), FR-MOR-04 (limits), FR-MOR-06 (offline).
///      Decisions: D-22, D-23, D-27, D-28 (floor, debt cap, excess, bad debt), D-53.
contract MorphoAdapterTest is MorphoForkBase {
    // The position the tests use: price 75 USDC per stock, LTV `lltv - 0.02`.
    uint256 internal constant P = 75;

    function _posLtv() internal view returns (uint256) {
        return lltv - 0.02e18;
    }

    // ======================================================================================
    // FR-MOR-01: the market exists on the fork
    // ======================================================================================

    function test_FR_MOR_01_MorphoBlueAndUsdcAreTheRealBaseDeployments() public view {
        assertEq(address(morpho), BASE_MORPHO, "morpho address");
        assertGt(address(morpho).code.length, 1000, "morpho code");
        assertEq(usdc, BASE_USDC, "usdc is the real Base USDC");
        assertGt(usdc.code.length, 100, "usdc code");
        assertEq(IERC20Min(usdc).decimals(), 6);
    }

    function test_FR_MOR_01_MarketIsCreatedWithTheManifestParameters() public view {
        (address l, address c, address o, address i, uint256 m) = morpho.idToMarketParams(marketId);
        assertEq(l, usdc, "loan token");
        assertEq(c, address(stock), "collateral token");
        assertEq(o, address(oracle), "oracle");
        assertEq(i, irm, "irm");
        assertEq(m, lltv, "lltv");
        assertEq(marketId, keccak256(abi.encode(_params())), "market id is keccak(params)");
        (,,,, uint128 lastUpdate,) = morpho.market(marketId);
        assertGt(lastUpdate, 0, "market was created");
    }

    function test_FR_MOR_01_LltvAndIrmAreEnabledOnMorpho() public view {
        assertTrue(morpho.isLltvEnabled(lltv), "lltv enabled");
        assertTrue(morpho.isIrmEnabled(irm), "irm enabled");
        assertGt(lltv, 0);
        assertLt(lltv, 1e18);
    }

    function test_FR_MOR_01_CollateralIsMockStockTokenAnd18Decimals() public view {
        assertEq(stock.decimals(), 18);
        assertGt(bytes(stock.symbol()).length, 0);
    }

    function test_FR_MOR_01_OracleIsTheReplayPriceOracleAndOnlyItsOwnerSetsPrices() public {
        assertTrue(oracleOwner != address(0));
        assertEq(oracle.owner(), oracleOwner);
        vm.prank(stranger);
        vm.expectRevert();
        oracle.setPrice(1e26);
        _setPrice(100);
        assertEq(oracle.price(), 100e24, "oracle serves the replayed price to Morpho");
    }

    function test_FR_MOR_01_MarketAcceptsSupplyBorrowAndCollateral() public {
        uint256 debt = _open(borrower, P, _posLtv());
        assertEq(_collateralOf(borrower), COLL);
        assertApproxEqAbs(_debt(borrower), debt, 2);
    }

    // ======================================================================================
    // FR-MOR-06: offline, pinned
    // ======================================================================================

    function test_FR_MOR_06_ForkIsServedByALocalAnvilNotTheLiveRpc() public view {
        bytes memory u = bytes(forkUrl);
        bool local = _startsWith(u, "http://127.0.0.1") || _startsWith(u, "http://localhost")
            || _startsWith(u, "ws://127.0.0.1") || _startsWith(u, "ws://localhost");
        assertTrue(local, "fork tests must use the local anvil that loaded the committed state");
    }

    function test_FR_MOR_06_ManifestBlockIsPinnedAndTheForkHeadIsNotBeforeIt() public view {
        assertGt(manifestBlock, 0, "pinned block");
        assertGe(block.number, manifestBlock, "loaded state is at or after the pinned block");
    }

    function _startsWith(bytes memory a, string memory prefix) internal pure returns (bool) {
        bytes memory p = bytes(prefix);
        if (a.length < p.length) return false;
        for (uint256 i = 0; i < p.length; i++) {
            if (a[i] != p[i]) return false;
        }
        return true;
    }

    // ======================================================================================
    // Views and constructor (FR-MOR-01 binding, D-27 cap)
    // ======================================================================================

    function test_FR_MOR_02_ViewsExposeTheBindings() public view {
        assertEq(adapter.morpho(), address(morpho));
        assertEq(adapter.phaseOracle(), address(phases));
        assertEq(adapter.facilityEscrow(), address(escrow));
        assertEq(adapter.marketId(), marketId);
        assertEq(adapter.triggerLtv(), trigger);
        assertEq(adapter.maxDiscountBps(), cap);
        IMorphoClosedMarketAdapter.MarketParams memory mp = adapter.marketParams();
        assertEq(mp.loanToken, usdc);
        assertEq(mp.collateralToken, address(stock));
        assertEq(mp.oracle, address(oracle));
        assertEq(mp.irm, irm);
        assertEq(mp.lltv, lltv);
    }

    function test_FR_MOR_02_OraclePriceMirrorsTheMarketOracle_D28() public {
        _setPrice(75);
        assertEq(adapter.oraclePrice(), 75e24);
        _setPrice(61);
        assertEq(adapter.oraclePrice(), 61e24);
    }

    function test_FR_MOR_02_IsBorrowerAuthorizedFollowsMorphoSetAuthorization() public {
        assertFalse(adapter.isBorrowerAuthorized(borrower));
        _authorize(borrower, true);
        assertTrue(adapter.isBorrowerAuthorized(borrower));
        assertFalse(adapter.isBorrowerAuthorized(stranger));
        _authorize(borrower, false);
        assertFalse(adapter.isBorrowerAuthorized(borrower));
    }

    function test_D27_ConstructorAcceptsTheCapExactlyOneMinusLltv() public {
        MorphoClosedMarketAdapter a = _deploy(trigger, cap);
        assertEq(a.maxDiscountBps(), 10_000 - lltv / 1e14);
    }

    function test_D27_ConstructorRejectsACapAboveOneMinusLltv() public {
        uint16 tooHigh = cap + 1;
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(escrow), _adapterParams(), trigger, tooHigh
        );
    }

    function testFuzz_D27_CapIsBoundedByOneMinusLltv(uint16 requested) public {
        bool ok = requested <= 10_000 - lltv / 1e14;
        if (ok) {
            MorphoClosedMarketAdapter a = _deploy(trigger, requested);
            assertEq(a.maxDiscountBps(), requested);
        } else {
            vm.expectRevert();
            new MorphoClosedMarketAdapter(
                address(morpho),
                address(phases),
                address(escrow),
                _adapterParams(),
                trigger,
                requested
            );
        }
    }

    function test_FR_MOR_03_ConstructorTriggerMustBeBelowLltvAndNonZero() public {
        // lltv - 1 is the highest accepted trigger
        MorphoClosedMarketAdapter a = _deploy(lltv - 1, cap);
        assertEq(a.triggerLtv(), lltv - 1);
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(escrow), _adapterParams(), lltv, cap
        );
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(escrow), _adapterParams(), lltv + 1, cap
        );
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(escrow), _adapterParams(), 0, cap
        );
    }

    function test_FR_MOR_02_ConstructorRejectsZeroAddresses() public {
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(0), address(phases), address(escrow), _adapterParams(), trigger, cap
        );
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(0), address(escrow), _adapterParams(), trigger, cap
        );
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(0), _adapterParams(), trigger, cap
        );
    }

    function test_FR_MOR_01_ConstructorRejectsMarketParamsThatAreNotAMorphoMarket() public {
        IMorphoClosedMarketAdapter.MarketParams memory bad = _adapterParams();
        bad.lltv = lltv + 1; // not a created market
        vm.expectRevert();
        new MorphoClosedMarketAdapter(
            address(morpho), address(phases), address(escrow), bad, trigger, cap
        );
    }

    // ======================================================================================
    // ltvOf
    // ======================================================================================

    function test_FR_MOR_03_LtvOfIsZeroWithoutAPosition() public view {
        assertEq(adapter.ltvOf(borrower), 0);
    }

    function test_FR_MOR_03_LtvOfIsDebtOverCollateralValueAtTheMarketOracle() public {
        _open(borrower, P, 0.8e18);
        assertApproxEqRel(adapter.ltvOf(borrower), 0.8e18, 1e9, "0.8 at 75");
        _setPrice(60); // value 6000 against debt 6000 x 75/75 ... debt unchanged
        assertApproxEqRel(adapter.ltvOf(borrower), 1.0e18, 1e9, "1.0 at 60");
        _setPrice(50);
        assertApproxEqRel(adapter.ltvOf(borrower), 1.2e18, 1e9, "1.2 at 50");
    }

    function test_FR_MOR_03_LtvOfAtOrAboveOneMeansUnderwater() public {
        _open(borrower, 50, 1.2e18);
        assertGe(adapter.ltvOf(borrower), 1e18);
    }

    // ======================================================================================
    // FR-MOR-02: happy path and its events
    // ======================================================================================

    struct Evt {
        uint256 qty;
        uint256 paid;
        uint256 repaid;
        uint256 ltvBefore;
        uint256 ltvAfter;
    }

    function _closedFill(Vm.Log[] memory logs) internal view returns (Evt memory e) {
        (Vm.Log memory l, bool found) = _firstLog(logs, address(adapter), CLOSED_FILL_TOPIC);
        assertTrue(found, "ClosedMarketFill emitted");
        assertEq(address(uint160(uint256(l.topics[1]))), borrower, "indexed borrower");
        assertEq(address(uint160(uint256(l.topics[2]))), provider, "indexed receiver");
        (e.qty, e.paid, e.repaid, e.ltvBefore, e.ltvAfter) =
            abi.decode(l.data, (uint256, uint256, uint256, uint256, uint256));
    }

    function _fillSettled(Vm.Log[] memory logs)
        internal
        view
        returns (uint256 qty, uint256 paid, uint256 repaid, uint256 excess, uint256 bad)
    {
        (Vm.Log memory f, bool found) = _firstLog(logs, address(adapter), FILL_SETTLED_TOPIC);
        assertTrue(found, "FillSettled emitted");
        assertEq(f.topics[1], pid(borrower), "indexed positionId");
        assertEq(address(uint160(uint256(f.topics[2]))), provider, "indexed receiver");
        (qty, paid, repaid, excess, bad) =
            abi.decode(f.data, (uint256, uint256, uint256, uint256, uint256));
    }

    function test_FR_MOR_02_FillRepaysDebtAndWithdrawsCollateralToTheProvider() public {
        uint256 debt = _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = 10e18;
        uint256 paid = _paid(qty, 500);
        uint256 debtBefore = _debt(borrower);
        assertApproxEqAbs(debtBefore, debt, 2);

        uint256 ltvBefore = adapter.ltvOf(borrower);
        vm.recordLogs();
        (uint256 repaid, uint256 excess, uint256 bad) = _fill(borrower, qty, paid);
        Vm.Log[] memory logs = vm.getRecordedLogs();

        assertEq(repaid, paid, "debt repaid equals USDC paid when below the debt");
        assertEq(excess, 0);
        assertEq(bad, 0);
        assertApproxEqAbs(_debt(borrower), debtBefore - paid, 2, "debt on Morpho");
        assertEq(_collateralOf(borrower), COLL - qty, "collateral on Morpho");
        assertEq(stock.balanceOf(provider), qty, "collateral reaches the provider");
        assertEq(IERC20Min(usdc).balanceOf(address(adapter)), 0, "adapter keeps no USDC");
        assertEq(stock.balanceOf(address(adapter)), 0, "adapter keeps no collateral");
        assertLe(adapter.ltvOf(borrower), ltvBefore, "no less healthy");

        Evt memory e = _closedFill(logs);
        assertEq(e.qty, qty);
        assertEq(e.paid, paid);
        assertEq(e.repaid, paid);
        assertEq(e.ltvBefore, ltvBefore, "ltvBefore in the event");
        assertEq(e.ltvAfter, adapter.ltvOf(borrower), "ltvAfter in the event");

        (uint256 fq, uint256 fu, uint256 fd, uint256 fe, uint256 fb) = _fillSettled(logs);
        assertEq(fq, qty);
        assertEq(fu, paid);
        assertEq(fd, paid);
        assertEq(fe, 0);
        assertEq(fb, 0);
    }

    function test_FR_MOR_02_OnlyTheFacilityEscrowCanSettle_NotFacilityEscrow() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        address[3] memory callers = [stranger, operator, borrower];
        for (uint256 i = 0; i < callers.length; i++) {
            vm.prank(callers[i]);
            vm.expectRevert(IFacilityVenue.NotFacilityEscrow.selector);
            adapter.settleFill(pid(borrower), 10e18, paid, provider);
        }
        assertEq(_collateralOf(borrower), COLL, "nothing moved");
    }

    function test_FR_MOR_02_PositionIdWithDirtyHighBitsReverts() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert();
        adapter.settleFill(
            bytes32(uint256(uint160(borrower)) | (uint256(1) << 200)), 10e18, paid, provider
        );
    }

    // ---- authorisation ----

    function test_FR_MOR_02_UnauthorisedBorrowerIsRefused_BorrowerNotAuthorized() public {
        _open(borrower, P, _posLtv());
        _phase(IPhaseOracle.Phase.Closed);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(
                IMorphoClosedMarketAdapter.BorrowerNotAuthorized.selector, borrower
            )
        );
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
        assertEq(_collateralOf(borrower), COLL, "nothing moved");
    }

    function test_FR_MOR_02_RevokedAuthorisationStopsFills() public {
        _open(borrower, P, _posLtv());
        _ready();
        _fill(borrower, 10e18, _paid(10e18, 500));
        _authorize(borrower, false);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(
                IMorphoClosedMarketAdapter.BorrowerNotAuthorized.selector, borrower
            )
        );
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_02_AuthorisationOfAnotherBorrowerDoesNotCoverThisOne() public {
        _open(borrower, P, _posLtv());
        _authorize(stranger, true);
        _phase(IPhaseOracle.Phase.Closed);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(
                IMorphoClosedMarketAdapter.BorrowerNotAuthorized.selector, borrower
            )
        );
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    // ---- phase ----

    function test_FR_MOR_02_ActsWhileClosed() public {
        _open(borrower, P, _posLtv());
        _authorize(borrower, true);
        _phase(IPhaseOracle.Phase.Closed);
        (uint256 repaid,,) = _fill(borrower, 10e18, _paid(10e18, 500));
        assertGt(repaid, 0);
    }

    function test_FR_MOR_02_ActsWhileReopening_D07() public {
        _open(borrower, P, _posLtv());
        _authorize(borrower, true);
        _phase(IPhaseOracle.Phase.Reopening);
        (uint256 repaid,,) = _fill(borrower, 10e18, _paid(10e18, 500));
        assertGt(repaid, 0);
    }

    function test_FR_MOR_02_RefusedWhileOpen_MarketOpen() public {
        _open(borrower, P, _posLtv());
        _authorize(borrower, true);
        _phase(IPhaseOracle.Phase.Open);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(IMorphoClosedMarketAdapter.MarketOpen.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_02_RefusedWhenNoPhaseWasEverPublished_MarketOpen() public {
        _open(borrower, P, _posLtv());
        _authorize(borrower, true);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(IMorphoClosedMarketAdapter.MarketOpen.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_02_ExpiredClosedRecordReadsOpen_MarketOpen_D25() public {
        _open(borrower, P, _posLtv());
        _authorize(borrower, true);
        vm.prank(operator);
        phases.setPhase(
            address(stock), IPhaseOracle.Phase.Closed, uint64(block.timestamp + 1 hours)
        );
        vm.warp(block.timestamp + 1 hours + 1);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(IMorphoClosedMarketAdapter.MarketOpen.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_02_ThePhaseOfAnotherAssetDoesNotUnlockThisMarket() public {
        _open(borrower, P, _posLtv());
        _authorize(borrower, true);
        vm.prank(operator);
        phases.setPhase(
            makeAddr("other-token"), IPhaseOracle.Phase.Closed, uint64(block.timestamp + 1 days)
        );
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(IMorphoClosedMarketAdapter.MarketOpen.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_02_PhaseIsCheckedBeforeAuthorisation() public {
        _open(borrower, P, _posLtv());
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(IMorphoClosedMarketAdapter.MarketOpen.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    // ======================================================================================
    // FR-MOR-03: trigger, discount cap (D-27), health
    // ======================================================================================

    function test_FR_MOR_03_BelowTheTriggerIsRefused_BelowTrigger() public {
        _open(borrower, P, trigger - 0.02e18);
        _ready();
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectPartialRevert(IMorphoClosedMarketAdapter.BelowTrigger.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
        assertEq(_collateralOf(borrower), COLL);
    }

    function test_FR_MOR_03_BelowTriggerCarriesTheLtvAndTheThreshold() public {
        _open(borrower, P, trigger - 0.02e18);
        _ready();
        uint256 ltv = adapter.ltvOf(borrower);
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(IMorphoClosedMarketAdapter.BelowTrigger.selector, ltv, trigger)
        );
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_03_JustAboveTheTriggerIsAccepted() public {
        _open(borrower, P, trigger + 0.005e18);
        _ready();
        (uint256 repaid,,) = _fill(borrower, 10e18, _paid(10e18, 500));
        assertGt(repaid, 0);
    }

    function test_FR_MOR_03_TriggerOfOneDeploymentDoesNotAffectAnother() public {
        // a second adapter with a trigger just under the LLTV refuses what the first accepts
        MorphoClosedMarketAdapter strict = _deploy(lltv - 1, cap);
        vm.prank(operator);
        escrow.setVenue(address(strict), true);
        _open(borrower, P, _posLtv());
        vm.prank(borrower);
        morpho.setAuthorization(address(strict), true);
        _phase(IPhaseOracle.Phase.Closed);
        uint256 paid = _paid(10e18, 500);
        deal(usdc, address(strict), paid);
        vm.prank(address(escrow));
        vm.expectPartialRevert(IMorphoClosedMarketAdapter.BelowTrigger.selector);
        strict.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_FR_MOR_03_ActsAboveTheLltvToo_StandardLiquidationIsNotRequired() public {
        _open(borrower, P, lltv + 0.05e18); // above the LLTV
        _ready();
        uint256 ltvBefore = adapter.ltvOf(borrower);
        assertGt(ltvBefore, lltv);
        _fill(borrower, 10e18, _paid(10e18, 300)); // 3% < 1 - LTV
        assertLe(adapter.ltvOf(borrower), ltvBefore);
    }

    function test_D27_DiscountAboveTheCapIsRefused_DiscountAboveCap() public {
        // 14% LLTV cap at lltv 0.86 or 20% at 0.8: ask for one basis point more than the cap
        _open(borrower, P, trigger + 0.005e18);
        _ready();
        uint256 over = uint256(cap) + 1;
        uint256 paid = _paid(10e18, over);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(
                IMorphoClosedMarketAdapter.DiscountAboveCap.selector, over, uint256(cap)
            )
        );
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_D27_DiscountExactlyAtTheCapIsAccepted() public {
        _open(borrower, P, trigger + 0.005e18); // 1 - LTV is larger than the cap here
        _ready();
        (uint256 repaid,,) = _fill(borrower, 10e18, _paid(10e18, cap));
        assertGt(repaid, 0);
    }

    function test_D27_ACheaperCapAdapterRefusesWhatTheFullCapAdapterAccepts() public {
        MorphoClosedMarketAdapter low = _deploy(trigger, 100);
        vm.prank(operator);
        escrow.setVenue(address(low), true);
        _open(borrower, P, trigger + 0.005e18);
        vm.prank(borrower);
        morpho.setAuthorization(address(low), true);
        _phase(IPhaseOracle.Phase.Closed);
        uint256 paid = _paid(10e18, 500); // 5% > 1%
        deal(usdc, address(low), paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(IMorphoClosedMarketAdapter.DiscountAboveCap.selector, 500, 100)
        );
        low.settleFill(pid(borrower), 10e18, paid, provider);
    }

    function test_D27_HealthCheckUsesTheFillTimeReferencePrice() public {
        // The same fill (same USDC) is healthy at one oracle price and not at another: the check
        // reads the oracle at fill time, not a stored price.
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = 10e18;
        uint256 paid = _paid(qty, 500); // 5% below 75
        _fund(paid);
        // price rises to 100: the same USDC is now a 29% discount, above the cap
        _setPrice(100);
        vm.prank(address(escrow));
        vm.expectRevert();
        adapter.settleFill(pid(borrower), qty, paid, provider);
        // back at 75 it settles
        _setPrice(75);
        vm.prank(address(escrow));
        adapter.settleFill(pid(borrower), qty, paid, provider);
    }

    function test_FR_MOR_03_AFillThatWorsensHealthIsRefused_WouldWorsenHealth() public {
        // LTV 0.95 is above the LLTV; a 10% discount is within the cap (<= 1 - LLTV) but above
        // 1 - LTV = 5%, so repaying that way raises the LTV.
        if (cap < 1000) return; // not reachable for LLTVs above 0.9, covered by the fuzz test
        _open(borrower, 60, 0.95e18);
        _ready();
        uint256 paid = _paid(10e18, 1000);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectPartialRevert(IMorphoClosedMarketAdapter.WouldWorsenHealth.selector);
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
        assertEq(_collateralOf(borrower), COLL);
    }

    function test_FR_MOR_03_TheSameFillAtOnePercentLessDiscountIsAccepted() public {
        _open(borrower, 60, 0.95e18);
        _ready();
        uint256 ltvBefore = adapter.ltvOf(borrower);
        _fill(borrower, 10e18, _paid(10e18, 300)); // 3% < 5%
        assertLe(adapter.ltvOf(borrower), ltvBefore);
    }

    function testFuzz_FR_MOR_03_FillsNeverLeaveThePositionLessHealthy(
        uint256 ltvSeed,
        uint256 dSeed,
        uint256 qSeed
    ) public {
        uint256 ltvIn = bound(ltvSeed, trigger, 0.999e18);
        uint256 d = bound(dSeed, 0, 10_000);
        uint256 qty = bound(qSeed, 1, 100) * 1e18;
        // debt must be borrowable at the opening price of 100 against the LLTV
        uint256 debtWanted = 100 * P * 1e6 * ltvIn / WAD;
        vm.assume(debtWanted <= 100 * 100 * 1e6 * lltv / WAD);
        _open(borrower, P, ltvIn);
        _ready();
        uint256 ltv = adapter.ltvOf(borrower);
        uint256 paid = _paid(qty, d);
        vm.assume(paid > 0);
        if (_debt(borrower) < paid) return; // the excess path has its own test
        _fund(paid);

        // expected outcome by the documented check order
        bytes4 expected;
        bool expectedBelowLiqPrice;
        if (ltv < trigger) {
            expected = IMorphoClosedMarketAdapter.BelowTrigger.selector;
        } else if (d > cap) {
            expected = IMorphoClosedMarketAdapter.DiscountAboveCap.selector;
        } else {
            uint256 lhs = (10_000 - d) * WAD; // (1 - d) vs LTV, both scaled by 1e18 x 1e4
            uint256 rhs = ltv * 10_000;
            // skip the equality band where rounding decides
            vm.assume(lhs > rhs + 1e16 * 10_000 / 1e4 || lhs + 1e16 * 10_000 / 1e4 < rhs);
            if (lhs < rhs) {
                expected = IMorphoClosedMarketAdapter.WouldWorsenHealth.selector;
            } else {
                // Above the LLTV Morpho's own liquidation prices the collateral at its incentive
                // (discount 1 - 1/LIF, LIF = min(1.15, 1 / (1 - 0.3 * (1 - LLTV)))). A fill
                // that is accepted there cannot be cheaper than that (PROVISIONAL D-L14-03).
                vm.assume(ltv + 1e14 < lltv || ltv > lltv + 1e14);
                if (ltv > lltv) {
                    uint256 lif = WAD * WAD / (WAD - 0.3e18 * (WAD - lltv) / WAD);
                    if (lif > 1.15e18) lif = 1.15e18;
                    uint256 incentiveBps = (WAD - WAD * WAD / lif) / 1e14;
                    vm.assume(d + 2 < incentiveBps || d > incentiveBps + 2);
                    if (d > incentiveBps) expectedBelowLiqPrice = true;
                }
            }
        }

        vm.prank(address(escrow));
        if (expectedBelowLiqPrice) {
            vm.expectPartialRevert(MorphoClosedMarketAdapter.FillBelowLiquidationPrice.selector);
            adapter.settleFill(pid(borrower), qty, paid, provider);
        } else if (expected != bytes4(0)) {
            vm.expectPartialRevert(expected);
            adapter.settleFill(pid(borrower), qty, paid, provider);
        } else {
            adapter.settleFill(pid(borrower), qty, paid, provider);
            assertLe(adapter.ltvOf(borrower), ltv + 1e9, "no less healthy after the fill");
        }
    }

    // ======================================================================================
    // D-28: repaid <= remaining debt, excess to the borrower, bad debt, floor through escrow
    // ======================================================================================

    function test_D28_UsdcAboveTheRemainingDebtRepaysAllAndRefundsTheExcessToTheBorrower() public {
        _open(borrower, P, _posLtv()); // debt 5850, 100 stock worth 7500
        _ready();
        uint256 debtBefore = _debt(borrower);
        uint256 paid = debtBefore + 1000e6;
        uint256 borrowerUsdc = IERC20Min(usdc).balanceOf(borrower);
        (uint256 repaid, uint256 excess, uint256 bad) = _fill(borrower, COLL, paid);
        assertApproxEqAbs(repaid, debtBefore, 2, "all debt repaid");
        assertEq(repaid + excess, paid, "every USDC unit is accounted for");
        assertGe(excess, 1000e6 - 2);
        assertEq(bad, 0);
        assertEq(IERC20Min(usdc).balanceOf(borrower), borrowerUsdc + excess, "excess paid in USDC");
        assertEq(_borrowShares(borrower), 0, "no dust shares left");
        assertEq(_collateralOf(borrower), 0);
        assertEq(stock.balanceOf(provider), COLL);
        assertEq(IERC20Min(usdc).balanceOf(address(adapter)), 0);
    }

    function test_D28_UnderwaterPositionIsFilledAndTheShortfallIsReportedAsBadDebt_D53() public {
        // debt 6000 against 100 stock worth 5000: Morpho's liquidation of all the collateral
        // costs 5000 / LIF (about 4700), so the fill pays at or above that and stays within the
        // cap. The debt exceeds everything the collateral can pay, so the rest is bad debt.
        _open(borrower, 50, 1.2e18);
        _ready();
        uint256 debtBefore = _debt(borrower);
        uint256 paid = _paid(COLL, 500); // 4750, 5% below the oracle, above the incentive price
        vm.recordLogs();
        (uint256 repaid, uint256 excess, uint256 bad) = _fill(borrower, COLL, paid);
        Vm.Log[] memory logs = vm.getRecordedLogs();
        // Morpho's liquidation of the whole position clears its collateral and realises the
        // rest of the debt as bad debt, so USDC beyond the liquidation cost has nothing left to
        // repay and comes back as excess. Every unit is accounted for.
        assertGe(repaid, 4700e6, "at least Morpho's liquidation cost is repaid");
        assertLe(repaid, paid);
        assertEq(repaid + excess, paid, "every USDC unit is accounted for");
        assertGt(bad, 0, "debt exceeds all the collateral");
        assertApproxEqAbs(
            bad, debtBefore - repaid, 2, "bad debt is the debt left after the collateral is gone"
        );
        assertEq(_collateralOf(borrower), 0);
        (,,,, uint256 fb) = _fillSettled(logs);
        assertEq(fb, bad, "FillSettled carries the bad debt");
        assertEq(_closedFill(logs).ltvAfter, adapter.ltvOf(borrower), "reported, not refused");
    }

    function test_D28_FillBelowMorphosLiquidationPriceIsRefusedAboveTheLltv() public {
        _open(borrower, 50, 1.2e18);
        _ready();
        uint256 paid = _paid(COLL, 1000); // 4500, within the cap but under 5000 / LIF
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectPartialRevert(MorphoClosedMarketAdapter.FillBelowLiquidationPrice.selector);
        adapter.settleFill(pid(borrower), COLL, paid, provider);
        assertEq(_collateralOf(borrower), COLL);
    }

    function test_D28_UnderwaterFillMayRaiseTheLtv_ItCapsLossInstead() public {
        _open(borrower, 50, 1.2e18);
        _ready();
        uint256 before_ = adapter.ltvOf(borrower);
        (uint256 repaid,,) = _fill(borrower, 40e18, _paid(40e18, 500));
        assertGt(repaid, 0, "not refused as WouldWorsenHealth");
        assertGe(before_, 1e18);
    }

    function test_D28_FillBeyondThePositionsCollateralIsRefused_InsufficientCollateral() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = COLL + 1;
        uint256 paid = _paid(qty, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(IFacilityVenue.InsufficientCollateral.selector, COLL, qty)
        );
        adapter.settleFill(pid(borrower), qty, paid, provider);
    }

    function test_D28_AFillIsAtomic_AMorphoRevertLeavesNothingMoved() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 paid = _paid(10e18, 500);
        _fund(paid);
        // withdrawCollateral fails if the adapter loses its authorisation mid-way: model it by
        // revoking in the same state, the call reverts as a whole
        _authorize(borrower, false);
        vm.prank(address(escrow));
        vm.expectRevert();
        adapter.settleFill(pid(borrower), 10e18, paid, provider);
        assertEq(_collateralOf(borrower), COLL);
        assertEq(IERC20Min(usdc).balanceOf(address(adapter)), paid, "USDC stays put on revert");
    }

    function testFuzz_D28_UsdcRepaidNeverExceedsTheRemainingDebt(uint256 qSeed, uint256 pSeed)
        public
    {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = bound(qSeed, 1, 100) * 1e18;
        uint256 value = qty * oracle.price() / 1e36;
        uint256 minPaid = value * (10_000 - cap) / 10_000;
        uint256 paid = bound(pSeed, minPaid, value * 2);
        uint256 debtBefore = _debt(borrower);
        uint256 borrowerUsdc = IERC20Min(usdc).balanceOf(borrower);
        (uint256 repaid, uint256 excess, uint256 bad) = _fill(borrower, qty, paid);
        assertLe(repaid, debtBefore + 2, "repaid <= remaining debt");
        assertEq(repaid + excess, paid, "paid is repaid or refunded");
        assertEq(IERC20Min(usdc).balanceOf(borrower), borrowerUsdc + excess);
        assertEq(IERC20Min(usdc).balanceOf(address(adapter)), 0);
        assertEq(stock.balanceOf(provider), qty);
        if (paid > debtBefore) assertEq(_borrowShares(borrower), 0, "fully repaid");
        if (qty < COLL) assertEq(bad, 0, "collateral remains, so no bad debt");
    }

    // ---- through FacilityEscrow: dedupe (D-23) and floor (D-28) ----

    function _viaEscrow(bytes32 fillId, uint256 qty, uint256 paid, uint16 maxDiscountBps)
        internal
    {
        deal(usdc, provider, paid);
        vm.startPrank(provider);
        IERC20Min(usdc).approve(address(escrow), paid);
        escrow.deposit(paid);
        vm.stopPrank();
        bytes32 lockRef = keccak256(abi.encode("lock", fillId));
        vm.startPrank(operator);
        escrow.lock(lockRef, provider, paid);
        escrow.settleFill(
            IFacilityEscrow.Fill({
                fillId: fillId,
                lockRef: lockRef,
                venue: address(adapter),
                positionId: pid(borrower),
                provider: provider,
                collateralQty: qty,
                usdcAmount: paid,
                maxDiscountBps: maxDiscountBps
            })
        );
        vm.stopPrank();
    }

    function test_FR_MOR_02_FillThroughTheEscrowSettlesOnMorpho() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = 10e18;
        uint256 paid = _paid(qty, 500);
        uint256 debtBefore = _debt(borrower);
        _viaEscrow(keccak256("fill-1"), qty, paid, 500);
        assertTrue(escrow.isFillSettled(keccak256("fill-1")));
        assertEq(stock.balanceOf(provider), qty);
        assertApproxEqAbs(_debt(borrower), debtBefore - paid, 2);
        assertEq(
            IERC20Min(usdc).balanceOf(address(escrow)), 0, "provider USDC left the escrow (I7)"
        );
    }

    function test_D23_AFillIdSettlesOnlyOnce() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = 10e18;
        uint256 paid = _paid(qty, 500);
        bytes32 id = keccak256("fill-dup");
        _viaEscrow(id, qty, paid, 500);
        uint256 debtAfterFirst = _debt(borrower);
        deal(usdc, provider, paid);
        vm.startPrank(provider);
        IERC20Min(usdc).approve(address(escrow), paid);
        escrow.deposit(paid);
        vm.stopPrank();
        bytes32 lockRef = keccak256("second-lock");
        vm.startPrank(operator);
        escrow.lock(lockRef, provider, paid);
        vm.expectRevert(abi.encodeWithSelector(IFacilityEscrow.FillAlreadySettled.selector, id));
        escrow.settleFill(
            IFacilityEscrow.Fill(
                id, lockRef, address(adapter), pid(borrower), provider, qty, paid, 500
            )
        );
        vm.stopPrank();
        assertEq(_debt(borrower), debtAfterFirst, "the replay moved nothing");
        assertEq(stock.balanceOf(provider), qty);
    }

    function test_D23_AFailedFillDoesNotConsumeItsFillId() public {
        _open(borrower, P, _posLtv());
        _phase(IPhaseOracle.Phase.Closed); // borrower has not authorised yet
        uint256 qty = 10e18;
        uint256 paid = _paid(qty, 500);
        bytes32 id = keccak256("fill-retry");
        vm.expectRevert();
        this.viaEscrowExternal(id, qty, paid, 500);
        assertFalse(escrow.isFillSettled(id), "reverted fill leaves the ID unused");
        _authorize(borrower, true);
        _viaEscrow(id, qty, paid, 500);
        assertTrue(escrow.isFillSettled(id));
    }

    /// @dev External wrapper so `vm.expectRevert` can sit in front of the whole sequence.
    function viaEscrowExternal(bytes32 id, uint256 qty, uint256 paid, uint16 maxDiscountBps)
        external
    {
        _viaEscrow(id, qty, paid, maxDiscountBps);
    }

    function test_D28_FloorUsesTheMorphoOracle_BelowFloorIsRefusedByTheEscrow() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = 10e18;
        uint256 paid = _paid(qty, 1000); // 10% discount against a request that allows 5%
        vm.expectPartialRevert(IFacilityEscrow.BelowFloor.selector);
        this.viaEscrowExternal(keccak256("below-floor"), qty, paid, 500);
        assertEq(_collateralOf(borrower), COLL);
    }

    function test_D28_FloorIsAcceptedAtExactlyTheRequestsMaximumDiscount() public {
        _open(borrower, P, _posLtv());
        _ready();
        uint256 qty = 10e18;
        _viaEscrow(keccak256("at-floor"), qty, _paid(qty, 500), 500);
        assertTrue(escrow.isFillSettled(keccak256("at-floor")));
    }

    // ======================================================================================
    // FR-MOR-04: limits
    // ======================================================================================

    function test_FR_MOR_04_AboveTheLltvMorphosStandardLiquidationStaysOpenToAnyone() public {
        _open(borrower, P, lltv + 0.05e18); // above the LLTV
        _ready(); // authorised, phase Closed: the adapter must not get in the way
        deal(usdc, liquidator, 100_000e6);
        vm.startPrank(liquidator);
        IERC20Min(usdc).approve(address(morpho), type(uint256).max);
        (uint256 seizedAssets,) = morpho.liquidate(_params(), borrower, 10e18, 0, "");
        vm.stopPrank();
        assertEq(seizedAssets, 10e18);
        assertEq(stock.balanceOf(liquidator), 10e18, "an unrelated liquidator seized collateral");
        assertEq(_collateralOf(borrower), COLL - 10e18);
    }

    function test_FR_MOR_04_BelowTheLltvMorphoRefusesLiquidationWhetherOrNotTheAdapterIsAuthorised()
        public
    {
        _open(borrower, P, _posLtv());
        _ready();
        deal(usdc, liquidator, 100_000e6);
        vm.startPrank(liquidator);
        IERC20Min(usdc).approve(address(morpho), type(uint256).max);
        vm.expectRevert();
        morpho.liquidate(_params(), borrower, 1e18, 0, "");
        vm.stopPrank();
    }

    function test_FR_MOR_04_TheAdapterCannotBlockBorrowerWithdrawals() public {
        _open(borrower, P, 0.5e18); // healthy, well below the trigger
        _ready();
        // LTV rises to just above the trigger, adapter authorised and market Closed
        vm.startPrank(borrower);
        morpho.withdrawCollateral(_params(), 1e18, borrower, borrower);
        vm.stopPrank();
        assertEq(_collateralOf(borrower), COLL - 1e18);
        assertEq(stock.balanceOf(borrower), 1e18, "the withdrawal reached the borrower");
    }

    function test_FR_MOR_04_TheAdapterCannotBlockWithdrawalsOfAPositionAtOrAboveTheTrigger()
        public
    {
        _open(borrower, P, trigger + 0.01e18);
        _ready();
        // a small withdrawal that keeps the position under the LLTV is still possible: the
        // adapter has no queue mark, so the queue is soft (FR-MOR-04)
        vm.prank(borrower);
        morpho.withdrawCollateral(_params(), 1e18, borrower, borrower);
        assertEq(stock.balanceOf(borrower), 1e18);
    }

    function test_FR_MOR_04_TheAdapterCannotBlockBorrowingOrSupplierWithdrawals() public {
        _open(borrower, P, 0.5e18);
        _ready();
        vm.prank(borrower);
        morpho.borrow(_params(), 100e6, 0, borrower, borrower);
        uint256 before_ = IERC20Min(usdc).balanceOf(lender);
        vm.prank(lender);
        morpho.withdraw(_params(), 1000e6, 0, lender, lender);
        assertEq(IERC20Min(usdc).balanceOf(lender), before_ + 1000e6);
    }

    function test_FR_MOR_04_TheAdapterExposesNoQueueMarkOrBlockingFunction() public {
        // The adapter has no way to mark a position queued or to pause Morpho: calling the selectors
        // a queue-marking venue would have must fail on the adapter.
        bytes4[3] memory sels = [
            bytes4(keccak256("markQueued(bytes32,uint64)")),
            bytes4(keccak256("clearQueued(bytes32)")),
            bytes4(keccak256("isQueued(bytes32)"))
        ];
        for (uint256 i = 0; i < sels.length; i++) {
            (bool ok,) =
                address(adapter).call(abi.encodeWithSelector(sels[i], bytes32(0), uint64(1)));
            assertFalse(ok, "no queue function on the adapter");
        }
    }

    function test_FR_MOR_04_APositionLiquidatedElsewhereCannotBeFilledAfterwards() public {
        _open(borrower, 50, 1.2e18); // underwater: Morpho's liquidator takes everything
        _ready();
        deal(usdc, liquidator, 100_000e6);
        vm.startPrank(liquidator);
        IERC20Min(usdc).approve(address(morpho), type(uint256).max);
        morpho.liquidate(_params(), borrower, COLL, 0, "");
        vm.stopPrank();
        assertEq(_collateralOf(borrower), 0, "Morpho liquidated the position first");
        assertEq(stock.balanceOf(liquidator), COLL);

        uint256 paid = _paid(1e18, 500);
        _fund(paid);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(IFacilityVenue.InsufficientCollateral.selector, 0, 1e18)
        );
        adapter.settleFill(pid(borrower), 1e18, paid, provider);
    }

    function test_FR_MOR_04_APartlyLiquidatedPositionCanStillBeFilledForItsRest() public {
        _open(borrower, P, lltv + 0.05e18);
        _ready();
        deal(usdc, liquidator, 100_000e6);
        vm.startPrank(liquidator);
        IERC20Min(usdc).approve(address(morpho), type(uint256).max);
        morpho.liquidate(_params(), borrower, 30e18, 0, "");
        vm.stopPrank();
        uint256 left = _collateralOf(borrower);
        assertEq(left, 70e18);
        uint256 ltv = adapter.ltvOf(borrower);
        if (ltv >= trigger) {
            (uint256 repaid,,) = _fill(borrower, 10e18, _paid(10e18, 100));
            assertGt(repaid, 0);
            assertEq(_collateralOf(borrower), left - 10e18);
        }
    }
}
