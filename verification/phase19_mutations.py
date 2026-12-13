#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 19's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MUTANTS = [
    ("kmp-mismatch-transition-zero", "substring/kmp.go", "k.dfa[c][j] = k.dfa[c][x]", "k.dfa[c][j] = 0"),
    ("kmp-match-transition-not-advanced", "substring/kmp.go", "k.dfa[pattern[j]][j] = j + 1", "k.dfa[pattern[j]][j] = j"),
    ("kmp-restart-not-updated", "substring/kmp.go", "x = k.dfa[pattern[j]][x]", "x = 0"),
    ("kmp-match-position-off-by-one", "substring/kmp.go", "return i + 1 - m // found", "return i - m // found"),
    ("boyer-rightmost-not-updated", "substring/boyer_moore.go", "b.right[pattern[j]] = j", "b.right[pattern[j]] = 0"),
    ("boyer-skip-sign-reversed", "substring/boyer_moore.go", "skip = j - b.right[text[i+j]]", "skip = b.right[text[i+j]] - j"),
    ("boyer-clamp-changed", "substring/boyer_moore.go", "skip = 1 // never move backwards", "skip = 10 // never move backwards"),
    ("rabin-leading-power-not-computed", "substring/rabin_karp.go", "r.rm = (radix * r.rm) % prime", "r.rm = r.rm % prime"),
    ("rabin-hash-drops-radix", "substring/rabin_karp.go", "h = (radix*h + int64(key[j])) % prime", "h = (h + int64(key[j])) % prime"),
    ("rabin-roll-removes-wrong-byte", "substring/rabin_karp.go", "r.rm*int64(text[i-m])%prime", "r.rm*int64(text[i-m+1])%prime"),
    ("rabin-initial-hit-not-verified", "substring/rabin_karp.go", "if r.patHash == txtHash && r.check(text, 0) {", "if r.patHash == txtHash {"),
    ("rabin-later-hit-not-verified", "substring/rabin_karp.go", "if r.patHash == txtHash && r.check(text, offset) {", "if r.patHash == txtHash {"),
    ("suffix-terminal-rank-wrong", "suffix_array/suffix_array.go", "if i+k < len(rank) {\n\t\treturn rank[i+k]\n\t}\n\treturn -1", "if i+k < len(rank) {\n\t\treturn rank[i+k]\n\t}\n\treturn 0"),
    ("suffix-second-rank-reversed", "suffix_array/suffix_array.go", "return secondRank(rank, i, k) < secondRank(rank, j, k)", "return secondRank(rank, i, k) > secondRank(rank, j, k)"),
    ("suffix-class-not-incremented", "suffix_array/suffix_array.go", "classes++", "classes += 0"),
    ("suffix-kasai-reuse-not-decremented", "suffix_array/suffix_array.go", "if h > 0 {\n\t\t\th--\n\t\t}", "if false {\n\t\t\th--\n\t\t}"),
    ("suffix-longest-repeated-chooses-shorter", "suffix_array/suffix_array.go", "if sa.lcp[i] > len(best) {", "if sa.lcp[i] < len(best) {"),
    ("lcs-same-half-pair-accepted", "suffix_array/lcs.go", "if (a < ns && b > ns) || (b < ns && a > ns) {", "if a < ns || b < ns {"),
    ("lcs-separator-ignores-second-input", "suffix_array/lcs.go", "for i := 0; i < len(t); i++ {\n\t\tused[t[i]] = true\n\t}", "for i := 0; i < 0; i++ {\n\t\tused[t[i]] = true\n\t}"),
]


def main():
    env = os.environ.copy()
    survivors = []
    start = int(env.get("PHASE19_START", "0"))
    mutants = MUTANTS[start:]
    for name, rel, old, new in mutants:
        with tempfile.TemporaryDirectory(prefix="pluto-p19-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            try:
                production = subprocess.run(["go", "test", "./substring", "./suffix_array"], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-run", "Phase19", "-count=1", ".", "./dafny"], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 19 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 19 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 19 mutation result: {len(mutants)-len(survivors)}/{len(mutants)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
