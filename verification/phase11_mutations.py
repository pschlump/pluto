#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 11's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("bimap-conflict-disabled", "bimap/bimap.go", "if valueFound && !force {", "if false && valueFound && !force {"),
    ("bimap-noop-reversed", "bimap/bimap.go", "if valueFound && direction.keyEq(oldReverse.Value, key) {", "if valueFound && !direction.keyEq(oldReverse.Value, key) {"),
    ("bimap-force-keeps-old-key", "bimap/bimap.go", "direction.forward.Delete(Association[K, V]{Key: oldReverse.Value})", "_ = oldReverse"),
    ("bimap-stale-old-value", "bimap/bimap.go", "direction.reverse.Delete(Association[V, K]{Key: oldForward.Value})", "_ = oldForward"),
    ("bimap-missing-reverse-insert", "bimap/bimap.go", "direction.reverse.Insert(Association[V, K]{Key: value, Value: key})", "_ = value"),
    ("bimap-delete-key-leaves-inverse", "bimap/bimap.go", "m.direction.reverse.Delete(Association[V, K]{Key: entry.Value})", "_ = entry"),
    ("bimap-clear-forward-only", "bimap/bimap.go", "m.direction.reverse.Truncate()", "m.direction.forward.Truncate()"),
    ("bimap-json-appends", "bimap/json.go", "\tm.Clear()\n", "\t// mutation: retain old entries\n"),
    ("linked-update-discarded", "linked_hash_map/linked_hash_map.go", "old := found.entry.Value\n\t\t\tfound.entry.Value = value", "old := found.entry.Value\n\t\t\tfound.entry.Value = old"),
    ("linked-list-not-appended", "linked_hash_map/linked_hash_map.go", "m.tail.next = found", "m.tail.next = nil"),
    ("linked-length-double-insert", "linked_hash_map/linked_hash_map.go", "m.length++", "m.length += 2"),
    ("linked-native-delete-index-only", "linked_hash_map/linked_hash_map.go", "m.native.del(key)", "_ = key"),
    ("linked-delete-reports-absent", "linked_hash_map/linked_hash_map.go", "found.prev, found.next = nil, nil\n\treturn found.entry.Value, true", "found.prev, found.next = nil, nil\n\treturn found.entry.Value, false"),
    ("linked-length-not-decremented", "linked_hash_map/linked_hash_map.go", "m.length--", "m.length -= 2"),
    ("linked-clear-keeps-length", "linked_hash_map/linked_hash_map.go", "m.head, m.tail, m.length = nil, nil, 0", "m.head, m.tail = nil, nil"),
    ("linked-backward-shift-disabled", "linked_hash_map/linked_hash_map.go", "slots[hole] = slots[next]", "slots[hole] = slot[K, V]{}"),
    ("multiset-zero-count-panics", "multiset/multiset.go", "if count < 0 {", "if count <= 0 {"),
    ("multiset-overflow-check-disabled", "multiset/multiset.go", "if right > 0 && left > maxInt-right {", "if false && right > 0 && left > maxInt-right {"),
    ("multiset-linked-add-replaces", "multiset/linked.go", "s.val += occurrences", "s.val = occurrences"),
    ("multiset-linked-remove-early-delete", "multiset/linked.go", "if occurrences < s.val {", "if occurrences <= s.val {"),
    ("multiset-linked-setcount-ignored", "multiset/linked.go", "s.val = count", "s.val = old"),
    ("multiset-tree-double-distinct", "multiset/tree.go", "m.size += occurrences\n\tm.distinct++", "m.size += occurrences\n\tm.distinct += 2"),
    ("multiset-tree-remove-exact-kept", "multiset/tree.go", "if occurrences >= node.count {", "if occurrences > node.count {"),
    ("multiset-tree-successor-count-lost", "multiset/tree.go", "node.count = successor.count", "node.count = 1"),
]


def prepare_driver(env):
    if env.get("PLUTO_PHASE11_DRIVER"):
        return
    out = Path(tempfile.gettempdir()) / "pluto-phase11-mutation-driver"
    out.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        ["dafny", "build", "--no-verify", "--target:cs", "-o", str(out / "phase11_driver"), "phase11_driver.dfy"],
        cwd=ROOT / "verification" / "dafny",
        check=True,
    )
    env["PLUTO_PHASE11_DRIVER"] = str(out / "phase11_driver.dll")


def main():
    env = os.environ.copy()
    prepare_driver(env)
    survivors = []
    start = int(env.get("PHASE11_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p11-mutant-") as tmp:
            shutil.copytree(
                ROOT,
                tmp,
                dirs_exist_ok=True,
                copy_function=shutil.copyfile,
                ignore=shutil.ignore_patterns(".git", "assets"),
            )
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            production = subprocess.run(
                ["go", "test", "./bimap", "./linked_hash_map", "./multiset"],
                cwd=tmp,
                env=env,
                text=True,
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                timeout=120,
            )
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            differential = subprocess.run(
                ["go", "test", "-run", "Phase11", "-count=1", ".", "./dafny", "./gobra/bimap", "./gobra/linked_hash_map", "./gobra/multiset"],
                cwd=Path(tmp) / "verification",
                env=env,
                text=True,
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                timeout=120,
            )
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 11 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 11 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
