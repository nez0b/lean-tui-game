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
- `brew install vhs` would upgrade 8 unrelated packages, so it is not used. Pictures of the pages
  come from Chrome without a window (`scripts/shots.sh`).

## 2026-12-29: building the game

- **Own colouring for Lean** instead of the Chroma library: the editor needs to know about holes,
  `\to` input and half-typed lines, which a general highlighter does not.
- **All pages live in `internal/app`**, not in a `screens` package of their own: they push and pop
  each other, so separate packages would import each other in a circle.
- **Axioms are checked per course.** Leanlings accepts any axiom. Here a proof may only use Lean's
  three standard ones and those its own course postulates.

## 2026-12-29: the Berkeley course

- **All ten exercises without an official solution are proved** (five in Lecture 4, five in
  Lecture 6). 21 missions are marked unofficial: these, and others whose theorem or proof is ours.
- **Mistakes found in the course notes**, put right in the guides and missions:
  - Lecture 5 calls "D + 1 colours are enough" Brooks' theorem, which is stronger (D colours, with exceptions).
  - Lecture 6: on a tie the decoder keeps the first word; a comment says the last. Erasures are
    "exactly twice as easy" as errors only for odd distances. Repetition codes of odd length are perfect too.
  - Lecture 8: the Lean file states Partition with a target `T` that the problem does not have.
  - Lecture 8, Exercise 2 asks for a counterexample, but there is none. The theorem
    `reduction_without_bound` (mission `no_bound_needed`) proves the opposite.
- **Statements that differ a little from the course:** Lecture 1's `Rectangle` uses natural numbers.
  Lecture 5's theorems on walks take two facts as hypotheses, and `PSet3/debts_paid` proves both.
- **Left out:** `hammingWeight` and the size of the repetition code (Lecture 6); `insert_perm`, `insert_sorted`, `length_ret_insert`
  (Lecture 7); `SATtoColor` (Lecture 8).
- Fermat and Collatz are the only `sorry`s in the reference answers. That mission is an open problem and gives no stars.

## 2026-12-29: the endgame

- **Minimax without Hedge.** Both players run projected online gradient descent on the simplex; their
  average play is almost a saddle point; compactness turns "almost" into von Neumann's theorem. No extra assumptions.

## 2026-12-29: what playing by hand found

Tests had missed all of these, because each page was correct on its own terms:

- QED kept saying "3 sorries to replace" after one was gone.
- A wrong plain value (`"hi"` where a number belongs) was explained as a wrong *proof*.
- Titles of error notes were cut off, and `^N` was offered with no `sorry` left.
- The hint for φ was `\Gf`, the shortest name but not one anybody knows. It is `\phi` now.
- Aligned two-column notes fell apart in the narrow lesson pane (90 of the 134 Mathlib missions have some).
  `fitBlock` now wraps each cell under its own start, and the lesson widens while it is read (`F5`).

## 2026-12-30: Linux, small computers, the browser

- **Linux works.** Two tests assumed Mathlib was installed and waited a minute before failing; they
  are skipped now where it is not. Nothing in the game itself had to change.
- **How much memory Lean needs:** a Mathlib mission peaks at 2.8 to 2.9 GB, but only about 0.5 GB of
  that is its own. A limit of 2500 MB stopped correct proofs; 3500 is right for an 8 GB computer.
- **Many cores and little memory do not go together.** With 14 cores and 8 GB, `lake build` started 14
  Lean processes and spent its time swapping. Four cores were fine.
- **VS Code in the browser takes keys for itself** (`ctrl+p`, `ctrl+e`, `F1`). One setting,
  `sendKeybindingsToShell`, gives them back. The browser's own keys, like `ctrl+n` on Windows and
  Linux, cannot be given back, so `F8` does the same.
- **GitHub's default codespace image does not work for us.** It is said to be on their machines already.
  On ours it was not: 8 minutes to download, and with it the 32 GB disk was too full for Lean. The setup
  failed and GitHub started a bare rescue system. The small Go image is up in 4 minutes. A test on our own
  small image had not shown this.
- **Mathlib and a codespace with 8 GB do not get along,** although 8 GB were enough in a container on the
  Mac. In a codespace the disk is a file (a loop device without direct I/O), so Lean's files seem to be
  kept in memory twice. One Lean process re-read 8.5 GB in 25 seconds and was not done. The 214 missions
  without Mathlib run well.
- **VS Code starts with a strip of 70 by 14 for the terminal,** too small for the game. It now opens at
  full size, and the "enlarge the window" message says what to click.
- **Disk:** Mathlib adds 10 GB (7.3 for its files, 2.6 for its Lean version), the rest needs 3.
- **A public page needs one computer per player**, because Lean code can run any program. (Unless
  Lean runs inside the player's own browser, see below.)

## 2026-12-30: Lean inside the browser, and a smaller Mathlib

Tables, sizes and sources are in `docs/browser-play.md`.

- **It works better than expected.** On QED64's public page (Lean 4.37) 213 of 214 core missions and
  103 of 134 Mathlib missions pass with their solutions unchanged.
- **The core missions do not care about the Lean version:** all 214 also pass on the Mac with 4.33.1
  and 4.37.1. The Mathlib missions do: 31 fail, 17 of them because of one lemma
  (`inner_gradient_left`) and 4 because the graph colouring file moved.
- **Stack, not memory or speed, is the weak spot.** The same text can fail once and pass the next time.
  A restart of Lean helps. A first test had made this look much worse than it is: every text
  carried the course's helper files with it, and one overflow spilled into the next text.
- **GitHub Pages can get the special headers after all.** A service worker adds them; seen working on a
  github.io page in Chrome 146.
- **The missions need 37% of Mathlib** (2,849 of 7,648 files). `Mathlib.Tactic` alone pulls in 2,813.
- **A lead, not checked for our missions:** a Lean file in the new `module` style peaked at 1.8 GB instead
  of 3.0 GB for the same proof.

## 2026-12-31: building the browser version

- **The stack problem had one cause.** With one thread, Lean handles each command of a file one level
  deeper than the one before, so about 200 helper commands filled the stack. As a single command
  that expands to a list, 600 are fine. After that all 214 solutions pass at the first try,
  `Real/add_laws` too.
- **Helper theorems are named axioms, not one marker axiom.** With their true statements they
  prove nothing new, so `exact?` cannot use them to cheat.
- **GitHub Pages packs files on the way** (`Content-Encoding: gzip`), and QED64 refuses those. The
  service worker removes the header.
- **coi-serviceworker 0.1.7 lost a race** at the first visit: the page reloaded before the worker was
  active. Our own small version waits for it.
- **Lean 4.37 in the browser and 4.30 on the Mac agree** in place and wording of every message for
  428 wrong or unfinished texts.
- **Bubble Tea sends bare line feeds** when it has no real terminal; xterm.js needs `convertEol`.
