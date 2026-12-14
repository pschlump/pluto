#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("props-memory", "ppmd8/decode.go", "uint32(p.MemMB-1)<<4", "uint32(p.MemMB-1)<<5"),
    ("props-restore", "ppmd8/decode.go", "pr.Restor > 1 {", "pr.Restor > 2 {"),
    ("see-old-shift-h", "ppmd/ppmd.go", "s.count = 3 << s.shift", "s.count = 3 << (s.shift + 1)"),
    ("range-init-i", "ppmd8/decode.go", "for i := 0; i < 4; i++ {\n\t\tr.code = r.code<<8 | uint32(r.readByte())\n\t}", "for i := 0; i < 4; i++ {\n\t\tr.code = r.code<<8\n\t}"),
    ("truncation-i", "ppmd8/decode.go", "if m.rc.over {", "if m.rc.over && false {"),
]

def go_test():
    result = subprocess.run(["go", "test", "-count=1", "./ppmd", "./ppmd8"], cwd=ROOT)
    if result.returncode:
        return result
    return subprocess.run(["go", "test", "-count=1", "-run", "Phase34", "."], cwd=ROOT / "verification")

def main():
    if go_test().returncode:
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
    print(f"Phase 34 mutations: {len(killed)}/{len(MUTATIONS)} killed")
    if len(killed) != len(MUTATIONS):
        raise SystemExit(1)

if __name__ == "__main__":
    main()
