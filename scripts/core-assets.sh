#!/usr/bin/env bash
# Fetches streamdeck-core and puts the files this plugin shares with the other
# plugins in place: the Property Inspector pages, and the scripts and
# integration tests that do not name a product. They are not kept in this
# repository (.gitignore lists them).
#
# Every build, test, deploy and release starts here, and every run fetches
# the newest tag of the module: go.mod is set to it, whatever it named before,
# and a replace is dropped. Nothing is compared to decide whether to fetch.
# The run fails when the tags cannot be read or when the module is not at the
# newest tag afterwards.
#
#   bash scripts/core-assets.sh          fetch the newest tag
#   CORE_DIR=../streamdeck-core ...      build with a local checkout instead,
#                                        for a core change that has no tag
#                                        yet: go.mod gets a replace to it
#
# The block of .gitignore between the two streamdeck-core markers is kept
# equal to the files of the module, so a shared file cannot end up committed
# here. A file the module no longer has is removed here.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

module="github.com/moeilijk/streamdeck-core"
# CORE_REMOTE is for the test of this script.
remote="${CORE_REMOTE:-https://github.com/moeilijk/streamdeck-core}"
# A go.work of whoever builds plays no part: go.mod says what is built.
export GOWORK=off
fail() { echo "core-assets: $*" >&2; exit 1; }

if [[ -n "${CORE_DIR:-}" ]]; then
  core="$(cd "$CORE_DIR" && pwd)"
  go mod edit -replace "$module=$core"
  go mod tidy
  echo "core-assets: local checkout $core (replace in go.mod)"
else
  # The tags come from the repository itself: the module proxy can be behind.
  tags="$(git ls-remote --tags --refs "$remote" | sed 's#.*refs/tags/##')" ||
    fail "cannot read the tags of $remote"
  newest="$(printf '%s\n' "$tags" | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n 1 || true)"
  [[ -n "$newest" ]] || fail "cannot read the tags of $remote"
  go mod edit -dropreplace "$module"
  GOPROXY=direct go get "$module@$newest"
  go mod tidy
  got="$(go list -m -f '{{.Version}}{{if .Replace}} replaced{{end}}' "$module")"
  [[ "$got" == "$newest" ]] || fail "$module is at $got after the fetch, the newest tag is $newest"
  core="$(go list -m -f '{{.Dir}}' "$module")"
  echo "core-assets: $module $newest"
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
grep -qxF "$begin" .gitignore && grep -qxF "$end" .gitignore ||
  fail ".gitignore has no streamdeck-core block ($begin ... $end)"
# A shared file never replaces a file this repository keeps itself.
while IFS= read -r dest; do
  if git ls-files --error-unmatch -- "$dest" >/dev/null 2>&1; then
    fail "$dest is a file of $module and is also kept in this repository: remove it here (git rm --cached)"
  fi
done <<< "$list"
if [[ "$ignored" != "$list" ]]; then
  # The module has other files than the last time: .gitignore follows, and a
  # file the module no longer has is taken away here.
  while IFS= read -r old; do
    [[ -n "$old" ]] || continue
    if ! grep -qxF -- "$old" <<< "$list"; then
      rm -f -- "$old"
      echo "core-assets: removed $old, no longer in $module"
    fi
  done <<< "$ignored"
  block="$(mktemp)"
  echo "$list" | sed 's#^#/#' > "$block"
  awk -v b="$begin" -v e="$end" -v block="$block" '
    $0 == e { on = 0 }
    !on { print }
    $0 == b { on = 1; while ((getline line < block) > 0) print line }
  ' .gitignore > .gitignore.core-assets
  mv .gitignore.core-assets .gitignore
  rm -f "$block"
  echo "core-assets: .gitignore lists the files of $module as it is now, commit it"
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
  # A Go module carries no file modes, so a script arrives without its
  # execute bit, while other scripts start it by its path.
  if [[ "$(head -c 2 "$dest" | tr -d '\0')" == "#!" ]]; then
    chmod +x "$dest"
  fi
done <<< "$list"
echo "core-assets: $(echo "$list" | wc -l) files from $core, $n updated"
