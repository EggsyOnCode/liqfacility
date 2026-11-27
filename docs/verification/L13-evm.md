# Verification: L13-evm (verifier round 1)

Result: FAIL. HEAD db21e49.

- git status --porcelain: clean at start.
- make ci: FAILS at `lint` (golangci-lint). Later gates did not run.
  - errcheck (unchecked type assertions): evmtest/anvil.go:155, contract.go:171, facility.go:173,202,230,250,251; chain_test.go:23 and venue_test.go:86 (red-authored test files).
  - forbidigo time.Now in evmtest/anvil.go:159,160 (SRS 6.4, D-06).
- make test (go test -race ./...): internal/adapters/evm FAILS (4 tests):
  - TestFR_VEN_04_Scenario03SevereShockOnAnvilMatchesTheInMemoryRun: nil pointer panic (helpers_test.go:180), 46.8s.
  - TestI7_FillsConserveUSDCAndTokensAcrossAllHoldersOnChain: settle fails with InsufficientLockedBalance.
  - TestNFR_02_TheEvmSettlementIsDeterministicForTheSameOperations: same InsufficientLockedBalance.
  - TestD25_QueueMarksAreWrittenToTheRefVenueAndClearedFromIt: evmtest Big() helper cannot read uint64 queuedUntil ("returned uint64, want *big.Int").
- STAGE=L13-evm make trace: OK (4 of 4 IDs).
- test_integrity 15d436f..HEAD: OK (no test file changed).
- Frozen packages (domain/shared, domain/events, ports, app, contracts/src/interfaces) vs main: no diff. main is an ancestor of HEAD.
- Mutation: skipped; lane adds no internal/domain code.
- Exit criterion (scenarios 2,3,4 on Anvil): scenario 03 fails; not demonstrated.

## Round 2 verification (HEAD aa3884a): FAIL

- git status --porcelain: clean.
- make ci: FAIL at `make test`. internal/adapters/evm: TestI7_FillsConserveUSDCAndTokensAcrossAllHoldersOnChain and TestNFR_02_TheEvmSettlementIsDeterministicForTheSameOperations fail deterministically (3/3 reruns with -race, correct go1.24.6): `insufficient escrow: contract error InsufficientLockedBalance`.
  Cause: ready() locks 5000 USDC (lock c-1), but the tests settle fills of 970 + 4949 (+24.875) = 5919+ USDC against that single lock. FacilityEscrow.settleFill correctly reverts (FacilityEscrow.sol:163, remaining < usdcAmount). The defect is in the red-authored tests (fill proceeds exceed the lock), not in the adapter.
- Remaining ci targets run individually: fmt-check, vet, lint, staticcheck, cover (all >= 90%), arch, nofloat, gates-selftest, forge-fmt, forge-test (153 passed): all OK.
- STAGE=L13-evm make trace: OK (4 of 4 IDs).
- test_integrity 15d436f..HEAD: reports chain_test.go and venue_test.go modified; these are the test author's own red-fix commit 6a5d9dd (only unchecked type-assertion fixes). 6a5d9dd..HEAD: OK, no test file changed by the implementer.
- Mutation: skipped, no internal/domain code in this lane.
- Frozen packages (domain/shared, domain/events, ports, app interfaces, contracts/src/interfaces): no diff vs main.
- Not verified further because the suite is red; golden scenario results were not separately re-run beyond what the failing package run showed.

Required fix (test author, red-fix): lower the fill proceeds, or lock >= 5943.875 USDC, in ready()/the two tests so total settled <= locked.

## Round 3 (verifier): PASS

- Worktree clean at HEAD d41b7e1 before the report (git status --porcelain empty).
- `make ci`: exit 0 (fmt, vet, lint, staticcheck, race tests incl. evm and watcher against Anvil, coverage, arch, trace, nofloat, gates-selftest, forge fmt, forge test 153/153). No skips.
- `STAGE=L13-evm make trace`: 4 of 4 IDs covered (FR-LIQ-15, FR-VEN-04, FR-VEN-05, NFR-02).
- `test_integrity.sh 15d436f HEAD`: reports chain_test.go, settlement_test.go, venue_test.go as modified. All changes come from the two `red-fix:` commits (6a5d9dd, d41b7e1), which D-91 allows. Diffs reviewed: type-assertion guards (lint) and lock/fill amounts corrected so draws fit the 5000 USDC lock (D-55). No assertion weakened. No implementer edit of a red test.
- Re-ran evm and watcher packages with -v: 84 passes, 0 fail, 0 skip. The shared Settlement and VenueGateway port suites pass against the evm adapters. Scenarios 2, 3, 4 on Anvil equal the in-memory report and satisfy on-chain I7. The Anvil determinism run passes.
- Code review: routing by venue ID through a registered Route (refRoute for RefVenue; Morpho slot left for M9); Lookup by fill ID before retry (D-23); watcher acts at head >= B+N (default 10), saves a file cursor atomically, holds the cursor on error or Settling, and cancels with LiquidatedElsewhere; no time.Now, float64 or nolint outside tests and bindings. go-ethereum pinned at v1.15.11, matching abigen.
- Frozen packages (shared, events, ports, app interfaces, contracts/src/interfaces): no diff vs main.
- Mutation: skipped, the lane adds no internal/domain code.
- Note (not a defect): watcher_test.go uses time.Now() for a polling deadline in a test file.
