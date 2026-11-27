#!/usr/bin/env bash
# Generates the Go bindings of the facility contracts (internal/adapters/evm/bindings) with abigen from the forge build
# artifacts. Needs forge (builds with the local solc through FOUNDRY_SOLC, never a downloaded compiler), jq and abigen
# v1.15.11 (make tools). The output is deterministic and committed; the generated files carry "Code generated ... DO NOT EDIT".
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out="$root/internal/adapters/evm/bindings"
contracts=(FacilityEscrow RefVenue PhaseOracle MockUSDC MorphoClosedMarketAdapter)

for tool in forge jq abigen; do
  command -v "$tool" >/dev/null 2>&1 || { echo "gen-bindings: $tool not found on PATH (make bindings sets it up)" >&2; exit 1; }
done
if [ -z "${FOUNDRY_SOLC:-}" ] && [ -x "$HOME/.local/bin/solc" ]; then
  export FOUNDRY_SOLC="$HOME/.local/bin/solc"
fi

(cd "$root/contracts" && forge build >/dev/null)

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$out"
for name in "${contracts[@]}"; do
  artifact="$root/contracts/out/$name.sol/$name.json"
  [ -f "$artifact" ] || { echo "gen-bindings: missing artifact $artifact" >&2; exit 1; }
  jq '.abi' "$artifact" >"$tmp/$name.abi"
  lower="$(printf '%s' "$name" | tr '[:upper:]' '[:lower:]')"
  abigen --abi "$tmp/$name.abi" --pkg bindings --type "$name" --out "$out/$lower.go"
done
echo "gen-bindings: wrote ${#contracts[@]} bindings to $out"
