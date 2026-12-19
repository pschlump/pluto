#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 55's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SOURCE = "ordered_tree/ordered_tree.go"
ITER = "ordered_tree/iter.go"
MUTANTS = [
    ("cross-tree-rebind-only-root", SOURCE, "node.owner = owner\n\t\tcount++", "if node == root {\n\t\t\tnode.owner = owner\n\t\t}\n\t\tcount++"),
    ("attached-size-is-zero", SOURCE, "node.owner = owner\n\t\tcount++", "node.owner = owner"),
    ("detach-subtracts-one-not-subtree", SOURCE, "t.size -= size", "t.size--"),
    ("append-omits-forward-link", SOURCE, "parent.lastChild.nextSibling = child", "parent.lastChild.nextSibling = nil"),
    ("middle-insert-omits-previous-link", SOURCE, "prev.nextSibling = child", "prev.nextSibling = next"),
    ("detach-keeps-root-next-sibling", SOURCE, "node.nextSibling = nil\n\tparent.childCount--", "parent.childCount--"),
    ("clear-keeps-root-attached", SOURCE, "t.root = nil\n\tt.size = 0", "t.root = t.root\n\tt.size = 0"),
    ("append-index-is-rejected", SOURCE, "index < 0 || index > parent.childCount", "index < 0 || index >= parent.childCount"),
    ("preorder-reverses-child-order", ITER, "for child := node.lastChild; child != nil; child = child.prevSibling {", "for child := node.firstChild; child != nil; child = child.nextSibling {"),
    ("preorder-ignores-early-stop", ITER, "if !yield(node.value) {\n\t\t\t\treturn\n\t\t\t}\n\t\t\tfor child := node.lastChild", "if false {\n\t\t\t\treturn\n\t\t\t}\n\t\t\tfor child := node.lastChild"),
    ("level-order-reverses-child-order", ITER, "for child := node.firstChild; child != nil; child = child.nextSibling {", "for child := node.lastChild; child != nil; child = child.prevSibling {"),
    ("postorder-revisits-first-child", ITER, "next = visited.nextSibling", "next = visited.firstChild"),
]


def main():
    env = os.environ.copy()
    for name, rel, old, _ in MUTANTS:
        count = (ROOT / rel).read_text().count(old)
        if count != 1:
            raise RuntimeError(f"{name}: replacement count is {count}, want 1 in {rel}")
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p55-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "-race", "./ordered_tree"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase55", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 55 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 55 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 55 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
