// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IRefVenue} from "./interfaces/IRefVenue.sol";
import {IFacilityVenue} from "./interfaces/IFacilityVenue.sol";
import {IPhaseOracle} from "./interfaces/IPhaseOracle.sol";
import {SafeTransfer} from "./lib/SafeTransfer.sol";

/// @notice Morpho-style oracle: price of 1 raw collateral unit in raw loan units, scaled 1e36.
interface IPriceOracle {
    function price() external view returns (uint256);
}

/// @title RefVenue
/// @notice Reference lending venue: one isolated market with the facility hooks built in
///         (FR-VEN-01 to FR-VEN-05, D-25, D-28, D-53).
/// @dev Share accounting mirrors Morpho Blue with virtual offsets (VIRTUAL_SHARES = 1e6,
///      VIRTUAL_ASSETS = 1) and rounds in the protocol's favour. No interest accrues in the MVP.
///      TRUST ASSUMPTION (MVP): a single operator key marks and clears queued positions and one
///      FacilityEscrow may call {settleFill}; marks lapse at `validUntil` (D-25).
contract RefVenue is IRefVenue {
    using SafeTransfer for address;

    /// @notice Thrown when USDC for a fill was not delivered to the venue before settlement (I7).
    error UsdcNotDelivered();

    /// @notice Thrown when an amount does not fit the position's storage type.
    error Overflow();

    uint256 private constant VIRTUAL_SHARES = 1e6;
    uint256 private constant VIRTUAL_ASSETS = 1;
    uint256 private constant WAD = 1e18;
    uint256 private constant ORACLE_SCALE = 1e36;
    uint256 private constant MAX_LIF = 1.15e18;
    uint256 private constant LIF_CURSOR = 0.3e18;

    address public immutable loanToken;
    address public immutable collateralToken;
    /// @inheritdoc IRefVenue
    /// @dev The liquidation threshold: equal to {lltvBoost} (FR-COV-08).
    uint256 public immutable lltv;
    /// @inheritdoc IRefVenue
    uint256 public immutable lltvBase;
    /// @inheritdoc IRefVenue
    uint32 public immutable minCoverageBps;
    address public immutable phaseOracle;
    address public immutable operator;
    address public immutable facilityEscrow;
    address private immutable _oracle;
    uint256 private immutable _lif;

    mapping(address => uint256) public supplyShares;
    mapping(address => Position) private _positions;
    mapping(bytes32 => uint64) private _queuedUntil;
    uint256 private _totalSupplyAssets;
    uint256 private _totalSupplyShares;
    uint256 private _totalBorrowAssets;
    uint256 private _totalBorrowShares;

    constructor(
        address loanToken_,
        address collateralToken_,
        uint256 lltvBase_,
        uint256 lltvBoost_,
        uint32 minCoverageBps_,
        address oracle_,
        address phaseOracle_,
        address operator_,
        address facilityEscrow_
    ) {
        loanToken = loanToken_;
        collateralToken = collateralToken_;
        require(lltvBase_ <= lltvBoost_ && lltvBoost_ < WAD, "lltv");
        lltvBase = lltvBase_;
        lltv = lltvBoost_;
        minCoverageBps = minCoverageBps_;
        _oracle = oracle_;
        phaseOracle = phaseOracle_;
        operator = operator_;
        facilityEscrow = facilityEscrow_;
        uint256 lif = ORACLE_SCALE / (LIF_CURSOR * lltvBoost_ / WAD + (WAD - LIF_CURSOR));
        _lif = lif > MAX_LIF ? MAX_LIF : lif;
    }

    modifier onlyOperator() {
        if (msg.sender != operator) revert NotOperator();
        _;
    }

    // ------------------------------------------------------------------ views

    /// @inheritdoc IRefVenue
    function lltvBoost() external view returns (uint256) {
        return lltv;
    }

    /// @inheritdoc IFacilityVenue
    function oraclePrice() public view returns (uint256) {
        return IPriceOracle(_oracle).price();
    }

    /// @inheritdoc IRefVenue
    function position(address borrower) external view returns (Position memory) {
        return _positions[borrower];
    }

    /// @inheritdoc IRefVenue
    function totalSupply() external view returns (uint256, uint256) {
        return (_totalSupplyAssets, _totalSupplyShares);
    }

    /// @inheritdoc IRefVenue
    function totalBorrow() external view returns (uint256, uint256) {
        return (_totalBorrowAssets, _totalBorrowShares);
    }

    /// @inheritdoc IRefVenue
    function isHealthy(address borrower) public view returns (bool) {
        Position memory p = _positions[borrower];
        if (p.borrowShares == 0) return true;
        uint256 borrowed = _toAssetsUp(p.borrowShares, _totalBorrowAssets, _totalBorrowShares);
        uint256 maxBorrow = uint256(p.collateral) * oraclePrice() / ORACLE_SCALE * lltv / WAD;
        return maxBorrow >= borrowed;
    }

    /// @inheritdoc IRefVenue
    function isQueued(bytes32 positionId) public view returns (bool) {
        uint64 until = _queuedUntil[positionId];
        return until != 0 && block.timestamp <= until;
    }

    /// @inheritdoc IRefVenue
    function queuedUntil(bytes32 positionId) external view returns (uint64) {
        return _queuedUntil[positionId];
    }

    // ------------------------------------------------------------------ supply side

    /// @inheritdoc IRefVenue
    function supply(uint256 assets, address onBehalf) external returns (uint256 shares) {
        shares = _toSharesDown(assets, _totalSupplyAssets, _totalSupplyShares);
        supplyShares[onBehalf] += shares;
        _totalSupplyShares += shares;
        _totalSupplyAssets += assets;
        emit Supplied(onBehalf, assets, shares);
        loanToken.pull(msg.sender, address(this), assets);
    }

    /// @inheritdoc IRefVenue
    function withdraw(uint256 assets, address receiver) external returns (uint256 shares) {
        shares = _toSharesUp(assets, _totalSupplyAssets, _totalSupplyShares);
        supplyShares[msg.sender] -= shares;
        _totalSupplyShares -= shares;
        _totalSupplyAssets -= assets;
        if (_totalBorrowAssets > _totalSupplyAssets) revert InsufficientLiquidity();
        emit Withdrawn(msg.sender, receiver, assets, shares);
        loanToken.push(receiver, assets);
    }

    // ------------------------------------------------------------------ borrow side

    /// @inheritdoc IRefVenue
    function borrow(uint256 assets, address receiver) external returns (uint256 shares) {
        bytes32 id = _id(msg.sender);
        if (isQueued(id)) revert PositionQueued(id);
        shares = _toSharesUp(assets, _totalBorrowAssets, _totalBorrowShares);
        _positions[msg.sender].borrowShares += _u128(shares);
        _totalBorrowShares += shares;
        _totalBorrowAssets += assets;
        _requireGatedHealth(msg.sender);
        if (_totalBorrowAssets > _totalSupplyAssets) revert InsufficientLiquidity();
        emit Borrowed(msg.sender, receiver, assets, shares);
        loanToken.push(receiver, assets);
    }

    /// @inheritdoc IRefVenue
    function repay(uint256 assets, uint256 shares, address onBehalf)
        external
        returns (uint256 assetsRepaid, uint256 sharesRepaid)
    {
        if ((assets == 0) == (shares == 0)) revert InconsistentInput();
        if (assets > 0) {
            sharesRepaid = _toSharesDown(assets, _totalBorrowAssets, _totalBorrowShares);
            assetsRepaid = assets;
        } else {
            assetsRepaid = _toAssetsUp(shares, _totalBorrowAssets, _totalBorrowShares);
            sharesRepaid = shares;
        }
        _reduceDebt(onBehalf, assetsRepaid, sharesRepaid);
        emit Repaid(onBehalf, assetsRepaid, sharesRepaid);
        loanToken.pull(msg.sender, address(this), assetsRepaid);
        _emitCuredIfHealthy(onBehalf);
    }

    /// @inheritdoc IRefVenue
    function supplyCollateral(uint256 assets, address onBehalf) external {
        _positions[onBehalf].collateral = _u128(uint256(_positions[onBehalf].collateral) + assets);
        emit CollateralSupplied(onBehalf, assets);
        collateralToken.pull(msg.sender, address(this), assets);
        _emitCuredIfHealthy(onBehalf);
    }

    /// @inheritdoc IRefVenue
    function withdrawCollateral(uint256 assets, address receiver) external {
        bytes32 id = _id(msg.sender);
        if (isQueued(id)) revert PositionQueued(id);
        _positions[msg.sender].collateral -= _u128(assets);
        _requireGatedHealth(msg.sender);
        emit CollateralWithdrawn(msg.sender, receiver, assets);
        collateralToken.push(receiver, assets);
    }

    // ------------------------------------------------------------------ liquidation

    /// @inheritdoc IRefVenue
    function liquidate(address borrower, uint256 seizedCollateral, address receiver)
        external
        returns (uint256 repaidAssets)
    {
        if (
            !IPhaseOracle(phaseOracle).isOpenMarketLiquidationAllowed(collateralToken)
                || isQueued(_id(borrower))
        ) revert LiquidationBlocked();
        if (isHealthy(borrower)) revert HealthCheckFailed();
        Position storage p = _positions[borrower];
        if (seizedCollateral > p.collateral) {
            revert InsufficientCollateral(p.collateral, seizedCollateral);
        }
        uint256 sharesRepaid;
        (repaidAssets, sharesRepaid) = _liquidationAmounts(borrower, seizedCollateral);
        p.collateral -= _u128(seizedCollateral);
        _reduceDebt(borrower, repaidAssets, sharesRepaid);
        _writeOffIfInsolvent(borrower);
        emit Liquidated(borrower, msg.sender, seizedCollateral, repaidAssets);
        collateralToken.push(receiver, seizedCollateral);
        loanToken.pull(msg.sender, address(this), repaidAssets);
    }

    function _liquidationAmounts(address borrower, uint256 seized)
        private
        view
        returns (uint256 assets, uint256 shares)
    {
        uint256 quoted = seized * oraclePrice() / ORACLE_SCALE;
        uint256 owed = _ceilDiv(quoted * WAD, _lif);
        shares = _toSharesUp(owed, _totalBorrowAssets, _totalBorrowShares);
        uint256 held = _positions[borrower].borrowShares;
        if (shares > held) shares = held;
        assets = _toAssetsUp(shares, _totalBorrowAssets, _totalBorrowShares);
    }

    // ------------------------------------------------------------------ queue marks

    /// @inheritdoc IRefVenue
    function markQueued(bytes32 positionId, uint64 validUntil) external onlyOperator {
        if (validUntil <= block.timestamp) revert ValidUntilNotInFuture(validUntil);
        _queuedUntil[positionId] = validUntil;
        emit QueuedMarked(positionId, validUntil);
    }

    /// @inheritdoc IRefVenue
    function clearQueued(bytes32 positionId) external onlyOperator {
        if (_queuedUntil[positionId] == 0) return;
        delete _queuedUntil[positionId];
        emit QueueCleared(positionId);
    }

    // ------------------------------------------------------------------ fills

    /// @inheritdoc IFacilityVenue
    function settleFill(
        bytes32 positionId,
        uint256 collateralQty,
        uint256 usdcPaid,
        address collateralReceiver
    ) external returns (uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt) {
        if (msg.sender != facilityEscrow) revert NotFacilityEscrow();
        address borrower = address(uint160(uint256(positionId)));
        Position storage p = _positions[borrower];
        if (collateralQty > p.collateral) {
            revert InsufficientCollateral(p.collateral, collateralQty);
        }
        _requireDelivered(usdcPaid);

        uint256 debt = _toAssetsUp(p.borrowShares, _totalBorrowAssets, _totalBorrowShares);
        debtRepaid = usdcPaid < debt ? usdcPaid : debt;
        excessToBorrower = usdcPaid - debtRepaid;
        uint256 burn = debtRepaid == debt
            ? p.borrowShares
            : _toSharesDown(debtRepaid, _totalBorrowAssets, _totalBorrowShares);
        p.collateral -= _u128(collateralQty);
        _reduceDebt(borrower, debtRepaid, burn);
        badDebt = _writeOffIfInsolvent(borrower);

        emit FillSettled(
            positionId,
            collateralReceiver,
            collateralQty,
            usdcPaid,
            debtRepaid,
            excessToBorrower,
            badDebt
        );
        collateralToken.push(collateralReceiver, collateralQty);
        if (excessToBorrower > 0) loanToken.push(borrower, excessToBorrower);
    }

    /// @dev I7: the venue's cash above supplier liquidity must cover the USDC the escrow claims
    ///      to have delivered.
    function _requireDelivered(uint256 usdcPaid) private view {
        uint256 cash = _balance(loanToken);
        uint256 liquidity = _totalSupplyAssets - _totalBorrowAssets;
        if (cash < liquidity + usdcPaid) revert UsdcNotDelivered();
    }

    // ------------------------------------------------------------------ internals

    function _reduceDebt(address borrower, uint256 assets, uint256 shares) private {
        Position storage p = _positions[borrower];
        p.borrowShares = _u128(uint256(p.borrowShares) - shares);
        _totalBorrowShares -= shares;
        _totalBorrowAssets = _zeroFloorSub(_totalBorrowAssets, assets);
    }

    /// @dev Morpho style: a position with no collateral left and debt remaining is written off;
    ///      the loss is socialised to suppliers (D-28, D-53).
    function _writeOffIfInsolvent(address borrower) private returns (uint256 badDebt) {
        Position storage p = _positions[borrower];
        uint256 shares = p.borrowShares;
        if (p.collateral != 0 || shares == 0) return 0;
        badDebt = _toAssetsUp(shares, _totalBorrowAssets, _totalBorrowShares);
        if (badDebt > _totalBorrowAssets) badDebt = _totalBorrowAssets;
        p.borrowShares = 0;
        _totalBorrowShares -= shares;
        _totalBorrowAssets -= badDebt;
        _totalSupplyAssets = _zeroFloorSub(_totalSupplyAssets, badDebt);
        emit BadDebtRecognized(_id(borrower), badDebt);
    }

    /// @dev FR-COV-08: health is always checked against lltvBoost; unless valid coverage reaches
    ///      the minimum, the position must also fit under lltvBase.
    function _requireGatedHealth(address borrower) private view {
        if (!isHealthy(borrower)) revert HealthCheckFailed();
        if (IPhaseOracle(phaseOracle).coverageOf(collateralToken) >= minCoverageBps) return;
        Position memory p = _positions[borrower];
        if (p.borrowShares == 0) return;
        uint256 borrowed = _toAssetsUp(p.borrowShares, _totalBorrowAssets, _totalBorrowShares);
        uint256 maxBorrow = uint256(p.collateral) * oraclePrice() / ORACLE_SCALE * lltvBase / WAD;
        if (maxBorrow < borrowed) revert BorrowAboveGatedLltv();
    }

    function _emitCuredIfHealthy(address borrower) private {
        bytes32 id = _id(borrower);
        if (isQueued(id) && isHealthy(borrower)) emit Cured(id);
    }

    function _balance(address token) private view returns (uint256) {
        (bool ok, bytes memory ret) =
            token.staticcall(abi.encodeWithSelector(0x70a08231, address(this)));
        require(ok && ret.length >= 32);
        return abi.decode(ret, (uint256));
    }

    function _id(address borrower) private pure returns (bytes32) {
        return bytes32(uint256(uint160(borrower)));
    }

    function _u128(uint256 x) private pure returns (uint128) {
        if (x > type(uint128).max) revert Overflow();
        return uint128(x);
    }

    function _toSharesDown(uint256 assets, uint256 totalAssets, uint256 totalShares)
        private
        pure
        returns (uint256)
    {
        return assets * (totalShares + VIRTUAL_SHARES) / (totalAssets + VIRTUAL_ASSETS);
    }

    function _toSharesUp(uint256 assets, uint256 totalAssets, uint256 totalShares)
        private
        pure
        returns (uint256)
    {
        return _ceilDiv(assets * (totalShares + VIRTUAL_SHARES), totalAssets + VIRTUAL_ASSETS);
    }

    function _toAssetsUp(uint256 shares, uint256 totalAssets, uint256 totalShares)
        private
        pure
        returns (uint256)
    {
        return _ceilDiv(shares * (totalAssets + VIRTUAL_ASSETS), totalShares + VIRTUAL_SHARES);
    }

    function _ceilDiv(uint256 a, uint256 b) private pure returns (uint256) {
        return (a + b - 1) / b;
    }

    function _zeroFloorSub(uint256 a, uint256 b) private pure returns (uint256) {
        return a > b ? a - b : 0;
    }
}
