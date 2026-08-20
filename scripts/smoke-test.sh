#!/usr/bin/env bash
# Smoke test: POST URL → trigger audit → poll until done/failed → assert.
# Requires a running stack (docker compose up -d) and a valid PSI_API_KEY on the backend.
# Usage: BASE_URL=http://localhost bash scripts/smoke-test.sh
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost}"
TARGET_URL="${TARGET_URL:-https://example.com}"
LABEL="smoke-$(date +%s)"
API="$BASE_URL/api/v1"
API_TOKEN="${API_TOKEN:-}"
BASIC_AUTH_USER="${BASIC_AUTH_USER:-}"
BASIC_AUTH_PASSWORD="${BASIC_AUTH_PASSWORD:-}"
AUTH_ARGS=()
if [ -n "$API_TOKEN" ]; then
  AUTH_ARGS=(-H "Authorization: Bearer $API_TOKEN")
fi
if [ -n "$BASIC_AUTH_PASSWORD" ]; then
  AUTH_ARGS+=(-u "${BASIC_AUTH_USER:-admin}:$BASIC_AUTH_PASSWORD")
fi

echo "==> [1/5] health"
curl -fsS "$BASE_URL/health"; echo

echo "==> [2/5] create monitor"
RESP=$(curl -fsS -X POST "$API/urls" \
  -H 'Content-Type: application/json' \
  "${AUTH_ARGS[@]}" \
  -d "{\"label\":\"$LABEL\",\"url\":\"$TARGET_URL\",\"check_interval_minutes\":1440}")
URL_ID=$(printf '%s' "$RESP" | sed -E 's/.*"id":"([^"]+)".*/\1/')
[ -n "$URL_ID" ] || { echo "smoke FAIL: could not parse url id"; exit 1; }
echo "  url_id=$URL_ID"

echo "==> [3/5] trigger audit (mobile + desktop)"
AUDIT=$(curl -fsS -X POST "$API/urls/$URL_ID/audits" "${AUTH_ARGS[@]}")
# Trigger now returns an array of two runs (mobile, desktop); poll the first.
AUDIT_ID=$(printf '%s' "$AUDIT" | grep -oE '"id":"[^"]+"' | head -1 | sed -E 's/.*:"([^"]+)"/\1/')
STATUS=$(printf '%s' "$AUDIT" | grep -oE '"status":"[^"]+"' | head -1 | sed -E 's/.*:"([^"]+)"/\1/')
[ -n "$AUDIT_ID" ] || { echo "smoke FAIL: could not parse audit id"; exit 1; }
echo "  audit_id=$AUDIT_ID status=$STATUS"

echo "==> [4/5] poll audit status"
for i in $(seq 1 40); do
  sleep 3
  RUN=$(curl -fsS "$API/audits/$AUDIT_ID" "${AUTH_ARGS[@]}")
  STATUS=$(printf '%s' "$RUN" | sed -E 's/.*"status":"([^"]+)".*/\1/')
  echo "  [$i] status=$STATUS"
  if [ "$STATUS" = "done" ]; then
    echo "==> [5/5] SMOKE PASS"
    exit 0
  fi
  if [ "$STATUS" = "failed" ]; then
    echo "smoke FAIL: audit failed (check PSI_API_KEY / target URL accessibility)"
    exit 1
  fi
done

echo "smoke FAIL: timed out waiting for audit to finish"
exit 1