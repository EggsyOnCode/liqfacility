# Verification: lane L1-schedule (M1 market schedule)

Verifier: independent. Verified commit: a19b741 (red 63917fb). Result: FAIL.

## Gates

| Check | Result |
|---|---|
| `make ci` | FAIL at `test`: 3 tests fail (below). fmt-check, vet, lint, staticcheck, arch, nofloat, gates-selftest pass when run individually; `cover` fails only because tests fail |
| `STAGE=L1-schedule make trace` | OK, 6 of 6 IDs covered |
| `test_integrity.sh 63917fb HEAD` | OK, no test file changed |
| Frozen packages vs main (`git diff main --stat`) | unchanged (shared, events, ports, app interfaces, contracts/src/interfaces) |
| `make mutation` on schedule | cannot run on HEAD (gremlins aborts: coverage run fails on the failing test). On a scratch copy with only the `1000` bound changed to `800`: killed 60, lived 0, not covered 11, efficacy 100%, mutator coverage 84.5% |
| Dependencies | only gopkg.in/yaml.v3 v3.0.1 (allowlisted); go.mod unchanged vs main |
| Determinism | no clock, rand, env or float use in schedule, filecalendar, halts; event IDs derive from asset and instant |

Note: the worktree has no `.tools`; I symlinked the main checkout's `.tools` temporarily and removed it.

## Failing tests

1. `TestD11_WindowsAreAdjacentWithoutOverlapOrGap` (domain/schedule): demands more than 1000 transitions in 2026. I confirmed the arithmetic: 3 per trading day (251) plus 2 per weekend or holiday resumption (54) is 861. The test bound is wrong; the code is consistent with D-07, D-08 and D-L1a. The test author must fix the bound.
2. `TestD51_HaltsBetweenSemantics/starts_after_to` (replayhalts): `row()` formats with RFC3339, which drops the nanosecond, so the row equals the "start exactly at to belongs" row (13:00:00Z) and expects the opposite result. Test defect. The test author must fix it, for example by starting 1s after `to`.
3. `TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks` (replayhalts): a design gap, not only a test defect. With D-51 (resumption at or before `from` is excluded), a halt that resumed at 15:10 is invisible to the window (15:20, 15:40]. The schedule is then Open at 15:20, so the Reopening to Open transition at 15:25 is never emitted and MarketPhaseChanged would be lost for a scheduler using `HaltsBetween(cursor, now)` alone (FR-MKT-05 exactly-once). The implementer recorded this as BLOCKED D-L1d. Owner decision needed: either D-51 also returns halts whose resumption + auction duration is after `from`, or the M6 scheduler persists the last phase and validUntil (D-52) and emits the pending transition itself. Until decided, FR-MKT-05 is not demonstrably satisfied end to end.

Defects 1 and 2 are acknowledged by the implementer in docs/decisions.md D-L1d. Tests must change only by a test-author red-commit revision; the implementer must not edit them.

## Requirement review (code and tests read)

- FR-MKT-01/D-07/D-08: Open during the session; Reopening for the auction duration, clipped at the close; weekend or holiday-evening 20:00 resumption (D-L1a); overnight Closed. Implemented in days.go and timeline.go. OK.
- FR-MKT-02/D-05/D-10: YAML is versioned, strict (KnownFields, duplicate, weekend, out-of-year, bad-time checks), covers 2025-2027. Dates checked against the NYSE published schedule (2025 includes 2025-01-09; 2026-07-03 observed; 2027-06-18, 2027-07-05, 2027-12-24 observed; early closes 2025-07-03, 11-28, 12-24; 2026-11-27, 12-24; 2027-11-26). OK. `Session` returns ErrNotFound outside the loaded years, no silent trading day.
- FR-MKT-03/D-09: halts are unioned, override the schedule, and clip at the close. OK, covered by tests (halt start/resume combinations).
- FR-MKT-04: events at 09:30, in-session halt resumption and weekend resumption; none for off-session resumption. OK.
- FR-MKT-05/D-11: the pure `Transitions` over (from, to] with adjacent pieces. Window concatenation is tested; this passes except for the count bound (defect 1). Event emission via `Transition.Event` and `Advance`; deterministic IDs. See failing test 3 for the catch-up gap.
- FR-MKT-06/D-06: injected `*time.Location`, no hidden clock. OK.
- D-13 rounding: not applicable (no value arithmetic in this lane).
- Error sentinels: ErrInvalidValue for bad inputs and strict-parse failures, ErrNotFound for calendar coverage. OK.

## Other issues (non-blocking)

- Mutation gate: 11 not-covered mutants (timeline.go lines 16-20, 87-89, 147-148: constants `lookahead`, `noChangeValidity`, and the `suppressedWindowEnd`/`nextChange` fallback paths). The tests do not pin the 24h re-evaluation interval, the 8-day lookahead, or an open-ended halt's `ValidUntil` (D-L1c). Add tests.
- `filecalendar.Parse` decodes only the first YAML document; a trailing second document is silently ignored (strictness gap, minor).
- D-L1b and D-L1c are PROVISIONAL decisions made by the lane itself; they should be ratified by the owner (the no-op `ValidUntil` of 24h is an invented re-evaluation interval).

## Verdict

pass = false. Required before re-verification: the test author fixes tests 1 and 2 in a new red commit; the owner decides test 3 (D-51 or scheduler); then re-run `make ci` and `make mutation` on the unmodified tree.

## Re-verification (HEAD c33d7ea, run on a clean `git archive` copy)

Result: still FAIL, identical to the above. `make ci` fails at `test` with the same 3 tests; trace 6 of 6 OK; test_integrity OK; frozen packages unchanged; `make mutation` aborts because the coverage run fails. The worktree held uncommitted edits by another party at verification time (a trailing-YAML-document check in filecalendar.go, plus untracked trailing_doc_test.go and validity_extra_test.go). They are not part of the committed lane and were not verified; they address the two non-blocking issues only, not the three failing tests.
