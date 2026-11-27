# Verification: L10-api (round 4, HEAD 82d20e3)

Verdict: FAIL (one requirement gap, NFR-10; all mechanical gates green).

## Gates
- git status --porcelain: clean before the report.
- make ci: exit 0 (lint, tests incl. race, coverage gate, forge 153 passed).
- STAGE=L10-api make trace: OK, 7 of 7 IDs covered.
- test_integrity: 27722e8 (red-fix, test author) -> HEAD passes (only added test files). 9999ca9 -> HEAD reports the six http test files changed; all changes are the test author's own `red-fix: L10-api round 3` commit 27722e8, none by the implementer.
- make mutation: skipped; the lane has no internal/domain code (adapters, cmd only).
- Frozen packages: git diff main --stat on internal/domain/shared, internal/domain/events, internal/ports, contracts/src/interfaces is empty.
- No float64 in the API path except Prometheus exposition values and log duration; money/quantities are decimal strings; no time.Now outside systemclock.

## Requirement review
- FR-API-01: all routes present, error table covers all 8 shared sentinels with errors.Is, messages do not leak wrapped detail.
- FR-API-03: slot scoped by principal, method, path, key; same body replays the stored 2xx, different body gives 422; failures free the slot; concurrent duplicates wait for the owner.
- FR-API-04 / NFR-07: sha256 hash compared in constant time; 401 unknown, 403 wrong role; ownership via principal id for escrow, venue-scoped status (404 for foreign), commands carry principal id.
- NFR-08: body size limit, content type, strict JSON, key regex.
- FR-API-02: liqctl present, backtest/bench through injected runner with "not yet wired" default.

## Issues
1. NFR-10 not met by the real process. The domain series liq_queue_depth, liq_available_capacity, liq_fills_total, liq_auction_volume and liq_reservation_expiries_total are defined on http.Metrics (SetQueueDepth, SetAvailableCapacity, AddFills, AddAuctionVolume, AddReservationExpiries), but nothing outside tests ever calls them. cmd/liqfacility/main.go creates the Metrics and serves /metrics, so a scrape of the running service shows only the HTTP latency histogram. The SRS requires Prometheus metrics for queue depth, available capacity, fills, auction volume and reservation expiries. Fix: feed them from the composition root (for example after each Scheduler.Tick and use case, or by observing the event bus) and add a test at the cmd or composition level that proves a scrape after a submit/fill shows non-zero series.
2. NFR-10 "OpenTelemetry traces across use cases": spans exist only per HTTP request, not per use case. Minor; acceptable if D-43 reads as HTTP-level, but record the choice in decisions.md if so.
3. configs default has api_keys: [] and http.New rejects no keys, so `liqfacility` without a config exits with an error. Intended, but docs/api.md should say so (check).

testDefects: none.
