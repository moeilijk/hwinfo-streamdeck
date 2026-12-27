#!/usr/bin/env bash
# Test for scripts/build-release-binaries.sh: after a build only the builder
# image of that build and the one of this repository's Dockerfile are left.
# The container engine is a stub that records what it is asked to do.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
fail() { echo "test-build-release-binaries: $*" >&2; exit 1; }

cat > "$work/engine" <<'EOF'
#!/usr/bin/env bash
state="$(dirname "$0")"
case "$1" in
  image) exit 0 ;;
  build) echo "build" >> "$state/calls"; exit 0 ;;
  images) cat "$state/tags"; exit 0 ;;
  rmi) shift; printf '%s\n' "$@" >> "$state/removed"; exit "$(cat "$state/rmi-status")" ;;
  run)
    out=""
    while [ $# -gt 0 ]; do
      case "$1" in -v) case "$2" in *:/out) out="${2%:/out}" ;; esac; shift ;; esac
      shift
    done
    [ "$(cat "$state/run-status")" = 0 ] || exit 1
    echo plugin > "$out/hwinfo.exe"; echo bridge > "$out/hwinfo-bridge.exe"
    exit 0 ;;
esac
exit 2
EOF
chmod +x "$work/engine"

own="$(sha256sum "$ROOT/scripts/release-builder/Dockerfile" | cut -c1-12)"
run_build() {
  : > "$work/removed"
  CONTAINER_ENGINE="$work/engine" bash "$HERE/build-release-binaries.sh" --out "$work/out" "$@"
}
removed() { sort "$work/removed" | tr '\n' ' '; }

# 1. A build of this repository removes the images of older Dockerfiles.
printf '%s\n' "$own" 111111111111 222222222222 '<none>' > "$work/tags"
echo 0 > "$work/run-status"; echo 0 > "$work/rmi-status"
run_build >/dev/null || fail "the build failed"
[ "$(removed)" = "hwinfo-release-builder:111111111111 hwinfo-release-builder:222222222222 " ] ||
  fail "after a build the old images are not removed, removed: $(removed)"

# 2. A failed build removes nothing.
echo 1 > "$work/run-status"
if run_build >/dev/null 2>&1; then fail "a failed build was reported as a success"; fi
[ -z "$(removed)" ] || fail "a failed build removed: $(removed)"
echo 0 > "$work/run-status"

# 3. A build of another tree keeps its own image and the one of this
#    repository, and removes the rest.
mkdir -p "$work/tree/scripts/release-builder"
echo "FROM scratch" > "$work/tree/scripts/release-builder/Dockerfile"
printf 'GOBUILDFLAGS=-trimpath\n' > "$work/tree/Makefile"
other="$(sha256sum "$work/tree/scripts/release-builder/Dockerfile" | cut -c1-12)"
printf '%s\n' "$own" "$other" 333333333333 > "$work/tags"
run_build --src "$work/tree" >/dev/null || fail "the build of another tree failed"
[ "$(removed)" = "hwinfo-release-builder:333333333333 " ] ||
  fail "after a build of another tree, removed: $(removed)"

# 4. An image that cannot be removed does not fail the build.
printf '%s\n' "$own" 444444444444 > "$work/tags"
echo 1 > "$work/rmi-status"
run_build >/dev/null 2>&1 || fail "the build failed because an old image could not be removed"

echo "test-build-release-binaries: ok"
