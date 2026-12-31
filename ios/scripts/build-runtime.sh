#!/usr/bin/env bash
# Cross-compile Lean runtime (libleanrt, leancpp, leanshell, leaninitialize) for iOS.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/.elan/bin:${PATH}"

LEAN_SRC="${LEAN_SRC:-$ROOT/vendor/lean4}"
BUILD_DIR="${BUILD_DIR:-$ROOT/build}"
IOS_SDK="${IOS_SDK:-iphonesimulator}"
IOS_DEPLOYMENT_TARGET="${IOS_DEPLOYMENT_TARGET:-16.0}"
if [[ "${IOS_SDK}" == "iphoneos" ]]; then
  IOS_TARGET="${IOS_TARGET:-arm64-apple-ios${IOS_DEPLOYMENT_TARGET}}"
else
  IOS_TARGET="${IOS_TARGET:-arm64-apple-ios${IOS_DEPLOYMENT_TARGET}-simulator}"
fi

SDK_TAG="${IOS_TARGET//-/_}"
SDK_TAG="${SDK_TAG//./_}"
RUNTIME_BUILD_DIR="${BUILD_DIR}/lean4-${SDK_TAG}-runtime"

# Host release oleans are GMP-built; match that. Keep simulator and device prefixes separate.
if [[ -z "${GMP_PREFIX:-}" ]]; then
  if [[ "${IOS_SDK}" == "iphoneos" ]]; then
    GMP_PREFIX="$ROOT/build/gmp-iphoneos/prefix"
  else
    GMP_PREFIX="$ROOT/build/gmp-ios/prefix"
  fi
fi
if [[ ! -f "${GMP_PREFIX}/lib/libgmp.a" ]]; then
  echo "== Cross-compiling GMP for ${IOS_SDK} into ${GMP_PREFIX}"
  GMP_PREFIX="${GMP_PREFIX}" IOS_SDK="${IOS_SDK}" "${ROOT}/scripts/build-gmp.sh"
fi

mkdir -p "${RUNTIME_BUILD_DIR}"
echo "== Configuring Lean runtime for ${IOS_TARGET} (USE_GMP=ON; matches host release oleans)"
cmake -S "${LEAN_SRC}/src" -B "${RUNTIME_BUILD_DIR}" -G "Unix Makefiles" \
  -DSTAGE=0 \
  -DCMAKE_SYSTEM_NAME=iOS \
  -DCMAKE_OSX_SYSROOT="${IOS_SDK}" \
  -DCMAKE_OSX_ARCHITECTURES=arm64 \
  -DCMAKE_OSX_DEPLOYMENT_TARGET="${IOS_DEPLOYMENT_TARGET}" \
  -DCMAKE_BUILD_TYPE=Release \
  -DUSE_MIMALLOC=OFF \
  -DUSE_LIBUV=OFF \
  -DUSE_GMP=ON \
  -DGMP_INCLUDE_DIR="${GMP_PREFIX}/include" \
  -DGMP_LIBRARIES="${GMP_PREFIX}/lib/libgmp.a"

echo "== Building leanrt leancpp leanshell leaninitialize"
cmake --build "${RUNTIME_BUILD_DIR}" --target leanrt leancpp leanshell leaninitialize -j4
ls -lh "${RUNTIME_BUILD_DIR}/lib/lean/" "${RUNTIME_BUILD_DIR}/lib/temp/"
