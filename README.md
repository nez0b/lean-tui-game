# Lean Voyage

A terminal game for learning Lean 4. It starts at `"Hello, Lean!"` and ends with you
proving regret bounds, convergence rates and von Neumann's minimax theorem.

One command opens it. Lessons, exercises, hints, solutions, guides and pictures are all
reached from menus, by keyboard or mouse. There is nothing else to type.

![The star map](docs/images/galaxy.png)

## Start

```
scripts/setup.sh       # once: builds the game and both course packs
bin/voyage             # play
```

You need [Go](https://go.dev) and [elan](https://lean-lang.org/install) (Lean's version
manager). Made and tested on macOS; Linux should work but is untested. Setup downloads Mathlib,
about 8 GB on disk; `scripts/setup.sh core` skips it, and the first four galaxies work
without it. To start the game from anywhere, link it into your path:
`ln -s "$PWD/bin/voyage" /usr/local/bin/voyage`.

A window of 120 × 36 or more shows lesson, editor and goal side by side. The smallest
size is 76 × 22.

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

## A mission

![A mission](docs/images/mission.png)

You write Lean on the left and see what is left to prove on the right, live. When
`ctrl+s` finds no `sorry`, no error and no changed statement, the moon lights up.

| Key | | Key | |
|---|---|---|---|
| `ctrl+s` | check | `ctrl+n` | jump to the next `sorry` |
| `F1` | hint | `ctrl+e` | open in nvim (or `$VISUAL`, `$EDITOR`) |
| `F2` | tactic cards | `ctrl+r` | start over |
| `F3` | replay your proof step by step | `ctrl+l` | show the whole file |
| `F4` | solution | `ctrl+p` | go anywhere, search everything |
| `F5` | next pane; the lesson widens while you read it | `esc` | back to the map |
| `F6` / `F7` | guide / moving pictures | `?` | help (outside the editor) |

Symbols are typed as in VS Code: `\to` gives →, `\R` gives ℝ, `\<` gives ⟨. `tab` picks
a suggestion.

**Stars.** Three without help, two with a hint, one after reading the solution. Start
over with `ctrl+r` and solve it unaided to win them back.

**Your files.** Answers live in `packs/*/workspace/`, progress in `save/voyage.json`.
Git ignores both. The game notices when another editor changes a file, and asks you if
both sides changed.

## Visual aids

- **Tactic cards:** what `intro`, `rw`, `induction`, `gcongr` and 40 others do to a goal.
- **Pictures:** at least one small flip book for each planet.
- **Replay:** any proof, one line at a time, with the goals Lean reports.
- **Error notes:** Lean's messages in plain words, with things to try.
- **Blueprints:** the lemmas behind each big theorem, lighting up as you prove them.
- **Lab:** a blank page with Mathlib and live goals, for theorems of your own.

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
| `scripts/sync-upstream` | what changed in the original courses since the copy here |
| `findings.md`, `progress.md`, `TODOs.md` | the project's log |

## Credits

The first four courses are an unchanged copy of
[leanlings](https://github.com/SamuelSchlesinger/leanlings) by Samuel Schlesinger (MIT),
which includes a port of the
[Natural Number Game](https://github.com/leanprover-community/NNG4) (Apache-2.0). The
Berkeley galaxy is made from the
[CS 294-268 course material](https://ucb-lean-course-sp26.github.io) (MIT). Commits and
licences are listed in `THIRD_PARTY/README.md`.
