# L14-morpho verification (round 2): PASS

HEAD e94d8b3 (red-fix: L14-morpho round 1), clean worktree (git status --porcelain empty before this report).

| Check | Result |
|---|---|
| make ci | PASS (exit 0): fmt, vet, lint, staticcheck, all Go packages, forge non-fork suites and the fork suite (65 passed, 0 failed, 0 skipped, incl. fuzz) |
| STAGE=L14-morpho make trace | OK, 6 of 6 IDs covered |
| test_integrity 25a457e..HEAD | reports contracts/test/fork/MorphoAdapter.t.sol and internal/adapters/evm/morpho_test.go modified; both changes are exactly the test author's `red-fix:` commit e94d8b3 (D-91 allows red-fix by a test author). Nothing touched them in the implementation commit 1c5ec0c (gate OK for 25a457e..1c5ec0c in round 1) |
| make mutation | skipped: lane has no internal/domain code (git diff main on internal/domain is empty) |
| Frozen packages vs main | no diff in internal/domain/shared, events, ports, app, contracts/src/interfaces |
| Forge coverage | not run (fork-state suite; fork tests ran in make ci) |

## Requirement review
- FR-MOR-01: scripts/fork/setup.sh, manifest (block 41751727, real Base Morpho and USDC addresses, LLTV 0.80, zero IRM, head timestamp 2026-02-05 before scenario start), committed dump; tests load it offline.
- FR-MOR-02: settleFill checks escrow caller, phase (Closed/Reopening only), borrower authorisation via Morpho isAuthorized; tests cover open, never-published, other asset, revoked, unauthorised.
- FR-MOR-03: trigger below LLTV enforced in constructor; BelowTrigger, DiscountAboveCap (cap <= 1 - LLTV enforced in constructor), WouldWorsenHealth using exact integer ratio; fill-time check on the oracle price; underwater and debt-clearing fills skip the ratio per D-27/D-28.
- FR-MOR-04: forge tests for above-LLTV open liquidation, no blocking of withdrawals/borrow, partly/fully liquidated elsewhere; Go watcher tests cancel with LiquidatedElsewhere after N confirmations, ignore other markets and the adapter's own liquidations; README Morpho section present.
- FR-MOR-05: abigen bindings, Settlement built-in route for Morpho venue IDs, VenueGateway reads/publishes phases, queue marks are no-ops; scenario 02 test on the fork matches the in-memory outcome.
- FR-MOR-06: only setup.sh uses the network (test asserts it); two loads give the same state; anvil missing fails (no Skip calls in evm package).
- Fill-ID dedupe (D-23) and floor (D-28) are enforced by FacilityEscrow and tested through the adapter path; USDC repaid <= debt (excess returned in USDC); no USDC or collateral retained.

## Non-blocking notes
1. Spec narrowing not recorded as a decision: Morpho cannot release collateral of an above-LLTV position below its liquidation incentive, so an underwater Morpho fill below that price reverts (FillBelowLiquidationPrice). README and PROVISIONAL D-L14-03 state it, and the red-fix tests now pin it, but BLOCKED D-L14-04 in docs/decisions.md has no resolution line and D-27's "underwater fill allowed to cap loss" is narrowed for the Morpho venue. The orchestrator should record the decision and mark D-L14-04 resolved.
2. Fuzz test relies on several vm.assume bands, which reduces its coverage near LLTV and the health boundary; deterministic tests cover those edges.
