#!/usr/bin/env bash
# Run memory ablations in the Simulator: one process, N consecutive solution checks.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP="${APP:-$ROOT/build/ios-app-arm64_apple_ios16_0_simulator/LeanVoyage.app}"
DEVICE="${SIMULATOR_DEVICE:-iPhone 27.2}"
CHECKS="${CHECKS:-50}"
LABEL="${LABEL:-ablation}"
EXTRA_ARGS=("${@:-}")

UDID="$(xcrun simctl list devices booted | awk -F '[()]' '/Booted/{print $2; exit}')"
if [[ -z "${UDID}" ]]; then
  echo "Booting ${DEVICE}"
  UDID="$(xcrun simctl list devices available | awk -F '[()]' -v d="$DEVICE" '$0 ~ d && $0 !~ /unavailable/{print $2; exit}')"
  xcrun simctl boot "$UDID"
fi

echo "== Install ${APP} on ${UDID}"
xcrun simctl uninstall "$UDID" dev.nez0b.LeanVoyage 2>/dev/null || true
xcrun simctl install "$UDID" "$APP"

LOG="$ROOT/build/mem-${LABEL}.log"
# Optional env for the app process (e.g. LEAN_MMAP_RESERVE=0).
if [[ -n "${APP_ENV:-}" ]]; then
  # shellcheck disable=SC2086
  for kv in $APP_ENV; do
    k="${kv%%=*}"
    v="${kv#*=}"
    echo "== simctl spawn setenv $k=$v"
    xcrun simctl spawn "$UDID" launchctl setenv "$k" "$v" || true
  done
fi

echo "== Launch -testMem ${CHECKS} ${EXTRA_ARGS[*]:-}"
# simctl launch --console-pty streams until the process exits.
set +e
xcrun simctl launch --console-pty --terminate-running-process "$UDID" dev.nez0b.LeanVoyage \
  -testMem "$CHECKS" ${EXTRA_ARGS[@]+"${EXTRA_ARGS[@]}"} 2>&1 | tee "$LOG"
RC=${PIPESTATUS[0]}
set -e

# Clear any env we set so later runs are clean.
if [[ -n "${APP_ENV:-}" ]]; then
  for kv in $APP_ENV; do
    k="${kv%%=*}"
    xcrun simctl spawn "$UDID" launchctl unsetenv "$k" || true
  done
fi

echo "== log: $LOG exit=$RC"
exit "$RC"
