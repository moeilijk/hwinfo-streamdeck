#!/usr/bin/env bash
# Test for scripts/deckbridge-lock.sh: users of the running emulator share it,
# a script that restarts or stops it waits for them, and nothing that outlives
# its script keeps the lock.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
export DECKBRIDGE_LOCK_FILE="$work/use.lock"
unset DECKBRIDGE_LOCK_HELD

# holder <mode> <seconds> <tag>: takes the lock, records when, holds it.
holder() {
  bash -c 'source "$1/deckbridge-lock.sh"; deckbridge_lock "$2"; date +%s%N > "$4"; sleep "$3"' _ "$HERE" "$1" "$2" "$work/$3" 2> "$work/$3.err" &
}
ms_between() { echo $(( ($(cat "$2") - $(cat "$1")) / 1000000 )); }
fail() { echo "test-deckbridge-lock: $*" >&2; exit 1; }

# Two users of the running emulator do not wait for each other.
holder shared 1.5 s1; sleep 0.2; holder shared 0.1 s2; wait
[ "$(ms_between "$work/s1" "$work/s2")" -lt 1000 ] || fail "a second shared user waited for the first"
grep -q waiting "$work/s2.err" && fail "a second shared user reported waiting"

# A restart or stop waits for a user, and says so.
holder shared 1.5 u; sleep 0.2; holder exclusive 0.1 x; wait
[ "$(ms_between "$work/u" "$work/x")" -ge 1300 ] || fail "an exclusive run did not wait for a shared user"
grep -q 'the emulator is in use (.*pid [0-9]*), waiting' "$work/x.err" || fail "the waiting run did not say who holds the lock: $(cat "$work/x.err")"

# A user waits for a restart or stop that is under way.
holder exclusive 1.5 x2; sleep 0.2; holder shared 0.1 u2; wait
[ "$(ms_between "$work/x2" "$work/u2")" -ge 1300 ] || fail "a shared user did not wait for an exclusive run"

# A script called by one that holds the lock does not lock again.
start=$(date +%s%N)
bash -c 'source "$1/deckbridge-lock.sh"; deckbridge_lock exclusive; bash -c "source \"$1/deckbridge-lock.sh\"; deckbridge_lock exclusive"' _ "$HERE" 2> "$work/nested.err"
[ $(( ($(date +%s%N) - start) / 1000000 )) -lt 1000 ] || fail "a nested call waited for its own caller"
grep -q waiting "$work/nested.err" && fail "a nested call reported waiting"

# What a script starts with 8>&- does not keep the lock after the script ends.
bash -c 'source "$1/deckbridge-lock.sh"; deckbridge_lock exclusive; sleep 3 8>&- &' _ "$HERE"
start=$(date +%s%N)
bash -c 'source "$1/deckbridge-lock.sh"; deckbridge_lock exclusive' _ "$HERE" 2> "$work/after.err"
[ $(( ($(date +%s%N) - start) / 1000000 )) -lt 1000 ] || fail "a background process started with 8>&- kept the lock"

# with-deckbridge.sh holds the emulator from its deploy until its command
# ends: a deploy of another project in between has to wait for both.
cat > "$work/deploy" <<EOF
#!/usr/bin/env bash
date +%s%N > "$work/deployed"
EOF
chmod +x "$work/deploy"
DECKBRIDGE_DEPLOY="$work/deploy" bash "$HERE/with-deckbridge.sh" bash -c 'sleep 1.5; date +%s%N > "$1"' _ "$work/ran" &
sleep 0.3; holder exclusive 0.1 other; wait
[ -s "$work/deployed" ] && [ -s "$work/ran" ] || fail "with-deckbridge.sh did not run its deploy and its command"
[ "$(ms_between "$work/deployed" "$work/ran")" -ge 1300 ] || fail "with-deckbridge.sh ran its command before the deploy"
[ "$(cat "$work/other")" -ge "$(cat "$work/ran")" ] || fail "another run got the emulator between the deploy and the command of with-deckbridge.sh"
if bash "$HERE/with-deckbridge.sh" 2>/dev/null; then fail "with-deckbridge.sh without a command did not fail"; fi

echo "test-deckbridge-lock: ok"
