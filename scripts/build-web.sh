#!/bin/bash
# Build the web version into web/dist. Only this needs Node; the full game does not.
#   scripts/build-web.sh               for https://nez0b.github.io/lean-tui-game/
#   scripts/build-web.sh /other/place  for another folder of a site
# WEB_OUT=dir builds somewhere else. WEB_TAGS=webtest adds what scripts/web_test.py needs.
# LEAN_FILES=dir uses Lean files that are already there instead of web/lean.
set -euo pipefail
cd "$(dirname "$0")/.."
base=${1-/lean-tui-game}
lean=${LEAN_FILES:-web/lean}
release=https://github.com/nez0b/lean-tui-game/releases/download/web-lean-4.37.0
for tool in go node npm; do
  command -v $tool >/dev/null || { echo "$tool is missing" >&2; exit 1; }
done

if [ -z "${LEAN_FILES:-}" ]; then
  mkdir -p "$lean"
  node -e '
    const w = require("./web/lean-files.json");
    const urls = [...Object.values(w.runtime.files).flatMap((f) => f.chunks), ...w.snapshots.snapshots].map((x) => x.url.split("/").pop());
    console.log(urls.join("\n"))' | while read -r f; do
    [ -s "$lean/$f" ] || echo "$f"
  done | xargs -P 4 -I{} sh -c 'curl -fsSL --retry 3 -o "$1/$2.part" "$3/$2" && mv "$1/$2.part" "$1/$2"' _ "$lean" {} "$release"
fi

out=${WEB_OUT:-web/dist}
rm -rf "$out"
mkdir -p "$out/packs/core"
[ -d web/node_modules ] || (cd web && npm ci --ignore-scripts --no-audit --no-fund)
GOOS=js GOARCH=wasm go build -tags "${WEB_TAGS:-}" -trimpath -ldflags="-s -w" -o $out/voyage.wasm ./cmd/voyage-web
go run ./web/helpers -o $out/packs/core/helpers.json
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $out/
cp packs/core/manifest.json $out/packs/core/
for f in $(find THIRD_PARTY LICENSE packs/core/LICENSE packs/core/courses -name 'LICENSE*' -o -name NOTICE | sort -u); do
  printf '\n======== %s ========\n\n' "$f"
  cat "$f"
done > $out/licences.txt
GOOS=js GOARCH=wasm go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/voyage-web | sort -u | while read -r name dir; do
  printf '\n======== %s ========\n\n' "$name"
  cat "$dir"/LICENSE*
done >> $out/licences.txt
node web/build.mjs "$lean" $out "$base"
echo "Built $out ($(du -sh $out | cut -f1)) for $base"
