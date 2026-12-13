#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 13's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("table-backward-shift-disabled", "table/hash_index.go", "index.slots[hole] = index.slots[current]", "index.slots[hole] = hashSlot[K, V]{}"),
    ("table-rotate-right-skipped", "table/tree_index.go", "left.fixHeight()\n\treturn left", "left.fixHeight()\n\treturn node"),
    ("table-put-count-stale", "table/hash_table.go", "t.cellCount++", "t.cellCount += 2"),
    ("table-delete-row-inverted", "table/hash_table.go", "if columns.count == 0 {", "if columns.count != 0 {"),
    ("array-put-marks-absent", "table/array_table.go", "t.present[position] = true", "t.present[position] = false"),
    ("array-delete-count-up", "table/array_table.go", "t.cellCount--", "t.cellCount++"),
    ("array-transpose-identity", "table/array_table.go", "target := columnIndex*rows + rowIndex", "target := rowIndex*columns + columnIndex"),
    ("table-row-clear-noop", "internal/tableview/views.go", "func (v *RowView[R, C, V]) Clear() error {\n\tfor _, cell := range v.Cells() {", "func (v *RowView[R, C, V]) Clear() error {\n\tfor _, cell := range []Cell[R, C, V]{}"),
    ("immutable-list-aliases-input", "immutable/list.go", "return &List[T]{values: append([]T(nil), values...)}", "return &List[T]{values: values}"),
    ("immutable-slice-aliases-list", "immutable/list.go", "return append([]T{}, l.values...)", "return l.values"),
    ("immutable-sublist-start-ignored", "immutable/list.go", "copySubslice(l.values[start:end])", "copySubslice(l.values[0:end])"),
    ("immutable-set-slice-aliases", "immutable/set.go", "return append([]T{}, s.values...)", "return s.values"),
    ("immutable-map-aliases-entries", "immutable/map.go", "entries: append([]Entry[K, V](nil), entries...)", "entries: entries"),
    ("immutable-bimap-duplicate-value-accepted", "immutable/bimap.go", "if !reverse.addUnique(entry.Value, position) {", "if false && !reverse.addUnique(entry.Value, position) {"),
    ("immutable-multimap-get-aliases-group", "immutable/multimap.go", "return append([]V{}, values...), true", "return values, true"),
    ("immutable-rangemap-entries-alias", "immutable/range_collections.go", "return append([]range_map.Entry[T, V]{}, m.entries...)", "return m.entries"),
]


def prepare_driver(env):
    if env.get("PLUTO_PHASE13_DRIVER"):
        return
    out = Path(tempfile.gettempdir()) / "pluto-phase13-mutation-driver"
    out.mkdir(parents=True, exist_ok=True)
    subprocess.run(["dafny", "build", "--no-verify", "--target:cs", "-o", str(out / "phase13_driver"), "phase13_driver.dfy"], cwd=ROOT / "verification" / "dafny", check=True)
    env["PLUTO_PHASE13_DRIVER"] = str(out / "phase13_driver.dll")


def main():
    env = os.environ.copy()
    prepare_driver(env)
    survivors = []
    start = int(env.get("PHASE13_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p13-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            production = subprocess.run(["go", "test", "./table", "./immutable", "./internal/tableview"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            differential = subprocess.run(["go", "test", "-run", "Phase13", "-count=1", ".", "./dafny", "./gobra/table", "./gobra/immutable"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 13 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 13 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
