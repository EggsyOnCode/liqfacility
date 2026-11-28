# Verification: LB2-publication (D-140)

Verifier: independent. Base stage6/coverage (b18b261); head 78d9e19.

## Results (real runs)

| Check | Result |
| --- | --- |
| make ci | exit 0 (no skipped suites; "0 skipped" in forge output) |
| make trace-full | exit 0, 117 of 117 IDs covered |
| make backtest-determinism | identical |
| gofmt -l internal cmd | empty |
| make bench twice + cmp | exit 0 both; report.md and required_capacity.csv byte-identical between runs and equal to the committed files (git status clean after regeneration) |
| Frozen surfaces vs stage6/coverage (domain/shared, domain/events, ports, contracts/src/interfaces, domain/coverage) | no diff |
| nolint added | none in the diff |
| scripts/gates/test_integrity.sh | FAIL, see issue 1 |

## Holiday diagnosis: confirmed
- Reproduced at b18b261 (detached worktree, only the new runner/d140_test.go copied in): TestD140_FacilityFillsOnHolidayClosures fails, "commitment was not posted" for TSLA/NVDA/META on 2026-01-16 and 2026-07-02, and "liquidations were submitted but the facility made no fill" (TSLA/NVDA 01-16, META 01-16, NVDA 07-02). TestD140_EveryBenchmarkClosureFitsTheMaxWindow reports closures of 89h30m (including COIN/MSTR 2026-06-18, 07-02, 09-04) over the 72h MaxWindow. This matches the stated root cause (max_window 72h rejects the commitment; the driver skips refused actions silently).
- At HEAD both tests pass: commitments are posted and the facility fills on both closures.
- Generality: the fix is the config default (internal/config/config.go MaxWindow 120h) plus example config; no dates are hard-coded, and a test checks every closure in testdata/weekends and coin_mstr against the limit. It is a fixed bound sized to the NYSE calendar, not a computation from the calendar; a closure over 120h would be rejected again (none in the data).
- New golden 08_holiday_weekend (yaml + golden JSON) plus scenario_08_test.go covers it: 3 fills inside the closure, commitments span 89.5h. The golden review note correctly says no existing golden changed (git log shows none modified); no "golden: regenerate" commit was needed.

## Report items
- 2a: the "Highest LTV with zero bad debt" column and the highest-LLTV table are gone; grep finds only the method note (removed per D-140, saturates). Section 3 is now "Bad debt". OK.
- 2b: unverifiedGaps removed; data notes say the NVDA 2026-11-20 gap was verified (CEO reinstatement, upside, excluded). OK.
- 2c: top statement says real closures did NOT produce zero bad debt: 3 of 390 cells, all B blocked until open at lltvBoost 85% (51750.26 USD at 0.5x, 1x, 2x). Section 3's real-closure table shows exactly those three nonzero cells and all other rows zero, so the statement matches the data. This differs from the user's expected "zero for all"; it is the honest computed result. The statement that the required-capacity table is a stress result is present.
- 2d: discount sweep table present (200/300/500: D fills 262, cost per $ repaid, provider P&L at 0/50/150 bp); text confirms 8610 facility runs, 2870 per discount.
- 2e: executive summary is 21 non-blank lines (<= 25), has cost per $ repaid, weekend and weeknight USD-h per strategy, the required-capacity table, and the formula (L - T(1-x)) / (1 - T/(1-d)) with a reading line. D weekend exposure is now 0.00 (it was dominated by the holiday closures), D weeknight 18968319.69.
- 2f: the "can only come from rounding" sentence is replaced by quantity rounding up and per-position LTVs vs the evenly spread book.

## Issues
1. test_integrity gate fails from the red commit. From f616555 it lists compose_test.go (red-fix 78d9e19, allowed) and report_{d130,lb1,}_test.go (modified by the second red commit 6c89ea5, test-author commit, acceptable). From 6c89ea5 it lists report_d140_test.go: commit 21aaf28 (an implementer/green commit, message "D-140, D-143: ...", not prefixed "red-fix:") edited the author's test TestD140_RealClosureBadDebtStatementIsComputedAndConsistent (section extraction via strings.Cut). The change is a test-parsing fix that does not weaken an assertion, but it violates the D-91 / rule 5 requirement that post-red test edits go through a "red-fix:" commit. Needs either a recorded red-fix justification in decisions.md or acceptance by the reviewer.
2. Minor: the max window is a fixed 120h default, not derived from the calendar (see Generality).

## Verdict
pass=false solely on issue 1 (process violation, content verified correct).
