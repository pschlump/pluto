#!/usr/bin/env python3
import os
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("global-max-adjacency-reversed", "global_mincut/global_mincut.go", "pick == -1 || conn[v] > conn[pick]", "pick == -1 || conn[v] < conn[pick]"),
    ("global-adjacency-subtracted", "global_mincut/global_mincut.go", "mat[v][u] += e.Weight", "mat[v][u] -= e.Weight"),
    ("global-connection-subtracted", "global_mincut/global_mincut.go", "conn[u] += mat[pick][u]", "conn[u] -= mat[pick][u]"),
    ("global-best-reversed", "global_mincut/global_mincut.go", "if conn[t] < best {", "if conn[t] > best {"),
    ("global-merge-overwrites", "global_mincut/global_mincut.go", "mat[s][u] += mat[t][u]", "mat[s][u] = mat[t][u]"),
    ("maxflow-forward-residual-added", "maxflow/flow_network.go", "return e.Capacity - e.Flow", "return e.Capacity + e.Flow"),
    ("maxflow-backward-residual-removed", "maxflow/flow_network.go", "if v == e.From {\n\t\treturn e.Flow\n\t}", "if v == e.From {\n\t\treturn 0\n\t}"),
    ("maxflow-forward-augment-reversed", "maxflow/flow_network.go", "} else {\n\t\tflow += delta\n\t}", "} else {\n\t\tflow -= delta\n\t}"),
    ("maxflow-bfs-zero-residual", "maxflow/ford_fulkerson.go", "e.ResidualCapacityTo(w) > 0", "e.ResidualCapacityTo(w) == 0"),
    ("maxflow-value-not-accumulated", "maxflow/ford_fulkerson.go", "ff.value += bottle", "ff.value = bottle"),
    ("bipartite-visited-reversed", "bipartite/bipartite.go", "if visited[w] {\n\t\t\tcontinue\n\t\t}", "if !visited[w] {\n\t\t\tcontinue\n\t\t}"),
    ("bipartite-augment-not-recorded", "bipartite/bipartite.go", "m.mate[v] = w\n\t\t\tm.mate[w] = v", "m.mate[v] = unmatched\n\t\t\tm.mate[w] = v"),
    ("hopcroft-layer-skipped", "bipartite/hopcroft_karp.go", "dist[u] = dist[v] + 1", "dist[u] = dist[v] + 2"),
    ("hopcroft-cardinality-decremented", "bipartite/hopcroft_karp.go", "m.cardinality++", "m.cardinality--"),
    ("bipartite-cover-inverted", "bipartite/bipartite.go", "m.inCover[v] = m.white[v] != inZ[v]", "m.inCover[v] = m.white[v] == inZ[v]"),
    ("assignment-minimum-reversed", "assignment_problem/assignment_problem.go", "if w < a.minW {", "if w > a.minW {"),
    ("assignment-row-relaxation-reversed", "assignment_problem/assignment_problem.go", "nd < a.distCol[j]", "nd > a.distCol[j]"),
    ("assignment-backward-relaxation-reversed", "assignment_problem/assignment_problem.go", "a.distCol[bestCol] < a.distRow[i]", "a.distCol[bestCol] > a.distRow[i]"),
    ("assignment-flip-not-recorded", "assignment_problem/assignment_problem.go", "a.xy[i] = j", "a.xy[i] = unmatched"),
    ("assignment-row-dual-subtracted", "assignment_problem/assignment_problem.go", "a.px[i] += a.distRow[i]", "a.px[i] -= a.distRow[i]"),
]


def run(cmd, cwd=ROOT, timeout=25):
    return subprocess.run(cmd, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=timeout)


def killed(package):
    try:
        result = run(["go", "test", "./"+package])
        if result.returncode != 0:
            return "production tests"
    except subprocess.TimeoutExpired:
        return "production tests timeout"
    try:
        result = run(["go", "test", "-run", "Phase24", "-count=1", "."], ROOT/"verification")
        if result.returncode != 0:
            return "Phase 24 regressions"
    except subprocess.TimeoutExpired:
        return "Phase 24 regressions timeout"
    try:
        result = run(["go", "test", "-run", "Phase24", "-count=1", "."], ROOT/"verification/dafny", timeout=90)
        if result.returncode != 0:
            return "Phase 24 differential tests"
    except subprocess.TimeoutExpired:
        return "Phase 24 differential tests timeout"
    return None


def main():
    selected = os.environ.get("PHASE24_ONLY")
    selected = set(selected.split(",")) if selected else None
    kills = 0
    for name, relative, old, new in MUTATIONS:
        if selected is not None and name not in selected:
            continue
        path = ROOT/relative
        original = path.read_bytes()
        try:
            text = original.decode()
            count = text.count(old)
            if count != 1:
                print(f"HARNESS ERROR {name}: replacement count {count}")
                continue
            path.write_text(text.replace(old, new))
            reason = killed(path.parent.name)
            if reason:
                kills += 1
                print(f"KILL {name} ({reason})", flush=True)
            else:
                print(f"SURVIVED {name}", flush=True)
        finally:
            path.write_bytes(original)
    total = len(selected) if selected is not None else len(MUTATIONS)
    print(f"Phase 24 mutation result: {kills}/{total} killed")
    return 0 if kills == total else 1


if __name__ == "__main__":
    sys.exit(main())
