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
