/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hash_tab_int provides concrete int wrappers and go2lean specs
// directly calling pluto/hash_tab.HashTab[int].  Every wrapper uses a
// deterministic pure hash function via NewHashTabFunc so go2lean's symbolic
// and property search sees exact, repeatable behavior.  Target helpers and
// spec oracles are strictly disjoint so go2lean's mutation pass can observe
// any change in a target helper.
package hash_tab_int

import "github.com/pschlump/pluto/hash_tab"

func eqInt(a, b int) bool {
	return a == b
}

func hashMod4(a int) uint64 {
	return uint64(a & 3)
}

func hashZero(_ int) uint64 {
	return 0
}

func buildTable(xs []int) *hash_tab.HashTab[int] {
	ht := hash_tab.NewHashTabFunc(eqInt, hashMod4, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht
}

// --- Spec-only pure helpers (never called by target functions) ---

func specHas(xs []int, k int) bool {
	for i := 0; i < len(xs); i++ {
		if xs[i] == k {
			return true
		}
	}
	return false
}

func specDistinct(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specHasEven(xs []int) bool {
	for i := 0; i < len(xs); i++ {
		if xs[i]%2 == 0 {
			return true
		}
	}
	return false
}

func specDistinctOdd(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		if xs[i]%2 == 0 {
			continue
		}
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specIntersects(xs, ys []int) bool {
	for i := 0; i < len(ys); i++ {
		if specHas(xs, ys[i]) {
			return true
		}
	}
	return false
}

func specDiffDistinct(xs, ys []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		if specHas(ys, xs[i]) {
			continue
		}
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Targets and specs ---

// InsertSearch: a key is found iff it appeared in xs.
func InsertSearch(xs []int, k int) (val int, found bool) {
	ht := buildTable(xs)
	return ht.Search(k)
}

// go2lean:spec InsertSearch
func SpecInsertSearch(xs []int, k int, val int, found bool) bool {
	want := specHas(xs, k)
	return found == want && (!found || val == k)
}

// InsertReplace: inserting k reports added iff k was absent and adjusts Len by 0 or 1.
func InsertReplace(xs []int, k int) (added bool, count int) {
	ht := buildTable(xs)
	added = ht.Insert(k)
	count = ht.Len()
	return
}

// go2lean:spec InsertReplace
func SpecInsertReplace(xs []int, k int, added bool, count int) bool {
	wantAdded := !specHas(xs, k)
	return added == wantAdded && count == specDistinct(xs)+specB2I(wantAdded)
}

// DeleteRemoves: deleting k reports found iff k was present, removes it, and decrements Len.
func DeleteRemoves(xs []int, k int) (deleted bool, still bool, count int) {
	ht := buildTable(xs)
	deleted = ht.Delete(k)
	still = ht.Contains(k)
	count = ht.Len()
	return
}

// go2lean:spec DeleteRemoves
func SpecDeleteRemoves(xs []int, k int, deleted bool, still bool, count int) bool {
	want := specHas(xs, k)
	return deleted == want && !still && count == specDistinct(xs)-specB2I(want)
}

// TruncateClears: Truncate empties a populated table completely.
func TruncateClears(xs []int) (before int, empty bool, after int) {
	ht := buildTable(xs)
	before = ht.Len()
	ht.Truncate()
	return before, ht.IsEmpty(), ht.Len()
}

// go2lean:spec TruncateClears
func SpecTruncateClears(xs []int, before int, empty bool, after int) bool {
	return before == specDistinct(xs) && empty && after == 0
}

// CloneEqualIndependent: Clone equals the original and mutating the clone leaves the original unchanged.
func CloneEqualIndependent(xs []int, extra int) (eqBefore bool, eqAfter bool, origHas bool) {
	ht := buildTable(xs)
	dup := ht.Clone()
	eqBefore = ht.Equal(dup)
	dup.Insert(extra)
	eqAfter = ht.Equal(dup)
	origHas = ht.Contains(extra)
	return
}

// go2lean:spec CloneEqualIndependent
func SpecCloneEqualIndependent(xs []int, extra int, eqBefore bool, eqAfter bool, origHas bool) bool {
	had := specHas(xs, extra)
	return eqBefore && eqAfter == had && origHas == had
}

// DeleteFuncEven: DeleteFunc removes exactly the even elements.
func DeleteFuncEven(xs []int) (changed bool, count int) {
	ht := buildTable(xs)
	changed = ht.DeleteFunc(func(x int) bool { return x%2 == 0 })
	count = ht.Len()
	return
}

// go2lean:spec DeleteFuncEven
func SpecDeleteFuncEven(xs []int, changed bool, count int) bool {
	return changed == specHasEven(xs) && count == specDistinctOdd(xs)
}

// InsertDeleteSlice: InsertSlice followed by DeleteSlice leaves the set difference.
func InsertDeleteSlice(xs, ys []int) (addedAny bool, removedAny bool, count int) {
	ht := hash_tab.NewHashTabFunc(eqInt, hashMod4, 5)
	addedAny = ht.InsertSlice(xs)
	removedAny = ht.DeleteSlice(ys)
	count = ht.Len()
	return
}

// go2lean:spec InsertDeleteSlice
func SpecInsertDeleteSlice(xs, ys []int, addedAny bool, removedAny bool, count int) bool {
	return addedAny == (len(xs) > 0) &&
		removedAny == specIntersects(xs, ys) &&
		count == specDiffDistinct(xs, ys)
}

// WalkCompletes: Walk visits every distinct element once and returns true.
func WalkCompletes(xs []int) (completed bool, visited int) {
	ht := buildTable(xs)
	completed = ht.Walk(func(_ int, _ int) bool {
		visited++
		return true
	})
	return
}

// go2lean:spec WalkCompletes
func SpecWalkCompletes(xs []int, completed bool, visited int) bool {
	return completed && visited == specDistinct(xs)
}

// ZeroHashAllCollide: constant hash 0 forces every key into one bucket chain.
func ZeroHashAllCollide(xs []int, k int) (found bool, count int) {
	ht := hash_tab.NewHashTabFunc(eqInt, hashZero, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht.Contains(k), ht.Len()
}

// go2lean:spec ZeroHashAllCollide
func SpecZeroHashAllCollide(xs []int, k int, found bool, count int) bool {
	return found == specHas(xs, k) && count == specDistinct(xs)
}
