#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("lru-put-lock", "lru_ts/lru.go", "c.lock.Lock()\n\tdefer c.lock.Unlock()\n\tc.inner.Put(key, value)", "if false {\n\t\tc.lock.Lock()\n\t}\n\tdefer c.lock.Unlock()\n\tc.inner.Put(key, value)"),
    ("lfu-touch-lock", "lfu_ts/lfu.go", "l.lock.Lock()\n\tdefer l.lock.Unlock()\n\tv := l.inner.Touch(key)", "if false {\n\t\tl.lock.Lock()\n\t}\n\tdefer l.lock.Unlock()\n\tv := l.inner.Touch(key)"),
    ("tiny-increment-lock", "tiny_lfu_ts/sketch.go", "s.lock.Lock()\n\tdefer s.lock.Unlock()\n\ts.inner.Increment(key)", "if false {\n\t\ts.lock.Lock()\n\t}\n\tdefer s.lock.Unlock()\n\ts.inner.Increment(key)"),
    ("bloom-add-lock", "bloom_ts/bloom.go", "b.lock.Lock()\n\tdefer b.lock.Unlock()\n\treturn b.inner.Add(v)", "if false {\n\t\tb.lock.Lock()\n\t}\n\tdefer b.lock.Unlock()\n\treturn b.inner.Add(v)"),
    ("hll-add-lock", "hyperloglog_ts/hyperloglog.go", "h.lock.Lock()\n\tdefer h.lock.Unlock()\n\treturn h.ensure().Add(v)", "if false {\n\t\th.lock.Lock()\n\t}\n\tdefer h.lock.Unlock()\n\treturn h.ensure().Add(v)"),
]

for name, rel, old, new in MUTATIONS:
    path = ROOT / rel
    data = path.read_bytes()
    if data.count(old.encode()) != 1:
        raise RuntimeError(f"{name}: expected exactly one source match")
    try:
        path.write_bytes(data.replace(old.encode(), new.encode(), 1))
        proc = subprocess.run(["go", "test", "-race", "-count=1", "-timeout=30s", "./" + rel.split("/")[0]], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=45)
        if proc.returncode == 0:
            print(f"{name}: SURVIVED")
            sys.exit(1)
        print(f"{name}: KILLED")
    finally:
        path.write_bytes(data)
print(f"Phase 40 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
