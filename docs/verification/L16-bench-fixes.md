# Verification: L16-bench-fixes (verifier round 1) - FAIL

Committed HEAD e6439e4, clean worktree at start.

| Check | Result |
|---|---|
| git status --porcelain | clean |
| make ci | FAIL at `lint` (errcheck `f.Close` at internal/backtest/runner/l16_test.go:508, red-authored) |
| make staticcheck, cover (14 pkgs >= 90%), arch, nofloat, gates-selftest | OK |
| make test | FAIL: runner (TestFR_BT_01, _02, _03 x3, _04) and scenario (TestScenario_02..07) |
| STAGE=L16-bench-fixes make trace | OK 9 of 9 |
| make trace-full | OK 102 of 102 |
| test_integrity.sh 33dd617 HEAD | OK (no test file changed after the red commit) |
| mutation, internal/domain/liquidation, workers 2 | efficacy 100% (151 killed, 0 lived, 22 not covered, all in restore.go validate and edge branches) |
| Frozen packages vs main | unchanged (domain/shared, events, ports, app interfaces, contracts interfaces) |

## Defects
1. Lint gate red: unchecked `f.Close` in red-authored l16_test.go:508 (test defect; implementer may not edit it).
2. Test conflicts the implementer recorded in docs/decisions.md ("TEST CONFLICT") were never resolved by a red-fix commit, so `make test` is red: TestFR_BT_01/02/03(Moderate, Severe, Real)/04 and TestScenario_02..07 still assert pre-D-95 or pre-D-97 values (for example scenario 07 expects quantity 30, gets 27.89; FR_BT_04 pins metrics keys without fill_volume_usd while TestD97 requires it). The goldens were regenerated, yet the scenario tests hard-code values that no longer hold, so the golden regeneration is not backed by updated tests.
3. docs/verification/L16-bench-fixes.md did not exist before this report, so the per-golden explanation required for D-95 was not provided by the implementer.

Behavioural review of D-94..D-99 was not completed because the gates above fail; the lane should be re-verified after a red-fix commit.
