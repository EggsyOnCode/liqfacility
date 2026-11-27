# Stage 0 interface review, round 3 (independent)

Reviewer role: independent interface reviewer, standing in for the human sign-off. Read-only review of `internal/domain/events`, `internal/ports`, `internal/app` (service, command and view declarations), `internal/domain/shared`, `internal/domain/schedule` and `contracts/src/interfaces/*.sol` against `docs/srs.md` and `docs/decisions.md` (D-01..D-66). This round re-reviews the revisions of commit `db3717b` (D-59..D-66) and re-walks the FR groups and the decisions that touch the settlement, auction and queue flows.

## Verdict: FAIL (pass = false)

`make ci` is green (exit 0). All round-2 findings (N1..N3, A1..A9) are resolved in the signatures and in decisions D-59..D-66; I checked each against the code. One blocking gap remains (R3-1: nothing says when a Queued request is returned to the venue, and the auction events cannot tell the regular-open auction from the other reopenings) and one ambiguity (R3-2: a request cured or cancelled between `AuctionCleared` and the fill decision leaves a bid lock with no final state). Both are cheap to settle now (one decision, at most one additive event field) and would otherwise make the Liquidation, Auction and Scheduler lanes build incompatible halves.

## Mechanical checks (all pass)

| Check | Result |
|---|---|
| `make ci` (PATH pinned to go1.24.6) | exit 0: gofmt, vet, staticcheck, golangci-lint, `go test -race`, coverage gate, archtest, traceability, gates self-test, `forge fmt --check`, `forge test` (1 skeleton test) |
| float use, `time.Now`, maps in signatures, non-stdlib imports in domain, ports, app | none (unchanged from round 2; `rapid` only in tests) |
| Dependency rules 6.3, D-18 | hold; archtest passes |
| Every SRS 3.4 event, D-46, D-49, D-54, D-56, D-59 events | present, enum-typed reasons with `IsValid` |

## Round 2 resolution check

| Round 2 | Resolution | Status |
|---|---|---|
| N1 refused fill and debt cap | D-59: `FillRefused`, `ReleaseReasonFillRefused`, `QueueReasonFillRefused`, `LiquidationSettling.DebtCapped/UnsoldQuantity/DroppedFillIDs`, `ReleaseReasonDebtCapped` | resolved; see R3-1 and R3-2 for two edges |
| N2 window end vs held slices | D-60: expiry waits for Held slices, `ReleaseReasonWindowEnded`, bounded wait | resolved |
| N3 settlement retry | D-61: tick-driven, `SettlementDriver.RunDue`, per-leg attempt state on the Request aggregate | resolved |
| A1 zero Money/Quantity | D-62: `ZeroMoney`, `ZeroQuantity`, `Money.IsZero` | resolved |
| A2 reservation identity, pin race | D-63: `FillLeg.ReservationID`, pin in the decision UoW | resolved |
| A3 evm address resolution | D-64: `RegisterProvider` on `Settlement`, config tables, PositionID text form | resolved |
| A4 queue mark with siblings | D-65 | resolved |
| A5..A9 | D-66 | resolved |

## Blocking

### R3-1. Return to venue: no trigger, no owner, and the auction events do not say which reopening they belong to (FR-LIQ-11, FR-AUC-07, FR-LIQ-02, D-09, D-59, D-49)
FR-LIQ-11 says that after the regular-open auction any request still queued moves to `ReturnedToVenue`. Nothing in the frozen surface says who does it or when, and the inputs a lane needs are missing.

- `AuctionOpened` and `AuctionCleared` carry no `ReopeningTrigger`. `AuctionCleared.Unfilled` must either requeue at the head (`QueueReasonAuctionUnfilled`, FR-AUC-07: weekend resumption, where the request waits through the overnight Closed phase for Monday) or be returned to the venue (regular open, and also a D-09 in-session halt resumption, which also ends in `Open`; FR-LIQ-11 names only the regular open). Liquidation reacts to `AuctionCleared` and cannot tell which. Deducing it from `MarketPhaseChanged` is order-dependent: the transition to `Open` and the clearing happen at the same instant (the auction runs inside Reopening, cutoff is its end), and `Scheduler.Tick` states no order between them.
- Late requeues. Settlement legs finish after the auction (D-61 ticks, up to 1 + `MaxRetries` attempts), so `SettlementFailed` (D-49, requeue at head), `FillRefused` for an auction fill (D-59, "InAuction to Queued") and a debt-capped or split remainder can put a request into the queue when the phase is already `Open`. No auction will ever run for it, FR-LIQ-02 says the venue liquidates normally in `Open`, and the Scheduler's queue-mark refresh (D-65, "every position with a live request") would keep the borrower's withdrawals blocked indefinitely. `Scheduler.Tick` does not list return-to-venue among its duties, and `LiquidationReturnedToVenue` is documented only as "a Queued request that no auction filled".

Two lanes would solve it differently: L3 returns on `AuctionCleared`, M6 returns on the `Open` transition, L5 requeues unfilled orders regardless. Fix before fan-out: a decision (D-67) stating (a) the rule "a request that is Queued while the asset's phase is `Open` is returned to the venue, both at the transition to `Open` (after the auction clears) and immediately on any requeue while Open", (b) which component owns it (Liquidation, driven by `MarketPhaseChanged` with `To == Open` and by its own requeue paths), (c) the order of events at the shared instant (auction clear and fill decisions first, then the return sweep), and (d) that a request returned this way is not queued and keeps no mark (`ClearQueued` subject to D-65). If the owner prefers the explicit form, add `Trigger ReopeningTrigger` to `AuctionOpened` and `AuctionCleared` (additive); with rule (a) it is not strictly needed. Add a `QueueReasonFillRefused`/`SettlementFailed` outcome clause saying a requeue in `Open` ends in `ReturnedToVenue`, not `Queued`.

## Ambiguity to settle in the same batch

### R3-2. Request cured or cancelled between `AuctionCleared` and the fill decision (FR-LIQ-08, FR-LIQ-12, FR-AUC-04, D-56, D-63)
`Cancel` is allowed from `InAuction` and nothing blocks it after the auction has cleared. The fill decision is a later reaction to `AuctionCleared` (it needs a price read and the health check, so it cannot share the clearing transaction). If a cure or cancel lands in that gap, the request is `Cured` or `Cancelled`, the decision finds it no longer `InAuction`, and its legs in `AuctionCleared.Fills` never reach Settling, never settle, never fail and are not listed in `FillRefused` or `DroppedFillIDs`. `BidOutcome` says a filled bid's lock is released only when each leg is final (settled, failed, refused, dropped), so that bid lock is never released and the bidder's escrow is stuck (FR-AUC-04, I3 accounting). The commitment path has no such hole, because a Reserved request that is cured releases its slices.
Fix: a decision that says either (a) `Cure` and `Cancel` of an `InAuction` request after its auction's `AuctionCleared` are rejected with `ErrInvalidTransition` like `Settling`, or (b) the fill decision treats such legs as dropped and raises an event Escrow can act on (for example by extending `FillRefused` or `LiquidationSettling.DroppedFillIDs` semantics to "dropped because the request left the auction"), with the venue-side watcher retrying a rejected `LiquidatedElsewhere` cancel as already noted. Option (a) needs no signature change.

## Minor notes (no action needed to start lanes)

- Order of work inside one `Scheduler.Tick` (phase transitions, auction close, fill decisions, `RunDue`, TTL, window end, reconciliation) is listed but not ordered. Golden reports (FR-BT-04) depend on it; the M6 lane owns it, but state it in the M6 brief. A leg decided in a tick whose `RunDue` already ran settles one tick later.
- The auction health check says "the fill's reference price" but an auction has two candidates (the price at `AuctionOpened`, from which floors derive, and the price at the decision). Liquidation computes it alone, so it is lane-local; state which (suggest the price at the decision, the same as for commitment fills).
- The instruction's `ReferencePrice` is informational on-chain (the contract reads the oracle); keep the doc saying so to avoid an L4 lane enforcing it.
- Earlier minor notes still stand and are unchanged: `CommitmentPosted` has no `Receipt` for `EscrowLocked`; `IdempotencyStore` keys on (scope, key) only; `SequenceSource.Next` is outside the unit of work (gaps are fine for I5); backtest metrics should decorate `EventPublisher`, not use a concrete memstore type; whole-aggregate copies on `Load` are the NFR-09 risk (OPEN note in `decisions.md`); the evm gateway must convert Morpho `position` shares with `totalBorrow()`.

## Recommendation

One short decision batch (D-67 for R3-1, D-68 for R3-2). No frozen signature has to change if R3-2 takes option (a) and R3-1 takes the rule form; an optional `Trigger` field on the two auction events is additive. Re-run `make ci` and re-review only the diff. After that the lanes are independent.

## Commands run

- `make ci` with `PATH=$HOME/.gvm/gos/go1.24.6/bin:$PATH`: exit 0.
- Read in full: `internal/app/services.go`, `internal/ports/{settlement,venue,repos,uow,market,ids}.go`, `internal/domain/events/{event,events}.go` (all flow events), `docs/decisions.md`, the FR-COM, FR-LIQ and FR-AUC rows of `docs/srs.md`.
- grep sweeps for `Trigger`, return-to-venue handling, ID generation and determinism hazards.

# Round 4 (final)

Reviewed commit 245317b (D-67, D-68, D-69) on main 52c8b55.

| Item | Result |
|---|---|
| R3-1 return to venue: rule, owner, order | resolved. D-67 states the state-based rule, Liquidation as owner (phase handler and every requeue path), and the Tick order, repeated in the `Scheduler.Tick` doc, `LiquidationReturnedToVenue`, `SettlementFailed`, `FillRefused`, FR-LIQ-11 and the state diagram. No signature change. |
| R3-2 cure/cancel after clear | resolved. D-68 option (a), documented on `Cure` and `Cancel`, FR-LIQ-08, FR-LIQ-12. No signature change. |
| Round 3 minor notes (price at decision, informational instruction price, Tick order) | resolved by D-69 and the doc edits. |

Re-scan: frozen packages (events, ports, app interfaces, shared, contracts/src/interfaces) were only touched in comments by 245317b. No new need for a frozen-interface change found for schedule, capacity, liquidation, escrow, auction, contracts or impact lanes.

Minor, non-blocking: the srs decision index lists D-67..D-69 before D-66; the interim `LiquidationQueued` followed by return at the Open sweep (D-67 d) should be covered by an L3 test; `AuctionRepo.Open` is keyed by asset, so Cure/Cancel must find the request inside that auction's orders (lane-local).

`make ci` (go 1.24.6): passes, gates selftest OK, forge fmt and forge test pass.

Verdict: pass. Lanes can proceed.
