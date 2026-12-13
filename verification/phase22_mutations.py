#!/usr/bin/env python3
"""One-at-a-time Phase 22 generic-graph production mutation campaign."""

import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
MUTANTS = [
    ("ids-reused-after-removal", "generic_graph/config.go", "id := len(s.entries)", "id := s.active"),
    ("removed-node-stays-active", "generic_graph/config.go", "s.entries[id].active = false", "s.entries[id].active = true"),
    ("stale-index-reused-after-removal", "generic_graph/graph.go", "\t\tclear(a.index)", ""),
    ("index-empty-slot-keeps-probing", "generic_graph/graph.go", "if p == 0 {\n\t\t\treturn -1", "if false {\n\t\t\treturn -1"),
    ("index-new-position-off-by-one", "generic_graph/graph.go", "a.index[h] = int32(len(a.out))", "a.index[h] = int32(len(a.out)-1)"),
    ("duplicate-edge-accepted", "generic_graph/graph.go", "if g.find(u, v) >= 0 {", "if g.find(u, v) > 0 {"),
    ("undirected-reverse-edge-lost", "generic_graph/graph.go", "} else if u != v {\n\t\tg.pushOut(v, u, slot)", "} else if false {\n\t\tg.pushOut(v, u, slot)"),
    ("node-removal-edge-count-stale", "generic_graph/graph.go", "removed := len(a.out)", "removed := 0"),
    ("copy-window-not-capped", "generic_graph/graph.go", "window := backing[:n:n]", "window := backing[:n]"),
    ("arena-window-not-capped", "generic_graph/graph.go", "grown := a.chunk[:len(list):n]", "grown := a.chunk[:len(list)]"),
    ("value-slot-collapses-to-zero", "generic_graph/value_graph.go", "\tg.values[slot] = value\n\treturn nil", "\tg.values[0] = value\n\treturn nil"),
    ("removed-value-retained", "generic_graph/value_graph.go", "\tg.values[slot] = zero\n\treturn nil", "\treturn nil"),
    ("network-duplicate-identity-accepted", "generic_graph/network.go", "if _, found := n.edges.lookup(edge); found {", "if _, found := n.edges.lookup(edge); !found {"),
    ("network-removed-edge-stays-active", "generic_graph/network.go", "n.links[id].active = false\n\tn.edges.remove(edge)", "n.links[id].active = true\n\tn.edges.remove(edge)"),
    ("network-inactive-neighbor-returned", "generic_graph/network.go", "if !link.active {\n\t\t\tcontinue", "if false {\n\t\t\tcontinue"),
    ("bfs-deduplication-disabled", "generic_graph/traverser.go", "if _, added := visited.add(next); !added {", "if _, added := visited.add(next); added {"),
    ("transpose-keeps-orientation", "generic_graph/transform.go", "_ = result.AddEdge(pair.Target, pair.Source)", "_ = result.AddEdge(pair.Source, pair.Target)"),
    ("closure-cycle-strategy-adds-all-loops", "generic_graph/transform.go", "starts = g.SuccessorsSlice(node)", "starts = []N{node}"),
    ("immutable-snapshot-aliases-source", "generic_graph/immutable.go", "return &ImmutableGraph[N]{graph: graph.Copy()}", "return &ImmutableGraph[N]{graph: graph}"),
    ("dijkstra-directed-negative-nan-check-disabled", "generic_graph/adapter.go", "weighted := dijkstra.NewEdgeWeightedDigraph(len(result.nodes))\n\t\tfor pair := range graph.Edges() {\n\t\t\tweight, _ := graph.EdgeValue(pair.Source, pair.Target)\n\t\t\tif weight < 0 || math.IsNaN(weight) {", "weighted := dijkstra.NewEdgeWeightedDigraph(len(result.nodes))\n\t\tfor pair := range graph.Edges() {\n\t\t\tweight, _ := graph.EdgeValue(pair.Source, pair.Target)\n\t\t\tif false {"),
]


def run(cmd, cwd, timeout):
    try:
        result = subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, text=True, timeout=timeout)
        return result.returncode, result.stdout
    except subprocess.TimeoutExpired:
        return 124, ""


def main():
    failures = []
    with tempfile.TemporaryDirectory(prefix="pluto-phase22-mutations-") as tmp:
        work = pathlib.Path(tmp) / "repo"
        shutil.copytree(ROOT, work, ignore=shutil.ignore_patterns(".git"))
        start = int(os.environ.get("PHASE22_START", "0"))
        only = set(os.environ.get("PHASE22_ONLY", "").split(",")) - {""}
        for index, (name, rel, old, new) in enumerate(MUTANTS):
            if index < start or (only and name not in only):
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
            for cmd, timeout, label in [
                (["go", "test", "./generic_graph"], 90, "production tests"),
                (["go", "-C", "verification", "test", "-run", "Phase22", "-count=1", "."], 90, "Phase 22 regressions"),
                (["go", "-C", "verification/dafny", "test", "-run", "Phase22", "-count=1"], 240, "Phase 22 differential tests"),
            ]:
                code, _ = run(cmd, work, timeout)
                if code != 0:
                    killed = True
                    evidence = label + (" timeout" if code == 124 else "")
                    break
            print(f"{'KILL' if killed else 'SURVIVED'} {name}" + (f" ({evidence})" if evidence else ""), flush=True)
            if not killed:
                failures.append(name)
            path.write_text(original)
    print(f"Phase 22 mutation result: {len(MUTANTS)-len(failures)}/{len(MUTANTS)} killed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
