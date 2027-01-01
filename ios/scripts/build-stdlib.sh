#!/usr/bin/env bash
# Cross-compile Lean stage0 Init/Std/Lean C sources into static libs for iOS.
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
IOS_BUILD_DIR="${BUILD_DIR}/ios-lean-${SDK_TAG}"
LIB_DIR="${IOS_BUILD_DIR}/lib"
STAGE0_STDLIB="${LEAN_SRC}/stage0/stdlib"
IOS_LEANC="${ROOT}/scripts/ios-leanc.sh"
AR=(xcrun --sdk "${IOS_SDK}" ar)
LEAN_PREFIX="$(lean --print-prefix)"

PKG="${1:-all}"

build_pkg() {
  local name="$1"
  echo "== Building lib${name}.a for ${IOS_TARGET}"
  mkdir -p "${LIB_DIR}"
  (
    cd "${STAGE0_STDLIB}"
    IOS_SDK="${IOS_SDK}" \
    IOS_TARGET="${IOS_TARGET}" \
    IOS_DEPLOYMENT_TARGET="${IOS_DEPLOYMENT_TARGET}" \
    LEAN_RUNTIME_INCLUDE="${RUNTIME_BUILD_DIR}/include" \
    LEAN_STAGE0_INCLUDE="${LEAN_SRC}/stage0/src/include" \
    LEAN_SRC_INCLUDE="${LEAN_SRC}/src/include" \
    "${LEAN_PREFIX}/bin/leanmake" lib -j4 \
      LEANC="${IOS_LEANC}" \
      LEAN_AR="${AR[*]}" \
      PKG="${name}" \
      C_ONLY=1 \
      C_OUT=. \
      OUT="${IOS_BUILD_DIR}/leanmake" \
      TEMP_OUT="${IOS_BUILD_DIR}/leanmake/temp" \
      LIB_OUT="${LIB_DIR}"
  )
  ls -lh "${LIB_DIR}/lib${name}.a"
}

case "${PKG}" in
  Init|Std|Lean) build_pkg "${PKG}" ;;
  all)
    build_pkg Init
    build_pkg Std
    build_pkg Lean
    ;;
  *)
    echo "Usage: $0 [Init|Std|Lean|all]" >&2
    exit 1
    ;;
esac
