#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# The live tests below use the running emulator, which is shared with other
# projects: keep it from being restarted or stopped under them.
source "$root_dir/scripts/product.env"
source "$root_dir/scripts/deckbridge-lock.sh"
deckbridge_lock shared
cd "$root_dir"

echo "check: settings_pi.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/settings_pi.js

echo "check: pi_utils.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/product.js
node --check "$PRODUCT_ID.sdPlugin"/pi_utils.js

echo "check: index_pi.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/index_pi.js

echo "check: composite_pi.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/composite_pi.js

echo "check: derived_pi.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/derived_pi.js

echo "check: dial_pi.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/dial_pi.js

echo "check: clock_pi.js syntax"
node --check "$PRODUCT_ID.sdPlugin"/clock_pi.js

echo "test: settings PI functional script"
node scripts/test-settings-pi.js

echo "test: reading PI functional script"
node scripts/test-reading-pi.js

echo "test: dial PI functional script"
node scripts/test-dial-pi.js

echo "test: derived PI functional script"
node scripts/test-derived-pi.js

echo "test: source filter PI functional script"
node scripts/test-source-filter-pi.js

echo "test: clock PI functional script"
node scripts/test-clock-pi.js

if node -e "require('../DeckBridge/node_modules/jsdom')" >/dev/null 2>&1 \
  || node -e "require('jsdom')" >/dev/null 2>&1; then
  echo "test: product texts of the inspectors (jsdom)"
  node scripts/test-product-texts-pi.js
  echo "test: dial bulk render (jsdom, real DOM)"
  node scripts/test-dial-bulk-render.js
  echo "test: dial indicator-fullscreen render (jsdom, real CSS)"
  node scripts/test-dial-indicator-fullscreen-render.js
  echo "test: dial derived page render (jsdom, real DOM)"
  node scripts/test-dial-derived-render.js
  echo "test: reading options render (jsdom, real CSS)"
  node scripts/test-reading-options-render.js
  echo "test: add and delete in the inspectors (jsdom, real DOM)"
  node scripts/test-add-delete-render.js
else
  echo "skip: dial bulk render (jsdom not reachable)"
fi

# Live, non-destructive e2e against a running DeckBridge + plugin (real catalog,
# real WebSocket, real DOM). Self-skips with exit 0 when DeckBridge/jsdom is absent.
echo "test: dial bulk live e2e (skips if DeckBridge not running)"
node scripts/test-dial-bulk-live-e2e.js

echo "test: dial indicator-fullscreen live e2e (skips if DeckBridge not running)"
node scripts/test-dial-indicator-fullscreen-live-e2e.js

echo "test: dial stacked overview live e2e (skips if DeckBridge not running)"
node scripts/test-dial-stacked-live-e2e.js

echo "test: dial reverse-rotation live e2e (skips if DeckBridge not running)"
node scripts/test-dial-reverse-live-e2e.js

echo "test: dial derived page live e2e (skips if DeckBridge not running)"
node scripts/test-dial-derived-live-e2e.js

echo "test: Go targets (windows)"
# Text-rendering tests load DejaVuSans-Bold.ttf from the package CWD; provide it
# for the dial package and clean it up afterwards.
dial_pkg="internal/app/streamdeckplugin"
if [ ! -f "$dial_pkg/DejaVuSans-Bold.ttf" ]; then
  cp DejaVuSans-Bold.ttf "$dial_pkg/DejaVuSans-Bold.ttf"
  trap 'rm -f "'"$dial_pkg"'/DejaVuSans-Bold.ttf"' EXIT
fi
# On WSL the interop layer can execute Windows test binaries, so we test the
# real GOOS=windows build. Elsewhere (CI on plain Linux) run the same packages
# with the host GOOS; the windows compile itself is covered by the build step.
# The interop entry is named WSLInterop, or WSLInterop-late when systemd
# registers it.
if [ -f /proc/sys/fs/binfmt_misc/WSLInterop ] || [ -f /proc/sys/fs/binfmt_misc/WSLInterop-late ]; then
  echo "  (windows via WSL interop)"
  GOOS=windows GOARCH=amd64 GOCACHE=/tmp/go-build go test \
    "./cmd/${PRODUCT_BIN}_streamdeck_plugin" \
    ./internal/app/streamdeckplugin \
    ./internal/app/product \
    ./pkg/streamdeck \
    ./cmd/mock-bridge
else
  echo "  (host GOOS)"
  GOCACHE=/tmp/go-build go test \
    "./cmd/${PRODUCT_BIN}_streamdeck_plugin" \
    ./internal/app/streamdeckplugin \
    ./internal/app/product \
    ./pkg/streamdeck \
    ./cmd/mock-bridge
fi

echo "verify-settings-pi: ok"
