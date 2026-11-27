// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title IFacilityVenue
/// @notice The settlement surface that `FacilityEscrow` calls on any lending venue that accepts
///         closed-market fills: the reference venue (`IRefVenue`) and the Morpho adapter
///         (`IMorphoClosedMarketAdapter`).
/// @dev Both implementations authorise exactly one caller for {settleFill}: the `FacilityEscrow`
///      configured at deployment. `FacilityEscrow.settleFill` is the only entry point for fills:
///      it dedupes the fill ID and runs the floor check (I9) before calling the venue (D-22,
///      D-23, D-28). A venue therefore never sees a duplicate or below-floor fill.
///
///      Units. USDC amounts have 6 decimals and collateral amounts use the token's own decimals
///      (18 for the mock stock token). Oracle prices follow the Morpho Blue convention: the price
///      of 1 raw unit of collateral in raw units of the loan token, scaled by 1e36.
interface IFacilityVenue {
    /// @notice Emitted when a fill settles on the venue.
    /// @param positionId The venue position the fill settled against.
    /// @param receiver The address that received the collateral (the provider).
    /// @param collateralQty Collateral raw units transferred out of the position.
    /// @param usdcPaid USDC raw units received from `FacilityEscrow`.
    /// @param debtRepaid USDC raw units that reduced the position's debt.
    /// @param excessToBorrower USDC raw units paid to the borrower when `usdcPaid` exceeded the
    ///        remaining debt (safety net, D-28).
    /// @param badDebt Debt raw units left unpaid after the position's collateral was exhausted;
    ///        socialised to suppliers (D-28).
    event FillSettled(
        bytes32 indexed positionId,
        address indexed receiver,
        uint256 collateralQty,
        uint256 usdcPaid,
        uint256 debtRepaid,
        uint256 excessToBorrower,
        uint256 badDebt
    );

    /// @notice Thrown when a caller other than the configured `FacilityEscrow` calls {settleFill}.
    error NotFacilityEscrow();

    /// @notice Thrown when `collateralQty` exceeds the position's collateral.
    /// @param available Collateral raw units in the position.
    /// @param requested Collateral raw units requested.
    error InsufficientCollateral(uint256 available, uint256 requested);

    /// @notice The `FacilityEscrow` that is allowed to call {settleFill}.
    /// @return The escrow address.
    function facilityEscrow() external view returns (address);

    /// @notice The venue's oracle price of collateral in loan-token units, scaled by 1e36.
    /// @dev `FacilityEscrow` reads it for the floor check: implied price must be at least
    ///      `oraclePrice() x (10 000 - maxDiscountBps) / 10 000` (I9, D-28).
    /// @return The oracle price, scaled by 1e36.
    function oraclePrice() external view returns (uint256);

    /// @notice Settle one fill: take `usdcPaid`, repay the position's debt, transfer collateral.
    /// @dev Callable only by {facilityEscrow}. `FacilityEscrow` has already transferred `usdcPaid`
    ///      USDC to this venue in the same transaction. The call is atomic: USDC in, debt repaid,
    ///      collateral out, or the whole transaction reverts (I7, FR-VEN-04).
    ///
    ///      The caller sizes fills so that `usdcPaid` is at most the remaining debt. If it is
    ///      larger anyway, the debt is repaid in full and the excess is paid to the borrower in
    ///      USDC (safety net, D-28). If the position's collateral is exhausted with debt
    ///      remaining, the remainder is bad debt socialised to suppliers (Morpho style, D-28).
    /// @param positionId The venue's opaque position identifier.
    /// @param collateralQty Collateral raw units to transfer out of the position.
    /// @param usdcPaid USDC raw units paid for the collateral.
    /// @param collateralReceiver The address that receives the collateral (the provider).
    /// @return debtRepaid USDC raw units that reduced the debt.
    /// @return excessToBorrower USDC raw units refunded to the borrower.
    /// @return badDebt Debt raw units written off because the collateral is exhausted (D-53).
    function settleFill(
        bytes32 positionId,
        uint256 collateralQty,
        uint256 usdcPaid,
        address collateralReceiver
    ) external returns (uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt);
}
