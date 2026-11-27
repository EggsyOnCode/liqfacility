# LC5-coverage-morpho verification (verifier, round 1)

Verdict: FAIL (make ci red; 10 owned FR-COV-10 tests fail). Cause is a missing dependency on other lanes, not a lane defect.

## Checks
- git status --porcelain: clean at start.
- make ci: FAIL. internal/adapters/evm: TestFR_COV_10_AMorphoFillSettlesWhileCoveragePublishedIsZero, ...BelowAnyMinimum, ...AfterCoverageExpired, ...PublishingCoverageForAMorphoAssetDoesNotChangeAFillsOutcome fail with "evm: PublishCoverage unimplemented" (the VenueGateway stub at internal/adapters/evm/venue.go, left by the freeze for lane LC4).
- forge (scripts/fork/forge-test.sh): 6 of 18 MorphoCoverageTest tests fail with Unimplemented() (testFuzz_FR_COV_10_CoverageNeverChangesAFillsOutcome, AdapterNeverCallsCoverageOf, AdapterNeverWritesCoverage, FillSettlesAfterCoverageExpired, FillSettlesWhileCoverageIsFarBelowAnyMinimum, FillSettlesWhileCoverageIsZero). They call the RefVenue coverage entry points that LC3 implements. The 12 D-106/D-93 tests pass. All other suites pass (153 non-fork tests).
- STAGE=LC5-coverage-morpho make trace: OK (1 of 1 IDs).
- test_integrity.sh 6e58820 HEAD: OK, no test file changed.
- Frozen surfaces vs stage6/coverage (shared, events, ports, contracts/src/interfaces, domain/coverage): no diff. No nolint added.
- make mutation: not run, the lane has no domain package. forge coverage was not usable as a gate here because the failing tests abort the run.
- Lane diff vs stage6/coverage is README.md (+8) and the red tests only. README states LLTV fixed per market and not gateable, coverage informational, gate only on RefVenue: matches FR-COV-10.

## Open
- The FR-COV-10 tests cannot go green until LC3 and LC4 land on stage6/coverage. Re-verify after merging them (they are the same tests; no lane change is expected).
- Red-test note (not a defect): MorphoCoverage.t.sol mirrors the Go sizing formula in Solidity integers rather than calling the Go sizing. D-106 is therefore checked as a formula copy, with the Go side covered elsewhere.
