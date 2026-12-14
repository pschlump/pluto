#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("database-put-lock", "database_disk_ts/ops.go", "db.mu.Lock()\n\tdefer db.mu.Unlock()\n\tif db.closed {\n\t\treturn false, ErrClosed\n\t}\n\tif len(data) > db.maxData", "if false {\n\t\tdb.mu.Lock()\n\t}\n\tdefer db.mu.Unlock()\n\tif db.closed {\n\t\treturn false, ErrClosed\n\t}\n\tif len(data) > db.maxData"),
    ("database-slot-status", "database_disk_ts/ops.go", "valid: buf[0] == slotFree || buf[0] == slotLive,", "valid: false,"),
    ("database-record-length", "database_disk_ts/ops.go", "binary.LittleEndian.PutUint32(buf[1:5], uint32(len(data)))", "binary.LittleEndian.PutUint32(buf[1:5], 0)"),
    ("database-read-repair", "database_disk_ts/ops.go", "if !s.valid || !s.live || !bytes.Equal(s.id, idBuf) {\n\t\t\tif _, err := db.eq.Delete(id); err != nil { // read repair", "if false {\n\t\t\tif _, err := db.eq.Delete(id); err != nil { // read repair"),
]

for name, rel, old, new in MUTATIONS:
    path = ROOT / rel
    data = path.read_bytes()
    if data.count(old.encode()) != 1:
        raise RuntimeError(f"{name}: expected exactly one source match")
    try:
        path.write_bytes(data.replace(old.encode(), new.encode(), 1))
        proc = subprocess.run(["go", "test", "-race", "-count=1", "-timeout=45s", "./database_disk_ts"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=55)
        if proc.returncode == 0:
            print(f"{name}: SURVIVED")
            print(proc.stdout.decode()[-2500:])
            sys.exit(1)
        print(f"{name}: KILLED")
    finally:
        path.write_bytes(data)
print(f"Phase 42 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
