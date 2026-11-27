# Verification: LC1-coverage-domain (verifier, round 1)

Verdict: FAIL (one defect in a red-authored test; implementation judged correct).

## Checks
- git status --porcelain at start: clean. stage6/coverage is an ancestor of HEAD.
- make ci: FAIL at `make test` (go test -race ./...): internal/domain/coverage
  `TestD106_TargetNotBelowOneMinusDiscountIsInvalid`: `{lltv:9900 d:100 tb:500}: err = <nil>, want ErrInvalidValue`.
  All other packages pass. `make cover` fails for the same reason; other packages meet 90%.
- make fmt-check vet lint staticcheck arch nofloat gates-selftest: all exit 0. forge-fmt, forge-test: 65 passed (no Solidity in this lane).
- STAGE=LC1-coverage-domain make trace: OK, 4 of 4 IDs covered.
- test_integrity.sh 8e3e2be HEAD: OK (coverage_invariant_test.go added, allowed).
- Frozen surfaces vs stage6/coverage (shared, events, ports, contracts/src/interfaces): no diff. Exported API of internal/domain/coverage unchanged (diff is body-only in coverage.go; freeze_test.go removal was in the red commit). No `nolint` in the diff.
- Coverage of internal/domain/coverage with the failing test present: 98.2%.
- make mutation on the package cannot run on HEAD (gremlins aborts: coverage gathering fails because the suite is red).
  Informational run on an archive copy in the scratchpad with only the bad row deleted: 45 killed, 0 lived, 0 not covered, efficacy 100%.

## Requirement review
Read coverage.go against FR-COV-01..04, D-106, D-107:
- Stress price Reference x (10000-drop)/10000 uses big.Int Quo (rounds down); zero price rejected.
- Liquidatable-only: debt*10000 <= lltv*value returns 0 (strict > lltv), as D-107(a).
- Underwater (debt >= value) returns full collateral. Otherwise qty = (1e4 D - T V)/((1e4-d-T) p) via ceilDiv (rounds up), proceeds cap ceil(1e4 D/(p(1e4-d))), cap at collateral.
- T <= 0 or T >= 10000-d is ErrInvalidValue, also for healthy positions.
- Ratio floored; sale 0 or overflow of MaxBP gives MaxBP. No float64; imports shared only.

## Defects
1. Red-authored test defect (test author must fix; implementer correctly did not edit): in `TestD106_TargetNotBelowOneMinusDiscountIsInvalid` (coverage_test.go ~line 485) the case `{9900, 100, 500}` is in the invalid-cases loop although its own comment says it is a valid control (T = 9400 < 9900 = 10000-d). Remove that row (it may move to the control). Implementer recorded this as PROVISIONAL D-112. Until then `make ci` is red and `make mutation` cannot run.

## Re-verify after fix
make ci, make mutation on ./internal/domain/coverage, test_integrity from the red-fix commit.

---

# Verification: LC1-coverage-domain (verifier, round 2)

Verdict: PASS.

## Checks (HEAD 18264e9 plus this report)
- git status --porcelain at start: clean.
- make ci: exit 0. internal/domain/coverage 98.2% statements (gate 90%); all 15 packages with statements >= 90%. fmt-check, vet, lint, staticcheck, arch, nofloat, gates-selftest, forge-fmt, forge-test (65 passed; no Solidity in this lane) all green.
- STAGE=LC1-coverage-domain make trace: OK, 4 of 4 IDs covered.
- test_integrity.sh: 8e3e2be..3ffbfe2 (red to implementation) OK, no test file changed; c6064c3..3ffbfe2 OK; 18264e9..HEAD OK. 8e3e2be..HEAD reports coverage_test.go modified, and only by commit 18264e9 `red-fix:` (authored as a test-author fix per D-91; the diff is the single bad row {9900,100,500} replaced by {9900,100,0} plus the control the row's own comment described). The implementer never touched a test file. Allowed addition: coverage_invariant_test.go.
- make mutation on ./internal/domain/coverage (scripts/gates/mutation.sh, workers 2): killed 45, lived 0, not covered 0, timed out 0; efficacy 100%, mutator coverage 100%.
- Frozen surfaces vs stage6/coverage (shared, events, ports, contracts/src/interfaces): no diff. Exported API of internal/domain/coverage unchanged (coverage.go diff is body-only). No `nolint` added in code (the only grep hit is this report's own prose).
- Implementation unchanged since round 1, where it was read against FR-COV-01..04 and D-106/D-107 (stress price rounds down, liquidatable-only strict, quantity rounds up, capped at collateral, proceeds capped at debt, T <= 0 or T >= 1-d is ErrInvalidValue, ratio floored, MaxBP ceiling). The corrected test now agrees with D-106 and D-112.

## Notes (non-blocking)
- Rapid `.fail` files for the red-phase property tests are committed under internal/domain/coverage/testdata/rapid (8 files). Other lanes also have committed .fail files, so this follows precedent, but rapid replays them as regression seeds; they pass now.

## Defects
None.
