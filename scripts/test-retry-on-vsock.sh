#!/usr/bin/env bash
# Test for scripts/retry-on-vsock.sh: a run that fails on the WSL socket
# message is done once more, and nothing else is.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
fail() { echo "test-retry-on-vsock: $*" >&2; exit 1; }
VSOCK='<3>WSL (3176586 - ) ERROR: UtilAcceptVsock:271: accept4 failed 110'

# cmd <name> <line of the first run> <status of the first run> <status of later runs>
cmd() {
  cat > "$work/$1" <<SH
#!/usr/bin/env bash
n=\$(cat "$work/$1.n" 2>/dev/null || echo 0); n=\$((n + 1)); echo \$n > "$work/$1.n"
if [ \$n -eq 1 ]; then echo '$2'; exit $3; fi
echo 'run '\$n; exit $4
SH
}
runs() { cat "$work/$1.n"; }
run() { set +e; bash "$HERE/retry-on-vsock.sh" bash "$work/$1" > "$work/$1.out" 2> "$work/$1.err"; status=$?; set -e; }

cmd ok 'fine' 0 0; run ok
[ "$status" = 0 ] && [ "$(runs ok)" = 1 ] || fail "a run that succeeds was run $(runs ok) times, status $status"

cmd vsock "$VSOCK" 1 0; run vsock
[ "$status" = 0 ] && [ "$(runs vsock)" = 2 ] || fail "a run that failed on the socket was run $(runs vsock) times, status $status"
grep -q 'running once more' "$work/vsock.err" || fail "the second run was not announced"

cmd other 'FAIL: TestSomething' 1 0; run other
[ "$status" = 1 ] && [ "$(runs other)" = 1 ] || fail "another failure was run $(runs other) times, status $status"

cmd twice "$VSOCK" 1 3; run twice
[ "$status" = 3 ] && [ "$(runs twice)" = 2 ] || fail "a run that fails twice was run $(runs twice) times, status $status"

# The message in a run that succeeds changes nothing.
cmd noise "$VSOCK" 0 0; run noise
[ "$status" = 0 ] && [ "$(runs noise)" = 1 ] || fail "a run that succeeded with the message was run $(runs noise) times"

echo "test-retry-on-vsock: ok"
