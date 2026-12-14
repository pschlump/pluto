#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("lru-veto", "lru/lru.go", "func (c *Lru[K, V]) evictOne() bool {\n\tfor e := c.ll.Back(); e != nil; e = e.Prev() {\n\t\tent := e.Value.(lruEntry[K, V])\n\t\tif c.evictable != nil && !c.evictable(ent.key, ent.value) {", "func (c *Lru[K, V]) evictOne() bool {\n\tfor e := c.ll.Back(); e != nil; e = e.Prev() {\n\t\tent := e.Value.(lruEntry[K, V])\n\t\tif false {"),
    ("lru-capacity", "lru/lru.go", "for c.ll.Len() >= c.capacity {", "for c.ll.Len() > c.capacity {"),
    ("lfu-decay-saturation", "lfu/counter.go", "if periods > int(counter) {", "if periods > int(counter)+1 {"),
    ("lfu-clock-wrap", "lfu/counter.go", "return 65535 - int(lastMin) + int(now)", "return int(now)"),
    ("tiny-admission-tie", "tiny_lfu/tiny_lfu.go", "if c.sketch.Frequency(candidate) > c.sketch.Frequency(victim) {", "if c.sketch.Frequency(candidate) >= c.sketch.Frequency(victim) {"),
    ("tiny-protected-bound", "tiny_lfu/tiny_lfu.go", "for c.sizeProtected > c.maxProtected {", "for c.sizeProtected >= c.maxProtected {"),
]


def run(package):
    return subprocess.run(["go", "test", "-count=1", "-timeout=90s", package], cwd=ROOT, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT).returncode


def main():
    killed = 0
    for name, filename, old, new in MUTATIONS:
        path = ROOT / filename
        original = path.read_bytes()
        assert original.count(old.encode()) == 1, name
        try:
            path.write_bytes(original.replace(old.encode(), new.encode()))
            if run("./" + filename.split("/")[0]) != 0:
                print(f"{name}: KILLED")
                killed += 1
            else:
                print(f"{name}: SURVIVED")
        finally:
            path.write_bytes(original)
    print(f"Phase 35 mutations: {killed}/{len(MUTATIONS)} killed")
    raise SystemExit(killed != len(MUTATIONS))


if __name__ == "__main__":
    main()
