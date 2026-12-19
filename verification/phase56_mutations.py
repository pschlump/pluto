#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 56's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BICONNECTED = "graph/biconnected.go"
THREAD_SAFE = "graph_ts/biconnected.go"
COLORING = "graph_coloring/graph_coloring.go"
MUTANTS = [
    ("parallel-parent-arc-misclassified", BICONNECTED, "arc.id == parentEdge[v]", "arc.to == parentEdge[v]"),
    ("visited-neighbor-uses-low-not-discovery", BICONNECTED, "if disc[w] < low[v] {\n\t\t\t\t\t\tlow[v] = disc[w]", "if low[w] < low[v] {\n\t\t\t\t\t\tlow[v] = low[w]"),
    ("nonroot-articulation-strict", BICONNECTED, "if parentEdge[p] != -1 && low[v] >= disc[p]", "if parentEdge[p] != -1 && low[v] > disc[p]"),
    ("every-root-is-articulation", BICONNECTED, "rootChildren > 1", "rootChildren > 0"),
    ("bridge-low-equal", BICONNECTED, "if low[v] > disc[p]", "if low[v] >= disc[p]"),
    ("component-split-strict", BICONNECTED, "if low[v] >= disc[p] {", "if low[v] > disc[p] {"),
    ("component-pop-ignores-edge", BICONNECTED, "if edgeID == id {\n\t\t\t\t\t\tbreak", "if false {\n\t\t\t\t\t\tbreak"),
    ("no-roots-visited", BICONNECTED, "for root := 0; root < n; root++ {\n\t\tif disc[root] != 0 {", "for root := 0; root < n; root++ {\n\t\tdisc[root] = 1\n\t\tif disc[root] != 0 {"),
    ("articulation-result-aliases", BICONNECTED, "return slices.Clone(b.articulationPoints)", "return b.articulationPoints"),
    ("component-rows-alias", BICONNECTED, "components[i] = slices.Clone(b.components[i])", "components[i] = b.components[i]"),
    ("thread-safe-biconnected-skips-read-lock", THREAD_SAFE, "\tg.lock.RLock()\n\tadj := g.snapshotAdj()\n\tg.lock.RUnlock()", "\tadj := g.snapshotAdj()"),
    ("color-result-aliases", COLORING, "return slices.Clone(a.colors)", "return a.colors"),
    ("greedy-forbidden-stamps-never-change", COLORING, "stamp := step + 1", "stamp := 0"),
    ("largest-degree-order-reversed", COLORING, "return len(adjacency[left]) > len(adjacency[right])", "return len(adjacency[left]) < len(adjacency[right])"),
    ("dsatur-prefers-larger-vertex-tie", COLORING, "return candidate < current", "return candidate > current"),
    ("validation-accepts-negative-colors", COLORING, "if color < 0 {\n\t\t\treturn fmt.Errorf(\"%w: vertex %d has color %d\", ErrNegativeColor, v, color)\n\t\t}", "if false {\n\t\t\treturn fmt.Errorf(\"%w: vertex %d has color %d\", ErrNegativeColor, v, color)\n\t\t}"),
]


def main():
    env = os.environ.copy()
    for name, rel, old, _ in MUTANTS:
        count = (ROOT / rel).read_text().count(old)
        if count != 1:
            raise RuntimeError(f"{name}: replacement count is {count}, want 1 in {rel}")
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p56-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "-race", "./graph", "./graph_ts", "./graph_coloring"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase56", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 56 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 56 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 56 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
