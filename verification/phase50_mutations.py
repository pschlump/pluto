#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / "hnsw/hnsw.go"
CASES = [
    ("add-vector-copy", "vector: slices.Clone(vector)", "vector: vector"),
    ("returned-vector-copy", "return slices.Clone(i.nodes[position].vector), nil", "return i.nodes[position].vector, nil"),
    ("level-cap", "return min(level, 64)", "return 0"),
    ("greedy-progress", "if distance < best || distance == best && neighbor < current {", "if distance <= best || distance == best && neighbor < current {"),
    ("visited-membership", "if _, exists := visited[neighbor]; exists {\n\t\t\t\tcontinue\n\t\t\t}\n", ""),
    ("candidate-bound", "if nearest.Len() > ef {", "if nearest.Len() >= ef {"),
    ("diversified-selection", "if distance < candidate.distance {", "if distance <= candidate.distance {"),
    ("base-degree-cap", "maxLinks *= 2", "maxLinks *= 1"),
    ("stable-result-order", "return candidates[a].order < candidates[b].order", "return candidates[a].order > candidates[b].order"),
    ("distance-validation", "if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 {", "if math.IsNaN(distance) || math.IsInf(distance, 0) {"),
]

def run(name, original, replacement):
    initial = SOURCE.read_bytes()
    if initial.count(original.encode()) != 1:
        raise RuntimeError(f"{name}: pattern count {initial.count(original.encode())}")
    SOURCE.write_bytes(initial.replace(original.encode(), replacement.encode(), 1))
    try:
        result = subprocess.run(["go", "test", "-count=1", "./hnsw", "./verification"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=90)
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
