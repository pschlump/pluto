#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 15's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("avl-rotate-right-child-lost", "avl_tree/avl_tree.go", "z.left = y.right", "z.left = nil"),
    ("avl-rotate-left-child-lost", "avl_tree/avl_tree.go", "z.right = y.left", "z.right = nil"),
    ("avl-upsert-double-count", "avl_tree/avl_tree.go", "tt.length++", "tt.length += 2"),
    ("avl-upsert-skip-retrace", "avl_tree/avl_tree.go", "tt.length++\n\ttt.retrace(path[:n])", "tt.length++"),
    ("avl-remove-double-decrement", "avl_tree/avl_tree.go", "tt.length--", "tt.length -= 2"),
    ("avl-remove-successor-right-lost", "avl_tree/avl_tree.go", "*ml = m.right // the successor may have a right subtree", "*ml = m.left"),
    ("avl-remove-successor-parent-wrong-link", "avl_tree/avl_tree.go", "path[slot+1] = &m.right", "path[slot+1] = &m.left"),
    ("avl-floor-excludes-equal", "avl_tree/avl_tree.go", "switch c := tt.compare(key, cur.data); {\n\t\tcase c == 0:\n\t\t\treturn cur.data, true\n\t\tcase c > 0:", "switch c := tt.compare(key, cur.data); {\n\t\tcase c > 0:"),
    ("avl-ceil-excludes-equal", "avl_tree/avl_tree.go", "switch c := tt.compare(key, cur.data); {\n\t\tcase c == 0:\n\t\t\treturn cur.data, true\n\t\tcase c < 0:", "switch c := tt.compare(key, cur.data); {\n\t\tcase c < 0:"),
    ("avl-union-keeps-wrong-equal-element", "avl_tree/setop.go", "if union { // the later operand wins, as Insert would\n\t\t\t\tif dst != nil {\n\t\t\t\t\tdst[k].data = b[j]", "if union { // the later operand wins, as Insert would\n\t\t\t\tif dst != nil {\n\t\t\t\t\tdst[k].data = a[i]"),
    ("avl-intersection-becomes-difference", "avl_tree/setop.go", "if keepPresent {\n\t\t\t\tout = append(out, a[i])", "if !keepPresent {\n\t\t\t\tout = append(out, a[i])"),
    ("tree-set-range-excludes-upper", "tree_set/tree_set.go", "return ts.RangeOf(ranges.ClosedFunc(compare, lo, hi))", "return ts.RangeOf(ranges.ClosedOpenFunc(compare, lo, hi))"),
]


def main():
    env = os.environ.copy()
    survivors = []
    start = int(env.get("PHASE15_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p15-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            production = subprocess.run(["go", "test", "./avl_tree", "./tree_set"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            differential = subprocess.run(["go", "test", "-run", "Phase15", "-count=1", ".", "./dafny"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 15 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 15 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
