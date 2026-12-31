# Lean Voyage — iOS spike (offline Lean 4.30.0)

Private SwiftUI app that embeds Lean’s elaborator **in-process** (no `lean` subprocess, no JIT)
and checks the **core** pack only (`packs/core`: 4 courses, 56 planets, 214 missions, no Mathlib).
TCS / Mathlib stay in the repo for desktop and are not bundled.

Prior art studied: [paulcadman/lean-ios](https://github.com/paulcadman/lean-ios). Lean `v4.30.0`
is patched for `USE_LIBUV=OFF` (`patches/0001-use-libuv-ios.patch`) and built with `USE_GMP=ON`
so host release oleans load.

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

Timing (harness, per process):

- First check after launch (cold): **0.409–0.715 s** (mean **0.459 s** across 27 batches)
- Warm mean within a batch: **0.335–0.386 s** (mean **0.353 s**)
- UI Check of intro1 solution: **0.618 s** cold; template **0.220 s** warm

Memory (`phys_footprint`, what jetsam counts). **Simulator is not a proxy for an iPhone 15 Pro (8 GB).**

| Moment | phys_footprint | peak |
|--------|---------------:|-----:|
| UI idle, Lean not yet initialized | 17,979,456 B (~17 MiB) | same |
| After one UI Check (intro1 solution) | 562,261,056 B (~536 MiB) | 562,506,816 B |
| After a second Check in the same process | 991,850,560 B (~946 MiB) | 992,096,320 B |
| `-testBatch 0 1` (solution + template) | — | 916,041,024 B (~874 MiB) |
| `-testBatch 0 8` (16 checks) | — | 10,018,178,112 B (~9.3 GiB) |

A single interactive check fits well under a phone jetsam budget *if* device numbers look like
the Simulator’s first-check peak. Repeated checks in one process grow by hundreds of MiB each
time; the harness relaunches every 8 missions. A **device spike still needs to confirm**:
jetsam limit with the free-account entitlements, peak `phys_footprint` on first check and after
several checks, whether mmap of the 378 MB olean tree is charged the same way, and thermal /
watchdog behavior.

Device target: `LeanVoyage.app` **links for `arm64-apple-ios16.0` / iphoneos** (`LC_BUILD_VERSION`
platform IOS). Not run on hardware.

## What does not work / limits

- No `lean --server` / `--json` / `--run`. Programs run by appending `#eval main`; stdout is
  captured by Lean’s `#eval` (`IO.FS.withIsolatedStreams`) and compared to `expectedOutput`.
- Cannot spawn `xz`/`tar` on device; this spike ships oleans already unpacked in the bundle.
- In-process Lean environments are not fully released between checks (memory growth above).
- Slim 17-module Init is not sufficient; the elaborator needs Init’s transitive oleans.
- Free Apple ID install, no increased-memory entitlement: untested on a physical phone.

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
| `-testAll` | entire list in one process (memory grows; prefer batches) |

```bash
cd ios
BATCH=8 TOTAL=214 ./scripts/run-harness.sh
```

Checking semantics mirror `internal/lean/check.go` as closely as practical: elaborate the
player file, reject errors and `sorry`, append tests/contracts, reject smuggled axioms
(allowed: `propext`, `Classical.choice`, `Quot.sound`, plus NNG course axioms), and for
program missions compare `#eval main` stdout to `expectedOutput`.

## Olean packaging notes

- Host release oleans are built with **GMP** (`olean` header flags). The iOS runtime **must**
  use `USE_GMP=ON` or imports fail with `incompatible header`.
- Default package is full **Init** (four artifact kinds: `.olean`, `.olean.private`,
  `.olean.server`, `.ir`). `.ilean` is not shipped. Core missions do not import Std/Lean;
  those static libs are still linked because the elaborator (`Lean`) is in-process.
- Lean **mmaps** oleans → they must be real files under the app’s `lib/`.

## Manual UI

Mission list → detail (lesson, editor, Check / Load solution / Reset) → outcome text.
