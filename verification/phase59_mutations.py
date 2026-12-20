#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 59's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BST = "optimal_bst/optimal_bst.go"
POLYGON = "polygon_triangulation/polygon_triangulation.go"
TSP = "tsp/tsp.go"
MUTANTS = [
    ("bst-equal-cost-picks-highest-root", BST, "if candidate < best {", "if candidate <= best {"),
    ("bst-omits-gap-weights", BST, "weights[at(i, j-1)] + successful[j-1] + gaps[j]", "weights[at(i, j-1)] + successful[j-1]"),
    ("bst-empty-gap-cost-zero", BST, "costs[at(0, 0)] = gaps[0]", "costs[at(0, 0)] = 0"),
    ("bst-reconstruction-crosses-root", BST, "right: reconstruct(root+1, j),", "right: reconstruct(root, j),"),
    ("bst-adapter-postorder", BST, "\t\ttree.Insert(node.key)\n\t\tinsertPreorder(node.left)", "\t\tinsertPreorder(node.left)\n\t\ttree.Insert(node.key)"),
    ("polygon-equal-cost-picks-highest-split", POLYGON, "if candidate < best {", "if candidate <= best {"),
    ("polygon-callback-suppressed", POLYGON, "triangleCost := cost(vertices[i], vertices[k], vertices[j])", "triangleCost := 0.0"),
    ("polygon-right-subproblem-omitted", POLYGON, "\t\treconstruct(k, j)", "\t\t_ = k"),
    ("tsp-exact-loses-lexicographic-tie", TSP, "if total < best.cost || total == best.cost && lexLess(candidate.route, best.route) {", "if total < best.cost {"),
    ("tsp-two-opt-disabled", TSP, "if delta > 0 || delta == 0 {", "if true {"),
    ("tsp-nearest-neighbor-highest-tie", TSP, "if distance < best {", "if distance <= best {"),
    ("tsp-matrix-symmetry-unvalidated", TSP, "if m.distances[i*n+j] != m.distances[j*n+i] {", "if false {"),
    ("tsp-tour-route-aliases", TSP, "return Tour{route: append([]int(nil), route...), cost: m.tourCost(route)}, nil", "return Tour{route: route, cost: m.tourCost(route)}, nil"),
]


def main():
    env = os.environ.copy()
    for name, rel, old, _ in MUTANTS:
        count = (ROOT / rel).read_text().count(old)
        if count != 1:
            raise RuntimeError(f"{name}: replacement count is {count}, want 1 in {rel}")
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p59-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "-race", "./optimal_bst", "./polygon_triangulation", "./tsp"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase59", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 59 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 59 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 59 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
