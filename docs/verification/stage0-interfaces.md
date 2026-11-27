# Stage 0 interface review, round 2 (independent)

Reviewer role: independent interface reviewer, standing in for the human sign-off. Read-only review of `internal/domain/events`, `internal/ports`, `internal/app` (service, command and view declarations), `internal/domain/shared`, `internal/domain/schedule` (Halt) and `contracts/src/interfaces/*.sol`, against `docs/srs.md` and `docs/decisions.md` (D-01..D-58, including the provisional D-44..D-58). This round re-reviews the revisions made after round 1 (commit `bb66c56`) and walks every FR group and decision again.

## Verdict: FAIL (pass = false)

`make ci` is green (exit 0). All eight round-1 gaps (G1..G8) and four round-1 ambiguities (A1..A4) are resolved in the signatures and docs; I checked each against the code (table below). The revision is a real improvement. It is still not enough for the lanes to run in parallel without interface changes: two new gaps (N1, N2) are decision-level holes in the fill/settlement and window-expiry flows that lanes L2, L3, L4 and L5 would each fill in differently, and one more (N3) is a determinism hazard that would force a change in the frozen `ports` surface or in the `Request` aggregate's state. Nine smaller ambiguities should be settled in the same decision batch. All are cheap now, expensive after fan-out (D-42 turns each into a halt).

## Mechanical checks (all pass)

| Check | Result |
|---|---|
| `make ci` (PATH pinned to go1.24.6) | exit 0: gofmt, vet, staticcheck, golangci-lint, `go test -race`, coverage gate, archtest, traceability, gates self-test, `forge fmt --check`, `forge test` (1 skeleton test, interfaces compile) |
| `float32`/`float64` in domain, ports, app (non-test) | none |
| `map[` in any port, command, view or event signature | none; every collection is a slice with a documented order (exceptions in N-minor below: `Positions`, `Holidays`, `List` leave the order unstated) |
| `time.Now` outside `adapters/clock` | none (two comment mentions) |
| Non-stdlib imports in domain, ports, app (non-test) | none (`rapid` only in tests) |
| Dependency rules 6.3 and D-18 | events import only shared; schedule imports only shared; ports import only domain packages; app imports only shared; archtest passes |
| Every SRS 3.4 event exists | yes (all rows, including D-49, D-54, D-56 additions) |
| Enums, not literal unions (house rule) | yes: `QueueReason`, `ReleaseReason`, `SplitReason`, `WithdrawReason`, `LockPurpose`, `AuctionOutcome`, `ReopeningTrigger`, `BreakField`, `ImpactSource`, `RequestState`, `CancelReason`, `AuctionState`, `MarketPhase` are all string enums with `IsValid` |
| Go to Solidity consistency | fill ID is keccak256 of the FillID text, lock ref is keccak256 of `<purpose>:<id>` and `LockPurpose` values are `commitment` and `bid`; `Fill` struct fields line up with `SettlementInstruction`; `badDebt` is a third return of both `settleFill` functions and a field of both `FillSettled` events; `validUntil` is `<=`-inclusive in both `PhaseOracle` and `RefVenue.isQueued`; phase enum values 0/1/2 match the Go enum order |

## Round 1 findings: resolution check

| Round 1 | Resolution found | Status |
|---|---|---|
| G1 partial fills, multi-leg | D-49 split-by-child: `LiquidationSplit`, per-leg settlement, `AuctionCleared.Unfilled []SellOrder`, `SettlementFailed` names both sets of fill IDs | resolved, but see N1 |
| G2 deposit/withdraw | `Settlement.Deposit/Withdraw` (D-50) | resolved, but see A3 |
| G3 halts between ticks | `HaltFeed.HaltsBetween` with exact window semantics (D-51) | resolved |
| G4 scheduler state | `SchedulerStateRepo` in `Tx`, `AssetUniverse` port (D-52) | resolved, see A9 |
| G5 shortfall | `Underwater`, `ExpectedShortfall`, `BadDebt`, `Shortfall` on events, receipt and view (D-53) | resolved |
| G6 consumed commitments | `CommitmentExhausted` (D-54) | resolved, but see N2 |
| G7 position to request | `LiquidationService.FindByPosition` (D-58) | resolved, see A8 |
| G8 reconciliation | `EscrowService.Reconcile`, `ReconciliationReport` (D-58) | resolved |
| A1 lock refs | `LockRef`, idempotent `Lock`, whole-remainder `Unlock`, on-chain `lockRef` (D-55) | resolved |
| A2 bid locks, withdrawal event | `BidOutcome`, `AuctionOrderWithdrawn` (D-56) | resolved |
| A3 floor dust | one-raw-unit tolerance on-chain and in simledger (D-57) | resolved |
| A4 single-position read | `VenueGateway.Position` (D-58) | resolved |

## New gaps that need a decision or an interface change (blocking)

### N1. Fill-time outcomes with no path: health-check rejection of an auction fill, and a fill sized below its reservation (FR-LIQ-14, D-27, D-28, FR-AUC-06, FR-COM-06)
The fill-time rule is "fill allowed iff discount < 1 - LTV" (D-27). It is applied after the decision to fill, by Liquidation, with the fill's reference price. Two outcomes are undefined.

- Auction path. `Auction.Clear` knows nothing about LTV, so it can clear a sell order at a discount that Liquidation then refuses (for example LTV 0.90, floor discount 20%, clearing discount 12%: refused, because 12% is not below 10%). The request is `InAuction`; `AuctionCleared` has already listed the fill leg and the winning bid; there is no event or `QueueReason` for "fill rejected", and Escrow releases a filled bid's lock only "after each of its legs settled or failed", so a refused leg has no settled or failed event and the bid lock would never be released. The commitment path is fine (the request stays `Reserved` until a price passes or the TTL lapses, like a stale price); the auction path is not. Two lanes would solve it differently: L5 may bake a health cap into `SellOrder.Floor`, L3 may add a rejection transition, L4 may wait forever.
- Sizing path. D-28 sizes fills so that USDC paid does not exceed the remaining debt, so a leg's quantity can be smaller than the reserved slice or than the sell order. `Consume(reservationID, fillQty)` then leaves a Held remainder, and `ReleaseReason` has no value for it (`ttl_expired` later would make Liquidation requeue a request that is already `Filled`). `AuctionCleared.Unfilled` and `LiquidationSplit` have no reason for "collateral not needed, stays with the borrower" either.

Fix before fan-out: a decision (D-59) that either (a) computes the health cap into the sell-side floor and the commitment-side eligibility before the fill is decided, so a decided fill is never refused, plus a defined rule for the debt-capped remainder (for example a `ReleaseReasonFillSizedDown`, and `FilledQuantity < Quantity` on a Filled request with the reserved remainder released at once), or (b) adds a rejection event and a bid-lock-release trigger for a refused auction leg. Either choice needs one new enum value or event in the frozen `events` package.

### N2. Window end versus held and settling reservations, with an Unlock that can only release the whole remainder (FR-COM-08, FR-COM-07, D-23, D-54, D-55)
FR-COM-08 says unreserved capacity expires at window end and "its escrow" unlocks. `Settlement.Unlock(ref)` has no partial form (D-55), and `CommitmentExpired` is documented as "raised for every commitment still in the live set; Escrow releases the lock's remainder and finalises the fee". If a slice is `Held` (a request is `Reserved`, waiting for a fresh price) or `Settling` (a leg is in flight, which ignores the TTL) when the window ends, then either:
- L2 raises `CommitmentExpired` with a non-zero held quantity, L4 unlocks the whole remainder, and the in-flight `settleFill` then fails with `LockNotFound` or `InsufficientLockedBalance`, so the leg fails, the reservation is released and the request requeues for a window that no longer exists; or
- L2 defers expiry until held slices resolve, which contradicts the event doc and leaves a commitment live past its window, so I6 and I1 need a stated rule for fills after window end.

`ExpiredQuantity` ("the unreserved quantity that lapsed") suggests the second reading; the escrow side implements the first. Fix: a decision stating that a commitment with Held slices expires only when its last slice is consumed or released (the Capacity lane raises `CommitmentExpired` then, with `ExpiredQuantity` the quantity never reserved), that the lock stays until then, and that no new reservation is made against it after window end. This is a doc and decision change; it removes the ambiguity without a signature change, but it is a decision the lanes cannot make for themselves.

### N3. Settlement retry has no clock and no owner, so retry is either nondeterministic or unspecified (FR-LIQ-13, D-23, FR-BT-04, NFR-02)
`config.Settlement.RetryBackoff` exists, but `ports.Clock` only has `Now()`, there is no `Sleep` or timer port, and `Scheduler.Tick` lists phase transitions, TTL and window expiry, auction open and close, republication and reconciliation, not settlement retry or the resumption of `Settling` requests after a restart. A use case that retries in a loop has to call `time.Sleep` (forbidden by the determinism rules in spirit; under a fake clock the backtest would either busy-loop or stall), and a crash mid-settlement leaves a `Settling` request that nothing re-drives, which is exactly the case D-23's idempotency exists for. The alternative, tick-driven retry, needs the `Request` aggregate to carry an attempt counter and a next-attempt time, which is state L3 must declare. So L3 (domain) and M6 (use case) can build incompatible halves.
Fix: a decision that settlement retry is tick-driven (attempt count and next-attempt time live on the request, `Tick` re-drives every `Settling` request whose next attempt is due, including after a restart), and that `Scheduler.Tick` documents it. No new port is needed.

## Ambiguities that could make lanes incompatible (settle in the same decision batch)

- A1. "Zero" money and quantity. Unset `Money` and `Quantity` are invalid (`nil` big.Int): `Money.Add` returns an error, `Quantity.IsZero()` is false, `Cmp` orders them below zero. The interfaces say "zero" in many places (`SettlementReceipt.Amount`, `BadDebt`, `LiquidationFilled.Shortfall`, `RequestView.Shortfall`, `CapacityExhausted.Reserved`, `BidOutcome.FilledQuantity`, `RequestStateChanged.Shortfall`). One lane will build `NewMoney(0)`, another will leave the field unset, and a consumer summing `Shortfall` over legs (FR-BT-03) then errors or silently differs, which also threatens byte-identical reports (FR-BT-04). State the rule: those fields are always constructed, never unset, and add `shared.ZeroMoney()` and `shared.ZeroQuantity()` constructors (additive to the kernel). The zero `Price` as "none" (`ClearingPrice`, `AveragePrice`) stays, since a valid Price is positive.
- A2. `FillLeg` carries `CommitmentID` and `RequestID` but no `ReservationID`, though `Capacity.Consume(reservationID, qty)` needs one. `(RequestID, CommitmentID)` is unique among Held slices, so it works, but only if both lanes agree; state it. Also state who pins a reservation as Settling so the TTL tick cannot release it between the fill decision and the pin: the race (TTL tick lands after Liquidation commits `Settling` and before Capacity learns of it) frees capacity that a leg is about to consume, which breaks I1. The pin has to be part of the same unit of work as the `Settling` transition, or `Capacity` must expose a begin-fill call that Liquidation's use case makes first.
- A3. Address resolution on the evm side. `Settlement.Lock/Balances/Deposit/Withdraw` take a `ProviderID`, but `FacilityEscrow` works on addresses and `RegisterProvider.SettlementAddress` never reaches the settlement port. D-50 says provider keys come from adapter configuration, but `config.EVM` has no provider, venue, asset or key table, and `PositionID` has no stated text form (D-48 implies a hex address). Decide: the evm adapter resolves provider, venue and asset addresses from its own config, `RegisterProvider` is checked against it, and `PositionID` text is the 0x borrower address. Otherwise L4 (simledger) and the Stage 3 evm lane diverge.
- A4. Queue mark with sibling children. `ClearQueued` is per position, but a position can have a Filled parent and a queued child (D-49). Clearing on the parent's final state would unblock a borrower whose child is still queued. State: clear the mark only when no non-final request for the position remains; refresh it while any queued request remains.
- A5. `CureLiquidation` and `CancelLiquidation` carry no `VenueID`, unlike `PostCommitment` and `CancelCommitment` (provider ID) and `SubmitLiquidation` (venue ID). NFR-07 ownership is therefore enforced by the HTTP adapter after a `Status` read, or by nobody. State where it is enforced (the adapter, since the watcher is a system caller that must not be blocked).
- A6. `VenueGateway.PublishPhase` has no `VenueID`, so one shared `PhaseOracle` is assumed for RefVenue and the Morpho adapter. State it, or add the venue.
- A7. `Positions`, `Holidays` and `ProviderAccountRepo.List` do not state their order (NFR-02). Say "ascending by position ID, by date, by provider ID". The watcher also depends on `Positions` returning "positions the facility has seen a request for", which a gateway can only know through `Notify`, so it is lost on restart; say the watcher enumerates live requests through `FindByPosition` for the positions it learns from chain events, or add a `LiquidationService` list-open query now.
- A8. `IndicativeView`: say whether `Indicative` computes on read or returns the last value published at `auction.indicative_interval` (and who stores it). `Scheduler.Tick` does not list indicative publication.
- A9. `config.Scheduler.CursorFile` is stale after D-52 (state lives in `SchedulerStateRepo`); the config also lacks the asset universe and the reconciliation interval that D-52 and D-58 promise for M6. Fix in the M6 brief, but delete or reword the cursor key now so it is not implemented twice.

## Minor notes (no action needed to start lanes)

- `CommitmentPosted` carries no `Receipt`, so the `EscrowLocked.Receipt` recorded by the Escrow handler has no source; either leave it empty by rule or have the use case record the ledger entry directly.
- `MarketPhaseChanged` has `Trigger` only on entry to Reopening; consumers deduce "queue returns to the venue" from `To == Open`. State it once (FR-LIQ-11 names only the regular-open auction, but D-09 halt resumptions also end in Open).
- A cancel with `LiquidatedElsewhere` rejected because the request is `Settling` is not retried by anything; the watcher brief should say it retries after the request leaves `Settling`.
- `IdempotencyStore` keys on (scope, key) only; reuse of a key with a different payload returns the old result silently.
- `SequenceSource.Next` is outside the unit of work, so a conflict retry leaves gaps. Fine for I5 (monotonic, not gapless); say so.
- `Outbox` has `Append` only. Backtest metric code should record events through a decorating `EventPublisher`, not a concrete memstore type; say so in the M7 brief.
- Repos return independent copies of whole aggregates; at 10 000 commitments or queued requests a copy per `Reserve` or `Submit` is the main risk to the NFR-09 5 ms budget. The OPEN note in `decisions.md` covers it; lanes L2 and L3 should benchmark early.
- No `Positions`-style enumeration exists on Morpho or RefVenue; the `position(borrower)` read returns shares, so the evm gateway must convert with `totalBorrow()`; note it for the evm lane.

## Recommendation

One short decision batch (D-59..) covering N1, N2, N3 and A1..A9; the only signature changes are one enum value or event for N1 and two additive constructors for A1, and everything else is a documented rule. Re-run `make ci` and re-review only the diff. After that the lanes are independent: aggregate method sets stay lane-owned, and the shared surface is the events, the ports and the kernel.

## Commands run

- `make ci` with `PATH=$HOME/.gvm/gos/go1.24.6/bin:$PATH`: exit 0.
- grep sweeps for `float32|float64`, `map[`, `time.Now` and third-party imports across `internal/domain`, `internal/ports`, `internal/app`: clean.
- Read in full: `internal/domain/events/{event,events}.go`, `internal/ports/*.go`, `internal/app/{services,commands,views}.go`, `internal/domain/shared/{ids,states,errors,money,price,quantity,window,sequence,phase,assetid}.go`, `internal/domain/schedule/halt.go`, the aggregate stubs, `internal/config/config.go`, `contracts/src/interfaces/*.sol`, `docs/srs.md` sections 3 to 7 and 10, and `docs/decisions.md`.
