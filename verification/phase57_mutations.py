#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 57's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SOURCE = "b_tree/split_join.go"
MUTANTS = [
    ("split-drops-pivot", SOURCE, "right = &BTreeNode[T]{keys: append([]T(nil), n.keys[i:]...), size: len(n.keys) - i}", "right = &BTreeNode[T]{keys: append([]T(nil), n.keys[i+1:]...), size: len(n.keys) - i - 1}"),
    ("split-duplicates-left-spine-child", SOURCE, "for j := i - 1; j >= 0; j-- {", "for j := i; j >= 0; j-- {"),
    ("split-duplicates-right-spine-child", SOURCE, "for j := i + 1; j < len(n.children); j++ {", "for j := i; j < len(n.children); j++ {"),
    ("equal-height-join-wrong-height", SOURCE, "return root, leftHeight + 1", "return root, leftHeight"),
    ("left-join-uses-left-spine", SOURCE, "return tt.joinTaller(left, leftHeight, right, rightHeight, median, true)", "return tt.joinTaller(left, leftHeight, right, rightHeight, median, false)"),
    ("combine-omits-median", SOURCE, "keys = append(keys, median)", "keys = keys"),
    ("combine-loses-split-child", SOURCE, "merged.children = append([]*BTreeNode[T](nil), children[:mid+1]...)", "merged.children = append([]*BTreeNode[T](nil), children[:mid]...)"),
    ("overflow-unbalanced-median", SOURCE, "mid := order / 2", "mid := order - 1"),
    ("attach-drops-right-child", SOURCE, "parent.children[index+1] = right", "parent.children[index+1] = left"),
    ("join-size-counts-only-left", SOURCE, "total := left.length + right.length", "total := left.length"),
    ("join-keeps-right-input-active", SOURCE, "right.root = nil\n\tright.length = 0", "right.length = 0"),
    ("split-keeps-source-root", SOURCE, "tt.root = nil\n\ttt.length = 0", "tt.length = 0"),
    ("join-accepts-equal-boundary", SOURCE, "if left.compare(leftMax, rightMin) >= 0 {", "if left.compare(leftMax, rightMin) > 0 {"),
    ("join-accepts-same-tree", SOURCE, "if left == right {\n\t\treturn nil, ErrSameTree\n\t}", "if false {\n\t\treturn nil, ErrSameTree\n\t}"),
]


def main():
    env = os.environ.copy()
    for name, rel, old, _ in MUTANTS:
        count = (ROOT / rel).read_text().count(old)
        if count != 1:
            raise RuntimeError(f"{name}: replacement count is {count}, want 1 in {rel}")
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p57-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "-race", "./b_tree"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase57", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 57 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 57 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 57 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
