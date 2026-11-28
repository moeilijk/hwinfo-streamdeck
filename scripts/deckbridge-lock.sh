#!/usr/bin/env bash
# Lock for the DeckBridge emulator. Source this file and call
# deckbridge_lock exclusive|shared.
#
# There is one emulator on this machine: one daemon, one port, one plugins
# directory, used by every project that tests a plugin with it. A deploy or a
# stop from one project in the middle of a test run of another breaks that
# run. So:
#
#   - a script that restarts or stops the emulator takes the exclusive lock
#     (deploy-deckbridge.sh, stop-deckbridge.sh, run-integration-tests.sh);
#   - a script that only uses the running emulator takes the shared lock
#     (verify-settings-pi.sh), so several of those run side by side.
#
# A script that cannot get the lock says who holds it and waits. The lock is
# on file descriptor 8 of the calling script and ends with it. Whatever the
# script starts that has to outlive it (the daemon, a sensor source) must be
# started with "8>&-", or it would keep the lock. A script called by one that
# already holds the lock skips it (DECKBRIDGE_LOCK_HELD).
DECKBRIDGE_LOCK_FILE="${DECKBRIDGE_LOCK_FILE:-$HOME/.config/DeckBridge/use.lock}"

deckbridge_lock() {
  local mode="$1" flag="-x"
  [[ "$mode" == "shared" ]] && flag="-s"
  [[ -n "${DECKBRIDGE_LOCK_HELD:-}" ]] && return 0
  mkdir -p "$(dirname "$DECKBRIDGE_LOCK_FILE")"
  exec 8>>"$DECKBRIDGE_LOCK_FILE"
  if ! flock -n "$flag" 8; then
    echo "deckbridge-lock: the emulator is in use ($(tail -n 1 "$DECKBRIDGE_LOCK_FILE" 2>/dev/null || echo unknown)), waiting" >&2
    flock "$flag" 8
  fi
  # Who holds it, for the message above. With several shared holders this
  # names the last one to arrive.
  echo "$(basename "$0") in $(pwd) since $(date +%H:%M:%S), pid $$" > "$DECKBRIDGE_LOCK_FILE"
  export DECKBRIDGE_LOCK_HELD=1
}
