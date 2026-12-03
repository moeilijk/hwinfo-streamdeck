#!/usr/bin/env bash
# Puts the files this plugin shares with the other plugins in place: the
# Property Inspector pages, and the scripts and integration tests that do not
# name a product. They come from the module streamdeck-core, at the version
# go.mod names, and are not kept in this repository (.gitignore lists them).
#
#   bash scripts/core-assets.sh          copy the files into place
#   CORE_DIR=../streamdeck-core ...      take them from a local checkout
#
# Fails when .gitignore does not list exactly the files of the module, so a
# new shared file cannot end up committed here, or a removed one stay behind.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

module="github.com/moeilijk/streamdeck-core"
if [[ -n "${CORE_DIR:-}" ]]; then
  core="$(cd "$CORE_DIR" && pwd)"
else
  go mod download "$module"
  core="$(go list -m -f '{{.Dir}}' "$module")"
fi
[[ -d "$core/pi" ]] || { echo "core-assets: no pi/ in $core" >&2; exit 1; }

plugin_dir="$(ls -d ./*.sdPlugin | head -n 1)"
plugin_dir="${plugin_dir#./}"

# The files of the module and where each goes here.
list="$(
  (cd "$core" && find pi scripts tests/integration -type f | LC_ALL=C sort) |
    sed "s#^pi/#$plugin_dir/#"
)"

begin="# >>> streamdeck-core (scripts/core-assets.sh)"
end="# <<< streamdeck-core"
ignored="$(awk -v b="$begin" -v e="$end" '$0 == e { on = 0 } on { print substr($0, 2) } $0 == b { on = 1 }' .gitignore)"
if [[ "$ignored" != "$list" ]]; then
  echo "core-assets: .gitignore does not list the files of $module as it is now." >&2
  echo "Replace the block between the two streamdeck-core markers with:" >&2
  echo "$list" | sed 's#^#/#' >&2
  exit 1
fi

n=0
while IFS= read -r dest; do
  src="$core/${dest/#$plugin_dir\//pi/}"
  mkdir -p "$(dirname "$dest")"
  # The module cache is read-only; the copy is not.
  if ! cmp -s "$src" "$dest"; then
    rm -f "$dest"
    cp "$src" "$dest"
    n=$((n + 1))
  fi
  chmod u+w "$dest"
  # A Go module carries no file modes: a script arrives without its execute
  # bit, and some scripts start another one by its path.
  if [[ "$(head -c 2 "$dest" | tr -d '\0')" == "#!" ]]; then
    chmod +x "$dest"
  fi
done <<< "$list"
echo "core-assets: $(echo "$list" | wc -l) files from $core, $n updated"
