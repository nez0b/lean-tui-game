# Lean Voyage

A terminal game for learning Lean 4. It starts at `"Hello, Lean!"` and ends with you
proving regret bounds, convergence rates and von Neumann's minimax theorem.

One command opens it. Lessons, exercises, hints, solutions, guides and pictures are all
reached from menus, by keyboard or mouse. There is nothing else to type.

![The star map: six galaxies, one for each course](docs/images/galaxy.png)

> **AI disclosure.** This game was built with heavy AI assistance. Claude Code wrote nearly all of the program, the pictures, the story, the text of the new missions and the proofs in the last galaxy; I chose the goal, the design and the content. I made it to learn Lean 4 with menus and visual aids, working toward proofs in online learning and optimization. For every graded mission, Lean 4 rejects the starting file and accepts the reference solution. Lean does not check the explanations, so some may be wrong or clumsy. In the Berkeley galaxy, 21 missions are marked *unofficial*, because the theorem or the proof is not the course's. The first four courses come from leanlings, which has [its own AI disclosure](https://github.com/SamuelSchlesinger/leanlings#readme). If you are new to Lean, please start with the human-written resources below. Corrections are welcome as issues.

## Human-written resources

The first ten are the ones leanlings recommends.

| | |
|---|---|
| [Natural Number Game](https://adam.math.hhu.de/#/g/leanprover-community/NNG4) | the classic first game, in the browser |
| [Lean Game Server](https://adam.math.hhu.de/) | more games of that kind |
| [Theorem Proving in Lean 4](https://lean-lang.org/theorem_proving_in_lean4/) | the standard introduction to proofs |
| [Functional Programming in Lean](https://lean-lang.org/functional_programming_in_lean/) | Lean as a programming language |
| [Mathematics in Lean](https://leanprover-community.github.io/mathematics_in_lean/) | working with Mathlib |
| [The Mechanics of Proof](https://hrmacbeth.github.io/math2001/) | proofs on paper and in Lean, side by side |
| [Glimpse of Lean](https://github.com/PatrickMassot/GlimpseOfLean) | a short tour for mathematicians |
| [Tutorials](https://github.com/leanprover-community/tutorials4) | exercises in real analysis |
| [The Hitchhiker's Guide to Logical Verification](https://lean-forward.github.io/hitchhikers-guide/2024/) | a university course |
| [Metaprogramming in Lean 4](https://leanprover-community.github.io/lean4-metaprogramming-book/) | writing your own tactics |
| [Berkeley CS 294-268](https://ucb-lean-course-sp26.github.io) | the course behind the fifth galaxy |

Taking a course like that one? This game contains solutions to its problem sets. Check your
course's rules first.

## Start

```
git clone https://github.com/nez0b/lean-tui-game.git
cd lean-tui-game
scripts/setup.sh       # once: builds the game and all six courses
bin/voyage             # play
```

You need [Go](https://go.dev) and [elan](https://lean-lang.org/install) (Lean's version
manager), on macOS or Linux. Everything together takes about 13 GB on disk, 10 of them for
Mathlib and the Lean version it needs. `scripts/setup.sh core` skips those, and the first
four galaxies work without them. To start the game from anywhere, link it into your path:
`ln -s "$PWD/bin/voyage" /usr/local/bin/voyage`.

A window of 120 × 36 or more shows lesson, editor and goal side by side. The smallest
size is 76 × 22. On a computer with 8 GB of memory, start it with `VOYAGE_LEAN_MB=3500`.

## The route

```
 Introduction ──► Natural ──────► Berkeley ─────────► Online Learning
 to Lean 4        Number Game     CS 294-268          & Optimization
                    │    │        8 lectures,         convexity, OGD, GD rates,
                    │    │        3 problem sets      minimax, mirror descent
              Algebra    Analysis
              (side trips, optional)

 └──── Lean 4.30, no Mathlib ────┘ └────── Lean 4.28 with Mathlib ──────┘
```

A course is a galaxy, a unit is a planet, an exercise is a moon. A planet opens when
about 70% of the one before it is done. *Settings › Planet locks* turns that off.

![Planets of the Berkeley galaxy](docs/images/planets.png)

## A mission

![A mission: lesson, editor and live goal](docs/images/mission.png)

You write Lean in the middle and see what is left to prove on the right, live. When
`ctrl+s` finds no `sorry`, no error and no changed statement, the moon lights up.

## Visual aids

| | |
|---|---|
| ![Tactic card](docs/images/card.png) | ![Proof replay](docs/images/replay.png) |
| **Tactic cards:** what `intro`, `rw`, `induction`, `gcongr` and 40 others do to a goal. | **Replay:** any proof, one line at a time, with the goals Lean reports. |
| ![Moving picture](docs/images/picture.png) | ![Error note](docs/images/error-note.png) |
| **Pictures:** at least one small flip book for each planet. | **Error notes:** Lean's messages in plain words, with things to try. |

**Blueprints** show the lemmas behind each big theorem, lighting up as you prove them:

![Blueprint of von Neumann's minimax theorem](docs/images/blueprint.png)

And the **Lab** is a blank page with Mathlib and live goals, for theorems of your own.

## Keys

| Key | | Key | |
|---|---|---|---|
| `ctrl+s` | check | `ctrl+n` or `F8` | jump to the next `sorry` |
| `F1` | hint | `ctrl+e` | open in nvim (or `$VISUAL`, `$EDITOR`) |
| `F2` | tactic cards | `ctrl+r` | start over |
| `F3` | replay your proof step by step | `ctrl+l` | show the whole file |
| `F4` | solution | `ctrl+p` | go anywhere, search everything |
| `F5` | next pane; the lesson widens while you read it | `esc` | back to the map |
| `F6` / `F7` | guide / moving pictures | `?` | help (outside the editor) |

Symbols are typed as in VS Code: `\to` gives →, `\R` gives ℝ, `\<` gives ⟨. `tab` picks
a suggestion.

## Stars and files

**Stars.** Three without help, two with a hint, one after reading the solution. Start
over with `ctrl+r` and solve it unaided to win them back.

**Your files.** Answers live in `packs/*/workspace/`, progress in `save/voyage.json`.
Git ignores both. The game notices when another editor changes a file, and asks you if
both sides changed.

## In the browser

**[Play in the browser](https://nez0b.github.io/lean-tui-game/)**: 214 of the 348 missions, no
install and no login. It needs a recent Chrome, Edge or Firefox on a computer, and about 60 MB
at the first visit. Lean runs inside the page, and your progress stays in that browser; the
*Export* button saves it as a file. The other 134 missions need Mathlib, so they are only in
the full game above.

### Or on a machine at GitHub

[![Open in GitHub Codespaces](https://github.com/codespaces/badge.svg)](https://codespaces.new/nez0b/lean-tui-game)

This button lends you a computer for the terminal game: a small machine of your own at GitHub, shown as VS Code in a browser tab. You need a GitHub
account, and about 60 hours a month are free.

1. Press the button and create the codespace. The first start takes about 4 minutes.
2. Type `voyage` in the terminal.
3. When you are done, stop it at [github.com/codespaces](https://github.com/codespaces). It also
   stops by itself after 30 idle minutes. Your files should still be there next time (GitHub
   keeps them; we have not tested it with this game).

This is for the four galaxies without Mathlib (214 missions). The other two do not run on the
free 2-core machine; play them on your own computer.
[docs/browser-play.md](docs/browser-play.md) has the costs and the other ways.

## Two places meant for you

Both work as they are; both are a matter of taste.

- `XPFor` in `internal/game/scoring.go`: how stars, bosses and streaks turn into points.
- `UnitUnlocked` in `internal/game/unlock.go`: how much opens the next planet, and
  whether bosses are gates.

## Working on it

| | |
|---|---|
| `docs/architecture.md` | how the parts fit together, and how to test them |
| `docs/content-formats.md` | adding missions, pictures, cards and story |
| `docs/browser-play.md` | the browser version, codespaces, and other ways |
| `scripts/sync-upstream` | what changed in the original courses since the copy here |
| `findings.md`, `progress.md`, `TODOs.md` | the project's log |

## Credits

This game stands on other people's work.

- **[leanlings](https://github.com/SamuelSchlesinger/leanlings)** by Samuel Schlesinger is where
  it started. The first four galaxies are an unchanged copy of its courses, and the idea of
  small files with a `sorry` to replace comes from there. (Leanlings, in turn, follows
  [rustlings](https://github.com/rust-lang/rustlings).) MIT.
- **[Natural Number Game](https://github.com/leanprover-community/NNG4)** by Kevin Buzzard,
  Mohammad Pedramfar and others. The second galaxy is leanlings' version of it. Apache-2.0.
- **[Berkeley CS 294-268](https://ucb-lean-course-sp26.github.io)**, "Proving TCS and Math
  Theorems in Lean", Spring 2026, by Venkatesan Guruswami, Pritish Kamath and Shilun (Allan) Li.
  The fifth galaxy is made from its lectures and problem sets. MIT.
- **[Final projects of that course](https://github.com/ucb-lean-course-sp26/final-projects).** Two
  minimax missions build on ideas of Karim Abdel Sadek and Mark Bedaywi. Apache-2.0.
- **[Mathlib](https://github.com/leanprover-community/mathlib4)**,
  **[CSLib](https://github.com/leanprover/cslib)** (`TimeM`, by Sorrachai Yingchareonthawornhcai
  and Eric Wieser) and the symbol table of
  **[vscode-lean4](https://github.com/leanprover/vscode-lean4)**. Apache-2.0.
- **[QED64](https://github.com/FawadHa1der/QED64)** by its authors runs Lean 4 inside a browser tab,
  and **[xterm.js](https://xtermjs.org)** draws the terminal there. Both MIT. The browser version
  stands on them.
- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** by Charm draws the screen. MIT.

None of them took part in this game or endorses it, and its mistakes are not theirs. Commits and
licence files are listed in [THIRD_PARTY/README.md](THIRD_PARTY/README.md).

## Licence

[MIT](LICENSE) for what is new here. Material from the projects above keeps its own licence.
