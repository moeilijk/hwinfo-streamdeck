#!/usr/bin/env bash
# Antivirus check for a release package (lhm-streamdeck #93, hwinfo-streamdeck #116).
#
# Scans a .streamDeckPlugin package and the executables it contains (every
# PE or ELF file directly inside the .sdPlugin directory, whatever its name):
#   1. Microsoft Defender engine with current definitions, offline, via
#      scripts/defender-scan.sh. Always runs and is the hard gate.
#   1b. The real Defender, cloud protection included, in the QEMU/KVM test VM
#      via scripts/defender-vm.sh when a clean baseline exists.
#   2. VirusTotal hash lookup via scripts/virustotal-file.js when
#      VIRUSTOTAL_APIKEY is set (upload only with --upload).
#   3. OPSWAT MetaDefender Cloud and Kaspersky OpenTIP via
#      scripts/av-online-check.js when their keys are set (upload only with
#      --upload).
# Reports go to build/av-reports/<package>-<timestamp>/ with a summary.md.
# API keys (VIRUSTOTAL_APIKEY, METADEFENDER_APIKEY, OPENTIP_APIKEY) come from the
# environment or from $AV_CHECK_ENV, default ~/.config/av-check/av.env
# (KEY=value lines). That file is shared by every project that uses this check
# and stays outside the repositories.
#
# Usage: scripts/av-check.sh [--upload] [--reanalyze] [--offline] [--update] [package]
#        scripts/av-check.sh --list-files [package]
#   package      defaults to the newest build/<plugin id>-*.streamDeckPlugin
#   --upload     allow submitting unknown files to the online services
#   --reanalyze  ask VirusTotal to rescan files it already knows (no upload)
#   --offline    skip the online services
#   --update     force a definitions download for the Defender scan
#   --list-files only print the files that would be scanned, one per line
# Exit: 0 clean, 10 at least one detection, 1 a scan could not be completed.
set -uo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/product.env"

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"

env_file="${AV_CHECK_ENV:-$HOME/.config/av-check/av.env}"
if [ -r "$env_file" ]; then
  set -a; . "$env_file"; set +a
fi

upload=0; offline=0; reanalyze=0; listonly=0; update=()
while [ $# -gt 0 ]; do
  case "$1" in
    --upload) upload=1; shift ;;
    --reanalyze) reanalyze=1; shift ;;
    --offline) offline=1; shift ;;
    --update) update=(--update); shift ;;
    --list-files) listonly=1; shift ;;
    -*) echo "unknown option: $1" >&2; exit 1 ;;
    *) break ;;
  esac
done

pkg="${1:-}"
if [ -z "$pkg" ]; then
  pkg=$(ls -t "$ROOT"/build/"$PRODUCT_ID"-*.streamDeckPlugin 2>/dev/null | head -1)
  [ -n "$pkg" ] || { echo "no package in build/; run make release or pass a path" >&2; exit 1; }
fi
[ -r "$pkg" ] || { echo "cannot read package: $pkg" >&2; exit 1; }
pkg=$(readlink -f "$pkg")
pkgname=$(basename "$pkg" .streamDeckPlugin)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Extract the executables: entries directly inside the .sdPlugin directory
# whose content is a PE ("MZ") or ELF image. Names are not assumed, so a
# binary that does not belong in the package is scanned as well.
files=("$pkg")
while IFS= read -r entry; do
  unzip -q -j -o "$pkg" "$entry" -d "$work" || { echo "cannot extract $entry from $pkg" >&2; exit 1; }
  f="$work/$(basename "$entry")"
  magic=$(head -c 4 "$f" | od -An -c | tr -d ' ')
  case "$magic" in
    MZ*|177ELF) files+=("$f") ;;
    *) rm -f "$f" ;;
  esac
done < <(unzip -Z1 "$pkg" | grep -E '^[^/]+\.sdPlugin/[^/]+$')
if [ ${#files[@]} -lt 2 ]; then
  echo "package contains no executables directly inside its .sdPlugin directory: $pkg" >&2
  exit 1
fi

if [ $listonly = 1 ]; then
  printf '%s\n' "${files[@]}" | sed "s|^$work/||"
  exit 0
fi

stamp=$(date +%Y%m%d-%H%M%S)
report="$ROOT/build/av-reports/$pkgname-$stamp"
mkdir -p "$report"

{
  echo "# Antivirus check: $pkgname"
  echo
  echo "Date: $(date -u +'%Y-%m-%d %H:%M UTC')"
  echo
  echo "## Files"
  echo
  echo '```'
  sha256sum "${files[@]}" | sed "s|$work/||; s|$ROOT/||"
  echo '```'
  echo
} > "$report/summary.md"

detections=0
errors=0
note() { echo "$*" | tee -a "$report/summary.md"; }

# 1. Defender, offline engine.
note "## Microsoft Defender engine (offline)"
note ""
"$HERE/defender-scan.sh" "${update[@]}" "${files[@]}" 2>&1 | sed "s|^Z:||; s|^$work/||; s|^$ROOT/||" | tee "$report/defender.txt"
rc=${PIPESTATUS[0]}
case $rc in
  0)  note "Result: clean." ;;
  10) note "Result: DETECTION, see defender.txt."; detections=$((detections+1)) ;;
  *)  note "Result: scan failed (exit $rc), see defender.txt."; errors=$((errors+1)) ;;
esac
grep -E "^defender-scan: engine" "$report/defender.txt" | sed 's/^defender-scan: /Versions: /' >> "$report/summary.md"
# The definitions the offline engine just downloaded are the floor for the VM.
offline_defs=$(sed -n 's/^defender-scan: engine .*, definitions \([0-9.]*\),.*/\1/p' "$report/defender.txt" | head -1)
note ""

# 1b. The real Defender, cloud protection included, in the QEMU/KVM test VM
#     (scripts/defender-vm.sh) when a clean baseline exists.
note "## Microsoft Defender in the test VM (cloud protection)"
note ""
vmdir="${DEFENDER_VM_DIR:-$HOME/.cache/defender-vm}"
if [ ! -f "$vmdir/clean.stamp" ]; then
  note "Skipped: no VM baseline in $vmdir (see scripts/defender-vm.sh create/prepare/clean)."
else
  vmopts=()
  [ -n "$offline_defs" ] && vmopts=(--min-signatures "$offline_defs")
  "$HERE/defender-vm.sh" scan --out "$report/defender-vm" "${vmopts[@]}" "${files[@]}" 2>&1 | tee "$report/defender-vm-run.txt"
  rc=${PIPESTATUS[0]}
  case $rc in
    0)  note "Result: clean." ;;
    10) note "Result: DETECTION, see defender-vm/summary.md."; detections=$((detections+1)) ;;
    *)  note "Result: VM scan FAILED (exit $rc; stale definitions or no report), see defender-vm/summary.md and defender-vm-run.txt. This is not a clean result."; errors=$((errors+1)) ;;
  esac
  [ -f "$report/defender-vm/summary.md" ] && sed -n '3,4p' "$report/defender-vm/summary.md" >> "$report/summary.md"
fi
note ""

if [ $offline = 1 ]; then
  note "Online services skipped (--offline)."
else
  # 2. VirusTotal.
  note "## VirusTotal"
  note ""
  if [ -z "${VT_API_KEY:-${VIRUSTOTAL_API_KEY:-${VIRUSTOTAL_APIKEY:-}}}" ]; then
    note "Skipped: VIRUSTOTAL_APIKEY not set."
  else
    vtopts=()
    [ $upload = 1 ] && vtopts=(--upload-missing --wait)
    [ $reanalyze = 1 ] && vtopts+=(--reanalyze --wait)
    node "$HERE/virustotal-file.js" "${vtopts[@]}" "${files[@]}" 2>&1 | sed "s|$work/||" | tee "$report/virustotal.txt"
    rc=${PIPESTATUS[0]}
    if [ $rc -ne 0 ]; then
      note "Result: lookup failed (exit $rc), see virustotal.txt."; errors=$((errors+1))
    elif grep -E "^stats: .*malicious=[1-9]" "$report/virustotal.txt" >/dev/null; then
      note "Result: DETECTION, see virustotal.txt."; detections=$((detections+1))
    elif grep -E "^stats: " "$report/virustotal.txt" >/dev/null; then
      note "Result: clean for the files VirusTotal knows."
    else
      note "Result: no report (files not known to VirusTotal; rerun with --upload to submit)."
    fi
  fi
  note ""

  # 3. MetaDefender and OpenTIP.
  note "## OPSWAT MetaDefender Cloud and Kaspersky OpenTIP"
  note ""
  olopts=(--json-out "$report")
  [ $upload = 1 ] && olopts+=(--upload)
  node "$HERE/av-online-check.js" "${olopts[@]}" "${files[@]}" 2>&1 | sed "s|$work/||" | tee "$report/online.txt"
  rc=${PIPESTATUS[0]}
  case $rc in
    0)  note "Result: clean or skipped, see online.txt." ;;
    10) note "Result: DETECTION, see online.txt."; detections=$((detections+1)) ;;
    *)  note "Result: request failed (exit $rc), see online.txt."; errors=$((errors+1)) ;;
  esac
  # A detection from one service must not hide that another lookup never ran.
  if grep -q '^INCOMPLETE:' "$report/online.txt"; then
    note "Warning: $(grep -m1 '^INCOMPLETE:' "$report/online.txt")"
    errors=$((errors+1))
  fi
  note ""
fi

note "## Verdict"
note ""
if [ $detections -gt 0 ]; then
  note "DETECTIONS in $detections scan(s). Do not publish; see the report files in $report."
  exit 10
elif [ $errors -gt 0 ]; then
  note "INCOMPLETE: $errors scan(s) failed. Report: $report"
  exit 1
else
  note "Clean. Report: $report"
  exit 0
fi
