#!/usr/bin/env python3
"""Phase 38: kill lock/snapshot defects in ordered containers with real Go tests."""
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("avl-write-lock", "avl_tree_ts/avl_tree.go", "func (tt *AvlTree[T]) Insert(item T) (vv bool) {\n\tif tt == nil {\n\t\tpanic(\"avl_tree_ts: Insert called on a nil tree\")\n\t}\n\n\ttt.lock.Lock()", "func (tt *AvlTree[T]) Insert(item T) (vv bool) {\n\tif tt == nil {\n\t\tpanic(\"avl_tree_ts: Insert called on a nil tree\")\n\t}\n\n\tif false {\n\t\ttt.lock.Lock()\n\t}"),
]

# Keep exact multi-line context so a lock elsewhere in the file is never changed.
MUTATIONS = MUTATIONS[:1] + [
    ("avl-snapshot-lock", "avl_tree_ts/avl_tree.go", "func (tt *AvlTree[T]) snapshot() (items []T, cmp func(a, b T) int) {\n\tif tt == nil {\n\t\treturn nil, nil\n\t}\n\ttt.lock.RLock()", "func (tt *AvlTree[T]) snapshot() (items []T, cmp func(a, b T) int) {\n\tif tt == nil {\n\t\treturn nil, nil\n\t}\n\tif false {\n\t\ttt.lock.RLock()\n\t}"),
    ("skip-list-snapshot-lock", "skip_list_ts/skip_list_ts.go", "func (tt *SkipList[T]) toSlice() (items []T) {\n\tif tt == nil {\n\t\treturn nil\n\t}\n\ttt.lock.RLock()", "func (tt *SkipList[T]) toSlice() (items []T) {\n\tif tt == nil {\n\t\treturn nil\n\t}\n\tif false {\n\t\ttt.lock.RLock()\n\t}"),
    ("interval-tree-read-lock", "interval_tree_ts/query.go", "func (tt *IntervalTree[K, V]) AnyOverlap(iv Interval[K]) (found Interval[K], rv V, ok bool) {\n\tif tt == nil || tt.cmp == nil {\n\t\treturn\n\t}\n\ttt.lock.RLock()", "func (tt *IntervalTree[K, V]) AnyOverlap(iv Interval[K]) (found Interval[K], rv V, ok bool) {\n\tif tt == nil || tt.cmp == nil {\n\t\treturn\n\t}\n\tif false {\n\t\ttt.lock.RLock()\n\t}"),
    ("binary-search-snapshot-lock", "binary_search_st_ts/iter.go", "func (st *BinarySearchST[K, V]) entries() []kv[K, V] {\n\tif st == nil {\n\t\treturn nil\n\t}\n\tst.lock.RLock()", "func (st *BinarySearchST[K, V]) entries() []kv[K, V] {\n\tif st == nil {\n\t\treturn nil\n\t}\n\tif false {\n\t\tst.lock.RLock()\n\t}"),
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
print(f"Phase 38 mutations: {len(MUTATIONS)}/{len(MUTATIONS)} killed")
