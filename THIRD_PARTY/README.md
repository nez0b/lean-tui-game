# Third-party material

| What | Where it is used | Source and commit | Licence |
|---|---|---|---|
| leanlings | `packs/core/` | github.com/SamuelSchlesinger/leanlings `5907eb8` | MIT (`packs/core/LICENSE`) |
| Natural Number Game 4 | `packs/core/courses/nng/` | adapted by leanlings | Apache-2.0 (`packs/core/courses/nng/LICENSE`, `NOTICE`) |
| CS 294-268 course site | `packs/tcs/courses/berkeley/` | github.com/ucb-lean-course-sp26/ucb-lean-course-sp26.github.io `3162cf0` | MIT (`berkeley-course/LICENSE`) |
| CS 294-268 final projects | ideas credited in individual missions | github.com/ucb-lean-course-sp26/final-projects `fbb5be4` | Apache-2.0 (`final-projects/LICENSE`) |
| CSLib, `TimeM` by Sorrachai Yingchareonthawornhcai and Eric Wieser | `packs/tcs/Voyage/Berkeley/TimeM.lean`, changed as its header says | github.com/leanprover/cslib, `Cslib/Algorithms/Lean/TimeM.lean` | Apache-2.0 (same text as `final-projects/LICENSE`) |
| Lean 4 Unicode abbreviations | `internal/editor/abbreviations.json` | github.com/leanprover/vscode-lean4 `ae9dcd7` | Apache-2.0 (`lean4-unicode-input/LICENSE`) |

Full commit ids are in `packs/upstream.txt`; `scripts/sync-upstream` compares them with today.

Mathlib (Apache-2.0) is downloaded by `scripts/setup.sh` and not included here.
