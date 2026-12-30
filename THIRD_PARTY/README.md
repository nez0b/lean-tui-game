# Third-party material

The MIT licence in the main folder covers what is new in this project. Everything listed
here keeps its own licence and copyright.

| What | Where it is used | Source and commit | Licence |
|---|---|---|---|
| leanlings | `packs/core/` | [SamuelSchlesinger/leanlings](https://github.com/SamuelSchlesinger/leanlings) `5907eb8` | MIT (`packs/core/LICENSE`) |
| Natural Number Game 4 | `packs/core/courses/nng/` | [leanprover-community/NNG4](https://github.com/leanprover-community/NNG4), adapted by leanlings | Apache-2.0 (`packs/core/courses/nng/LICENSE`, `NOTICE`) |
| CS 294-268 course site | `packs/tcs/courses/berkeley/` | [ucb-lean-course-sp26.github.io](https://github.com/ucb-lean-course-sp26/ucb-lean-course-sp26.github.io) `3162cf0` | MIT (`berkeley-course/LICENSE`) |
| CS 294-268 final projects | ideas in two missions, credited there | [ucb-lean-course-sp26/final-projects](https://github.com/ucb-lean-course-sp26/final-projects) `fbb5be4` | Apache-2.0 (`final-projects/LICENSE`) |
| CSLib, `TimeM` | `packs/tcs/Voyage/Berkeley/TimeM.lean`, changed as its header says | [leanprover/cslib](https://github.com/leanprover/cslib), `Cslib/Algorithms/Lean/TimeM.lean` | Apache-2.0 (same text as `final-projects/LICENSE`) |
| Lean 4 Unicode abbreviations | `internal/editor/abbreviations.json` | [leanprover/vscode-lean4](https://github.com/leanprover/vscode-lean4) `ae9dcd7` | Apache-2.0 (`lean4-unicode-input/LICENSE`) |

Full commit ids are in `packs/upstream.txt`; `scripts/sync-upstream` compares them with today.

Mathlib (Apache-2.0) is downloaded by `scripts/setup.sh` and not included here.

## The people

- **leanlings:** Samuel Schlesinger. It is modelled on
  [rustlings](https://github.com/rust-lang/rustlings).
- **Natural Number Game:** Kevin Buzzard, Mohammad Pedramfar and others.
- **Berkeley CS 294-268, Spring 2026, "Proving TCS and Math Theorems in Lean":**
  Venkatesan Guruswami (instructor), Pritish Kamath (guest lecturer), Shilun (Allan) Li
  (teaching assistant).
- **Final projects of that course:** Karim Abdel Sadek and Mark Bedaywi, "Formalizing
  Online Learning and the Minimax Theorem". Two missions build on its ideas:
  `Minimax/weak_duality` and `Minimax/eps_saddle`. The collection's other project on
  online learning is Arhaan Aggarwal's "Formalizing the Halving Algorithm and Its Optimal
  Mistake Bound in Lean 4"; no mission uses it, but it is worth reading.
- **CSLib's `TimeM`:** Sorrachai Yingchareonthawornhcai and Eric Wieser.

None of them took part in making this game or endorses it. Mistakes in it are not theirs.
