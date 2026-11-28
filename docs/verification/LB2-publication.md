# Verification: LB2-publication (D-140), round 2

Verifier: independent. Base stage6/coverage (b18b261); head 8cdaa3e (this report is the only file added by the verifier).

## Results (real runs)

| Check | Result |
| --- | --- |
| make ci | exit 0; no skipped suites ("0 skipped" in every forge/go summary) |
| make trace-full | 117 of 117 IDs covered |
| make backtest-determinism | identical |
| gofmt -l internal cmd; forge fmt --check | empty / clean |
| make bench twice + cmp | exit 0 both; report.md and required_capacity.csv identical between runs and to the committed files (git status clean) |
| Frozen surfaces vs stage6/coverage (domain/shared, domain/events, ports, app, contracts/src/interfaces, domain/coverage) | no diff |
| nolint added | none |
| test_integrity.sh f616555..HEAD | FAIL (see issue 1) |
| test_integrity.sh 2c4ceea..HEAD (last red commit) | OK |

## Holiday diagnosis: confirmed independently
- At b18b261 (detached worktree, only runner/d140_test.go copied in) TestD140_FacilityFillsOnHolidayClosures fails: "the full-closure commitment was not posted" and "N liquidations were submitted but the facility made no fill" for TSLA/NVDA/META on 2026-01-16 (and 2026-07-02); TestD140_EveryBenchmarkClosureFitsTheMaxWindow reports 89h30m closures against the 72h max window, for 8 holiday weekends, not 2.
- At HEAD both pass, plus TestD140_CommitmentWindowBeyondMaxFailsTheRunLoudly and TestD140_Scenario_08_HolidayWeekend. The facility fills on both closures.
- Root cause matches the decisions note: config default max_window 72h (internal/config/config.go) rejected the 89.5h commitment and the driver skipped the refusal silently.
- Generality: the fix is a config default (120h) with no hard-coded dates; a test checks every closure of testdata/weekends and coin_mstr against it, and an over-long window now fails the run loudly (actions.go, D-144). It is a fixed bound sized to the calendar (longest closure in data 89.5h), not computed from it. Acceptable, noted.
- New golden 08_holiday_weekend (yaml + golden JSON) and scenario_08_test.go cover it (3 fills in the closure, commitment spans 89.5h). docs/review/golden-d140.md correctly states no existing golden changed (git diff of testdata/scenarios shows only the two added 08 files), so no "golden: regenerate" commit was needed.

## Report items (docs/benchmark/report.md)
- 2a: the "highest LTV with zero bad debt" column and table are gone; only a method note (removed per D-140, saturates, FR-BT-03 still computed) remains. Section 3 is "Bad debt".
- 2b: unverifiedGaps removed; data notes say NVDA 2026-11-20 was verified (CEO reinstatement, upside, excluded from downside stress).
- 2c: top statement says real closures did NOT produce zero bad debt: 3 of 390 cells, all B blocked until open at lltvBoost 85% (51750.26 USD at 0.5x, 1x, 2x). Section 3's real-closure table shows exactly those three nonzero cells; 390 = 75 baseline + 105 D + 210 D+coverage cells, consistent. This is the honest computed result and differs from the user's expectation of zero. The required-capacity table is stated as a stress result.
- 2d: discount sweep table (200/300/500: D fills 262, cost per $ repaid, P&L at 0/50/150 bp); text confirms 8610 runs, 2870 per discount.
- 2e: executive summary is 19 non-blank lines; has cost per $ repaid, weekend and weeknight USD-h per strategy, the required-capacity table, the formula (L - T(1-x)) / (1 - T/(1-d)) and a reading line. D weekends 0.00 USD-h (was dominated by the holiday closures), D weeknights 18968319.69.
- 2f: "can only come from rounding" replaced by quantity rounding up and per-position LTVs vs the evenly spread book.

## Issues
1. D-91 / rule 5 process violation, content correct. test_integrity from 6c89ea5 lists internal/backtest/report/report_d140_test.go: commit 21aaf28 (implementer, prefix "D-140, D-143:", not "red-fix:") changed the section extraction in TestD140_RealClosureBadDebtStatementIsComputedAndConsistent. I read the diff: it swaps section(...) for strings.Cut on two markers; the same all-zero check over the same rows still runs, so no assertion is weakened. The author recorded it in D-144(b) and added an empty "red-fix:" commit (8cdaa3e) afterwards, which does not change the fact that the edit was made outside a red-fix commit by a non-test-author. The gate still fails mechanically for this file and needs reviewer acceptance (or a test-author re-review) to close. The other listed files (report_{d130,lb1,}_test.go in 6c89ea5, compose_test.go in 78d9e19) are allowed red/red-fix commits.
2. Minor: max window is a fixed 120h default (see Generality); mitigated by the loud failure.

## Verdict
pass=false solely on issue 1 (process, not correctness). All other checks hold.

## Integration note: test-integrity finding resolved

At the reviewer's request the lane history was rewritten before merge, so 21aaf28's test edit is now a test-author commit, e2d93ae (`red-fix:`), placed directly after red 6c89ea5. The implementer commits were replayed unchanged: 09147e6, 2dff104, daf368f, 8bacf39, 4218c1b and f6a0633. The empty record commit 8cdaa3e was dropped. Apart from this file and D-144(b), the tree is identical to the old head ad4b843. The old history is on `lane/LB2-publication-pre-rewrite`.
