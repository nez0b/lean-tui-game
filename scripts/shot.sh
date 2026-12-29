#!/bin/bash
# Turn pages made by the gallery or by the tests into PNG images.
#   scripts/shot.sh WIDTH HEIGHT FILE.html...     (size in terminal cells)
set -eu
w=$1 h=$2; shift 2
for page in "$@"; do
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --hide-scrollbars \
    --user-data-dir="$(mktemp -d)" --window-size=$((w * 10)),$((h * 20)) --screenshot="${page%.html}.png" "file://$(cd "$(dirname "$page")" && pwd)/$(basename "$page")" >/dev/null 2>&1
  echo "${page%.html}.png"
done
