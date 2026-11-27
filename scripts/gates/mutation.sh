#!/usr/bin/env bash
# Mutation gate (NFR-13, D-03): gremlins on internal/domain with a 80% efficacy
# threshold. Reports "no code yet" while the domain holds only doc.go files.
# Run separately from `make ci` as `make mutation-ci`.
# Usage: mutation.sh [package-path]   (default ./internal/domain)
# Parallelism is pinned low and the per-mutant timeout generous: gremlins' defaults
# (workers = all CPUs) time out most mutants on a busy many-core box, making
# efficacy untrustworthy. Override via WORKERS, TEST_CPU, TIMEOUT_COEFF.
set -euo pipefail

ROOT="${ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
EFFICACY="${EFFICACY:-80}"
WORKERS="${WORKERS:-2}"
TEST_CPU="${TEST_CPU:-2}"
TIMEOUT_COEFF="${TIMEOUT_COEFF:-20}"
TARGET="${1:-./internal/domain}"
cd "$ROOT"

code="$(find internal/domain -type f -name '*.go' ! -name '*_test.go' ! -name 'doc.go' 2>/dev/null | head -n1 || true)"
if [ -z "$code" ]; then
  echo "mutation: no code yet in internal/domain (only doc.go); nothing to mutate"
  exit 0
fi
[ -x "$ROOT/.tools/bin/gremlins" ] && PATH="$ROOT/.tools/bin:$PATH"
command -v gremlins >/dev/null || { echo "mutation: gremlins not installed; run 'make tools'" >&2; exit 2; }
exec gremlins unleash --threshold-efficacy "$EFFICACY" \
  --workers "$WORKERS" --test-cpu "$TEST_CPU" --timeout-coefficient "$TIMEOUT_COEFF" "$TARGET"
