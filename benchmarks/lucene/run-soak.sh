#!/usr/bin/env bash
set -uo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../.." && pwd)
STATE=${SOAK_STATE:-$SCRIPT_DIR/.cache/soak}
HELPER=${SOAK_BATTERY_HELPER:-$HOME/go/bin/battery-check}
PAUSE_AT=${SOAK_PAUSE_AT:-50}
RESUME_AT=${SOAK_RESUME_AT:-60}
POLL=${SOAK_POLL_SECONDS:-30}
CASES=${SOAK_CASES:-100}
HOURS=${SOAK_CAMPAIGN_HOURS:-168}
FAILURES=0
CHILD=

mkdir -p "$STATE/chunks" "$STATE/findings"
cd "$ROOT"
go build -o "$SCRIPT_DIR/.cache/bin/pluto-soak" ./benchmarks/lucene/soak || exit 1

stop_now() {
  touch "$STATE/stop"
  if [[ -n $CHILD ]]; then
    kill -TERM "$CHILD" 2>/dev/null || true
    wait "$CHILD" 2>/dev/null || true
  fi
  exit 0
}
trap stop_now INT TERM

battery_ok() {
  local level=$1
  "$HELPER" "$level" >/dev/null 2>&1
  local status=$?
  if [[ $status == 0 ]]; then
    return 0
  fi
  if [[ $status == 1 ]]; then
    return 1
  fi
  if [[ ${BATTERY_ALLOW_UNKNOWN:-0} == 1 || $(uname -s) != Darwin ]]; then
    return 0
  fi
  echo "Battery status unavailable; pausing (set BATTERY_ALLOW_UNKNOWN=1 to override)." >&2
  return 1
}

while [[ ! -f "$STATE/stop" ]]; do
  until battery_ok "$PAUSE_AT"; do
    echo "Battery below $PAUSE_AT% or unavailable; waiting for $RESUME_AT%." >&2
    until battery_ok "$RESUME_AT"; do
      sleep "$POLL"
      [[ -f "$STATE/stop" ]] && exit 0
    done
  done

  STARTED=$(date +%s)
  if [[ $(uname -s) == Darwin ]] && command -v caffeinate >/dev/null 2>&1; then
    caffeinate -i "$SCRIPT_DIR/.cache/bin/pluto-soak" -state "$STATE" -cases "$CASES" -campaign-hours "$HOURS" &
  else
    "$SCRIPT_DIR/.cache/bin/pluto-soak" -state "$STATE" -cases "$CASES" -campaign-hours "$HOURS" &
  fi
  CHILD=$!
  wait "$CHILD"
  STATUS=$?
  CHILD=
  ELAPSED=$(($(date +%s) - STARTED))
  if [[ $STATUS == 4 ]]; then
    echo "Campaign deadline reached."
    exit 0
  fi
  if [[ $STATUS != 0 ]]; then
    FAILURES=$((FAILURES + 1))
    if ((ELAPSED < 10)); then
      FAILURES=$((FAILURES + 1))
    fi
    echo "Soak chunk failed ($STATUS); failure circuit $FAILURES/3." >&2
    if ((FAILURES >= 3)); then
      echo "Stopping after repeated failures; state and findings are preserved." >&2
      exit "$STATUS"
    fi
    sleep "$POLL"
  else
    FAILURES=0
  fi
done
