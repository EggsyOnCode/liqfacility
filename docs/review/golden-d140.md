# Golden scenario changes for review (D-140 holiday-closure fix)

The fix is one config default: `capacity.max_window` 72h -> 120h (D-141), so a commitment can span an 89.5h holiday-weekend closure. No existing golden changes, because none of them has a commitment window longer than 72h: the seven golden scenarios (01..07) use 65.5h windows (Friday 21:00Z to Monday 14:30Z), and the committed real scenarios (`testdata/scenarios/real/*.yaml`, weekends of 2026-11-06 and 2026-11-20) are ordinary weekends. Evidence: after the change `go test ./internal/scenario ./internal/backtest/runner` passes with every existing golden file byte-identical (`git diff c3256e7^ -- testdata/scenarios` shows only the added 08 files; `git log --stat -- 'testdata/scenarios/*.golden.json'` lists no modification). The commit "golden: regenerate for D-140" is therefore not needed and was not made; the one new golden is added in the fix commit.

## Existing goldens: 01_quiet_weekend .. 07_stale_price, real_*

Requests, fills and event counts: no change.

## New: 08_holiday_weekend (added, no earlier version)

MLK weekend 2026: Friday 2026-01-16 21:00Z close to Tuesday 2026-01-20 14:30Z open (89.5h, rejected by the old 72h limit). Same book and commitments as 02_moderate_shock; a -8% move at Monday 02:00Z (Sunday 21:00 New York), liquidations submitted at 02:05Z.

Requests:

| ref | position | state | quantity | filled | shortfall |
| --- | --- | --- | --- | --- | --- |
| s1 | pos-1 | filled | 11.857707509881422925 | 11.857707509881422925 | 0.000000 |
| s2 | pos-2 | filled | 11.857707509881422925 | 11.857707509881422925 | 0.000000 |
| s3 | pos-3 | filled | 11.857707509881422925 | 11.857707509881422925 | 0.000000 |

Fills: s1, s2, s3 each `commitment` from prov-a, 11.857707509881422925 @ 89.240000 at 2026-01-19T02:05:00Z (the same fills as 02_moderate_shock).

Events: ProviderRegistered 2, EscrowDeposited 2, CommitmentPosted 2, EscrowLocked 2, MarketPhaseChanged 5, CommitmentActivated 2, FeeAccrued 2, LiquidationRequested 3, CapacityReserved 3, LiquidationSettling 3, ReservationReleased 3, ReservationConsumed 3, LiquidationFilled 3, CommitmentExpired 2, EscrowUnlocked 2, FeeFinalized 2. No LiquidationQueued, AuctionOpened or CapacityExhausted. Phase changes: open -> closed 2026-01-16T21:00Z; closed -> reopening 2026-01-20T01:00Z (the holiday-eve 20:00 New York event; no Sunday reopening because Monday is a holiday); reopening -> closed 01:15Z; closed -> reopening 14:30Z; reopening -> open 14:45Z.

Before the fix the same scenario queued all three liquidations (reason no_capacity, then queue_busy), raised no CommitmentPosted, and resolved them only through auctions on 2026-01-20 (zero fills).

## Benchmark effect (not a golden)

Eight holiday weekends of the benchmark data are 89.5h (Fridays 2025-08-29, 2026-01-16, 2026-02-13, 2026-04-02, 2026-05-22, 2026-06-18, 2026-07-02, 2026-09-04); on those the facility previously had no capacity. The regenerated `docs/benchmark/report.md` carries the new numbers.
