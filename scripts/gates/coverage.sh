#!/usr/bin/env bash
# Coverage gate (NFR-13): every package under internal/domain/... and
# internal/app/... must have at least THRESHOLD percent statement coverage
# (default 90). Packages with no statements (doc.go only) are skipped; a package
# with code but no tests fails.
set -euo pipefail

ROOT="${ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
THRESHOLD="${THRESHOLD:-90}"
cd "$ROOT"

pkgs="$(go list ./internal/domain/... ./internal/app/...)"
if [ -z "$pkgs" ]; then
  echo "coverage: no domain/app packages yet; skipping"
  exit 0
fi

out="$(go test -p 4 -race -count=1 -cover $pkgs 2>&1)" || { printf '%s\n' "$out" >&2; echo "coverage: FAIL: tests failed" >&2; exit 1; }
printf '%s\n' "$out"

fail=0
checked=0
skipped=0
while IFS= read -r pkg; do
  line="$(grep -E "^(ok|\?)[[:space:]]+${pkg}[[:space:]]" <<<"$out" | head -n1 || true)"
  if [[ "$line" == *"[no statements]"* ]]; then
    skipped=$((skipped + 1))
  elif [[ "$line" =~ coverage:\ ([0-9]+(\.[0-9]+)?)%\ of\ statements ]]; then
    pct="${BASH_REMATCH[1]}"
    checked=$((checked + 1))
    if awk -v p="$pct" -v t="$THRESHOLD" 'BEGIN{exit !(p+0 < t+0)}'; then
      echo "coverage: FAIL: $pkg at ${pct}% (< ${THRESHOLD}%)" >&2
      fail=1
    fi
  elif [[ "$line" == *"[no test files]"* ]]; then
    code="$(go list -f '{{range .GoFiles}}{{.}} {{end}}' "$pkg" | tr ' ' '\n' | grep -v -e '^doc\.go$' -e '^$' || true)"
    if [ -n "$code" ]; then
      echo "coverage: FAIL: $pkg has code but no tests" >&2
      fail=1
    else
      skipped=$((skipped + 1))
    fi
  else
    echo "coverage: FAIL: cannot read coverage for $pkg: $line" >&2
    fail=1
  fi
done <<<"$pkgs"

if [ "$fail" -ne 0 ]; then exit 1; fi
echo "coverage: OK ($checked packages >= ${THRESHOLD}%, $skipped without statements)"
