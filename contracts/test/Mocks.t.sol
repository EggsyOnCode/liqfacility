// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {Test} from "forge-std/Test.sol";
import {MockUSDC} from "../src/mocks/MockUSDC.sol";
import {MockStockToken} from "../src/mocks/MockStockToken.sol";
import {ReplayPriceOracle} from "../src/oracles/ReplayPriceOracle.sol";

contract MocksTest is Test {
    event AllowlistModeSet(bool enabled);
    event AllowlistSet(address indexed account, bool allowed);
    event PriceSet(uint256 price);

    MockUSDC internal usdc;
    MockStockToken internal stock;
    address internal a = makeAddr("a");
    address internal b = makeAddr("b");
    address internal c = makeAddr("c");

    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);

    function setUp() public {
        usdc = new MockUSDC();
        stock = new MockStockToken("Mock Stock", "mSTK");
    }

    function test_FR_VEN_01_UsdcHas6Decimals() public view {
        assertEq(usdc.decimals(), 6);
    }

    function test_FR_VEN_08_StockHas18DecimalsAndMetadata() public view {
        assertEq(stock.decimals(), 18);
        assertEq(stock.name(), "Mock Stock");
        assertEq(stock.symbol(), "mSTK");
        assertEq(stock.owner(), address(this));
    }

    function test_FR_VEN_08_Erc20TransferApproveTransferFrom() public {
        stock.mint(a, 100e18);
        assertEq(stock.totalSupply(), 100e18);
        vm.expectEmit(true, true, false, true, address(stock));
        emit Transfer(a, b, 30e18);
        vm.prank(a);
        assertTrue(stock.transfer(b, 30e18));
        assertEq(stock.balanceOf(a), 70e18);
        assertEq(stock.balanceOf(b), 30e18);

        vm.expectEmit(true, true, false, true, address(stock));
        emit Approval(a, c, 20e18);
        vm.prank(a);
        assertTrue(stock.approve(c, 20e18));
        assertEq(stock.allowance(a, c), 20e18);

        vm.prank(c);
        assertTrue(stock.transferFrom(a, b, 15e18));
        assertEq(stock.allowance(a, c), 5e18);
        assertEq(stock.balanceOf(b), 45e18);
    }

    function test_FR_VEN_08_TransferBeyondBalanceReverts() public {
        stock.mint(a, 1e18);
        vm.prank(a);
        vm.expectRevert();
        stock.transfer(b, 1e18 + 1);
    }

    function test_FR_VEN_08_TransferFromBeyondAllowanceReverts() public {
        stock.mint(a, 10e18);
        vm.prank(a);
        stock.approve(c, 1e18);
        vm.prank(c);
        vm.expectRevert();
        stock.transferFrom(a, b, 1e18 + 1);
    }

    function test_FR_VEN_01_UsdcErc20Basics() public {
        usdc.mint(a, 50e6);
        vm.prank(a);
        usdc.transfer(b, 20e6);
        assertEq(usdc.balanceOf(b), 20e6);
        assertEq(usdc.totalSupply(), 50e6);
    }

    function test_D30_AllowlistModeDefaultsOff() public {
        assertFalse(stock.allowlistMode());
        stock.mint(a, 1e18);
        vm.prank(a);
        stock.transfer(b, 1e18); // b is not allowlisted, mode off: fine
        assertEq(stock.balanceOf(b), 1e18);
    }

    function test_FR_VEN_08_ProviderNotOnAllowlistCannotReceive() public {
        stock.mint(a, 10e18);
        vm.expectEmit(false, false, false, true, address(stock));
        emit AllowlistModeSet(true);
        stock.setAllowlistMode(true);
        assertTrue(stock.allowlistMode());

        vm.prank(a);
        vm.expectRevert(abi.encodeWithSelector(MockStockToken.NotAllowlisted.selector, b));
        stock.transfer(b, 1e18);
    }

    function test_FR_VEN_08_AllowlistedRecipientCanReceive() public {
        stock.mint(a, 10e18);
        stock.setAllowlistMode(true);
        vm.expectEmit(true, false, false, true, address(stock));
        emit AllowlistSet(b, true);
        stock.setAllowed(b, true);
        assertTrue(stock.isAllowed(b));
        vm.prank(a);
        stock.transfer(b, 1e18);
        assertEq(stock.balanceOf(b), 1e18);
    }

    function test_FR_VEN_08_AllowlistAppliesToTransferFrom() public {
        stock.mint(a, 10e18);
        stock.setAllowlistMode(true);
        vm.prank(a);
        stock.approve(c, 10e18);
        vm.prank(c);
        vm.expectRevert(abi.encodeWithSelector(MockStockToken.NotAllowlisted.selector, b));
        stock.transferFrom(a, b, 1e18);
    }

    function test_FR_VEN_08_TurningModeOffReopensTransfers() public {
        stock.mint(a, 10e18);
        stock.setAllowlistMode(true);
        stock.setAllowlistMode(false);
        vm.prank(a);
        stock.transfer(b, 1e18);
        assertEq(stock.balanceOf(b), 1e18);
    }

    function test_FR_VEN_08_OnlyOwnerConfiguresAllowlist() public {
        vm.prank(a);
        vm.expectRevert(MockStockToken.NotOwner.selector);
        stock.setAllowlistMode(true);
        vm.prank(a);
        vm.expectRevert(MockStockToken.NotOwner.selector);
        stock.setAllowed(a, true);
    }

    // ---- ReplayPriceOracle ----

    function test_FR_VEN_01_ReplayOracleOwnerSetsPrice() public {
        ReplayPriceOracle o = new ReplayPriceOracle(address(this));
        assertEq(o.owner(), address(this));
        vm.expectEmit(false, false, false, true, address(o));
        emit PriceSet(1e26);
        o.setPrice(1e26);
        assertEq(o.price(), 1e26);
        o.setPrice(5e25);
        assertEq(o.price(), 5e25);
    }

    function test_FR_VEN_01_ReplayOracleNonOwnerReverts() public {
        ReplayPriceOracle o = new ReplayPriceOracle(address(this));
        vm.prank(a);
        vm.expectRevert(ReplayPriceOracle.NotOwner.selector);
        o.setPrice(1);
    }

    function test_FR_VEN_01_ReplayOracleMorphoConvention() public {
        // 100 USDC (1e8 raw) per whole 18-decimals stock: raw ratio 1e8/1e18 x 1e36 = 1e26.
        ReplayPriceOracle o = new ReplayPriceOracle(address(this));
        o.setPrice(100e6 * 1e36 / 1e18);
        assertEq(o.price(), 1e26);
        // value of 3 stock in raw USDC = 3e18 * price / 1e36
        assertEq(3e18 * o.price() / 1e36, 300e6);
    }

    function testFuzz_FR_VEN_01_ReplayOracleDeterministic(uint256 p) public {
        ReplayPriceOracle o = new ReplayPriceOracle(address(this));
        o.setPrice(p);
        assertEq(o.price(), p);
        assertEq(o.price(), p);
    }
}
