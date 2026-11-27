# Verification: LC3-coverage-contracts (FR-COV-07, FR-COV-08)

Verdict: FAIL (one gate defect, in red-authored test files; the implementation itself is correct).

## Checks
- git status --porcelain: clean before the report.
- make ci: stops at `forge-fmt` (`cd contracts && forge fmt --check`, exit 1). Diffs are only in
  `contracts/test/PhaseOracleCoverage.t.sol` and `contracts/test/RefVenueCoverage.t.sol`
  (long `abi.encodeWithSelector` line; `4_321`/`9_000`/`1_000e6`/`3_000e6`/`1_200e6` underscore literals that forge fmt rewrites).
  `contracts/src` is fmt-clean. `make -k ci` continued: gofmt, vet, lint, staticcheck, nofloat, traceability, forge-test (65 fork tests) OK.
  In one `make -k ci` run `TestNFR_09_SubmitDomainPathP99Under5msWith10000Queued` (a latency test, unrelated to this lane, no Go files changed vs stage6/coverage) failed under load; two later `make cover` runs passed (coverage 100% for domain/coverage). Treated as a load flake.
- STAGE=LC3-coverage-contracts make trace: OK, 2 of 2 IDs covered.
- scripts/gates/test_integrity.sh ff7209b HEAD: OK, no test file changed after the red commit.
- make mutation: not applicable (Solidity lane, no domain package; skipped per brief).
- forge test (non-fork): 224 passed, 0 failed (PhaseOracleCoverage 27, RefVenueCoverage 42, invariants 2, fuzz 257 runs, invariant 64 runs x 2048 calls). Fork suite via make forge-test: 65 passed.
- forge coverage --ir-minimum --no-match-path 'test/fork/*' (plain run fails in fork setUp without anvil):
  PhaseOracle.sol 100% lines/statements/branches/functions; RefVenue.sol 99.46% lines (183/184), 98.10% statements, 84.62% branches (22/26), 100% funcs.
- Frozen surfaces vs stage6/coverage: `git diff stage6/coverage --stat -- internal/domain/shared internal/domain/events internal/ports contracts/src/interfaces internal/domain/coverage` is empty. No Go files changed; ABI unchanged, so no abigen regeneration needed.
- `git diff stage6/coverage | grep nolint`: no matches.

## Requirement review
- FR-COV-07: `setCoverage` onlyOperator, reverts `ValidUntilNotInFuture(validUntil, now)` when `validUntil <= now`, stores, emits `CoverageSet(token, bps, validUntil, now)`. `coverageOf` returns 0 when `block.timestamp > validUntil` (default record validUntil 0 reads 0), value at `==`. Fail-safe direction correct; phase expiry untouched.
- FR-COV-08: `borrow` and `withdrawCollateral` call `_requireGatedHealth`: always `isHealthy` (lltvBoost) first, then if `coverageOf(collateral) < minCoverageBps` also require debt <= collateral value * lltvBase with the same rounding as `isHealthy` (debt rounded up, so protocol-favouring). Liquidation, `isHealthy`, settle-fill still use `lltv` (= lltvBoost). Zero-debt positions skip the base check, so full withdrawal is not blocked. Note: with `minCoverageBps == 0` the gate is always open (coverage 0 >= 0); matches the literal spec text.
- Tests cover base vs boost borrow, exact-minimum, expiry via vm.warp, liquidation threshold, fuzz, and both invariants.

## Defects
1. `make ci` red at forge-fmt because the red-authored test files are not forge-fmt formatted. The implementer may not modify them (test_integrity); the test author must reformat (`cd contracts && forge fmt test/PhaseOracleCoverage.t.sol test/RefVenueCoverage.t.sol`) in a red-fix commit, then rerun make ci.

No other defects found.

---

# Round 2 (verifier, HEAD af670ce)

Verdict: PASS.

- git status --porcelain: clean before this report.
- make ci: exit 0 (forge-fmt now clean; forge-test 65 fork tests passed).
- STAGE=LC3-coverage-contracts make trace: OK, 2 of 2 IDs covered.
- scripts/gates/test_integrity.sh: ff7209b..HEAD reports the two test files modified, because the range contains the test author's `red-fix: 565e55f` (formatting only: removal of underscore literals, one wrapped line; D-91 allows red-fix by a test author). ff7209b..02d21e4 (implementation) OK, 565e55f..HEAD OK. contracts/src untouched after 02d21e4.
- forge fmt --check: clean. forge test (non-fork): 224 passed, 0 failed.
- forge coverage --ir-minimum --no-match-path 'test/fork/*': PhaseOracle.sol 100% lines/statements/branches/funcs; RefVenue.sol 99.46% lines (183/184), 98.10% statements, 84.62% branches, 100% funcs.
- make mutation: not applicable (Solidity lane, skipped per brief).
- Frozen surfaces: this branch is behind stage6/coverage (LC1 merged there since), so compared against the merge-base 32fd65a: no diff in internal/domain/shared, events, ports, contracts/src/interfaces, internal/domain/coverage. ABI unchanged. No `nolint` added.
- Requirements re-read: FR-COV-07 and FR-COV-08 implemented as in round 1 (fail-safe expiry, base check after boost check, protocol-favouring rounding, zero-debt skip). Note: minCoverageBps == 0 leaves the gate always open (coverage 0 >= 0), matching the literal spec.

No defects. Merge of stage6/coverage into this branch is still needed before integration (it is behind).
