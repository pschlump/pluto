#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("bk-pruning-boundary", "bk_tree/bk_tree.go", "if difference <= radius {", "if difference < radius {"),
    ("bk-insertion-order", "bk_tree/bk_tree.go", "return ordered[a].order < ordered[b].order", "return ordered[a].order > ordered[b].order"),
    ("minhash-minimum", "minhash/minhash.go", "if candidate < b.values[index] {", "if candidate > b.values[index] {"),
    ("minhash-freeze-copy", "minhash/minhash.go", "values: slices.Clone(b.values)", "values: b.values"),
    ("minhash-empty-empty", "minhash/minhash.go", "return 1, nil", "return 0, nil"),
    ("minhash-compatibility-seed", "minhash/minhash.go", "s.Len() == other.Len() && s.Seed() == other.Seed()", "s.Len() == other.Len()"),
    ("lsh-band-insertion", "minhash/lsh.go", "i.buckets[band][hash] = append(i.buckets[band][hash], id)", "i.buckets[band][hash] = i.buckets[band][hash]"),
    ("lsh-candidate-order", "minhash/lsh.go", "return result[a].order < result[b].order", "return result[a].order > result[b].order"),
]

for name, rel, old, new in MUTATIONS:
    path = ROOT / rel
    data = path.read_bytes()
    if data.count(old.encode()) != 1:
        raise RuntimeError(f"{name}: expected exactly one source match")
    try:
        path.write_bytes(data.replace(old.encode(), new.encode(), 1))
        commands = [
            ["go", "test", "-count=1", "-timeout=30s", "./bk_tree", "./minhash"],
            ["go", "test", "-count=1", "-timeout=30s", "-run", "Phase46", "."],
        ]
        killed = False
        for command in commands:
            proc = subprocess.run(command, cwd=ROOT / "verification" if command[-1] == "." else ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=40)
            if proc.returncode != 0:
                killed = True
                break
        if not killed:
            print(f"{name}: SURVIVED")
            sys.exit(1)
        print(f"{name}: KILLED")
    finally:
        path.write_bytes(data)
print(f"Phase 46 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
