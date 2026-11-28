# Licenses

## This project

Copyright (c) 2026 EggsyOnCode.

The original code in this repository is released under the MIT License (text below). This covers the Go code under `cmd/`, `internal/` and `scripts/`, the contracts and tests under `contracts/src` and `contracts/test`, and the documentation. The MIT License matches the `SPDX-License-Identifier: MIT` headers already in `contracts/src`.

```
MIT License

Copyright (c) 2026 EggsyOnCode

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Vendored third-party code

Each vendored library keeps its own licence files.

| Path | Project | Licence |
|---|---|---|
| `contracts/lib/forge-std` | foundry-rs/forge-std | MIT or Apache-2.0, at your option (`LICENSE-MIT`, `LICENSE-APACHE`) |
| `contracts/lib/morpho-blue` | morpho-org/morpho-blue v1.0.0 | See the three rows below |
| `contracts/lib/morpho-blue`: interfaces and libraries | | GPL-2.0-or-later (per-file SPDX headers). These are the only Morpho files the contracts import: `IOracle`, `MathLib`, `SharesMathLib`. |
| `contracts/lib/morpho-blue/src/Morpho.sol` | | BUSL-1.1 (`LICENSE`). Its stated change date, 2026-01-01, has passed, so the GPL-2.0-or-later change licence applies. The contracts do not import this file. |
| `contracts/lib/morpho-blue`: other `src` files | | MIT (per-file SPDX headers) |

`MorphoClosedMarketAdapter` imports GPL-2.0-or-later Morpho libraries. If you distribute a compiled or combined form of that adapter, the GPL's terms apply to it.

## Go module dependencies

These modules are downloaded at build time and are not vendored. Direct dependencies:

| Module | Licence |
|---|---|
| `github.com/ethereum/go-ethereum` (library packages) | LGPL-3.0 |
| `github.com/prometheus/client_golang` | Apache-2.0 |
| `go.opentelemetry.io/otel` (+ sdk, stdout exporter) | Apache-2.0 |
| `golang.org/x/tools` | BSD-3-Clause |
| `gopkg.in/yaml.v3` | MIT and Apache-2.0 |
| `pgregory.net/rapid` (tests only) | MPL-2.0 |

Go links statically, so binaries built from this repository include go-ethereum (LGPL-3.0). Distributing those binaries carries the LGPL's relinking and notice obligations. Distributing the source alone does not. `go.sum` pins every indirect dependency, and each one keeps its own licence.

## Data in `testdata/`

The market data was collected with `scripts/fetch_benchmark.py` from the sources listed in `testdata/MANIFEST.md`. That data is not covered by the MIT License above; it remains subject to each provider's terms.

| Data | Source | Note |
|---|---|---|
| US equity bars, snapshots, calendar (`weekends/`, `weeknights/`, `coin_mstr/`) | Alpaca Market Data API | Alpaca's terms restrict redistributing market data. Check them before making this repository public. |
| Perpetual futures prices (perp-reconstructed reference) | Hyperliquid public info API | Public API terms |
| Order-book depth (`pools/impact_curves.csv`) | Kraken public API | Public API terms |
| DEX quotes (`pools/impact_curves.csv`) | Jupiter lite API | Public API terms |
| `fork/base-41751727.json` | Base mainnet state at block 41751727 (via anvil) | Public chain state. Includes deployed Morpho Blue bytecode, licensed as above. |
| `positions.yaml`, `scenarios/`, `calendars/` | This project | MIT. The position totals are stylized placeholders, not measured data. |
