#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 60's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SOURCE = "buddy_allocator/buddy_allocator.go"
MUTANTS = [
    ("split-drops-right-buddy", SOURCE, "a.insertFree(level, buddy)", "_ = buddy"),
    ("split-right-buddy-overlaps-left", SOURCE, "buddy := offset + (a.minBlock << level)", "buddy := offset"),
    ("free-uses-wrong-buddy", SOURCE, "buddy := offset ^ size", "buddy := offset + size"),
    ("free-never-coalesces", SOURCE, "if index == len(a.free[level]) || a.free[level][index] != buddy {", "if true {"),
    ("coalesce-chooses-upper-offset", SOURCE, "if buddy < offset {", "if false {"),
    ("coalesce-duplicates-buddy", SOURCE, "a.free[level] = append(a.free[level][:index], a.free[level][index+1:]...)", "a.free[level] = append(a.free[level][:index], a.free[level][index:]...)"),
    ("rounding-is-not-power-of-two", SOURCE, "blockSize *= 2", "blockSize += 1"),
    ("allocation-charges-request-not-block", SOURCE, "a.allocatedSize += blockSize", "a.allocatedSize += size"),
    ("free-does-not-restore-accounting", SOURCE, "a.allocatedSize -= blockSize", "a.allocatedSize -= 0"),
    ("free-accepts-unknown-offset", SOURCE, "if !ok {", "if false {"),
    ("allocation-retains-selected-free-block", SOURCE, "a.free[level] = a.free[level][1:]", "a.free[level] = a.free[level][0:]"),
    ("free-list-loses-offset-order", SOURCE, "index := sort.SearchInts(a.free[level], offset)", "index := len(a.free[level])"),
]


def main():
    env = os.environ.copy()
    for name, rel, old, new in MUTANTS:
        count = (ROOT / rel).read_text().count(old)
        if count != 1:
            raise RuntimeError(f"preflight {name}: replacement count is {count}, want 1 in {rel}")
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p60-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            path.write_text(path.read_text().replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "-race", "./buddy_allocator"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase60", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 60 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 60 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 60 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
