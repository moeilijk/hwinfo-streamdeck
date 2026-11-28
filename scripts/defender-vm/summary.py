#!/usr/bin/env python3
"""Turns the report of a Defender VM scan into summary.md and an exit code.

Usage: summary.py <report.json> <summary.md> [<minimum signature version>]

Exit 0 clean, 10 detection, 1 the scan does not count.

A file that is gone after it was copied into the VM is a detection only when
Defender recorded one: a threat, or a detection event in its log. Without
such a record nothing says Defender judged the file. Either something else
removed it (two runs on the same VM cleared each other's files before the
script took a lock), or Defender removed it before a record existed. Both
mean the scan did not happen for that file, so the run fails. It is never
reported as clean and never as a detection.
"""
import json
import sys

# Defender events that record a detection or the action taken on one.
DETECTION_EVENTS = {1006, 1007, 1008, 1015, 1116, 1117, 1118, 1119, 1121}


def summarize(r, minsig):
    v, c = r["versions"], r["cloud"]
    ver = lambda x: tuple(int(n) for n in x.split("."))
    before = r.get("signatures_before", {}).get("version", "?")
    stale = bool(minsig) and ver(v["signatures"]) < ver(minsig)
    sig = f"signatures {v['signatures']} (updated {v.get('signatures_updated', '?')[:19]}, at boot {before}"
    sig += f", required at least {minsig}" if minsig else ""
    sig += ")"
    o = r.get("os", {})
    lines = ["# Defender VM scan", "",
             f"- Windows {o.get('build', '?')} ({o.get('version', '?')}, {o.get('ui', '?')})",
             f"- Platform {v['platform']}, engine {v['engine']}, {sig}, real-time protection {v['realtime']}",
             f"- Cloud: MAPS {c['maps']}, sample submission {c['samples']}, block level {c['blocklevel']}",
             f"- Cloud connection: {'ok' if 'ValidateMapsConnection successfully' in r['maps'] else 'NOT validated'}", ""]

    threats = r.get("threats") or []
    recorded = bool(threats) or any(e.get("id") in DETECTION_EVENTS for e in r.get("events") or [])
    found = any(f.get("scan_exit") == 2 for f in r["files"])
    gone = [f for f in r["files"] if not f["present_after_copy"]]
    unexplained = bool(gone) and not recorded

    for f in r["files"]:
        if not f["present_after_copy"]:
            if recorded:
                lines.append(f"- **{f['name']}**: removed by real-time protection on copy")
            else:
                lines.append(f"- **{f['name']}**: gone after the copy, without a Defender threat or event")
        else:
            verdict = "threat found" if f.get("scan_exit") == 2 else "clean" if f.get("scan_exit") == 0 else "error"
            lines.append(f"- **{f['name']}**: MpCmdRun exit {f.get('scan_exit')} ({verdict})")
    if threats:
        lines += ["", "## Detections"] + [f"- {t['threat']} on {t['resources']} at {t['time']}" for t in threats]

    detected = recorded or found
    if stale:
        lines += ["", f"Result: FAILED, definitions {v['signatures']} are older than the required {minsig}; the verdict above does not count"]
        code = 1
    elif detected:
        lines += ["", "Result: DETECTION"]
        code = 10
    elif unexplained:
        lines += ["", f"Result: FAILED, {len(gone)} file(s) were gone after the copy and Defender recorded no threat or event. "
                      "Either something else removed them (another run on this VM), or Defender removed them before a "
                      "record existed. These files were not scanned; this is not a clean result."]
        code = 1
    else:
        lines += ["", "Result: clean"]
        code = 0
    return lines, code


def main(argv):
    r = json.load(open(argv[1], encoding="utf-8-sig"))
    lines, code = summarize(r, argv[3] if len(argv) > 3 else "")
    open(argv[2], "w").write("\n".join(lines) + "\n")
    print("\n".join(lines))
    return code


if __name__ == "__main__":
    sys.exit(main(sys.argv))
