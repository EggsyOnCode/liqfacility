# Verification: L16-bench-fixes (implementer round) - NOT GREEN, test conflicts

Red commit 33dd617, implementation commit 1c47778, golden commit and report commit follow it. This file records what actually ran. Decisions D-94..D-99 and the PROVISIONAL D-100..D-105 and TEST CONFLICT entries are in docs/decisions.md.

## What ran

- `gofmt -l cmd internal`, `go vet ./...`, `staticcheck ./...`: clean.
- `make lint`: one finding, in a test file the implementer may not edit: `internal/backtest/runner/l16_test.go:508` (`defer f.Close()` without a checked error, errcheck). Needs the test author.
- `make nofloat`: OK. `make arch`: OK.
- `STAGE=L16-bench-fixes make trace`: OK, 9 of 9 IDs. `make trace-full`: OK, 102 of 102 IDs.
- `make cover` (race, domain and app): OK, 14 packages at or above 90%; `internal/domain/liquidation` 95.0%, `internal/app/liquidation` 94.2%, `internal/app/facility` 100%.
- `scripts/gates/mutation.sh ./internal/domain/liquidation`: killed 151, lived 0, not covered 22, efficacy 100.00% (threshold 80%).
- `go test -race ./internal/backtest/... ./cmd/liqctl/...`: report 75 s and liqctl 80 s per package (one Generate is about 7 s without -race: the report computes its closures on up to GOMAXPROCS goroutines, each writing its own slot, so the output does not depend on scheduling).
- `make bench` twice: byte-identical, equal to the committed docs/benchmark/report.md.
- Frozen packages (`internal/domain/shared`, `internal/domain/events`, `internal/ports`, the `internal/app` service interfaces, `contracts/src/interfaces`): unchanged vs main. The additive changes under D-95 are listed in docs/decisions.md.
- No test file was modified or deleted by the implementer (`scripts/gates/test_integrity.sh 33dd617 HEAD` lists none).

## Tests that fail and cannot pass (test conflicts, tests not edited)

`make ci` is red on these, none of them an implementation defect; each asserts something the amendments make impossible. They are also recorded under TEST CONFLICT in docs/decisions.md. The test author needs a red-fix commit.

1. Pre-D-95 outcomes. `internal/scenario` `TestScenario_02_ModerateShock`, `TestScenario_03_SevereShock`, `TestScenario_04_ThinAuction`, `TestScenario_05_Cures`, `TestScenario_06_TradingHalt`, `TestScenario_07_StalePrice`; `internal/backtest/runner` `TestFR_BT_01_RunsTheProductionServices`, `TestFR_BT_03_FacilityMetricsModerateShock`, `TestFR_BT_03_FacilityMetricsSevereShock`, `TestFR_BT_03_RealWeekendMetricsAreCoherent`. Example: scenario 02 has a position of 40 tokens and debt 3000 at LLTV 80%; at the reference price 92 its LTV is 81.5%, so FR-LIQ-16 sells 11.857707509881422925 tokens (target 75%) instead of the 30 requested, and `TestD97_FacilityPositionRowsOfTheModerateShock` in this lane already pins that. A side effect the test author should redesign: with restore sizing the commitments always cover the requests, so scenarios 03 and 04 and the real NVDA 2026-11-06 run no longer queue or reach an auction; end-to-end auction coverage through the scenarios is gone until the positions are made larger or underwater.
2. `internal/backtest/runner` `TestFR_BT_04_JSONIsCanonical` pins the exact `metrics` keys without `fill_volume_usd`; `TestD97_JSONAndMarkdownReportFillVolumeInUSD` requires that key. Both cannot hold.
3. `internal/backtest/runner` `TestFR_BT_02_BuildOptionsChangeTheScenario` asserts floor(T x 5000 / 10000) == 2 x floor(T x 2500 / 10000), true only when the summed token total T is 0 or 1 modulo 4. With the single round-up rule of D-94, T for NVDA 2026-11-06 is 2 or 3 modulo 4: the commitment is 34826.403771967423917705 against twice 17413.201885983711958852.
4. `make lint` (above): `l16_test.go:508`.

`TestFR_BL_06_NewRunnerBenchWritesTheReport` and `TestFR_BL_06_CommittedReportEqualsGeneratedReport` pass once the report commit is in.

## Golden regeneration (D-95)

`LIQ_UPDATE_GOLDEN=1 go test ./internal/scenario -run TestScenario_Golden_Reports`, the existing generator, in its own commit `golden: regenerate for D-95`. `01_quiet_weekend.golden.json` is unchanged. Every difference follows from the fill sizing: smaller fills, fewer or different requests, and the `ReservationReleased` events (reason `debt_capped`) that return the unused part of each reservation to the capacity book. No code path other than FR-LIQ-16 changed these files.

- 02_moderate_shock: s1, s2, s3 each fill 11.857707509881422925 tokens (was 30) at 89.24; proceeds 1058.181818 each (was 2677.2); three `ReservationReleased` events of 18.142292490118577075; provider A total 96825.454546 (was 91968.4). Position 40 tokens, debt 3000, LLTV 80%, reference 92, target 75%.
- 03_severe_shock: positions of 80 tokens, debt 5000, LLTV 75%, reference 80, target 70%. Fills are 24.074074074074074075 tokens (s1, s2, commitment A at 3%) and 26 (s3, s4, s5, at 5%) against 60 requested; no queue, no auction, no `s4/c1`; peak queue TSLAx 0 (was 2); the later actions that referenced `s4/c1` now get a 404 `not_found` in the API log; provider B total 98012.740741 (was 92400).
- 04_thin_auction: same positions and sizing; s1..s5 each filled from commitments (24.07 and 26 tokens), no auction and no returned-to-venue request (was `s4/c1` auctioned, `s5/c1` returned); peak queue 0 (was 2).
- 05_cures: s1 fills 22.727272727272727273 (was 50); s2 fills 22.727272727272727273 plus a 2.727272727272727273 child (was auctioned whole); s3 fills 1.818181818181818181 and its child of 28.181818181818181819 is auctioned (was cured before any fill); s4 is still cured; peak queue 3 (was 4); seven requests (was five).
- 06_trading_halt: h1 fills 27.892561983471074381 (was 30), h2 fills 22.107438016528925619 with an auctioned child of 5.894736846889952151, h3 is auctioned for 2.107438016528925619 and its child of 22.892561983471074381 is returned to the venue (was h3 returned whole).
- 07_stale_price: s1 and s2 fill 27.892561983471074381 each (was 30); proceeds 2380.909090 (was 2560.8); two `ReservationReleased` events of 2.107438016528925619 (`debt_capped`).

The committed real-weekend scenario files under `testdata/scenarios/real` were regenerated from the builder (D-94 rounding adds one token unit per bucket; the NVDA 2026-11-06 deposit is 6500000.000001). They are not golden reports.

## Report content (docs/benchmark/report.md)

Sections: Comparison (13 columns including fill volume in USD, borrower loss per dollar repaid, unresolved exposure), Impact sweep (explains why it is non-monotonic for A, A-partial, C and E), Liquidity cliff (the Kraken book step as real data and the reason A walks away; measured points per asset), Hedging cost sweep (0, 50, 150 bp), LTV sensitivity, LLTV sweep (60, 70, 75, 80, 85%, book from LLTV-1000 bp to LLTV, every report weekend and shock), Weekends, Weeknight closures, Per-position breakdown, Data coverage (TSLA, NVDA, META, COIN, MSTR), Chainlink comparison, Caveats. Positions are labelled "stylized (not measured)" in the introduction, next to the comparison, in every per-run table caption and in the caveats.

## Open problems

- The four test conflicts above.
- A facility fill refused by the health check (discount not below 1 - LTV, so LTV between 95% and 100% at a 5% discount) is retried every tick and the capacity book copies all its reservations on each retry: 3000 refusals take 23 s without -race and over 3 minutes with it in one severe-shock run at LLTV 85%. The report works around it for the shocks (five-minute tick in the LLTV sweep, PROVISIONAL D-105); the cause is in `internal/domain/capacity` (`Book.own`, quadratic copy-on-write) and was left alone.
- The LLTV sweep and the LTV sensitivity cover weekends and shocks only; weeknights are not swept (D-98 names weekends and shocks; also a run-time bound).
- `TestFR_BT_04_JSONIsCanonical` and the others above stay red until the test author acts.

---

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

---

# Verification: L16-bench-fixes (verifier round 2) - PASS

Committed HEAD bcd9492, worktree clean at start (git status --porcelain empty).

| Check | Result |
|---|---|
| make ci (run to a log, exit code 0) | OK: fmt, vet, lint, staticcheck, tests, cover (every domain and app package >= 90%; domain/liquidation 95.0%, app/liquidation 94.2%, app/facility 100%), arch, nofloat, gates-selftest |
| STAGE=L16-bench-fixes make trace | OK, 9 of 9 IDs |
| make trace-full | OK, 102 of 102 IDs |
| test_integrity 33dd617..1c47778, 33dd617..79b5755 (golden), 00a66e0..bcd9492 | OK; the only added test file is internal/domain/liquidation/restore_edges_test.go (allowed, D-91) |
| test_integrity 33dd617..HEAD | lists build_test, harness_test, l16_test, metrics_test, report_test (runner) and scenarios_test as modified. All six changed only in the test author red-fix commit 00a66e0 (resolving the recorded TEST CONFLICT entries); no implementer commit touched them (the 00a66e0..bcd9492 check is clean) |
| Mutation, internal/domain/liquidation (gremlins, workers 2, test-cpu 2, coeff 20; GOROOT pinned to go1.24.6) | killed 151, lived 0, not covered 22 (restore.go validation branches), efficacy 100% (threshold 80%) |
| Frozen packages vs main (domain/shared, domain/events, ports, contracts/src/interfaces) | unchanged. internal/app: only additive kit.Config fields and decide.go sizing, listed under D-95 in docs/decisions.md; no service interface changed |

Behavioural review against the spec:
- D-94 (1-2): one runner.Liquidatable (exact integer, strict LTV > LLTV) is used by the baseline engine, the scenario builder and the position report; one round-up collateral helper in runner/l16.go.
- D-94 (3): the baseline engine decides at every decision point from the feed resume (Input.ResumeAt or FeedResume) to the window end; the weeknight resume is PROVISIONAL D-101.
- D-94 (4): the report states borrower loss is penalty only for A, A-partial, C, E and D; B keeps slippage.
- D-94 (5): the facility outcome Unresolved comes from the per-position report (unresolvedOf), positions above the LLTV at the Monday open.
- D-94 (6), D-98: config keys hedge_cost_sweep_bp [0,50,150] and lltv_sweep_bp [6000..8500] with a 1000 bp spread exist; the report has the Hedging cost sweep and LLTV sweep sections.
- D-95, FR-LIQ-16: RestoreQuantity rounds up to the token unit (conservative), sells fully only when underwater, when restoring is impossible, or when the quantity exceeds the collateral; the D-28 debt cap is kept; invalid input returns shared.ErrInvalidValue. Golden diffs are in their own commit and explained above.
- D-96, D-97, D-99: A-partial, USD fill volume, loss per dollar repaid, exposure in USD-hours, the per-position section, COIN/MSTR, weeknights, the "stylized (not measured)" label (12 occurrences), the cliff explanation and the non-monotonic impact explanation are all in docs/benchmark/report.md. TestFR_BL_06_CommittedReportEqualsGeneratedReport passes in make ci, which covers byte-determinism of the committed report.

## Issues
None blocking. Notes only: the retry cost of a health-refused fill in internal/domain/capacity (quadratic copy-on-write, see implementer open problems) and weeknights not being part of the LLTV sweep are recorded and accepted under D-98 and PROVISIONAL D-105.
