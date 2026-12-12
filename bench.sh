#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

echo "==> Precompiling test binaries..."
encore test go test -exec=true ./... >/dev/null

for p in 1 2 4; do
  echo ""
  echo "==> Running: encore test go test -count=1 -p=${p} ./..."
  START=$(python3 -c 'import time; print(time.time())')
  encore test go test -count=1 -p="${p}" ./... | grep -E "^(ok|FAIL)" || true
  END=$(python3 -c 'import time; print(time.time())')
  python3 -c "print(f'Wall time (-p=${p}): {${END} - ${START}:.2f}s')"
done
