#!/usr/bin/env bash
# FR-MOR-01, D-29, PROVISIONAL D-L14-01: builds the committed Base fork state.
#
# The ONLY script that touches the network: it starts `anvil --fork-url https://mainnet.base.org` at a pinned block, creates a Morpho
# Blue market on the real Base deployment (MockStockToken collateral, real Base USDC, an enabled LLTV and IRM, ReplayPriceOracle),
# then writes testdata/fork/base-<block>.json (anvil --dump-state) and testdata/fork/manifest.json. Both are committed; CI loads the dump
# with `anvil --load-state` and makes no network call (FR-MOR-06).
#
# Usage: scripts/fork/setup.sh            (rebuilds the committed files; needs network)
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export PATH="$HOME/.foundry/bin:$HOME/.local/bin:$PATH"
if [ -z "${FOUNDRY_SOLC:-}" ] && [ -x "$HOME/.local/bin/solc" ]; then export FOUNDRY_SOLC="$HOME/.local/bin/solc"; fi

RPC_URL="https://mainnet.base.org"
# Pinned: Base block 41751727, 2026-02-05T12:00:01Z. Its time is before the start of golden scenario 02 (2026-02-06T15:00Z), because
# block time follows the scenario clock forward only.
FORK_BLOCK=41751727
PORT="${LIQ_SETUP_PORT:-8546}"
LOCAL="http://127.0.0.1:$PORT"

MORPHO=0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb
USDC=0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913
IRM=0x0000000000000000000000000000000000000000   # Morpho allows the zero IRM: a zero borrow rate, deterministic tests
LLTV=800000000000000000                           # 0.80, as golden scenario 02 (lltv_bp 8000); enabled on the fork by impersonating Morpho's owner
# Anvil's first dev account (public, throwaway): deploys the mocks and owns them.
DEPLOYER_KEY=0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80
DEPLOYER=0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266

out_dir="$root/testdata/fork"
dump="$out_dir/base-$FORK_BLOCK.json"
mkdir -p "$out_dir"
tmp="$(mktemp -d)"
anvil_pid=""
cleanup() { if [ -n "$anvil_pid" ] && kill -0 "$anvil_pid" 2>/dev/null; then kill -KILL "$anvil_pid" 2>/dev/null || true; fi; rm -rf "$tmp"; }
trap cleanup EXIT

rpc() { cast rpc --rpc-url "$LOCAL" "$@" >/dev/null; }

(cd "$root/contracts" && forge build >/dev/null)
artifact() { jq -r '.bytecode.object' "$root/contracts/out/$1.sol/$1.json"; }

rm -f "$dump"
anvil --fork-url "$RPC_URL" --fork-block-number "$FORK_BLOCK" --port "$PORT" --dump-state "$dump" --silent \
  --disable-code-size-limit >"$tmp/anvil.log" 2>&1 &
anvil_pid=$!
for _ in $(seq 1 100); do
  cast block-number --rpc-url "$LOCAL" >/dev/null 2>&1 && break
  sleep 0.3
done
cast block-number --rpc-url "$LOCAL" >/dev/null 2>&1 || { cat "$tmp/anvil.log" >&2; echo "setup: anvil did not start" >&2; exit 1; }

# Chain time stays at the fork block's time while this script sends its transactions.
fork_ts="$(cast block "$FORK_BLOCK" --rpc-url "$RPC_URL" -f timestamp)"
rpc evm_setTime "$fork_ts"

# The real deployments are there.
[ "$(cast code "$MORPHO" --rpc-url "$LOCAL" | wc -c)" -gt 2000 ] || { echo "setup: no Morpho Blue code at $MORPHO" >&2; exit 1; }
[ "$(cast code "$USDC" --rpc-url "$LOCAL" | wc -c)" -gt 200 ] || { echo "setup: no USDC code at $USDC" >&2; exit 1; }
[ "$(cast call "$USDC" 'decimals()(uint8)' --rpc-url "$LOCAL")" = "6" ] || { echo "setup: $USDC is not a 6-decimal token" >&2; exit 1; }

send() { cast send --rpc-url "$LOCAL" --private-key "$DEPLOYER_KEY" "$@" >/dev/null; }
deploy() { # deploy <artifact> <abi-encoded constructor args or empty>; prints the address
  cast send --rpc-url "$LOCAL" --private-key "$DEPLOYER_KEY" --create "$(artifact "$1")$2" --json | jq -r '.contractAddress'
}
strip0x() { printf '%s' "${1#0x}"; }

# Enable the LLTV and the IRM as Morpho's owner (a fork-only cheat).
owner="$(cast call "$MORPHO" 'owner()(address)' --rpc-url "$LOCAL")"
rpc anvil_setBalance "$owner" 0x56BC75E2D63100000
rpc anvil_impersonateAccount "$owner"
if [ "$(cast call "$MORPHO" 'isLltvEnabled(uint256)(bool)' "$LLTV" --rpc-url "$LOCAL")" != "true" ]; then
  cast send --rpc-url "$LOCAL" --unlocked --from "$owner" "$MORPHO" 'enableLltv(uint256)' "$LLTV" >/dev/null
fi
if [ "$(cast call "$MORPHO" 'isIrmEnabled(address)(bool)' "$IRM" --rpc-url "$LOCAL")" != "true" ]; then
  cast send --rpc-url "$LOCAL" --unlocked --from "$owner" "$MORPHO" 'enableIrm(address)' "$IRM" >/dev/null
fi
rpc anvil_stopImpersonatingAccount "$owner"

# Collateral and oracle.
stock="$(deploy MockStockToken "$(strip0x "$(cast abi-encode 'c(string,string)' 'Mock Tokenized Stock' 'mSTOCKx')")")"
oracle="$(deploy ReplayPriceOracle "$(strip0x "$(cast abi-encode 'c(address)' "$DEPLOYER")")")"

# The market.
params="($USDC,$stock,$oracle,$IRM,$LLTV)"
send "$MORPHO" 'createMarket((address,address,address,address,uint256))' "$params"
market_id="$(cast keccak "$(cast abi-encode 'f((address,address,address,address,uint256))' "$params")")"
read -r got_loan got_coll _ <<<"$(cast call "$MORPHO" 'idToMarketParams(bytes32)(address,address,address,address,uint256)' "$market_id" --rpc-url "$LOCAL" | tr '\n' ' ')"
[ "$(printf '%s' "$got_loan" | tr '[:upper:]' '[:lower:]')" = "$(printf '%s' "$USDC" | tr '[:upper:]' '[:lower:]')" ] || { echo "setup: market was not created" >&2; exit 1; }

# Persist the real USDC's own storage (decimals, name, owner, pauser, blacklister, the proxy slots) into the dump: anvil dumps
# only the slots a transaction wrote, and a read-only slot would otherwise be zero once the state is loaded without the network.
zero="$(cast to-uint256 0)"
for slot in $(seq 0 23) \
  0x10d6a54a4754c8869d6886b5f5d7fbfa5b4522237ea5c60d11bc4e7a1ff9390b \
  0x7050c9e0f4ca769c69bd3a8ef740bc37934f8e2c036e5a723fd8ee048ed3f8c3; do
  v="$(cast storage "$USDC" "$slot" --block "$FORK_BLOCK" --rpc-url "$RPC_URL")"
  if [ "$v" != "$zero" ]; then rpc anvil_setStorageAt "$USDC" "$(cast to-uint256 "$slot")" "$v"; fi
done

# Warm the dump: touch the code and storage of the real contracts the tests use later, so the committed state is
# self-contained (fund an account on the fork with a storage write, never a network transfer; approve and read it back).
probe=0x00000000000000000000000000000000000000f1
for slot in $(seq 0 23); do
  key="$(cast index address "$probe" "$slot")"
  rpc anvil_setStorageAt "$USDC" "$key" "$(cast to-uint256 1000000000)"
  [ "$(cast call "$USDC" 'balanceOf(address)(uint256)' "$probe" --rpc-url "$LOCAL" | awk '{print $1}')" = "1000000000" ] && break
  rpc anvil_setStorageAt "$USDC" "$key" "$(cast to-uint256 0)"
done
rpc anvil_setBalance "$probe" 0xDE0B6B3A7640000
rpc anvil_impersonateAccount "$probe"
cast send --rpc-url "$LOCAL" --unlocked --from "$probe" "$USDC" 'approve(address,uint256)' "$MORPHO" 1000000 >/dev/null
cast send --rpc-url "$LOCAL" --unlocked --from "$probe" "$USDC" 'transfer(address,uint256)' "$DEPLOYER" 1 >/dev/null
rpc anvil_stopImpersonatingAccount "$probe"
cast call "$MORPHO" 'market(bytes32)(uint128,uint128,uint128,uint128,uint128,uint128)' "$market_id" --rpc-url "$LOCAL" >/dev/null

head_block="$(cast block-number --rpc-url "$LOCAL")"
head_ts="$(cast block latest --rpc-url "$LOCAL" -f timestamp)"

# Stop anvil with SIGINT so it writes the --dump-state file.
kill -INT "$anvil_pid"
for _ in $(seq 1 100); do kill -0 "$anvil_pid" 2>/dev/null || break; sleep 0.3; done
anvil_pid=""
[ -s "$dump" ] || { echo "setup: anvil wrote no state dump" >&2; exit 1; }

lc() { printf '%s' "$1" | tr '[:upper:]' '[:lower:]'; }
cat >"$out_dir/manifest.json" <<JSON
{
  "block": $FORK_BLOCK,
  "dump": "base-$FORK_BLOCK.json",
  "headBlock": $head_block,
  "headTimestamp": $head_ts,
  "morpho": "$MORPHO",
  "usdc": "$USDC",
  "stock": "$(cast to-check-sum-address "$stock")",
  "oracle": "$(cast to-check-sum-address "$oracle")",
  "oracleOwner": "$DEPLOYER",
  "irm": "$IRM",
  "lltv": "$LLTV",
  "marketId": "$(lc "$market_id")"
}
JSON
echo "setup: wrote $dump ($(wc -c <"$dump") bytes) and $out_dir/manifest.json (fork block $FORK_BLOCK, head $head_block at $head_ts)"
