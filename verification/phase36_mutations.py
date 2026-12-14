#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("intern-recheck", "intern/intern.go", "if index = i.lookup(value, hash); index >= 0 {", "if false {"),
    ("intern-load-factor", "intern/intern.go", "if (i.length+1)*4 > len(i.slots)*3 {", "if (i.length+1)*4 > len(i.slots)*4 {"),
    ("cache-expire-write", "cache/cache.go", "if c.expireWrite > 0 && now-entry.writeTime >= int64(c.expireWrite) {", "if c.expireWrite > 0 && now-entry.writeTime > int64(c.expireWrite) {"),
    ("cache-eviction-bound", "cache/cache.go", "s.maximumSize >= 0 && s.length > s.maximumSize", "s.maximumSize >= 0 && s.length >= s.maximumSize"),
]


def main():
    killed = 0
    for name, filename, old, new in MUTATIONS:
        path = ROOT / filename
        original = path.read_bytes()
        assert original.count(old.encode()) == 1, name
        try:
            path.write_bytes(original.replace(old.encode(), new.encode()))
            result = subprocess.run(["go", "test", "-count=1", "-timeout=90s", "./" + filename.split("/")[0]], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if result.returncode:
                print(f"{name}: KILLED")
                killed += 1
            else:
                print(f"{name}: SURVIVED")
        finally:
            path.write_bytes(original)
    print(f"Phase 36 mutations: {killed}/{len(MUTATIONS)} killed")
    raise SystemExit(killed != len(MUTATIONS))


if __name__ == "__main__":
    main()
