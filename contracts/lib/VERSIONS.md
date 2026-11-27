# Pinned Solidity libraries

| Library | Source | Tag | Commit |
|---|---|---|---|
| forge-std | foundry-rs/forge-std | (vendored by L1, unchanged) | see git history of contracts/lib/forge-std |
| morpho-blue | morpho-org/morpho-blue | v1.0.0 | 55d2d99304fb3fb930c688462ae2ccabb1d533ad |

morpho-blue was installed with `forge install --no-git morpho-org/morpho-blue@v1.0.0` (L14-morpho, D-31). Only
`src/` (interfaces and libraries the adapter imports; every file is `pragma ^0.8.0` or `>=0.5.0`, so the pinned solc
0.8.19 compiles them) and the licence files are kept: nested `lib/`, tests, audits and the Certora specs were removed to
keep the repository small. `contracts/foundry.toml` remaps `morpho-blue/` to `lib/morpho-blue/src/`.

morpho-org/pre-liquidation is not used (PROVISIONAL D-L14-03): the adapter is its own contract and needs only Morpho Blue's interface.
