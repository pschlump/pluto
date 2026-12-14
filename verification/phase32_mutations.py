#!/usr/bin/env python3
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
VERIFY = ROOT / "verification"
CASES = [
    ("core-normalization-refill", "internal/lzmacore/core.go", "rc.Code |= uint32(rc.Next())", "rc.Code |= 0"),
    ("properties-lc", "internal/lzmacore/core.go", "Lc: int(props % 9),", "Lc: int(props % 8),"),
    ("properties-pb", "internal/lzmacore/core.go", "Pb: int(props / 45),", "Pb: int(props / 44),"),
    ("vli-seven-bits", "xz/expand.go", "v |= uint64(b&0x7F) << uint(7*i)", "v |= uint64(b&0x7F) << uint(6*i)"),
    ("vli-limit", "xz/expand.go", "if v > 1<<62 {", "if v > 1<<63 {"),
    ("lzma-invalid-properties", "lzma/lzma.go", "props[0] > 224", "props[0] > 225"),
    ("xz-check-validation", "xz/expand.go", "if !checkOK(check, out[dataStart:], z[pos:pos+checkSize[check]]) {", "if false {"),
    ("lzma-known-size", "lzma/stream.go", "if r.size >= 0 && int64(len(r.out)) != r.size {", "if false {"),
]


def run(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode


def main():
    survivors = []
    for name, rel, old, new in CASES:
        path = ROOT / rel
        original = path.read_bytes()
        text = original.decode()
        if text.count(old) != 1:
            raise RuntimeError(f"{name}: pattern count {text.count(old)}")
        try:
            path.write_text(text.replace(old, new, 1))
            alive = run(["go", "test", "-count=1", "-run", "Phase32", "."], VERIFY) == 0
            if alive:
                alive = run(["go", "test", "-count=1", "./lzma", "./xz"], ROOT) == 0
            print(("SURVIVED " if alive else "killed    ") + name, flush=True)
            if alive:
                survivors.append(name)
        finally:
            path.write_bytes(original)
    if survivors:
        raise SystemExit("survivors: " + ", ".join(survivors))


if __name__ == "__main__":
    main()
