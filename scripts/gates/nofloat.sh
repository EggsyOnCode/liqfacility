#!/usr/bin/env bash
# No-float gate (NFR-03): float32 and float64 tokens are forbidden in the
# non-test Go code of internal/domain and internal/app. Line comments are ignored.
set -euo pipefail

ROOT="${ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
fail=0
for dir in internal/domain internal/app; do
  [ -d "$ROOT/$dir" ] || continue
  while IFS= read -r f; do
    hits="$(sed 's://.*$::' "$f" | grep -nE '\bfloat(32|64)\b' || true)"
    if [ -n "$hits" ]; then
      echo "nofloat: $f" >&2
      printf '  %s\n' "$hits" >&2
      fail=1
    fi
  done < <(find "$ROOT/$dir" -type f -name '*.go' ! -name '*_test.go' | sort)
done
if [ "$fail" -ne 0 ]; then
  echo "nofloat: FAIL: float32/float64 found in domain or app code" >&2
  exit 1
fi
echo "nofloat: OK"
