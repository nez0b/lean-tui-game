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

348 missions in all, 33 of them bosses. 105 pictures, 44 tactic cards, 36 error notes.

## Last full check (2026-12-29)

| Check | Result |
|---|---|
| Every template fails, every solution passes (`cmd/verify`) | 348 missions, 0 problems |
| Statements of the Mathlib missions unchanged and provable | 0 problems |
| `go vet`, `go test -race ./...` with real Lean | pass |
| Built game in a real terminal, launch to quit (`terminal_test.sh`) | pass |
| Stories, pictures, cards, error notes | 0 problems |
| Setup from a fresh clone | works |
| Played by hand | Planet Sorry, `PSet3/debts_paid`, von Neumann's theorem |
