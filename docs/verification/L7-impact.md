# Verification: L7-impact (round 1)

Verdict: FAIL.

## Results
- Lane state: branch lane/L7-impact has NO commits beyond main (HEAD 33d00bd). All implementation and tests (about 37 files) plus the docs/decisions.md additions are uncommitted/untracked. There is no red commit and no green commit.
- `make ci`: fails at `golangci-lint` (errcheck): internal/backtest/runner/weekends_test.go:688 `fmt.Sscanf` return unchecked. Gates after lint did not run via make. Run by hand: gofmt clean, go vet clean, staticcheck clean, nofloat OK, coverage gate OK.
- `go test -race ./internal/backtest/... ./internal/adapters/pooldepth/...`: impact ok (92.9%), pooldepth ok (97.2%), runner FAIL (96.2% coverage): `TestD32_RealPathsAgreeWithWeekendsFile`, 24 assertions (8 DST weekends 2026-03-13..2026-05-01 x 3 symbols).
- `STAGE=L7-impact make trace`: OK, 4 of 4 IDs covered (FR-BL-05, FR-BT-02, NFR-03, NFR-08).
- test_integrity: NOT RUNNABLE, there is no red commit to diff from. Red tests must be committed (`red:` prefix) before the gate means anything.
- Mutation: lane has no internal/domain code, gate skipped. Informational run of gremlins on internal/backtest/impact (workers 2): killed 101, lived 0, not covered 3, efficacy 100%.
- Frozen packages: `git diff main --stat` shows only docs/decisions.md changed (committed tree); working tree adds no change under internal/domain/shared, events, ports, internal/app or contracts/src/interfaces. go.mod unchanged (yaml.v3 already allowed).

## Requirement review
- FR-BL-05 / D-33: impact is a step that holds the lower measured point (always <= chord, so understates), 0 below first point, flat beyond the largest point and flagged Extrapolated, multipliers 0.5/1/2 as permille integer math, big.Int fixed point, no float or math imports. Matches. Nit: average price floors (D-13 says round in the direction that does not flatter; flooring avg price overstates impact by under 1 micro, harmless but opposite to the understate intent). Proceeds floor is correct.
- NFR-08: pooldepth enforces field length, row cap and header; ErrInvalidValue/ErrConflict; tests present.
- D-35 classifier/selection, D-36 positions: implemented and tested; the 3 primary weekends are on committed data. Provisional D-L7-03 flags the NVDA 2026-11-20 +33% Monday gap as probable corporate action or data error; this should be checked before the report quotes it.
- D-36 totals: all collateral totals and the Aave max LTV are labelled `source: UNVERIFIED placeholder` and listed by `Placeholders()` with PROVISIONAL D-L7-04. Acceptable, but the report lane must surface them.

## Issues
1. Nothing is committed on the lane branch; the work cannot be integrated or integrity-checked. Commit tests as `red:` and implementation separately (or at least commit), then rerun test_integrity.
2. Test defect: `TestD32_RealPathsAgreeWithWeekendsFile` (weekends_test.go ~445) requires Lead > 0 AND Trail > 0 for every 4h path. In daylight-saving weekends the window starts at 20:00 UTC, a 4h boundary, so Lead is correctly 0 and only Trail (1h30m) is uncovered. The implementation matches the documented coverage definition. Fix in a `red-fix:` commit: assert `Lead > 0 || Trail > 0`, or require both only for EST weekends.
3. Test defect: `TestFR_BT_02_RealBoatsAgreeWithWeekendsFile` (weekends_test.go:688) ignores the `fmt.Sscanf` error, which breaks golangci-lint errcheck and therefore `make ci`. Fix in a `red-fix:` commit by checking the error. No `//nolint`.
4. `make ci` cannot pass until 2 and 3 are fixed; rerun full `make ci` afterwards.
5. Nit: consider rounding the average price up (or computing it from the already-floored impact) so D-13 rounding direction is consistent with the understate-impact intent.
