#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / "cuckoo_filter/cuckoo_filter.go"
ORIGINAL = SOURCE.read_bytes()
MUTATIONS = [
    ("alternate-xor", "return (index ^ mixed) & f.mask", "return (index | mixed) & f.mask", []),
    ("duplicate-limit", "if duplicates >= 2*bucketCapacity {", "if duplicates > 2*bucketCapacity {", []),
    ("kick-bound", "for kick := 0; kick < maxKicks; kick++ {", "for kick := 0; kick < 0; kick++ {", []),
    ("rollback-order", "for index := len(history) - 1; index >= 0; index-- {", "for index := 0; index < len(history); index++ {", []),
    ("insert-count", "\t\t\tf.count++\n\t\t\treturn true", "\t\t\treturn true", []),
    ("delete-count", "\t\t\t\tf.count--\n", "", []),
    ("clear-count", "\t\tf.count = 0\n", "", []),
]

def check(original, replacement):
    if ORIGINAL.count(original.encode()) != 1:
        raise RuntimeError(f"mutation pattern count {ORIGINAL.count(original.encode())}: {original!r}")
    SOURCE.write_bytes(ORIGINAL.replace(original.encode(), replacement.encode(), 1))
    try:
        result = subprocess.run(["go", "test", "-count=1", "./cuckoo_filter", "./verification"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=90)
        return result.returncode != 0, result.stdout.decode(errors="replace")
    except subprocess.TimeoutExpired as exc:
        return True, (exc.stdout or b"").decode(errors="replace")

try:
    failures = 0
    for name, original, replacement, _ in MUTATIONS:
        killed, output = check(original, replacement)
        print(f"{name}: {'killed' if killed else 'SURVIVED'}")
        if not killed:
            failures += 1
            print(output[-4000:])
    if failures:
        raise SystemExit(f"{failures} mutations survived")
finally:
    SOURCE.write_bytes(ORIGINAL)
