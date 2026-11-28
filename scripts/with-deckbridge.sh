#!/usr/bin/env bash
# Deploys the plugin to the DeckBridge emulator and runs a command against
# it, holding the emulator for all of that.
#
# Usage: scripts/with-deckbridge.sh <command> [args...]
#   e.g. scripts/with-deckbridge.sh make verify
#
# deploy-deckbridge.sh lets go of the emulator when it ends, and the tests
# that use it take it again when they start. In between another project can
# deploy its own plugin, and the tests then run against that restart. This
# script takes the lock once, so the deploy and the command are one run for
# everyone else. The emulator is left running, as after a deploy.
set -euo pipefail
dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
[ $# -ge 1 ] || { sed -n '2,6p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 1; }

source "$dir/deckbridge-lock.sh"
deckbridge_lock exclusive
bash "${DECKBRIDGE_DEPLOY:-$dir/deploy-deckbridge.sh}"
"$@"
