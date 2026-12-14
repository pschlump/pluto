#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("hash-insert-lock", "hash_tab_ts/hash_tab.go", "func (tt *HashTab[T]) Insert(item T) bool {\n\tif tt == nil {\n\t\tpanic(\"hash_tab_ts: Insert called on a nil table\")\n\t}\n\ttt.lock.Lock()", "func (tt *HashTab[T]) Insert(item T) bool {\n\tif tt == nil {\n\t\tpanic(\"hash_tab_ts: Insert called on a nil table\")\n\t}\n\tif false {\n\t\ttt.lock.Lock()\n\t}"),
    ("grow-upsert-lock", "hash_grow_ts/upsert.go", "func (tt *HashTab[T]) Upsert(item T) (old T, replaced bool) {\n\tif tt == nil {\n\t\ttt.writeContract(\"Upsert\") // panics before the lock: a nil table has no lock\n\t}\n\ttt.lock.Lock()", "func (tt *HashTab[T]) Upsert(item T) (old T, replaced bool) {\n\tif tt == nil {\n\t\ttt.writeContract(\"Upsert\") // panics before the lock: a nil table has no lock\n\t}\n\tif false {\n\t\ttt.lock.Lock()\n\t}"),
    ("bimap-put-lock", "bimap_ts/bimap_ts.go", "func (m *HashBiMap[K, V]) Put(key K, value V) error {\n\tif m == nil || m.direction == nil {\n\t\tpanic(\"bimap_ts: Put on a nil or zero-value HashBiMap\")\n\t}\n\tm.direction.shared.lock.Lock()", "func (m *HashBiMap[K, V]) Put(key K, value V) error {\n\tif m == nil || m.direction == nil {\n\t\tpanic(\"bimap_ts: Put on a nil or zero-value HashBiMap\")\n\t}\n\tif false {\n\t\tm.direction.shared.lock.Lock()\n\t}"),
    ("graph-edge-lock", "graph_ts/graph.go", "func (g *Graph) AddEdge(v, w int) bool {\n\tif g == nil {\n\t\tpanic(\"graph_ts: AddEdge called on a nil graph\")\n\t}\n\tg.lock.Lock()", "func (g *Graph) AddEdge(v, w int) bool {\n\tif g == nil {\n\t\tpanic(\"graph_ts: AddEdge called on a nil graph\")\n\t}\n\tif false {\n\t\tg.lock.Lock()\n\t}"),
    ("sharded-stripe-lock", "sharded_hash_ts/sharded_hash.go", "s := tt.routeHash(hh)\n\ts.lock.Lock()\n\tadded := s.tab.insert(hh, item, tt.eq)", "s := tt.routeHash(hh)\n\tif false {\n\t\ts.lock.Lock()\n\t}\n\tadded := s.tab.insert(hh, item, tt.eq)"),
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
print(f"Phase 39 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
