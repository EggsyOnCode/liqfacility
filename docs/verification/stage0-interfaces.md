# Stage 0 interface review (independent)

Reviewer role: independent interface reviewer, standing in for the human sign-off. Read-only review of `internal/domain/events`, `internal/ports`, `internal/app` (service, command and view declarations), `internal/domain/shared` (ids, states, errors) and `contracts/src/interfaces/*.sol`, against `docs/srs.md` and `docs/decisions.md` (D-01..D-48).

## Verdict: FAIL (pass = false)

`make ci` is green (exit 0), and the mechanical rules hold. The signatures are not yet sufficient for lanes to proceed in parallel without interface changes. Eight gaps (G1..G8) would force a lane to add or change a frozen declaration, which D-42 turns into a halt. Four further ambiguities (A1..A4) would let two lanes build incompatible things. All are cheap to fix now and expensive after fan-out.

## Mechanical checks (all pass)

| Check | Result |
|---|---|
| `make ci` | exit 0: gofmt, vet, staticcheck, golangci-lint, `go test -race`, coverage gate (2 packages >= 90%, 11 without statements), archtest, traceability (stage0, 2 of 2), gates self-test, `forge fmt --check`, `forge test` |
| `float32`/`float64` in domain, ports, app (non-test) | none |
| `map[` in any port, command, view or event signature | none; every collection is a slice or a `...` list with a documented order |
| `time.Now` outside `adapters/clock` | none (two comment mentions only) |
| Non-stdlib imports in domain, ports, app | none (`rapid` appears only in tests) |
| Dependency rules 6.3 / D-18 | events import only shared; ports import only domain packages; app imports no adapter |
| Every SRS 3.4 event exists | yes, all 15, plus the D-46 additions |
| D-22 shape | `Settlement` has Lock/Unlock/Execute; `VenueGateway` has PublishPhase, MarkQueued, Positions, Notify (+ClearQueued); `SettlementInstruction` carries `VenueID` and `FillID`; Go and Solidity agree on every field they share |
| D-23, D-25, D-28 on-chain shape | `FillAlreadySettled`, `isFillSettled`, `validUntil` on PhaseOracle and queue marks, `BelowFloor` all present and consistent with the Go port docs |
| D-14 states, D-45 IDs | 10 states, 5 final, typed IDs with validating constructors |

## Gaps that need an interface change (blocking)

### G1. Partial fills and multi-leg settlement have no state model (FR-LIQ-06, FR-LIQ-13, FR-COM-06, FR-AUC-06, FR-AUC-07)
A request has one `RequestState`, but the SRS lets one request be partly `Settling` and partly `Queued` (FR-LIQ-06: fill the reserved part, queue the remainder at the head keeping the sequence). Three things are unresolved:
- Whether the remainder is a new child `Request` (new ID, same sequence) or the same aggregate. No event records a split. `LiquidationQueued.Quantity` "quantity now queued" and `RequestView.FilledQuantity` hint at "same aggregate", but then the single state field cannot say `Settling` and `Queued` at once.
- A reservation split across commitments (FR-COM-06) yields several legs with separate fill IDs and separate on-chain transactions. There is no cross-leg atomicity. If leg 1 settles and leg 2 fails after N retries, FR-LIQ-13 and `SettlementFailed` say "release the reservation and requeue the request", which contradicts the settled leg. `SettlementFailed.FillIDs` ("fills whose settlement failed") implies a subset, but no transition handles it.
- `AuctionCleared.Unfilled []RequestID` covers only wholly unfilled sell orders. A partially filled sell order has fills and a remainder, and the remainder quantity is nowhere.

Fix before fan-out: a decision (D-49) that fixes split-by-child versus same-aggregate, the per-leg failure rule, and `Unfilled` as `[]SellOrder` (request ID plus remaining quantity). L3 (liquidation), L5 (auction) and L2 (capacity) all depend on the answer.

### G2. `Settlement` cannot deposit or withdraw (FR-ESC-01)
D-22 says `Settlement` owns all money movement, but the port has no `Deposit` or `Withdraw`. `EscrowDeposited` and `EscrowWithdrawn` carry a `Receipt`, so a settlement call was intended. On-chain, `FacilityEscrow.deposit` and `withdraw` act on `msg.sender`, the provider, so the operator cannot execute a provider withdrawal at all. Without a decision, L4 (simledger) and the later evm adapter will diverge. Decide one model: either add `Deposit`/`Withdraw` to `Settlement` (simledger implements both, evm returns a documented "provider signs on-chain" path or uses test keys), or redefine the `Deposit`/`Withdraw` use cases as "observe the on-chain balance via `Balances` and record it".

### G3. `HaltFeed.ActiveHalts(at)` is point-in-time only (FR-MKT-03, FR-MKT-04, FR-MKT-05, D-09, D-11)
The reopening event for an in-session halt resumption needs the halt and its resumption. `ActiveHalts` excludes halts that already resumed, and the scheduler processes the interval (cursor, now] after a restart. A halt that started and resumed inside one interval, or a resumption between two ticks, is invisible, so FR-MKT-05 (exactly once across restart) cannot hold. Add `HaltsBetween(ctx, from, to)` (or change the contract so `ActiveHalts` returns halts overlapping a window). Also reconcile the `Halt.Resumption` doc ("zero while active") with `ActiveHalts` ("a halt that resumed is not active"): a halt with a known future resumption has no home.

### G4. No port persists the scheduler cursor or per-asset phase (D-11, FR-MKT-05)
`Scheduler` "persists a cursor", but `Tx`, the repos and every other port offer nowhere to store the cursor, the last published phase per asset, or the last published `validUntil`. M6 would have to add a port, which is a frozen-interface change. Add a small `SchedulerStateRepo` (Load/Save under optimistic version) to `Tx`. Also state where the scheduler gets its asset universe: `CapacityBookRepo.Assets` lists only assets that have a book, but requests can arrive for an asset with no book.

### G5. Shortfall and bad debt have nowhere to go (FR-LIQ-14, D-27, D-28, FR-BT-03)
FR-LIQ-14 says an underwater fill's "shortfall is recorded as bad debt". None of `LiquidationSettling`, `LiquidationFilled`, `LiquidationAuctioned`, `RequestStateChanged`, `SettlementReceipt` or `RequestView` carries a shortfall or bad-debt amount, though the contracts emit `badDebt`. FR-BT-03 reports bad debt, so the backtest needs it from the event stream or a view. Add `Shortfall shared.Money` to `LiquidationFilled` and `LiquidationAuctioned` (and a `HealthCheck` outcome on `LiquidationSettling` if the lane wants LTV recorded), and say whether `SettlementReceipt` reports venue-side bad debt.

### G6. A fully consumed commitment is pruned with no event to unlock funds or finalize its fee (FR-COM-08, D-15, FR-ESC-02)
D-15 prunes fully consumed commitments from the live set. `CommitmentExpired` is "raised at window end". If L2 prunes at consumption and raises nothing, no event ever tells Escrow to unlock the stress-margin excess (locked at stress price, paid at the fill's price) or to finalize the fee. If L2 keeps it live until the window end, the NFR-09 pruning claim weakens. Two lanes could read this differently. Either define `CommitmentExpired` as raised for every commitment at window end including consumed ones (prune afterwards), or add `CommitmentExhausted` carrying the final consumed quantity. The comment on `ReservationReleased` ("Escrow unlocks proportional funds") is also wrong as written: a released reservation returns capacity to a still-binding commitment, so funds stay locked. Remove or qualify it.

### G7. The evm watcher cannot resolve a position to a request (FR-LIQ-15, D-26)
The watcher (a driving adapter) learns `Cured(positionId)` and must issue `CureLiquidation{RequestID}`. `RequestRepo.ByPosition` is documented for the watcher, but repos are reachable only through `Tx` inside `UnitOfWork.Do`, which a driving adapter must not hold. `LiquidationService` offers only `Status(RequestID)`. Add a query to `LiquidationService`, for example `FindByPosition(ctx, venue, pos) ([]RequestView, error)`, or accept `PositionID` on `CureLiquidation` and `CancelLiquidation` as an alternative key.

### G8. No service or view for the reconciliation job (FR-ESC-04)
FR-ESC-04 requires a job that compares internal and settlement balances and reports breaks. There is no `Reconcile` method on any service, no `ReconciliationReport` or `Break` view, and no scheduler hook. Add it to `EscrowService` (or a new `ReconciliationService`) with the report type, otherwise L4 invents it inside a frozen package.

## Ambiguities that could make lanes incompatible (should be settled, may not need a signature change)

- A1. `Settlement.Lock` and `Unlock` take only `(provider, amount)`, and `FacilityEscrow.lock/unlock` match. A lost Lock receipt followed by a retry double-locks. D-23 made fills idempotent but not locks. Either document that the use case must read `Balances` before retrying, or add a lock reference (commitment or bid ID) on both sides. It also leaves bid locks unlinkable to a bid on-chain.
- A2. `FillLeg` has no `BidID` and `AuctionCleared` lists no bids, so Escrow cannot compute the unlock for a losing or partially filled bid (locked `LimitPrice x Quantity`, paid `ClearingPrice x filled`) from events alone. The auction needs an event (or a field) naming each bid's lock to release. `Auction.Withdraw` (FR-AUC-03, cured or cancelled during collection) also has no event, which breaks NFR-06 traceability for a state change; add `AuctionOrderWithdrawn`.
- A3. Dust at the floor (I9, D-13, D-28). Go computes `Proceeds = Quantity x Price` rounded down, and a floor `Price` rounded up at 6 decimals; on-chain, `usdcAmount x 1e36 / collateralQty` must be `>=` the unrounded-grid floor (rounded up at 1e36 scale). A fill priced exactly at the floor, which an auction clearing at a sell limit will often produce, can come out one micro-USDC below the on-chain floor and revert with `BelowFloor`, retrying until `SettlementFailed`. State the rule: the floor check tolerates one raw USDC unit, or Go sizes `Proceeds` to pass it.
- A4. `PositionView` is returned as a whole list per `(venue, asset)`. The fill-time health check (D-27) needs one position, and `RefVenue` has no enumeration (positions are keyed by borrower address), so the gateway would scan events for every fill. Add `Position(ctx, venue, pos) (PositionView, error)` to `VenueGateway`.

## Minor notes (no action required to start lanes)

- `PriceFeed.Latest` has no `at` argument, so replay correctness depends on the feed sharing the scheduler's cursor. Acceptable, but say so in the port doc, because catch-up ticks after a restart would otherwise read the newest price.
- `HealthFactor` is `BasisPoints` (0..10 000), so a venue-reported health above 1.0 is rejected by the constructor in the adapter, not by the sanity check. Fine, but document it.
- Zero `Price` is used as "none" (`AuctionCleared.ClearingPrice`, `ImpactPoint.AveragePrice`) although a zero `Price` is invalid by construction. Serialisers must treat the nil `big.Int` as absent.
- `Outbox` has `Append` only. NFR-06 needs the log readable; memstore can expose a concrete reader, but the audit and backtest metric code should not depend on a concrete type.
- SRS 3.4 lists `LiquidationReturnedToVenue` as raised by Auction; D-46 events and `events.go` say Liquidation. Pick one in the lane briefs.
- `LiquidationQueued` has no `ValidUntil`; the use case computes it. Fine, but queue marks must be refreshed before they lapse, so the scheduler tick owns a "refresh marks and phase" step. Mention it in the M6 brief.
- Solidity side: interfaces compile and match the Go routing; the venue-ID to address map is adapter configuration, which is not yet specified (no config key found in the interface review scope).

## Recommendation

Resolve G1..G8 and A1..A4 with one short decision batch (D-49..), amend the affected `ports`, `app` and `events` declarations plus the one Solidity item (A1 if a lock reference is chosen), re-run `make ci`, then re-review only the diff. After that the lanes are independent: the aggregate types are deliberately empty shells, and each lane owns its aggregate's method set, so no further cross-lane signature is shared.

## Commands run

- `make ci` with `PATH=$HOME/.gvm/gos/go1.24.6/bin:$PATH`: exit 0.
- grep sweeps for `map[`, `float32|float64`, `time.Now`, non-stdlib imports across `internal/domain`, `internal/ports`, `internal/app`: clean.
