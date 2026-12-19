#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 54's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SOURCE = "external_sort/external_sort.go"
MUTANTS = [
    ("initial-runs-are-unstable", SOURCE, "slices.SortStableFunc(values", "slices.SortFunc(values"),
    ("merge-reverses-record-order", SOURCE, "return order < 0", "return order > 0"),
    ("merge-reverses-equal-run-order", SOURCE, "return h.items[i].order < h.items[j].order", "return h.items[i].order > h.items[j].order"),
    ("intermediate-run-name-is-reused", SOURCE, 'fmt.Sprintf("run-%08d.tmp", nextRunID)', 'fmt.Sprintf("run-%08d.tmp", 0)'),
    ("merge-round-discards-all-runs", SOURCE, "runs = next", "runs = next[:0]"),
    ("merge-drops-unread-run-suffix", SOURCE, "if current.remaining > 0 {", "if false {"),
    ("decode-clears-remaining-count", SOURCE, "r.remaining--", "r.remaining = 0"),
    ("merge-suppresses-output", SOURCE, "if err := emit(current.value); err != nil {", "if err := error(nil); err != nil {"),
    ("cleanup-leaves-private-workspace", SOURCE, "removeAll(workspace)", 'removeAll(workspace + "-missing")'),
]


def main():
    env = os.environ.copy()
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p54-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "-race", "./external_sort"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase54", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 54 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 54 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 54 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
