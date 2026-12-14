#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
CASES = [
    (ROOT / "roaring_ts/roaring_ts.go", "roaring-add-lock", "\tb.lock.Lock()\n\tdefer b.lock.Unlock()\n\treturn b.plain.Add(value)", "\treturn b.plain.Add(value)"),
    (ROOT / "roaring_ts/roaring_ts.go", "roaring-snapshot-lock", "\tb.lock.RLock()\n\tdefer b.lock.RUnlock()\n\treturn b.plain.Clone()", "\treturn b.plain.Clone()"),
    (ROOT / "cuckoo_filter_ts/cuckoo_filter_ts.go", "filter-insert-lock", "\tf.lock.Lock()\n\tdefer f.lock.Unlock()\n\treturn f.plain.Insert(value)", "\treturn f.plain.Insert(value)"),
    (ROOT / "cuckoo_filter_ts/cuckoo_filter_ts.go", "filter-read-lock", "\tf.lock.RLock()\n\tdefer f.lock.RUnlock()\n\treturn f.plain.Contains(value)", "\treturn f.plain.Contains(value)"),
    (ROOT / "r_tree_ts/r_tree_ts.go", "tree-insert-lock", "\tt.lock.Lock()\n\tdefer t.lock.Unlock()\n\treturn t.plain.Insert(bounds, value)", "\treturn t.plain.Insert(bounds, value)"),
    (ROOT / "r_tree_ts/r_tree_ts.go", "tree-overlap-lock", "\tt.lock.RLock()\n\tdefer t.lock.RUnlock()\n\treturn t.plain.Overlaps(query)", "\treturn t.plain.Overlaps(query)"),
    (ROOT / "r_tree_ts/r_tree_ts.go", "tree-all-lock", "\tt.lock.RLock()\n\tdefer t.lock.RUnlock()\n\treturn t.plain.All()", "\treturn t.plain.All()"),
]

def run(source, name, original, replacement):
    initial = source.read_bytes()
    if initial.count(original.encode()) != 1:
        raise RuntimeError(f"{name}: pattern count {initial.count(original.encode())}")
    source.write_bytes(initial.replace(original.encode(), replacement.encode(), 1))
    try:
        result = subprocess.run(["go", "test", "-race", "-count=1", "./roaring_ts", "./cuckoo_filter_ts", "./r_tree_ts", "./verification"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=90)
        killed = result.returncode != 0
        output = result.stdout.decode(errors="replace")
    except subprocess.TimeoutExpired as exc:
        killed = True
        output = (exc.stdout or b"").decode(errors="replace")
    finally:
        source.write_bytes(initial)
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
