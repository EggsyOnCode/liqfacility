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
