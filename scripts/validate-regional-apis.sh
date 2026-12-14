#!/usr/bin/env bash
set -Eeuo pipefail

REGIONS=("Mumbai:18081" "Singapore:18082" "Frankfurt:18083")
FAILED=0

request() {
  curl --silent --show-error --fail \
    --connect-timeout 2 --max-time 5 \
    --retry 3 --retry-all-errors --retry-delay 1 "$1"
}

echo "========================================"
echo " ATLAS - REGIONAL API VALIDATION"
echo "========================================"

for entry in "${REGIONS[@]}"; do
  region="${entry%%:*}"
  port="${entry##*:}"
  base="http://127.0.0.1:${port}"

  echo
  echo "[$region]"

  if ! health="$(request "$base/health" 2>&1)"; then
    echo "  FAIL: API health endpoint"
    echo "  $health"
    FAILED=1
    continue
  fi
  echo "  PASS: API health"

  if ! identity="$(request "$base/region" 2>&1)"; then
    echo "  FAIL: region identity endpoint"
    FAILED=1
    continue
  fi

  if ! grep -Fqi "\"region\":\"$region\"" <<< "$identity"; then
    echo "  FAIL: incorrect region identity: $identity"
    FAILED=1
    continue
  fi
  echo "  PASS: region identity"

  if db="$(request "$base/db/health" 2>&1)"; then
    echo "  DATABASE: $db"
  else
    echo "  DATABASE: unavailable or not configured"
  fi
done

echo
echo "========================================"
if [[ "$FAILED" -eq 0 ]]; then
  echo "RESULT: ALL REGIONAL API CHECKS PASSED"
else
  echo "RESULT: REGIONAL API VALIDATION FAILED"
fi

exit "$FAILED"
