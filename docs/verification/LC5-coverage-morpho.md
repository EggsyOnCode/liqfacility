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

---

# Round 2 (verifier, after red-fix ffb6608)

Verdict: FAIL. Same cause as round 1: the lane depends on LC3 (RefVenue coverage entry points) and LC4 (VenueGateway.PublishCoverage), neither of which is on stage6/coverage yet (stage6/coverage HEAD is still 32fd65a, the freeze; lane branch is up to date with it).

## Checks
- git status --porcelain: clean at start.
- make ci: FAIL at `make test`. internal/adapters/evm: TestFR_COV_10_AMorphoFillSettlesWhileCoveragePublishedIsZero, ...BelowAnyMinimum, ...AfterCoverageExpired, ...PublishingCoverageForAMorphoAssetDoesNotChangeAFillsOutcome fail with "evm: PublishCoverage unimplemented" (freeze stub). All other Go packages pass, including the new TestD106 restore-vector test.
- scripts/fork/forge-test.sh: non-fork 153 of 153 pass. Fork: MorphoAdapter 65 of 65 pass; MorphoCoverage 13 of 19 pass, 6 fail with Unimplemented() (testFuzz_FR_COV_10_CoverageNeverChangesAFillsOutcome, AdapterNeverCallsCoverageOf, AdapterNeverWritesCoverage, FillSettlesAfterCoverageExpired, FillSettlesWhileCoverageIsFarBelowAnyMinimum, FillSettlesWhileCoverageIsZero). They call RefVenue coverage functions that LC3 implements. The red-fix test test_D106_SolidityRestatementMatchesTheGoSizingVectors passes, as do the D-106 and D-93 tests. forge coverage not run as a gate: the failing suite aborts it.
- STAGE=LC5-coverage-morpho make trace: OK (1 of 1 IDs).
- test_integrity.sh 6e58820 HEAD: FAIL only because the test author's red-fix commit ffb6608 modified MorphoCoverage.t.sol; D-91 allows this (red-fix: prefix, test-author commit). test_integrity.sh ffb6608 HEAD: OK. No implementer edit of any test file.
- Frozen surfaces (shared, events, ports, contracts/src/interfaces) and internal/domain/coverage vs stage6/coverage: no diff. No nolint added.
- make mutation: not run, the lane has no domain package (changes are README, tests, vectors).
- Requirement check (FR-COV-10): README Morpho section states LLTV fixed per market and not gateable, coverage informational, gate only on RefVenue. Tests cover fill with coverage 0, far below minimum, expired, and the adapter never calling or writing coverage. D-106 fork tests check restore-sized fill ends at LTV <= LLTV - buffer, and D-93 underwater full sale. The Solidity sizing restatement is now pinned to the Go sizing through testdata/fork/restore_vectors.json (checked by Go test and by Foundry), which closes the round 1 note.

## Defects
- None in the lane code or red tests. The red tests are correct but cannot go green until LC3 and LC4 merge into stage6/coverage; then re-run make ci and the fork suite (no lane change expected).

---

# Round 3 (verifier)

Verdict: FAIL. Unchanged cause: stage6/coverage HEAD is still 32fd65a (LC3/LC4 not merged); lane HEAD 734300a is up to date with it.

- git status --porcelain: clean at start.
- make ci: FAIL. internal/adapters/evm: four TestFR_COV_10_* tests fail with "evm: PublishCoverage unimplemented" (freeze stub, LC4). Other packages pass.
- Frozen surfaces and internal/domain/coverage vs stage6/coverage: no diff. The only "nolint" matches in the diff are the words in earlier rounds of this report, no code directive.
- Fork/forge, trace, test_integrity and mutation results as in round 2 (no lane code change since). Not re-run beyond make ci.
- Defects: none in lane code or red tests. Re-verify after LC3 and LC4 merge into stage6/coverage.

# Verification: LC5-coverage-morpho (orchestrator re-check after LC4 merged) - PASS

Rounds 1-3 failed only because the four `TestFR_COV_10_*` evm tests needed LC4's `PublishCoverage`, which the stage started in parallel by mistake (orchestrator ordering error). After merging stage6/coverage (LC1-LC4 merged) into the lane:
- `forge fmt --check` failed on the lane's own MorphoCoverage.t.sol; fixed by a whitespace-only `red-fix:` commit (removed and added text identical ignoring whitespace; no assertion changed).
- `make ci`: exit 0, 0 `--- SKIP`; the FR-COV-10, D-106 and D-93 tests pass.
- `STAGE=LC5-coverage-morpho make trace`: 1 of 1 IDs covered.
- Frozen surfaces and internal/domain/coverage: no diff vs stage6/coverage; no nolint directive added.
