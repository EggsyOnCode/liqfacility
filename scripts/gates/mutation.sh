#!/usr/bin/env bash
# Mutation gate (NFR-13, D-03): gremlins on internal/domain with a 80% efficacy
# threshold. Reports "no code yet" while the domain holds only doc.go files.
# Run separately from `make ci` as `make mutation-ci`.
set -euo pipefail

ROOT="${ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
EFFICACY="${EFFICACY:-80}"
cd "$ROOT"

code="$(find internal/domain -type f -name '*.go' ! -name '*_test.go' ! -name 'doc.go' 2>/dev/null | head -n1 || true)"
if [ -z "$code" ]; then
  echo "mutation: no code yet in internal/domain (only doc.go); nothing to mutate"
  exit 0
fi
command -v gremlins >/dev/null || { echo "mutation: gremlins not installed; run 'make tools'" >&2; exit 2; }
exec gremlins unleash --threshold-efficacy "$EFFICACY" ./internal/domain
