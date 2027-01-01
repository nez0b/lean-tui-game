#!/usr/bin/env bash
# Report bundle / installed / binary sizes. Memory/timing come from the test harness.
set -euo pipefail

APP_DIR="${1:?app dir}"
echo "== App bundle"
du -sh "$APP_DIR"
echo "lib/lean:" "$(du -sh "$APP_DIR/lib/lean" 2>/dev/null | awk '{print $1}')"
echo "lib/voyage:" "$(du -sh "$APP_DIR/lib/voyage" 2>/dev/null | awk '{print $1}')"
echo "binary:" "$(ls -lh "$APP_DIR/$(basename "${APP_DIR%.app}")" 2>/dev/null | awk '{print $5}')"
if [[ -f "$APP_DIR/lean-lib.tar.xz" ]]; then
  echo "lean-lib.tar.xz:" "$(ls -lh "$APP_DIR/lean-lib.tar.xz" | awk '{print $5}')"
fi

# Lean static libs used to link
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TAG=arm64_apple_ios16_0_simulator
echo "== Linked Lean libs"
ls -lh "$ROOT/build/lean4-${TAG}-runtime/lib/lean/"*.a \
  "$ROOT/build/lean4-${TAG}-runtime/lib/temp/"*.a \
  "$ROOT/build/ios-lean-${TAG}/lib/"*.a 2>/dev/null || true
