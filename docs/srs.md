# SRS: Committed Liquidation Capacity Facility for Tokenized Stocks

Nov 25, 2026 · @Farzan

> **Amendment convention [AMENDED D-37].** This file is the only specification agents read. It is the original SRS v2 (33-page PDF) transcribed to Markdown, with decisions D-01..D-43 (see `docs/decisions.md`) applied in place. Every sentence, bullet, table row or code line that was changed or added is marked `[AMENDED D-xx]`. Unmarked text is verbatim from the PDF. The "Amendment index" at the end maps each decision to the sections and IDs it touches.

## 1. Introduction

This SRS specifies a Go service that lets lending venues liquidate tokenized-stock collateral safely while the US stock market is closed. Capital providers sell firm, collateralized put commitments; liquidations consume them cheapest first in FIFO order; anything beyond committed capacity waits in a queue and clears in a call auction when the market reopens.

### 1.1 Purpose and audience

The primary reader is a coding agent implementing the system test-first. Requirements use MUST, SHOULD and MAY in their RFC 2119 sense. Every functional requirement has an ID (for example `FR-COM-03`) that tests MUST reference in their names.

### 1.2 Scope

The MVP delivers:

- A pure Go domain core implementing commitments, reservations, the liquidation queue and reopening auctions.
- Application services exposing use cases through driving ports (CLI and HTTP).
- Driven ports with adapters for prices, market calendar, persistence, chain settlement and clock, each with an in-memory or replay adapter.
- A backtest harness that replays historical weekends through the same core.

The MVP also delivers Solidity contracts for a reference lending venue and the facility's escrow, a Morpho pre-liquidation adapter tested on a mainnet fork, and three baseline liquidation strategies in the backtest, so every result is a comparison (section 10). [AMENDED D-34: the backtest carries four baselines, A, B, C and E, plus the facility as D; see section 10.]

The facility integrates only with venues that route closed-market liquidations to it. A permissionless liquidator mode, where the facility competes with other liquidators on unmodified venues, is out of scope. Nothing is deployed with real capital: everything runs on local chains and mainnet forks.

Morpho borrower opt-in. [AMENDED D-38] Morpho Blue is permissionless and has no native closed-market routing. On Morpho, the facility only acts for borrower positions whose owners have opted in to the pre-liquidation hook (the `morpho-org/pre-liquidation` contract); positions that have not opted in are liquidated by ordinary Morpho liquidators and are outside the facility's scope. The Morpho adapter is exercised on a Base fork [AMENDED D-31].

### 1.3 Ubiquitous language

Every name below is used verbatim in code: types, packages, events and test names.

| Term | Meaning |
|---|---|
| Reference market | The venue whose price defines an asset's value (for example NYSE for TSLA). |
| Market phase | The reference market's state for an asset: `Open`, `Closed` or `Reopening`. [AMENDED D-07: `Reopening` is a real phase lasting from the reopening event until the event time plus the configured auction duration; it is not merely an event. Overnight after the Sunday Reopening window and before 09:30 is `Closed` (D-08).] |
| Asset | A tokenized stock on one chain, identified by symbol, chain and token address. |
| Capital provider | An entity that sells commitments and funds them from escrowed stablecoins. |
| Commitment | A firm promise by a provider to buy up to a quantity of an asset at a discount to the reference price, during a capacity window. Economically a put option. |
| Discount factor | The discount a commitment applies to the reference price, in basis points. Set by the provider. |
| Commitment fee | The premium paid to a provider for a commitment, whether or not it is used. |
| Capacity window | The time interval in which a commitment is binding and cannot be cancelled. |
| Lending venue | A protocol or platform holding borrower positions (for example Kamino, Aave Horizon, PCP). |
| Position | A borrower's collateral and debt at one lending venue. |
| Health factor | Collateral value times liquidation threshold, divided by debt. Below 1 means liquidatable. |
| Liquidation request | A venue's request to sell a quantity of a position's collateral. |
| Reservation | A hold placed on commitment capacity for a specific liquidation request. |
| Fill | Execution of a liquidation request against a reservation. |
| Liquidation queue | The FIFO queue of requests that exceed available committed capacity. |
| Reopening auction | A uniform-price call auction that clears queued requests when the reference market reopens. |
| Shortfall | Debt minus the value of collateral at the liquidation price; a positive shortfall is bad debt. |
| Settling | [AMENDED D-23] The `LiquidationRequest` state between a decided fill (Reserved to Filled, or InAuction to Auctioned) and the on-chain settlement receipt. `Filled` and `Auctioned` are entered only on receipt. |
| Fill ID | [AMENDED D-23] A unique on-chain identifier for every fill. `FacilityEscrow.settleFill` rejects a fill ID it has already settled, which makes settlement idempotent. |
| Venue ID | [AMENDED D-22] Identifier of a lending venue, carried on every `SettlementInstruction` so the evm adapter can route RefVenue fills to `FacilityEscrow.settleFill` and Morpho fills to `MorphoClosedMarketAdapter`. |
| Lock ledger | [AMENDED D-24] The Go `ProviderAccount`'s record of funds locked by live commitments. The on-chain `FacilityEscrow` is the balance truth; the Go account is the lock ledger. |
| Registered liquidator | [AMENDED D-19] A bidder registered as a `ProviderAccount` that holds no commitments. Any registered escrow-backed bidder may bid in a reopening auction. |
| Cancelled reason | [AMENDED D-14] Why a request ended in `Cancelled`: `VenueCancelled` (the venue withdrew it) or `LiquidatedElsewhere` (the position was liquidated or repaid outside the facility). |
| validUntil | [AMENDED D-25] Expiry timestamp carried by every `PhaseOracle` phase and by RefVenue queue marks; after expiry the phase reads as `Open` and queue marks lapse. |
| Underwater position | [AMENDED D-27] A position whose LTV is at or above 1 (debt at least equal to collateral value). Fills are still allowed, to cap loss; the shortfall is recorded as bad debt. |
| Perp-reconstructed reference | [AMENDED D-32] The 24/7 price series reconstructed from Hyperliquid perpetuals. Used under exactly this name in code, reports and docs; never called an "oracle price" or "Chainlink price". |
| Stress weekend | [AMENDED D-35] A historical weekend labelled stressed iff the Monday gap or the worst weekend perp drawdown from Friday close crosses a threshold (default 5%, top-up at 3%). |
| Coverage | [AMENDED D-107, new] Per asset and per closed window, the committed capacity available to absorb a stress sale, as basis points of that sale: `coverage_bp = available_capacity_qty / stress_sale_qty x 10000` (FR-COV-01). 10000 means capacity equals the stress sale. Published on-chain with a `validUntil`; expired coverage reads 0. |
| Stress sale | [AMENDED D-107, new] The collateral quantity the facility would have to buy for an asset if its reference price fell by `coverage.stress_drop_bp` now: per position, the restore-to-target quantity (FR-LIQ-16) at the stressed price and the market's discount cap; full collateral for positions underwater at that price. |
| lltvBase | [AMENDED D-107, new] A RefVenue market's conservative loan-to-value threshold. `borrow` and `withdrawCollateral` check health against it whenever the asset's coverage is expired or below `minCoverageBps`. |
| lltvBoost | [AMENDED D-107, new] A RefVenue market's higher loan-to-value threshold. It is always the liquidation threshold for existing positions, and the health threshold for `borrow` and `withdrawCollateral` while the asset's coverage is valid and at or above `minCoverageBps`. `lltvBase <= lltvBoost`. |

### 1.4 Numeric conventions

- Prices, quantities and money MUST be fixed-point integers. `float64` is forbidden in the domain. [AMENDED D-12: value objects wrap immutable `big.Int`; `float64` is also forbidden in `internal/app`, enforced by the `forbidigo` lint rule (D-03).]
- Money is denominated in USD with 6 decimals (matching USDC). Token quantities use 18 decimals. [AMENDED D-12: `Price` is strictly positive with 6 decimals, `Quantity` is non-negative with 18 decimals, `Money` is signed with 6 decimals. Adapters convert external decimals (Chainlink 8, xStocks 8, mock ERC-20 18) with an explicit rounding mode; no implicit conversion exists anywhere.]
- Discount factors and fees are integer basis points (1 bp = 0.01%).
- All timestamps are UTC `time.Time`. Market schedules are computed in `America/New_York` and converted. [AMENDED D-06: the domain takes an injected `*time.Location`; `cmd` imports `time/tzdata` so the zone database is always available.]
- Rounding MUST always favor the facility: round fills down, round amounts owed to providers up. [AMENDED D-13: every lossy operation takes an explicit `RoundDown` or `RoundUp` argument; there is no default. `DiscountedPrice` rounds down.]

### 1.5 References

- Trading and Exchanges: A Working Handbook (Farzan, Nov 2026), chapters 2 (limit orders as options), 3 (call auctions), 5 (dealer inventory) and 8 (circuit breakers).
- Multiliquid capital provider docs: posted capacity, reservations and daily batch release, the model this facility adapts.
- Multiliquid EVM protocol overview: delegates, per-asset discount rates and volume limits.
- Chainlink 24/7 price feeds for tokenized equities, as adopted by Aave Horizon.
- Morpho liquidation concepts and the morpho-blue repository: market mechanics, share accounting and the liquidation incentive factor.
- Morpho pre-liquidation repository: the opt-in hook the Morpho adapter builds on.

## 2. Problem context

On-chain lending runs 24/7, but a tokenized stock's reference market does not. While it is closed, a venue can estimate collateral value from 24/7 feeds, but it cannot assume the collateral can be sold in size: exit capacity is finite and comes from dealers with limits.

### 2.1 The failure being prevented

A weekend shock makes positions liquidatable. Liquidators either decline to bid (they cannot exit or hedge the seized tokens) or sell into thin markets at fire-sale prices. The first leaves risk unmanaged; the second creates bad debt and over-penalizes borrowers. Venues compensate today with static, conservative loan-to-value caps (Kamino's tokenized-equity markets use 60%), which wastes borrowing capacity all week.

### 2.2 The facility principle

1. **Capital providers sell commitments.** Each commitment is a firm, collateralized, non-cancellable put: buy up to Q units of asset A at the reference price minus D bp, during window W. The provider earns a commitment fee whether or not it is used.
2. **Liquidations consume commitments.** Requests are served in FIFO order of eligibility. Each request consumes the cheapest available commitments first (lowest discount factor).
3. **Overflow queues.** Requests beyond available committed capacity wait in the liquidation queue. Borrowers in the queue may repay or add collateral, but may not withdraw.
4. **The queue clears at reopening.** A uniform-price call auction clears queued requests when the overnight session resumes (Sunday 20:00 New York time) and again at the official open (Monday 09:30). [AMENDED D-07, D-08: each reopening event starts a `Reopening` phase of event time plus the configured auction duration. The weeknight 20:00 resumption raises nothing; only the Sunday or holiday-eve 20:00 resumption (after a closure) is a reopening event.]
5. **The same facility covers any closure.** Weekends, holidays and single-stock trading halts all use the same mechanism.

### 2.3 Design origins

- From Multiliquid: posted capacity instead of estimated capacity, reservations that remove contention, and a fixed batch release time.
- From market microstructure: a standing limit order is a free option withdrawn when most needed (handbook chapter 2), so commitments must be firm and paid; call auctions concentrate liquidity and give one fair price (chapter 3); circuit breakers switch from continuous to call trading when continuous pricing fails (chapter 8).

### 2.4 Market size and honest framing

Tokenized stocks were about $1.5B of a $31.8B tokenized asset market in June 2026, and tokenized-stock lending collateral on Solana was tens of millions of dollars. At today's 60% loan-to-value, bad-debt risk is low; the immediate cost is unused borrowing capacity. The facility's value grows with institutional venues (Aave Horizon, PCP) and generalizes to tokenized funds during redemption gaps.

## 3. Domain model

The domain splits into three core contexts (Capacity, Liquidation, Auction), two supporting contexts (Market schedule, Escrow and fees) and one anti-corruption layer for lending venues. Aggregates are the consistency boundaries: one transaction changes one aggregate; contexts react to each other through domain events.

### 3.1 Bounded contexts

| Context | Type | Responsibility | Owns |
|---|---|---|---|
| Market schedule | Supporting | Decides each asset's market phase at any instant: sessions, holidays, halts | `MarketCalendar`, `Halt` |
| Capacity | Core | Accepts commitments, allocates reservations by price priority, enforces windows | `CapacityBook` |
| Liquidation | Core | Accepts liquidation requests, serves them FIFO, queues overflow, handles cures | `LiquidationRequest`, `LiquidationQueue` |
| Auction | Core | Runs uniform-price call auctions for queued requests at reopening | `ReopeningAuction` |
| Escrow and fees | Supporting | Locks provider funds, accrues commitment fees, settles fills | `ProviderAccount`, `FeeLedger` |
| Venue gateway | Anti-corruption layer | Translates venue positions and health into the domain's terms | no aggregates; mappers only |

[AMENDED D-22, D-24: In ports terms, `Settlement` owns all money and token movement including `Lock` and `Unlock`; `VenueGateway` owns phase publishing, queue marking, position reads and `Notify`. On-chain `FacilityEscrow` is balance truth; the Go `ProviderAccount` is the lock ledger.]

### 3.2 Aggregates

`CapacityBook` (root; one per asset and capacity window) [AMENDED D-15: root; one per asset. The capacity window is a commitment attribute, not an aggregate key, and the repository is keyed by asset.]

- Holds the asset's `Commitment` entities and their `Reservation` entities. [AMENDED D-15: original text "the window's Commitment entities".]
- `Post(commitment)` accepts a commitment only if the window has not started and escrow is confirmed. [AMENDED D-24: escrow is confirmed because the `PostCommitment` use case calls `Settlement.Lock`, waits for the receipt, and only then calls domain `Post`; if `Post` fails the use case calls `Settlement.Unlock` as compensation.]
- `Reserve(requestID, qty, now)` allocates across commitments in price priority (lowest discount factor first, then earliest posted), returning one or more reservation slices.
- `Release(reservationID)` returns unused capacity when a request is cured or cancelled.
- `Consume(reservationID, fillQty)` converts reserved capacity into a fill.
- Keeping commitments and reservations in one aggregate makes allocation atomic: two requests can never reserve the same capacity.
- Pruning. [AMENDED D-15] Expired and fully consumed commitments are pruned from the book's live set (they remain in event history), so that NFR-09 holds as the book ages.

`LiquidationRequest` (root; one per request)

- Created by a venue for one position with a quantity of collateral to sell.
- Lifecycle: `Pending` -> `Reserved` -> `Filled`; or `Pending` -> `Queued` -> `Auctioned`; either path can end in `Cured` or `Cancelled`. [AMENDED D-14, D-23: the lifecycle has 10 states: `Pending`, `Reserved`, `Queued`, `InAuction`, `Settling`, `Filled`, `Auctioned`, `ReturnedToVenue`, `Cured`, `Cancelled`. `Cancelled` carries a reason: `VenueCancelled` or `LiquidatedElsewhere`. `Settling` sits between `Reserved` and `Filled` and between `InAuction` and `Auctioned`. See the diagram in section 4.3.]
- Records its eligibility timestamp and a global sequence number, which together define FIFO order.

`LiquidationQueue` (root; one per asset)

- Orders queued requests by (eligibility time, sequence number).
- `Enqueue`, `Remove` (cure), `Drain(n)` when capacity reappears, `Snapshot()` for the auction.
- Optional tiebreak (`FR-LIQ-07`): within one eligibility time slot, larger shortfall first.

`ReopeningAuction` (root; one per asset per reopening event)

- Opens at a scheduled time with a snapshot of the queue as sell orders (each with a minimum price: reference price minus the venue's maximum acceptable discount).
- Accepts buy bids (price, quantity) from capital providers and registered liquidators until the cutoff. [AMENDED D-19: liquidators register as `ProviderAccount`s with no commitments; any registered escrow-backed bidder may bid.]
- `Clear()` computes the single price that maximizes executed quantity and allocates fills; unfilled sell orders return to the queue.

`ProviderAccount` (root; one per capital provider)

- Tracks escrowed stablecoins, amounts locked by live commitments, and accrued fees. [AMENDED D-24: the on-chain `FacilityEscrow` is balance truth; this aggregate is the lock ledger.]
- Invariant: locked amount <= escrowed amount at all times.

### 3.3 Value objects

| Value object | Definition |
|---|---|
| `AssetID` | Symbol + chain + token address; equality on all three |
| `Price` | USD per token, fixed-point, 6 decimals; strictly positive [AMENDED D-12: wraps an immutable `big.Int`] |
| `Quantity` | Token amount, fixed-point, 18 decimals; non-negative [AMENDED D-12: wraps an immutable `big.Int`] |
| `Money` | USD amount, fixed-point, 6 decimals [AMENDED D-12: signed; wraps an immutable `big.Int`] |
| `BasisPoints` | Integer 0-10 000 |
| `CapacityWindow` | Start and end `time.Time`; start < end; maximum length configurable (default 120h) [AMENDED D-141: was 72h; a holiday-weekend closure is 89.5h] |
| `DiscountedPrice` | Derived: reference price x (10 000 - discount) / 10 000, rounded down [AMENDED D-13: explicit `RoundDown`] |
| `Sequence` | Monotonic uint64 issued by the Liquidation context |
| `MarketPhase` | Enum `Open`, `Closed`, `Reopening` [AMENDED D-07: `Reopening` is a real phase] |

All value objects are immutable, validated in their constructors, and compared by value. Constructors return `(T, error)`; there are no exported fields.

[AMENDED D-12, D-13: every lossy operation (division, scaling, decimal conversion) takes an explicit `RoundDown` or `RoundUp` mode. No implicit conversion between decimal scales exists.]

### 3.4 Domain events

| Event | Raised by | Consumed by |
|---|---|---|
| `MarketPhaseChanged` | Market schedule | Liquidation (start draining), Auction (schedule auction) |
| `CommitmentPosted` | Capacity | Escrow (lock funds), Liquidation (drain queue) [AMENDED D-24: funds are already locked by `Settlement.Lock` before `Post`; Escrow records the lock-ledger entry] |
| `CommitmentExpired` | Capacity | Escrow (unlock funds, finalize fee) [AMENDED D-54, D-60: raised once the window has ended and none of the commitment's reservation slices is held, for commitments still live] |
| `CommitmentExhausted` | Capacity | Escrow (release the lock remainder, finalize fee) [AMENDED D-54: new event; raised when the last unit is consumed and the commitment is pruned] |
| `CapacityReserved` | Capacity | Liquidation (request becomes `Reserved`) |
| `CapacityExhausted` | Capacity | Liquidation (request becomes `Queued`) [AMENDED D-49: on a partial reservation Liquidation splits off a child for the remainder and queues the child] |
| `ReservationReleased` | Capacity | none [AMENDED D-54: capacity returns to a still-binding commitment, so no funds move; the lock is released only on cancel, expiry or exhaustion] |
| `LiquidationRequested` | Liquidation | Capacity (attempt reservation) |
| `LiquidationFilled` | Liquidation | Escrow (settle), Venue gateway (notify venue) [AMENDED D-22, D-23: raised only on settlement receipt; the settle instruction goes to `Settlement`, the notification through `VenueGateway.Notify`] |
| `LiquidationQueued` | Liquidation | Venue gateway (restrict withdrawals) |
| `LiquidationCured` | Liquidation | Capacity (release reservation), Venue gateway |
| `AuctionCleared` | Auction | Liquidation (mark auctioned), Escrow (settle) [AMENDED D-23: Liquidation moves the requests to `Settling`; `Auctioned` follows the settlement receipt] |
| `LiquidationSettling` | Liquidation | Settlement (execute the fill by fill ID) [AMENDED D-23: new event] |
| `LiquidationCancelled` | Liquidation | Capacity (release reservation), Venue gateway [AMENDED D-14: new event; carries the Cancelled reason] |
| `SettlementFailed` | Liquidation | Venue gateway / operators [AMENDED D-23: raised after N failed settlement retries; the reservation is released and the request is requeued at the head] |
| `FillRefused` | Liquidation | Capacity (release the slices), Escrow (release bid locks of refused auction legs), Venue gateway [AMENDED D-59: new event; the fill-time health check refused the fill and the request returns to the queue head] |
| `LiquidationSplit` | Liquidation | Capacity, Auction, Venue gateway [AMENDED D-49: new event; a request is split into a parent and a child that carries the remainder] |
| `AuctionOrderWithdrawn` | Auction | audit [AMENDED D-56: new event; a sell order withdrawn from a collecting auction because its request was cured or cancelled] |
| `LiquidationReturnedToVenue` | Liquidation | Venue gateway [AMENDED D-14: new event; a queued request that no auction filled is returned to the venue. D-58: raised by Liquidation. D-67: raised for any request that is queued or requeued while the phase is `Open`] |
| `CoveragePublished` | Scheduler (app layer, from `coverage.Compute`) | Venue gateway (`PublishCoverage`), audit, metrics [AMENDED D-107: new event; FR-COV-05] |

Events are past-tense structs with an event ID, aggregate ID, occurrence time and payload. They are dispatched after the aggregate is persisted (outbox pattern), never from inside a domain method.

### 3.5 Invariants

1. **I1. No over-reservation:** for every commitment, reserved + consumed <= committed quantity.
2. **I2. Window binding:** a commitment cannot be cancelled or reduced once its window has started.
3. **I3. Fully funded:** a commitment is accepted only if the provider's free escrow >= committed quantity x discounted price at a stress reference price (configurable, default reference + 20%). [AMENDED D-16: `PostCommitment` reads `PriceFeed.Latest`, checks staleness, and sets the stress price = latest x (1 + margin); a stale price yields `ErrStalePrice`.]
4. **I4. Price priority:** reservations always draw from the lowest discount factor available; ties go to the earliest posted commitment.
5. **I5. FIFO fairness:** a request with an earlier (eligibility time, sequence) is never served after a later one for the same asset, except through the shortfall tiebreak within one slot.
6. **I6. Phase gating:** reservations and fills against commitments occur only when the asset's phase is `Closed` or `Reopening`; when `Open`, requests are rejected and venues liquidate normally.
7. **I7. Conservation:** across a fill, tokens leaving the position equal tokens credited to the provider, and stablecoins debited from escrow equal stablecoins credited to the venue.
8. **I8. Uniform price:** every fill in one auction executes at the same clearing price.
9. **I9. Floor protection:** no fill executes below a request's minimum acceptable price. [AMENDED D-28: enforced on-chain by `settleFill`, which requires implied price >= oracle x (1 - maxDiscount). D-57: the check tolerates one raw USDC unit, because Go rounds Proceeds down and the floor up at 6 decimals.]

## 4. Functional requirements

Each requirement is testable as written. A test's name MUST start with its requirement ID, for example `TestFR_COM_06_ReservesLowestDiscountFirst`.

### 4.1 Market schedule (FR-MKT)

| ID | Requirement |
|---|---|
| FR-MKT-01 | The system MUST compute an asset's phase at any instant: `Open` during the regular session (09:30-16:00 New York time on trading days), `Closed` at all other times. [AMENDED D-07, D-08, D-10: the phase is `Open` during the regular session; `Reopening` from each reopening event until event time + the configured auction duration (clipped at the session close for the 09:30 and in-session halt-resumption events); `Closed` at all other times, including overnight after the Sunday Reopening window and before 09:30, and after an early close on half days. The weeknight 20:00 resumption raises nothing.] |
| FR-MKT-02 | Trading days and holidays MUST come from a calendar port. The default adapter loads the NYSE holiday list from a versioned file. [AMENDED D-05, D-10: the file is a versioned YAML covering 2025-2027 with holidays and early closes. The port is `MarketCalendar.Session(day) (open, close, ok, err)`; `ok` is false on non-trading days.] |
| FR-MKT-03 | A trading halt for an asset MUST set its phase to `Closed` from the halt start until resumption, overriding the session schedule. [AMENDED D-09: halt implies `Closed`. Resumption inside a session raises a reopening event (Reopening clipped at the close); resumption outside a session raises no event.] |
| FR-MKT-04 | The system MUST raise a reopening event when the overnight session resumes after a weekend or holiday (Sunday or holiday-eve 20:00 New York time), at each regular open (09:30) and at each halt resumption. [AMENDED D-07, D-08, D-09: the reopening event starts the `Reopening` phase of event time + auction duration; the weeknight 20:00 resumption raises nothing; an off-session halt resumption raises nothing.] |
| FR-MKT-05 | `MarketPhaseChanged` MUST be emitted exactly once per transition, even if the scheduler restarts. [AMENDED D-11: transitions are computed by the pure `schedule.Transitions(from, to)`; the M6 scheduler persists a cursor so that a restart is exactly-once. D-51, D-52: the cursor, the last published phase and validUntil per asset are persisted through `SchedulerStateRepo`, and halts are read with `HaltFeed.HaltsBetween(cursor, now)` so a halt that starts and resumes between ticks is not missed.] |
| FR-MKT-06 | Phase computation MUST be a pure function of (asset, instant, calendar, halts), with no hidden clock reads. [AMENDED D-06: the `*time.Location` is an injected input, not read from the environment.] |

### 4.2 Capacity (FR-COM)

| ID | Requirement |
|---|---|
| FR-COM-01 | A capital provider MUST be registered (ID, display name, settlement address) before posting commitments. [AMENDED D-19: liquidators register the same way, as `ProviderAccount`s without commitments.] |
| FR-COM-02 | A provider MUST be able to post a commitment with asset, capacity window, quantity, discount factor (bp) and fee (bp). Validation: quantity > 0; discount 1-5 000 bp; window length <= configured maximum; posted at least the configured lead time (default 1h) before window start. [AMENDED D-21: the fee is a flat fee per window; there is no pre-reservation of capacity.] |
| FR-COM-03 | A commitment MUST be accepted only if invariant I3 holds; acceptance locks the required escrow. [AMENDED D-24: `PostCommitment` calls `Settlement.Lock`, waits for the receipt, then calls domain `Post`; on `Post` failure the use case calls `Settlement.Unlock`. D-16: the stress price is read from `PriceFeed.Latest` with a staleness check.] |
| FR-COM-04 | Before its window starts, a commitment MAY be cancelled and its escrow unlocked. After the window starts, cancellation and reduction MUST be rejected with `ErrWindowBinding`. |
| FR-COM-05 | A provider MAY add capacity during a window by posting a new commitment; it joins the book under price priority. |
| FR-COM-06 | `Reserve` MUST allocate in price priority (lowest discount, then earliest posted) and MAY split one request across several commitments. It returns the slices and the quantity-weighted average discount. [AMENDED D-13: the weighted average rounds in the facility's favour.] |
| FR-COM-07 | A reservation not consumed within its TTL (default 15 minutes) MUST be released automatically, and the request MUST return to the head of the queue. [AMENDED D-23: reservations whose request is in `Settling` ignore the TTL. D-63: the fill decision pins its reservations as `Settling` in the same transaction that moves the request to `Settling`, so the TTL tick cannot release a reservation between the decision and the pin. D-59: a reservation is also released, with its own reason, when the fill-time health check refuses the fill or the debt cap leaves part of it unused.] |
| FR-COM-08 | At window end, unreserved capacity MUST expire and its escrow unlock. Commitment fees MUST be finalized. [AMENDED D-15: expired and fully consumed commitments are pruned from the live set of the asset's `CapacityBook` and remain in event history. D-54: a fully consumed commitment raises `CommitmentExhausted` when it is pruned; Escrow then releases the remainder of its lock and finalises its fee, as on `CommitmentExpired`. D-60: at window end no new reservation is made on the commitment; it expires, and its lock is released, only once none of its reservation slices is held, because the lock can be released only whole. Reserved slices lapse by TTL and Settling slices resolve by receipt or by failure after the configured retries, so the wait is bounded.] |
| FR-COM-09 | The system MUST expose the available capacity curve per asset at an instant: cumulative quantity per discount tier. |
| FR-COM-10 | The fee ledger MUST record each commitment's fee as fee bp x committed quantity x reference price at window start, owed to the provider whether or not the commitment is used. How venues fund the fee pool is out of scope for the MVP. [AMENDED D-17: the fee is recorded at the Posted to Active transition using that tick's reference price; the escrow does not cover fees. D-13: rounded up (amount owed to the provider).] |

### 4.3 Liquidation (FR-LIQ)

| ID | Requirement |
|---|---|
| FR-LIQ-01 | A venue MUST be able to submit a liquidation request: venue ID, position ID, asset, quantity, maximum acceptable discount (bp), eligibility time, health factor and estimated shortfall. Every command carries an idempotency key. [AMENDED D-27: submission keeps a sanity check on the discount and health factor; the authoritative health check is at fill time (FR-LIQ-14).] |
| FR-LIQ-02 | If the asset's phase is `Open`, the request MUST be rejected with `ErrMarketOpen`; the venue liquidates through its normal path. [AMENDED D-07: `Reopening` and `Closed` accept requests.] |
| FR-LIQ-03 | Each accepted request MUST receive a global sequence number. If the asset's queue is non-empty, the request MUST join the queue tail and never bypass queued requests. |
| FR-LIQ-04 | If the queue is empty, the system MUST attempt a reservation immediately. A full reservation moves the request to `Reserved`. |
| FR-LIQ-05 | A reserved request MUST fill at the discounted price, using a reference price no older than the configured staleness limit (default 60s), and only if the discount is within the request's maximum. Otherwise it stays `Reserved` until fresh or until its TTL expires. [AMENDED D-23: the fill goes through `Settling`; the request becomes `Filled` only on the settlement receipt. D-27: at fill time the health check of FR-LIQ-14 also applies.] |
| FR-LIQ-06 | A partial reservation MUST fill the reserved part. The remainder MUST be queued at the head of the queue, keeping the original sequence. [AMENDED D-49: the remainder is a child request created by a `LiquidationSplit` event; it has a new ID and the parent's sequence, and the parent keeps the reserved part. A request always has exactly one state.] |
| FR-LIQ-07 | Within one eligibility slot (configurable, default 60s), the queue MAY order by larger estimated shortfall first, behind a feature flag. Default off. |
| FR-LIQ-08 | A venue MUST be able to cure a request (borrower repaid or added collateral) before it fills. Curing removes it from the queue or releases its reservation. Curing a filled request MUST be rejected. [AMENDED D-23: curing a request in `Settling` MUST be rejected with `ErrInvalidTransition`, because settlement is already in flight. D-68: so is curing a request `InAuction` once its auction has cleared and before the fill decision resolves it.] |
| FR-LIQ-09 | When capacity appears (new commitment, released reservation), the system MUST drain the queue from the head until capacity or queue runs out. |
| FR-LIQ-10 | Every state change MUST be reported to the venue through the venue notifier port. Restricting borrower withdrawals while queued is the venue's job, triggered by `LiquidationQueued`. [AMENDED D-22: `VenueNotifier` is removed; state changes are reported through `VenueGateway.Notify`. On RefVenue, queue marks (withdrawal blocks) are published through `VenueGateway` and lapse at their `validUntil` (D-25).] |
| FR-LIQ-11 | After the regular-open auction, any request still queued MUST move to `ReturnedToVenue`, since the venue can now liquidate normally. [AMENDED D-67: the rule is state based, owned by Liquidation: a request that is `Queued`, or about to be requeued, while the asset's phase is `Open` MUST be `ReturnedToVenue`. It runs at the transition to `Open` (after the auction's `AuctionCleared` is handled, so the unfilled orders of the regular-open and halt-resumption auctions are returned) and at once for any later requeue (settlement failure, refused fill, split remainder) while `Open`, with `LiquidationReturnedToVenue` in place of `LiquidationQueued`. Unfilled orders of the Sunday or holiday-eve auction requeue (FR-AUC-07) because the phase is then `Closed`.] |
| FR-LIQ-12 | [AMENDED D-14, new] A venue MUST be able to cancel a request through a `Cancel` command with a reason: `VenueCancelled` (the venue withdrew the request) or `LiquidatedElsewhere` (the position was liquidated or repaid outside the facility). `Cancel` is allowed from `Pending`, `Reserved`, `Queued` and `InAuction`, releases any reservation, removes the request from the queue and from any auction snapshot, and moves it to `Cancelled` with the reason. Cancelling a request in `Settling`, `Filled`, `Auctioned`, `ReturnedToVenue`, `Cured` or `Cancelled` MUST be rejected with `ErrInvalidTransition`. [AMENDED D-68: so is cancelling a request `InAuction` once its auction has cleared and before the fill decision resolves it; `InAuction` is cancellable only while the auction is collecting.] |
| FR-LIQ-13 | [AMENDED D-23, new] A fill moves a request to `Settling` and the settlement is executed by fill ID. If settlement fails, the system MUST retry; after N failed retries (configurable) it MUST release the reservation, requeue the request at the head of the queue keeping its sequence, and raise `SettlementFailed`. [AMENDED D-49: settlement is per leg. If some legs settled and others failed, the request keeps the settled legs and moves to `Filled` or `Auctioned`, and only the failed quantity is split into a child that is requeued at the head.] [AMENDED D-61: retries are driven by scheduler ticks, never by sleeping. A leg makes at most 1 + N attempts, the next one due the configured retry backoff after a failed one, and the per-leg attempt state is persisted so `Settling` requests resume after a restart.] A `Settling` reservation ignores the TTL (FR-COM-07). Retries are idempotent: the adapter first checks whether the fill ID is already settled, so a lost receipt never double-settles. |
| FR-LIQ-14 | [AMENDED D-27, D-28, new] At fill time the system MUST run a health check with the fill's reference price: the fill is allowed iff discount < 1 - LTV. For an underwater position (LTV >= 1) the fill is still allowed, to cap loss, and the shortfall is recorded as bad debt socialised to suppliers (Morpho style). Each market has a discount cap; for Morpho the cap MUST be <= 1 - LLTV. Fills are sized so that USDC paid <= remaining debt [AMENDED D-95: the default sizing is FR-LIQ-16; the debt cap still applies]; an excess-to-borrower path exists only as a safety net and is paid in USDC. [AMENDED D-53: the shortfall is carried on `LiquidationFilled`, `LiquidationAuctioned`, `RequestStateChanged` and `RequestView`. D-59: the check is evaluated on the fill's highest leg discount; a refused fill is not settled, raises `FillRefused`, releases its reservations and returns the request to the queue head. A debt-capped fill settles the smaller legs, raises no child and requeues nothing, because the debt is covered.] |
| FR-LIQ-15 | [AMENDED D-26, new] A driving `evm` watcher MUST turn venue `Cured` events and position polls into a `Cure` command or a `Cancel(LiquidatedElsewhere)` command, acting only after N confirmations (default 10 on Base). [AMENDED D-58: the watcher resolves a position to its requests with `LiquidationService.FindByPosition`.] |
| FR-LIQ-16 | [AMENDED D-95, new] A fill MUST sell only enough collateral to bring the position's LTV to (LLTV - `target_buffer_bp`) at the fill's reference price and fill price (config `liquidation.target_buffer_bp`, default 500). A full sale (all collateral, proceeds capped at the debt per D-28) happens only when the position is underwater (LTV >= `liquidation.underwater_ltv_bp`, D-27). This supersedes the "USDC paid <= remaining debt" sizing of FR-LIQ-14 as the default; the debt cap of D-28 still applies. [AMENDED D-106: exact rule. With debt `D`, collateral value `V` at price `p`, the fill's discount `d` and target `T = (LLTV - target_buffer_bp) / 10000`, the proceeds needed are `P = (D - T*V) / (1 - T/(1-d))` and the quantity sold is `P / (p*(1-d))`, rounded UP and capped at the position's collateral; `P` is capped at the debt (D-28). A position with LTV <= `T` sells nothing; a full sale only when the position is underwater (LTV >= 1, D-27). The denominator is positive because the discount cap of D-27 guarantees `T < 1 - d`: config validation MUST reject a market whose discount cap is >= 10000 - (LLTV - `target_buffer_bp`), and the sizing function MUST return `ErrInvalidValue` when `T >= 1 - d`. Applies to RefVenue requests, Morpho fills and the backtest scenario builder; the sizing is done by the Go core for every venue, contracts are unchanged. One config key, `liquidation.target_buffer_bp`.] |

### 4.4 Reopening auction (FR-AUC)

| ID | Requirement |
|---|---|
| FR-AUC-01 | At each reopening event, the system MUST open an auction for every asset with a non-empty queue. [AMENDED D-07: the auction runs inside the `Reopening` phase.] |
| FR-AUC-02 | Bids MUST be collected for a configurable period (default 15 minutes). An indicative clearing price and volume MUST be published at a configurable interval (default 30s). [AMENDED D-07: the collection period is the configured auction duration, which is also the length of the `Reopening` phase. D-66: the indicative price and volume are computed on read at the latest indicative-interval boundary after auction open, from the bids placed by then.] |
| FR-AUC-03 | The sell side MUST be a snapshot of the queue at auction open. Each sell order's floor is reference price x (10 000 - the request's maximum discount) / 10 000. Requests cured during collection MUST be withdrawn. [AMENDED D-14: requests cancelled during collection MUST also be withdrawn. D-13: the floor rounds up in the facility's favour (`RoundUp`).] |
| FR-AUC-04 | Bids (limit price, quantity) MUST come from registered capital providers or liquidators, fully backed by free escrow. [AMENDED D-56: each bid's lock is released from `AuctionCleared.Bids`: at once for a losing bid, after its legs settle or fail for a filled bid.] [AMENDED D-19: a liquidator is a registered `ProviderAccount` with no commitments.] |
| FR-AUC-05 | `Clear` MUST choose the price that maximizes executed quantity. Ties break by smallest imbalance, then by the price closest to the reference price. |
| FR-AUC-06 | Allocation: sell orders fill in queue order (I5); bids fill in price, then time priority. Every fill executes at the clearing price (I8). [AMENDED D-23: each fill gets a fill ID; requests move to `Settling`, then `Auctioned` on receipt.] |
| FR-AUC-07 | Unfilled sell orders MUST return to the queue head in their original order. [AMENDED D-49: `AuctionCleared.Unfilled` carries each unfilled remainder with its quantity; a partially filled order is split into a child that holds the remainder.] |
| FR-AUC-08 | If no price clears, the auction MUST close with zero fills and an `AuctionCleared` event that records the reason. |

### 4.5 Escrow and fees (FR-ESC)

| ID | Requirement |
|---|---|
| FR-ESC-01 | Providers MUST be able to deposit escrow and withdraw only free (unlocked) escrow. [AMENDED D-50: `Settlement.Deposit` and `Settlement.Withdraw` execute them; the evm adapter signs with the provider's configured key because the contract acts on `msg.sender`.] |
| FR-ESC-02 | Escrow MUST be locked on commitment acceptance and auction bids, and unlocked on cancellation, expiry, release or a losing bid. [AMENDED D-22, D-24: locking and unlocking go through `Settlement.Lock` and `Settlement.Unlock`. D-55: both take a lock reference (commitment or bid ID); `Lock` is idempotent per reference and `Unlock` releases the whole remainder idempotently.] |
| FR-ESC-03 | A fill MUST produce one settlement instruction: tokens from the position to the provider; stablecoins from provider escrow to the venue. Invariant I7 MUST hold. [AMENDED D-22: the instruction carries the venue ID and the fill ID; the evm adapter routes RefVenue instructions to `FacilityEscrow.settleFill` and Morpho instructions to `MorphoClosedMarketAdapter`.] |
| FR-ESC-04 | A reconciliation job MUST compare internal escrow balances with the settlement adapter's balances and report any break. [AMENDED D-24: on-chain `FacilityEscrow` is balance truth and the Go `ProviderAccount` is the lock ledger; the job reports breaks and never auto-fixes them. D-58: `EscrowService.Reconcile` returns a `ReconciliationReport` of breaks (ledger vs settlement, total and locked, per provider).] |
| FR-ESC-05 | [AMENDED D-23, new] Every fill MUST have an on-chain fill ID. `settleFill` MUST reject a fill ID that was already settled, and the adapter MUST check "already settled?" before any retry, so settlement is idempotent even when receipts are lost. |
| FR-ESC-06 | [AMENDED D-24, new] `PostCommitment` MUST call `Settlement.Lock`, wait for the receipt, and only then call domain `Post`. If `Post` fails, the use case MUST call `Settlement.Unlock` as compensation. |

### 4.6 Backtest (FR-BT)

| ID | Requirement |
|---|---|
| FR-BT-01 | The harness MUST replay historical closures through the same application services, using replay adapters for prices, calendar and clock. [AMENDED D-20: the `replayfeed` and `replayopens` adapters are delivered in M6.] |
| FR-BT-02 | Scenarios MUST be declarative files: assets, price paths (24/7 feed and official opens), positions, commitments and bids. [AMENDED D-32: the 24/7 feed is the perp-reconstructed reference. D-36: positions for real weekends come from `testdata/weekends/positions.yaml`.] |
| FR-BT-03 | Output MUST include: bad debt, fill count and volume, average discount paid, auction outcomes, peak queue size, and the highest loan-to-value with zero bad debt. Every metric MUST be reported for the facility and for baselines A to C (section 10.4). [AMENDED D-34: baselines A, B, C and E and the facility D; D-33: reported at impact sweeps 0.5x, 1x, 2x; D-35: stress-criterion labels; D-36: LTV sensitivity run; D-97: fill volume is reported in USD (sum of quantity x fill price per asset), never as tokens summed across assets.] [AMENDED D-140: the highest loan-to-value with zero bad debt is still computed per run, but the benchmark report no longer prints it as a column or table, because it saturates; the report shows bad debt per strategy and LLTV instead.] |
| FR-BT-04 | Two runs of the same scenario MUST produce byte-identical reports. |

### 4.7 Interfaces (FR-API)

| ID | Requirement |
|---|---|
| FR-API-01 | An HTTP JSON API MUST expose: provider registration, commitment post and cancel, capacity curve query, liquidation submit and cure, request status, auction bid and auction status. [AMENDED D-14: and liquidation cancel.] |
| FR-API-02 | A CLI MUST expose the same use cases plus `backtest run <scenario>`. [AMENDED D-33: and `bench run`, as listed in the repository layout.] |
| FR-API-03 | All mutating endpoints MUST be idempotent on the `Idempotency-Key` header. |
| FR-API-04 | [AMENDED D-43, new] The MVP authenticates callers with hashed API keys declared in configuration per provider and per venue; unauthenticated or mismatched-role calls are rejected. |

### 4.8 Coverage (FR-COV)

[AMENDED D-107, new section] Coverage tells a venue, before and during a closed window, whether committed capacity can absorb the sale a stress move would trigger. A venue may let new borrowing go to a higher LTV only while coverage is sufficient. The gate limits new risk only; it never changes the liquidation threshold of existing positions.

| ID | Requirement |
|---|---|
| FR-COV-01 | **Definition.** For an asset and a target closed window, `coverage_bp = floor(available_capacity_qty x 10000 / stress_sale_qty)`. The target window is the current closed window when the asset's phase is `Closed` or `Reopening`, and the next closed window when it is `Open`. `available_capacity_qty` is the unreserved quantity (committed - reserved - consumed) of commitments whose capacity window contains the evaluation instant: now, in a closed window; the target window's start, during an open session. `stress_sale_qty` is the sum, over the asset's positions on every venue (`VenueGateway.Positions`), of each position's stress sale (FR-COV-02). When `stress_sale_qty` is 0, and as a ceiling for every value, `coverage_bp = coverage.MaxBP = 1 000 000`. |
| FR-COV-02 | **Stress sale per position.** The stress price is `reference x (10000 - coverage.stress_drop_bp) / 10000`, rounded DOWN, where reference is `PriceFeed.Latest`. A position contributes 0 unless its LTV at the stress price is above its market's liquidation threshold (`lltvBoost` on RefVenue, the market LLTV on Morpho). A liquidatable position contributes its restore-to-target quantity (FR-LIQ-16) at the stress price and the market's discount cap; a position underwater at the stress price (LTV >= 1) contributes its full collateral. |
| FR-COV-03 | **Rounding.** Coverage MUST never be overstated: capacity quantities round DOWN, each position's stress quantity rounds UP, the stress price rounds DOWN, and the ratio is floored. A property test MUST show that `coverage_bp x stress_sale_qty <= available_capacity_qty x 10000` for every computed value below `MaxBP`. |
| FR-COV-04 | **Monotonicity and purity.** `internal/domain/coverage` is a pure function package that imports only `domain/shared`; the app layer gathers its inputs. Property tests MUST show: adding capacity never lowers coverage; a deeper `stress_drop_bp` never raises it; a restore-to-target quantity leaves the position at LTV <= target at the stress price (unless underwater); an underwater position counts its full collateral. |
| FR-COV-05 | **Publication triggers.** The scheduler MUST compute and publish an asset's coverage (a) at its transition into `Closed`; (b) at every instant that is a multiple of `coverage.publish_interval` since the Unix epoch, in every phase; (c) when one of its commitments is posted, exhausted or expired (`CommitmentPosted`, `CommitmentExhausted`, `CommitmentExpired`). It publishes through `VenueGateway.PublishCoverage(asset, coverage_bp, validUntil)` and raises `CoveragePublished`. Each publication carries a trigger key (the transition instant, the interval instant, or the triggering event ID) recorded in the persisted scheduler state, so each trigger publishes exactly once across restarts. During an open session the target is the next closed window, so providers who post ahead of the window (lead time, FR-COM-02) are reflected before it starts. |
| FR-COV-06 | **Validity.** `validUntil = min(computedAt + coverage.publish_interval + coverage.valid_until_margin, end of the target window)`, so a value never outlives its window. The port's `validUntil` is exclusive; the evm gateway writes `validUntil - 1s` on-chain (D-L13-02(d)). A stale reference price (staleness rule of D-16) or a failed position read publishes nothing; the previous value then expires. |
| FR-COV-07 | **On-chain storage, expiry reads zero.** `PhaseOracle.setCoverage(token, coverageBps, validUntil)` is writable only by the operator and rejects a `validUntil` not in the future; `coverageOf(token)` returns the stored value while `block.timestamp <= validUntil` and 0 after. Expired coverage reads 0 (fail safe), the opposite direction from phase expiry, which reads `Open` (FR-VEN-02). Each write emits `CoverageSet(token, coverageBps, validUntil, publishedAt)`. |
| FR-COV-08 | **Two-threshold gate (RefVenue).** A RefVenue market has `lltvBase <= lltvBoost` and `minCoverageBps` (deployment parameters; Go config `coverage.min_ratio_bp`, default 10000). `borrow` and `withdrawCollateral` MUST check the resulting position's health against `lltvBoost` only if `PhaseOracle.coverageOf(collateralToken) >= minCoverageBps` (an expired value reads 0), and against `lltvBase` otherwise. Liquidation eligibility, `isHealthy` and the facility's health checks MUST always use `lltvBoost`. `lltv()` returns `lltvBoost`. Foundry tests MUST show: a borrow above `lltvBase` succeeds only with valid coverage >= minimum; coverage expiry flips the gate; the liquidation threshold stays `lltvBoost`; fuzz/invariant: no borrow or withdrawal ever leaves a position above `lltvBoost`, and while coverage is invalid or below the minimum none leaves it above `lltvBase`. |
| FR-COV-09 | **Existing positions.** The gate limits new risk only: when coverage drops below the minimum, positions already above `lltvBase` are neither liquidated nor forced to de-risk; they remain liquidatable only above `lltvBoost`. The benchmark MUST report this residual risk (FR-BL-15). Whether a future version forces de-risking before window start is an open owner question (12.3). |
| FR-COV-10 | **Morpho limitation.** Morpho Blue's LLTV is fixed per market and cannot be gated. Coverage for Morpho collateral tokens is computed and published like any other (one PhaseOracle shared by all venues, D-66) but is informational: `MorphoClosedMarketAdapter` does not read it. The README's Morpho section MUST state this. |
| FR-COV-11 | **Configuration.** Strict YAML keys with defaults: `coverage.stress_drop_bp` 1500, `coverage.min_ratio_bp` 10000, `coverage.publish_interval` 15m, `coverage.valid_until_margin` 30m. Validation rejects `stress_drop_bp` outside [1, 9999], a non-positive interval or margin, and `min_ratio_bp` above `coverage.MaxBP`. The restore buffer is `liquidation.target_buffer_bp` (FR-LIQ-16). |
| FR-COV-12 | **Observability.** A Prometheus gauge `liqfacility_coverage_bp{asset}` holds the last published value, and a counter counts skipped publications by reason (stale price, position read failure). |

#### 4.8.1 Interface changes for the Stage 0 freeze

Every change below is additive; nothing else in a frozen package changes. Lanes may rely on exactly these shapes.

| Frozen surface | Change |
|---|---|
| `internal/domain/coverage` (new) | `const MaxBP = 1_000_000`; `type Position struct { Collateral shared.Quantity; Debt shared.Money; LiquidationLTV shared.BasisPoints; DiscountCap shared.BasisPoints }`; `type Input struct { Reference shared.Price; StressDropBP shared.BasisPoints; TargetBufferBP shared.BasisPoints; Available shared.Quantity; Positions []Position }`; `type Result struct { CoverageBP int64; StressPrice shared.Price; StressSale shared.Quantity; Available shared.Quantity }`; `func Compute(in Input) (Result, error)`; `func StressQuantity(p Position, stressPrice shared.Price, targetBufferBP shared.BasisPoints) (shared.Quantity, error)`. Invalid inputs (including `T >= 1 - d`) are `shared.ErrInvalidValue`. |
| `internal/domain/events` | New `CoveragePublished { Asset shared.AssetID; CoverageBP int64; Available, StressSale shared.Quantity; StressPrice shared.Price; WindowStart time.Time; ValidUntil time.Time; Trigger string }` with the standard event envelope. |
| `internal/ports` `VenueGateway` | New `PublishCoverage(ctx context.Context, asset AssetID, coverageBP int64, validUntil time.Time) error` (no VenueID: one PhaseOracle shared by all venues, D-66). `PositionView` gains nothing: the liquidation threshold and discount cap come from config per market. |
| `internal/ports` scheduler state (D-52) | The persisted scheduler state gains the set of published coverage trigger keys per asset (exactly once, FR-COV-05). |
| `internal/config` | `coverage.stress_drop_bp`, `coverage.min_ratio_bp`, `coverage.publish_interval`, `coverage.valid_until_margin` (FR-COV-11); the evm venue config gains `lltv_base`, `lltv_boost` and `min_coverage_bp` for RefVenue markets. |
| `contracts/src/interfaces/IPhaseOracle.sol` | `function setCoverage(address token, uint32 coverageBps, uint64 validUntil) external`; `function coverageOf(address token) external view returns (uint32)`; `event CoverageSet(address indexed token, uint32 coverageBps, uint64 validUntil, uint64 publishedAt)`. |
| `contracts/src/interfaces/IRefVenue.sol` | `function lltvBase() external view returns (uint256)`; `function lltvBoost() external view returns (uint256)`; `function minCoverageBps() external view returns (uint32)`; `lltv()` returns `lltvBoost`; constructor takes `lltvBase_`, `lltvBoost_`, `minCoverageBps_` and requires `lltvBase_ <= lltvBoost_ < 1e18`; new error `BorrowAboveGatedLltv()` for a borrow or withdrawal refused by the gate. |
| `IMorphoClosedMarketAdapter.sol`, `IFacilityEscrow.sol` | Unchanged. |

## 5. State machines and core workflows

Four aggregates carry explicit state machines. The liquidation request's lifecycle is the heart of the system: it either fills from commitments while the market is closed, or waits in the queue for a reopening auction.

### 5.1 Liquidation request

Diagram title: "Requests fill from commitments or wait for a reopening auction".

Diagram reproduced as text. [AMENDED D-14, D-23: the original 7-state diagram becomes the 10-state diagram below.]

Original PDF diagram (7 states):

- States: `Pending`, `Reserved`, `Filled` (final), `Queued`, `Returned to venue` (final), `In auction`, `Auctioned` (final).
- Transitions:
  - `Pending` -> `Reserved`: capacity free.
  - `Reserved` -> `Filled`: fresh price, within floor.
  - `Pending` -> `Queued`: queue busy or no capacity.
  - `Reserved` -> `Queued` (down) and `Queued` -> `Reserved` (up): down, reservation TTL expired; up, capacity appears, queue drains.
  - `Queued` -> `Returned to venue`: after regular open.
  - `Queued` -> `In auction` (down) and `In auction` -> `Queued` (up): down, reopening event; up, unfilled, back to queue head.
  - `In auction` -> `Auctioned`: filled at clearing price.
- Notes: `Pending`, `Reserved`, `Queued` and `In auction` move to `Cured` when the venue reports a cure. A partial fill splits a request: the filled part completes; the rest keeps its sequence at the queue head. Shaded boxes are final states.

Amended diagram (10 states) [AMENDED D-14, D-23]:

- States (10): `Pending`, `Reserved`, `Queued`, `InAuction`, `Settling`, `Filled`, `Auctioned`, `ReturnedToVenue`, `Cured`, `Cancelled`.
- Final states: `Filled`, `Auctioned`, `ReturnedToVenue`, `Cured`, `Cancelled`.
- `Cancelled` carries a reason: `VenueCancelled` or `LiquidatedElsewhere`.
- Transitions:
  - `Pending` -> `Reserved`: capacity free.
  - `Pending` -> `Queued`: queue busy or no capacity.
  - `Reserved` -> `Settling`: fresh price, within floor, health check passes; fill decided. [AMENDED D-23, D-27]
  - `Settling` -> `Filled`: settlement receipt (path from `Reserved`). [AMENDED D-23]
  - `Reserved` -> `Queued`: reservation TTL expired (not applicable while `Settling`).
  - `Queued` -> `Reserved`: capacity appears, queue drains.
  - `Queued` -> `InAuction`: reopening event, request is in the auction snapshot.
  - `InAuction` -> `Queued`: unfilled, back to queue head.
  - `InAuction` -> `Settling`: filled at clearing price; fill decided. [AMENDED D-23]
  - `Settling` -> `Auctioned`: settlement receipt (path from `InAuction`). [AMENDED D-23]
  - `Settling` -> `Queued`: after N failed settlement retries, reservation released, requeued at head, `SettlementFailed` raised. [AMENDED D-23]
  - `Queued` -> `ReturnedToVenue`: after regular open. [AMENDED D-67: whenever a request is `Queued`, or is requeued, while the asset's phase is `Open`; also after a halt resumption.]
  - `Pending`, `Reserved`, `Queued`, `InAuction` -> `Cured`: the venue reports a cure.
  - `Pending`, `Reserved`, `Queued`, `InAuction` -> `Cancelled`: venue `Cancel` command with reason. [AMENDED D-14]
- A partial fill splits a request: the filled part completes; the rest keeps its sequence at the queue head.

Caption: LiquidationRequest lifecycle · 10 states [AMENDED D-14, D-23: original caption "7 states"].

Every transition is triggered by a command, a domain event or a scheduler tick, never by wall-clock reads inside the aggregate. Invalid transitions return `ErrInvalidTransition` and change nothing.

### 5.2 Other state machines

| Aggregate | States | Transitions |
|---|---|---|
| Market phase (per asset) | `Open`, `Closed` [AMENDED D-07: `Open`, `Closed`, `Reopening`] | `Open` -> `Closed` at 16:00 New York time, on a holiday or on a halt; `Closed` -> `Open` at 09:30 on a trading day or on halt resumption. Reopening events fire at Sunday or holiday-eve 20:00, at each 09:30 open and at each halt resumption. [AMENDED D-07, D-08, D-09, D-10: `Open` -> `Closed` at 16:00 (13:00 on early-close days), on a holiday, or on a halt (halt implies `Closed`). `Closed` -> `Reopening` at each reopening event: Sunday or holiday-eve 20:00, in-session halt resumption, and 09:30 on a trading day. `Reopening` -> `Open` at event time + auction duration, clipped at the session close; `Reopening` (from the Sunday or holiday-eve 20:00 event) -> `Closed` at the end of its window, since the market stays closed until 09:30 [AMENDED D-08]. Off-session halt resumption raises no event. The weeknight 20:00 resumption raises nothing.] |
| Commitment | `Posted`, `Active`, `Expired`, `Cancelled` | `Posted` -> `Active` at window start; `Posted` -> `Cancelled` by the provider before window start; `Active` -> `Expired` at window end. No exit from `Active` except expiry. [AMENDED D-17: the fee is recorded at `Posted` -> `Active` using that tick's reference price. D-15: `Expired` and fully consumed commitments are pruned from the live set. D-L2-06: a `Posted` commitment whose window ends without activation also goes to `Expired`.] |
| Reservation | `Held`, `Consumed`, `Released` | `Held` -> `Consumed` on fill; `Held` -> `Released` on cure or TTL expiry. [AMENDED D-14, D-23: `Held` -> `Released` also on cancel and on `SettlementFailed` after N retries. While the request is `Settling` the TTL does not apply.] |
| Reopening auction | `Scheduled`, `Collecting`, `Cleared` | `Scheduled` -> `Collecting` at the reopening event; `Collecting` -> `Cleared` at cutoff, with or without fills. |

### 5.3 Workflow: a weekend shock

1. Friday 16:00: the asset's phase becomes `Closed`. Commitments for the weekend window turn `Active`.
2. Saturday: the reference price drops 15%. A venue submits requests for positions with health below 1.
3. Each request takes a sequence number. If the queue is empty, the capacity book reserves from the cheapest commitments; the request fills at the discounted price once a fresh reference price confirms the floor. [AMENDED D-23, D-27: the fill passes the fill-time health check, moves through `Settling` and is `Filled` on the settlement receipt.]
4. When commitments run out, new requests are queued and `LiquidationQueued` tells the venue to block withdrawals for those borrowers.
5. A borrower adds collateral: the venue cures the request and it leaves the queue.
6. Sunday 20:00: the reopening event opens an auction with the queue snapshot. Providers and liquidators bid for 15 minutes; the auction clears at one price; unfilled requests return to the queue head. [AMENDED D-07: the asset is in the `Reopening` phase during the collection.]
7. Monday 09:30: a second auction clears the remainder. Anything still queued moves to `ReturnedToVenue`, and the venue liquidates normally in the open market.

## 6. Architecture

The system is a hexagonal (ports and adapters) Go service. The domain core holds every business rule and imports only the standard library; the application layer orchestrates use cases; adapters on both sides connect transports and third-party services through ports. [AMENDED D-18: ports may import domain aggregates, because repositories return them; the domain still imports nothing outside the standard library.]

Diagram title: "The domain core depends on nothing; adapters plug into ports on both sides". Diagram reproduced as text (layer list):

- Driving adapters (left): HTTP API, CLI, Backtest harness, Scheduler ticks. [AMENDED D-26: and the `evm` watcher.]
- Application services (use cases, unit of work, outbox, retries), containing:
  - Domain core (standard library only): Capacity, Liquidation, Auction, Escrow and fees, Market schedule.
- Driven ports and adapters (right): Clock, Price feed, Calendar and halts, Repositories and UoW, Event publisher, Settlement, Venue notifier. [AMENDED D-22: `Venue notifier` is replaced by `Venue gateway`.]

Caption: Arrows show call direction. Source-code dependencies all point inward: adapters import app and domain, app imports domain and port interfaces, and the domain imports nothing outside the Go standard library.

Caption: Hexagonal architecture · domain core, application layer, ports and adapters

### 6.1 Layers

| Layer | Contains | May import |
|---|---|---|
| `domain` | Aggregates, entities, value objects, domain events, domain errors, pure domain services (auction clearing) | Standard library only |
| `app` | Use cases (one file per command), command and view structs, unit-of-work orchestration, event handlers between contexts | `domain`, `ports` |
| `ports` | Driven-port interfaces and their DTOs | `domain` (value objects only) [AMENDED D-18: `domain` (value objects and aggregates)] |
| `adapters` | HTTP, CLI, scheduler, persistence, price feeds, calendar, settlement, notifier implementations [AMENDED D-22, D-26: venue gateway and the evm watcher in place of the notifier] | `app`, `ports`, `domain`, third-party libraries |
| `cmd` | Composition root: wiring, config, process lifecycle | Everything |

### 6.2 Repository layout

```
liqfacility/
  cmd/
    liqfacility/           # main: HTTP server + scheduler
    liqctl/                # CLI, includes `backtest run` and `bench run`
  internal/
    domain/
      shared/              # Price, Quantity, Money, BasisPoints, AssetID, errors
      schedule/            # MarketCalendar logic, phases, reopening events
      coverage/            # [AMENDED D-107, new] pure coverage computation (imports domain/shared only)
      capacity/            # CapacityBook, Commitment, Reservation
      liquidation/         # LiquidationRequest, LiquidationQueue
      auction/             # ReopeningAuction, clearing algorithm
      escrow/              # ProviderAccount, FeeLedger
      events/              # DomainEvent interface and event types
    app/
      capacity/  liquidation/  auction/  escrow/  scheduler/
    ports/                 # driven-port interfaces (sections 7.2 and 10.5)
    adapters/
      http/  cli/
      clock/  pricefeed/  calendar/  halts/  pooldepth/
      memstore/  membus/  simledger/  notifier/
      evm/                 # go-ethereum bindings: reference venue, escrow, Morpho adapter
    backtest/
      runner/              # scenario loader and replay
      baselines/           # strategies A, B and C (section 10.4)
      impact/              # DEX price-impact model
      report/              # metrics and comparison tables
    config/
  contracts/               # Foundry project (sections 10.2 and 10.3)
    src/
      RefVenue.sol                     # reference lending venue with facility hooks
      FacilityEscrow.sol               # provider escrow and fill settlement
      PhaseOracle.sol                  # market phase published by the facility
      MorphoClosedMarketAdapter.sol    # authorized adapter on Morpho Blue
      oracles/ReplayPriceOracle.sol    # deterministic oracle for tests and forks
    test/                  # unit, fuzz and invariant tests
    script/                # deployment and fork setup
  testdata/
    scenarios/             # golden scenarios (section 9.4)
    weekends/              # real-weekend benchmark inputs (section 10.6)
    pools/                 # DEX depth snapshots
    calendars/             # NYSE holiday files
  docs/
    srs.md                 # this document, exported
```

Layout amendments:

- [AMENDED D-18] `ports/` may import domain aggregates.
- [AMENDED D-20] `adapters/replayopens/` and `adapters/replayfeed/` are added (delivered in M6).
- [AMENDED D-22] `adapters/notifier/` is removed; the venue gateway lives in `adapters/evm/` (on-chain venues) and `adapters/simvenue/` (simulated venue for scenarios).
- [AMENDED D-26] `adapters/evm/watcher/` is added: the driving watcher for `Cured` events and position polls.
- [AMENDED D-34] `backtest/baselines/` holds strategies A, B, C and E.
- [AMENDED D-32] `testdata/weekends/` holds the perp-reconstructed reference and official-price inputs; `testdata/weekends/positions.yaml` holds the positions of D-36.
- [AMENDED D-29] `contracts/` also holds the committed `anvil --dump-state` file at a pinned block and its refresh script.
- [AMENDED D-30] `contracts/src/mocks/MockStockToken.sol` is added: a mock ERC-20 stock token with an optional transfer-allowlist mode (default off).
- [AMENDED D-01, D-37] `docs/` also holds `decisions.md` and `plan.md`; `docs/srs.md` is the only spec agents read.

### 6.3 Dependency rules

1. `internal/domain/...` MUST NOT import anything outside the standard library or other `domain` packages. Contexts may import `domain/shared` and `domain/events`, never each other.
2. Contexts collaborate only through domain events handled in `app`. For example, `CapacityExhausted` from Capacity is handled by a Liquidation use case.
3. `app` MUST NOT import `adapters`. Adapters are injected through `ports` interfaces in `cmd`.
4. A test in `internal/archtest` MUST enforce rules 1 to 3 using `go/packages`, and fail CI on any violation. [AMENDED D-18: the archtest also encodes that `ports` may import domain aggregates.]

### 6.4 Code conventions

- Aggregates expose behavior methods, never setters. State changes return the events they raised: `func (b *Book) Reserve(...) ([]Slice, []events.Event, error)`.
- Constructors validate and return `(T, error)`. Zero values of value objects are invalid and rejected by constructors.
- Errors are sentinel values or typed errors in `domain/shared/errors.go`, compared with `errors.Is` and `errors.As`.
- No package-level mutable state, no `init()` side effects, no goroutines in `domain`.
- Every exported identifier has a doc comment that uses the ubiquitous-language term from section 1.3.
- [AMENDED D-06] No `time.Now()` outside `adapters/clock`.

## 7. Ports and adapters

The core depends only on the interfaces below. Every driven port ships with an in-memory or replay adapter in the MVP, so the full system runs and is tested without network access. Third-party connectors are additional adapters behind the same ports.

### 7.1 Driving ports (use cases)

Application services implement these. HTTP handlers, the CLI and the backtest harness call them; nothing else does. [AMENDED D-26: the `evm` watcher is also a driving adapter and calls `LiquidationService.Cure` and `LiquidationService.Cancel`.]

```go
package app

type CapacityService interface {
    RegisterProvider(ctx context.Context, cmd RegisterProvider) (ProviderID, error)
    PostCommitment(ctx context.Context, cmd PostCommitment) (CommitmentID, error)
    CancelCommitment(ctx context.Context, cmd CancelCommitment) error
    CapacityCurve(ctx context.Context, asset AssetID, at time.Time) (CapacityCurve, error)
}

type LiquidationService interface {
    Submit(ctx context.Context, cmd SubmitLiquidation) (RequestID, error)
    Cure(ctx context.Context, cmd CureLiquidation) error // [AMENDED D-66: the command carries VenueID; another venue's request is ErrNotFound]
    Cancel(ctx context.Context, cmd CancelLiquidation) error // [AMENDED D-14, new: FR-LIQ-12]
    Status(ctx context.Context, id RequestID) (RequestView, error)
}

type AuctionService interface {
    PlaceBid(ctx context.Context, cmd PlaceBid) (BidID, error)
    Indicative(ctx context.Context, asset AssetID) (IndicativeView, error)
}

type EscrowService interface {
    Deposit(ctx context.Context, cmd Deposit) error
    Withdraw(ctx context.Context, cmd Withdraw) error
    Balance(ctx context.Context, p ProviderID) (BalanceView, error)
}

// Scheduler is driven by the clock: phase transitions, TTL expiry,
// window expiry, settlement retry, auction open and close.
// [AMENDED D-61: settlement retry is tick-driven through SettlementDriver.RunDue.]
// [AMENDED D-107: and coverage publication, FR-COV-05.]
type Scheduler interface {
    Tick(ctx context.Context, now time.Time) error
}
```

Every command struct carries an `IdempotencyKey string`. Services return domain errors (`ErrMarketOpen`, `ErrWindowBinding`, `ErrInsufficientEscrow`, ...) that adapters map to transport codes. [AMENDED D-16, D-23: further domain errors include `ErrStalePrice` and `ErrInvalidTransition`.]

[AMENDED D-11] The M6 scheduler persists a cursor (the last processed instant) so that `Tick` after a restart emits each transition exactly once.

### 7.2 Driven ports (infrastructure)

```go
package ports

// Clock is the only source of time. Domain code never calls time.Now.
type Clock interface{ Now() time.Time }

// PriceFeed returns the reference price used for fills and floors.
type PriceFeed interface {
    Latest(ctx context.Context, asset AssetID) (PriceObservation, error) // price + observed_at + source
}

// OfficialOpen returns the official opening price after a regular open.
type OpeningPrints interface {
    OpeningPrice(ctx context.Context, asset AssetID, session time.Time) (Price, error)
}

type MarketCalendar interface {
    IsTradingDay(ctx context.Context, day time.Time) (bool, error)   // [AMENDED D-10: replaced by Session]
    Holidays(ctx context.Context, year int) ([]time.Time, error)
    // [AMENDED D-10, new] Session returns the regular session of a day. ok is
    // false on a non-trading day. On half days close is the early close and the
    // phase after it is Closed.
    Session(ctx context.Context, day time.Time) (open, close time.Time, ok bool, err error)
}

type HaltFeed interface {
    ActiveHalts(ctx context.Context, at time.Time) ([]Halt, error)
    HaltsBetween(ctx context.Context, from, to time.Time) ([]Halt, error) // [AMENDED D-51: halts overlapping (from, to], including those that started and resumed inside it]
}

// Repositories: one per aggregate. Optimistic concurrency via version.
type CapacityBookRepo interface {
    Load(ctx context.Context, asset AssetID, w CapacityWindow) (*capacity.Book, error) // [AMENDED D-15: Load(ctx, asset) (*capacity.Book, error); keyed by asset only, the window is a commitment attribute]
    Save(ctx context.Context, b *capacity.Book, expectedVersion uint64) error
}
type RequestRepo interface { /* Load, Save, ByAsset */ }
type QueueRepo interface { /* Load, Save */ }
type AuctionRepo interface { /* Load, Save, Open */ }
type ProviderAccountRepo interface { /* Load, Save */ }

// UnitOfWork saves aggregates and outbox events atomically.
type UnitOfWork interface {
    Do(ctx context.Context, fn func(tx Tx) error) error
}

// Outbox publishes domain events after commit.
type EventPublisher interface {
    Publish(ctx context.Context, events ...DomainEvent) error
}

// Settlement moves tokens and stablecoins.
type Settlement interface {
    Execute(ctx context.Context, ins SettlementInstruction) (SettlementReceipt, error)
    Balances(ctx context.Context, p ProviderID) (EscrowBalances, error)
    // [AMENDED D-22, D-24, new] Lock and Unlock move provider funds in and out of
    // the locked state on the settlement layer and return a receipt.
    Lock(ctx context.Context, p ProviderID, amount Money) (SettlementReceipt, error)
    Unlock(ctx context.Context, p ProviderID, amount Money) (SettlementReceipt, error)
}
// [AMENDED D-22, D-23] SettlementInstruction carries the VenueID (routing: RefVenue
// to FacilityEscrow.settleFill, Morpho to MorphoClosedMarketAdapter) and a unique
// FillID. Execute is idempotent per FillID: the adapter checks "already settled?"
// before any retry.

// [AMENDED D-22] VenueNotifier is removed. Notification is VenueGateway.Notify.
// VenueNotifier informs lending venues of request state changes.
// type VenueNotifier interface {
//     Notify(ctx context.Context, venue VenueID, ev RequestStateChanged) error
// }

type IDGenerator interface{ New() string }
type SequenceSource interface{ Next(ctx context.Context) (Sequence, error) }
```

[AMENDED D-18] Port signatures may use domain aggregates (for example `*capacity.Book`); the archtest encodes this.

[AMENDED D-12] Port DTOs use the value objects of section 3.3 only; adapters convert external decimals with an explicit rounding mode.

### 7.3 Adapter catalog

| Port | MVP adapter | Production adapters (later) |
|---|---|---|
| `Clock` | `systemclock`, `fakeclock` (tests, backtest) | none |
| `PriceFeed` | `replayfeed` (CSV/Parquet), `staticfeed` (tests) [AMENDED D-20: `replayfeed` delivered in M6] | Chainlink 24/7 feeds, Kaiko, Coin Metrics, CF Benchmarks |
| `OpeningPrints` | `replayopens` [AMENDED D-20: delivered in M6] | Exchange data vendor |
| `MarketCalendar` | `filecalendar` (versioned YAML of NYSE holidays) [AMENDED D-05: 2025-2027 with holidays and early closes] | Vendor calendar API |
| `HaltFeed` | `replayhalts`, `nohalts` | Exchange halt feed |
| Repositories, `UnitOfWork` | `memstore` | `pgstore` (PostgreSQL, `pgx`) [AMENDED D-43: no `pgstore` in this build] |
| `EventPublisher` | `membus` (synchronous, ordered) | Kafka or NATS outbox relay |
| `Settlement` | `simledger` (in-memory double-entry ledger) [AMENDED D-22, D-24: with `Lock`/`Unlock` and fill-ID idempotency] | EVM adapter over `FacilityEscrow` (section 10.2) on Anvil and mainnet forks [AMENDED D-22: routes by venue ID] |
| `VenueNotifier` | `recordingnotifier` | `evm` venue gateway for the reference venue and the Morpho adapter (section 10.5) [AMENDED D-22: row removed; `VenueNotifier` is replaced by `VenueGateway.Notify`, adapters `simvenue` and `evm`] |
| Driving `evm` watcher | [AMENDED D-26, new row] `adapters/evm/watcher` | n/a |

Adapters MUST NOT contain business rules. Any decision that changes an outcome belongs in the domain or application layer.

## 8. Non-functional requirements

| ID | Category | Requirement |
|---|---|---|
| NFR-01 | Correctness | Invariants I1-I9 MUST be enforced inside aggregates and verified by property-based tests on every CI run. |
| NFR-02 | Determinism | Given the same commands, clock ticks and adapter data, the system MUST produce identical state and events. No map iteration order, goroutine timing or wall-clock reads may affect outcomes. |
| NFR-03 | Precision | No `float64` in `domain` or `app`. Fixed-point arithmetic uses `math/big` wrapped in value objects; overflow MUST be impossible by construction. [AMENDED D-12, D-13: values wrap immutable `big.Int`; every lossy operation takes an explicit `RoundDown` or `RoundUp`; `forbidigo` bans `float64` in domain and app (D-03).] |
| NFR-04 | Concurrency | Aggregates are saved with optimistic concurrency (version check). A conflicting save MUST retry the whole use case, up to 3 times, then fail with `ErrConflict`. |
| NFR-05 | Idempotency | Repeating any command with the same idempotency key MUST return the original result with no new side effects. |
| NFR-06 | Auditability | Every state change MUST be traceable to a command or a clock tick through stored domain events, kept append-only. |
| NFR-07 | Security | API callers MUST authenticate (API key per provider and per venue for the MVP). A provider can act only on its own commitments and escrow; a venue only on its own requests. [AMENDED D-43: the keys are stored hashed in configuration.] |
| NFR-08 | Input safety | All external input is validated at the adapter boundary and again by value-object constructors. |
| NFR-09 | Performance | `Reserve` and `Submit` MUST complete in under 5 ms at p99 with the in-memory store for books of up to 10 000 commitments. `Clear` MUST complete in under 50 ms for 10 000 orders. [AMENDED D-15: the book holds only live commitments; expired and fully consumed commitments are pruned so the bound holds as the book ages.] |
| NFR-10 | Observability | Structured logs (`log/slog`, JSON) with request ID and aggregate ID on every line; Prometheus metrics for queue depth, available capacity, fills, auction volume and reservation expiries; OpenTelemetry traces across use cases. [AMENDED D-43: delivered in M6; the OpenTelemetry exporter is stdout.] |
| NFR-11 | Configuration | All tunables (TTLs, staleness, lead time, auction duration, stress margin, feature flags) come from one typed config file with defaults and validation at startup. [AMENDED D-04: one strict YAML file (`gopkg.in/yaml.v3`); unknown keys are an error; every SRS tunable is declared in M0. New tunables from the amendments include: settlement retry count N (D-23), watcher confirmations (default 10 on Base, D-26), per-market discount cap (D-27), PhaseOracle `validUntil` margin (D-25), fill-time health check LTV (D-27), impact sweep multipliers (default 0.5, 1, 2; D-33), stress thresholds (5% and 3%; D-35), LTV distribution (D-36), Baseline B participation rate (D-34). D-66: the asset universe and the reconciliation interval; D-64: the evm address tables (escrow, stablecoin, PhaseOracle, providers with signer key environment names, venues); the scheduler cursor file of D-11 is replaced by the persisted scheduler state of D-52. D-95/D-106: `liquidation.target_buffer_bp`. D-107: `coverage.stress_drop_bp`, `coverage.min_ratio_bp`, `coverage.publish_interval`, `coverage.valid_until_margin`, and per RefVenue market `lltv_base`, `lltv_boost`, `min_coverage_bp` (FR-COV-11).] |
| NFR-12 | Portability | Go 1.23+, a single static binary, no CGO. The domain package imports only the standard library. [AMENDED D-02: Go 1.24 (go.mod `go 1.24`, toolchain 1.24.6 via gvm).] |
| NFR-13 | Code quality | `gofmt`, `go vet`, `staticcheck` and `golangci-lint` clean; domain and app packages at >= 90% line coverage, with `-race` passing. [AMENDED D-03: enforced by `make ci` and GitHub Actions; golangci-lint is pinned; also `archtest`, a traceability gate and `forge test`.] |

## 9. Testing strategy

Development is strictly test-first: no production code is written without a failing test that requires it. Tests are the executable form of this SRS, so each one names the requirement or invariant it covers.

### 9.1 TDD workflow for the coding agent

1. Pick the next requirement in milestone order (section 11).
2. Write one failing test named after it (`TestFR_LIQ_03_NewRequestJoinsQueueTailWhenQueueNonEmpty`). Run it and confirm it fails for the expected reason.
3. Write the minimum code to pass. Run the whole package.
4. Refactor with all tests green. Keep domain methods small and free of I/O.
5. Commit with the requirement ID in the message. Never commit a red test suite. [AMENDED D-40: the test author's explicit `red:` commit is the only red commit, on a worktree branch; nothing merges to `main` or gets tagged before the user reviews the merge diff.]

[AMENDED D-40, D-41, D-42] Execution model. Each lane is a trio in its own worktree: a test author (writes failing tests only), an implementer (may not touch `*_test.go`), and a read-only verifier. One Workflow run covers one stage or wave (about 10 agents at most) with user review between. If the spec is ambiguous, the agent halts its lane and appends to `docs/decisions.md`; the lane waits for the user.

### 9.2 Test layers

| Layer | Scope | Tools | Share of tests |
|---|---|---|---|
| Domain unit | Value objects, aggregate methods, invariants; no mocks needed | `testing`, table-driven tests | ~60% |
| Property-based | Invariants I1-I9 under random command sequences | `testing/quick` or `pgregory.net/rapid` [AMENDED D-03: `pgregory.net/rapid`] | ~10% |
| Application | Use cases with in-memory adapters and `fakeclock` | `testing` | ~20% |
| Adapter contract | One shared test suite per port, run against every adapter (memstore and pgstore must pass the same suite) [AMENDED D-43: no `pgstore`; the suite runs against `memstore` and the other in-repo adapters] | `testing`, `testcontainers-go` for PostgreSQL [AMENDED D-43: `testcontainers-go` is not used] | ~5% |
| Scenario (acceptance) | End-to-end weekends through the HTTP API and the backtest harness | Golden files | ~5% |

[AMENDED D-29] The fork suite (Morpho on Base) runs offline from a committed `anvil --dump-state` at a pinned block, with a refresh script.

### 9.3 Mandatory property tests

- **Capacity:** for random sequences of `Post`, `Reserve`, `Release`, `Consume` and clock ticks, I1, I2 and I4 hold after every step.
- **Queue:** for random submits and cures, served order equals sorted (eligibility time, sequence) order (I5). [AMENDED D-14: random cancels are included.]
- **Auction:** for random sell and buy books, every fill price is identical (I8), no fill is below its floor (I9), and executed volume equals the maximum achievable at any single price.
- **Escrow:** total locked <= total escrowed for every provider; settlements conserve tokens and money (I7). [AMENDED D-23: replayed fill IDs do not change balances.]
- **Coverage:** [AMENDED D-107, new] never overstated under rounding (FR-COV-03); monotonic in capacity and in stress drop; restore-to-target leaves LTV <= target at the stress price; underwater positions count full collateral (FR-COV-04).

### 9.4 Golden scenarios

Each scenario is a YAML file under `testdata/scenarios/` with a golden report. The MVP MUST include at least:

1. **Quiet weekend:** no liquidations; all commitments expire; fees accrue.
2. **Moderate shock:** -8% Saturday move; all liquidations filled from commitments; queue stays empty.
3. **Severe shock:** -20% on one stock; commitments exhausted; queue clears in the Sunday 20:00 auction.
4. **Thin auction:** the Sunday auction clears only part; the remainder clears at the Monday open; any residual returns to the venue.
5. **Cures:** borrowers repay while queued; queue order stays correct.
6. **Trading halt:** a weekday single-stock halt uses the same path.
7. **Stale price:** the feed stops updating; no fills occur; reservations expire and requests requeue at the head.

[AMENDED D-14, D-23] Golden report files are generated once, reviewed by the user, then frozen. Cancel and settlement-failure behaviour are covered by application-layer tests for FR-LIQ-12 and FR-LIQ-13 in addition to the seven scenarios.

### 9.5 Test doubles

Use the real in-memory adapters wherever possible instead of mocks. Hand-written fakes are allowed for `Clock`, `PriceFeed` and `VenueNotifier`. Generated mocks are not allowed in domain tests. [AMENDED D-22: `VenueNotifier` is replaced by `VenueGateway`; the hand-written fake is `simvenue`.]

## 10. Venue integration and benchmark

The facility only works when a venue routes closed-market liquidations to it, so the project proves that integration in two environments and measures the result against today's alternatives. No venue's permission is needed for any of it.

### 10.1 Test environments

| Environment | What it proves | Facility semantics available |
|---|---|---|
| Reference venue on Anvil | The full mechanism works end to end on-chain | All: commitments, queue with withdrawal blocks, cures, reopening auctions |
| Morpho adapter on a mainnet fork | The facility fits a production lending protocol's real code and share accounting | Commitment fills through borrower opt-in; the queue is soft (see FR-MOR-04) |
| Backtest with baselines | The facility beats today's strategies on real weekends | All, compared with strategies A to C [AMENDED D-34: A, B, C and E] |

[AMENDED D-31] The Morpho environment is a fork of Morpho Blue on Base.

### 10.2 Reference venue and facility contracts (FR-VEN)

A minimal Solidity lending market with the facility's hooks built in. It is the integration any venue would copy, and the only place the full queue and auction semantics run on-chain. Built with Foundry. [AMENDED D-38: wording corrected. `RefVenue` is the only place the queue semantics (withdrawal blocks, cures, return to venue) run on-chain; the reopening auction is cleared by the Go core, and its fills settle on-chain through `FacilityEscrow.settleFill`.]

| ID | Requirement |
|---|---|
| FR-VEN-01 | `RefVenue` MUST implement one isolated market: one tokenized-stock collateral token, one loan token (USDC), a fixed LLTV and an oracle. Functions: `supply`, `withdraw`, `borrow`, `repay`, `supplyCollateral`, `withdrawCollateral`. Debt and supply MUST use share accounting with rounding in the protocol's favor, mirroring Morpho Blue, and `repay` MUST accept either assets or shares. [AMENDED D-107: the fixed LLTV becomes two thresholds, `lltvBase` and `lltvBoost`, with the coverage gate of FR-COV-08; `lltvBoost` is the liquidation threshold.] |
| FR-VEN-02 | `PhaseOracle` MUST record each asset's market phase, writable only by the facility operator. While the phase is `Closed`, `RefVenue`'s open-market `liquidate` MUST revert; unhealthy positions are liquidated only through the facility. [AMENDED D-07, D-25: the phase is `Open`, `Closed` or `Reopening`; `liquidate` also reverts during `Reopening`. Each published phase carries a `validUntil` timestamp; after expiry the oracle reads as `Open`, so a dead facility cannot freeze liquidations. D-107: `PhaseOracle` also stores per-token coverage with its own `validUntil`; expired coverage reads 0 (FR-COV-07).] |
| FR-VEN-03 | When the facility queues a position, `RefVenue` MUST block `withdrawCollateral` and `borrow` for it, allow `repay` and `supplyCollateral`, and emit `Cured` once the position is healthy again. [AMENDED D-25: queue marks (withdrawal blocks) lapse at their `validUntil` expiry, so a dead facility cannot trap borrowers.] |
| FR-VEN-04 | `settleFill(positionId, collateralQty, debtRepaid)` MUST be callable only by `FacilityEscrow`, and MUST atomically pull USDC from provider escrow, repay the debt, and transfer the collateral to the provider. Invariant I7 MUST hold on-chain. [AMENDED D-22, D-23, D-28: `FacilityEscrow.settleFill(fillId, ...)` is the entry point for RefVenue fills. It rejects a fill ID already settled; it enforces implied price >= oracle x (1 - maxDiscount) (floor check, I9); and fills are sized so that USDC paid <= remaining debt. The excess-to-borrower path is a safety net, paid in USDC. A shortfall is bad debt socialised to suppliers (Morpho style).] |
| FR-VEN-05 | After a request moves to `ReturnedToVenue`, or the phase becomes `Open`, normal liquidation MUST be enabled again for that position. |
| FR-VEN-06 | `FacilityEscrow` MUST hold provider USDC, allow withdrawal of free balance only, lock and unlock on operator instruction, and emit an event for every change. For the MVP a single operator key instructs it; this trust assumption MUST be documented in the contract and the README. [AMENDED D-24: `FacilityEscrow` is balance truth.] |
| FR-VEN-07 | Foundry tests MUST include fuzz and invariant tests for: solvency (assets >= claims), share accounting, no withdrawal while queued, and escrow conservation. [AMENDED D-23, D-25: and fill-ID idempotency and queue-mark lapse.] |
| FR-VEN-08 | [AMENDED D-30, new] `MockStockToken` MUST be a mock ERC-20 stock token with an optional transfer-allowlist mode (default off). One test MUST cover provider eligibility for a restricted token: a provider not on the allowlist cannot receive collateral. |

### 10.3 Morpho pre-liquidation adapter (FR-MOR)

Morpho Blue lets a borrower authorize an external contract to manage their position. Morpho's own pre-liquidation contracts use this to run custom liquidation rules before standard liquidation. The facility's adapter uses the same authorization to fill liquidations from commitments while the market is closed.

| ID | Requirement |
|---|---|
| FR-MOR-01 | A fork-setup script MUST create a Morpho Blue market on an Ethereum or Base mainnet fork at a pinned block: a tokenized-stock collateral token, USDC, an enabled LLTV and interest-rate model, and `ReplayPriceOracle` serving scenario prices. [AMENDED D-31: the fork is Base. D-30: the collateral token is `MockStockToken`.] |
| FR-MOR-02 | `MorphoClosedMarketAdapter` MUST act only for borrowers who authorized it, and only while the asset's phase is `Closed` or `Reopening`. It repays the borrower's debt with escrowed USDC and withdraws collateral to the provider, at the reference price less the commitment's discount. [AMENDED D-22, D-23: invoked by `Settlement` routing on venue ID, with fill-ID idempotency.] |
| FR-MOR-03 | The adapter MUST trigger only when a position's LTV is at or above a configured threshold below the market's LLTV, and MUST leave the position no less healthy than before. [AMENDED D-27: the health check runs at fill time with the fill's reference price: the fill is allowed iff discount < 1 - LTV. The Morpho per-market discount cap is <= 1 - LLTV. An underwater position (LTV >= 1) may still be filled to cap loss; the shortfall is recorded (D-28). D-106: Morpho fills are sized restore-to-target per FR-LIQ-16, subject to D-93.] |
| FR-MOR-04 | The adapter's limits MUST be covered by tests and stated in the README: above the LLTV, Morpho's standard liquidation remains open to anyone; the adapter cannot block withdrawals; a position liquidated elsewhere MUST cancel its request with reason `LiquidatedElsewhere`. [AMENDED D-14, D-26: the cancel is issued by the evm watcher after N confirmations (default 10 on Base) through `Cancel(LiquidatedElsewhere)`. D-107: Morpho's LLTV is fixed per market, so the coverage gate cannot apply; coverage is published but informational for the adapter, and the README states this (FR-COV-10).] |
| FR-MOR-05 | The Go `evm` adapter MUST drive the contract through generated go-ethereum bindings behind the `VenueGateway` port. |
| FR-MOR-06 | Fork tests MUST be reproducible: pinned RPC block, pinned contract addresses, and no network access beyond the fork's RPC. [AMENDED D-29: CI runs offline from a committed `anvil --dump-state` at the pinned block, with a refresh script; the live fork RPC is used only to refresh the dump.] |

### 10.4 Baselines and price impact (FR-BL)

The benchmark runs the same scenarios under four strategies. [AMENDED D-34: baselines A, B, C and E, plus the facility as strategy D.]

| ID | Requirement |
|---|---|
| FR-BL-01 | **Baseline A, frozen feed:** the venue's price is held at Friday's close until feeds resume on Sunday at 20:00. Liquidations then run at Morpho's liquidation incentive factor. A liquidator acts only if the bonus exceeds price impact plus gas, and sells seized collateral through the price-impact model. [AMENDED D-94: A runs continuously from feed resumption (Sunday 20:00 ET) to the Monday open, re-checking at every path point like E; a position is liquidatable iff LTV > LLTV (strict, Morpho convention).] |
| FR-BL-02 | **Baseline B, blocked liquidations:** no liquidation while the market is closed; everything is liquidated after the regular open, at the opening price, through the price-impact model. [AMENDED D-34: sells at the open into underlying-market depth with a configurable participation-rate impact model, in place of the DEX price-impact model.] |
| FR-BL-03 | **Baseline C, static cap:** baseline A's mechanics with loan-to-value capped at a configured level (default 60%). |
| FR-BL-04 | **Strategy D, the facility:** the full mechanism, through the same application services as production. [AMENDED D-94: D's Unresolved counts every quantity returned to the venue at the open whose position still has LTV above its LLTV. D-95: fills are sized per FR-LIQ-16.] |
| FR-BL-05 | The price-impact model MUST compute the average execution price for a sale size from DEX depth snapshots: constant-product math for full-range pools and tick-walking for concentrated-liquidity pools. Snapshots are versioned files under `testdata/pools/`. [AMENDED D-33: the model uses empirical impact curves (Kraken order-book walks and Jupiter quotes; `testdata/pools/impact_curves.csv` and Kraken books); constant-product and tick-walking math are dropped. Interpolation between measured points MUST understate impact (conservative for the baselines). Every result is reported at impact sweeps 0.5x, 1x and 2x.] |
| FR-BL-06 | Each strategy MUST report the FR-BT-03 metrics plus borrower loss (penalty and slippage beyond the price move), provider profit and loss after a configurable hedging cost, and time to resolution. The report MUST include one comparison table across strategies. [AMENDED D-94: Baseline A's borrower loss is the liquidation penalty only (seized value - debt repaid); impact slippage is the liquidator's cost and only decides whether the liquidator acts. The hedging cost is a sweep of 0, 50 and 150 bp of seized value.] [AMENDED D-33, D-35, D-36: the report includes the impact sweep, the LTV sensitivity run, and the stress-criterion label per weekend.] |
| FR-BL-07 | All four strategies MUST consume identical scenario inputs, and runs MUST be deterministic (FR-BT-04). [AMENDED D-34: all five strategies A, B, C, D and E. D-94: identical inputs includes one collateral rounding rule (one shared helper, so baselines and the facility scenario builder produce identical positions) and one liquidation trigger, LTV > LLTV, for every strategy; D-96: A-partial is a sixth strategy. D-108: D+coverage is a seventh (FR-BL-13).] |
| FR-BL-08 | [AMENDED D-34, new] **Baseline E, 24/7 feed with continuous weekend DEX liquidation:** liquidations run continuously through the weekend against the 24/7 feed (perp-reconstructed reference), with the liquidator selling into the empirical impact curve at each liquidation. |
| FR-BL-09 | [AMENDED D-32, D-35, new] The report MUST name the 24/7 feed "perp-reconstructed reference" everywhere; where Chainlink 24/7 values exist for a weekend it MUST compare both series; it MUST label each weekend stressed or not and state the triggering criterion (Monday gap or perp drawdown). [AMENDED D-97: the report also carries the per-position breakdown section of FR-BL-11. D-98: the LLTV sweep of FR-BL-12 is its own section. D-99: stress is downside-only (Monday gap <= -threshold or perp drawdown <= -threshold); positions are labelled "stylized (not measured)".] |
| FR-BL-10 | [AMENDED D-96, new] **Baseline A-partial:** Baseline A's continuous mechanics (FR-BL-01), but each liquidation repays only enough debt to restore LTV to (LLTV - `target_buffer_bp`) at Morpho's LIF (the pre-liquidation analogue); a full liquidation only when restoring is impossible. |
| FR-BL-11 | [AMENDED D-97, new] Metrics: fill volume in USD; borrower loss per dollar of debt repaid (bp); unresolved exposure in USD x hours (debt of each unresolved position x hours from when it first became liquidatable to resolution or the Monday open), plus each unresolved position's LTV at the Monday open. The report MUST include a standard per-position breakdown section per weekend and strategy: LTV before, trigger time, quantity, price, penalty, slippage, outcome, LTV at Monday open. |
| FR-BL-12 | [AMENDED D-98, new] **LLTV sweep:** scenarios at LLTV 60, 70, 75, 80 and 85%, with the position book spread evenly from (LLTV - 1000 bp) to LLTV, so bad debt is reachable. Reported as its own section. |
| FR-BL-13 | [AMENDED D-108, new] **Strategy D+coverage:** the facility (FR-BL-04) with the coverage gate (FR-COV-08). At each window start the benchmark computes the asset's coverage (FR-COV-01) from the committed capacity and the book. If coverage >= `coverage.min_ratio_bp`, the book may sit up to `lltvBoost`; otherwise new positions are capped at `lltvBase` (debts above `lltvBase` x collateral value at the window start are cut to it, as in Baseline C). The liquidation threshold is `lltvBoost` in both cases. |
| FR-BL-14 | [AMENDED D-108, new] **Benchmark grid.** Strategies A, A-partial, B, C, E, D and D+coverage, over the full grid, all reported: `lltvBoost` 60, 70, 75, 80, 85% with `lltvBase` fixed at 60% (the book spread per FR-BL-12); committed capacity 5, 10, 25, 50% of the asset's total collateral [AMENDED D-130: and 75, 100, 150%, labelled "capital-heavy" at >= 75%; the D+coverage stress drop is calibrated per asset at 1.5 x the worst observed downside closure move (weekends and weeknights), floored at 5%, with 15% kept as a sensitivity column]; hedging cost 0, 50, 150 bp of seized value; provider discount 200, 300, 500 bp; impact multiplier 0.5x, 1x, 2x. Scenarios: every stressed real weekend and stressed weeknight closure (downside-only tags, TSLA, NVDA, META, COIN, MSTR; D-99) and both synthetic shocks. Positions are labelled "stylized (not measured)". A parameter that does not change a strategy's mechanics (impact for D, hedging cost for everything but P&L) is applied without re-running the strategy. |
| FR-BL-15 | [AMENDED D-108, new] **Report order.** (1) Borrower cost per dollar of debt repaid (bp), per strategy. (2) Unresolved exposure in USD x hours, and the worst LTV at the open. (3) Highest LLTV with zero bad debt, per strategy and per capacity level ("zero" = zero over every scenario of the run). (4) Provider P&L after hedging cost, per discount, every negative cell flagged. (5) Coverage per weekend and asset, and the residual risk of existing boost positions on weekends where coverage fell below the minimum: D replayed on the uncapped boost book with the liquidation threshold at `lltvBoost`, reporting bad debt, unresolved exposure and worst LTV at the open (FR-COV-09). (6) One summary table: for each capacity level, the highest `lltvBoost` at which D+coverage has zero bad debt AND providers are profitable at a discount below A's bonus (LIF - 1 at that LLTV, in bp). "Profitable" = aggregate provider P&L after hedging > 0 over all scenarios at the 50 bp hedging cost, with the 0 and 150 bp results shown beside it [AMENDED D-109: confirmed; 150 bp is a robustness result, not a gate]. That cell is the headline result; if no cell qualifies the report says "not achievable" for that capacity level. [AMENDED D-109: (a) metric 1 also shows commitment fees paid per dollar of debt across all borrowers in the market, beside the per-fill discount cost; a headline cell is valid only if D's borrower cost including fees (discount cost per dollar repaid + fees per dollar of debt, in bp, each aggregated over the run) is below A's bonus. (b) The report also shows provider P&L excluding fees (discount captured minus hedging cost, fills only) and the worst single-scenario provider P&L (including fees, 50 bp hedging); the cell is marked "fee-dependent" if P&L excluding fees <= 0 and "fragile" if the worst scenario is negative. Neither mark empties the cell; both are printed in it.] [AMENDED D-130: (a) a headline cell counts only if the coverage gate actually opened (coverage >= minimum at the window start in every scenario), otherwise it prints "not achievable: coverage gate never opened"; (b) section 6 leads with a "required capacity" table, rows lltvBoost 70/75/80/85%, columns stress (per-asset calibrated, 15%), each cell the lowest capacity level at which the gate opened and the three headline conditions held, with the fee-dependent and fragile marks, or "not achievable"; (c) a chart-ready series of analytic vs simulated required capacity per LLTV; (d) the 1 - d line per tested discount (the LTV at or above which a fill cannot improve health); (e) the method section gives the stress-sale formula (L - T(1-x)) / (1 - T/(1-d)) with a worked example.] [AMENDED D-140: (a) item (3), the highest LLTV with zero bad debt, is replaced by a bad-debt table per strategy and lltvBoost (it saturated); (b) the report opens with an executive summary: the real-closure bad-debt statement, borrower cost per dollar repaid, unresolved exposure for weekends and weeknights separately, and the required-capacity table beside the analytic formula, which is labelled a stress result; (c) a discount sweep table (D's fills, borrower cost, provider P&L at 0/50/150 bp hedging per swept discount) with the count of runs.] |

### 10.5 Additional ports

These extend section 7.2.

```go
package ports

// PoolDepth returns DEX liquidity snapshots for the price-impact model.
type PoolDepth interface {
    Snapshot(ctx context.Context, asset AssetID, at time.Time) (PoolSnapshot, error)
}

// VenueGateway executes facility outcomes on a venue's contracts.
type VenueGateway interface {
    PublishPhase(ctx context.Context, asset AssetID, phase MarketPhase, validUntil time.Time) error // [AMENDED D-25: validUntil. D-66: no VenueID, one PhaseOracle shared by all venues]
    MarkQueued(ctx context.Context, pos PositionID, validUntil time.Time) error                       // [AMENDED D-25: the queue mark lapses at validUntil]
    // SettleFill(ctx context.Context, fill FillInstruction) (SettlementReceipt, error)             // [AMENDED D-22: removed; Settlement owns all fills]
    Position(ctx context.Context, venue VenueID, pos PositionID) (PositionView, error)                // [AMENDED D-58, new: single-position read for the fill-time health check]
    Positions(ctx context.Context, venue VenueID, asset AssetID) ([]PositionView, error)
    Notify(ctx context.Context, venue VenueID, ev RequestStateChanged) error                         // [AMENDED D-22, new: replaces VenueNotifier.Notify]
    PublishCoverage(ctx context.Context, asset AssetID, coverageBP int64, validUntil time.Time) error // [AMENDED D-107, new: FR-COV-05..07; validUntil exclusive]
}
```

| Port | MVP adapter | Purpose |
|---|---|---|
| `PoolDepth` | `filedepth` (versioned snapshots) [AMENDED D-33: reads the empirical impact curves] | Price impact for baselines and liquidator decisions |
| `VenueGateway` | `evm` (reference venue, Morpho adapter), `simvenue` (pure Go, for fast tests) | Phase publication, queue marking, fill settlement, position reads [AMENDED D-22: phase publication, queue marking, position reads and notification; fill settlement belongs to `Settlement`] |

### 10.6 Benchmark inputs

- **Real weekends:** at least three historical weekends with a Monday gap of 5% or more in a single name, using official Friday closes, Sunday-evening overnight prices and Monday opening prints. [AMENDED D-35: a weekend is labelled stressed iff the Monday gap or the worst weekend perp drawdown from Friday close crosses the threshold (default 5%, with a top-up at 3%, labelled); the report states the triggering criterion.]
- **Weekend token prices:** DEX trades and 24/7 feed values for the corresponding tokenized stocks, where they exist. [AMENDED D-32: the 24/7 feed is Hyperliquid perpetuals, named "perp-reconstructed reference" everywhere; if Chainlink 24/7 values exist for a weekend, the report compares both.]
- **Positions:** sized from current tokenized-stock lending markets, so the Sunday-night wave reflects real exposure rather than invented books. [AMENDED D-36: positions are derived from Kamino and xStocks totals and from the Aave V4 Base Equities Hub totals, recorded in `testdata/weekends/positions.yaml`. The LTV distribution is configurable (default 50% up to the market maximum) and a sensitivity run is reported. The report states that today's book is replayed on historical weekends, some of which predate the markets.]
- **Synthetic stress:** a -20% single-name shock and a -10% broad shock.

## 11. Delivery plan

Eleven milestones, built inside-out: domain first, then adapters, then contracts and the benchmark. Each milestone ends with a green suite and a tagged commit; the agent MUST NOT start a milestone until the previous one meets its exit criteria. [AMENDED D-39, D-40: after the Stage 0 freeze, the milestones M1-M5, the Solidity work (M8 contracts) and the impact model (M10 input) run in parallel lanes, each with its own exit gate (below). A tag is created only after the user reviews the merge diff. The "previous milestone" rule applies within a lane and to the integration milestones.]

1. **M0. Skeleton.** Go module, directory layout (section 6), Foundry project under `contracts/`, CI (lint, vet, `-race`, coverage gate, `forge test`), config loader, `fakeclock`.
   - Exit: empty packages compile; CI passes; dependency-rule check (6.3) runs in CI. [AMENDED D-01..D-05, D-37: module `github.com/EggsyOnCode/liqfacility`, binaries `liqfacility` and `liqctl`; Go 1.24 via gvm; GitHub Actions plus `Makefile`; strict YAML config with all SRS tunables; versioned NYSE calendar YAML. Stage 0b (shared kernel: `domain/shared` value objects, errors, `domain/events`, all `ports` interfaces, Solidity interfaces) is completed and signed off by the user before any lane starts; a later change to a frozen interface is a D-42 escalation.]
2. **M1. Value objects and market schedule.** `Price`, `Quantity`, `Money`, `BasisPoints`, `CapacityWindow`, `DiscountedPrice`; phase computation, holidays, halts, reopening events.
   - Exit: FR-MKT-01 to 06 pass; fixed-point rounding tests pass; zero `float64` in domain. [AMENDED D-06..D-13: includes Reopening phase, overnight Closed, halt rules, `Session`, pure `Transitions`, big.Int value objects and explicit rounding.]
3. **M2. Capacity context.** `CapacityBook` with post, cancel, reserve, release, consume, expire; capacity curve.
   - Exit: FR-COM-01 to 09 pass; property tests for I1, I2, I4 pass. [AMENDED D-15, D-16: one book per asset with pruning; stress price from `PriceFeed.Latest`.]
4. **M3. Liquidation context.** `LiquidationRequest`, `LiquidationQueue`, FIFO, partial fills, cures, TTL expiry, drain.
   - Exit: FR-LIQ-01 to 11 pass; property test for I5 passes. [AMENDED D-14, D-23, D-27: FR-LIQ-01 to 14 pass in their domain parts (10-state lifecycle, Cancel, Settling, settlement failure, fill-time health check); FR-LIQ-15 belongs to the evm watcher (M8).]
5. **M4. Escrow, fees and settlement.** `ProviderAccount`, fee ledger, `simledger`, reconciliation.
   - Exit: FR-ESC-01 to 04 and FR-COM-10 pass; property tests for I3 and I7 pass. [AMENDED D-23, D-24: FR-ESC-01 to 05 pass, `simledger` with `Lock`/`Unlock` and fill-ID idempotency; FR-ESC-06 is exercised in M6.]
6. **M5. Reopening auction.** Snapshot, bids, indicative price, clearing, allocation, requeue.
   - Exit: FR-AUC-01 to 08 pass; property tests for I8 and I9 pass; NFR-09 benchmark for `Clear` passes.
7. **M6. Application layer and interfaces.** Use cases, unit of work, outbox, `membus`, scheduler, HTTP API, CLI, auth, `simvenue`.
   - Exit: FR-API-01 to 03 pass; golden scenarios 1 to 7 pass end to end over HTTP. [AMENDED D-11, D-20, D-23, D-24, D-27, D-43: M6 also delivers `replayfeed` and `replayopens`, the scheduler with a persisted cursor, retries and `ErrConflict` (NFR-04), idempotency (NFR-05), the Settling flow with compensation, the fill-time health check, auth by hashed API keys (FR-API-04), and Prometheus plus OpenTelemetry with a stdout exporter. Exit: FR-API-01 to 04 pass. Golden report files are generated once, reviewed by the user, then frozen.]
8. **M7. Backtest harness.** Scenario loader, replay adapters, metrics for the facility alone.
   - Exit: FR-BT-01, 02 and 04 pass; at least one scenario built from real weekend price data. [AMENDED D-20: replay adapters were delivered in M6; two runs of one scenario are byte-identical (`cmp`).]
9. **M8. Reference venue and facility contracts.** `RefVenue`, `PhaseOracle`, `FacilityEscrow`, `ReplayPriceOracle`; the Go `evm` adapter against Anvil.
   - Exit: FR-VEN-01 to 07 pass; golden scenarios 2 to 4 pass with settlement on Anvil. [AMENDED D-22..D-26, D-28, D-30: FR-VEN-01 to 08 pass, including fill IDs, floor check, `validUntil`, queue-mark lapse and `MockStockToken`; the Go evm adapter provides Settlement routing per venue, `VenueGateway` and the watcher with confirmations (FR-LIQ-15).]
10. **M9. Morpho adapter.** Fork setup, `MorphoClosedMarketAdapter`, bindings, fork tests.
    - Exit: FR-MOR-01 to 06 pass; the moderate-shock scenario runs on the fork, including a position liquidated elsewhere. [AMENDED D-27, D-29, D-31: Base fork at a pinned block, LLTV-bounded cap, fill-time health, offline state dump for CI.]
11. **M10. Baselines and benchmark.** Strategies A to C, the price-impact model, pool snapshots, comparison report.
    - Exit: FR-BL-01 to 07 and FR-BT-03 pass; the report covers at least three real weekends and both synthetic shocks, rendered as Markdown with charts. [AMENDED D-32..D-36: strategies A, B, C and E plus the facility D; FR-BL-01 to 09; impact sweep, LTV sensitivity, stress-criterion labels, perp-reconstructed reference wording, Chainlink comparison where available, and honest-framing caveats.]

[AMENDED D-39] Parallel lanes after the Stage 0 freeze. Each lane has its own exit gate (`make ci` plus its milestone exit criteria plus the verifier report), and merges to `main` only after the user reviews its diff (D-40):

| Wave | Lanes |
|---|---|
| 1a | L1 schedule (M1) · L2 capacity (M2) · L3 liquidation (M3) · invariant agent for I1, I2, I4, I5 |
| 1b | L4 escrow (M4) · L5 auction (M5) · invariant agent for I3, I7, I8, I9 |
| 1c | L6 contracts (M8 Solidity) · L7 impact model and data (M10 inputs) |

[AMENDED D-107, D-108] **Stage 6: coverage.** A Stage 0 freeze of the interfaces in 4.8.1 (user sign-off), then parallel lanes, each in its own worktree branch, merged only after the user reviews its diff: LC1 domain (`internal/domain/coverage`, FR-COV-01..04 property tests); LC2 app (scheduler publication triggers and intervals exactly once across restarts, FR-COV-05/06/11/12; Submit and the backtest builder use restore-to-target sizing, FR-LIQ-16); LC3 contracts (`PhaseOracle` coverage storage with expiry reading 0, RefVenue two-threshold gate, FR-COV-07/08 with fuzz and invariant tests); LC4 evm and simvenue (`PublishCoverage` adapters, the D-L13-02(d) expiry convention); LC5 Morpho (restore-to-target sizing in the adapter path, coverage informational, README limitation, FR-COV-10). Exit per lane: its FR-COV tests green, `make ci` green, coverage gate >= 90% on domain and app, no `//nolint` added. After the stage merges, the benchmark is rerun per FR-BL-13..15.

After the MVP: `pgstore`, live Chainlink and Kaiko price adapters, a public testnet deployment, a Solana reference venue on a local validator, and outreach to one venue for a real integration.

## 12. Out of scope, risks and open questions

### 12.1 Out of scope for the MVP

- Deployment with real capital; the MVP runs only on Anvil and mainnet forks.
- A permissionless liquidator mode on unmodified venues.
- Health-factor computation inside production venues; the reference venue and Morpho adapter compute it only for the tests.
- Provider and venue onboarding (KYB), and transfer-agent whitelisting of providers for permissioned tokens. [AMENDED D-30: the mock token's optional allowlist mode and one eligibility test are in scope; real transfer-agent integration is not.]
- How the commitment fee pool is funded (venue subscription, borrower weekend fee or loan-to-value premium).
- Hedging by providers; the facility only assumes commitments are firm and funded, and the benchmark models hedging as a cost parameter.
- [AMENDED D-43, new] `pgstore` and any PostgreSQL persistence; OAuth or per-user identity (the MVP uses hashed API keys).

### 12.2 Risks

| Risk | Effect | Mitigation in this design |
|---|---|---|
| Providers post too little capacity | Most requests queue; the facility adds little over today | Fees make commitments worth selling; the backtest quantifies the capacity needed per asset |
| Reference price is wrong or stale on weekends | Fills at bad prices | Staleness limit (FR-LIQ-05), venue-set maximum discount (floors, I9) [AMENDED D-25, D-27, D-28: fill-time health check, on-chain floor check in `settleFill`, `validUntil` on phases and queue marks] |
| Stress beyond the I3 margin | A provider's escrow could not cover its commitment | I3 sizes escrow at a stressed price; the margin is configurable per asset |
| Queued borrowers face a worse Monday open | Larger losses for borrowers in the queue | They can cure at any time; the auction gives one fair price instead of a liquidator race |
| Thin reopening auctions | Residual returns to the venue at the open | Two auctions per weekend (Sunday 20:00, Monday 09:30); providers can bid in both |
| Settlement receipt lost or settlement fails [AMENDED D-23, new] | A fill could double-settle or strand a request | Fill IDs, on-chain duplicate rejection, "already settled?" check before retry, `Settling` state, requeue at head after N failures |
| Facility operator disappears [AMENDED D-25, new] | Venue frozen in `Closed`, or borrowers locked in the queue | `validUntil` on phases (expiry reads `Open`) and on queue marks |
| Underwater position at fill time [AMENDED D-27, D-28, new] | Bad debt | Fill allowed to cap loss; shortfall recorded; socialised to suppliers (Morpho style) |
| Benchmark overstates the facility [AMENDED D-33, D-36, new] | Misleading comparison | Impact curves understate impact (conservative for baselines); 0.5x/1x/2x sweep; LTV sensitivity; the report states that today's book is replayed on historical weekends |

### 12.3 Open questions

- [x] Should a venue reserve capacity before a position becomes liquidatable (for example when health falls below 1.05)? This would mirror Multiliquid's pre-placed orders, but it ties up capacity. [AMENDED D-21: resolved, no pre-reservation.]
- [x] Commitment fee model: flat per window, or proportional to window length and asset volatility? [AMENDED D-21: resolved, flat fee per window.]
- [x] Should auction bids be limited to registered providers, or open to any escrow-backed liquidator? [AMENDED D-19: resolved, any registered escrow-backed bidder; liquidators register as `ProviderAccount`s with no commitments.]
- [ ] Which tokenized-stock tokens on Ethereum or Base have enough history and DEX depth for the real-weekend benchmark? [AMENDED D-32, D-33, D-36: partly addressed by the data collector (`scripts/fetch_benchmark.py`: Alpaca, Hyperliquid, Kraken, Jupiter); the 24/7 series is the perp-reconstructed reference. Remains open until the benchmark selects its weekends.]
- [x] For permissioned tokenized stocks, does a provider need transfer-agent whitelisting before receiving collateral? [AMENDED D-30: modelled by the mock token's optional allowlist mode and one test; real whitelisting stays out of scope.]
- [ ] [AMENDED D-107, owner question] When coverage drops below the minimum, positions already above `lltvBase` stay liquidatable only above `lltvBoost` (FR-COV-09). Should a future version force those positions to de-risk before the window starts?

## Amendment index

Maps each decision to the sections, requirement IDs and ports it touches. New IDs added by the amendments: FR-LIQ-12, FR-LIQ-13, FR-LIQ-14, FR-LIQ-15, FR-ESC-05, FR-ESC-06, FR-API-04, FR-VEN-08, FR-BL-08, FR-BL-09, FR-LIQ-16, FR-BL-10, FR-BL-11, FR-BL-12, FR-COV-01..FR-COV-12, FR-BL-13, FR-BL-14, FR-BL-15.

| Decision | Summary | Sections and IDs |
|---|---|---|
| D-01 | Module path, binaries, git init | 6.2, 11 (M0) |
| D-02 | Go 1.24 via gvm | NFR-12, 11 (M0) |
| D-03 | GitHub Actions + Makefile gates; forbidigo bans float64 | 1.4, NFR-03, NFR-13, 9.2, 11 (M0) |
| D-04 | One strict YAML config, all tunables in M0 | NFR-11, 11 (M0) |
| D-05 | NYSE calendar YAML 2025-2027 | FR-MKT-02, 7.3 |
| D-06 | Injected `*time.Location`; tzdata | 1.4, FR-MKT-06, 6.4 |
| D-07 | `Reopening` is a real phase | 1.3, 2.2, 3.3, FR-MKT-01, FR-MKT-04, FR-LIQ-02, FR-AUC-01, FR-AUC-02, 5.2, 5.3, FR-VEN-02, FR-MOR-02, I6 |
| D-08 | Overnight is Closed; weeknight 20:00 raises nothing | 1.3, 2.2, FR-MKT-01, FR-MKT-04, 5.2 |
| D-09 | Halt implies Closed; resumption rules | FR-MKT-03, FR-MKT-04, 5.2 |
| D-10 | `MarketCalendar.Session` | FR-MKT-01, FR-MKT-02, 5.2, 7.2 |
| D-11 | Pure `Transitions`; scheduler cursor | FR-MKT-05, 7.1, 11 (M6) |
| D-12 | big.Int value objects; decimals and adapter conversion | 1.4, 3.3, NFR-03, 7.2 |
| D-13 | Explicit RoundDown/RoundUp; DiscountedPrice rounds down | 1.4, 3.3, FR-COM-06, FR-COM-10, FR-AUC-03, NFR-03 |
| D-14 | 10-state lifecycle; Cancelled reasons; venue Cancel | 1.3, 3.2, 3.4, FR-LIQ-12, FR-AUC-03, FR-API-01, 5.1 (caption "10 states"), 5.2, 7.1, 9.3, FR-MOR-04 |
| D-15 | One CapacityBook per asset; pruning | 3.2, FR-COM-08, NFR-09, 5.2, 7.2 (`CapacityBookRepo`) |
| D-16 | `PostCommitment` reads `PriceFeed.Latest`, staleness, stress price | I3, FR-COM-03, 7.1 (`ErrStalePrice`), 11 (M2) |
| D-17 | Fee at Posted to Active, that tick's price; escrow excludes fees | FR-COM-10, 5.2 |
| D-18 | `ports` may import domain aggregates | 6 intro, 6.1, 6.3, 7.2 |
| D-19 | Liquidators register as ProviderAccounts | 1.3, 3.2, FR-COM-01, FR-AUC-04, 12.3 |
| D-20 | `replayopens`, `replayfeed` in M6 | FR-BT-01, 6.2, 7.3, 11 (M6, M7) |
| D-21 | No pre-reservation; flat fee per window | FR-COM-02, 12.3 |
| D-22 | Settlement owns money/token incl. Lock/Unlock; VenueNotifier and SettleFill removed; VenueGateway.Notify | 3.1, 3.4, FR-LIQ-10, FR-ESC-02, FR-ESC-03, 6.2, 7.2, 7.3, 9.5, 10.5 |
| D-23 | Settling; fill IDs; idempotency; failure handling | 1.3, 3.2, 3.4, FR-LIQ-05, FR-LIQ-08, FR-LIQ-13, FR-COM-07, FR-AUC-06, FR-ESC-05, FR-VEN-04, 5.1, 5.2, 9.3, 12.2 |
| D-24 | Escrow on-chain truth; Lock then Post, compensation | 1.3, 3.1, 3.2, FR-COM-03, FR-ESC-02, FR-ESC-04, FR-ESC-06, FR-VEN-06, 7.2 |
| D-25 | PhaseOracle `validUntil`; queue-mark lapse | 1.3, FR-LIQ-10, FR-VEN-02, FR-VEN-03, FR-VEN-07, 10.5, 12.2 |
| D-26 | evm watcher driving adapter, N confirmations | FR-LIQ-15, FR-MOR-04, 6 diagram, 6.2, 7.1, 7.3, 11 (M8) |
| D-27 | Fill-time health check; discount caps | 1.3, FR-LIQ-01, FR-LIQ-05, FR-LIQ-14, FR-MOR-03, 11 (M3, M6), 12.2 |
| D-28 | settleFill floor check; debt-capped fills; bad debt | I9, FR-LIQ-14, FR-VEN-04, 12.2 |
| D-29 | Offline fork tests from committed state dump | 9.2, FR-MOR-06, 6.2, 11 (M9) |
| D-30 | MockStockToken with allowlist mode | FR-VEN-08, FR-MOR-01, 6.2, 12.1, 12.3 |
| D-31 | Morpho fork on Base | 1.2, 10.1, FR-MOR-01, 11 (M9) |
| D-32 | Hyperliquid perps as "perp-reconstructed reference" | 1.3, FR-BT-02, 10.6, FR-BL-09, 12.3 |
| D-33 | Empirical impact curves understate; 0.5x/1x/2x sweep | FR-BT-03, FR-BL-05, FR-BL-06, 10.5, 12.2 |
| D-34 | Baseline B at open into underlying depth; Baseline E | 1.2, FR-BT-03, FR-BL-02, FR-BL-07, FR-BL-08, 10.1, 10.4 |
| D-35 | Stress weekend criterion (5%, 3% top-up, labelled) | 1.3, FR-BL-06, FR-BL-09, 10.6 |
| D-36 | Positions from Kamino/xStocks and Aave V4 Base Equities Hub | FR-BT-02, FR-BL-06, 10.6, 12.2 |
| D-37 | `docs/srs.md` is the only spec agents read | header, 6.2 |
| D-38 | Glossary additions; fix 10.2 wording; Morpho opt-in note | 1.2, 1.3, 10.2 |
| D-39 | Parallel lanes after Stage 0 | 11 |
| D-40 | Agents commit on worktree branches; user reviews merges | 9.1, 11 |
| D-41 | One Workflow run per stage/wave | 9.1 |
| D-42 | Spec ambiguity halts the lane and appends to decisions.md | 9.1, 11 (M0) |
| D-43 | Hashed API keys; Prometheus + OTel stdout in M6; no pgstore | FR-API-04, NFR-07, NFR-10, 7.3, 9.2, 11 (M6), 12.1 |
| D-49 | Partial fills split by child; per-leg settlement | FR-LIQ-06, FR-LIQ-13, FR-AUC-07, 3.4 |
| D-50 | `Settlement.Deposit` and `Withdraw` | FR-ESC-01 |
| D-51 | `HaltFeed.HaltsBetween` | FR-MKT-05, 7.2 |
| D-52 | `SchedulerStateRepo`; `AssetUniverse` | FR-MKT-05, 7.1, 7.2 |
| D-53 | Shortfall on fill events, receipts and views | FR-LIQ-14, FR-BT-03 |
| D-54 | `CommitmentExhausted`; `ReservationReleased` moves no funds | FR-COM-08, 3.4 |
| D-55 | Lock references; idempotent lock and unlock | FR-ESC-02 |
| D-56 | Bid outcomes; `AuctionOrderWithdrawn` | FR-AUC-03, FR-AUC-04, 3.4 |
| D-57 | One raw USDC unit floor tolerance | I9, FR-VEN-04 |
| D-58 | `FindByPosition`, `Reconcile`, `Position` | FR-LIQ-15, FR-ESC-04, 7.2, 10.5 |
| D-59 | `FillRefused`; debt-capped fills; new release and queue reasons | FR-LIQ-14, FR-COM-07, 3.4 |
| D-60 | Commitment expiry waits for held slices | FR-COM-08, 3.4 |
| D-61 | Tick-driven settlement retry; `SettlementDriver` | FR-LIQ-13, 7.1 |
| D-62 | `ZeroMoney`, `ZeroQuantity` | NFR-02, NFR-03 |
| D-63 | `FillLeg.ReservationID`; atomic pin | FR-COM-07, I1 |
| D-64 | Settlement provider registration; evm address tables | FR-ESC-01, FR-VEN-04, NFR-11 |
| D-65 | Queue mark with sibling requests | FR-VEN-03, FR-VEN-05 |
| D-67 | Return to venue rule; Tick order | FR-LIQ-11, FR-AUC-07, FR-LIQ-02, 7.1 |
| D-68 | No cure or cancel of `InAuction` after clear | FR-LIQ-08, FR-LIQ-12, FR-AUC-04 |
| D-69 | Health check price at decision; instruction price informational | FR-LIQ-14, I9 |
| D-66 | Venue on cure and cancel; single PhaseOracle; port ordering; indicative on read; config keys | NFR-07, FR-VEN-02, FR-AUC-02, NFR-11 |
| D-94 | Benchmark fixes: one rounding and trigger (LTV > LLTV), A continuous, A borrower loss = penalty, D Unresolved, hedging sweep 0/50/150 bp | FR-BL-01, FR-BL-04, FR-BL-06, FR-BL-07 |
| D-95 | Restore-to-target fill sizing (`target_buffer_bp` 500), full sale only when underwater | FR-LIQ-14, FR-LIQ-16, FR-BL-04 |
| D-96 | Baseline A-partial | FR-BL-07, FR-BL-10 |
| D-97 | USD fill volume, borrower loss per dollar repaid, unresolved exposure USD x hours, per-position breakdown | FR-BT-03, FR-BL-09, FR-BL-11 |
| D-98 | LLTV sweep 60/70/75/80/85% | FR-BL-09, FR-BL-12 |
| D-99 | Downside-only stress, weeknight closures, COIN/MSTR data; stylized positions label | FR-BL-09, 10.6 (data follow-ups, no text change) |
| D-106 | Restore-to-target sizing formula, denominator assertion, scope (RefVenue, Morpho, backtest builder) | FR-LIQ-16, FR-MOR-03 |
| D-107 | Coverage rule, publication, expiry reads 0, two-threshold RefVenue gate, Morpho informational | 1.3, 3.4, 4.8 (FR-COV-01..12, 4.8.1), 6.2, 7.1, 9.3, 10.5, FR-VEN-01, FR-VEN-02, FR-MOR-04, NFR-11, 11, 12.3 |
| D-108 | Benchmark rerun: D+coverage, full grid, report order and headline | FR-BL-07, FR-BL-13, FR-BL-14, FR-BL-15, 11 |
| D-109 | Headline gate confirmed (50 bp); fee consistency; fill economics, fee-dependent and fragile marks | FR-BL-15 |
| D-130 | Gate must open for a headline cell; capacity 75/100/150%; per-asset calibrated stress; required-capacity table; analytic vs simulated series; 1 - d line; stress-sale formula | FR-BL-14, FR-BL-15 |
