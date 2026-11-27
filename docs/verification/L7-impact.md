# Verification: L7-impact (round 2)

Verdict: PASS (with nits).

## Results
- `make ci`: exit 0 (fmt, vet, golangci-lint, staticcheck, race tests, coverage gate, arch, trace, nofloat, gates selftest, forge fmt/test). Round-1 blockers (errcheck in weekends_test.go, DST Lead assertion) are fixed in red-fix commit a155382.
- `go test -race` via make: impact, pooldepth, runner all ok (round 1 coverage 92.9 / 97.2 / 96.2%).
- `STAGE=L7-impact make trace`: OK, 4 of 4 IDs covered (FR-BL-05, FR-BT-02, NFR-03, NFR-08).
- test_integrity: `test_integrity.sh a155382 HEAD` OK (no test file changed after the tests were committed). Caveat: the lane has no separate red commit; a155382 ("red-fix") committed tests AND implementation together, so the red/green separation was not preserved. `a155382^..HEAD` also passes trivially. Process nit only.
- Mutation: `make mutation` (internal/domain, workers 2) efficacy 100%. This lane has no internal/domain code, so the gate is informational for it; round-1 gremlins run on internal/backtest/impact gave 101 killed, 0 lived, 100%. Round-2 changes since then are docs only (b9b8659); a rerun on the impact package could not be done here (gremlins tried to download go1.24 toolchain).
- Frozen packages: `git diff main --stat` over internal/domain/shared, events, ports, internal/app, contracts/src/interfaces, go.mod: empty. Only docs/decisions.md, verification report, stage ids and lane files differ.

## Requirement review
- FR-BL-05 / D-33: impact is a step holding the lower measured point (<= chord, understates), 0 below the first point, flat and flagged Extrapolated beyond the largest, multipliers 0.5/1/2 in integer permille math, big.Int fixed point, no float/math; non-monotone curves rejected. Deterministic. Matches D-33.
- Rounding (D-13): proceeds floor, impact floor (understates, consistent with D-33). Average price floors, which marginally overstates impact (<1 micro); pinned by red test TestFR_BL_05_AveragePriceRoundsDown and accepted in the decisions log. Acceptable.
- NFR-08: pooldepth enforces 64-byte field cap, 100000 row cap, strict header, ErrInvalidValue/ErrConflict; runner has bounds_test.go.
- FR-BT-02 data side / D-32 / D-35 / D-36: loaders, perp-reconstructed paths with interval and coverage flags, stress classifier (5% primary, 3% top-up labelled, triggering criterion recorded), selection yields three primary weekends on committed data, positions.yaml schema with LTV distribution and sensitivity. Tested with golden fixtures.
- D-36 totals: all collateral totals and the Aave max LTV are labelled `source: UNVERIFIED placeholder` and surfaced by `Placeholders()`. The report lane must print them as unverified. NVDA 2026-11-20 +33% Monday gap is flagged as unverified (possible corporate action).

## Issues (none blocking)
1. docs/decisions.md contains two entries both numbered PROVISIONAL D-L7-04 (placeholder totals, and the NVDA gap check). Renumber the second one (e.g. D-L7-07) so references are unambiguous.
2. D-L7-06 still says the two test defects were "left red/failing"; they are now fixed in a155382. Update or supersede that entry.
3. Process: tests and implementation share one commit, so test_integrity gives no real protection for this lane.
