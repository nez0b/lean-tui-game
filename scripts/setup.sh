#!/bin/bash
# Get everything ready to play. Safe to run again: finished steps are quick.
#   scripts/setup.sh           everything
#   scripts/setup.sh core      only the courses without Mathlib (small download)
set -euo pipefail
cd "$(dirname "$0")/.."
what=${1:-all}
case "$what" in
  all | core) ;;
  *) echo "Unknown: $what. Use scripts/setup.sh, or scripts/setup.sh core to skip Mathlib." >&2; exit 1 ;;
esac
need() { command -v "$1" >/dev/null || { echo "$1 is missing. To install it: $2" >&2; exit 1; }; }
PATH="$PATH:$HOME/.elan/bin" # where elan lives before the shell is restarted
if [ "$(uname)" = Darwin ]; then
  need go "brew install go"
  need lake "brew install elan-init   (or see https://lean-lang.org/install)"
else
  need go "the archive from https://go.dev/dl"
  need lake "the elan installer, see https://lean-lang.org/install"
fi

echo "== The game"
go build -o bin/voyage ./cmd/voyage

echo "== Courses without Mathlib ($(cat packs/core/lean-toolchain))"
(cd packs/core && lake build)

if [ "$what" != core ]; then
  if [ ! -d packs/tcs/.lake/packages/mathlib ]; then
    free=$(df -Pk . | awk 'NR==2 {print int($4 / 1048576)}')
    echo "== Mathlib comes next: about 10 GB on disk ($free GB are free)."
    [ "$free" -ge 12 ] || { echo "Not enough room. Play the first four galaxies for now." >&2; exit 1; }
  fi
  echo "== Courses with Mathlib ($(cat packs/tcs/lean-toolchain))"
  (cd packs/tcs && lake exe cache get && lake build)
fi

echo
echo "Ready. Start the game with:  $PWD/bin/voyage"
