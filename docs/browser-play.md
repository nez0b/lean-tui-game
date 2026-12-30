# Playing in a browser

Researched in December 2026. Prices and limits change; the links lead to the current ones.

## Why the game needs a computer today

The game is a program that starts other programs. For every check it runs Lean, and it keeps
a Lean server open for the live goals. With Mathlib that takes 3 to 4 GB of memory and about
13 GB of disk. So as it is now, there has to be a real computer behind the browser tab.
(Lean can also run inside the tab: see
[A real web page](#a-real-web-page-github-pages-no-server).)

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
| A container per visitor, for example Cloudflare | $5 a month and about $0.08 to $0.22 per hour played (own estimate) | nothing, no login | works for everything, but costs money and care |
| A Hugging Face Space | $9 a month | nothing | no: visitors share one container |
| A web terminal on your own computer | nothing | nothing | for yourself only |
| **GitHub Pages, with Lean inside the browser** | nothing | about 60 MB at the first visit, far more with Mathlib | **possible, not built yet**; the best way to a public page |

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
- **What is ready at the start:** the 214 missions without Mathlib, all checked on such a
  machine. The codespace then holds about 5 GB, of the free 15 GB-months.
- **Mathlib is not usable on the 2-core machine.** It installs, but in two tries one file was
  still not checked after 25 seconds, and Lean had read 8.5 GB from the disk by then. The same
  files seem to be read again and again, because 8 GB of memory is too little there. A container
  with 8 GB on an ordinary disk had no such trouble. The 4-core machine (16 GB) was not tried.
- **Not tested:** whether the save is still there after a stop and a restart (GitHub says files
  stay), and a brand-new codespace with the final settings.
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

## A real web page: GitHub Pages, no server

**Yes, this is possible.** Lean itself can run inside the browser tab, as WebAssembly. Then
there is no server, no login, no cost and nothing to protect. It is not built yet; what follows
is what was measured on 2026-12-30.

```
 GitHub Pages (only files)          the player's browser tab

 ┌──────────────────────┐          ┌──────────────────────────────────────┐
 │ the game     3 MB    │ ───────► │ the game ──► a terminal in the page  │
 │ courses      1 MB    │  once,   │    │                                 │
 │ Lean        53 MB    │  then    │    └──► Lean (WebAssembly): goals,   │
 │ Mathlib part,        │  cached  │         checks                       │
 │   only when needed   │          │                                      │
 └──────────────────────┘          │ browser storage: save, answers       │
                                   └──────────────────────────────────────┘
```

### Do the missions work there?

The reference solutions were run in Chrome 146 (an older version; 159 is current) on the public page of
[QED64](https://github.com/FawadHa1der/QED64) (MIT licence, Lean 4.37). Nothing in them was
changed, although this game uses Lean 4.28 and 4.30.

| | Pass in the browser | What fails |
|---|---|---|
| 214 missions without Mathlib | **213** | `Real/add_laws` runs out of stack |
| 134 missions with Mathlib | **103** (83 with QED64's small Mathlib, 20 more with all of it) | 31, from about 8 causes |

- **Fast enough:** half of the checks took under 0.5 seconds with the small Mathlib. A wrong
  proof was rejected.
- **The 31 failures** are mostly lemmas whose name or arguments changed in newer Mathlib versions. One lemma,
  `inner_gradient_left`, explains 17 of them, and one moved file explains 4. The last galaxy is
  hit hardest: 18 of its 44 missions pass.
- **Stack is the weak spot.** A browser gives Lean far less room for deeply nested work. In a
  tab that kept checking one mission after another, only 101 of 149 passed at the first try; all
  but one of the others passed on a retry or after a restart of Lean. A web version has to
  restart Lean by itself when this happens.
- **How the core missions were tested:** each file was pasted together with the course files it
  needs, with the proofs in those helper files replaced by `sorry` (not in the first course,
  which ran in full). This stands in for helper files that a real version would ship compiled.

### Saves

The page can keep the save and the answers in the browser. They are small. The limits:

- They belong to one browser on one computer, and are gone when the player clears site data.
  So there should be *export* and *import*.
- All pages under `nez0b.github.io` share one storage. The names need a prefix.

### How much of Mathlib is needed?

**No, the game does not need the full Mathlib.** Its missions need 2,849 of 7,648 files (37%),
counting everything their imports pull in: 2.2 GB on disk instead of 5.4.

| | Files | On disk | Packed |
|---|---|---|---|
| All of Mathlib | 7,648 | 5.4 GB | not measured |
| What the missions need | 2,849 | 2.2 GB | 600 MB with everything kept, perhaps 200 MB with only the main files (not tried) |
| The same without the catch-all `Mathlib.Tactic` | 2,231 | 1.7 GB | 490 MB with everything kept |
| QED64's ready-made part | 2,462 of 8,712 | 1.2 GB in its own format | 326 MB |
| QED64's version of all of Mathlib | 8,712 | 2.3 GB in its own format | 664 MB |

(Rows 1 to 3: this game's Mathlib, for Lean 4.28; "packed" includes the small packages Mathlib
depends on. QED64 uses a newer, larger Mathlib.)

- QED64's part does not fit this game: it lacks gradients, strong convexity, Hamming distance,
  finite fields and graph colouring. A part made for this game is needed, and would be of
  similar size.
- A smaller part saves download and disk. It saves little memory in a check, because Lean
  loads only what a file imports anyway.
- The Lab imports all of Mathlib. With a part it would have to import less.
- **On your own computer** the same idea works: `lake exe cache get` accepts a list of files and
  fetches only those and what they import. Not tried here yet.

### The limits of GitHub Pages

| Limit | Without Mathlib | With a Mathlib part |
|---|---|---|
| Site up to 1 GB | about 60 MB | about 500 MB (estimate); all of Mathlib is close to the limit |
| About 100 GB of traffic a month | roughly 1,600 first visits | roughly 250 first visits |
| 100 MB per file | cut files into pieces, as QED64 does | same |
| No special headers (COOP, COEP) | a small script in the page can add them | same |
| Memory in the player's tab | not measured | about 2.5 GB, 3.8 GB with all of Mathlib |

The 60 MB are for QED64's build, the one tested here: 22 MB for Lean if it is packed (gzip),
31 MB for its core library, 4 MB for the game. QED64's own site sends Lean unpacked, which
makes it 150 MB.

Lean with threads, as in QED64, needs those two headers. The workaround is
[coi-serviceworker](https://github.com/gzuidhof/coi-serviceworker); on
[a GitHub Pages site that uses it](https://tomayac.github.io/blogccasion-demos/coi-serviceworker/)
Chrome 146 did allow the shared memory that QED64 needs. The page reloads itself once for this. QED64 itself has not been tried on
GitHub Pages, and its documents advise against it. It needs Chrome or Edge 133, or Firefox 134;
Safari cannot run it.

### Other builds of Lean for the browser

| Build | Good | Not so good |
|---|---|---|
| [QED64](https://github.com/FawadHa1der/QED64) | live goals, made to be built into other pages, MIT | needs the headers, no Safari |
| [xeus-lean](https://github.com/Verilean/xeus-lean) | already on GitHub Pages, and has our Lean 4.28 with all of Mathlib | small proofs without Mathlib work; with all of Mathlib loaded, our first check was not done after 3 minutes, with the tab at 11 GB. It can also load parts of Mathlib; not tried |
| [browser-lean](https://github.com/live-codes/browser-lean) | 47 MB by its own numbers, no headers needed | licence unclear; not tried with our missions |
| [lean4-wasm-in-browser](https://github.com/cauli/lean4-wasm-in-browser) | runs the Natural Number Game without a server | not tried with our missions |

### What has to be built

1. **The game in the browser.** It already compiles (11 MB, 2.9 MB packed) after one small
   change. It has not been run there yet.
2. **Files.** About 26 places in 8 files read or write the disk. They need a layer that uses
   browser storage instead.
3. **Lean.** The game starts Lean as a separate program in three places: goals, checks and
   program output. In the browser it has to talk to the Lean in the page.
4. **The screen.** A terminal in the page, for example [xterm.js](https://xtermjs.org).
5. **Later, for Mathlib:** a part of Mathlib made for this game, and repairs for the 31 missions.

**Recommendation:** first the 214 missions without Mathlib. They are a small download and all
but one work today. Mathlib comes after that, if the first version is pleasant to play.
