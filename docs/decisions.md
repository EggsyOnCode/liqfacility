# Decision log

Decisions D-01..D-43 as approved in `docs/plan.md`. They are applied in place in `docs/srs.md`, tagged `[AMENDED D-xx]`. Agents record ambiguities and dependency requests at the end of this file.

## D-01

Module `github.com/EggsyOnCode/liqfacility`; binaries `liqfacility`, `liqctl`; `git init` this folder. Existing `scripts/`, `testdata/weekends/`, `.gitignore` (.env) kept.

## D-02

Go via gvm: `gvm use go1.24.6`; go.mod `go 1.24`. golangci-lint pinned via `go run`/tools.

## D-03

GitHub Actions + `Makefile`: gofmt, vet, staticcheck, golangci-lint (forbidigo bans `float64` in domain/app), `go test -race`, 90% coverage on domain+app, archtest, traceability, `forge test`.

## D-04

One strict YAML config (`gopkg.in/yaml.v3`, unknown keys error), all SRS tunables declared in M0.

## D-05

NYSE calendar YAML, versioned, 2025–2027, holidays + early closes.

## D-06

Domain takes injected `*time.Location`; `cmd` imports `time/tzdata`.

## D-07

`Reopening` is a real phase: reopening event → event + auction duration. Same in Go and PhaseOracle.

## D-08

Overnight (after Sunday Reopening window, before 09:30) is `Closed`; weeknight 20:00 raises nothing.

## D-09

Halt ⇒ Closed; in-session resumption ⇒ reopening event, Reopening clipped at close; off-session resumption ⇒ no event.

## D-10

`MarketCalendar.Session(day) (open, close, ok, err)`; half days Closed after early close.

## D-11

Pure `schedule.Transitions(from, to)`; M6 scheduler persists a cursor for restart exactly-once.

## D-12

Value objects wrap immutable `big.Int`; Price>0 (6dp), Quantity≥0 (18dp), Money signed (6dp). Adapters convert external decimals (Chainlink 8, xStocks 8, mock ERC-20 18) with an explicit rounding mode; no implicit conversion anywhere.

## D-13

Every lossy op takes explicit `RoundDown`/`RoundUp`; `DiscountedPrice` rounds down.

## D-14

LiquidationRequest has **10 states**: Pending, Reserved, Queued, InAuction, Settling, Filled, Auctioned, ReturnedToVenue, Cured, Cancelled(reason: VenueCancelled or LiquidatedElsewhere). Settling sits between Reserved→Filled and InAuction→Auctioned. New venue `Cancel` command.

## D-15

One `CapacityBook` per asset; window is a commitment attribute; repo keyed by asset. Expired / fully consumed commitments pruned from the live set (kept in event history) so NFR-09 holds as the book ages.

## D-16

`PostCommitment` reads `PriceFeed.Latest`, checks staleness, stress price = latest×(1+margin); stale ⇒ `ErrStalePrice`.

## D-17

Fee recorded at Posted→Active using that tick's reference price; escrow does not cover fees.

## D-18

`ports` may import domain aggregates (repos return them); archtest encodes this.

## D-19

Liquidators register as `ProviderAccount`s with no commitments; any registered escrow-backed bidder may bid.

## D-20

`replayopens` and `replayfeed` move into M6.

## D-21

No pre-reservation; flat fee per window.

## D-22

`Settlement` owns all money/token movement incl. `Lock/Unlock`; `VenueGateway` owns phase publish, queue marking, position reads, `Notify`; `VenueNotifier` and `VenueGateway.SettleFill` removed. `SettlementInstruction` carries venue ID; evm adapter routes RefVenue → `FacilityEscrow.settleFill`, Morpho → `MorphoClosedMarketAdapter`.

## D-23

Fill goes through `Settling`; `Filled` only on receipt. Every fill has an on-chain fill ID; `settleFill` rejects duplicates; adapter checks “already settled?” before retry ⇒ idempotent even with lost receipts. Settling reservations ignore TTL. After N failed retries: release, requeue at head, `SettlementFailed`.

## D-24

On-chain `FacilityEscrow` = balance truth; Go `ProviderAccount` = lock ledger. `PostCommitment` calls `Settlement.Lock`, waits for receipt, then domain `Post`; on Post failure the use case unlocks (compensation). FR-ESC-04 reports, never auto-fixes.

## D-25

PhaseOracle phase carries `validUntil`; expiry ⇒ Open. RefVenue queue marks (withdrawal blocks) also lapse at expiry.

## D-26

Driving `evm` watcher turns `Cured` events / position polls into `Cure` or `Cancel(LiquidatedElsewhere)`; acts only after N confirmations (default 10 on Base).

## D-27

Health check at **fill time** with the fill's reference price: fill allowed iff discount < 1 − LTV; submission keeps a sanity check. Underwater (LTV ≥ 1): fill allowed to cap loss, shortfall recorded (D-28). Per-market discount cap; Morpho cap ≤ 1 − LLTV.

## D-28

`settleFill` enforces implied price ≥ oracle×(1−maxDiscount). Fills sized so USDC paid ≤ remaining debt; excess-to-borrower path is a safety net, paid in USDC. Shortfall = bad debt socialised to suppliers (Morpho style).

## D-29

Fork tests run offline from a committed `anvil --dump-state` at a pinned block; refresh script.

## D-30

Mock ERC-20 stock token with optional transfer-allowlist mode (default off); one test covers provider eligibility for restricted tokens.

## D-31

Fork Morpho Blue on Base.

## D-32

24/7 feed = Hyperliquid perps, named “perp-reconstructed reference” everywhere; if Chainlink 24/7 values exist for a weekend, report compares both.

## D-33

Impact model = empirical curves (Kraken book walk, Jupiter quotes); interpolation **understates** impact (conservative for baselines); sweep 0.5×/1×/2× and report all three. FR-BL-05 amended; CPMM/tick math dropped.

## D-34

Baseline B sells at open into underlying-market depth (configurable participation-rate impact). New Baseline E: 24/7 feed + continuous weekend DEX liquidation.

## D-35

Stress weekend iff Monday gap OR worst weekend perp drawdown from Friday close crosses threshold (5%, top-up at 3%, labelled); report the triggering criterion.

## D-36

Positions from Kamino/xStocks **and Aave V4 Base Equities Hub** totals in `testdata/weekends/positions.yaml`; configurable LTV distribution (default 50% → market max) + sensitivity run; report states today's book is replayed on historical weekends, some predating the markets.

## D-37

`docs/srs.md` is the only spec agents read; amendments tagged `[AMENDED D-xx]`.

## D-38

Glossary additions; fix §10.2 “auction on-chain” wording; §1.2 notes Morpho borrower opt-in.

## D-39

§11 amended: after Stage 0 freeze, M1–M5, Solidity and impact model run in parallel lanes, each with its own exit gate.

## D-40

Agents commit on worktree branches (FR IDs in messages, no Claude co-author trailer); nothing merges to `main` or gets tagged until the user reviews the merge diff.

## D-41

One Workflow run per stage/wave (≤ ~10 agents), user review between.

## D-42

Spec ambiguity ⇒ agent halts its lane and appends to `docs/decisions.md`; lane waits for the user.

## D-43

MVP auth: hashed API keys in config per provider/venue. Prometheus + OTel in M6 with stdout exporter. No pgstore.

## Provisional decisions (added during implementation)


PROVISIONAL D-44: How do repositories expose the optimistic version, given aggregates have no setters? -> `Load` returns `(aggregate, version, error)` and `Save` takes the key and `expectedVersion` (0 = create; mismatch = `ErrConflict`); `Load` of a missing key wraps new `shared.ErrNotFound`. (interface designer, SRS 7.2 shows `Load(...) (*capacity.Book, error)` and `Save(ctx, b, expectedVersion)`; the version and key must come from somewhere, and the stub aggregates have no accessors.)

PROVISIONAL D-45: Typed identifiers and shared enums. -> `shared` gains `ProviderID, CommitmentID, ReservationID, RequestID, PositionID, VenueID, BidID, AuctionID, FillID` (validated string types), `RequestState` (10 states, D-14), `CancelReason`, `AuctionState`, and `ErrNotFound`. They live in `shared` because events, ports and app all need them and contexts may not import each other. (interface designer; additive to the frozen kernel.)

PROVISIONAL D-46: Which events exist beyond SRS 3.4? -> Added for NFR-06 auditability and so lanes need not extend a frozen package: `ProviderRegistered, EscrowDeposited, EscrowWithdrawn, EscrowLocked, EscrowUnlocked, FeeAccrued, FeeFinalized, CommitmentActivated, CommitmentCancelled, ReservationConsumed, LiquidationEnteredAuction, LiquidationAuctioned, AuctionOpened, BidPlaced`. `LiquidationQueued` carries a `QueueReason` and covers every queue entry (initial and head requeue), so there is no separate requeue event. `MarketPhaseChanged` carries `Trigger` (regular open, weekend resumption, halt resumption) so FR-LIQ-11 can tell the regular-open auction apart. A fill is a `FillLeg` (one fill ID, one provider); a request filled by several providers has several legs and several `SettlementInstruction`s. (interface designer)

PROVISIONAL D-47: Additions to ports beyond SRS 7.2 and 10.5. -> `VenueGateway.MarkQueued` takes the `VenueID` (positions are not globally unique); `VenueGateway.ClearQueued` added so FR-VEN-05 can re-enable liquidation before a mark lapses; `Settlement.FillSettled(fillID)`; `Tx` exposes repos, an `Outbox` and an `IdempotencyStore` (NFR-05 needs somewhere to record keys); `RequestRepo.ByAsset/ByPosition` return IDs, not aggregates, so versions are not lost; `Halt` lives in `domain/schedule` because the pure phase function needs it. LTV and health are not carried as `BasisPoints` in `PositionView` because an underwater LTV exceeds 10 000 bp (D-27); the command `HealthFactor` is `BasisPoints` where 10 000 = 1.0, so a submission at or above 1.0 fails the sanity check. (interface designer)

PROVISIONAL D-48: Solidity fill path. -> `FacilityEscrow.settleFill(Fill)` dedupes the fill ID, runs the floor check against the venue's `oraclePrice()` (Morpho 1e36 convention), debits locked USDC, transfers it to the venue and calls the common `IFacilityVenue.settleFill(positionId, collateralQty, usdcPaid, collateralReceiver)`; `IRefVenue` and `IMorphoClosedMarketAdapter` both extend `IFacilityVenue`, so Go routes by venue ID to a venue address and both paths share fill-ID idempotency. `RefVenue.settleFill` takes `usdcPaid` (not `debtRepaid`) and returns `(debtRepaid, excessToBorrower)`, and gains a `collateralReceiver`. `IRefVenue.clearQueued` added (FR-VEN-05). `positionId` is the borrower address left-padded to 32 bytes; `fillId` is keccak256 of the Go FillID text. (interface designer)

PROVISIONAL D-49: How are partial fills and multi-leg settlement modelled (review G1)? -> Split by child. One request has exactly one `RequestState`. When part of a request leaves its path (partial reservation, partially filled auction order, some legs failed after N retries) Liquidation raises `LiquidationSplit`: the parent keeps the quantity on the current path and a new child request (new ID, same sequence, eligibility, venue, position, asset and max discount, so I5 and the queue mark are unchanged) carries the remainder and joins the queue head through `LiquidationQueued`. Settlement is per leg: each leg settles or fails on its own after N retries, and the request's outcome is decided once every leg is final. If no leg settled the request itself goes Settling to Queued; if some settled, the parent keeps the settled quantity and becomes Filled or Auctioned with only the settled legs, and the failed quantity becomes a child (`SettlementFailed` names both). `AuctionCleared.Unfilled` is `[]SellOrder` carrying remaining quantities. `ReservationConsumed` is raised on a leg's receipt; reservations stay Held while Settling. (interface designer, review round 1)

PROVISIONAL D-50: Who executes deposit and withdraw (review G2)? -> `Settlement` gains `Deposit` and `Withdraw`, so it owns all money movement as D-22 says. On-chain `FacilityEscrow.deposit/withdraw` act on `msg.sender`, so the evm adapter signs them with the provider's key from adapter config (MVP sandbox custody, documented in `IFacilityEscrow`); simledger moves ledger balances. They are not idempotent on the settlement layer: the use case compares `Balances` before retrying and the IdempotencyStore answers repeated command keys. A provider that signs on-chain itself is visible through reconciliation. (interface designer)

PROVISIONAL D-51: Halt visibility between ticks (review G3). -> `HaltFeed.HaltsBetween(from, to)` returns every halt overlapping the window (from, to], including halts that started and resumed inside it; a resumption R is in the window iff from < R <= to. `Halt.Resumption` is zero only while no resumption is known; a known future resumption stays active until it passes. The scheduler reads `HaltsBetween(cursor, now)` so halt resumptions fire the D-09 reopening event exactly once across restarts. (interface designer)

PROVISIONAL D-52: Scheduler persistence (review G4). -> `ports.SchedulerStateRepo` (in `Tx`) stores `SchedulerState`: the cursor, per asset the last emitted phase, last published validUntil and publication time, and the last reconciliation time. `Load` of a never-saved store returns the zero state at version 0; a zero cursor means the first `Tick` records the phase at now without emitting a transition. The asset universe is `ports.AssetUniverse` (the configured asset list, a config key added by M6), not `CapacityBookRepo.Assets`, which is removed; Submit, PostCommitment and PlaceBid reject other assets with `ErrNotFound`. (interface designer)

PROVISIONAL D-53: Shortfall and bad debt (review G5). -> `LiquidationSettling` carries `Underwater` and `ExpectedShortfall` from the fill-time health check; `SettlementReceipt.BadDebt` carries the venue-recognised write-off per fill (on-chain `badDebt`, now a third return of `settleFill` and a field of `FacilityEscrow.FillSettled`); `LiquidationFilled`, `LiquidationAuctioned`, `RequestStateChanged` and `RequestView` carry `Shortfall`, the sum over settled legs. FR-BT-03 reads it from those events. (interface designer)

PROVISIONAL D-54: Fully consumed commitments (review G6). -> New event `CommitmentExhausted`, raised when the last unit of a commitment is consumed, at which point Capacity prunes it (D-15). Escrow releases the remainder of the commitment's lock and finalises the fee on it, as on `CommitmentExpired` (which is raised only for commitments still live at window end). `ReservationReleased` moves no money. (interface designer)

PROVISIONAL D-55: Lock references and idempotent locks (review A1). -> `Settlement.Lock(ref, provider, amount)` and `Unlock(ref)` take a `LockRef` (purpose plus commitment or bid ID; on-chain `keccak256("commitment:<id>")` as bytes32). Lock is idempotent per ref (same provider and amount is a no-op returning `AlreadySettled`; different values are `ErrConflict`/`LockConflict`). Unlock releases the whole remainder and is idempotent; there is no partial unlock. A fill names the lock it draws on (`SettlementInstruction.Lock`, `Fill.lockRef`), so a lock's remainder is what Unlock releases. `FillLeg` carries `CommitmentID` or `BidID`. (interface designer)

PROVISIONAL D-56: Auction bid locks and order withdrawal (review A2). -> `AuctionCleared.Bids` lists a `BidOutcome` per bid (filled quantity; zero for losers). Escrow releases a losing bid's lock at once and a filled bid's lock after each of its legs settled or failed. New event `AuctionOrderWithdrawn` records a sell order withdrawn from a collecting auction because its request was cured or cancelled (NFR-06). (interface designer)

PROVISIONAL D-57: Rounding dust at the price floor (review A3). -> The on-chain floor check tolerates ONE raw USDC unit: `(usdcAmount + 1) x 1e36 >= floor1e36 x collateralQty`. Go keeps D-13 (floor Price rounded up, Proceeds rounded down) and does not adjust Proceeds; simledger applies the same tolerance so both settlement layers accept the same fills. (interface designer)

PROVISIONAL D-58: Read and report surface (review G7, G8, A4). -> `LiquidationService.FindByPosition(venue, position)` returns the views of all requests of a position (children included) so the evm watcher can resolve a position to requests. `EscrowService.Reconcile` returns a `ReconciliationReport` of `ReconciliationBreak`s (ledger vs settlement, total and locked per provider), never fixes anything, and is called by the scheduler at a configured interval (new config key in M6) and on demand. `VenueGateway.Position(venue, position)` is the primary single-position read for the fill-time health check; `Positions` stays for venues that can enumerate. (interface designer)

PROVISIONAL D-59: Fill-time outcomes: refusal and debt cap (review round 2, N1). -> The D-27 health check is evaluated once per decided fill, on the fill's highest leg discount; a fill with any leg at or above 1 - LTV is refused as a whole and never reaches Settling. New event `FillRefused` (request, auction ID if any, refused legs and fill IDs, reference price). Capacity releases the legs' slices (new `ReleaseReasonFillRefused`); the request returns Reserved to Queued or InAuction to Queued at the head keeping its sequence via `LiquidationQueued` with new `QueueReasonFillRefused`; it is not retried before a reference price observed after the refusal exists, so no loop inside one tick. For an auction fill the refused legs count as final, so Escrow releases the bid lock (`BidOutcome` doc lists the final states: settled, failed, refused, dropped). A D-28 debt cap sizes legs below the reservation or sell order: `LiquidationSettling.DebtCapped`, `UnsoldQuantity` and `DroppedFillIDs` say so; the request's quantity becomes the sum of its legs, no child is created and nothing is requeued (the debt is covered); Capacity releases the unused part of each slice with new `ReleaseReasonDebtCapped`; the bid lock's undrawn rest is released by Unlock as usual. (interface designer, review round 2)

PROVISIONAL D-60: Window end versus Held and Settling reservations (N2). -> At window end Capacity makes no new reservation on the commitment, lets its Reserved slices lapse by TTL (a slice released after window end lapses with the commitment: new `ReleaseReasonWindowEnded`) and lets its Settling slices resolve by receipt or failure. `CommitmentExpired` is raised once the commitment is past window end and none of its slices is Held (at window end itself if there is none), and only then does Escrow release the lock remainder and finalise the fee. The lock is untouched until then, so `settleFill` never meets a released lock. The wait is bounded: TTL for Reserved, 1 + MaxRetries attempts for Settling. `Settlement.Unlock` stays whole-remainder (D-55). (interface designer)

PROVISIONAL D-61: Settlement retry is tick-driven (N3). -> `Settlement.Execute` makes one attempt and never sleeps; `ports.Clock` stays `Now()` only. Each Settling request keeps per leg the attempt count and next-attempt instant on the Request aggregate (lane L3): the first attempt is due at the decision instant, a failed attempt schedules the next `Settlement.RetryBackoff` later, a leg is failed after 1 + `MaxRetries` attempts. New `app.SettlementDriver.RunDue(ctx, now)` (implemented by Liquidation) is called by `Scheduler.Tick`; it also resumes Settling requests after a restart, since the state is persisted. Execute is called outside any Tx. The backtest therefore replays retries deterministically from the ticks it drives. (interface designer)

PROVISIONAL D-62: Zero Money and Quantity (A1). -> The Go zero values `Money{}` and `Quantity{}` are invalid. `shared.ZeroMoney()` and `shared.ZeroQuantity()` build a valid zero, `Money.IsZero()` added; every field documented as zero in events, receipts, views and commands holds one of them. The only unset-by-design value is a `Price` that does not apply (`AuctionCleared.ClearingPrice` without a clearing). Byte-identical reports depend on this. (interface designer)

PROVISIONAL D-63: Reservation identity and atomic pin (A2). -> `FillLeg.ReservationID` is set for commitment fills (empty for auction fills); Capacity consumes or releases the slice by it. The fill decision is one `UnitOfWork.Do` that re-checks the slices are Held, pins them Settling in the CapacityBook, moves the request to Settling and appends `LiquidationSettling`; the pin is part of the decision, not a reaction to the event, so the TTL tick cannot release a slice in between (I1). Optimistic versions make a racing TTL release and the pin conflict, and the loser retries from the new state. (interface designer)

PROVISIONAL D-64: Address resolution in the evm adapter (A3). -> `Settlement.RegisterProvider(provider, settlementAddress)` is called by `CapacityService.RegisterProvider`; the evm adapter validates it against `config.EVM.Providers` (id, address, `signer_key_env` naming the env var that holds the key, never the key) and simledger records it. VenueID resolves through `config.EVM.Venues` (id, kind ref or morpho, address); AssetID already carries the token address; contract addresses (`escrow_address`, `stablecoin_address`, `phase_oracle_address`, `operator_key_env`) are config keys. The text form of an evm PositionID is the borrower address, "0x" plus 40 hex digits (lower case when produced; any case accepted and normalised); the on-chain id is that address left-padded to 32 bytes (D-48). Config addresses are optional so simledger runs need none. (interface designer)

PROVISIONAL D-65: Queue mark with sibling requests (A4). -> The queue mark is per (venue, position). After any transition that would clear it, the use case loads `ByPosition` in the same Tx: if any request of the position is non-final (Pending, Reserved, Queued, InAuction, Settling), it calls `MarkQueued` to refresh validUntil instead of `ClearQueued`; it clears only when none is left. A Filled parent with a Queued child keeps the mark. The Scheduler refreshes `MarkQueued` for every position with a live request before validUntil lapses. (interface designer)

PROVISIONAL D-66: Remaining review items (A5 to A9). -> (a) `CureLiquidation` and `CancelLiquidation` carry `VenueID`; a request of another venue returns `ErrNotFound`, which also hides foreign IDs (NFR-07). (b) A deployment has one `PhaseOracle` shared by all venues, so `PublishPhase` has no VenueID; the address is `config.EVM.PhaseOracleAddress`. (c) Order of `VenueGateway.Positions`, `MarketCalendar.Holidays`, `ProviderAccountRepo.List` and every port list without a documented order: ascending, by ID string bytewise. (d) `AuctionService.Indicative` is computed on read, at the latest `auction.indicative_interval` boundary after auction open at or before now, from bids placed at or before that boundary; `PublishedAt` is that boundary. No stored publication. (e) `scheduler.cursor_file` is removed (D-52); `scheduler.reconciliation_interval` (default 5m) and top-level `assets` (symbol, chain, address; empty serves nothing) are added. (interface designer)

PROVISIONAL D-67: Return to venue rule and Tick order (R3-1). -> (a) Rule: a request that is Queued, or is about to be requeued, while the asset's phase is `Open` is `ReturnedToVenue`. "Phase" is the phase the Scheduler last applied and published for the asset (`AssetPhaseState.Phase`, i.e. the last `MarketPhaseChanged`), never a value recomputed from the calendar, so the rule does not depend on the instant's arithmetic; `Submit`'s `ErrMarketOpen` reads the same source. (b) Owner: Liquidation, in two places: its `MarketPhaseChanged` (To == Open) handler returns every Queued request of the asset, and every requeue path (`AuctionCleared.Unfilled`, `SettlementFailed`, `FillRefused`, TTL expiry, split remainders, `CapacityExhausted`) checks the phase in its own Tx and, when `Open`, moves the request (or child) straight to `ReturnedToVenue`, raising `LiquidationReturnedToVenue` instead of `LiquidationQueued` (the reservation is released as usual, no queue mark is set, D-65 sibling check applies). (c) Event order at a shared instant is fixed in `Scheduler.Tick`: auction clear and Liquidation's reactions, then the phase transition and the return sweep, then auction open for a transition into Reopening; Tick then runs TTL, window end, `RunDue`, mark refresh and reconciliation in that order, assets ascending by ID. The EventPublisher is synchronous, so a decision taken in a tick is first attempted by `RunDue` in the same tick. (d) Consequences: the Sunday or holiday-eve auction ends in `Closed`, so its unfilled orders requeue (FR-AUC-07); the regular-open and in-session halt-resumption auctions end in `Open`, so their unfilled orders are returned (an interim `LiquidationQueued` with `QueueReasonAuctionUnfilled` is raised first, then the return, which keeps the stream canonical). No `Trigger` field is added to the auction events. (interface designer)

PROVISIONAL D-68: No cure or cancel of an InAuction request after clear (R3-2). -> Option (a). `Cure` and `Cancel` of a request `InAuction` are accepted only while its auction is Collecting (`AuctionRepo.Open` finds it; the auction aggregate leaves that state in the same Tx that appends `AuctionCleared`, so there is no gap). After the clear, until Liquidation's fill decision resolves the request (to `Settling`, back to `Queued` or `ReturnedToVenue`), they return `ErrInvalidTransition`, like `Settling`. Hence every leg of `AuctionCleared.Fills` reaches Settling, `FillRefused` or `DroppedFillIDs`, and every filled bid lock is released. The venue-side watcher and the venue treat the rejection as retryable: once the decision lands, the request is in `Settling` (still rejected, then final) or `Queued` (accepted). No signature change. (interface designer)

PROVISIONAL D-69: Minor clarifications (R3 minor notes). -> (a) The auction fill-time health check uses the reference price read at the decision instant, the same as for commitment fills; the price at `AuctionOpened` only fixes the sell-order floors. `FillRefused.ReferencePrice` is that price. (b) `SettlementInstruction.ReferencePrice` is informational on chain; `settleFill` reads its own oracle and implementations must not enforce the field. (c) Tick sub-step order is in D-67 (c) and in the `Scheduler.Tick` doc; M6 owns its implementation. (interface designer)

PROVISIONAL D-70: Order of the commitment-fill checks and event aggregate IDs (L3-liquidation). -> (a) The D-27 health check runs before the FR-LIQ-05 discount-maximum check, so a leg below the health bound is a refusal (FillRefused, requeue) and only a healthy fill can fail with ErrDiscountExceedsMaximum; an underwater fill (LTV >= 1) skips the maximum-discount check because capping the loss outranks the venue floor (the tests require both). (b) Every event raised by one aggregate method carries the raising request's ID as AggregateID, including the child's LiquidationQueued or LiquidationReturnedToVenue after a split (the child ID is in the payload RequestID); the tests assert req-1 on the whole DecideFill result. (c) DroppedFillIDs lists dropped legs for auction fills only, as the event doc says; commitment legs dropped by the debt cap are found by Capacity by diffing the decision legs against LiquidationSettling.Legs. (lane L3-liquidation, reversible and local to the liquidation package)

OPEN (not blocking): memstore must return independent copies on `Load`; aggregates will need a snapshot/clone mechanism chosen by lanes L2/L3/L5 (not part of the frozen surface).

PROVISIONAL D-L1a: Which 20:00 resumptions are reopening events (FR-MKT-04, D-08). -> The 20:00 New York resumption on date D is a `weekend_resumption` event iff D is not a trading day, D is not a Saturday, and D+1 is a trading day. So Sunday before a trading Monday, the evening of a weekday holiday whose next day trades (Thanksgiving Thursday, Monday holidays: Monday 20:00), and no other. Friday holidays (Good Friday, July 3) and the Sunday before a Monday holiday raise nothing; the next event is the following Sunday or holiday evening. Weeknight 20:00 on trading days raises nothing. "Holiday-eve" is read as the evening of the holiday. (L1-schedule, test author; reversible, local)

PROVISIONAL D-L1b: Schedule domain API and tie-breaks (FR-MKT-01..06, D-11). -> `schedule.NewMarket(Config{Location, AuctionDuration, Sessions})` with `SessionSource` (the ctx-free view of `MarketCalendar.Session`; the app adapts it, domain stays pure); `Market.PhaseAt(asset, at, halts)`, `Market.Transitions(asset, from, to, halts)` over the half-open window (from, to], `Transition.Event`, `Market.Advance`. Tie-breaks: halts of one asset are unioned (overlapping or adjacent halts resume once, at the last end); a halt in force at an event instant suppresses the event; a halt resumption exactly at 09:30 or Sunday 20:00 is reported as `regular_open` / `weekend_resumption`, not `halt_resumption`; resumption exactly at the close is off-session; `ValidUntil` is the instant of the next transition (for an open-ended halt, only required to be after the queried instant); `MarketPhaseChanged` event IDs are deterministic from asset and instant. Calendar data outside the loaded years is an error wrapping `shared.ErrNotFound` (no silent trading day). (L1-schedule, test author; reversible, local)

PROVISIONAL D-L1c: `ValidUntil` under a halt (FR-MKT-03, D-25). -> `ValidUntil` is the instant of the next transition after the queried instant (a halt resumption outside a session is not a transition). Exception pinned by `TestFR_MKT_03_HaltOverWeekendSuppressesSundayEvent`: while a halt is in force over a halt-free Reopening window, it is capped at the halt's resumption. With no transition in sight (open-ended halt, end of calendar data) it is the instant plus 24h, a re-evaluation interval. A Reopening window that would start or continue under a halt is dropped or truncated, never resumed after the halt; a resumption strictly inside a session (after the open, before the close) starts its own `halt_resumption` window clipped at the close. A weekend window longer than the gap to the next open is clipped at that open, and adjacent same-phase pieces merge (first trigger wins). (L1-schedule implementer; reversible, local)

BLOCKED D-L1d (test defects, not frozen-interface changes; the tests were left untouched): three tests of the red commit cannot pass for any implementation. (1) `TestD11_WindowsAreAdjacentWithoutOverlapOrGap` demands "well over 1000" transitions in 2026 with three halts, but the same suite pins 251 regular opens and 54 weekend resumptions with no no-op transitions: 250*3 + 54*2 = 861 (+3 for the in-session halt = 861); 1000 would need four transitions per trading day. (2) `TestD51_HaltsBetweenSemantics/starts_after_to` builds its row with `time.RFC3339`, which drops the nanosecond, so the row is byte-identical to `start exactly at to belongs` (13:00:00Z) yet expects the opposite result. (3) `TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks` expects the Reopening to Open transition at 15:25 from window (15:20, 15:40] with `HaltsBetween(15:20, 15:40)`, but D-51 (and `TestD51_HaltsBetweenSemantics`: resumption exactly at from is excluded) returns no halt there, and a halt-free schedule is Open at 15:20, so the end of a halt-resumption window that straddles a tick boundary is never emitted. Design gap for the scheduler lane: either the Scheduler keeps the last phase and emits the pending Reopening end itself, or D-51 must also return halts whose resumption + auction duration is after `from`. Needs an owner decision. (L1-schedule implementer)

PROVISIONAL D-L1e (fix round 2): status of D-L1b and D-L1c. -> Both remain PROVISIONAL and need owner ratification, in particular the invented 24h re-evaluation interval of D-L1c (the only value that is not derived from the spec). D-L1d items (1) and (2) are test defects for the test author (bound 1000 -> at most 800; `starts_after_to` row must start at least 1s after `to` because the CSV is RFC3339 seconds). D-L1d item (3) remains an open owner decision (D-51 widening vs the M6 scheduler persisting last phase/validUntil per D-52); no production change was made for it, since widening HaltsBetween contradicts `resumption exactly at from is excluded`. (L1-schedule implementer)

BLOCKED D-L1f (fix round 3): status of D-L1d and the gates. -> No production change is possible for D-L1d (1)-(3): (1) and (2) are defects inside red-commit test files (bound 1000 -> at most 800; `starts_after_to` row needs `to`+1s), which the implementer may not edit; they await a new red commit by the test author. (3) is an owner decision: `TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks` needs a halt whose resumption is before `from`, which `TestD51_HaltsBetweenSemantics/resumption exactly at from is excluded` forbids, and widening by resumption + auction duration is not available to the feed (it does not know the auction duration). Options: widen D-51 with an `auctionDuration`-aware window in the scheduler (HaltsBetween(from - auction, to)) and drop earlier ones in the scheduler, or M6 persists last phase and validUntil (D-52). Scratch-copy mutation run with those three tests skipped: efficacy 100.00% (201 killed, 0 lived, 21 not covered, the schedule ones in timeline.go lines 16-20, 87-89 are exercised only by the skipped D-11 test). Files `filecalendar/trailing_doc_test.go` and `schedule/validity_extra_test.go` are additive and must be re-committed by the test author in a red commit, or test_integrity needs a recorded exception. D-L1a/b/c/e stay PROVISIONAL, the 24h re-evaluation interval of D-L1c in particular. (L1-schedule implementer)
PROVISIONAL D-L2-01: Weighted average discount rounding direction (FR-COM-06 says "rounds in the facility's favour", D-13). -> RoundDown: the lower discount is the one that costs the liquidated position less, so the average of the slice discounts is floored. (L2-capacity test author; reversible and local to `Book.Reserve`, pinned by TestD13_WeightedAverageDiscountRoundsDownProvisional.)
PROVISIONAL D-L2-02: Capacity aggregate API shape. -> `capacity.Book` exposes `Post, Cancel, Reduce, Activate(now, ref), Reserve, Release(id, reason, now), Pin(id, fillQty, now), Consume(id, fillQty, now), Tick(now), Curve(now)` plus read views (`Commitment`, `Commitments`, `Reservation`, `ReservationsFor`, `LiveCount`, `Clone`); every behaviour method returns the events it raised. `Pin` is the D-63 Held to Settling step (a smaller fillQty releases the rest with `ReleaseReasonDebtCapped`, D-59); Cancelled commitments are pruned like Expired and Exhausted ones; releases at or after window end carry `ReleaseReasonWindowEnded` (D-60). Declared in `internal/domain/capacity/api.go` by the test author. (L2-capacity, SRS 3.2 names only Post/Reserve/Release/Consume.)
PROVISIONAL D-L2-03: `Book.Reduce` before window start (FR-COM-04 only fixes the after-start rejection; the event catalogue has no reduction event). -> Rejected with `ErrInvalidTransition`: the provider cancels and posts again, so every change to a commitment stays visible as an event. After window start it is `ErrWindowBinding` (I2). (L2-capacity implementer, reversible and local to `Book.Reduce`.)
PROVISIONAL D-L2-04: Identifiers, clock and ID reuse inside the book. -> Event IDs are `<asset>#e<n>` and reservation IDs `<asset>#r<n>` from per-book counters (same history gives the same IDs, NFR-06); a commitment ID is never reusable after pruning (`ErrConflict`), so downstream escrow never sees one ID twice; `CommitmentView.Available` is computed against the latest `now` any successful call carried (views take no clock). A commitment whose window has already ended is not activated (Tick expires it as never activated). (L2-capacity implementer, local to the capacity package.)
PROVISIONAL D-L2-05: Open owner question on D-L2-01. -> Flooring the average discount (a lower discount means a higher discounted price, which favours the facility's inflow) points the same way as D-13 only if "facility's favour" means a higher price for the liquidator; D-13 floors the price itself (the opposite direction). Kept as RoundDown, pinned by the test; flipping is a one-line change in `Book.reservedEvent` and must be decided before M6 consumes `AverageDiscount`. (L2-capacity implementer, NEEDS OWNER CONFIRMATION)
PROVISIONAL D-L2-06: `Tick` raises `CommitmentExpired` for a `Posted` commitment whose window ended without activation (zero consumed, full quantity expired). -> This is outside the SRS 5.2 Commitment table (`Posted` has only `Active` and `Cancelled` exits) and is added to it so Escrow can unlock the lock and finalise the fee of a commitment that never activated; no fee is recorded because there was no activation (D-17). SRS 5.2 is annotated. (L2-capacity implementer, NEEDS OWNER CONFIRMATION)
PROVISIONAL D-L2-07: Clarification of D-60. -> `CommitmentExpired` waits until none of the commitment's slices is Held OR Settling (the D-60 prose names Held; Settling slices are the D-63 pinned form of a Held slice and are resolved by receipt or failure first). The wait stays bounded as D-60 says. (L2-capacity implementer)

PROVISIONAL D-90 (orchestrator, pending user confirmation): Halt look-back across tick boundaries (L1 BLOCKED D-L1f, FR-MKT-05). -> A halt that resumed at or before `from` still shapes the phase inside (from, to] because its Reopening window runs to resumption + reopening auction duration. Callers of `schedule.Transitions(from, to)` therefore query `HaltFeed.HaltsBetween(from - reopening_auction_duration, to)` and pass all of them; `Transitions` documents that requirement and uses halts resumed before `from` only to determine the phase at `from` and any Reopening->Open transition inside the window. No port signature change (D-51 semantics unchanged). The M6 scheduler applies the same look-back.

PROVISIONAL D-91 (orchestrator): Test-integrity gate semantics. -> Between a red commit and later commits, modifying, deleting or renaming an existing test file fails the gate; ADDING new test files is allowed and listed, because implementers in verifier-fix rounds may add tests for gaps the verifier found. Red-authored tests remain immutable for implementers. Defective red tests are corrected only by a test-author agent in a new commit prefixed `red-fix:`.
PROVISIONAL D-L4-01: Escrow aggregate API shape. -> `escrow.ProviderAccount` is constructed by `NewProviderAccount(id, name, address, now)` (raises ProviderRegistered) and exposes `RecordDeposit, RecordWithdrawal, RecordLock, RecordFillSettled, RecordUnlock, CheckFunded, AccrueFee, FinalizeFee` plus read views (`Total, Locked, Free, Ledger, AccruedFees, Lock, Locks, Fee, Clone`); every behaviour method returns the events it raised. Pure helpers `RequiredEscrow`, `InstructionForFill`, `Reconcile` live beside it; the domain mirrors `ports.LockRef` and `ports.SettlementInstruction` as `escrow.LockRef` and `escrow.Instruction` because the domain cannot import ports. The ledger fills a gap: the catalogue has no fill-drawdown event, so `RecordFillSettled` raises none. Declared in `internal/domain/escrow/api.go` by the test author. (L4-escrow test author; SRS 3.2 names only the aggregate.)
PROVISIONAL D-L4-02: Lock of an already released reference. -> Released lock entries are remembered; repeating Lock with the same amount (domain `RecordLock` and `simledger.Lock`) is a no-op (`AlreadySettled`) and never re-locks; a different amount or provider is `ErrConflict`. Consequence for M6: after a compensating Unlock a commitment ID must not be re-posted with the same ID (Capacity already forbids ID reuse, D-L2-04). (L4-escrow test author, literal reading of D-55 idempotency; reversible, pinned by TestD55_RecordLockOfReleasedRefStaysNoOp and TestD55_LockOfReleasedRefIsAlreadySettledNoOp.)
PROVISIONAL D-L4-03: Repeats and no-ops at the domain ledger. -> A repeated `RecordUnlock` of a released lock, a repeated `RecordFillSettled` of a known fill ID, and `FinalizeFee` of a commitment with no fee entry (never activated, D-L2-06) or an already finalised one return nil events and nil error; they do not raise a zero-amount `EscrowUnlocked`. (L4-escrow test author; local to ProviderAccount.)
PROVISIONAL D-L4-04: Reconciliation order and missing providers. -> `escrow.Reconcile` orders breaks by provider ID bytewise, then field bytewise (`locked` before `total`); a ledger provider absent from the settlement map counts as zero balances; providers only in the settlement map are not compared. (L4-escrow test author, reading of D-58 and D-66(c).)
PROVISIONAL D-L4-05: Fee rounding and I3 requirement rounding. -> Fee = fee bp x quantity x reference price rounded UP once at 6dp, computed as one exact ceiling division of quantity x price x bp (FR-COM-10, D-13; verifier round 1 replaced an earlier two-step rounding). `RequiredEscrow` = quantity x DiscountedPrice(stress, discount) with the discounted price rounded down (D-13) and the product rounded UP, so a lock never undershoots. (L4-escrow test author; reversible, local to `escrow`.)
PROVISIONAL D-L4-06: simledger simulation surface. -> Besides `ports.Settlement`, `simledger.Ledger` has `SetOraclePrice` (the floor check reads this oracle, never `SettlementInstruction.ReferencePrice`, D-69b; an asset without a price fails Execute with `ErrNotFound`), `OpenPosition` (collateral and debt; debt is repaid by min(proceeds, debt), the excess is recorded as `ExcessToBorrower`, D-28; when a fill takes the last collateral, remaining debt is written off and reported in `Receipt.BadDebt`, D-53), and read accessors `Position, VenueReceived, CollateralOf, ProviderAddress`. Receipts carry deterministic references `ledger-<n>`. (L4-escrow test author; adapter-local.)
PROVISIONAL D-L4-07: Defective red test TestI3_RequiredEscrowRoundsDiscountedPriceDownThenProductUp (first assertion). -> The test expects RequiredEscrow(1, 1 bp, 10.000001) = 9.9999, but 10.000001 x 9999 / 10000 = 9.9990009999, which rounds down to 9.999000 (D-13). The test's own comment has an arithmetic slip (10 x 0.9999 is 9.999, not 9.9999). The implementation follows D-13 and the SRS, so this one assertion fails; the test file is immutable for the implementer, so a test-author `red-fix:` commit must correct the expected value to 9.999000. The second assertion of the same test (product rounds up, 3.333334) passes. (L4-escrow implementer.)
PROVISIONAL D-L4-08: Defective red test TestFR_ESC_03_ExecuteDrawsOnlyTheNamedLock. -> The test executes a bid-lock fill at price 90 with MaxDiscount 500 bp against the default oracle price 100, i.e. a floor price of 95. Such a fill is below the floor (I9, D-28), and the same file requires rejection of fills below it (TestI9_ExecuteRejectsAFillBelowTheFloor, TestD57_FloorRejectsTwoRawUsdcUnitsBelow). The implementation enforces the floor, so this test fails at its Execute call; the test file is immutable for the implementer, so a test-author `red-fix:` commit must change the fill to price 95 with quantity 5 and proceeds 475 (and the balance expectations accordingly) or set the oracle to 90. (L4-escrow implementer.)
PROVISIONAL D-L5-01: ReopeningAuction aggregate API shape (SRS 3.2 names only Open, PlaceBid, Withdraw, Clear). -> `auction.New(id, asset, Config{Duration, IndicativeInterval})`; behaviour methods `Open(now, ref, []QueuedOrder)`, `PlaceBid(BidSpec, freeEscrow, now)`, `Withdraw(req, reason, now)`, `Clear(now)`, read `Indicative(now)`, views `ID, Asset, State, ReferencePrice, CollectUntil, Orders, Bids, Clone`. Every behaviour method returns the events it raised; the escrow check is the `freeEscrow` input (the bid must satisfy freeEscrow >= Notional(quantity, limit, RoundUp)); provider registration stays with the use case. Declared in `internal/domain/auction/api.go` by the test author. (L5-auction test author, reversible and local to the auction package)
PROVISIONAL D-L5-02: Maximum discount of 10 000 bp gives a zero floor, which is not a valid `Price`. -> `Open` rejects it with `ErrInvalidValue`. (L5-auction test author, pinned by TestFR_AUC_01_OpenRejectsInvalidInput)
PROVISIONAL D-L5-03: Rounding of the bid backing requirement. -> RoundUp (the bid is "fully backed" only if free escrow covers the notional rounded up, D-13). (L5-auction test author, pinned by TestFR_AUC_04_BidMustBeFullyBackedByFreeEscrow)
PROVISIONAL D-L5-04: FR-AUC-05 tie-breaks on a continuous price axis. -> Candidate clearing prices are all prices on the 1-micro `Price` grid; the choice is the largest executed quantity, then the smallest imbalance |supply - demand| (supply = quantity of orders with floor <= price, demand = quantity of bids with limit >= price), then the smallest distance to the reference price. Where the best plateau is open at the reference-side end (a supply step at a floor, a demand step just above a limit) the nearest grid price inside it is chosen, e.g. 99.999999. Equidistant prices on both sides of the reference are not pinned by the tests. (L5-auction test author)
PROVISIONAL D-L5-05: Outcome precedence and shape of a zero-fill clear (FR-AUC-08). -> `no_orders` (every order withdrawn) takes precedence over `no_bids`, then `no_bids`, then `no_crossing`; Fills is empty, Unfilled lists every remaining order with its full quantity, `Bids` lists every bid with a valid zero FilledQuantity, ClearingPrice is the unset Price and ExecutedQuantity `ZeroQuantity()` (D-62). `AuctionCleared.Bids` is in arrival order (the order of `PlaceBid` calls). Fill legs are the pairings of sell orders in queue order with eligible bids in (limit desc, arrival) order, so one request may have several legs and one bid several legs. (L5-auction test author)
PROVISIONAL D-L5-06: Time guards. -> `PlaceBid` is accepted while now < CollectUntil; `Clear` only at or after CollectUntil; `Indicative(now)` before the open instant is `ErrInvalidValue`. `Withdraw` is accepted until `Clear` (D-68). (L5-auction test author)
PROVISIONAL D-L5-07: Price range inside the auction. -> `Open` and `PlaceBid` refuse a reference, floor or limit price above the int64 micro range (about 9.2 trillion per token) with `ErrInvalidValue`, so the clearing sweep uses machine-word price arithmetic (NFR-09); quantities stay big.Int. Equidistant candidate prices on both sides of the reference resolve to the lower one. (L5-auction implementer, reversible and local to the auction package)

BLOCKED D-L6-01 (L6-contracts implementer): Eight red tests in contracts/test cannot pass against any implementation that follows the SRS and the frozen interfaces; they need a `red-fix:` commit by a test author (D-91). The implementation passes every other test (145 of 153) and passes all but the two rounding tests when the first six are corrected in a scratch copy. -> (a) FacilityEscrow.t.sol `test_FR_VEN_04_SettleFillHappyPath`, `test_D23_FailedFillDoesNotConsumeFillId`, `test_D48_SettlesWhileMarketClosedAndPositionQueued` settle 5e18 collateral for 400e6 USDC (80 per stock) with `maxDiscountBps = 500` against an oracle of 100 per stock, a 20% discount where the floor allows 5% (I9, D-28); `test_D28_FloorCheckBelowFloorReverts` in the same file pins the floor at 95 per stock, so the fills must carry `maxDiscountBps >= 2000` (or a higher USDC amount). (b) RefVenueSettle.t.sol `test_FR_VEN_04_PartialFillRepaysDebtAndPaysCollateralToProvider`, `test_FR_VEN_04_ShortfallIsBadDebtSocialisedToSuppliers_D28_D53`, `test_FR_VEN_04_UsdcPaidNeverExceedsRemainingDebtExcessReturnedToBorrower_D28` call `vm.expectEmit` and then `_venueFill`, whose first external call is `usdc.mint`; Foundry 1.2.3 checks the expectation against that call and fails with "log != expected log" before the venue is reached. The mint must happen before `vm.expectEmit`. (c) RefVenue.t.sol `test_FR_VEN_01_RoundingFavoursProtocolAfterBadDebt` and `testFuzz_FR_VEN_01_SupplyThenWithdrawNeverProfits` (distort = true) supply `a` (shares `floor(a x r)`) and then withdraw `a` (shares `ceil(a x r')` with `r' <= r`), asserting the burn equals `toSharesUp` and is at least the mint. When the share price is not the clean 1e6 ratio the burn is `minted + 1`, which exceeds the account's balance, so Morpho-style protocol-favouring rounding reverts (a supplier cannot withdraw the exact amount just supplied). The test must withdraw `a - 1` or fund the account with spare shares. No implementation change is possible without breaking the pinned `toSharesDown`/`toSharesUp` assertions. (L6-contracts implementer)

PROVISIONAL D-L7-01: Interpolation and extrapolation rule of the impact model (FR-BL-05, D-33 "interpolation understates"). -> Between two measured sale sizes the impact is the LOWER point's impact (a step that holds, never the straight line, which overstates for the convex measured curves); below the smallest measured sale it is 0; beyond the largest it is that point's impact held flat (never extrapolated upward) and the region is reported as extrapolated. A multiplier m scales the impact as min(10000, floor(impact * m)), so 0.5x of 25bp is 12bp. FilledFraction holds the lower point's value when that point filled fully and otherwise shrinks with the sale (floor(filled * lowerSale / sale)), because the visible depth is fixed. A curve whose impact falls as the sale grows is rejected. (L7-impact test author; reversible and local, all three choices lower or hold the baselines' cost so the facility is not flattered.)

PROVISIONAL D-L7-02: File depth adapter semantics (FR-BL-05, D-33). -> `pooldepth.FileDepth` serves one impact source per instance (kraken_book or jupiter_quote); `Snapshot` matches the asset by symbol (the measurements are on Kraken and Solana, the liquidated token is on Base), returns the requested asset in `PoolSnapshot.Asset`, and picks the latest capture at or before `at` (rows sharing venue, symbol and snapshot_utc form one capture). In the collector file `tokens_sold` is the intended quantity, so `ImpactPoint.TokensSold` is tokens_sold * filled_fraction; `Impact` is floor((ref - avg)/ref * 10000) from the file's prices, never negative. Malformed fields, fields over 64 bytes, more than 100 000 rows and a wrong header are ErrInvalidValue; a repeated row is ErrConflict (NFR-08, kernel verifier note on unbounded digit strings). (L7-impact test author; reversible and local.)

PROVISIONAL D-L7-03: Stress classifier and selection details (D-35, FR-BL-09). -> Fractions from the collector are parsed exactly into parts per million (no float). Crossing a threshold is `>=` (a Monday gap of exactly 5% counts, either direction; only a perp drawdown, never a rise, counts). The tier is primary when any criterion crosses 5%, else top_up when any crosses 3%; the recorded criterion is the criteria that crossed the threshold of the ASSIGNED tier (monday_gap, perp_drawdown, or both). A weekend without perp data is classified on the gap alone. Selection works on distinct Friday dates (one date is one weekend however many names crossed): all primary dates, and only when fewer than the required three exist, the highest-severity top-up dates (ties to the earlier Friday) up to the required count, each labelled. On the committed data this yields exactly three primary weekends (2025-09-12, 2026-11-06, 2026-11-20); note that 2026-11-20 NVDA shows a +33% Monday gap, which looks like a corporate action or a data error and should be checked before the report quotes it. (L7-impact test author; reversible and local.)

PROVISIONAL D-L7-04: Lending-market totals in `testdata/weekends/positions.yaml` are placeholders (D-36). -> The environment has no network access, so only the figures already in docs/srs.md are real: the Kamino tokenized-equity maximum LTV of 60%. Every collateral total (Kamino/xStocks TSLA, NVDA, META; Aave V4 Base Equities Hub TSLA, NVDA) and the Aave hub maximum LTV carry `source: UNVERIFIED placeholder: ...` and are order-of-magnitude values ("tens of millions" of Solana tokenized-stock collateral in total). `PositionsFile.Placeholders()` lists them so the report states them. They MUST be replaced with measured totals before any benchmark number is quoted. (L7-impact test author; the report flags this through the placeholder list.)

PROVISIONAL D-L7-05: LTV distribution mechanics (D-36). -> Each asset's collateral total is split into `buckets` equal buckets (the remainder goes to the last bucket so the sum is exact) with LTVs spread evenly from the start to the end (end 0 means the market's maximum); both are clamped to the market maximum, so a sensitivity start above a market's maximum puts every bucket at the maximum; debt = floor(collateral * LTV / 10000). A start above the end after clamping, buckets < 1, a start below 1 or any value above 10000 is ErrInvalidValue. The sensitivity run replaces the start with each `sensitivity_start_bps` entry. (L7-impact test author; reversible and local.)

PROVISIONAL D-L7-06: Two test-file defects found by the implementer (L7-impact; test files are frozen for the implementer, so they are NOT edited). (1) `TestD32_RealPathsAgreeWithWeekendsFile` requires every 4h path to leave BOTH window ends uncovered (Lead > 0 and Trail > 0). In the committed data the weekends of 2026-03-13 through 2026-05-01 (daylight saving time, window start 20:00 UTC) start exactly on a 4h UTC boundary, so the first candle begins at the window start and `Coverage.Lead` is correctly 0 (only Trail 1h30m is uncovered); `docs/../testdata/MANIFEST.md` states the 3h/2.5h gaps for EST only. `Coverage` implements the documented definition exactly, so 24 assertions fail on 8 weekends x 3 symbols; the assertion should be `Lead > 0 || Trail > 0` (or EST-only). (2) `TestFR_BT_02_RealBoatsAgreeWithWeekendsFile` calls `fmt.Sscanf` without checking the error, which fails `golangci-lint` (errcheck) and so `make ci`. Both need a test-author fix; no gate was weakened and no `//nolint` was added. -> Left red/failing; reported to the orchestrator. (L7-impact implementer; reversible and local.)

PROVISIONAL D-L7-04a: NVDA 2026-11-20 +33% Monday gap checked against the data in the repo. -> Friday close 125.53 (official, raw), perp low over the weekend 125.76 (max drawdown +0.18%, i.e. none), Sunday boats VWAP 132.66, Monday open 167.04, and the perp-vs-Monday-open basis is -0.02%. The perp reconstruction and the official raw open agree, so this is not a provider split-adjustment mismatch between sources; but it is far outside the other names' gaps and cannot be confirmed as a real market move offline. Keep it as a primary stress weekend, and the report must flag it as unverified (possible corporate action or bad print) rather than quote it as a plain gap. Average price in impact/curve.go stays rounded down because TestFR_BL_05_AveragePriceRoundsDown (red) pins it; the sub-micro overstatement is accepted. (L7-impact implementer; reversible and local.) (renumbered D-L7-04a by integrator: id collided with line above within L7)
PROVISIONAL D-L1g (L1-schedule, test author, red-fix): `ValidUntil` with no change in sight; test corrections. -> Replaces the invented 24h re-evaluation interval of D-L1c: `ValidUntil` is the instant of the next transition; when none is found within the lookahead (8 days, longer than any scheduled closure) the horizon end `at + 8d` is used, so no instant is invented. The M6 scheduler adds `phase_oracle.valid_until_margin` (D-25) and re-evaluates every tick, so the horizon only bounds an open-ended halt or the end of calendar data. Tests fixed: `TestD11_WindowsAreAdjacentWithoutOverlapOrGap` asserts exactly 861 transitions in 2026 (250*3 + 54*2 + 3); `starts_after_to` row starts 1s after `to`; `TestFR_MKT_05_ScheduleCatchUpSeesHaltBetweenTicks` follows D-90 (`HaltsBetween(from - auction, to)`); new D-90 tests in `halt_lookback_test.go`. Resolves D-L1d, D-L1f.

PROVISIONAL D-L10-01: HTTP and CLI adapter API shape (FR-API-01..04, NFR-07, NFR-08, NFR-10). -> `http.New(Options{Services, Auth, Now, MaxWindow, MaxBodyBytes, Logger, Metrics, TraceWriter}) (*Server, error)`; routes, auth header `X-API-Key` (secret hashed with sha256 and compared with the config hash; 401 unknown, 403 wrong role), JSON camelCase bodies, quantities/prices/money as decimal strings, basis points as JSON integers, ids of provider and venue taken from the key principal (a body or path id that differs is 403), stable error codes (`StatusFor`), `Idempotency-Key` required on every POST (1..128 printable ASCII), replay of 2xx only, same key with a semantically different body 422 `idempotency_key_reuse`, service command key namespaced as `<principal>:<header>`. `Metrics` is a private registry with series `liq_*`; `Options.TraceWriter` enables the OTel stdout exporter. `cli.Execute(ctx, Env, args) int` with an injected `Runner`. Declared in `internal/adapters/http/{api,metrics}.go` and `internal/adapters/cli/cli.go` by the test author. (L10-api test author, reversible and local.)

PROVISIONAL D-L10-02: Gaps in the SRS for the API. -> (a) `POST /v1/providers` needs any provider-kind key (bootstrap; there is no operator role in the MVP); (b) `GET /v1/liquidations/{id}` returns 404 when the view's VenueID is not the caller's, indistinguishable from a missing request (D-66 extended to Status, which has no venue argument); (c) `GET /v1/reconciliation` is provider-key only and lists only the caller's own breaks (it would otherwise reveal other providers' balances); (d) `/healthz` is the only unauthenticated route and Prometheus metrics are served by `Metrics.Handler()`, mounted by cmd on a separate listener; (e) failed (non-2xx) responses are not cached for idempotency, the use case owns replay of those (NFR-05). (L10-api test author, reversible and local.)
