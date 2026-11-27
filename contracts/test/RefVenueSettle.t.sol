// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Fixture} from "./Fixture.sol";
import {IRefVenue} from "../src/interfaces/IRefVenue.sol";
import {IFacilityVenue} from "../src/interfaces/IFacilityVenue.sol";
import {IPhaseOracle} from "../src/interfaces/IPhaseOracle.sol";
import {MockStockToken} from "../src/mocks/MockStockToken.sol";

/// @dev FR-VEN-04 on the venue side: RefVenue.settleFill called directly as the escrow (the
///      escrow has already transferred the USDC to the venue, so tests mint it to the venue).
contract RefVenueSettleTest is Fixture {
    event FillSettled(
        bytes32 indexed positionId,
        address indexed receiver,
        uint256 collateralQty,
        uint256 usdcPaid,
        uint256 debtRepaid,
        uint256 excessToBorrower,
        uint256 badDebt
    );
    event BadDebtRecognized(bytes32 indexed positionId, uint256 badDebt);

    function setUp() public override {
        super.setUp();
        _standardBorrow(); // debt 800 USDC, collateral 10 stock
    }

    function _venueFill(uint256 qty, uint256 usdcPaid)
        internal
        returns (uint256 d, uint256 e, uint256 b)
    {
        usdc.mint(address(venue), usdcPaid); // what FacilityEscrow transfers first
        return _venueFillNoMint(qty, usdcPaid);
    }

    /// @dev For tests that arm vm.expectEmit: mint first, then call this.
    function _venueFillNoMint(uint256 qty, uint256 usdcPaid)
        internal
        returns (uint256 d, uint256 e, uint256 b)
    {
        vm.prank(address(escrow));
        (d, e, b) = venue.settleFill(pid(borrower), qty, usdcPaid, provider);
    }

    function test_FR_VEN_04_OnlyFacilityEscrowMayCall() public {
        vm.expectRevert(IFacilityVenue.NotFacilityEscrow.selector);
        venue.settleFill(pid(borrower), 1e18, 100e6, provider);
        vm.prank(operator); // even the operator may not call the venue directly
        vm.expectRevert(IFacilityVenue.NotFacilityEscrow.selector);
        venue.settleFill(pid(borrower), 1e18, 100e6, provider);
        vm.prank(borrower);
        vm.expectRevert(IFacilityVenue.NotFacilityEscrow.selector);
        venue.settleFill(pid(borrower), 1e18, 100e6, borrower);
    }

    function test_FR_VEN_04_PartialFillRepaysDebtAndPaysCollateralToProvider() public {
        uint256 debtBefore = _debt(borrower);
        assertEq(debtBefore, 800e6);
        usdc.mint(address(venue), 400e6); // before expectEmit so the mint does not consume it
        vm.expectEmit(true, true, false, true, address(venue));
        emit FillSettled(pid(borrower), provider, 5e18, 400e6, 400e6, 0, 0);
        (uint256 d, uint256 e, uint256 b) = _venueFillNoMint(5e18, 400e6);
        assertEq(d, 400e6);
        assertEq(e, 0);
        assertEq(b, 0);
        assertEq(_debt(borrower), 400e6);
        assertEq(venue.position(borrower).collateral, 5e18);
        assertEq(stock.balanceOf(provider), 5e18);
        assertEq(stock.balanceOf(address(venue)), 5e18);
    }

    function test_FR_VEN_04_FillCoveringWholeDebtClearsShares() public {
        (uint256 d, uint256 e, uint256 b) = _venueFill(8e18, 800e6);
        assertEq(d, 800e6);
        assertEq(e, 0);
        assertEq(b, 0);
        assertEq(venue.position(borrower).borrowShares, 0);
        assertEq(venue.position(borrower).collateral, 2e18);
        (uint256 tA, uint256 tS) = venue.totalBorrow();
        assertEq(tA, 0);
        assertEq(tS, 0);
    }

    function test_FR_VEN_04_UsdcPaidNeverExceedsRemainingDebtExcessReturnedToBorrower_D28()
        public
    {
        uint256 borrowerUsdc = usdc.balanceOf(borrower);
        usdc.mint(address(venue), 900e6); // before expectEmit so the mint does not consume it
        vm.expectEmit(true, true, false, true, address(venue));
        emit FillSettled(pid(borrower), provider, 8e18, 900e6, 800e6, 100e6, 0);
        (uint256 d, uint256 e, uint256 b) = _venueFillNoMint(8e18, 900e6);
        assertEq(d, 800e6); // capped at the remaining debt
        assertEq(e, 100e6); // safety net: excess paid back in USDC
        assertEq(b, 0);
        assertEq(usdc.balanceOf(borrower) - borrowerUsdc, 100e6);
        assertEq(venue.position(borrower).borrowShares, 0);
    }

    function test_FR_VEN_04_ShortfallIsBadDebtSocialisedToSuppliers_D28_D53() public {
        (uint256 sAssetsBefore,) = venue.totalSupply();
        usdc.mint(address(venue), 400e6); // before expectEmit so the mint does not consume it
        vm.expectEmit(true, false, false, true, address(venue));
        emit BadDebtRecognized(pid(borrower), 400e6);
        vm.expectEmit(true, true, false, true, address(venue));
        emit FillSettled(pid(borrower), provider, 10e18, 400e6, 400e6, 0, 400e6);
        (uint256 d, uint256 e, uint256 b) = _venueFillNoMint(10e18, 400e6); // all collateral, half debt
        assertEq(d, 400e6);
        assertEq(e, 0);
        assertEq(b, 400e6);
        // position wiped
        assertEq(venue.position(borrower).borrowShares, 0);
        assertEq(venue.position(borrower).collateral, 0);
        // suppliers bear the loss; borrow side is cleared
        (uint256 sAssetsAfter,) = venue.totalSupply();
        assertEq(sAssetsAfter, sAssetsBefore - 400e6);
        (uint256 bA, uint256 bS) = venue.totalBorrow();
        assertEq(bA, 0);
        assertEq(bS, 0);
        // the lender can withdraw only what is left
        vm.prank(lender);
        venue.withdraw(9600e6 - 1, lender);
        vm.prank(lender);
        vm.expectRevert();
        venue.withdraw(10_000e6, lender);
    }

    function test_FR_VEN_04_NoBadDebtWhileCollateralRemains() public {
        (,, uint256 b) = _venueFill(9e18, 100e6); // debt 800, pays 100, 1 stock left
        assertEq(b, 0);
        assertEq(_debt(borrower), 700e6);
    }

    function test_FR_VEN_04_CollateralBeyondPositionReverts() public {
        usdc.mint(address(venue), 100e6);
        vm.prank(address(escrow));
        vm.expectRevert(
            abi.encodeWithSelector(IFacilityVenue.InsufficientCollateral.selector, 10e18, 10e18 + 1)
        );
        venue.settleFill(pid(borrower), 10e18 + 1, 100e6, provider);
    }

    function test_FR_VEN_04_RevertsWhenUsdcWasNotDelivered_I7() public {
        // No USDC transferred in: the atomic pull did not happen, so nothing may settle.
        vm.prank(address(escrow));
        vm.expectRevert();
        venue.settleFill(pid(borrower), 1e18, 100e6, provider);
    }

    function test_FR_VEN_04_I7_ConservationOfCollateralAndUsdc() public {
        uint256 venueStockBefore = stock.balanceOf(address(venue));
        uint256 providerStockBefore = stock.balanceOf(provider);
        uint256 venueUsdcBefore = usdc.balanceOf(address(venue));
        (uint256 d, uint256 e,) = _venueFill(3e18, 250e6);
        // collateral leaving the venue equals collateral credited to the provider
        assertEq(venueStockBefore - stock.balanceOf(address(venue)), 3e18);
        assertEq(stock.balanceOf(provider) - providerStockBefore, 3e18);
        // USDC credited to the venue (250 delivered) is fully accounted for as debt repaid
        // plus excess refunded
        assertEq(d + e, 250e6);
        assertEq(usdc.balanceOf(address(venue)) - venueUsdcBefore, d); // 250 minted in, e out
    }

    function test_FR_VEN_04_SettlesWhileMarketClosedAndWhileQueued() public {
        vm.prank(operator);
        phases.setPhase(address(stock), IPhaseOracle.Phase.Closed, uint64(T0 + 1000));
        vm.prank(operator);
        venue.markQueued(pid(borrower), uint64(T0 + 1000));
        _makeUnhealthy();
        (uint256 d,,) = _venueFill(5e18, 200e6);
        assertEq(d, 200e6);
    }

    function test_FR_VEN_08_RestrictedTokenProviderNotOnAllowlistCannotReceiveCollateral() public {
        stock.setAllowlistMode(true);
        stock.setAllowed(address(venue), true);
        usdc.mint(address(venue), 100e6);
        vm.prank(address(escrow));
        vm.expectRevert(abi.encodeWithSelector(MockStockToken.NotAllowlisted.selector, provider));
        venue.settleFill(pid(borrower), 1e18, 100e6, provider);
        // nothing moved
        assertEq(venue.position(borrower).collateral, 10e18);
        // once the provider is eligible the same call succeeds
        stock.setAllowed(provider, true);
        vm.prank(address(escrow));
        venue.settleFill(pid(borrower), 1e18, 100e6, provider);
        assertEq(stock.balanceOf(provider), 1e18);
    }

    function testFuzz_FR_VEN_04_FillAccountingIsConsistent(uint64 qtyRaw, uint64 usdcRaw) public {
        uint256 qty = bound(qtyRaw, 1, 10e18);
        uint256 usdcPaid = bound(usdcRaw, 1, 2000e6);
        uint256 debtBefore = _debt(borrower);
        (uint256 sAssetsBefore,) = venue.totalSupply();
        uint256 collBefore = venue.position(borrower).collateral;
        (uint256 d, uint256 e, uint256 b) = _venueFill(qty, usdcPaid);

        assertLe(d, debtBefore); // never repays more than the remaining debt
        assertEq(d + e, usdcPaid); // every USDC unit is debt repaid or refunded
        assertEq(d, usdcPaid < debtBefore ? usdcPaid : debtBefore);
        if (qty == collBefore && d < debtBefore) {
            assertEq(b, debtBefore - d);
        } else {
            assertEq(b, 0);
        }
        assertEq(venue.position(borrower).collateral, collBefore - qty);
        (uint256 sAssetsAfter,) = venue.totalSupply();
        assertEq(sAssetsAfter, sAssetsBefore - b);
        // solvency: pool cash plus outstanding debt covers every supplier claim
        (uint256 bA,) = venue.totalBorrow();
        assertGe(usdc.balanceOf(address(venue)) + bA, sAssetsAfter);
    }
}
