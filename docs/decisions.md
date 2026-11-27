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

OPEN (not blocking): memstore must return independent copies on `Load`; aggregates will need a snapshot/clone mechanism chosen by lanes L2/L3/L5 (not part of the frozen surface).
