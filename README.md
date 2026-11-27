# liqfacility

Committed Liquidation Capacity Facility for tokenized stocks. Capital providers
sell firm, fully escrowed commitments to buy a tokenized stock at a discount
during a capacity window. While the reference market is closed, lending venues
route liquidations to that committed capacity; whatever exceeds it queues for the
reopening auction. The repository holds a Go hexagonal service (`liqfacility`,
`liqctl`), Foundry contracts, an offline Base-fork test suite and a backtest that
compares the facility against baselines on real weekends.

The specification is `docs/srs.md` (with amendments tagged `[AMENDED D-xx]`);
decisions are in `docs/decisions.md` and the staged plan is in `docs/plan.md`.
Agent rules are in `CLAUDE.md`.

## Layout

- `cmd/liqfacility`, `cmd/liqctl`: composition roots.
- `internal/domain/...`: the domain core, standard library only.
- `internal/app/...`: use cases. `internal/ports`: driven-port interfaces.
- `internal/adapters/...`: HTTP, CLI, clocks, stores, ledger, evm and the rest.
- `internal/backtest/...`: runner, baselines, impact model, report.
- `internal/config`: the one strict YAML config; example in `configs/liqfacility.example.yaml`.
- `internal/archtest`: enforces the dependency rules of SRS section 6.3.
- `contracts/`: Foundry project. `scripts/gates/`: the CI gate scripts.

## Contracts and the trust model

`contracts/src` holds the reference venue (`RefVenue`), `FacilityEscrow`, `PhaseOracle`, a
replay price oracle and mocks (stock token with an optional transfer allowlist, USDC).

**Single operator trust assumption (MVP).** `FacilityEscrow` and `PhaseOracle` are instructed by
a single operator key. The operator can lock and unlock providers' funds, register venues and
settle fills; it can publish a phase that blocks open-market liquidation and mark positions
queued. Trustless limits stay on-chain: providers withdraw their free balance at any time,
locked funds leave only through `settleFill` to a registered venue at or above the oracle
floor, a fill ID settles at most once, and phases and queue marks expire at their `validUntil`.
A compromised operator cannot withdraw providers' funds to itself. A multisig or governance
operator replaces the single key before production.

## Morpho

`MorphoClosedMarketAdapter` fills liquidations on one Morpho Blue market from committed capacity
while the reference market is closed. A borrower opts in with Morpho's own `setAuthorization`
(the mechanism Morpho's pre-liquidation contracts use) and revokes it there at any time. The
adapter acts only for authorized borrowers, only while `PhaseOracle` says `Closed` or `Reopening`,
only at or above a configured trigger LTV below the LLTV, with a discount of at most 1 minus the
LLTV (D-27), and a fill must leave the position no less healthy (FR-MOR-03). Fill IDs settle once
(D-23) and the USDC repaid never exceeds the remaining debt (D-28).

What the adapter cannot do (FR-MOR-04, covered by `contracts/test/fork/MorphoAdapter.t.sol`):

- Above the LLTV, Morpho's standard liquidation stays open to anyone, at any time, whatever the
  phase or the authorization. The adapter does not and cannot block it.
- The adapter cannot block withdrawals, borrows or supplier withdrawals. Morpho has no queue mark,
  so the queue is soft: `MarkQueued` and `ClearQueued` are no-ops on a Morpho venue.
- A position liquidated or repaid elsewhere is detected by the evm watcher, which follows the
  market's `Liquidate` events and cancels the live request with `LiquidatedElsewhere` after N
  confirmations (D-26). Morpho liquidates it first and the facility loses the race; a later fill
  of that position reverts with `InsufficientCollateral`.
- Morpho checks health after every collateral withdrawal. A fill that repays part of the debt of a
  position that is already above the LLTV can only release collateral through Morpho's own
  liquidation, so its discount is bounded by Morpho's liquidation incentive (6 percent at an LLTV of
  0.8), not by the cap (PROVISIONAL D-L14-03). A fill that repays the whole debt has no such bound.

Sizing and coverage (FR-COV-10, D-106). A Morpho fill is sized by the same Go restore-to-target rule
as every other fill (FR-LIQ-16): it restores the position to an LTV of at most the LLTV minus
`liquidation.target_buffer_bp`, and an underwater position follows D-93. Nothing in the adapter
contract changes for this. Morpho's LLTV is fixed per market and cannot be gated: Morpho enforces it
and no facility can move it. Coverage is published for Morpho assets but is informational only: the
adapter does not read it, so a fill settles whether coverage is unset, zero or expired. The
lltvBase/lltvBoost gate exists only on RefVenue.

The adapter has a single-operator trust assumption like the rest of the MVP: only the configured
`FacilityEscrow` calls it, and that escrow is instructed by one operator key.

Fork tests (D-29, D-31). `scripts/fork/setup.sh` is the only script that uses the network: it forks
Base at a pinned block with `anvil --fork-url https://mainnet.base.org --fork-block-number`, creates a
market on the real Morpho Blue deployment (MockStockToken collateral, real Base USDC, an LLTV of 0.80
and the zero IRM enabled by impersonating Morpho's owner, the `ReplayPriceOracle`), and dumps the state
to `testdata/fork/base-<block>.json` next to `manifest.json`. Both are committed. Go and forge tests
load the dump with `anvil --load-state` and make no network call (FR-MOR-06): `make forge-test` runs
`scripts/fork/forge-test.sh`, the Go tests start anvil themselves, and a missing anvil fails them.

## Running the checks

Prerequisites: Go 1.24.6 via gvm (`~/.gvm/gos/go1.24.6`), Foundry in `~/.foundry/bin`
and solc 0.8.19 at `~/.local/bin/solc`. The Makefile pins `PATH` itself.

```
make tools   # once: installs the pinned Go tools into .tools/bin (see tools.md)
make ci      # everything below except mutation
```

`make ci` runs: `fmt-check`, `vet`, `lint` (golangci-lint), `staticcheck`,
`test` (`go test -race ./...`), `cover` (at least 90% on `internal/domain` and
`internal/app`), `arch`, `trace`, `nofloat`, `gates-selftest`, `forge-fmt`, `forge-test`.

- `make trace` enforces the requirement IDs listed for the current stage
  (`STAGE=stage0` by default, `scripts/gates/stage_ids/<stage>.txt`); `make trace-full`
  enforces every FR, NFR and invariant ID in `docs/srs.md`. Requirement IDs covered
  without a named test go in `scripts/gates/traceability_allow.txt` with a reason.
- `make mutation-ci` runs gremlins on `internal/domain` (80% efficacy); it is separate
  from `make ci` and reports "no code yet" while the domain is empty.
- `scripts/gates/test_integrity.sh <red> <green>` fails if any test file changed between
  the test author's red commit and the implementer's green commit.

No remote is configured; nothing in this repository pushes anywhere.

## Contract coverage

Run `make forge-cover` (`cd contracts && forge coverage --ir-minimum --report summary`).
`--ir-minimum` is required: plain `forge coverage` fails with "stack too deep" in RefVenue.
Line coverage on src (excluding mocks): FacilityEscrow 100%, PhaseOracle 100%,
RefVenue 99.4%, SafeTransfer 90%.

## Trust assumptions

_Placeholder. To be completed before any external release: reference price source and
its staleness bound, PhaseOracle publisher, venue and provider authentication, escrow
custody, what the Morpho adapter can and cannot block (FR-MOR-04), and the honest-framing
caveats of the backtest (D-32..D-36)._
