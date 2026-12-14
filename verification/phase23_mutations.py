#!/usr/bin/env python3
"""One-at-a-time Phase 23 weighted-graph production mutation campaign."""

import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
MUTANTS = [
    ("dijkstra-relax-equal", "dijkstra/dijkstra.go", "for _, e := range adj[v] {\n\t\t\tw := e.To\n\t\t\tif nd := d.distTo[v] + e.Weight; d.distTo[w] > nd {", "for _, e := range adj[v] {\n\t\t\tw := e.To\n\t\t\tif nd := d.distTo[v] + e.Weight; d.distTo[w] >= nd {"),
    ("dijkstra-queue-membership-reversed", "dijkstra/dijkstra.go", "for _, e := range adj[v] {\n\t\t\tw := e.To\n\t\t\tif nd := d.distTo[v] + e.Weight; d.distTo[w] > nd {\n\t\t\t\td.distTo[w] = nd\n\t\t\t\td.edgeTo[w] = e\n\t\t\t\td.hasEdge[w] = true\n\t\t\t\tif pq.Contains(w) {", "for _, e := range adj[v] {\n\t\t\tw := e.To\n\t\t\tif nd := d.distTo[v] + e.Weight; d.distTo[w] > nd {\n\t\t\t\td.distTo[w] = nd\n\t\t\t\td.edgeTo[w] = e\n\t\t\t\td.hasEdge[w] = true\n\t\t\t\tif !pq.Contains(w) {"),
    ("dijkstra-undirected-other-reversed", "dijkstra/dijkstra.go", "if v == e.V {\n\t\treturn e.W", "if v != e.V {\n\t\treturn e.W"),
    ("bellman-relax-equal", "bellman_ford/bellman_ford.go", "if nd := sp.distTo[v] + e.Weight; nd < sp.distTo[w] {", "if nd := sp.distTo[v] + e.Weight; nd <= sp.distTo[w] {"),
    ("bellman-queue-deduplication-disabled", "bellman_ford/bellman_ford.go", "if !onQueue[w] {", "if onQueue[w] {"),
    ("bellman-cycle-check-disabled", "bellman_ford/bellman_ford.go", "func findNegativeCycle(edgeTo []dijkstra.DirectedEdge, hasEdge []bool) []dijkstra.DirectedEdge {\n\tn := len(edgeTo)", "func findNegativeCycle(edgeTo []dijkstra.DirectedEdge, hasEdge []bool) []dijkstra.DirectedEdge {\n\treturn nil\n\tn := len(edgeTo)"),
    ("bellman-cycle-onstack-disabled", "bellman_ford/bellman_ford.go", "} else if onStack[w] {", "} else if false {"),
    ("dag-topological-cycle-disabled", "bellman_ford/acyclic.go", "} else if onStack[w] {", "} else if false {"),
    ("dag-shortest-relaxation-reversed", "bellman_ford/acyclic.go", "if nd := sp.distTo[v] + e.Weight; nd < sp.distTo[e.To] {", "if nd := sp.distTo[v] + e.Weight; nd > sp.distTo[e.To] {"),
    ("dag-longest-relaxation-reversed", "bellman_ford/acyclic.go", "if nd := lp.distTo[v] + e.Weight; nd > lp.distTo[e.To] {", "if nd := lp.distTo[v] + e.Weight; nd < lp.distTo[e.To] {"),
    ("floyd-parallel-maximum", "floyd_warshall/floyd_warshall.go", "if e.Weight < fw.dist[v][e.To] {", "if e.Weight > fw.dist[v][e.To] {"),
    ("floyd-relaxation-reversed", "floyd_warshall/floyd_warshall.go", "if nd := dvi + rowI[w]; nd < rowV[w] {", "if nd := dvi + rowI[w]; nd > rowV[w] {"),
    ("floyd-predecessor-not-updated", "floyd_warshall/floyd_warshall.go", "evRow[w] = eeRow[w]", "evRow[w] = evRow[w]"),
    ("floyd-negative-diagonal-disabled", "floyd_warshall/floyd_warshall.go", "if fw.dist[v][v] < 0 {", "if false {"),
    ("lazy-prim-stale-test-reversed", "mst/lazy_prim.go", "if marked[v] && marked[w] {", "if marked[v] || marked[w] {"),
    ("eager-prim-marked-filter-disabled", "mst/prim.go", "if marked[w] {\n\t\t\t\tcontinue", "if false {\n\t\t\t\tcontinue"),
    ("eager-prim-lighter-test-reversed", "mst/prim.go", "if e.Weight < distTo[w] {", "if e.Weight > distTo[w] {"),
    ("kruskal-union-test-reversed", "mst/kruskal.go", "if uf.Union(e.V, e.W) {", "if !uf.Union(e.V, e.W) {"),
    ("boruvka-crossing-test-reversed", "mst/boruvka.go", "if rw, _ := uf.Find(e.Other(v)); rw != r {", "if rw, _ := uf.Find(e.Other(v)); rw == r {"),
    ("boruvka-cheapest-test-reversed", "mst/boruvka.go", "if !hasCheapest[r] || e.Weight < cheapest[r].Weight {", "if !hasCheapest[r] || e.Weight > cheapest[r].Weight {"),
]


def run(cmd, cwd, timeout):
    try:
        result = subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, text=True, timeout=timeout)
        return result.returncode
    except subprocess.TimeoutExpired:
        return 124


def main():
    failures = []
    selected = []
    start = int(os.environ.get("PHASE23_START", "0"))
    only = set(os.environ.get("PHASE23_ONLY", "").split(",")) - {""}
    with tempfile.TemporaryDirectory(prefix="pluto-phase23-mutations-") as tmp:
        work = pathlib.Path(tmp) / "repo"
        shutil.copytree(ROOT, work, ignore=shutil.ignore_patterns(".git"))
        for index, (name, rel, old, new) in enumerate(MUTANTS):
            if index < start or (only and name not in only):
                continue
            selected.append(name)
            path = work / rel
            original = path.read_text()
            count = original.count(old)
            if count != 1:
                print(f"HARNESS ERROR {name}: replacement count {count}", flush=True)
                failures.append(name)
                continue
            path.write_text(original.replace(old, new))
            killed = False
            evidence = ""
            for cmd, timeout, label in [
                (["go", "test", "./dijkstra", "./bellman_ford", "./floyd_warshall", "./mst"], 90, "production tests"),
                (["go", "-C", "verification", "test", "-run", "Phase23", "-count=1", "."], 90, "Phase 23 regressions"),
                (["go", "-C", "verification/dafny", "test", "-run", "Phase23", "-count=1"], 240, "Phase 23 differential tests"),
            ]:
                code = run(cmd, work, timeout)
                if code != 0:
                    killed = True
                    evidence = label + (" timeout" if code == 124 else "")
                    break
            print(f"{'KILL' if killed else 'SURVIVED'} {name}" + (f" ({evidence})" if evidence else ""), flush=True)
            if not killed:
                failures.append(name)
            path.write_text(original)
    print(f"Phase 23 mutation result: {len(selected)-len(failures)}/{len(selected)} killed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
