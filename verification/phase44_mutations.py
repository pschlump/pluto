#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("astar-stale-entry", "astar/astar.go", "!discovered || current.cost != known", "!discovered || current.cost <= known"),
    ("astar-negative-cost", "astar/astar.go", "if edge.Cost < 0 {", "if edge.Cost <= 0 {"),
    ("astar-frontier-priority", "astar/astar.go", "priority := candidate + estimate", "priority := candidate"),
    ("astar-reopening", "astar/astar.go", "if exists && candidate >= old {", "if exists && candidate > old {"),
    ("vector-stable-order", "vector_search/vector_search.go", "return hits[a].Distance < hits[b].Distance", "return hits[a].Distance <= hits[b].Distance"),
    ("vector-top-k", "vector_search/vector_search.go", "return hits[:min(k, len(hits))], nil", "return hits[:min(k+1, len(hits))], nil"),
]

for name, rel, old, new in MUTATIONS:
    path = ROOT / rel
    data = path.read_bytes()
    if data.count(old.encode()) != 1:
        raise RuntimeError(f"{name}: expected exactly one source match")
    try:
        path.write_bytes(data.replace(old.encode(), new.encode(), 1))
        proc = subprocess.run(["go", "test", "-count=1", "-timeout=30s", "./" + rel.split("/")[0]], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=40)
        if proc.returncode == 0:
            print(f"{name}: SURVIVED")
            print(proc.stdout.decode()[-2000:])
            sys.exit(1)
        print(f"{name}: KILLED")
    finally:
        path.write_bytes(data)
print(f"Phase 44 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
