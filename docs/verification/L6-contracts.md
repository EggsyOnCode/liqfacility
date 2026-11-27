# L6-contracts verification report

Verdict: PASS (round 2). Round 1 failed on 8 defective red tests; `red-fix: L6-contracts round 1` (9fff3c8) corrected them and the suite is green.

## Checks
- `git merge main`: already up to date. Frozen packages (internal/*, contracts/src/interfaces): empty diff vs main.
- `make ci`: exit 0 (Go stages, forge fmt, forge test). Forge: 153 passed, 0 failed, including 6 invariant_ tests (64 runs x 2048 calls each, 0 reverts).
- `STAGE=L6-contracts make trace`: OK, 8 of 8 IDs covered.
- `test_integrity.sh`: from 065cd96 and from 98bd655 it reports FacilityEscrow.t.sol, RefVenue.t.sol, RefVenueSettle.t.sol modified. All three changes come from the single `red-fix:` commit 9fff3c8, which D-91 permits for defective red tests. From 9fff3c8 to HEAD the gate is OK. The red-fix diff changes only test inputs (maxDiscountBps 500 to 2500; mint moved before vm.expectEmit; spare supplier shares for the Morpho round-up). No assertion was weakened.
- `forge coverage --ir-minimum` (plain coverage hits stack-too-deep; `make forge-cover` added): RefVenue 99.42% lines, FacilityEscrow 100%, PhaseOracle 100%, SafeTransfer 90%, ReplayPriceOracle 100%, mocks 100%. Total 96.78% lines (632/653). Requirement of 90% on src is met.
- Mutation: skipped (Solidity lane, no internal/domain code).
- README documents the single-operator trust assumption; FacilityEscrow NatSpec also does.

## Code review against SRS/decisions
- RefVenue: Morpho-style virtual shares; supply rounds shares down, withdraw rounds up, borrow rounds up; repay by assets or shares (FR-VEN-01, D-13). Liquidate blocked by the phase oracle (Closed/Reopening, expiry reads Open, D-07/D-25) and by a live queue mark. markQueued blocks borrow and withdrawCollateral, allows repay and supplyCollateral, emits Cured when healthy; marks lapse at validUntil (FR-VEN-03/05, D-25).
- settleFill: escrow-only, atomic USDC pull, I7 cash check, debt repaid capped at remaining debt, excess returned to borrower in USDC, shortfall written off against supplier assets (FR-VEN-04, D-28, D-53).
- FacilityEscrow: free-balance-only withdraw, idempotent lock/unlock per LockRef (D-55), fill-ID dedupe with failed fills not consuming the ID (D-23), floor check with one raw unit tolerance (D-57), routing through IFacilityVenue (D-48), events on every change.
- Mocks: 18-decimal stock token with allowlist mode default off (D-30), 6-decimal USDC. No OpenZeppelin dependency.
- Determinism: no block-dependent randomness; oracle prices owner-set. No defect found.

## Open issues
None blocking. Minor: RefVenue branch coverage 83% and SafeTransfer's failure branches are untested (optional).
