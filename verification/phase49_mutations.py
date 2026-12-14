#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / "r_tree/r_tree.go"
CASES = [
    ("bounds-order", "bounds.Xmin <= bounds.Xmax && bounds.Ymin <= bounds.Ymax &&", "bounds.Xmin >= bounds.Xmax && bounds.Ymin >= bounds.Ymax &&"),
    ("combine-minimum", "Xmin: min(a.Xmin, b.Xmin)", "Xmin: max(a.Xmin, b.Xmin)"),
    ("split-minimum", "if len(leftItems)+len(remaining) == minEntries {", "if len(leftItems)+len(remaining) == minEntries+1 {"),
    ("exact-delete", "candidate.bounds == bounds && equal(candidate.value, value)", "candidate.bounds.Intersects(bounds) && equal(candidate.value, value)"),
    ("overlap-query", "if !value.bounds.Intersects(query) {", "if value.bounds.Intersects(query) {"),
    ("root-condensation", "len(t.root.items) == 1", "len(t.root.items) == 2"),
    ("underflow-rebuild", "if !root && len(current.items) < minEntries {", "if !root && len(current.items) < minEntries-1 {"),
    ("insertion-order", "return matches[a].order < matches[b].order", "return matches[a].order > matches[b].order"),
]

def run(name, original, replacement):
    initial = SOURCE.read_bytes()
    if initial.count(original.encode()) != 1:
        raise RuntimeError(f"{name}: pattern count {initial.count(original.encode())}")
    SOURCE.write_bytes(initial.replace(original.encode(), replacement.encode(), 1))
    try:
        result = subprocess.run(["go", "test", "-count=1", "./r_tree", "./verification"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=90)
        killed = result.returncode != 0
        output = result.stdout.decode(errors="replace")
    except subprocess.TimeoutExpired as exc:
        killed = True
        output = (exc.stdout or b"").decode(errors="replace")
    finally:
        SOURCE.write_bytes(initial)
    print(f"{name}: {'killed' if killed else 'SURVIVED'}")
    return killed, output

failures = 0
for case in CASES:
    killed, output = run(*case)
    if not killed:
        failures += 1
        print(output[-4000:])
if failures:
    raise SystemExit(f"{failures} mutations survived")
