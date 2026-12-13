#!/usr/bin/env python3
"""One-at-a-time Phase 21 production mutation campaign."""

import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[1]

MUTANTS = [
    ("graph-reverse-adjacency-lost", "graph/graph.go", "\tg.adj[w] = append(g.adj[w], v)\n", ""),
    ("graph-bfs-distance-not-incremented", "graph/bfs.go", "p.dist[w] = p.dist[v] + 1", "p.dist[w] = p.dist[v]"),
    ("graph-components-merged", "graph/cc.go", "c.id[v] = c.count", "c.id[v] = 0"),
    ("graph-self-loop-cycle-ignored", "graph/cycle.go", "if v == w {\n\t\t\t\tc.cycle = []int{v, v}", "if false {\n\t\t\t\tc.cycle = []int{v, v}"),
    ("graph-tree-edge-not-recolored", "graph/twocolor.go", "tc.color[w] = !tc.color[v]", "tc.color[w] = tc.color[v]"),
    ("graph-euler-length-check-disabled", "graph/eulerian.go", "if len(cycle) != g.e+1 {", "if false {"),
    ("digraph-indegree-not-incremented", "digraph/digraph.go", "\tg.indeg[w]++\n", ""),
    ("digraph-reverse-keeps-direction", "digraph/digraph.go", "r.adj[w] = append(r.adj[w], v)", "r.adj[v] = append(r.adj[v], w)"),
    ("digraph-closure-marks-never-cleared", "digraph/closure.go", "\t\tclear(marked)\n", ""),
    ("digraph-kosaraju-order-reversed", "digraph/scc.go", "for _, v := range order.ReversePost() {", "for _, v := range order.Pre() {"),
    ("digraph-tarjan-lowlink-inverted", "digraph/tarjan_scc.go", "if s.low[w] < min {", "if s.low[w] > min {"),
    ("digraph-gabow-boundary-inverted", "digraph/gabow_scc.go", "for s.preorder[s.stack2[len(s.stack2)-1]] > s.preorder[w] {", "for s.preorder[s.stack2[len(s.stack2)-1]] < s.preorder[w] {"),
    ("digraph-topological-accepts-cycles", "digraph/topological.go", "if NewDirectedCycle(g).HasCycle() {", "if !NewDirectedCycle(g).HasCycle() {"),
    ("symbol-first-appearance-disabled", "symbol_graph/symbol_graph.go", "if _, ok := st[f]; !ok {", "if _, ok := st[f]; ok {"),
    ("symbol-first-neighbor-skipped", "symbol_graph/symbol_graph.go", "for _, f := range fs[1:] {", "for _, f := range fs[2:] {"),
    ("generator-strong-crossing-unrestricted", "internal/testgraphs/digraph.go", "if x != y && label[x] <= label[y] {", "if x != y {"),
]


def run(cmd, cwd, timeout):
    try:
        result = subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, text=True, timeout=timeout)
        return result.returncode, result.stdout
    except subprocess.TimeoutExpired as exc:
        return 124, (exc.stdout or "") if isinstance(exc.stdout, str) else ""


def main():
    failures = []
    with tempfile.TemporaryDirectory(prefix="pluto-phase21-mutations-") as tmp:
        work = pathlib.Path(tmp) / "repo"
        shutil.copytree(ROOT, work, ignore=shutil.ignore_patterns(".git"))
        start = int(os.environ.get("PHASE21_START", "0"))
        for index, (name, rel, old, new) in enumerate(MUTANTS):
            if index < start:
                continue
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
            commands = [
                (["go", "test", "./graph", "./digraph", "./symbol_graph", "./internal/testgraphs"], 90, "production tests"),
                (["go", "-C", "verification", "test", "-run", "Phase21", "-count=1", "."], 90, "Phase 21 regressions"),
                (["go", "-C", "verification/dafny", "test", "-run", "Phase21", "-count=1"], 240, "Phase 21 differential tests"),
            ]
            for cmd, timeout, label in commands:
                code, output = run(cmd, work, timeout)
                if code != 0:
                    killed = True
                    evidence = label + (" timeout" if code == 124 else "")
                    break
            if killed:
                print(f"KILL {name} ({evidence})", flush=True)
            else:
                print(f"SURVIVED {name}", flush=True)
                failures.append(name)
            path.write_text(original)
    print(f"Phase 21 mutation result: {len(MUTANTS)-len(failures)}/{len(MUTANTS)} killed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
