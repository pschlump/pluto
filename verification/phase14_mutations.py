#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 14's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("bst-insert-double-count", "binary_tree/binary_tree.go", "tt.length++", "tt.length += 2"),
    ("bst-successor-wrong-child", "binary_tree/binary_tree.go", "*pSucc = (*pSucc).right", "*pSucc = (*pSucc).left"),
    ("bst-delete-double-decrement", "binary_tree/binary_tree.go", "if c == 0 {\n\t\t\ttt.length--", "if c == 0 {\n\t\t\ttt.length -= 2"),
    ("bst-delete-head-wrong-child", "binary_tree/binary_tree.go", "func (tt *BinaryTree[T]) DeleteAtHead() (found bool) {\n\tif tt == nil || tt.IsEmpty() {\n\t\treturn false\n\t}\n\ttt.length--\n\t// Splice out the left-most node; by construction it has no left child.\n\tcur := &tt.root\n\tfor (*cur).left != nil {\n\t\tcur = &(*cur).left\n\t}\n\t*cur = (*cur).right", "func (tt *BinaryTree[T]) DeleteAtHead() (found bool) {\n\tif tt == nil || tt.IsEmpty() {\n\t\treturn false\n\t}\n\ttt.length--\n\tcur := &tt.root\n\tfor (*cur).left != nil {\n\t\tcur = &(*cur).left\n\t}\n\t*cur = (*cur).left"),
    ("bst-delete-tail-wrong-child", "binary_tree/binary_tree.go", "func (tt *BinaryTree[T]) DeleteAtTail() (found bool) {\n\tif tt == nil || tt.IsEmpty() {\n\t\treturn false\n\t}\n\ttt.length--\n\t// Splice out the right-most node; by construction it has no right child.\n\tcur := &tt.root\n\tfor (*cur).right != nil {\n\t\tcur = &(*cur).right\n\t}\n\t*cur = (*cur).left", "func (tt *BinaryTree[T]) DeleteAtTail() (found bool) {\n\tif tt == nil || tt.IsEmpty() {\n\t\treturn false\n\t}\n\ttt.length--\n\tcur := &tt.root\n\tfor (*cur).right != nil {\n\t\tcur = &(*cur).right\n\t}\n\t*cur = (*cur).right"),
    ("bst-reverse-noop", "binary_tree/binary_tree.go", "cur.left, cur.right = cur.right, cur.left", "cur.left, cur.right = cur.left, cur.right"),
    ("splay-zigzig-right-child-lost", "splay_tree/splay_tree.go", "x.right = root", "x.right = nil"),
    ("splay-zigzag-left-child-lost", "splay_tree/splay_tree.go", "x.left = root", "x.left = nil"),
    ("splay-reassemble-left-lost", "splay_tree/splay_tree.go", "root.left = header.right", "root.left = nil"),
    ("splay-insert-left-lost", "splay_tree/splay_tree.go", "node.left = root.left", "node.left = nil"),
    ("splay-join-right-lost", "splay_tree/splay_tree.go", "left.right = root.right", "left.right = nil"),
    ("splay-delete-head-wrong-side", "splay_tree/splay_tree.go", "root, _ := tt.splay(tt.root, cur.data) // minimum at root; root.left is nil\n\ttt.root = root.right", "root, _ := tt.splay(tt.root, cur.data)\n\ttt.root = root.left"),
]


def main():
    env = os.environ.copy()
    survivors = []
    start = int(env.get("PHASE14_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p14-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            production = subprocess.run(["go", "test", "./binary_tree", "./splay_tree"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            differential = subprocess.run(["go", "test", "-run", "Phase14|Gobra", "-count=1", ".", "./gobra/binary_tree", "./gobra/splay_tree"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 14 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 14 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
