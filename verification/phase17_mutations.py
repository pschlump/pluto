#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 17's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("btree-split-wrong-median", "b_tree/b_tree.go", "median = x.keys[mid]", "median = x.keys[0]"),
    ("btree-split-drops-right-key", "b_tree/b_tree.go", "right.keys = append(right.keys, x.keys[mid+1:]...)", "right.keys = append(right.keys, x.keys[mid+2:]...)"),
    ("btree-split-drops-right-child", "b_tree/b_tree.go", "right.children = append(right.children, x.children[mid+1:]...)", "right.children = append(right.children, x.children[mid+2:]...)"),
    ("btree-promotion-loses-right-subtree", "b_tree/b_tree.go", "x.children[i+1] = r", "x.children[i+1] = x.children[i]"),
    ("btree-insert-double-count", "b_tree/b_tree.go", "tt.length++", "tt.length += 2"),
    ("btree-delete-keeps-target", "b_tree/b_tree.go", "x.keys[i] = pred", "x.keys[i] = find"),
    ("btree-delete-skips-underflow-repair", "b_tree/b_tree.go", "if !tt.deleteRec(x.children[i], find) {\n\t\treturn false\n\t}\n\tx.size--\n\ttt.fixUnderflow(x, i)", "if !tt.deleteRec(x.children[i], find) {\n\t\treturn false\n\t}\n\tx.size--"),
    ("btree-merge-drops-separator", "b_tree/b_tree.go", "a.keys = append(a.keys, x.keys[i])", "a.keys = append(a.keys, b.keys[:0]...)"),
    ("btree-shrinks-nonempty-root", "b_tree/b_tree.go", "if tt.root == nil || len(tt.root.keys) > 0 {", "if tt.root == nil {"),
    ("skip-new-node-span-wrong", "skip_list/skip_list.go", "node.span[i] = update[i].span[i] - (rank[0] - rank[i])", "node.span[i] = update[i].span[i] - (rank[0] + rank[i])"),
    ("skip-predecessor-span-missing-new-node", "skip_list/skip_list.go", "update[i].span[i] = (rank[0] - rank[i]) + 1", "update[i].span[i] = rank[0] - rank[i]"),
    ("skip-bypass-span-double-count", "skip_list/skip_list.go", "update[i].span[i]++", "update[i].span[i] += 2"),
    ("skip-splice-interior-span-grows", "skip_list/range.go", "update[i].span[i] -= k", "update[i].span[i] += k"),
    ("skip-splice-run-keeps-removed-span", "skip_list/range.go", "update[i].span[i] += sum - k", "update[i].span[i] += sum"),
    ("skip-range-excludes-upper-bound", "skip_list/range.go", "for last.forward[0] != nil && tt.cmp(last.forward[0].data, hi) <= 0 {", "for last.forward[0] != nil && tt.cmp(last.forward[0].data, hi) < 0 {"),
    ("skip-rank-delete-clamps-too-low", "skip_list/range.go", "stop = tt.length - 1", "stop = tt.length - 2"),
]


def main():
    env = os.environ.copy()
    survivors = []
    start = int(env.get("PHASE17_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p17-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "./b_tree", "./skip_list"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-run", "Phase17", "-count=1", ".", "./dafny"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 17 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 17 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 17 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
