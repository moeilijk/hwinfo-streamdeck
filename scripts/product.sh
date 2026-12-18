# The steps of this product for the shared scripts from streamdeck-core:
# how its binaries are built, and what runs next to the DeckBridge emulator.
# Sourced after product.env by deploy-local.sh, deploy-deckbridge.sh,
# run-integration-tests.sh, check-reproducible.sh, release-binaries.sh and
# verify-release.sh. Each of those names the functions it calls.
#
# The plugin executable is pure Go. The bridge reads the shared memory of
# HWiNFO through cgo, so it needs a Windows C compiler (mingw-w64).

product_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# go with the environment the Windows executables are built in. The cgo
# settings are part of it, so `go list` sees the files of the bridge too.
product_windows_go() {
  GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC="${WINCC:-x86_64-w64-mingw32-gcc}" go "$@"
}

# product_build_windows <out dir> [go build flags...]
product_build_windows() {
  local out="$1"
  shift
  GOOS=windows GOARCH=amd64 go build "$@" -o "$out/$PRODUCT_BIN.exe" "./cmd/${PRODUCT_BIN}_streamdeck_plugin" || return 1
  product_windows_go build "$@" -o "$out/$PRODUCT_BIN-bridge.exe" "./cmd/$PRODUCT_BIN-bridge" || return 1
}

# ── deploy-local.sh ─────────────────────────────────────────────────────────
# product_deploy_local_prepare <plugin dir>
# The Linux binaries only exist for the DeckBridge emulator and stay out of
# the Windows deploy.
product_deploy_local_prepare() {
  rm -f "$1/$PRODUCT_BIN" "$1/mock-bridge"
}

# ── verify-release.sh ───────────────────────────────────────────────────────
# product_rebuild_release <src dir> <out dir> <tag>
# A release is built in the pinned environment of scripts/release-builder, so
# the rebuild runs the build script of the tag itself. A release from before
# that environment cannot be rebuilt for comparison.
product_rebuild_release() {
  local src="$1" out="$2" built="$3"
  if [[ ! -x "$src/scripts/build-release-binaries.sh" || ! -f "$src/scripts/release-builder/Dockerfile" ]]; then
    echo "result: $built predates the pinned build environment and cannot be rebuilt for comparison"
    return 2
  fi
  bash "$src/scripts/build-release-binaries.sh" --src "$src" --out "$out" | sed 's/^/  /' || return 1
}

# ── deploy-deckbridge.sh ────────────────────────────────────────────────────
# On Linux the plugin starts ./mock-bridge, which serves mock sensors over the
# same gRPC interface as hwinfo-bridge, plus a control API on :9999 (/set,
# /reset, /list) for the integration tests.
#
# The two executables are named for scripts/stop-deckbridge.sh for the layout
# where the plugin directory of DeckBridge is a symlink to this checkout.
PRODUCT_HARNESS_PROCESSES=(
  "$product_root/$PRODUCT_ID.sdPlugin/$PRODUCT_BIN"
  "$product_root/$PRODUCT_ID.sdPlugin/mock-bridge"
)

# product_harness_build <plugin dir>
product_harness_build() {
  local out="$1"
  GOOS=linux GOARCH=amd64 go build -o "$out/$PRODUCT_BIN" "./cmd/${PRODUCT_BIN}_streamdeck_plugin" || return 1
  GOOS=linux GOARCH=amd64 go build -o "$out/mock-bridge" ./cmd/mock-bridge || return 1
  chmod +x "$out/$PRODUCT_BIN" "$out/mock-bridge"
}

# product_harness_after_stop <plugin dir>
# A bridge that outlives its plugin keeps the control port: the new bridge
# then cannot bind it, and the tests steer the old one while the plugin reads
# the new one.
product_harness_after_stop() {
  if ss -ltn 2>/dev/null | grep -q ":${MOCK_CONTROL_PORT:-9999} "; then
    echo "ERROR: port ${MOCK_CONTROL_PORT:-9999} is still in use; the mock-bridge control API cannot start" >&2
    exit 1
  fi
}

# ── run-integration-tests.sh ────────────────────────────────────────────────
PRODUCT_TESTS_PROCESSES=("${PRODUCT_HARNESS_PROCESSES[@]}")
PRODUCT_INTEGRATION_TESTS=(tests/integration/test-remote-sources.js tests/integration/test-source-error-screen.js)

# The key layout of the tests (keys 0..70) needs the 32-key XL device of the
# emulator; DeckBridge picks its primary device from the first name in this
# variable. The Stream Deck + next to it carries the dial whose inspector the
# catalog tests read.
product_tests_setup() {
  export DECKBRIDGE_DEVICE_PROFILE=streamdeck-xl,streamdeck-plus
}

# product_tests_after_deploy <repository root>
# The plugin, started by DeckBridge, starts mock-bridge; the tests need its
# control API.
product_tests_after_deploy() {
  echo "── mock-bridge control API ──"
  for _ in $(seq 1 40); do
    if curl -sf "http://127.0.0.1:${MOCK_CONTROL_PORT:-9999}/list" >/dev/null 2>&1; then
      echo "mock-bridge: OK"
      return 0
    fi
    sleep 0.5
  done
  echo "ERROR: mock-bridge control API not responding on :${MOCK_CONTROL_PORT:-9999}"
  exit 1
}
