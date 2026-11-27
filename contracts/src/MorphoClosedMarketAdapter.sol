// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IMorphoClosedMarketAdapter} from "./interfaces/IMorphoClosedMarketAdapter.sol";
import {IFacilityVenue} from "./interfaces/IFacilityVenue.sol";
import {IPhaseOracle} from "./interfaces/IPhaseOracle.sol";
import {SafeTransfer} from "./lib/SafeTransfer.sol";
import {
    IMorpho,
    MarketParams as MorphoParams,
    Id,
    Position,
    Market
} from "morpho-blue/interfaces/IMorpho.sol";
import {IOracle} from "morpho-blue/interfaces/IOracle.sol";
import {MathLib, WAD} from "morpho-blue/libraries/MathLib.sol";
import {SharesMathLib} from "morpho-blue/libraries/SharesMathLib.sol";
import {
    ORACLE_PRICE_SCALE,
    LIQUIDATION_CURSOR,
    MAX_LIQUIDATION_INCENTIVE_FACTOR
} from "morpho-blue/libraries/ConstantsLib.sol";

/// @title MorphoClosedMarketAdapter
/// @notice Fills liquidations on one Morpho Blue market from the facility's committed capacity
///         while the reference market is closed (FR-MOR-01 to FR-MOR-06).
/// @dev Borrowers opt in with Morpho's `setAuthorization`. `FacilityEscrow` pushes the provider's
///      USDC here and calls {settleFill}; the adapter repays the borrower's debt on Morpho and
///      sends `collateralQty` of collateral to the provider. It keeps no USDC or collateral.
///
///      HOW THE COLLATERAL LEAVES MORPHO. Morpho checks health after `withdrawCollateral` and has
///      no other way to release collateral than `liquidate`, so the adapter picks per fill:
///      (A) USDC covers the whole debt: repay every share, withdraw (a position without debt is
///      healthy); the excess USDC goes to the borrower.
///      (B) USDC below the debt and the position is healthy at Morpho's LLTV: repay by assets,
///      then withdraw; Morpho itself rejects a fill that would leave the position unhealthy.
///      (C) USDC below the debt and the position is already above the LLTV: Morpho's
///      `liquidate` seizes the collateral at its liquidation incentive; it needs the USDC paid
///      to reach the cost of that liquidation (a discount of at most 1 - 1/LIF, 6 percent at an
///      LLTV of 0.8), otherwise the fill reverts with {FillBelowLiquidationPrice}. The USDC left
///      over repays the remaining debt. See PROVISIONAL D-L14-03.
contract MorphoClosedMarketAdapter is IMorphoClosedMarketAdapter {
    using MathLib for uint256;
    using SharesMathLib for uint256;
    using SafeTransfer for address;

    /// @notice Thrown by the constructor on a zero address or an invalid threshold.
    error InvalidConfig();
    /// @notice Thrown when the market parameters are not a market created on Morpho.
    error MarketNotCreated();
    /// @notice Thrown when a position ID has non-zero bits above the 160-bit borrower address.
    error InvalidPositionId(bytes32 positionId);
    /// @notice Thrown when the position is above the LLTV and the USDC paid is below what
    ///         Morpho's liquidation of the same collateral would cost.
    error FillBelowLiquidationPrice(uint256 required, uint256 paid);

    uint256 private constant BPS = 10_000;

    address public immutable morpho;
    address public immutable phaseOracle;
    address public immutable facilityEscrow;
    uint256 public immutable triggerLtv;
    uint16 public immutable maxDiscountBps;

    address private immutable _loanToken;
    address private immutable _collateralToken;
    address private immutable _oracle;
    address private immutable _irm;
    uint256 private immutable _lltv;
    bytes32 public immutable marketId;

    /// @dev A borrower's position at one oracle price, before any accrual.
    struct Snapshot {
        uint256 price;
        uint256 collateral;
        uint256 shares;
        uint256 debt;
        uint256 ltv;
    }

    /// @dev Result of the repay and withdraw steps of one fill.
    struct Outcome {
        uint256 repaid;
        uint256 excess;
        uint256 badDebt;
    }

    constructor(
        address morpho_,
        address phaseOracle_,
        address facilityEscrow_,
        MarketParams memory params,
        uint256 triggerLtv_,
        uint16 maxDiscountBps_
    ) {
        if (morpho_ == address(0) || phaseOracle_ == address(0) || facilityEscrow_ == address(0)) {
            revert InvalidConfig();
        }
        if (params.loanToken == address(0) || params.collateralToken == address(0)) {
            revert InvalidConfig();
        }
        if (triggerLtv_ == 0 || triggerLtv_ >= params.lltv) revert InvalidConfig();
        if (maxDiscountBps_ > BPS - params.lltv / 1e14) revert InvalidConfig();
        bytes32 id = keccak256(abi.encode(params));
        if (IMorpho(morpho_).market(Id.wrap(id)).lastUpdate == 0) revert MarketNotCreated();

        morpho = morpho_;
        phaseOracle = phaseOracle_;
        facilityEscrow = facilityEscrow_;
        triggerLtv = triggerLtv_;
        maxDiscountBps = maxDiscountBps_;
        _loanToken = params.loanToken;
        _collateralToken = params.collateralToken;
        _oracle = params.oracle;
        _irm = params.irm;
        _lltv = params.lltv;
        marketId = id;
    }

    // ---------------------------------------------------------------------------------------
    // Views
    // ---------------------------------------------------------------------------------------

    /// @inheritdoc IMorphoClosedMarketAdapter
    function marketParams() external view returns (MarketParams memory) {
        return MarketParams(_loanToken, _collateralToken, _oracle, _irm, _lltv);
    }

    /// @inheritdoc IMorphoClosedMarketAdapter
    function isBorrowerAuthorized(address borrower) external view returns (bool) {
        return IMorpho(morpho).isAuthorized(borrower, address(this));
    }

    /// @inheritdoc IMorphoClosedMarketAdapter
    function ltvOf(address borrower) external view returns (uint256) {
        return _snapshot(borrower).ltv;
    }

    /// @inheritdoc IFacilityVenue
    function oraclePrice() external view returns (uint256) {
        return IOracle(_oracle).price();
    }

    // ---------------------------------------------------------------------------------------
    // Fill
    // ---------------------------------------------------------------------------------------

    /// @inheritdoc IFacilityVenue
    function settleFill(
        bytes32 positionId,
        uint256 collateralQty,
        uint256 usdcPaid,
        address collateralReceiver
    ) external returns (uint256 debtRepaid, uint256 excessToBorrower, uint256 badDebt) {
        if (msg.sender != facilityEscrow) revert NotFacilityEscrow();
        if (IPhaseOracle(phaseOracle).isOpenMarketLiquidationAllowed(_collateralToken)) {
            revert MarketOpen();
        }
        address borrower = _borrowerOf(positionId);
        if (!IMorpho(morpho).isAuthorized(borrower, address(this))) {
            revert BorrowerNotAuthorized(borrower);
        }
        IMorpho(morpho).accrueInterest(_morphoParams());
        Snapshot memory before_ = _snapshot(borrower);
        if (collateralQty > before_.collateral) {
            revert InsufficientCollateral(before_.collateral, collateralQty);
        }
        _checkGuards(before_, collateralQty, usdcPaid);

        Outcome memory out =
            _execute(borrower, before_, collateralQty, usdcPaid, collateralReceiver);

        uint256 ltvAfter = _snapshot(borrower).ltv;
        emit ClosedMarketFill(
            borrower, collateralReceiver, collateralQty, usdcPaid, out.repaid, before_.ltv, ltvAfter
        );
        emit FillSettled(
            positionId,
            collateralReceiver,
            collateralQty,
            usdcPaid,
            out.repaid,
            out.excess,
            out.badDebt
        );
        return (out.repaid, out.excess, out.badDebt);
    }

    /// @dev Trigger, discount cap and health guards (FR-MOR-03, D-27), in the pinned order.
    function _checkGuards(Snapshot memory s, uint256 qty, uint256 paid) private view {
        if (s.ltv < triggerLtv) revert BelowTrigger(s.ltv, triggerLtv);
        uint256 value = qty.mulDivDown(s.price, ORACLE_PRICE_SCALE);
        uint256 discount = paid >= value ? 0 : (value - paid) * BPS / value;
        if (discount > maxDiscountBps) revert DiscountAboveCap(discount, maxDiscountBps);
        // Repaying `paid` while removing `value` lowers the LTV iff paid / value >= LTV. An
        // underwater position (LTV >= 1) is filled to cap loss and a fill that clears the debt
        // leaves a healthy position, so neither is held to the ratio (D-27, D-28).
        if (s.ltv >= WAD || paid >= s.debt) return;
        if (paid * WAD < s.ltv * value) {
            revert WouldWorsenHealth(s.ltv, _ltvAfter(s, value, paid));
        }
    }

    function _ltvAfter(Snapshot memory s, uint256 value, uint256 paid)
        private
        pure
        returns (uint256)
    {
        uint256 collValue = s.collateral.mulDivDown(s.price, ORACLE_PRICE_SCALE);
        if (collValue <= value) return type(uint256).max;
        return (s.debt - paid).mulDivDown(WAD, collValue - value);
    }

    /// @dev Moves the USDC and the collateral on Morpho. USDC is approved for the call only.
    function _execute(
        address borrower,
        Snapshot memory s,
        uint256 qty,
        uint256 paid,
        address receiver
    ) private returns (Outcome memory out) {
        MorphoParams memory mp = _morphoParams();
        _approve(_loanToken, morpho, paid);
        bool collateralSent;
        if (paid >= s.debt || !_isUnhealthy(s)) {
            out.repaid = _repayUpTo(mp, borrower, paid);
        } else {
            out.repaid = _liquidate(mp, borrower, s, qty, paid, receiver);
            collateralSent = true;
        }
        _approve(_loanToken, morpho, 0);
        out.excess = paid - out.repaid;
        if (out.excess != 0) _loanToken.push(borrower, out.excess);
        if (!collateralSent) {
            IMorpho(morpho).withdrawCollateral(mp, qty, borrower, receiver);
        }
        if (
            IMorpho(morpho).position(Id.wrap(marketId), borrower).collateral == 0
                && s.debt > out.repaid
        ) out.badDebt = s.debt - out.repaid;
    }

    /// @dev Case C: Morpho liquidates `qty` for the cost its incentive implies; the rest of the
    ///      USDC repays what debt remains. Returns the USDC repaid in total.
    function _liquidate(
        MorphoParams memory mp,
        address borrower,
        Snapshot memory s,
        uint256 qty,
        uint256 paid,
        address receiver
    ) private returns (uint256) {
        uint256 required = _liquidationCost(qty, s.price);
        if (required > paid) revert FillBelowLiquidationPrice(required, paid);
        (uint256 seized, uint256 used) = IMorpho(morpho).liquidate(mp, borrower, qty, 0, "");
        _collateralToken.push(receiver, seized);
        return used + _repayUpTo(mp, borrower, paid - used);
    }

    /// @dev Repays `amount` of the borrower's debt, all of it (every share) when `amount`
    ///      reaches the debt. Returns the USDC taken by Morpho.
    function _repayUpTo(MorphoParams memory mp, address borrower, uint256 amount)
        private
        returns (uint256 repaid)
    {
        uint128 shares = IMorpho(morpho).position(Id.wrap(marketId), borrower).borrowShares;
        if (shares == 0 || amount == 0) return 0;
        Market memory m = IMorpho(morpho).market(Id.wrap(marketId));
        uint256 debt = uint256(shares).toAssetsUp(m.totalBorrowAssets, m.totalBorrowShares);
        if (amount >= debt) {
            (repaid,) = IMorpho(morpho).repay(mp, 0, shares, borrower, "");
        } else {
            (repaid,) = IMorpho(morpho).repay(mp, amount, 0, borrower, "");
        }
    }

    /// @dev USDC Morpho asks for when `qty` of collateral is liquidated at price `price`.
    function _liquidationCost(uint256 qty, uint256 price) private view returns (uint256) {
        uint256 lif = MathLib.wDivDown(WAD, WAD - LIQUIDATION_CURSOR.wMulDown(WAD - _lltv));
        if (lif > MAX_LIQUIDATION_INCENTIVE_FACTOR) lif = MAX_LIQUIDATION_INCENTIVE_FACTOR;
        return qty.mulDivUp(price, ORACLE_PRICE_SCALE).wDivUp(lif);
    }

    /// @dev Morpho's own health test: borrowed above the maximum borrow at the LLTV.
    function _isUnhealthy(Snapshot memory s) private view returns (bool) {
        if (s.shares == 0) return false;
        uint256 maxBorrow = s.collateral.mulDivDown(s.price, ORACLE_PRICE_SCALE).wMulDown(_lltv);
        return maxBorrow < s.debt;
    }

    // ---------------------------------------------------------------------------------------
    // Helpers
    // ---------------------------------------------------------------------------------------

    function _snapshot(address borrower) private view returns (Snapshot memory s) {
        Id id = Id.wrap(marketId);
        Position memory p = IMorpho(morpho).position(id, borrower);
        Market memory m = IMorpho(morpho).market(id);
        uint128 shares = p.borrowShares;
        uint128 collateral = p.collateral;
        s.price = IOracle(_oracle).price();
        s.collateral = collateral;
        s.shares = shares;
        s.debt = uint256(shares).toAssetsUp(m.totalBorrowAssets, m.totalBorrowShares);
        if (shares == 0) return s;
        uint256 value = uint256(collateral).mulDivDown(s.price, ORACLE_PRICE_SCALE);
        s.ltv = value == 0 ? type(uint256).max : s.debt.mulDivDown(WAD, value);
    }

    function _morphoParams() private view returns (MorphoParams memory) {
        return MorphoParams(_loanToken, _collateralToken, _oracle, _irm, _lltv);
    }

    function _borrowerOf(bytes32 positionId) private pure returns (address) {
        if (uint256(positionId) >> 160 != 0) revert InvalidPositionId(positionId);
        return address(uint160(uint256(positionId)));
    }

    function _approve(address token, address spender, uint256 amount) private {
        (bool ok, bytes memory ret) =
            token.call(abi.encodeWithSelector(0x095ea7b3, spender, amount));
        if (!ok || (ret.length != 0 && !abi.decode(ret, (bool)))) {
            revert SafeTransfer.TransferFailed();
        }
    }
}
