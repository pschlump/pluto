#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("lru-disk-put-lock", "lru_disk_ts/lru_disk_ts.go", "c.lock.Lock()\n\tdefer c.lock.Unlock()\n\treturn c.nlPut(key, value)", "if false {\n\t\tc.lock.Lock()\n\t}\n\tdefer c.lock.Unlock()\n\treturn c.nlPut(key, value)"),
    ("btree-insert-lock", "b_tree_disk_ts/tree.go", "s.mu.Lock()\n\tdefer s.mu.Unlock()\n\tif s.closed {\n\t\treturn false, ErrClosed\n\t}\n\treturn t.insertNoLock(buf, value)", "if false {\n\t\ts.mu.Lock()\n\t}\n\tdefer s.mu.Unlock()\n\tif s.closed {\n\t\treturn false, ErrClosed\n\t}\n\treturn t.insertNoLock(buf, value)"),
    ("hash-insert-lock", "hash_index_disk_ts/index.go", "s.mu.Lock()\n\tdefer s.mu.Unlock()\n\tif s.closed {\n\t\treturn false, ErrClosed\n\t}\n\treturn t.insertNoLock(buf, value)", "if false {\n\t\ts.mu.Lock()\n\t}\n\tdefer s.mu.Unlock()\n\tif s.closed {\n\t\treturn false, ErrClosed\n\t}\n\treturn t.insertNoLock(buf, value)"),
    ("btree-journal-snapshot", "b_tree_disk_ts/cache.go", "copy(cp, b.data)", "copy(cp, make([]byte, len(b.data)))"),
    ("hash-journal-snapshot", "hash_index_disk_ts/cache.go", "copy(cp, b.data)", "copy(cp, make([]byte, len(b.data)))"),
]

for name, rel, old, new in MUTATIONS:
    path = ROOT / rel
    data = path.read_bytes()
    if data.count(old.encode()) != 1:
        raise RuntimeError(f"{name}: expected exactly one source match")
    try:
        path.write_bytes(data.replace(old.encode(), new.encode(), 1))
        proc = subprocess.run(["go", "test", "-race", "-count=1", "-timeout=45s", "./" + rel.split("/")[0]], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=55)
        if proc.returncode == 0:
            print(f"{name}: SURVIVED")
            print(proc.stdout.decode()[-2500:])
            sys.exit(1)
        print(f"{name}: KILLED")
    finally:
        path.write_bytes(data)
print(f"Phase 41 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
