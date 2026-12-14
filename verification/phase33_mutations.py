#!/usr/bin/env python3
"""Run focused zstd mutation testing and restore every production source."""
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("frame-reserved", "zstd/zstd.go", "if fhd&(1<<3) != 0 || fhd&(1<<4) != 0 {", "if fhd&(1<<3) != 0 || fhd&(1<<4) != 0 && false {"),
    ("window-base", "zstd/zstd.go", "base := uint64(1) << (10 + exp)", "base := uint64(1) << (9 + exp)"),
    ("offset-subtract", "zstd/block.go", "off := v - 3", "off := v - 2"),
    ("normalized-total", "zstd/fse.go", "if remaining != 1 || len(norm) > maxSym+1 {", "if remaining != 0 || len(norm) > maxSym+1 {"),
    ("huffman-completion", "zstd/huffman.go", "last := byte(highbit32(rest) + 1)", "last := byte(highbit32(rest) + 2)"),
    ("huffman-table-width", "zstd/huffman.go", "width := uint32(1) << uint(int(log)-nb)", "width := uint32(1) << uint(int(log)-nb+1)"),
]

def go_test():
    result = subprocess.run(["go", "test", "-count=1", "./zstd"], cwd=ROOT)
    if result.returncode:
        return result
    return subprocess.run(["go", "test", "-count=1", "-run", "Phase33", "."], cwd=ROOT / "verification")

def main():
    baseline = go_test()
    if baseline.returncode:
        raise SystemExit("baseline tests fail")
    killed = []
    for name, rel, old, new in MUTATIONS:
        path = ROOT / rel
        original = path.read_bytes()
        assert original.count(old.encode()) == 1, name
        try:
            path.write_bytes(original.replace(old.encode(), new.encode(), 1))
            result = go_test()
            print(f"{name}: {'KILLED' if result.returncode else 'SURVIVED'}", flush=True)
            if result.returncode:
                killed.append(name)
        finally:
            path.write_bytes(original)
    print(f"Phase 33 mutations: {len(killed)}/{len(MUTATIONS)} killed")
    if len(killed) != len(MUTATIONS):
        raise SystemExit(1)

if __name__ == "__main__":
    main()
