#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 16's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("rb-rotate-left-child-lost", "rb_tree/rb_tree.go", "x.right = y.left", "x.right = nil"),
    ("rb-rotate-right-child-lost", "rb_tree/rb_tree.go", "x.left = y.right", "x.left = nil"),
    ("rb-rotate-left-wrong-parent", "rb_tree/rb_tree.go", "y.left.parent = x", "y.left.parent = y"),
    ("rb-insert-skips-fixup", "rb_tree/rb_tree.go", "tt.length++\n\ttt.insertFixup(z)", "tt.length++"),
    ("rb-insert-double-count", "rb_tree/rb_tree.go", "tt.length++", "tt.length += 2"),
    ("rb-delete-successor-right-lost", "rb_tree/rb_tree.go", "y.right = z.right", "y.right = z.left"),
    ("rb-delete-successor-color-inverted", "rb_tree/rb_tree.go", "y.red = z.red", "y.red = !z.red"),
    ("rb-delete-skips-fixup", "rb_tree/rb_tree.go", "if !yWasRed {\n\t\ttt.deleteFixup(x, xParent)\n\t}", "if false {\n\t\ttt.deleteFixup(x, xParent)\n\t}"),
    ("interval-fixmax-ignores-right", "interval_tree/interval_tree.go", "if r := n.right; r != nil && tt.cmp(r.maxHi, m) > 0", "if r := n.right; false && tt.cmp(r.maxHi, m) > 0"),
    ("interval-rotate-left-stale-pivot-max", "interval_tree/interval_tree.go", "x.parent = y\n\ttt.fixMax(x)\n\ttt.fixMax(y)\n}\n\n// rotateRight", "x.parent = y\n\ttt.fixMax(x)\n}\n\n// rotateRight"),
    ("interval-rotate-right-stale-pivot-max", "interval_tree/interval_tree.go", "x.parent = y\n\ttt.fixMax(x)\n\ttt.fixMax(y)\n}\n\n// -------------------------------------------------------------------------------------------------------\n// Insert", "x.parent = y\n\ttt.fixMax(x)\n}\n\n// -------------------------------------------------------------------------------------------------------\n// Insert"),
    ("interval-ancestor-max-uses-own-high", "interval_tree/interval_tree.go", "n.maxHi = z.iv.Hi", "n.maxHi = n.iv.Hi"),
    ("interval-any-overlap-excludes-touching", "interval_tree/query.go", "return tt.cmp(a.Lo, b.Hi) <= 0 && tt.cmp(b.Lo, a.Hi) <= 0", "return tt.cmp(a.Lo, b.Hi) < 0 && tt.cmp(b.Lo, a.Hi) < 0"),
    ("interval-overlaps-prunes-touching-subtree", "interval_tree/query.go", "if n.right != nil && tt.cmp(n.right.maxHi, iv.Lo) >= 0", "if n.right != nil && tt.cmp(n.right.maxHi, iv.Lo) > 0"),
]


def main():
    env = os.environ.copy()
    survivors = []
    start = int(env.get("PHASE16_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p16-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "./rb_tree", "./interval_tree"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-run", "Phase16", "-count=1", ".", "./dafny"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 16 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 16 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 16 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
