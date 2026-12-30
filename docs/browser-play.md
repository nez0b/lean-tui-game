# Playing in a browser

Researched in December 2026. Prices and limits change; the links lead to the current ones.

## Why it is not just a web page

The game is a program that starts other programs. For every check it runs Lean, and it keeps
a Lean server open for the live goals. With Mathlib that takes 3 to 4 GB of memory and about
13 GB of disk. So there has to be a real computer behind the browser tab.

It also has to be a computer *per player*. Lean code can run any program (`#eval` is enough),
`ctrl+e` opens an editor that can start a shell, and there is one save file per copy of the
game. Two strangers on one machine could read and break each other's things.

```
 what the player sees        what has to exist somewhere

 ┌─ browser tab ─┐           ┌─ a computer for this player ───────────┐
 │  a terminal   │ ◄───────► │  bin/voyage ──► Lean server (goals)    │
 │  in the page  │   keys,   │      │     └──► Lean (each check)      │
 └───────────────┘   screen  │      └──► save/voyage.json, answers    │
                             └────────────────────────────────────────┘
```

## The routes

| Route | Costs the owner | Costs the player | Verdict |
|---|---|---|---|
| **GitHub Codespaces** | nothing | a GitHub login; about 60 free hours a month | **set up in `.devcontainer/`** |
| A container per visitor, for example Cloudflare | $5 a month and about $0.08 to $0.22 per hour played (own estimate) | nothing, no login | the way to a public site |
| A Hugging Face Space | $9 a month | nothing | no: visitors share one container |
| A web terminal on your own computer | nothing | nothing | for yourself only |
| Lean compiled to WebAssembly | hosting of files | a large first download | a real port, see below |

### GitHub Codespaces

GitHub starts a small Linux machine from this repository and shows it as VS Code in the
browser. It belongs to the player: their login, their quota, their save.

- **Free use:** 120 core-hours a month, so 60 hours on the 2-core machine, and 15 GB-months
  of storage. After that a 2-core machine costs $0.18 an hour, and only if the player has
  given GitHub a way to pay. Otherwise it simply stops.
  ([billing](https://docs.github.com/en/billing/concepts/product-billing/github-codespaces))
- **The machine:** 2 cores, 8 GB of memory, 32 GB of disk.
- **The first start takes about 4 minutes:** 1.5 to download the image, the rest to fetch Lean
  and build.
- **What is ready at the start:** the 214 missions without Mathlib. `scripts/setup.sh` adds
  the other 134. That brings the codespace to about 13 GB, so keeping it for a month uses up
  nearly all of the free 15 GB-months. Without Mathlib it is about 3 GB.
- **Stop it when you are done** (*Codespaces: Stop Current Codespace*, or
  [github.com/codespaces](https://github.com/codespaces)). It also stops by itself after 30
  idle minutes. The save stays until the codespace is deleted, which GitHub does after 30
  days without use.

These parts of the setup are there for the browser:

| Setting | Why |
|---|---|
| `terminal.integrated.sendKeybindingsToShell` | VS Code would keep `ctrl+p`, `ctrl+e`, `F1` and others for itself |
| `terminal.integrated.minimumContrastRatio` | VS Code would change the game's colours |
| `workbench.panel.opensMaximized`, `terminal.integrated.defaultLocation`, `workbench.secondarySideBar.defaultVisibility` | the game gets most of the page, not a strip at the bottom |
| a small image with Go (`devcontainers/go`) | GitHub's default image took 8 minutes to download and left no room for Lean on the 32 GB disk |
| `VOYAGE_LEAN_MB=3500` | the usual limit, 6000, is meant for bigger machines |

No setting can free a key that the browser itself keeps. On Windows and Linux `ctrl+n` opens
a new window, which is why `F8` also jumps to the next `sorry`. `ctrl+w` closes the tab: do
not use it to delete a word.

### A container per visitor

This is what a page with a *Play* button and no login would need. Cloudflare is one example:
its [containers](https://developers.cloudflare.com/containers/pricing/) start on demand, sleep
when nobody plays and are billed by the second. The game would run in one of them behind a web
terminal such as [ttyd](https://github.com/tsl0922/ttyd) or
[sip](https://github.com/Gaurav-Gosain/sip).

Still to be built for it:

- one container for each visitor, and a limit on how many at once;
- a place for saves, because the container's disk is gone after it sleeps;
- protection against people who use the free machine for something else: no network from
  inside, a time limit, a check against bots;
- an image of about 13 GB with both Lean versions and Mathlib, or a small one with the first
  four galaxies only.

The missions import only 1.7 GB of Mathlib's files. The Lab imports all of Mathlib, so a
trimmed image would have to leave the Lab out.

### A web terminal on your own computer

`ttyd -W -i lo bin/voyage` shows the game at `http://127.0.0.1:7681`, for this computer only.
(Tried on Linux. On a Mac the network name should be `lo0` instead of `lo`.) That is fine for
yourself. Do not open it to the internet: whoever can reach it can run programs as you.

### WebAssembly

Lean itself can be compiled to run inside the browser. Then there would be no server, no cost
and nothing to protect. Two projects show it working:
[lean4-wasm-in-browser](https://github.com/cauli/lean4-wasm-in-browser) and
[lean-init-ide](https://github.com/Qedium/lean-init-ide), which even has an experimental
version with all of Mathlib. Bubble Tea, the library that draws this game, can be compiled for
the browser too.

What stands in the way:

- The builds are unofficial and use Lean 4.33 to 4.37. This game is fixed to 4.28 and 4.30, so
  every mission would have to be checked again, and some repaired.
- The game starts Lean as a separate program in three places (goals, checks, running a
  program's output). A web page cannot do that; those parts would have to be rewritten.
- The first visit downloads about 100 MB without Mathlib, and far more with it.
- The host must send special headers (COOP and COEP), which GitHub Pages does not offer.

The first four galaxies are the natural first step, since they need no Mathlib.
