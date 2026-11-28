#!/usr/bin/env bash
# Test for scripts/fix-settings-title-alignment.ps1: a Settings tile whose
# title state was never edited is stored by Stream Deck as an empty object
# ("States":[{}]). The migration has to add the values there, and has to leave
# other actions and an already migrated state alone.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if command -v pwsh >/dev/null 2>&1; then
  ps=(pwsh -NoProfile -File)
  winpath() { printf '%s' "$1"; }
elif command -v powershell.exe >/dev/null 2>&1; then
  ps=(powershell.exe -NoProfile -ExecutionPolicy Bypass -File)
  winpath() { wslpath -w "$1"; }
else
  echo "test-fix-settings-title-alignment: no PowerShell found (pwsh or powershell.exe)" >&2
  exit 1
fi

work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
mkdir -p "$work/empty.sdProfile" "$work/partial.sdProfile" "$work/done.sdProfile"

# Empty state on the Settings tile, next to an action of another kind.
cat > "$work/empty.sdProfile/manifest.json" <<'JSON'
{"Controllers":[{"Actions":{"2,0":{"Name":"HWiNFO Settings","Settings":{"title":"Refresh Rate"},"State":0,"States":[{}],"UUID":"com.moeilijk.hwinfo.settings"},"0,0":{"Name":"Reading","State":0,"States":[{}],"UUID":"com.moeilijk.hwinfo.reading"}}}]}
JSON
# State that already has the properties, with other values.
cat > "$work/partial.sdProfile/manifest.json" <<'JSON'
{"Controllers":[{"Actions":{"1,1":{"State":0,"States":[{"TitleAlignment":"middle","FontSize":12,"Title":"","ShowTitle":true}],"UUID":"com.moeilijk.hwinfo.settings"}}}]}
JSON
# Already migrated: must not be rewritten.
cat > "$work/done.sdProfile/manifest.json" <<'JSON'
{"Controllers":[{"Actions":{"1,1":{"State":0,"States":[{"TitleAlignment":"top","FontSize":9,"Title":"Refresh Rate","ShowTitle":false}],"UUID":"com.moeilijk.hwinfo.settings"}}}]}
JSON
done_before=$(cat "$work/done.sdProfile/manifest.json")

out=$("${ps[@]}" "$(winpath "$HERE/fix-settings-title-alignment.ps1")" -ProfilesRoot "$(winpath "$work")" 2>&1 | tr -d '\r')
if ! grep -q 'updated_files=2 errors=0' <<< "$out"; then
  echo "test-fix-settings-title-alignment: unexpected result:" >&2
  echo "$out" >&2
  exit 1
fi

python3 - "$work" "$done_before" <<'PY'
import json, sys
work, done_before = sys.argv[1], sys.argv[2]
want = {"TitleAlignment": "top", "FontSize": 9, "Title": "Refresh Rate", "ShowTitle": False}
def actions(name):
    return json.load(open(f"{work}/{name}.sdProfile/manifest.json", encoding="utf-8-sig"))["Controllers"][0]["Actions"]
empty = actions("empty")
assert empty["2,0"]["States"] == [want], empty["2,0"]["States"]
assert empty["2,0"]["Settings"] == {"title": "Refresh Rate"}, "settings of the tile changed"
assert empty["0,0"]["States"] == [{}], "an action of another kind was changed"
assert actions("partial")["1,1"]["States"] == [want], actions("partial")["1,1"]["States"]
assert open(f"{work}/done.sdProfile/manifest.json").read().rstrip("\n") == done_before, "a migrated profile was rewritten"
PY
echo "test-fix-settings-title-alignment: ok"
