# L6-contracts verification report

Verdict: FAIL (round 1). Implementation looks correct; 8 red-authored tests are defective, so `make ci` is red.

## Checks
- `git merge main`: already up to date. Frozen packages (internal/*, contracts/src/interfaces) unchanged vs main (empty diff).
- `make ci`: FAIL at `forge-test` (Go stages, forge fmt pass). Forge: 145 passed, 8 failed.
- `STAGE=L6-contracts make trace`: OK, 8 of 8 IDs covered.
- `test_integrity.sh 065cd96 HEAD` and `98bd655 HEAD`: OK, no existing test modified. Added (allowed, D-91): InvariantAuthor.t.sol, handlers/InvariantAuthorHandler.sol.
- Coverage: `forge coverage` needs `--ir-minimum` (stack too deep otherwise) and cannot print a table while tests fail. With the 8 failing tests excluded: FacilityEscrow 100% lines, PhaseOracle 100%, RefVenue 99.4%, SafeTransfer 90%, oracle/mocks 100%. Above 90% on src, but `make ci` does not run coverage and needs a green suite to report it.
- Mutation: skipped (Solidity lane, no internal/domain code).
- README documents the single-operator trust assumption; FacilityEscrow NatSpec has it too.

## Code review against SRS/decisions
RefVenue: Morpho-style virtual shares, supply floor / withdraw ceil, borrow ceil, repay by assets or shares; liquidate blocked by phase oracle (expiry => Open handled there) and by live queue mark; markQueued blocks borrow/withdrawCollateral, allows repay/supplyCollateral, Cured emitted when healthy; marks lapse at validUntil; settleFill escrow-only, I7 cash check, debt repaid capped, excess to borrower in USDC, shortfall written off against supplyAssets (D-28/D-53). FacilityEscrow floor check uses ceil floor and one raw unit tolerance (D-57). No defect found in implementation.

## Failing tests (all red-authored; confirmed from traces)
1. FacilityEscrow.t.sol `test_FR_VEN_04_SettleFillHappyPath`, `test_D23_FailedFillDoesNotConsumeFillId`, `test_D48_SettlesWhileMarketClosedAndPositionQueued`: fill 5e18 stock for 400e6 USDC (80/stock) with maxDiscountBps=500 vs oracle 100/stock (floor 95). Contract correctly reverts BelowFloor; tests contradict D-28/I9. Fix: maxDiscountBps >= 2000 or raise usdcAmount (keep `test_D28_FloorCheckBelowFloorReverts` consistent).
2. RefVenueSettle.t.sol three tests (PartialFill, Shortfall, UsdcPaidNeverExceeds): `vm.expectEmit` is followed by `_venueFill`, whose first call is `usdc.mint`, so the expectation is consumed by the mint ("log != expected log"). Fix: mint before expectEmit.
3. RefVenue.t.sol `test_FR_VEN_01_RoundingFavoursProtocolAfterBadDebt` and `testFuzz_FR_VEN_01_SupplyThenWithdrawNeverProfits` (distort=true): withdraw of the exact supplied assets burns minted+1 shares (Morpho rounding), reverting with underflow. Fix: withdraw a-1 or give the account spare shares.

BLOCKED D-L6-01 in docs/decisions.md records the same analysis; a `red-fix:` commit by a test author (D-91) is required. After that, rerun `make ci` and `forge coverage --ir-minimum`.
