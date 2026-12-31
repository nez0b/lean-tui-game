#!/usr/bin/env bash
# Package missions JSON and Lean libraries for the iOS app bundle.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
IOS_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/.elan/bin:${PATH}"

CONTENT_DIR="${IOS_ROOT}/build/content"
MISSIONS_JSON="${CONTENT_DIR}/missions.json"
VOYAGE_OLEANS="${CONTENT_DIR}/voyage-oleans"
LEAN_OLEANS="${CONTENT_DIR}/lean-oleans"
PACK_CORE="${REPO_ROOT}/packs/core"

mkdir -p "$CONTENT_DIR"

echo "== Export missions"
python3 "${IOS_ROOT}/scripts/export-missions.py"

echo "== Copy host toolchain oleans"
DEST="$LEAN_OLEANS" "${IOS_ROOT}/scripts/copy-host-oleans.sh"

CORE_BUILD_LIB="${PACK_CORE}/.lake/build/lib/lean"
if [[ ! -d "$CORE_BUILD_LIB" ]]; then
  echo "WARN: packs/core is not built ($CORE_BUILD_LIB missing)."
  echo "      Run: cd packs/core && lake build"
  mkdir -p "$VOYAGE_OLEANS"
else
  echo "== Rsync voyage/course oleans from packs/core"
  mkdir -p "$VOYAGE_OLEANS"
  rsync -a --prune-empty-dirs \
    --include='*/' \
    --include='*.olean' \
    --include='*.olean.private' \
    --include='*.olean.server' \
    --include='*.ir' \
    --exclude='*.ilean*' \
    --exclude='*' \
    "${CORE_BUILD_LIB}/" "${VOYAGE_OLEANS}/"
fi

echo "== Layout for app bundle (lib/lean + lib/voyage)"
STAGE="${CONTENT_DIR}/bundle-staging"
rm -rf "$STAGE"
mkdir -p "$STAGE/lib/lean" "$STAGE/lib/voyage"
if [[ -d "$LEAN_OLEANS" ]]; then
  rsync -a "$LEAN_OLEANS/" "$STAGE/lib/lean/"
fi
if [[ -d "$VOYAGE_OLEANS" ]]; then
  rsync -a "$VOYAGE_OLEANS/" "$STAGE/lib/voyage/"
fi
cp "$MISSIONS_JSON" "$STAGE/missions.json"

echo "Content staged at $STAGE"
echo "missions: $(python3 -c "import json;print(len(json.load(open('$MISSIONS_JSON'))['missions']))")"
du -sh "$STAGE/lib/lean" "$STAGE/lib/voyage" 2>/dev/null || true