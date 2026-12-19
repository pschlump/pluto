#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 53's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("selection-partition-admits-equal-as-less", "selection/selection.go", "case comparison < 0:", "case comparison <= 0:"),
    ("selection-insertion-loses-shifted-element", "selection/selection.go", "data[j] = data[j-1]", "data[j] = value"),
    ("bfprt-base-ignores-rank", "selection/bfprt.go", "insertionSort(data, low, high, cmpFn)\n\treturn data[k]", "insertionSort(data, low, high, cmpFn)\n\treturn data[low]"),
    ("introselect-fallback-returns-unselected", "selection/introselect.go", "return selectBFPRT(data, low, high, k, cmpFn)", "return data[k]"),
    ("counting-prefix-starts-reset", "counting_sort/counting_sort.go", "counts[i] = total", "counts[i] = 0"),
    ("counting-output-reverses-stability", "counting_sort/counting_sort.go", "result[counts[offset]] = value", "result[counts[offset]] = data[len(data)-1-i]"),
    ("lcs-diagonal-does-not-grow", "lcs_subsequence/lcs.go", "current[j+1] = previous[j] + 1", "current[j+1] = previous[j]"),
    ("hirschberg-reverse-score-index-wrong", "lcs_subsequence/hirschberg.go", "score := left[j] + right[len(b)-j]", "score := left[j] + right[j]"),
    ("hirschberg-chooses-last-equal-split", "lcs_subsequence/hirschberg.go", "if score > best {", "if score >= best {"),
]


def main():
    env = os.environ.copy()
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p53-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "./selection", "./counting_sort", "./lcs_subsequence"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-run", "Phase53", "-count=1", ".", "./dafny"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 53 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 53 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 53 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
