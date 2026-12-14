#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("aho-output-chain", "aho_corasick/aho_corasick.go", "current = m.nodes[current].outputLink", "current = 0"),
    ("aho-stream-offset", "aho_corasick/aho_corasick.go", "s.offset++\n\t\ts.state = s.matcher.advance(s.state, b)", "s.offset += 2\n\t\ts.state = s.matcher.advance(s.state, b)"),
    ("edit-substitution-cost", "edit_distance/edit_distance.go", "cost = 1", "cost = 2"),
    ("bm25-top-k-order", "bm25/bm25.go", "} else if betterHit(hit, results[0]) {", "} else if betterHit(results[0], hit) {"),
    ("rrf-earliest-rank", "rank_fusion/rank_fusion.go", "if _, duplicate := seen[id]; duplicate {\n\t\t\t\tcontinue\n\t\t\t}", "if _, duplicate := seen[id]; duplicate {\n\t\t\t\tresults[index].Score += list.Weight\n\t\t\t}"),
    ("rrf-score-order", "rank_fusion/rank_fusion.go", "return results[a].Score > results[b].Score", "return results[a].Score < results[b].Score"),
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
print(f"Phase 43 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
