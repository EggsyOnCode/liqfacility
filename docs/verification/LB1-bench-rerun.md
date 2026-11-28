# LB1-bench-rerun verification (D-135 round)

Verifier: independent, at HEAD 311836d. Result: PASS.

## Gates (real results)
- `make ci`: exit 0 (go suite, forge 84 tests passed, gate self-tests ok).
- `STAGE=LB1-bench-rerun make trace`: OK, 4 of 4 IDs covered.
- `make trace-full`: OK, 117 of 117 IDs covered.
- `make bench` twice: both exit 0, report.md and required_capacity.csv identical (cmp), stdout identical. `git status --porcelain` clean after the run, so the committed report and CSV equal the regenerated ones.
- `scripts/gates/test_integrity.sh 3aacbce HEAD` and `139f9b0 HEAD` report existing test files changed. Every change is explained: d353bf2 (second `red:` commit, 51 additions only, no deletions), fd2e138 (`red-fix:` format-string escape in a Fatalf) and 133e868 (`red-fix:` worked-example test moved from the 2499 bp venue cap / 63.7585% to d = 1000 bp / 76.5000%, reason stated in the message). From 139f9b0 the only change is the 133e868 red-fix in report_d130_test.go. Red-fix commits are allowed (D-91). No test was deleted, no assertion weakened beyond the D-135 wording.

## Hand recomputation
- Worked example, L=80%, T=75%, x=15%, d=1000 bp: post-drop LTV 80/85 = 94.1176% >= 1-d = 90%, full sale, proceeds 0.85 x 0.90 = 76.5000%, 3.5000% short of the debt. Matches the report. d=500: 0.1625 / 0.210526 = 77.1875%, quantity 95.5883%. L=70% at d=1000: 0.0625/0.166667 = 37.5%, quantity 0.375/0.765 = 49.0196%, report 49.0197% (rounded up).
- Calibrated drop TSLA: 341.00/374.01 -> gap -8.8260% (88260 ppm), x1.5 = 132390 ppm = 1323.9 bp, rounded up 1324 bp. Matches (data in the weeknight TSLA 2026-07-22 section).
- Analytic required capacity, LLTV 60%, 15%, d=1000: T=55%, 5 buckets at LTV 50, 52.5, 55, 57.5, 60%; q=(L-0.4675)/0.2975 gives 0, 19.33, 27.73, 36.13, 44.54%, mean 25.55%, report 2555 bp.
- 1-d lines 98, 97, 95, 90%; drop from 85% to the 90% line = 1-0.85/0.9 = 5.56% -> 556 bp; to the 98% line 1327 bp. Matches.

## Code reading
- D-130 (1) gate-opened rule and "not achievable: coverage gate never opened" (render_grid.go), (2) capacity levels 75/100/150 labelled capital-heavy, (3) formula and method, (4) per-asset calibration x1.5, floor 500, round up, (5) required-capacity table with marks, (6) analytic vs simulated series + CSV, (7) 1-d line; interpretations (a)-(e) present. D-135: `backtest.stress_discount_cap_bp` default 1000, validated 1..10000, clipped by D-106 via runner.MarketDiscountCapBP, used for the coverage stress sale and the analytic series; worst-case sensitivity tables labelled "worst case (cap at its D-106 maximum)"; method section updated, one sentence explains why the series agree (same bucketed book). The series now differ by 0 to 49 bp at the benchmark cap, and the worst-case table shows 0 everywhere.
- Headline cost gate: Evaluate uses CostTotals (D's cells) for borrower cost and Totals (D+coverage) for bad debt and P&L. Correct.
- Production default `liquidation.default_discount_cap_bp` unchanged (5000, asserted by a test; no diff in internal/config on that key).
- Frozen surfaces: `git diff stage6/coverage HEAD` over internal/domain/shared, events, ports, contracts/src/interfaces, internal/domain/coverage is empty.
- No `nolint` directive added (no added lines in the diff against 3aacbce or stage6/coverage).

## Section 6 results observed
Required capacity: 70% boost 75% (calibrated) / 50% (15%); 75% boost 100% / 75%; 80% and 85% not achievable. Gate-only worst case (cap at its D-106 maximum): 100% in every cell except 70% boost at benchmark cap.

## Issues
None blocking. Note: the 3aacbce-based integrity run is not clean by construction (second red commit and two red-fixes), which D-91 permits.
