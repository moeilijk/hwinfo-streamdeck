#!/usr/bin/env bash
# Runs a command that starts Windows programs from WSL, and runs it once more
# when it fails with "UtilAcceptVsock ... accept4 failed 110".
#
#   bash scripts/retry-on-vsock.sh go test ./...
#
# That message is WSL giving up after 10 seconds on the socket to a new
# Windows process. Measured on 2 December 2026: the kernel logs "page
# allocation failure: order:7" in vmbus_alloc_ring at that moment, it could
# not get the 512 kB buffer of the socket in one piece. The run right after
# it succeeds. Any other failure is passed on as it is.
set -uo pipefail

out="$(mktemp)"
trap 'rm -f "$out"' EXIT

"$@" 2>&1 | tee "$out"
status=${PIPESTATUS[0]}
if [[ $status -ne 0 ]] && grep -q 'UtilAcceptVsock.*accept4 failed 110' "$out"; then
  echo "retry-on-vsock: WSL could not open the socket to a Windows process, running once more" >&2
  "$@"
  status=$?
fi
exit "$status"
