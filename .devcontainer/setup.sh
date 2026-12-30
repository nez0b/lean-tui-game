#!/bin/bash
# Prepares a new codespace: Lean's version manager, the game, and the courses
# that need no Mathlib. Safe to run again.
set -euo pipefail
cd "$(dirname "$0")/.."
if [ ! -x "$HOME/.elan/bin/elan" ]; then
  curl -fsSL https://raw.githubusercontent.com/leanprover/elan/v4.5.0/elan-init.sh | sh -s -- -y --default-toolchain none
fi
scripts/setup.sh core
sudo ln -sf "$PWD/bin/voyage" /usr/local/bin/voyage
if ! grep -q "Lean Voyage" ~/.bashrc; then
  cat >> ~/.bashrc <<'NOTE'

# Lean Voyage
echo "Type  voyage  to play. If it wants more room: Maximize Panel, left of the × at the top right."
echo "The two Mathlib galaxies do not run on this small machine: play them on your own computer."
NOTE
fi
