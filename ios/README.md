# Lean Voyage — iOS spike (offline Lean 4.30.0)

Private SwiftUI app that embeds Lean’s elaborator **in-process** (no `lean` subprocess, no JIT)
and checks the **core** pack only (`packs/core`: 4 courses, 56 planets, 214 missions, no Mathlib).
TCS / Mathlib stay in the repo for desktop and are not bundled.

Prior art studied: [paulcadman/lean-ios](https://github.com/paulcadman/lean-ios),
[Leaner](https://www.unchartedintelligence.ai/blog/leaner),
[Dan Romik leanopt](https://danromik.com/resources/papers/leanopt.pdf)
([`danromik/lean-optimizations`](https://github.com/danromik/lean-optimizations)).
Lean `v4.30.0` is patched for `USE_LIBUV=OFF` (`patches/0001-use-libuv-ios.patch`), olean
mmap stats + Apple address-space reservation (`patches/0002-olean-mmap-reserve-stats.patch`),
and built with `USE_GMP=ON` so host release oleans load.

## Result (Simulator, iPhone 27.2, arm64)

Automated harness (`BATCH=8`, relaunch per batch):

| Check | Result |
|------|--------|
| Reference solutions | **214 / 214 passed** |
| Untouched templates | **214 / 214 failed** (expected) |
| Program missions (`intro/15_io/io1`, `io2`) | passed via in-process `#eval main` |

Sizes (full Init + voyage oleans shipped unpacked in the `.app`):

| Artifact | Bytes | Human |
|----------|------:|------|
| Simulator app bundle | 546,339,244 | 521 MiB |
| Installed Simulator container | — | 526M (`du`) |
| Simulator Mach-O `LeanVoyage` | 157,317,488 | 150 MiB |
| Device Mach-O `LeanVoyage` (iphoneos arm64, compile-only) | 161,604,288 | 154 MiB |
| `lib/lean` (Init, 4 artifact kinds, 590 modules) | 378,190,264 | 361 MiB |
| `lib/voyage` (packs/core) | 9,474,960 | 9.0 MiB |
| `lean-lib.tar.xz` | 84,864,440 | 81 MiB |
| `libleanrt.a` (Simulator) | — | 542 KiB |

The reduced Init *root* (`slim-init/SlimInit.lean`) still **loads all of Init**: `lean --deps`
on that file lists 17 direct imports, but the transitive closure is **590 modules / 378.2 MB**,
identical to full Init. Copying only those 17 modules (~20 MB) fails every mission immediately.
Linux’s “~304 MB / ~20 MB xz” is in the same ballpark as this 378 MB / 81 MB xz tree; the
difference is measurement (loaded subset vs on-disk four-artifact Init, xz settings).

### Default runtime (import-once)

`VoyageCheck` defaults to a **single-slot shared Environment** keyed by the mission’s import
header (Leaner-style): re-checks with the same imports reuse one leaked env and elaborate only
the body via `Lean.Elab.IO.processCommands`. Cold import still mmap’s Init (~1180 olean parts);
instrumentation shows **1178 fixed-address mmap successes / 2 fallbacks** on first import.

Timing (default reuse, Simulator):

- Same mission ×50 (`-testMem 50 -repeatMission`): cold **1.20 s**, warm mean **0.003 s**
- Intro sweep ×50 (shared `Init` key): cold **1.15 s**, warm mean **0.045 s**
- Batched harness (`BATCH=8`, reuse): cold ~0.35–0.45 s; warm within batch depends on whether
  the import key changed (course chain) or not

Memory (`task_info` `phys_footprint`). **Simulator is not a proxy for an iPhone 15 Pro (8 GB).**

| Moment (default reuse) | phys_footprint | peak |
|--------|---------------:|-----:|
| Before Lean init | ~13 MiB | ~14 MiB |
| Same mission after 1 / 2 / 16 / 50 checks | **81.6 / 81.6 / 81.7 / 81.7 MiB** | 81.7 MiB |
| Intro missions 1…50 (one process, shared Init) | 81.4 → **84.4 MiB** | 87.9 MiB |

Phase-1 baseline (re-import every check, `leakEnv`, no reuse) for comparison:

| Moment (`-baselineLeak`) | phys_footprint | peak | mmap success/fallback |
|--------|---------------:|-----:|----------------------:|
| After 1 check | 510 MB | 510 MB | — |
| After 2 checks | 1.38 GB | 1.38 GB | — |
| After 16 checks | **13.5 GB** | 13.5 GB | 1178 / **36582** |

Conclusion: growth was dominated by **re-import + leakEnv**. After the first import occupies
olean base addresses, later imports almost all **fall back to malloc+copy** (dirty). Import-once
keeps the successful mmaps and stays ~82 MiB for repeated checks of the same imports.
`phys_footprint` ≪ 378 MB on-disk Init ⇒ most olean pages stay **clean** when mmap succeeds.

### Ablation table (Simulator, one process, solution checks)

| Variant | after 1 | after 2 | after 16 | after 50 | peak | mmap ok/fail | cold / warm | Correct? |
|---------|--------:|--------:|---------:|---------:|-----:|-------------:|------------:|----------|
| **Default: reuse + reserve** (same mission ×N) | 81.6 MiB | 81.6 | 81.7 | 81.7 | 81.7 MiB | 1178/2 | 1.20s / 0.003s | yes |
| Reuse, intro 1…50 | 81.4 | 81.4 | 82.4 | 84.4 | 87.9 | 1178/2 | 1.15s / 0.045s | yes |
| Reuse + `LEAN_MMAP_RESERVE=0` (×16 intro) | 81.4 | 81.5 | 82.3 | — | 82.4 | 1178/2 | 1.03s / 0.025s | yes |
| Reuse + singleThread (1 worker, `Elab.async=false`) | 81.5 | 81.6 | 82.1 | — | 82.2 | 1178/2 | 1.09s / 0.021s | yes |
| Baseline leak re-import (`-baselineLeak`) | 510 MB | 1.38 GB | **13.5 GB** | — | 13.5 GB | 1178/36582 | 1.23s / 0.66s | yes |
| freeRegions on every check (`-noReuse -freeRegions`, `loadExts=false`) | crash / wrong | — | — | — | — | — | — | **no** |
| Slot replace + freeRegions between import keys | OK briefly | — | crashes ~mission 140 | — | — | high ok while alive | — | **unsafe** |
| Strip `.olean.private` (+ `.server`) | — | — | — | — | — | — | — | **all broken** |
| Bundle without private/server | lib 128–271 MiB on disk | — | — | — | — | — | — | unusable |

Notes on ablations:

1. **Import-once** is the dominant win (Leaner-style). App default.
2. **mmap vs copy**: counters in `module.cpp`; first import mostly succeeds; re-import without
   freeing prior regions falls back (PR lean4#587 behavior). Reservation helps re-mmap after a
   successful `freeRegions`, not the first Init import (already ~99.8% success).
3. **leanopt**: ported Apple **address-space reservation** + stats (`0002-…patch`). **No-touch RC**
   not ported (needs `Environment`/`object.cpp` persistent-range plumbing on 4.30.0).
4. **Skip `.private`/`.server`**: on disk private is **242 MiB** of 378 MiB Init;
   `findOLeanParts` loads every part that exists. Deleting them breaks checking (non-`module`
   files need `OLeanLevel.private`), same as Linux.
5. **`Environment.freeRegions`**: required for reclaiming leaked imports; unsafe across many
   slot swaps with `loadExts:=true` (UAF / EXC_BAD_ACCESS). Left **off** by default.
6. **Single-thread**: no meaningful footprint win vs default reuse.

Course chains (~150 distinct import headers): navigating NNG/Algebra/Analysis still imports a
new tip when the header changes; without `freeRegions` those regions stay mapped (growth when
walking the chain). Interactive re-checks of the **same** mission stay flat. Full-pack
correctness harness relaunches every 8 missions (`BATCH=8`).

### Still needed on a real iPhone 15 Pro (free Apple ID, no increased-memory entitlement)

- jetsam limit vs ~82 MiB reuse / ~0.5–3 GiB mid-chain batch peaks observed in Simulator
- whether olean mmap is charged like Simulator (`phys_footprint` vs clean file-backed pages)
- thermal / watchdog on cold import (~1 s) and long sessions
- device link already builds (`iphoneos`); not installed/run on hardware in this spike

Device target: `LeanVoyage.app` **links for `arm64-apple-ios16.0` / iphoneos** (`LC_BUILD_VERSION`
platform IOS). Not run on hardware.

## What does not work / limits

- No `lean --server` / `--json` / `--run`. Programs run by appending `#eval main`; stdout is
  captured by Lean’s `#eval` (`IO.FS.withIsolatedStreams`) and compared to `expectedOutput`.
- Cannot spawn `xz`/`tar` on device; this spike ships oleans already unpacked in the bundle.
- Dropping `.olean.private` / `.olean.server` breaks elaboration for this pack.
- `freeRegions` between many distinct import sets is not reliable with extensions loaded.
- Slim 17-module Init is not sufficient; the elaborator needs Init’s transitive oleans.
- Free Apple ID install, no increased-memory entitlement: untested on a physical phone.
- leanopt **no-touch RC** not yet ported to the 4.30.0 iOS build.

## Layout

```
ios/
  Makefile              # sim-app, device-app, measure, …
  README.md
  patches/              # USE_LIBUV iOS patch for Lean 4.30.0
  scripts/              # toolchain + content + harness
  bridge/               # VoyageCheck.lean + LeanVoyageBridge.{h,cpp}
  LeanVoyage/Sources/   # SwiftUI + TestHarness
  slim-init/            # reduced Init import root (closure = all of Init)
  vendor/lean4/         # cloned Lean sources (not committed)
  build/                # artifacts (not committed)
```

## Prerequisites

- Xcode with iOS Simulator SDK (this spike used Xcode 27.2)
- `cmake`, `xz`/`zstd`
- Elan + Lean **4.30.0** on the host (lake / packaging oleans). GMP is cross-compiled; Homebrew GMP is not required.

```bash
curl https://raw.githubusercontent.com/leanprover/elan/master/elan-init.sh -sSf | sh
elan toolchain install leanprover/lean4:v4.30.0
elan default leanprover/lean4:v4.30.0
```

## Rebuild

From repo root:

```bash
# 1) Core pack oleans (voyage libraries)
(cd packs/core && lake build)

# 2) Clone Lean 4.30.0 and apply iOS patch (once)
mkdir -p ios/vendor
git clone --depth 1 --branch v4.30.0 https://github.com/leanprover/lean4.git ios/vendor/lean4
git -C ios/vendor/lean4 apply ../../patches/0001-use-libuv-ios.patch
git -C ios/vendor/lean4 apply ../../patches/0002-olean-mmap-reserve-stats.patch

# 3) Toolchain for iphonesimulator arm64
cd ios
./scripts/build-gmp.sh          # libgmp.a for the Simulator → build/gmp-ios
./scripts/build-runtime.sh      # libleanrt / leancpp / …  (USE_GMP=ON, USE_LIBUV=OFF)
./scripts/build-stdlib.sh all   # libInit.a libStd.a libLean.a

# 4) Content + app
make content                    # missions.json + lib/lean + lib/voyage (+ xz)
make sim-app                    # LeanVoyage.app
make run-sim-app                # install + launch
```

Device target (compile only):

```bash
cd ios
IOS_SDK=iphoneos ./scripts/build-gmp.sh
IOS_SDK=iphoneos ./scripts/build-runtime.sh
IOS_SDK=iphoneos ./scripts/build-stdlib.sh all
make device-app
# → build/ios-app-arm64_apple_ios16_0/LeanVoyage.app
```

## Automated checks in the Simulator

| Args | Meaning |
|------|---------|
| `-testSmoke` | first 5 graded missions |
| `-testBatch START COUNT` | slice of the 214-mission list |
| `-testAll` | entire list in one process (prefer `BATCH` relaunch for course chains) |
| `-testMem N` | N consecutive solution checks; print footprint after 1/2/16/50 |
| `-repeatMission` | with `-testMem`, re-check mission 0 every time (interactive model) |
| `-reuse` / `-noReuse` | import-once vs re-import |
| `-freeRegions` / `-noFreeRegions` | unmap on slot replace / after non-reuse check |
| `-singleThread` / `-multiThread` | 1 worker + `Elab.async=false` vs default pool |
| `-baselineLeak` | phase-1 growth: `-noReuse -noFreeRegions` |

```bash
cd ios
BATCH=8 TOTAL=214 ./scripts/run-harness.sh
CHECKS=50 LABEL=repeat ./scripts/run-mem-ablation.sh -reuse -repeatMission
# A/B without address reservation:
APP_ENV='LEAN_MMAP_RESERVE=0' CHECKS=16 LABEL=noreserve ./scripts/run-mem-ablation.sh -reuse
```

Apply Lean patches when configuring `vendor/lean4`:

```bash
git -C ios/vendor/lean4 apply ../../patches/0001-use-libuv-ios.patch
git -C ios/vendor/lean4 apply ../../patches/0002-olean-mmap-reserve-stats.patch
```

Checking semantics mirror `internal/lean/check.go` as closely as practical: elaborate the
player file, reject errors and `sorry`, append tests/contracts, reject smuggled axioms
(allowed: `propext`, `Classical.choice`, `Quot.sound`, plus NNG course axioms), and for
program missions compare `#eval main` stdout to `expectedOutput`.

## Olean packaging notes

- Host release oleans are built with **GMP** (`olean` header flags). The iOS runtime **must**
  use `USE_GMP=ON` or imports fail with `incompatible header`.
- Default package is full **Init** (four artifact kinds: `.olean`, `.olean.private`,
  `.olean.server`, `.ir`). On-disk split ≈ olean 91 MiB / private **242 MiB** / server 11 MiB /
  ir 17 MiB. `.ilean` is not shipped. Core missions do not import Std/Lean; those static libs
  are still linked because the elaborator (`Lean`) is in-process.
- Lean **mmaps** oleans → they must be real files under the app’s `lib/`.
- Do **not** strip `.private`/`.server` for this spike: `findOLeanParts` loads every part that
  exists, and plain elaboration still needs private data for non-`module` mission files.

## Manual UI

Mission list → detail (lesson, editor, Check / Load solution / Reset) → outcome text.
