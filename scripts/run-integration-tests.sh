#!/usr/bin/env bash
# Run integration tests against DeckBridge + mock-bridge.
# Usage: scripts/run-integration-tests.sh [--keep-alive]
#
# Steps:
#   1. Deploy plugin (+ mock-bridge) to DeckBridge and restart DeckBridge
#   2. Wait for the mock-bridge control API on :9999
#   3. Run tests/integration/*.js
#   4. Tear down unless --keep-alive is passed
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# The files shared with the other plugins come from the module streamdeck-core.
bash "$SCRIPT_DIR/core-assets.sh"
ROOT="$SCRIPT_DIR/.."

# The emulator is shared with other projects: this run restarts it and needs
# it until the last test, so it holds the lock for all of that.
source "$SCRIPT_DIR/deckbridge-lock.sh"
deckbridge_lock exclusive
KEEP_ALIVE=false

for arg in "$@"; do
  [[ "$arg" == "--keep-alive" ]] && KEEP_ALIVE=true
done

# The key-index layout of these tests (keys 0..70) needs the 32-key XL
# emulator device; DeckBridge picks its primary device from this env var.
export DECKBRIDGE_DEVICE_PROFILE=streamdeck-xl

# ── cleanup on exit ────────────────────────────────────────────────────────────
cleanup() {
  echo ""
  echo "── cleanup ──"
  if [[ "$KEEP_ALIVE" == "false" ]]; then
    # Stops the daemon, the plugins it loaded and their helpers (mock-bridge),
    # also those of other plugins: a helper left running keeps its port.
    if bash "$SCRIPT_DIR/stop-deckbridge.sh" \
      "$ROOT/com.moeilijk.hwinfo.sdPlugin/hwinfo" \
      "$ROOT/com.moeilijk.hwinfo.sdPlugin/mock-bridge"; then
      echo "DeckBridge stopped"
    else
      echo "WARNING: DeckBridge cleanup left something running (see above)"
    fi
  else
    echo "DeckBridge kept alive (--keep-alive)"
  fi
}
trap cleanup EXIT

# ── 1. Deploy + start DeckBridge (builds plugin + mock-bridge) ────────────────
echo "── DeckBridge deploy ──"
bash "$SCRIPT_DIR/deploy-deckbridge.sh"
echo "DeckBridge deploy: OK"

# ── 2. Wait for mock-bridge control API ───────────────────────────────────────
# The plugin process (spawned by DeckBridge) starts mock-bridge, which serves
# the control API on :9999.
echo "── mock-bridge control API ──"
MOCK_OK=false
for _ in $(seq 1 40); do
  if curl -sf http://127.0.0.1:9999/list >/dev/null 2>&1; then
    MOCK_OK=true
    break
  fi
  sleep 0.5
done
if [[ "$MOCK_OK" != "true" ]]; then
  echo "ERROR: mock-bridge control API not responding on :9999"
  exit 1
fi
echo "mock-bridge: OK"

# ── 3. Run tests ───────────────────────────────────────────────────────────────
echo ""
echo "── integration tests ──"
cd "$ROOT"

# The repo ships no node_modules; resolve 'ws' from the DeckBridge checkout.
export NODE_PATH="${NODE_PATH:-$HOME/projects/GitHub/DeckBridge/node_modules}"

OVERALL_EXIT=0

for TEST_FILE in \
  tests/integration/test-global-thresholds.js \
  tests/integration/test-per-tile-thresholds.js \
  tests/integration/test-composite-thresholds.js \
  tests/integration/test-derived-thresholds.js \
  tests/integration/test-composite-global-suppress.js \
  tests/integration/test-settings-tile.js \
  tests/integration/test-favorites.js \
  tests/integration/test-global-settings-complete.js \
  tests/integration/test-remote-sources.js \
  tests/integration/test-source-gone.js \
  tests/integration/test-reading-options.js \
  tests/integration/test-clock.js; do
  echo ""
  echo "── $TEST_FILE ──"
  # "|| FILE_EXIT=$?" keeps set -e from aborting the run at the first failing
  # suite, so the suites after it still run and get reported.
  FILE_EXIT=0
  node "$TEST_FILE" || FILE_EXIT=$?
  if [[ $FILE_EXIT -ne 0 ]]; then
    OVERALL_EXIT=$FILE_EXIT
    echo "FAILED: $TEST_FILE (exit $FILE_EXIT)"
  fi
done

echo ""
if [[ $OVERALL_EXIT -eq 0 ]]; then
  echo "ALL TESTS PASSED"
else
  echo "SOME TESTS FAILED"
fi

exit $OVERALL_EXIT
