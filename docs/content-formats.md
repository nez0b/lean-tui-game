# Content formats

Everything the player reads or solves is a data file. Two commands check it all:

```
go run ./cmd/contentlint [-only TEXT] [-complete]      pictures, story, cards, errors
python3 scripts/tcs_pack.py contracts|validate|export  Mathlib missions (run `lake build` in packs/tcs first)
```

## Voice

The co-pilot is a small robot called **QED**: dry, warm, brief, never gushing. It
calls the player "Captain" now and then, not every line. Prefix spoken lines with
`QED: ` and ship's log lines with `LOG: `. Say something true about the Lean idea
in the unit; avoid filler space talk. Plain words, short sentences. No em dashes,
no emoji. The player is a TCS researcher who is new to Lean: strong on maths, new
to syntax.

## Story: `content/story/<course>.json`

`galaxy` (name, tagline, palette), `opening` and `ending` (2 to 6 lines), and
`units`, keyed by the unit id in the manifest. Each unit has a readable `title`
(28 columns at most), a `planet` name (14 at most, unique in the course), a
`biome`, `arrive` (2 to 4 lines) and `clear` (1 to 3 lines). Lines hold at most
170 columns.

Palettes: cyan violet amber green rose ice.
Biomes: ocean desert lava ice gas jungle crystal ringed storm moonrock.

## Diagrams: `content/diagrams/<course>/<unit>.txt`

At least one per unit; extra ones are `<unit>~2.txt`. One to eight frames that the
player steps through, like a flip book. Keep unchanged parts in the same place
from frame to frame, so that only the idea moves.

```
title: What the picture shows
paint: good = hp h; accent = f g; goal = ⊢; warn = sorry
=== Caption: one or two plain sentences (132 columns at most)
  picture, at most 68 columns wide and 15 lines tall
=== Caption of the next frame
  ...
```

`paint` colours whole words. Roles: good bad warn accent accent2 goal dim star.
Use box drawing, blocks, arrows and Lean symbols. No emoji and nothing two cells
wide. The linter follows every box edge and reports corners that do not connect.
Show the idea itself (what changes, and why), not decoration.

## Tactic cards: `content/cards/cards.json`

`id`, `name`, `family`, `pack` (`core`: Lean 4.30 without Mathlib, `tcs`: with
Mathlib), `tagline` (72 columns), `use` (when to reach for it), `shape` (a before
and after sketch, at most 34 columns by 9 lines), `pitfalls`, `related` (card ids)
and `source`: a complete Lean file with one short proof, one tactic per line.
Goal pictures are captured from Lean by `cmd/capture`; never type them by hand.

## Error notes: `content/errors.json`

Ordered from most to least specific. `match` is a Go regular expression for the
Lean message. `plain` says what went wrong in ordinary words, `picture` shows it
(60 columns by 8 lines), `try` lists concrete next steps, and `sample` is a Lean
file that really produces the message.

## Mathlib missions: `packs/tcs/courses/<course>/`

`course.json` lists the units and missions in order. Each mission `U/name` is:

| File | What it is |
|---|---|
| `exercises/U/name.lean` | What the player sees: a lesson comment, then a template with `sorry`. It must compile apart from the `sorry`s. |
| `solutions/U/name.lean` | The same file, finished. No `sorry`, no `native_decide`, only the standard axioms. A module, so later missions can import it. |
| `contracts/U/name.lean` | Generated. Pins the theorem statements. |
| `tests/U/name.lean` | Optional `#guard` or `example` checks, for missions that ask for a definition. |
| `units/U.md` | The unit's guide: one page, with worked examples. |

Mission fields: `name`, `title`, `hint` (a nudge), `moreHint` (nearly the answer),
and optionally `boss`, `optional`, `ungraded`, `unofficial` (the reference proof is
ours, not the course's), `deps` (missions this proof uses, for the blueprint),
`credit`, `expectedOutput`, `noContract`, `templateErrors`.

Rules for a good mission:

- One idea. Ten lines of proof at most for ordinary missions, twenty for a boss.
  If it needs more, split it, or leave the routine part filled in.
- Start with a comment `/- # Title` that explains the maths in plain words, shows
  a small picture if it helps, lists the lemmas needed with their types, and ends
  with a `TODO:`. Imports come first, before the comment.
- Never assume the key inequality. If a hypothesis stands in for something the
  player has proved or will prove, say so in the comment.
- Import `Voyage.Prelude` or specific Mathlib files, never all of Mathlib.
- `courses/optimization/exercises/Regret/ogd_step.lean` is the model.
