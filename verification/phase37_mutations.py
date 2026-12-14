#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("stack-write-lock", "stack_ts/stack.go", "ns.lock.Lock()\n\tdefer ns.lock.Unlock()\n\tns.data = append(ns.data, t)", "ns.data = append(ns.data, t)"),
    ("stack-snapshot", "stack_ts/iter.go", "func (ns *Stack[T]) All() iter.Seq2[int, T] {\n\tif ns == nil {\n\t\treturn func(func(int, T) bool) {} // a nil stack iterates as an empty one\n\t}\n\tns.lock.RLock()\n\tsnapshot := make([]T, len(ns.data))\n\tcopy(snapshot, ns.data)", "func (ns *Stack[T]) All() iter.Seq2[int, T] {\n\tif ns == nil {\n\t\treturn func(func(int, T) bool) {} // a nil stack iterates as an empty one\n\t}\n\tns.lock.RLock()\n\tsnapshot := ns.data"),
    ("queue-read-lock", "queue_ts/queue.go", "func (q *Queue[T]) Len() int {\n\tif q == nil {\n\t\treturn 0\n\t}\n\tq.lock.RLock()\n\tdefer q.lock.RUnlock()\n\treturn len(q.data)", "func (q *Queue[T]) Len() int {\n\tif q == nil {\n\t\treturn 0\n\t}\n\treturn len(q.data)"),
    ("union-find-write", "union_find_ts/union_find.go", "uf.lock.Lock()\n\tdefer uf.lock.Unlock()\n\tif !uf.inRange(p) {", "if !uf.inRange(p) {"),
    ("heap-pop-lock", "heap_ts/heap.go", "hp.lock.Lock()\n\tdefer hp.lock.Unlock()\n\treturn hp.nlPop()", "return hp.nlPop()"),
]


def main():
    killed = 0
    for name, filename, old, new in MUTATIONS:
        path = ROOT / filename
        original = path.read_bytes()
        assert original.count(old.encode()) == 1, name
        try:
            path.write_bytes(original.replace(old.encode(), new.encode()))
            package = filename.split("/")[0]
            result = subprocess.run(["go", "test", "-race", "-count=1", "-timeout=60s", "./" + package], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if result.returncode:
                print(f"{name}: KILLED")
                killed += 1
            else:
                print(f"{name}: SURVIVED")
        finally:
            path.write_bytes(original)
    print(f"Phase 37 mutations: {killed}/{len(MUTATIONS)} killed")
    raise SystemExit(killed != len(MUTATIONS))


if __name__ == "__main__":
    main()
