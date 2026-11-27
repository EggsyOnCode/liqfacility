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
