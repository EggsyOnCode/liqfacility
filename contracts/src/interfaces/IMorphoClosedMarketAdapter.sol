// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IFacilityVenue} from "./IFacilityVenue.sol";

/// @title IMorphoClosedMarketAdapter
/// @notice An external contract that Morpho Blue borrowers authorise (via Morpho's own
///         `setAuthorization`) so the facility can fill liquidations from commitments while the
///         reference market is closed (FR-MOR-01 to FR-MOR-06). It uses the same authorisation
///         mechanism as Morpho's pre-liquidation contracts. The adapter is bound to one Morpho
///         Blue market, fixed at deployment.
/// @dev FILL PATH. `FacilityEscrow.settleFill` registers the adapter as a venue, dedupes the fill
///      ID and runs the floor check, transfers the provider's USDC to the adapter, and calls
///      {IFacilityVenue-settleFill}. The adapter repays the borrower's debt on Morpho with that
///      USDC and withdraws collateral to the provider (D-22, D-23). `positionId` is the borrower
///      address left-padded to 32 bytes, `bytes32(uint256(uint160(borrower)))`.
///
///      LIMITS (FR-MOR-04; they are also stated in the README and covered by tests):
///      - Opt-in: the adapter acts only for borrowers who authorised it on Morpho.
///      - Above the market's LLTV, Morpho's standard liquidation stays open to anyone; the
///        adapter does not and cannot block it.
///      - The adapter cannot block withdrawals or borrows (Morpho has no queue mark), so the
///        queue is soft. A position liquidated or repaid elsewhere is detected by the evm
///        watcher, which issues `Cancel(LiquidatedElsewhere)` after N confirmations (D-26).
///
///      GUARDS. The adapter acts only while the asset's effective phase is `Closed` or
///      `Reopening`, only when the position's LTV is at or above `triggerLtv()` (below the LLTV),
///      with a discount no larger than `maxDiscountBps()` (at most 10 000 minus the LLTV in basis
///      points, D-27), and it must leave the position no less healthy than before (FR-MOR-03).
///      An underwater position (LTV at or above 1) may still be filled to cap loss; the shortfall
///      is bad debt socialised to suppliers (D-28).
///
///      SINGLE-OPERATOR TRUST ASSUMPTION (MVP). Only the configured `FacilityEscrow` can call
///      {IFacilityVenue-settleFill}, and that escrow is instructed by one operator key. A
///      borrower's authorisation lets whoever controls that key repay and seize at or above the
///      floor within the guards above; borrowers revoke the authorisation on Morpho at any time.
interface IMorphoClosedMarketAdapter is IFacilityVenue {
    /// @notice The Morpho Blue market parameters the adapter is bound to.
    /// @param loanToken The loan token (USDC).
    /// @param collateralToken The tokenized-stock collateral token.
    /// @param oracle The market oracle.
    /// @param irm The interest rate model.
    /// @param lltv The liquidation loan-to-value, scaled by 1e18.
    struct MarketParams {
        address loanToken;
        address collateralToken;
        address oracle;
        address irm;
        uint256 lltv;
    }

    /// @notice Emitted for every fill the adapter settles on Morpho.
    /// @param borrower The borrower whose position was filled.
    /// @param receiver The provider who received the collateral.
    /// @param collateralQty Collateral raw units withdrawn.
    /// @param usdcPaid USDC raw units received from `FacilityEscrow`.
    /// @param debtRepaid USDC raw units repaid on Morpho.
    /// @param ltvBefore The position's LTV before the fill, scaled by 1e18.
    /// @param ltvAfter The position's LTV after the fill, scaled by 1e18.
    event ClosedMarketFill(
        address indexed borrower,
        address indexed receiver,
        uint256 collateralQty,
        uint256 usdcPaid,
        uint256 debtRepaid,
        uint256 ltvBefore,
        uint256 ltvAfter
    );

    /// @notice Thrown when the borrower has not authorised the adapter on Morpho.
    /// @param borrower The borrower.
    error BorrowerNotAuthorized(address borrower);

    /// @notice Thrown when the asset's effective phase is `Open` (the adapter acts only while
    ///         `Closed` or `Reopening`).
    error MarketOpen();

    /// @notice Thrown when the position's LTV is below the trigger threshold.
    /// @param ltv The position's LTV, scaled by 1e18.
    /// @param triggerLtv The trigger threshold, scaled by 1e18.
    error BelowTrigger(uint256 ltv, uint256 triggerLtv);

    /// @notice Thrown when a fill's discount exceeds the per-market cap (D-27).
    /// @param discountBps The fill's implied discount in basis points.
    /// @param capBps The cap in basis points.
    error DiscountAboveCap(uint256 discountBps, uint256 capBps);

    /// @notice Thrown when a fill would leave the position less healthy than before (FR-MOR-03).
    /// @param ltvBefore LTV before, scaled by 1e18.
    /// @param ltvAfter LTV after, scaled by 1e18.
    error WouldWorsenHealth(uint256 ltvBefore, uint256 ltvAfter);

    /// @notice The Morpho Blue singleton the adapter acts on.
    /// @return The Morpho Blue address.
    function morpho() external view returns (address);

    /// @notice The `IPhaseOracle` the adapter consults.
    /// @return The phase oracle address.
    function phaseOracle() external view returns (address);

    /// @notice The Morpho market parameters the adapter is bound to.
    /// @return The market parameters.
    function marketParams() external view returns (MarketParams memory);

    /// @notice The Morpho market ID, `keccak256(abi.encode(marketParams))`.
    /// @return The market ID.
    function marketId() external view returns (bytes32);

    /// @notice The LTV at or above which the adapter may act, scaled by 1e18; below the LLTV.
    /// @return The trigger LTV.
    function triggerLtv() external view returns (uint256);

    /// @notice The maximum discount the adapter accepts, in basis points: at most
    ///         `10 000 - lltv x 10 000 / 1e18` (D-27, FR-LIQ-14).
    /// @return The discount cap in basis points.
    function maxDiscountBps() external view returns (uint16);

    /// @notice Whether a borrower has authorised the adapter on Morpho.
    /// @param borrower The borrower.
    /// @return True if Morpho's `isAuthorized(borrower, adapter)` holds.
    function isBorrowerAuthorized(address borrower) external view returns (bool);

    /// @notice A borrower's current LTV at the market oracle price, scaled by 1e18.
    /// @dev A value at or above 1e18 means the position is underwater.
    /// @param borrower The borrower.
    /// @return The LTV, scaled by 1e18.
    function ltvOf(address borrower) external view returns (uint256);
}
