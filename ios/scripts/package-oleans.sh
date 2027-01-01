#!/usr/bin/env bash
# Package Lean oleans (4 artifact kinds) + voyage course oleans for the iOS app.
# Default: full Init (slim-enough for core) from the host toolchain, plus packs/core build products.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
IOS="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/.elan/bin:${PATH}"

OUT="${1:-$IOS/build/content}"
MODE="${PACKAGE_OLEAN_MODE:-init}" # init | slim | full

PREFIX="$(lean --print-prefix)/lib/lean"
LEAN_OUT="${OUT}/lib/lean"
VOYAGE_OUT="${OUT}/lib/voyage"

copy_artifacts() {
  local src="$1"
  local dst="$2"
  mkdir -p "$(dirname "$dst")"
  for ext in .olean .olean.private .olean.server .ir; do
    if [[ -f "${src}${ext}" ]]; then
      cp -f "${src}${ext}" "${dst}${ext}"
    fi
  done
}

echo "== Packaging oleans into ${OUT} (mode=${MODE})"
rm -rf "${LEAN_OUT}"
mkdir -p "${LEAN_OUT}"

case "${MODE}" in
  slim)
    # Transitive import closure of ios/slim-init/SlimInit.lean.
    # On Lean 4.30.0 that closure is the entire Init library (590 modules).
    SRC="${IOS}/build/slim-oleans"
    if [[ ! -d "${SRC}" ]]; then
      echo "missing ${SRC}; build the SlimInit import closure first" >&2
      exit 1
    fi
    rsync -a "${SRC}/" "${LEAN_OUT}/"
    ;;
  init)
    # Full Init only (4 artifact kinds). Core missions do not import Std/Lean.
    copy_artifacts "${PREFIX}/Init" "${LEAN_OUT}/Init"
    if [[ -d "${PREFIX}/Init" ]]; then
      while IFS= read -r -d '' f; do
        rel="${f#${PREFIX}/}"
        base="${rel%.olean}"
        copy_artifacts "${PREFIX}/${base}" "${LEAN_OUT}/${base}"
      done < <(find "${PREFIX}/Init" -name '*.olean' -print0)
    fi
    ;;
  full)
    for top in Init Std Lean; do
      copy_artifacts "${PREFIX}/${top}" "${LEAN_OUT}/${top}"
      if [[ -d "${PREFIX}/${top}" ]]; then
        while IFS= read -r -d '' f; do
          rel="${f#${PREFIX}/}"
          base="${rel%.olean}"
          copy_artifacts "${PREFIX}/${base}" "${LEAN_OUT}/${base}"
        done < <(find "${PREFIX}/${top}" -name '*.olean' -print0)
      fi
    done
    ;;
  *)
    echo "Unknown PACKAGE_OLEAN_MODE=${MODE}" >&2
    exit 1
    ;;
esac

echo "== Voyage course oleans from packs/core"
rm -rf "${VOYAGE_OUT}"
mkdir -p "${VOYAGE_OUT}"
CORE="${ROOT}/packs/core"
if [[ ! -d "${CORE}/.lake/build" ]]; then
  echo "packs/core not built; run: (cd packs/core && lake build)" >&2
  exit 1
fi
# Lake puts library oleans under .lake/build/lib/lean
if [[ -d "${CORE}/.lake/build/lib/lean" ]]; then
  rsync -a --include='*/' \
    --include='*.olean' --include='*.olean.private' --include='*.olean.server' --include='*.ir' \
    --exclude='*' \
    "${CORE}/.lake/build/lib/lean/" "${VOYAGE_OUT}/"
fi

python3 - <<PY
from pathlib import Path
lean = Path("${LEAN_OUT}")
voy = Path("${VOYAGE_OUT}")
def size(p):
    return sum(f.stat().st_size for f in p.rglob("*") if f.is_file()) if p.exists() else 0
print(f"lib/lean:  {size(lean)/1e6:.1f} MB")
print(f"lib/voyage:{size(voy)/1e6:.1f} MB")
print(f"total:     {(size(lean)+size(voy))/1e6:.1f} MB")
PY
