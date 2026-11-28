#!/usr/bin/env python3
"""Test for scripts/defender-vm/summary.py: which verdict and exit code a
Defender VM report gets. The case that matters most: a file that is gone
after the copy without any Defender record is a failed scan, not a detection
and not a clean result (two runs on the shared VM once cleared each other's
files and the report called that a detection)."""
import importlib.util
import pathlib
import sys

sys.dont_write_bytecode = True  # keep scripts/defender-vm/__pycache__ out of the tree

path = pathlib.Path(__file__).parent / "defender-vm" / "summary.py"
spec = importlib.util.spec_from_file_location("summary", path)
summary = importlib.util.module_from_spec(spec)
spec.loader.exec_module(summary)


def report(files, threats=(), events=(), signatures="1.463.512.0"):
    return {
        "versions": {"platform": "4.18", "engine": "1.1", "signatures": signatures, "realtime": True},
        "cloud": {"maps": 2, "samples": 1, "blocklevel": 0},
        "maps": "ValidateMapsConnection successfully established a connection",
        "os": {"build": "26300", "version": "26H2", "ui": "en-US"},
        "files": list(files), "threats": list(threats), "events": list(events),
    }


present = lambda name, code=0: {"name": name, "present_after_copy": True, "scan_exit": code}
gone = lambda name: {"name": name, "present_after_copy": False}
threat = {"threat": "Trojan:Win32/Test", "resources": ["file:C:\\avscan\\in\\a.exe"], "time": "2026-11-28T19:00:00"}

cases = [
    ("all files scanned clean", report([present("a.exe"), present("b.exe")]), "", 0, "Result: clean"),
    ("MpCmdRun found a threat", report([present("a.exe", 2)]), "", 10, "Result: DETECTION"),
    ("removed on copy, with a threat record", report([gone("a.exe"), present("b.exe")], threats=[threat]), "", 10,
     "removed by real-time protection on copy"),
    ("removed on copy, with a detection event", report([gone("a.exe")], events=[{"id": 1116, "time": "t", "message": "m"}]), "", 10,
     "Result: DETECTION"),
    ("gone without any record", report([gone("pkg"), gone("a.exe"), present("b.exe")]), "", 1,
     "Result: FAILED, 2 file(s) were gone after the copy"),
    ("gone, only an unrelated event", report([gone("a.exe")], events=[{"id": 1122, "time": "t", "message": "m"}]), "", 1,
     "gone after the copy, without a Defender threat or event"),
    ("definitions below the floor", report([present("a.exe")], signatures="1.459.536.0"), "1.463.512.0", 1,
     "are older than the required 1.463.512.0"),
    ("definitions at the floor", report([present("a.exe")]), "1.463.512.0", 0, "Result: clean"),
    ("a threat counts even with stale definitions reported as failed", report([present("a.exe", 2)], signatures="1.0.0.0"), "1.463.512.0", 1,
     "the verdict above does not count"),
]

failed = 0
for name, rep, minsig, want_code, want_text in cases:
    lines, code = summary.summarize(rep, minsig)
    text = "\n".join(lines)
    if code != want_code or want_text not in text:
        failed += 1
        print(f"FAIL {name}: exit {code}, want {want_code}; text:\n{text}\n", file=sys.stderr)
    # A run with a file that is gone is never clean.
    if any(not f["present_after_copy"] for f in rep["files"]) and (code == 0 or "Result: clean" in text):
        failed += 1
        print(f"FAIL {name}: a missing file was reported as clean", file=sys.stderr)
if failed:
    sys.exit(1)
print("test-defender-vm-summary: ok")
