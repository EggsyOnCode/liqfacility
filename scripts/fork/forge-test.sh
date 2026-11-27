#!/usr/bin/env bash
# FR-MOR-06, PROVISIONAL D-L14-01 (d): runs the forge suite. The fork tests (contracts/test/fork) reach the committed Base state
# through a local `anvil --load-state` (LIQ_FORK_RPC); nothing here touches the network. A missing anvil or dump fails the run, it
# never skips the fork tests. Extra arguments go to both forge invocations.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export PATH="$HOME/.foundry/bin:$HOME/.local/bin:$PATH"
if [ -z "${FOUNDRY_SOLC:-}" ] && [ -x "$HOME/.local/bin/solc" ]; then export FOUNDRY_SOLC="$HOME/.local/bin/solc"; fi

command -v anvil >/dev/null 2>&1 || { echo "forge-test: anvil not found; the fork tests need Foundry's anvil (a failure, not a skip)" >&2; exit 1; }
manifest="$root/testdata/fork/manifest.json"
[ -s "$manifest" ] || { echo "forge-test: $manifest missing (scripts/fork/setup.sh writes it)" >&2; exit 1; }
dump="$root/testdata/fork/$(jq -r '.dump' "$manifest")"
[ -s "$dump" ] || { echo "forge-test: state dump $dump missing" >&2; exit 1; }

port="${LIQ_FORK_PORT:-$(python3 -I -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')}"
log="$(mktemp)"
anvil --port "$port" --load-state "$dump" --silent >"$log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; rm -f "$log"' EXIT
for _ in $(seq 1 100); do
  cast block-number --rpc-url "http://127.0.0.1:$port" >/dev/null 2>&1 && break
  kill -0 "$pid" 2>/dev/null || { cat "$log" >&2; echo "forge-test: anvil exited" >&2; exit 1; }
  sleep 0.2
done
cast block-number --rpc-url "http://127.0.0.1:$port" >/dev/null 2>&1 || { cat "$log" >&2; echo "forge-test: anvil did not become ready" >&2; exit 1; }

cd "$root/contracts"
forge test --no-match-path 'test/fork/*' "$@"
LIQ_FORK_RPC="http://127.0.0.1:$port" forge test --match-path 'test/fork/*' "$@"
