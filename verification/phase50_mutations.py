#!/usr/bin/env python3
from pathlib import Path
import os
import subprocess

ROOT = Path(__file__).resolve().parent.parent
CASES = [
    ("add-vector-copy", "hnsw/hnsw.go", "newNode.vector = slices.Clone(vector)", "newNode.vector = vector"),
    ("returned-vector-copy", "hnsw/hnsw.go", "return slices.Clone(node.vector)", "return node.vector"),
    ("level-cap", "hnsw/hnsw.go", "return min(level, 64)", "return 0"),
    ("greedy-progress", "hnsw/hnsw.go", "if distance < best || distance == best && neighbor < current {", "if distance <= best || distance == best && neighbor < current {"),
    ("visited-membership", "hnsw/hnsw.go", "if visited.marks[neighbor] == stamp {\n\t\t\t\tcontinue\n\t\t\t}\n", ""),
    ("candidate-bound", "hnsw/hnsw.go", "if nearest.Len() > ef {", "if nearest.Len() >= ef {"),
    ("diversified-selection", "hnsw/hnsw.go", "if distance < candidate.distance {", "if distance <= candidate.distance {"),
    ("base-degree-cap", "hnsw/hnsw.go", "maxLinks *= 2", "maxLinks *= 1"),
    ("stable-result-order", "hnsw/hnsw.go", "return a.order - b.order", "return b.order - a.order"),
    ("distance-validation", "hnsw/hnsw.go", "if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 {", "if math.IsNaN(distance) || math.IsInf(distance, 0) {"),
    ("first-entry-assignment", "hnsw/hnsw.go", "i.entry, i.maxLevel = position, newNode.level\n\t\treturn nil", "i.maxLevel = newNode.level\n\t\treturn nil"),
    ("float32-finite", "hnsw/hnsw.go", "if math.IsInf(float64(newNode.float32s[index]), 0) || math.IsNaN(float64(newNode.float32s[index])) {", "if false {"),
    ("memory-rejection", "hnsw/hnsw.go", "i.memoryBytes+estimate > i.config.MaxMemoryBytes", "i.memoryBytes+estimate < i.config.MaxMemoryBytes"),
    ("delete-tombstone", "hnsw/hnsw.go", "node.deleted = true", "node.deleted = false"),
    ("delete-live-id", "hnsw/hnsw.go", "delete(i.ids, id)", "_ = id"),
    ("all-skips-deleted", "hnsw/hnsw.go", "if !node.deleted && !yield(node.id) {", "if !yield(node.id) {"),
    ("exact-filter", "hnsw/hnsw.go", "node.deleted || accept != nil && !accept(node.id)", "node.deleted"),
    ("generation-clear", "hnsw/hnsw.go", "clear(buffer.marks)", "_ = buffer.marks"),
    ("snapshot-product-code", "hnsw/snapshot.go", "valid = err == nil && len(decoded) == config.Dim", "valid = len(decoded) >= 0 && (err == nil || len(node.PQCode) != 0)"),
    ("snapshot-float32-finite", "hnsw/snapshot.go", "valid = valid && !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)", "valid = valid && true"),
    ("snapshot-restore-skips-tombstone-ids", "hnsw/snapshot.go", "if !saved.Deleted {\n\t\t\tindex.ids[saved.ID] = position", "if true {\n\t\t\tindex.ids[saved.ID] = position"),
    ("snapshot-deleted-links", "hnsw/snapshot.go", "saved.Deleted && len(saved.Links) != 0", "saved.Deleted && false"),
    ("snapshot-degree-cap", "hnsw/snapshot.go", "if len(links) > maximum {", "if false {"),
    ("snapshot-self-link", "hnsw/snapshot.go", "linked == position", "linked == -1"),
    ("snapshot-target-level", "hnsw/snapshot.go", "snapshot.Nodes[linked].Level < level", "snapshot.Nodes[linked].Level < 0"),
    ("snapshot-normalized-config", "hnsw/snapshot.go", "maximum := index.config.M", "maximum := config.M"),
]


def run(name, relative, original, replacement):
    source = ROOT / relative
    initial = source.read_bytes()
    if initial.count(original.encode()) != 1:
        raise RuntimeError(f"{name}: pattern count {initial.count(original.encode())}")
    source.write_bytes(initial.replace(original.encode(), replacement.encode(), 1))
    try:
        commands = [
            (["go", "test", "-count=1", "./hnsw"], ROOT),
            (["go", "test", "-count=1", "-run", "Phase50", "."], ROOT / "verification"),
        ]
        output = ""
        killed = False
        for command, cwd in commands:
            try:
                result = subprocess.run(command, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=90)
                output += result.stdout.decode(errors="replace")
                if result.returncode != 0:
                    killed = True
                    break
            except subprocess.TimeoutExpired as exc:
                killed = True
                output += (exc.stdout or b"").decode(errors="replace")
                break
    finally:
        source.write_bytes(initial)
    print(f"{name}: {'killed' if killed else 'SURVIVED'}")
    return killed, output


failures = 0
only = set(filter(None, os.environ.get("PHASE50_ONLY", "").split(",")))
for case in CASES:
    if only and case[0] not in only:
        continue
    killed, output = run(*case)
    if not killed:
        failures += 1
        print(output[-4000:])
if failures:
    raise SystemExit(f"{failures} mutations survived")
