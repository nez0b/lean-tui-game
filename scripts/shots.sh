#!/bin/bash
# Take a picture of every page at three window sizes and paste them onto a few
# sheets, sheet-WIDTH-N.png, to look through.
#   scripts/shots.sh FOLDER [SIZE]      (SIZE: 80, 120 or 200; default all)
set -eu
cd "$(dirname "$0")/.."
out=$1 only=${2:-}
mkdir -p "$out"
out=$(cd "$out" && pwd)
rm -f "$out"/*-{80,120,200}.html "$out"/sheet-*.png
SHOTS=$out go test ./internal/app -count=1 -run "TestShots/${only}" >"$out/test.log" 2>&1 || { tail -20 "$out/test.log"; exit 1; }

sheet() { # WIDTH HEIGHT COLUMNS NAME PAGE...
  local w=$(($1 * 10)) h=$(($2 * 20)) cols=$3 name=$4; shift 4
  local rows=$((($# + cols - 1) / cols)) html="$out/$name.sheet.html" dir
  {
    echo "<body style='margin:0;background:#000;display:grid;grid-template-columns:repeat($cols,${w}px)'>"
    for p in "$@"; do echo "<iframe src='$(basename "$p")' style='border:0;width:${w}px;height:${h}px' scrolling=no></iframe>"; done
  } >"$html"
  dir=$(mktemp -d)
  for _ in 1 2 3; do
    # Chrome sometimes never comes back, hence the time limit.
    perl -e 'alarm 20; exec @ARGV' "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --hide-scrollbars --allow-file-access-from-files \
      --user-data-dir="$dir" --window-size=$((w * cols)),$((h * rows)) --screenshot="$out/$name.png" "file://$html" >/dev/null 2>&1 && break
  done
  rm -rf "$dir" "$html"
  echo "$name:$(printf ' %s' "$@" | sed "s#$out/##g; s#\.html##g")"
}

for spec in "80 24 2 6" "120 36 1 2" "200 50 1 2"; do
  read -r w h cols each <<<"$spec"
  [ -z "$only" ] || [ "$only" = "$w" ] || continue
  pages=("$out"/*-"$w".html)
  for ((i = 0; i < ${#pages[@]}; i += each)); do
    while [ "$(jobs -rp | wc -l)" -ge 5 ]; do sleep 0.1; done
    sheet "$w" "$h" "$cols" "sheet-$w-$((i / each + 1))" "${pages[@]:i:each}" &
  done
done
wait
