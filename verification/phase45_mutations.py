#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("duplicate-cardinality", "roaring/roaring.go", "changed := b.containers[index].add(lowValue)\n\tif changed {", "changed := b.containers[index].add(lowValue)\n\tif true {"),
    ("array-bitmap-threshold", "roaring/roaring.go", "if c.count > arrayThreshold {", "if c.count >= arrayThreshold {"),
    ("inclusive-rank-mask", "roaring/roaring.go", "mask := ^uint64(0) >> (63 - (value & 63))", "mask := ^uint64(0) << (63 - (value & 63))"),
    ("bitset-select", "roaring/roaring.go", "for ; index > 0; index-- {\n\t\t\tword &= word - 1\n\t\t}", "for ; index >= 0; index-- {\n\t\t\tword &= word - 1\n\t\t}"),
    ("deep-clone", "roaring/roaring.go", "values: slices.Clone(c.values), words: slices.Clone(c.words)", "values: c.values, words: c.words"),
    ("difference-algebra", "roaring/algebra.go", "if op == union || op == difference || op == xor {", "if op == union || op == xor {"),
    ("xor-algebra", "roaring/algebra.go", "result.words[index] = left[index] ^ right[index]", "result.words[index] = left[index] | right[index]"),
]

for name, rel, old, new in MUTATIONS:
    path = ROOT / rel
    data = path.read_bytes()
    if data.count(old.encode()) != 1:
        raise RuntimeError(f"{name}: expected exactly one source match")
    try:
        path.write_bytes(data.replace(old.encode(), new.encode(), 1))
        proc = subprocess.run(["go", "test", "-count=1", "-timeout=30s", "./roaring"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=40)
        if proc.returncode == 0:
            print(f"{name}: SURVIVED")
            print(proc.stdout.decode()[-2000:])
            sys.exit(1)
        print(f"{name}: KILLED")
    finally:
        path.write_bytes(data)
print(f"Phase 45 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
