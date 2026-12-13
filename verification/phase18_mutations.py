#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 18's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("trie-insert-double-count", "trie/trie.go", "t.length++", "t.length += 2"),
    ("trie-duplicate-always-adds", "trie/trie.go", "if x.hasValue {\n\t\tx.value = value\n\t\treturn false\n\t}", "if false {\n\t\tx.value = value\n\t\treturn false\n\t}"),
    ("trie-delete-skips-byte", "trie/trie.go", "deleteNode(x.children[c], key, d+1)", "deleteNode(x.children[c], key, d+2)"),
    ("trie-delete-pruning-disabled", "trie/trie.go", "\treturn nil, true\n}", "\treturn x, true\n}"),
    ("trie-longest-prefix-short", "trie/trie.go", "longest = i + 1", "longest = i"),
    ("trie-wildcard-becomes-literal", "trie/trie.go", "if c == '.' {\n\t\tfor b := 0; b < radix; b++ {", "if false {\n\t\tfor b := 0; b < radix; b++ {"),
    ("tst-insert-wrong-mid-link", "tst/tst.go", "x.mid = insert(x.mid, key, value, d+1, added)", "x.mid = insert(x.left, key, value, d+1, added)"),
    ("tst-insert-double-count", "tst/tst.go", "tt.length++", "tt.length += 2"),
    ("tst-delete-prunes-live-mid", "tst/tst.go", "if !x.hasValue && x.left == nil && x.mid == nil && x.right == nil {", "if !x.hasValue && x.left == nil && x.right == nil {"),
    ("tst-traversal-mid-after-right", "tst/tst.go", "return walk(x.mid, key) && walk(x.right, prefix)", "return walk(x.right, prefix) && walk(x.mid, key)"),
    ("tst-prefix-follows-left", "tst/tst.go", "collect(x.mid, prefix, &keys)", "collect(x.left, prefix, &keys)"),
    ("patricia-marker-bit-zero", "patricia_trie/patricia_trie.go", "if o == 0 {\n\t\treturn 1\n\t}", "if o == 0 {\n\t\treturn 0\n\t}"),
    ("patricia-critical-bit-skipped", "patricia_trie/patricia_trie.go", "crit++", "crit += 2"),
    ("patricia-split-children-reversed", "patricia_trie/patricia_trie.go", "in.child[d] = &patriciaNode[T]{bit: -1, key: key, value: value}\n\tin.child[1-d] = *pp", "in.child[1-d] = &patriciaNode[T]{bit: -1, key: key, value: value}\n\tin.child[d] = *pp"),
    ("patricia-insert-double-count", "patricia_trie/patricia_trie.go", "t.length++", "t.length += 2"),
    ("patricia-delete-keeps-target", "patricia_trie/patricia_trie.go", "*pSlot = p.child[1-d]", "*pSlot = p.child[d]"),
    ("patricia-longest-prefix-wrong-side", "patricia_trie/patricia_trie.go", "if d == 1 {\n\t\t\tconsider(leftmostLeaf(x.child[0]))", "if d == 0 {\n\t\t\tconsider(leftmostLeaf(x.child[0]))"),
    ("patricia-glob-reversed-range-not-swapped", "patricia_trie/match.go", "if start > end {\n\t\t\t\t\t\tstart, end = end, start\n\t\t\t\t\t}", "if false {\n\t\t\t\t\t\tstart, end = end, start\n\t\t\t\t\t}"),
    ("patricia-glob-negation-ignored", "patricia_trie/match.go", "if negated {\n\t\t\t\tmatch = !match\n\t\t\t}", "if false {\n\t\t\t\tmatch = !match\n\t\t\t}"),
    ("patricia-glob-escape-prefix-wrong", "patricia_trie/match.go", "if i+1 < len(pattern) {\n\t\t\t\ti++\n\t\t\t\tsb.WriteByte(pattern[i])", "if i+1 < len(pattern) {\n\t\t\t\tsb.WriteByte(pattern[i])"),
]


def main():
    env = os.environ.copy()
    survivors = []
    start = int(env.get("PHASE18_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p18-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "./trie", "./tst", "./patricia_trie"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-run", "Phase18", "-count=1", ".", "./dafny"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 18 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 18 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 18 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
