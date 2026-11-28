#!/usr/bin/env bash
# Test for the lock of scripts/defender-vm.sh: the VM directory is shared by
# several projects, so a second run has to wait for the first instead of
# using the same VM. Needs no VM: an empty VM directory makes "scan" stop at
# "no clean baseline", right after the lock.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
export DEFENDER_VM_DIR="$work/vm"
echo data > "$work/file"

# Free: no waiting, straight to the baseline check.
out=$(bash "$HERE/defender-vm.sh" scan "$work/file" 2>&1 || true)
if grep -q 'waiting for it to finish' <<< "$out" || ! grep -q 'no clean baseline' <<< "$out"; then
  echo "test-defender-vm-lock: unexpected output without another run:" >&2; echo "$out" >&2; exit 1
fi

# Held by another run for two seconds: the scan says so and waits that long.
mkdir -p "$DEFENDER_VM_DIR"
( flock 9; sleep 2 ) 9>"$DEFENDER_VM_DIR/lock" &
holder=$!
sleep 0.3
start=$(date +%s%N)
out=$(bash "$HERE/defender-vm.sh" scan "$work/file" 2>&1 || true)
elapsed_ms=$(( ($(date +%s%N) - start) / 1000000 ))
wait "$holder"
if ! grep -q 'another defender-vm run is using .*waiting for it to finish' <<< "$out"; then
  echo "test-defender-vm-lock: the second run did not report that it waits:" >&2; echo "$out" >&2; exit 1
fi
if [ "$elapsed_ms" -lt 1200 ]; then
  echo "test-defender-vm-lock: the second run went on after ${elapsed_ms} ms, while the lock was held" >&2; exit 1
fi
if ! grep -q 'no clean baseline' <<< "$out"; then
  echo "test-defender-vm-lock: the second run did not continue after the lock was released:" >&2; echo "$out" >&2; exit 1
fi
echo "test-defender-vm-lock: ok"
