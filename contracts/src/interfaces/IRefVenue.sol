// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IFacilityVenue} from "./IFacilityVenue.sol";

/// @title IRefVenue
/// @notice The reference lending venue: one isolated market with one tokenized-stock collateral
///         token, one loan token (USDC), a fixed LLTV and an oracle, with the facility's hooks
///         built in (FR-VEN-01 to FR-VEN-05). It is the integration any venue would copy and the
///         only place the queue semantics (withdrawal blocks, cures, return to venue) run on-chain
///         (D-38).
/// @dev ACCOUNTING. Supply and debt use share accounting that rounds in the protocol's favour,
///      mirroring Morpho Blue: supply shares round down on deposit and up on withdrawal, borrow
///      shares round up on borrow and down on repay (FR-VEN-01). Positions are keyed by borrower
///      address; the facility's `positionId` is the borrower address left-padded to 32 bytes,
///      `bytes32(uint256(uint160(borrower)))`.
///
///      FACILITY HOOKS AND THE SINGLE-OPERATOR TRUST ASSUMPTION (MVP). One operator key may mark
///      positions queued and clear the marks; one `FacilityEscrow` may call {settleFill}. Both
///      powers are bounded: a queue mark blocks only `withdrawCollateral` and `borrow` and lapses
///      at its `validUntil`, and the `IPhaseOracle` reads `Open` after its own expiry, so a dead
///      or malicious facility cannot trap borrowers or freeze liquidations beyond the published
///      validity windows (D-25).
interface IRefVenue is IFacilityVenue {
    /// @notice A borrower position.
    /// @param borrowShares Debt shares owed.
    /// @param collateral Collateral raw units held.
    struct Position {
        uint128 borrowShares;
        uint128 collateral;
    }

    /// @notice Emitted when a lender supplies loan tokens.
    /// @param onBehalf The account credited with the supply shares.
    /// @param assets Loan-token raw units supplied.
    /// @param shares Supply shares minted.
    event Supplied(address indexed onBehalf, uint256 assets, uint256 shares);

    /// @notice Emitted when a lender withdraws loan tokens.
    /// @param account The account whose shares were burned.
    /// @param receiver The receiver of the loan tokens.
    /// @param assets Loan-token raw units withdrawn.
    /// @param shares Supply shares burned.
    event Withdrawn(
        address indexed account, address indexed receiver, uint256 assets, uint256 shares
    );

    /// @notice Emitted when a borrower borrows.
    /// @param account The borrower.
    /// @param receiver The receiver of the loan tokens.
    /// @param assets Loan-token raw units borrowed.
    /// @param shares Debt shares minted.
    event Borrowed(
        address indexed account, address indexed receiver, uint256 assets, uint256 shares
    );

    /// @notice Emitted when debt is repaid.
    /// @param onBehalf The borrower whose debt was reduced.
    /// @param assets Loan-token raw units repaid.
    /// @param shares Debt shares burned.
    event Repaid(address indexed onBehalf, uint256 assets, uint256 shares);

    /// @notice Emitted when collateral is supplied.
    /// @param onBehalf The borrower credited with the collateral.
    /// @param assets Collateral raw units supplied.
    event CollateralSupplied(address indexed onBehalf, uint256 assets);

    /// @notice Emitted when collateral is withdrawn.
    /// @param account The borrower.
    /// @param receiver The receiver of the collateral.
    /// @param assets Collateral raw units withdrawn.
    event CollateralWithdrawn(address indexed account, address indexed receiver, uint256 assets);

    /// @notice Emitted on an open-market liquidation.
    /// @param borrower The liquidated borrower.
    /// @param liquidator The caller.
    /// @param seizedCollateral Collateral raw units seized.
    /// @param repaidAssets Loan-token raw units repaid.
    event Liquidated(
        address indexed borrower,
        address indexed liquidator,
        uint256 seizedCollateral,
        uint256 repaidAssets
    );

    /// @notice Emitted when the operator marks a position queued.
    /// @param positionId The marked position.
    /// @param validUntil Unix timestamp at which the mark lapses.
    event QueuedMarked(bytes32 indexed positionId, uint64 validUntil);

    /// @notice Emitted when the operator clears a queue mark before it lapses.
    /// @param positionId The cleared position.
    event QueueCleared(bytes32 indexed positionId);

    /// @notice Emitted once a queued position is healthy again after a `repay` or
    ///         `supplyCollateral` (FR-VEN-03). The facility's watcher turns it into a `Cure`
    ///         command after the required confirmations (D-26).
    /// @param positionId The cured position.
    event Cured(bytes32 indexed positionId);

    /// @notice Emitted when a fill leaves debt unpaid after the position's collateral ran out;
    ///         the remainder is socialised to suppliers (D-28).
    /// @param positionId The position.
    /// @param badDebt Loan-token raw units written off.
    event BadDebtRecognized(bytes32 indexed positionId, uint256 badDebt);

    /// @notice Thrown when a caller other than the operator calls an operator function.
    error NotOperator();

    /// @notice Thrown when open-market `liquidate` is called while the asset's phase is not Open
    ///         (FR-VEN-02), or while the position is queued with an unexpired mark.
    error LiquidationBlocked();

    /// @notice Thrown when `withdrawCollateral` or `borrow` touches a queued position (FR-VEN-03).
    /// @param positionId The queued position.
    error PositionQueued(bytes32 positionId);

    /// @notice Thrown when a borrow or withdrawal is refused by the coverage gate (FR-COV-08).
    error BorrowAboveGatedLltv();

    /// @notice Thrown when an action would leave the position unhealthy, or when `liquidate` is
    ///         called on a healthy position.
    error HealthCheckFailed();

    /// @notice Thrown when `repay` is called with both or neither of `assets` and `shares` set.
    error InconsistentInput();

    /// @notice Thrown when the market has too little liquidity for a withdrawal or borrow.
    error InsufficientLiquidity();

    /// @notice Thrown when a queue mark's `validUntil` is not strictly in the future.
    /// @param validUntil The rejected expiry.
    error ValidUntilNotInFuture(uint64 validUntil);

    /// @notice The loan token (USDC).
    /// @return The loan token address.
    function loanToken() external view returns (address);

    /// @notice The tokenized-stock collateral token.
    /// @return The collateral token address.
    function collateralToken() external view returns (address);

    /// @notice The liquidation loan-to-value, scaled by 1e18. Equal to {lltvBoost} (FR-COV-08).
    /// @return The LLTV.
    function lltv() external view returns (uint256);

    /// @notice The LTV ceiling for new borrowing and withdrawals while coverage is invalid or below
    ///         {minCoverageBps}, scaled by 1e18 (FR-COV-08).
    /// @return The base LLTV.
    function lltvBase() external view returns (uint256);

    /// @notice The LTV ceiling for new borrowing and withdrawals while coverage is valid and at
    ///         least {minCoverageBps}, and the liquidation threshold always, scaled by 1e18.
    /// @return The boost LLTV.
    function lltvBoost() external view returns (uint256);

    /// @notice The minimum `PhaseOracle.coverageOf` value that unlocks {lltvBoost} (FR-COV-08).
    /// @return The minimum coverage in basis points.
    function minCoverageBps() external view returns (uint32);

    /// @notice The `IPhaseOracle` consulted by `liquidate`.
    /// @return The phase oracle address.
    function phaseOracle() external view returns (address);

    /// @notice The operator key allowed to mark and clear queued positions (MVP trust assumption).
    /// @return The operator address.
    function operator() external view returns (address);

    /// @notice Supply loan tokens and receive supply shares (rounded down).
    /// @param assets Loan-token raw units to supply; requires prior approval.
    /// @param onBehalf The account credited with the shares.
    /// @return shares Supply shares minted.
    function supply(uint256 assets, address onBehalf) external returns (uint256 shares);

    /// @notice Withdraw loan tokens, burning the caller's supply shares (rounded up).
    /// @param assets Loan-token raw units to withdraw.
    /// @param receiver The receiver of the loan tokens.
    /// @return shares Supply shares burned.
    function withdraw(uint256 assets, address receiver) external returns (uint256 shares);

    /// @notice Borrow loan tokens against the caller's collateral, minting debt shares (rounded up).
    /// @dev Reverts with {PositionQueued} while the caller's position carries an unexpired mark and
    ///      with {HealthCheckFailed} if the position would exceed the LLTV.
    /// @param assets Loan-token raw units to borrow.
    /// @param receiver The receiver of the loan tokens.
    /// @return shares Debt shares minted.
    function borrow(uint256 assets, address receiver) external returns (uint256 shares);

    /// @notice Repay debt of `onBehalf`, specifying exactly one of `assets` or `shares` (FR-VEN-01).
    /// @dev Reverts with {InconsistentInput} unless exactly one of the two is non-zero. Allowed on
    ///      queued positions. Emits {Cured} if a queued position becomes healthy.
    /// @param assets Loan-token raw units to repay, or 0 to repay by shares.
    /// @param shares Debt shares to repay, or 0 to repay by assets.
    /// @param onBehalf The borrower whose debt is reduced.
    /// @return assetsRepaid Loan-token raw units pulled from the caller.
    /// @return sharesRepaid Debt shares burned.
    function repay(uint256 assets, uint256 shares, address onBehalf)
        external
        returns (uint256 assetsRepaid, uint256 sharesRepaid);

    /// @notice Supply collateral for `onBehalf`. Allowed on queued positions.
    /// @dev Emits {Cured} if a queued position becomes healthy.
    /// @param assets Collateral raw units to supply; requires prior approval.
    /// @param onBehalf The borrower credited with the collateral.
    function supplyCollateral(uint256 assets, address onBehalf) external;

    /// @notice Withdraw the caller's collateral.
    /// @dev Reverts with {PositionQueued} while the position carries an unexpired mark and with
    ///      {HealthCheckFailed} if the position would exceed the LLTV.
    /// @param assets Collateral raw units to withdraw.
    /// @param receiver The receiver of the collateral.
    function withdrawCollateral(uint256 assets, address receiver) external;

    /// @notice Open-market liquidation of an unhealthy position.
    /// @dev Reverts with {LiquidationBlocked} while the asset's effective phase is not `Open`
    ///      (`Closed` or `Reopening`, FR-VEN-02) and while the position carries an unexpired queue
    ///      mark. Reverts with {HealthCheckFailed} on a healthy position. While the market is
    ///      closed, unhealthy positions are liquidated only through the facility.
    /// @param borrower The borrower to liquidate.
    /// @param seizedCollateral Collateral raw units to seize.
    /// @param receiver The receiver of the seized collateral.
    /// @return repaidAssets Loan-token raw units pulled from the caller.
    function liquidate(address borrower, uint256 seizedCollateral, address receiver)
        external
        returns (uint256 repaidAssets);

    /// @notice Mark a position queued: block `withdrawCollateral`, `borrow` and open-market
    ///         `liquidate` for it until `validUntil` (FR-VEN-03, D-25).
    /// @dev Only the operator. `repay` and `supplyCollateral` stay allowed. The mark lapses
    ///      automatically at `validUntil`, so a dead facility cannot trap borrowers. Calling it
    ///      again replaces the expiry. Reverts with {ValidUntilNotInFuture}.
    /// @param positionId The position, `bytes32(uint256(uint160(borrower)))`.
    /// @param validUntil Unix timestamp at which the mark lapses.
    function markQueued(bytes32 positionId, uint64 validUntil) external;

    /// @notice Clear a queue mark before it lapses, after the request was filled, cured, cancelled
    ///         or returned to the venue (FR-VEN-05). Normal liquidation is enabled again.
    /// @dev Only the operator. Emits {QueueCleared}. A no-op if the position is not marked.
    /// @param positionId The position.
    function clearQueued(bytes32 positionId) external;

    /// @notice Whether the position carries an unexpired queue mark.
    /// @param positionId The position.
    /// @return True while `block.timestamp <= queuedUntil(positionId)` and the mark exists.
    function isQueued(bytes32 positionId) external view returns (bool);

    /// @notice The expiry of the position's queue mark.
    /// @param positionId The position.
    /// @return Unix timestamp of the mark's expiry; 0 when never marked or cleared.
    function queuedUntil(bytes32 positionId) external view returns (uint64);

    /// @notice A borrower's position.
    /// @param borrower The borrower.
    /// @return The debt shares and collateral of the position.
    function position(address borrower) external view returns (Position memory);

    /// @notice Whether a borrower's debt is within the LLTV at the current oracle price.
    /// @param borrower The borrower.
    /// @return True if healthy.
    function isHealthy(address borrower) external view returns (bool);

    /// @notice Total loan-token assets supplied, including accrued interest, and total supply shares.
    /// @return totalSupplyAssets Loan-token raw units supplied.
    /// @return totalSupplyShares Supply shares outstanding.
    function totalSupply()
        external
        view
        returns (uint256 totalSupplyAssets, uint256 totalSupplyShares);

    /// @notice Total loan-token assets borrowed, including accrued interest, and total debt shares.
    /// @return totalBorrowAssets Loan-token raw units borrowed.
    /// @return totalBorrowShares Debt shares outstanding.
    function totalBorrow()
        external
        view
        returns (uint256 totalBorrowAssets, uint256 totalBorrowShares);
}
