/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hash_tab_bt_int provides concrete int wrappers and go2lean specs
// directly calling pluto/hash_tab_bt.HashTab[int], including single-bucket
// ascending BST walk order before and after deletion.  Target helpers and
// spec oracles are strictly disjoint.
package hash_tab_bt_int

import "github.com/pschlump/pluto/hash_tab_bt"

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func hashMod4(a int) uint64 {
	return uint64(a & 3)
}

func hashZero(_ int) uint64 {
	return 0
}

func buildTable(xs []int) *hash_tab_bt.HashTab[int] {
	ht := hash_tab_bt.NewHashTabFunc(cmpInt, hashMod4, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht
}

func buildSingleBucket(xs []int) *hash_tab_bt.HashTab[int] {
	ht := hash_tab_bt.NewHashTabFunc(cmpInt, hashZero, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht
}

// --- Spec-only pure helpers ---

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

// InsertReplace: Insert reports added iff k was absent and updates Len accordingly.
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

// DeleteRemoves: Delete removes k iff present and decrements Len.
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
	ht := hash_tab_bt.NewHashTabFunc(cmpInt, hashMod4, 5)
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

// SingleBucketSortedWalk: when all keys collide into bucket 0, Walk yields them strictly ascending.
func SingleBucketSortedWalk(xs []int) (count int, sorted bool) {
	ht := buildSingleBucket(xs)
	sorted = true
	prev := 0
	ht.Walk(func(_ int, data int) bool {
		if count > 0 && prev >= data {
			sorted = false
		}
		prev = data
		count++
		return true
	})
	return
}

// go2lean:spec SingleBucketSortedWalk
func SpecSingleBucketSortedWalk(xs []int, count int, sorted bool) bool {
	return sorted && count == specDistinct(xs)
}

// DeleteSingleBucketSorted: deleting k from a colliding BST bucket preserves strict ascending order.
func DeleteSingleBucketSorted(xs []int, k int) (deleted bool, still bool, sorted bool, count int) {
	ht := buildSingleBucket(xs)
	deleted = ht.Delete(k)
	still = ht.Contains(k)
	sorted = true
	prev := 0
	ht.Walk(func(_ int, data int) bool {
		if count > 0 && prev >= data {
			sorted = false
		}
		prev = data
		count++
		return true
	})
	return
}

// go2lean:spec DeleteSingleBucketSorted
func SpecDeleteSingleBucketSorted(xs []int, k int, deleted bool, still bool, sorted bool, count int) bool {
	want := specHas(xs, k)
	return deleted == want && !still && sorted && count == specDistinct(xs)-specB2I(want)
}
