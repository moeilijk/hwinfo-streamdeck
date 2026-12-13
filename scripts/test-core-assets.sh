#!/usr/bin/env bash
# core-assets.sh takes the shared files from a Go module, which carries no
# file modes. A script that other scripts start by its path (av-check.sh runs
# defender-scan.sh that way) must still come out executable, also when it is
# put in place anew, as in a fresh clone.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

probe="scripts/defender-scan.sh"
[[ -f "$probe" ]] || { echo "test-core-assets: $probe is not there" >&2; exit 1; }
rm -f "$probe"
bash scripts/core-assets.sh >/dev/null

status=0
begin="# >>> streamdeck-core (scripts/core-assets.sh)"
end="# <<< streamdeck-core"
while IFS= read -r file; do
  [[ -f "$file" ]] || { echo "test-core-assets: $file is missing after core-assets.sh" >&2; status=1; continue; }
  if [[ "$(head -c 2 "$file" | tr -d '\0')" == "#!" && ! -x "$file" ]]; then
    echo "test-core-assets: $file starts with #! but is not executable" >&2
    status=1
  fi
done < <(awk -v b="$begin" -v e="$end" '$0 == e { on = 0 } on { print substr($0, 2) } $0 == b { on = 1 }' .gitignore)
[[ -x "$probe" ]] || { echo "test-core-assets: $probe was put back without its execute bit" >&2; status=1; }

# Every run fetches the newest tag of streamdeck-core: whatever go.mod named
# before, it names that tag afterwards, and a replace is gone. Tried on a copy
# of this repository, so go.mod here is left alone.
module="github.com/moeilijk/streamdeck-core"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
git ls-files -co --exclude-standard -z | xargs -0 cp --parents -t "$work" 2>/dev/null || true
tags="$(git ls-remote --tags --refs "https://$module" | sed 's#.*refs/tags/##' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V)"
newest="$(echo "$tags" | tail -n 1)"
older="$(echo "$tags" | tail -n 2 | head -n 1)"
[[ -n "$newest" && -n "$older" && "$newest" != "$older" ]] || { echo "test-core-assets: cannot read two tags of $module" >&2; exit 1; }
state() { (cd "$work" && GOWORK=off go mod edit -json | python3 -c '
import json, sys
m = json.load(sys.stdin)
req = next(r["Version"] for r in m["Require"] if r["Path"] == sys.argv[1])
rep = [r["New"]["Path"] for r in m.get("Replace") or [] if r["Old"]["Path"] == sys.argv[1]]
print(req, rep[0] if rep else "-")' "$module"); }
fetch() { (cd "$work" && env -u CORE_DIR "$@" bash scripts/core-assets.sh) > "$work/out" 2>&1; }

# An older tag and a replace that was left behind.
(cd "$work" && GOWORK=off go mod edit -require "$module@$older" -replace "$module=../nowhere")
fetch_status=0; fetch || fetch_status=$?
if [[ "$(state)" != "$newest -" ]]; then
  echo "test-core-assets: go.mod on $older with a replace is at '$(state)' after core-assets.sh, want '$newest -'" >&2
  cat "$work/out" >&2; status=1
fi
if [[ "$fetch_status" != "0" ]]; then
  echo "test-core-assets: core-assets.sh failed on a copy of this repository:" >&2
  cat "$work/out" >&2; status=1
fi

# The module can have other files than the last time, after a new tag or
# after a build with a local checkout. .gitignore follows, a file that is no
# longer of the module goes away, and the run passes.
block() { awk -v b="$begin" -v e="$end" '$0 == e { on = 0 } on { print substr($0, 2) } $0 == b { on = 1 }' "$work/.gitignore"; }
want="$(block)"
gone="scripts/no-longer-in-the-core.sh"
echo "#!/bin/sh" > "$work/$gone"
sed -i -e '\|^/scripts/defender-scan.sh$|d' -e "s|^$end\$|/$gone\n$end|" "$work/.gitignore"
rm -f "$work/scripts/defender-scan.sh"
if ! fetch; then
  echo "test-core-assets: core-assets.sh failed when the module had other files than .gitignore lists:" >&2
  cat "$work/out" >&2; status=1
fi
[[ "$(block)" == "$want" ]] || { echo "test-core-assets: .gitignore does not list the files of the module after the run" >&2; status=1; }
[[ ! -e "$work/$gone" ]] || { echo "test-core-assets: $gone is no longer of the module and stayed behind" >&2; status=1; }
[[ -x "$work/scripts/defender-scan.sh" ]] || { echo "test-core-assets: a file new in the module was not put in place" >&2; status=1; }

# A go.work of whoever builds does not change what is fetched.
printf 'go 1.26.0\n\nuse .\n' > "$work/go.work"
(cd "$work" && GOWORK=off go mod edit -require "$module@$older")
fetch GOWORK="$work/go.work" || true
[[ "$(state)" == "$newest -" ]] || { echo "test-core-assets: with a go.work go.mod is at '$(state)', want '$newest -'" >&2; status=1; }
rm -f "$work/go.work"

# Tags that cannot be read are a failure, and go.mod stays as it was.
(cd "$work" && GOWORK=off go mod edit -require "$module@$older")
if fetch CORE_REMOTE="$work/no-such-repository"; then
  echo "test-core-assets: core-assets.sh passed without tags to read" >&2; status=1
fi
[[ "$(state)" == "$older -" ]] || { echo "test-core-assets: go.mod changed to '$(state)' though the tags could not be read" >&2; status=1; }

# A local checkout, for a core change that has no tag yet.
core_copy="$(cd "$work" && GOWORK=off go list -m -f '{{.Dir}}' "$module@$newest" 2>/dev/null || true)"
if [[ -d "$core_copy" ]]; then
  (cd "$work" && CORE_DIR="$core_copy" bash scripts/core-assets.sh) > "$work/out" 2>&1 || true
  [[ "$(state)" == *" $core_copy" ]] || { echo "test-core-assets: with CORE_DIR go.mod is at '$(state)', want a replace to $core_copy" >&2; status=1; }
else
  echo "test-core-assets: $module $newest is not in the module cache" >&2; status=1
fi
[[ "$status" == "0" ]] && echo "test-core-assets: ok"
exit $status
