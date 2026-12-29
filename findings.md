# Findings

## 2026-12-29: foundations

- **Upstream baseline.** In the copy at `5907eb8`: 214 reference answers pass, every unfinished
  and empty submission is rejected, 308 theorem contracts verify, 46 guide examples compile.
- **Mathlib v4.28.0 is the right pin.** 18 of 22 Berkeley files compile unchanged. The rest need
  small fixes: Lecture 5 line 88 (`loopless` changed shape) and Lecture 7 line 28 (a linter
  that uses a newer name; irrelevant to the lesson). On v4.35.0, Lecture 5 alone had 35 errors.
- **All 13 student project files compile** on v4.28.0 with no `sorry`. `Hoeffding.lean` needs
  more than 6 GB under Lean's memory cap; it passed with 14 GB.
- **Official solutions still missing:** Lecture 4 (5 theorems) and Lecture 6 (5). Lecture 5's four
  gaps are solved in Problem Set 3. Lecture 1 states Fermat and Collatz without proof.
- **Lecture 7 does not need CSLib:** it defines `TimeM` itself; the import is commented out.
- **macOS trap:** the course repo has files that differ only in capitals (`PSet1.lean`,
  `pset1.lean`). Read them with `git show`, not from a checkout. The pairs have the same content.
- **Live goals with Mathlib** (measured on v4.35.0): 7.6 s to the first goal with narrow imports, 21 s with
  all of Mathlib; then instant, and 0.2 s from an edit to its error.
- `brew install vhs` would upgrade 8 unrelated packages, so VHS is built locally with Go.
