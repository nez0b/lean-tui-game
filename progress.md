# Progress

| Milestone | State |
|---|---|
| 1 Foundations | done: both packs build, versions settled, formats and checks in place |
| 2 Mission core | done: Lean server client, three-phase checker, editor, goal pane |
| 3 Game shell | done: maps, missions, stars, locks, save, codex, hints, solutions, settings |
| 4 Visual engine | done: cards, moving pictures, replay, error notes, blueprints, four themes, plain ASCII |
| 5 leanlings visuals and story | done: 56 units, 214 missions |
| 6 Berkeley galaxy | done: 11 units, 90 missions |
| 7 Endgame galaxy and Lab | done: 5 units, 44 missions |
| 8 Polish | done: tests, visual review, a hand-played session, docs, images |
| 9 Publishing | pushed to GitHub on 2026-12-30 with README, credits and licence; works on Linux (ARM); works in a GitHub codespace, without Mathlib |
| 10 Browser version, 214 missions without Mathlib | done on 2026-12-31: https://nez0b.github.io/lean-tui-game/ |

348 missions in all, 33 of them bosses. 105 pictures, 44 tactic cards, 36 error notes.

## Last full check (2026-12-30)

| Check | Result |
|---|---|
| Every template fails, every solution passes (`cmd/verify`), with a memory limit of 3500 MB | 348 missions, 0 problems |
| Statements of the Mathlib missions unchanged and provable | 0 problems |
| `go vet`, `go test -race ./...` with real Lean | pass |
| Built game in a real terminal, launch to quit (`terminal_test.sh`) | pass |
| Stories, pictures, cards, error notes | 0 problems |
| Setup from a fresh clone, macOS and Linux | works |
| Linux (Ubuntu 24.04, ARM, 4 cores, 8 GB, in a container): tests, real terminal, the 134 Mathlib missions | pass |
| Web version of VS Code with the codespace's settings: keys, two missions solved, one of them with Mathlib | works |
| GitHub codespace (2 cores, 8 GB, x86): the 214 missions without Mathlib, Go tests, all keys pressed by hand | pass |
| The same with Mathlib | not usable, too little memory |
| Save after a codespace restart; a new codespace with the final settings | not tested |
| Solutions inside a browser tab (QED64, Chrome 146) | 213 of 214 without Mathlib, 103 of 134 with |
| Played by hand | Planet Sorry, `PSet3/debts_paid`, von Neumann's theorem |

## Browser version (2026-12-31)

| Check | Result |
|---|---|
| 214 solutions, 214 starting files, 214 wrong files and the cheats, in Chrome 146 | 0 problems |
| The full game after the change: all 348 missions with normal Lean, Go tests, real terminal | 0 problems |
| Build from a fresh clone; the full game builds without Node | works |
| Public page: two missions by keys and mouse, reopening, export, import, full storage, second tab | works |
| Firefox; keys pressed by hand | not tried yet |
