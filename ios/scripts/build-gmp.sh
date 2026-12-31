#!/usr/bin/env bash
# Cross-compile GMP for the current IOS_SDK (iphonesimulator or iphoneos).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
IOS_SDK="${IOS_SDK:-iphonesimulator}"
IOS_DEPLOYMENT_TARGET="${IOS_DEPLOYMENT_TARGET:-16.0}"
GMP_VER="${GMP_VER:-6.3.0}"
WORKDIR="${ROOT}/build/gmp-${IOS_SDK}"
PREFIX="${GMP_PREFIX:-$WORKDIR/prefix}"

if [[ -f "${PREFIX}/lib/libgmp.a" ]]; then
  echo "GMP already at ${PREFIX}/lib/libgmp.a"
  exit 0
fi

mkdir -p "${WORKDIR}"
cd "${WORKDIR}"
if [[ ! -f "gmp-${GMP_VER}.tar.xz" ]]; then
  curl -fL -o "gmp-${GMP_VER}.tar.xz" "https://gmplib.org/download/gmp/gmp-${GMP_VER}.tar.xz"
fi
[[ -d "gmp-${GMP_VER}" ]] || tar xf "gmp-${GMP_VER}.tar.xz"

SDK_PATH="$(xcrun --sdk "${IOS_SDK}" --show-sdk-path)"
if [[ "${IOS_SDK}" == "iphoneos" ]]; then
  TARGET="arm64-apple-ios${IOS_DEPLOYMENT_TARGET}"
  MINFLAG="-mios-version-min=${IOS_DEPLOYMENT_TARGET}"
else
  TARGET="arm64-apple-ios${IOS_DEPLOYMENT_TARGET}-simulator"
  MINFLAG="-mios-simulator-version-min=${IOS_DEPLOYMENT_TARGET}"
fi

rm -rf build && mkdir build && cd build
../"gmp-${GMP_VER}"/configure \
  --prefix="${PREFIX}" \
  --host=aarch64-apple-darwin \
  --disable-shared --enable-static \
  --disable-assembly \
  CC="$(xcrun --sdk "${IOS_SDK}" -f clang)" \
  CFLAGS="-isysroot ${SDK_PATH} -target ${TARGET} ${MINFLAG} -O2"
make -j4
make install
ls -lh "${PREFIX}/lib/libgmp.a"
