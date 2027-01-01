#!/usr/bin/env bash
# Copy host toolchain Init/Std/Lean .olean artifacts into ios/build/content/lean-oleans/
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/.elan/bin:${PATH}"

DEST="${DEST:-$ROOT/build/content/lean-oleans}"
LEAN_PREFIX="${LEAN_PREFIX:-$(lean --print-prefix)}"
SRC="${LEAN_PREFIX}/lib/lean"

if [[ ! -d "$SRC" ]]; then
  echo "Host Lean lib dir not found: $SRC" >&2
  exit 1
fi

mkdir -p "$DEST"
echo "== Sync host oleans from $SRC → $DEST"

rsync -a --prune-empty-dirs \
  --include='*/' \
  --include='*.olean' \
  --include='*.olean.private' \
  --include='*.olean.server' \
  --include='*.ir' \
  --exclude='*.ilean*' \
  --exclude='*' \
  "$SRC/" "$DEST/"

echo "Done. Sample:"
find "$DEST" -name '*.olean' 2>/dev/null | head -3