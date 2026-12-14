#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 12's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("multimap-put-size-double", "multimap/core.go", "c.size++\n\treturn true\n}", "c.size += 2\n\treturn true\n}"),
    ("multimap-duplicate-added", "multimap/core.go", "if !added {\n\t\treturn false\n\t}", "if added {\n\t\treturn false\n\t}"),
    ("multimap-new-put-size-stale", "multimap/core.go", "c.tab.insertAt(index, h, key, collection)\n\t\tc.size++", "c.tab.insertAt(index, h, key, collection)\n\t_ = collection"),
    ("multimap-putall-size-stale", "multimap/core.go", "c.tab.insertAt(index, h, key, collection)\n\t\tc.size += added", "c.tab.insertAt(index, h, key, collection)\n\t_ = added"),
    ("multimap-empty-key-retained", "multimap/core.go", "if c.ops.length(next) == 0 {", "if false && c.ops.length(next) == 0 {"),
    ("multimap-remove-size-stale", "multimap/core.go", "\tc.size--\n\treturn true", "\t_ = value\n\treturn true"),
    ("multimap-removeall-size-stale", "multimap/core.go", "c.size -= len(values)", "_ = values"),
    ("multimap-replace-empty-retained", "multimap/core.go", "case c.ops.length(next) == 0:", "case false:"),
    ("multimap-linked-duplicate-reports-added", "multimap/linked_core.go", "return entry, false", "return entry, true"),
    ("multimap-linked-global-not-appended", "multimap/linked_core.go", "c.tail.next = node", "c.tail.next = nil"),
    ("multimap-linked-double-count", "multimap/linked_core.go", "entry.count++", "entry.count += 2"),
    ("multimap-linked-unlink-double-decrement", "multimap/linked_core.go", "entry.count--", "entry.count -= 2"),
    ("multimap-linked-empty-key-inverted", "multimap/linked_core.go", "if entry.count == 0 {", "if entry.count != 0 {"),
    ("multimap-linked-replace-appends", "multimap/linked_core.go", "old := c.RemoveAll(key)", "old := []V{}"),
    ("multimap-linked-clear-disabled", "multimap/linked_core.go", "c.keys.clear()", "_ = c"),
    ("multimap-clear-size-stale", "multimap/core.go", "c.tab.clear()\n\tc.size = 0", "c.tab.clear()\n\t_ = c"),
]


def prepare_driver(env):
    if env.get("PLUTO_PHASE12_DRIVER"):
        return
    out = Path(tempfile.gettempdir()) / "pluto-phase12-mutation-driver"
    out.mkdir(parents=True, exist_ok=True)
    subprocess.run(["dafny", "build", "--no-verify", "--target:cs", "-o", str(out / "phase12_driver"), "phase12_driver.dfy"], cwd=ROOT / "verification" / "dafny", check=True)
    env["PLUTO_PHASE12_DRIVER"] = str(out / "phase12_driver.dll")


def main():
    env = os.environ.copy()
    prepare_driver(env)
    survivors = []
    start = int(env.get("PHASE12_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p12-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            production = subprocess.run(["go", "test", "./multimap"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            differential = subprocess.run(["go", "test", "-run", "Phase12", "-count=1", ".", "./dafny", "./gobra/multimap"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 12 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 12 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
