# TODOs

Things left out or worth doing later.

**Content**
- Hedge as mirror descent with entropy (bonus, not in v1; needs strong convexity of the entropy).
- The course theorems listed under "Left out" in `findings.md`.

**Looks** (small, known)
- 120 columns: some names are cut in the minimax blueprint and on the Berkeley map. The panel shows the full name of the selected one.
- 80 columns: a message in the corner can cover the top edge of the reward box.

**Project**
- A public page on GitHub Pages, with Lean inside the browser. Possible; the steps are in `docs/browser-play.md`. Order: the 214 missions without Mathlib, then a Mathlib part made for this game and repairs for 31 missions.
- A smaller Mathlib download for `scripts/setup.sh`: `lake exe cache get` with only the files the missions need (37%). The Lab, which imports all of Mathlib, needs an answer first.
- Codespace: check that the save survives a stop and a restart.
- Automatic tests on GitHub for every push.
- Prebuilt codespaces: a faster first start, but they use the owner's storage.
- Try a Linux computer with an Intel or AMD processor and Mathlib; so far only ARM was tried.
