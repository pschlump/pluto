/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package cuckoo_gobra_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/cuckoo"
)

// Go erasure of verification/gobra/cuckoo/cuckoo.gobra verifying placement,
// exact rollback on kick-limit exhaustion, lookup, and deletion against
// pluto/cuckoo.HashTab[int].

const (
	numPositions = 4
	minTableSize = 256
	maxKicks     = 128
)

type gobraSlot struct {
	data int
	hash uint64
	used bool
}

type gobraSaved struct {
	pos  int
	prev gobraSlot
}

func posOf(h uint64, i int, size int) int {
	switch i {
	case 0:
		return int(h % uint64(size))
	case 1:
		return int((h / 16) % uint64(size))
	case 2:
		return int((h / 256) % uint64(size))
	default:
		return int((h / 4096) % uint64(size))
	}
}

func saveFirst(slots []gobraSlot, saved []gobraSaved, nSaved int, p int) int {
	for i := 0; i < nSaved; i++ {
		if saved[i].pos == p {
			return nSaved
		}
	}
	saved[nSaved] = gobraSaved{pos: p, prev: slots[p]}
	return nSaved + 1
}

func rollbackSlots(slots []gobraSlot, saved []gobraSaved, nSaved int) {
	for i := 0; i < nSaved; i++ {
		slots[saved[i].pos] = saved[i].prev
	}
}

func placeInto(slots []gobraSlot, h uint64, item int) bool {
	size := len(slots)
	cur, curH := item, h
	for i := 0; i < numPositions; i++ {
		p := posOf(curH, i, size)
		if !slots[p].used {
			slots[p] = gobraSlot{data: cur, hash: curH, used: true}
			return true
		}
	}
	st := h + 1
	saved := make([]gobraSaved, maxKicks)
	nSaved := 0
	for kicks := 0; kicks < maxKicks; kicks++ {
		st = st + 1
		idx := int(st % 4)
		p := posOf(curH, idx, size)
		if !slots[p].used {
			slots[p] = gobraSlot{data: cur, hash: curH, used: true}
			return true
		}
		nSaved = saveFirst(slots, saved, nSaved, p)
		displaced := slots[p]
		slots[p] = gobraSlot{data: cur, hash: curH, used: true}
		cur, curH = displaced.data, displaced.hash
		for i := 0; i < numPositions; i++ {
			q := posOf(curH, i, size)
			if !slots[q].used {
				slots[q] = gobraSlot{data: cur, hash: curH, used: true}
				return true
			}
		}
	}
	rollbackSlots(slots, saved, nSaved)
	return false
}

func searchSlot(slots []gobraSlot, h uint64, find int) (int, bool) {
	size := len(slots)
	for i := 0; i < numPositions; i++ {
		p := posOf(h, i, size)
		if slots[p].used && slots[p].hash == h && slots[p].data == find {
			return slots[p].data, true
		}
	}
	return 0, false
}

func deleteSlot(slots []gobraSlot, h uint64, find int) bool {
	size := len(slots)
	for i := 0; i < numPositions; i++ {
		p := posOf(h, i, size)
		if slots[p].used && slots[p].hash == h && slots[p].data == find {
			slots[p] = gobraSlot{}
			return true
		}
	}
	return false
}

func TestGobraCuckooRollbackAndDifferential(t *testing.T) {
	// 1. Exact rollback on kick-limit failure: 5 distinct items sharing hash 0x12345
	//    only have 4 candidate slots, so the 5th MUST fail and roll back identically.
	slots := make([]gobraSlot, minTableSize)
	const sharedHash uint64 = 0x123456789ABCDEF0
	for i := 1; i <= 4; i++ {
		if !placeInto(slots, sharedHash, i) {
			t.Fatalf("expected item %d to place in 4-slot cluster", i)
		}
	}
	snap := append([]gobraSlot(nil), slots...)
	if placeInto(slots, sharedHash, 5) {
		t.Fatal("expected 5th item with identical hash to fail placement")
	}
	for i := range slots {
		if slots[i] != snap[i] {
			t.Fatalf("rollback mismatch at slot %d: got %+v, want %+v", i, slots[i], snap[i])
		}
	}

	// 2. Differential check against pluto/cuckoo.HashTab[int] under a spread hash.
	hashFn := func(x int) uint64 {
		u := uint64(x) * 0x9E3779B97F4A7C15
		return u ^ (u >> 27)
	}
	eqFn := func(a, b int) bool { return a == b }
	pt := cuckoo.NewHashTabFunc(eqFn, hashFn, minTableSize, 0.99, 0.01)
	gSlots := make([]gobraSlot, minTableSize)
	rng := rand.New(rand.NewSource(10001))
	for step := 0; step < 300; step++ {
		k := rng.Intn(120)
		h := hashFn(k)
		switch rng.Intn(3) {
		case 0:
			_, gHas := searchSlot(gSlots, h, k)
			pAdded := pt.Insert(k)
			if !gHas {
				if !placeInto(gSlots, h, k) {
					t.Fatalf("step %d: gobra placeInto failed unexpectedly", step)
				}
			}
			if pAdded != !gHas {
				t.Fatalf("step %d Insert(%d): pluto=%v, gobraAdded=%v", step, k, pAdded, !gHas)
			}
		case 1:
			gv, gf := searchSlot(gSlots, h, k)
			pv, pf := pt.Search(k)
			if gv != pv || gf != pf {
				t.Fatalf("step %d Search(%d): gobra=(%d,%v) pluto=(%d,%v)", step, k, gv, gf, pv, pf)
			}
		case 2:
			gd := deleteSlot(gSlots, h, k)
			pd := pt.Delete(k)
			if gd != pd {
				t.Fatalf("step %d Delete(%d): gobra=%v pluto=%v", step, k, gd, pd)
			}
		}
	}
}
