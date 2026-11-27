# Verification: L12-backtest (HEAD 03dba33)

Result: FAIL (make ci red on committed HEAD).

## Checks
- git status --porcelain: clean before report.
- make ci: FAILS.
  - go test: TestFR_BT_02_CommittedRealScenariosAreBuilderOutput fails for all four real scenarios (internal/backtest/runner/build_test.go:55-58). The red test sets loaded.Description = "" on line 55 and then asserts loaded.Description != "" on line 56, so it can never pass. Committed YAML files do carry non-empty descriptions. Defect in the red-authored test.
  - golangci-lint: 9 errcheck findings in internal/backtest/runner/report_test.go (unchecked type assertions, lines 67, 68, 129, 137, 145, 148, 152, 160, 256) and staticcheck SA1019 in cmd/liqctl/liqctl_test.go:46 (runtime.GOROOT deprecated). All in red-authored tests; main lints clean. Implementers may not edit them, so the test author must fix them.
  - gofmt, vet, cover (14 packages >= 90%), arch, nofloat: OK. Other packages pass.
- STAGE=L12-backtest make trace: OK, 3 of 3 IDs covered (FR-BT-01, FR-BT-02, FR-BT-04).
- test_integrity.sh 812add7 HEAD: OK, no existing test file changed (new test files none).
- make backtest-determinism: identical output; JSON report has sorted keys, no timestamps, fixed-point strings, no floats in runner (grep clean for float, time.Now, rand).
- Mutation: skipped, no internal/domain code in this lane.
- Frozen packages (domain/shared, events, ports, app interfaces, contracts interfaces): git diff main shows no change.
- Real scenarios: TSLA 2026-11-20 (8.36%), NVDA 2026-11-20 (33.06%), META 2026-11-20 (5.51%) are the largest |gap| rows with perp data per weekends.csv; source rows named in comments. Extra NVDA 2026-11-06 included.
- Harness uses boot.Compose with fakeclock and drives ticks in-process (FR-BT-01).

## Observations (non-blocking)
- The real-weekend runs produce zero fills/auctions (e.g. TSLA 2026-11-20: no liquidations), so they exercise the clock/phase/commitment path but not the liquidation path; consider a note or a higher-LTV variant.

## Issues
1. make ci red: build_test.go:55-58 contradictory description assertion (test defect).
2. make ci red: 9 errcheck lint findings in report_test.go (test defect).
3. make ci red: staticcheck SA1019 in cmd/liqctl/liqctl_test.go:46 (test defect).
