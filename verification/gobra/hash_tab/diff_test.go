/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hash_tab_gobra_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/hash_tab"
)

// Exact Go erasure of verification/gobra/hash_tab/hash_tab.gobra (identical
// structs and executable statements, without Gobra ghost specifications),
// differentially tested against pluto/hash_tab.HashTab[int].

type gobraBucketNode struct {
	data int
	hash uint64
	next *gobraBucketNode
}

type gobraHashTab struct {
	buckets []*gobraBucketNode
	size    int
	length  int
}

func chainSearch(head *gobraBucketNode, h uint64, find int) (int, bool) {
	if head == nil {
		return 0, false
	}
	if head.hash == h && head.data == find {
		return head.data, true
	}
	return chainSearch(head.next, h, find)
}

func chainReplace(head *gobraBucketNode, h uint64, item int) bool {
	if head == nil {
		return false
	}
	if head.hash == h && head.data == item {
		head.data = item
		return true
	}
	return chainReplace(head.next, h, item)
}

func chainInsert(head *gobraBucketNode, h uint64, item int) (*gobraBucketNode, bool) {
	if chainReplace(head, h, item) {
		return head, false
	}
	return &gobraBucketNode{data: item, hash: h, next: head}, true
}

func chainDelete(head *gobraBucketNode, h uint64, find int) (*gobraBucketNode, bool) {
	if head == nil {
		return nil, false
	}
	if head.hash == h && head.data == find {
		return head.next, true
	}
	nextHead, ok := chainDelete(head.next, h, find)
	head.next = nextHead
	return head, ok
}

func chainClone(head *gobraBucketNode) *gobraBucketNode {
	if head == nil {
		return nil
	}
	return &gobraBucketNode{data: head.data, hash: head.hash, next: chainClone(head.next)}
}

func newGobraHashTab(n int) *gobraHashTab {
	return &gobraHashTab{
		buckets: make([]*gobraBucketNode, n),
		size:    n,
		length:  0,
	}
}

func bucketOf(h uint64, size int) int {
	return int(h % uint64(size))
}

func (ht *gobraHashTab) Insert(h uint64, item int) bool {
	b := bucketOf(h, ht.size)
	newHead, added := chainInsert(ht.buckets[b], h, item)
	ht.buckets[b] = newHead
	if added {
		ht.length++
	}
	return added
}

func (ht *gobraHashTab) Search(h uint64, find int) (int, bool) {
	b := bucketOf(h, ht.size)
	if ht.buckets[b] == nil {
		return 0, false
	}
	return chainSearch(ht.buckets[b], h, find)
}

func (ht *gobraHashTab) Delete(h uint64, find int) bool {
	b := bucketOf(h, ht.size)
	if ht.buckets[b] == nil {
		return false
	}
	newHead, found := chainDelete(ht.buckets[b], h, find)
	ht.buckets[b] = newHead
	if found {
		ht.length--
	}
	return found
}

func (ht *gobraHashTab) Truncate() {
	for k := 0; k < ht.size; k++ {
		ht.buckets[k] = nil
	}
	ht.length = 0
}

func (ht *gobraHashTab) Clone() *gobraHashTab {
	res := &gobraHashTab{
		buckets: make([]*gobraBucketNode, ht.size),
		size:    ht.size,
		length:  ht.length,
	}
	for k := 0; k < ht.size; k++ {
		if ht.buckets[k] != nil {
			res.buckets[k] = chainClone(ht.buckets[k])
		}
	}
	return res
}

func TestGobraHashTabDifferential(t *testing.T) {
	hashFns := []func(int) uint64{
		func(_ int) uint64 { return 0 },
		func(x int) uint64 { return uint64(x & 3) },
		func(x int) uint64 { return uint64((x*31 + 7) & 0xFFFF) },
	}
	sizes := []int{5, 7, 11}
	rng := rand.New(rand.NewSource(9901))

	for hi, hf := range hashFns {
		for _, n := range sizes {
			g := newGobraHashTab(n)
			p := hash_tab.NewHashTabFunc(func(a, b int) bool { return a == b }, hf, n)

			checkLayout := func(step int) {
				if g.length != p.Len() {
					t.Fatalf("hash=%d n=%d step=%d: len gobra=%d pluto=%d", hi, n, step, g.length, p.Len())
				}
				var gPairs [][2]int
				for b, head := range g.buckets {
					for cur := head; cur != nil; cur = cur.next {
						gPairs = append(gPairs, [2]int{b, cur.data})
					}
				}
				var pPairs [][2]int
				for b, v := range p.All() {
					pPairs = append(pPairs, [2]int{b, v})
				}
				if len(gPairs) != len(pPairs) {
					t.Fatalf("hash=%d n=%d step=%d: layout len gobra=%d pluto=%d", hi, n, step, len(gPairs), len(pPairs))
				}
				for i := range gPairs {
					if gPairs[i] != pPairs[i] {
						t.Fatalf("hash=%d n=%d step=%d idx=%d: gobra=%v pluto=%v", hi, n, step, i, gPairs[i], pPairs[i])
					}
				}
			}

			for step := 0; step < 250; step++ {
				k := rng.Intn(30) - 5
				h := hf(k)
				switch rng.Intn(10) {
				case 0, 1, 2, 3:
					ga := g.Insert(h, k)
					pa := p.Insert(k)
					if ga != pa {
						t.Fatalf("Insert(%d): gobra=%v pluto=%v", k, ga, pa)
					}
				case 4, 5:
					gv, gf := g.Search(h, k)
					pv, pf := p.Search(k)
					if gv != pv || gf != pf {
						t.Fatalf("Search(%d): gobra=(%d,%v) pluto=(%d,%v)", k, gv, gf, pv, pf)
					}
				case 6, 7:
					gd := g.Delete(h, k)
					pd := p.Delete(k)
					if gd != pd {
						t.Fatalf("Delete(%d): gobra=%v pluto=%v", k, gd, pd)
					}
				case 8:
					gc := g.Clone()
					pc := p.Clone()
					gc.Insert(hf(999), 999)
					pc.Insert(999)
					if gc.length != pc.Len() {
						t.Fatalf("Clone+Insert: gobra=%d pluto=%d", gc.length, pc.Len())
					}
					if _, found := g.Search(hf(999), 999); found {
						t.Fatalf("Clone mutation leaked to gobra original")
					}
				case 9:
					if rng.Intn(5) == 0 {
						g.Truncate()
						p.Truncate()
					}
				}
				if step%10 == 0 {
					checkLayout(step)
				}
			}
			checkLayout(250)
		}
	}
}
