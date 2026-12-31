# How it works

```
 keys, mouse, clock
        │
        ▼
 ┌─ internal/app ───────────────────────────────┐      ┌─ internal/engine ─────────┐
 │ App: a stack of screens                      │ text │ keeps one Lean server     │
 │   title › galaxy › system › mission › popup  ├─────►│ alive, for the pack in use│
 │ each screen: Update(message), Draw(canvas)   │◄─────┤ sends goals, errors and   │
 └──┬──────────┬──────────┬──────────┬──────────┘ goals│ traces back as messages   │
    │          │          │          │                 └──┬────────────────────────┘
    ▼          ▼          ▼          ▼                    ▼
  tui        editor      game      content             internal/lean
  canvas,    buffer,     stars,    story, pictures,    server client, checker,
  colours,   undo, \to,  locks,    cards, error        goal parser, tracer,
  zones      colouring   save      notes (embedded)    memory guard
                           ▲
                           │
                       curriculum ◄── packs/core, packs/tcs (manifest.json)
```

- **`cmd/voyage`** starts everything. `cmd/verify` runs the game's checker over the
  courses, `cmd/contentlint` checks stories and pictures, `cmd/capture` records the
  goals on the tactic cards, `cmd/gallery` draws the art on one page.
- **A page** draws to a canvas of cells and registers clickable zones by name. The same
  names serve the mouse, the key bar and the tests.
- **Animation** is a function of the time, never of a counter, so tests can freeze it.

## Checking an answer

`internal/lean/check.go` follows the three phases of leanlings' own runner:

```
 1  the file alone              errors?  a sorry left?
 2  file + hidden checks        are the statements unchanged? do the tests pass?
                                which axioms does the proof rest on?
 3  programs only               run it and compare what it prints
```

It is stricter than leanlings in one point: a proof may only rest on Lean's three
standard axioms, or on those the course itself postulates (the Number Game has six). So
`axiom cheat : False` and `native_decide` do not pass.

## Two versions of Lean

`packs/core` uses Lean 4.30 without Mathlib, `packs/tcs` Lean 4.28 with it. The engine
runs one server at a time and switches when you change galaxies. Loading Mathlib takes
seconds, so the server starts when you highlight a mission on the map. Each Lean process
has a memory limit and a time limit; a server that grows too big is restarted.

The limit is 6000 MB for a check and twice that for the server. `VOYAGE_LEAN_MB` changes
it; 3500 suits a computer with 8 GB. Less than about 3000 breaks the Mathlib missions: each
Lean process shows 2.9 GB, though all but 0.5 GB is Mathlib's files, shared between them.

## Your files

A mission is copied to `packs/<pack>/workspace/` when it is first opened. `paper.go`
remembers what was on disk at the last look. If only the disk changed, the game takes
the new version; if both changed, it asks.

## In a codespace

`.devcontainer/` prepares a GitHub codespace: Lean's version manager, the game, and the
courses without Mathlib. `docs/browser-play.md` has the reasons and the other ways.

## The browser version

The same game, compiled to WebAssembly, for the 214 missions without Mathlib. Everything for it
is in `web/`, `cmd/voyage-web`, `internal/lean/process_js.go` and `scripts/build-web.sh`.

```
 ┌─ browser tab ─────────────────────────────────────────────────┐
 │ web/src/screen.ts        the game (Go)       web/src/files.ts │
 │ xterm.js  ◄── screen ──  cmd/voyage-web ──►  fs calls:        │
 │           ─── keys ───►        │             courses: memory  │
 │                                │             save, answers:   │
 │                                ▼             localStorage     │
 │ web/src/lean.ts   ◄─ messages ─ internal/lean/process_js.go   │
 │ QED64: Lean 4.37 in a worker                                  │
 └───────────────────────────────────────────────────────────────┘
```

- **One Lean for goals and checks.** `process_js.go` lends it to a check and then gives the
  player's text back. The rules for a verdict are the shared ones in `check.go`.
- **Course files are placed above the player's text**, because there are no compiled ones. Their
  proofs are left out (`web/helpers`): each theorem is an axiom with the same statement, and those
  names do not count as cheating. Line numbers are shifted back.
- **The helpers are one big command.** Lean nests every command of a file one level deeper, and
  about 200 fill the browser's stack. A small macro runs them in a loop instead.
- **When Lean runs out of stack or stops**, `recoverFrom` in `recovery.go` says whether to try
  again, restart Lean or give up.
- **`web/src/isolate-sw.js`** adds the headers that shared memory needs, which GitHub Pages does
  not send. It also removes the note that a file is packed, because QED64 refuses such files.

## Tests

```
go vet ./... && go test -race ./...            about a minute; needs both packs built
go test ./internal/app -run TestScreens        every page at 80, 120 and 200 columns,
                                               against internal/app/testdata/screens
go test ./internal/app -run TestScreens -update        accept the new look, then git diff
scripts/terminal_test.sh /tmp/some-new-folder  the built game in a real terminal (tmux)
scripts/shots.sh /tmp/shots                    pictures of every page, to look through
go run ./cmd/verify [course[/unit]]            every template fails, every solution passes
go run ./cmd/contentlint -complete             stories, pictures, cards, error notes
go run ./cmd/capture -check                    cards still show what Lean says
WEB_TAGS=webtest scripts/build-web.sh, then scripts/web_test.py URL    the browser version
python3 scripts/tcs_pack.py contracts --check  statements of the Mathlib missions
```

Tests never touch your save: they play in a temporary copy.
