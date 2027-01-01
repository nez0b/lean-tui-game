.DEFAULT_GOAL := sim-app

IOS_DEPLOYMENT_TARGET ?= 16.0
IOS_SDK ?= iphonesimulator
IOS_TARGET ?= arm64-apple-ios$(IOS_DEPLOYMENT_TARGET)-simulator
APP_MIN_VERSION_FLAG ?= -mios-simulator-version-min=$(IOS_DEPLOYMENT_TARGET)
SIMULATOR_DEVICE ?= iPhone 16

ROOT_DIR := $(abspath .)
LEAN_SRC_DIR := $(ROOT_DIR)/vendor/lean4
IOS_TARGET_TAG := $(subst -,_,$(subst .,_,$(IOS_TARGET)))
BUILD_DIR := $(ROOT_DIR)/build
RUNTIME_BUILD_DIR := $(BUILD_DIR)/lean4-$(IOS_TARGET_TAG)-runtime
RUNTIME_LIB := $(RUNTIME_BUILD_DIR)/lib/lean/libleanrt.a
RUNTIME_CPP_LIB := $(RUNTIME_BUILD_DIR)/lib/lean/libleancpp.a
RUNTIME_SHELL_LIB := $(RUNTIME_BUILD_DIR)/lib/temp/libleanshell.a
RUNTIME_INIT_LIB := $(RUNTIME_BUILD_DIR)/lib/temp/libleaninitialize.a
IOS_BUILD_DIR := $(BUILD_DIR)/ios-lean-$(IOS_TARGET_TAG)
STDLIB_INIT_LIB := $(IOS_BUILD_DIR)/lib/libInit.a
STDLIB_STD_LIB := $(IOS_BUILD_DIR)/lib/libStd.a
STDLIB_LEAN_LIB := $(IOS_BUILD_DIR)/lib/libLean.a
IOS_SDK_PATH := $(shell xcrun --sdk $(IOS_SDK) --show-sdk-path)

APP_BUNDLE_ID ?= dev.nez0b.LeanVoyage
APP_NAME := LeanVoyage
APP_BUILD_DIR := $(BUILD_DIR)/ios-app-$(IOS_TARGET_TAG)
APP_OBJ_DIR := $(APP_BUILD_DIR)/obj
APP_MODULE_CACHE_DIR := $(APP_BUILD_DIR)/module-cache
APP_DIR := $(APP_BUILD_DIR)/$(APP_NAME).app
APP_BIN := $(APP_DIR)/$(APP_NAME)
APP_INFO_PLIST := $(APP_DIR)/Info.plist

APP_LEAN_DIR := bridge/lean
APP_NATIVE_DIR := bridge/native
APP_SWIFT_DIR := LeanVoyage/Sources
APP_TEST_DIR := LeanVoyage/Tests
APP_BRIDGE_HEADER := $(APP_NATIVE_DIR)/LeanVoyageBridge.h
APP_BRIDGE_SRC := $(APP_NATIVE_DIR)/LeanVoyageBridge.cpp
APP_BRIDGE_OBJ := $(APP_OBJ_DIR)/LeanVoyageBridge.o
APP_LIB_TARGET := VoyageCheck:static
APP_STATIC_LIB := $(APP_BUILD_DIR)/libVoyageCheck.a
CONTENT_DIR := $(BUILD_DIR)/content
MISSIONS_JSON := $(CONTENT_DIR)/missions.json
GMP_PREFIX ?= $(BUILD_DIR)/gmp-$(IOS_SDK)/prefix
GMP_LIB := $(GMP_PREFIX)/lib/libgmp.a
# Prefer the shared gmp-ios prefix used by the first simulator build if present.
ifeq ($(wildcard $(GMP_LIB)),)
  ifneq ($(wildcard $(BUILD_DIR)/gmp-ios/prefix/lib/libgmp.a),)
    GMP_PREFIX := $(BUILD_DIR)/gmp-ios/prefix
    GMP_LIB := $(GMP_PREFIX)/lib/libgmp.a
  endif
endif


.PHONY: runtime stdlib content app-lib sim-app run-sim-app test-sim measure clean

runtime:
	./scripts/build-runtime.sh

stdlib:
	./scripts/build-stdlib.sh all

content:
	python3 scripts/export-missions.py -o $(MISSIONS_JSON)
	./scripts/package-oleans.sh $(CONTENT_DIR)
	# Optional compressed copy for first-launch unpack experiments
	@if command -v xz >/dev/null; then \
	  tar -C $(CONTENT_DIR) -c lib | xz -T0 > $(CONTENT_DIR)/lean-lib.tar.xz; \
	  ls -lh $(CONTENT_DIR)/lean-lib.tar.xz; \
	fi

app-lib: $(STDLIB_LEAN_LIB)
	cmake --build $(RUNTIME_BUILD_DIR) --target leancpp leanshell leaninitialize -j4
	cd bridge && \
	LEAN_CC="$(abspath scripts/ios-leanc.sh)" \
	LEAN_AR="$(abspath scripts/ios-ar.sh)" \
	IOS_SDK="$(IOS_SDK)" \
	IOS_TARGET="$(IOS_TARGET)" \
	IOS_DEPLOYMENT_TARGET="$(IOS_DEPLOYMENT_TARGET)" \
	LEAN_RUNTIME_INCLUDE="$(abspath $(RUNTIME_BUILD_DIR))/include" \
	LEAN_STAGE0_INCLUDE="$(abspath $(LEAN_SRC_DIR))/stage0/src/include" \
	LEAN_SRC_INCLUDE="$(abspath $(LEAN_SRC_DIR))/src/include" \
	lake clean
	cd bridge && \
	LEAN_CC="$(abspath scripts/ios-leanc.sh)" \
	LEAN_AR="$(abspath scripts/ios-ar.sh)" \
	IOS_SDK="$(IOS_SDK)" \
	IOS_TARGET="$(IOS_TARGET)" \
	IOS_DEPLOYMENT_TARGET="$(IOS_DEPLOYMENT_TARGET)" \
	LEAN_RUNTIME_INCLUDE="$(abspath $(RUNTIME_BUILD_DIR))/include" \
	LEAN_STAGE0_INCLUDE="$(abspath $(LEAN_SRC_DIR))/stage0/src/include" \
	LEAN_SRC_INCLUDE="$(abspath $(LEAN_SRC_DIR))/src/include" \
	lake build $(APP_LIB_TARGET)
	mkdir -p $(APP_BUILD_DIR)
	cp "$$(cd bridge && lake query $(APP_LIB_TARGET))" $(APP_STATIC_LIB)

$(APP_BRIDGE_OBJ): $(APP_BRIDGE_SRC) $(APP_BRIDGE_HEADER)
	mkdir -p $(APP_OBJ_DIR)
	xcrun --sdk $(IOS_SDK) clang++ \
	  -target $(IOS_TARGET) \
	  -isysroot $(IOS_SDK_PATH) \
	  $(APP_MIN_VERSION_FLAG) \
	  -I$(RUNTIME_BUILD_DIR)/include \
	  -I$(LEAN_SRC_DIR)/stage0/src/include \
	  -I$(LEAN_SRC_DIR)/src \
	  -I$(LEAN_SRC_DIR)/src/include \
	  -I$(APP_NATIVE_DIR) \
	  -c $(APP_BRIDGE_SRC) \
	  -o $(APP_BRIDGE_OBJ)

SWIFT_SRCS := $(wildcard $(APP_SWIFT_DIR)/*.swift)
TEST_SWIFT_SRCS := $(filter-out $(APP_SWIFT_DIR)/LeanVoyageApp.swift,$(SWIFT_SRCS))

$(APP_BIN): app-lib $(APP_BRIDGE_OBJ) $(SWIFT_SRCS) $(MISSIONS_JSON)
	mkdir -p $(APP_DIR) $(APP_MODULE_CACHE_DIR) $(APP_DIR)/lib
	xcrun --sdk $(IOS_SDK) swiftc \
	  -parse-as-library \
	  -target $(IOS_TARGET) \
	  -sdk $(IOS_SDK_PATH) \
	  -module-cache-path $(APP_MODULE_CACHE_DIR) \
	  -import-objc-header $(APP_BRIDGE_HEADER) \
	  $(SWIFT_SRCS) \
	  $(APP_STATIC_LIB) \
	  $(APP_BRIDGE_OBJ) \
	  $(STDLIB_INIT_LIB) \
	  $(STDLIB_STD_LIB) \
	  $(STDLIB_LEAN_LIB) \
	  $(RUNTIME_CPP_LIB) \
	  $(RUNTIME_SHELL_LIB) \
	  $(RUNTIME_INIT_LIB) \
	  $(RUNTIME_LIB) \
	  $(GMP_LIB) \
	  -framework UIKit \
	  -framework Foundation \
	  -framework SwiftUI \
	  -Xlinker -export_dynamic \
	  -Xlinker -lc++ \
	  -o $(APP_BIN)
	cp LeanVoyage/Sources/Info.plist $(APP_INFO_PLIST)
	cp $(MISSIONS_JSON) $(APP_DIR)/missions.json
	rsync -a $(CONTENT_DIR)/lib/ $(APP_DIR)/lib/
	@# codesign for simulator
	codesign --force --sign - --timestamp=none $(APP_DIR) || true

sim-app: content $(APP_BIN)

# Compile-only iPhoneOS (arm64 device) build. Does not install or run on hardware.
device-app:
	$(MAKE) sim-app \
	  IOS_SDK=iphoneos \
	  IOS_TARGET=arm64-apple-ios$(IOS_DEPLOYMENT_TARGET) \
	  APP_MIN_VERSION_FLAG=-mios-version-min=$(IOS_DEPLOYMENT_TARGET)

run-sim-app: sim-app
	@if ! xcrun simctl list devices booted | grep -q Booted; then \
	  xcrun simctl boot "$(SIMULATOR_DEVICE)" >/dev/null 2>&1 || true; \
	  open -a Simulator || open /Applications/Xcode-27.2.app/Contents/Applications/DeviceHub.app || true; \
	  xcrun simctl bootstatus "$(SIMULATOR_DEVICE)" -b; \
	fi
	xcrun simctl install booted $(APP_DIR)
	xcrun simctl launch booted $(APP_BUNDLE_ID)

# Host-style test binary linked like the app (runs under simctl spawn).
TEST_BIN := $(APP_BUILD_DIR)/LeanVoyageTests
TEST_SWIFT := $(TEST_SWIFT_SRCS) scripts/TestMain.swift

test-sim: sim-app scripts/TestMain.swift
	mkdir -p $(APP_BUILD_DIR)
	xcrun --sdk $(IOS_SDK) swiftc \
	  -parse-as-library \
	  -target $(IOS_TARGET) \
	  -sdk $(IOS_SDK_PATH) \
	  -module-cache-path $(APP_MODULE_CACHE_DIR) \
	  -import-objc-header $(APP_BRIDGE_HEADER) \
	  $(TEST_SWIFT) \
	  $(APP_STATIC_LIB) \
	  $(APP_BRIDGE_OBJ) \
	  $(STDLIB_INIT_LIB) \
	  $(STDLIB_STD_LIB) \
	  $(STDLIB_LEAN_LIB) \
	  $(RUNTIME_CPP_LIB) \
	  $(RUNTIME_SHELL_LIB) \
	  $(RUNTIME_INIT_LIB) \
	  $(RUNTIME_LIB) \
	  $(GMP_LIB) \
	  -framework Foundation \
	  -framework UIKit \
	  -framework SwiftUI \
	  -Xlinker -export_dynamic \
	  -Xlinker -lc++ \
	  -o $(TEST_BIN)
	# Copy test resources next to the binary for Bundle.main in tests
	mkdir -p $(APP_BUILD_DIR)/LeanVoyageTests.app
	cp $(TEST_BIN) $(APP_BUILD_DIR)/LeanVoyageTests.app/LeanVoyageTests
	cp $(MISSIONS_JSON) $(APP_BUILD_DIR)/LeanVoyageTests.app/missions.json
	rsync -a $(CONTENT_DIR)/lib/ $(APP_BUILD_DIR)/LeanVoyageTests.app/lib/
	cp LeanVoyage/Sources/Info.plist $(APP_BUILD_DIR)/LeanVoyageTests.app/Info.plist
	/usr/libexec/PlistBuddy -c "Set :CFBundleExecutable LeanVoyageTests" $(APP_BUILD_DIR)/LeanVoyageTests.app/Info.plist 2>/dev/null || true
	/usr/libexec/PlistBuddy -c "Set :CFBundleIdentifier $(APP_BUNDLE_ID).tests" $(APP_BUILD_DIR)/LeanVoyageTests.app/Info.plist 2>/dev/null || true
	codesign --force --sign - --timestamp=none $(APP_BUILD_DIR)/LeanVoyageTests.app || true
	@if ! xcrun simctl list devices booted | grep -q Booted; then \
	  xcrun simctl boot "$(SIMULATOR_DEVICE)" >/dev/null 2>&1 || true; \
	  xcrun simctl bootstatus "$(SIMULATOR_DEVICE)" -b; \
	fi
	xcrun simctl install booted $(APP_BUILD_DIR)/LeanVoyageTests.app
	xcrun simctl launch --console-pty booted $(APP_BUNDLE_ID).tests

measure: sim-app
	./scripts/measure.sh $(APP_DIR)

clean:
	rm -rf $(APP_BUILD_DIR) bridge/.lake
