/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hash_tab_dll_int provides concrete wrappers and go2lean specs
// directly calling pluto/hash_tab_dll.HashTab[T], including live dll element
// handle retrieval, handle stability across Insert replacement, and O(1)
// DeleteFound removal.  Target helpers and spec oracles are strictly disjoint.
package hash_tab_dll_int

import "github.com/pschlump/pluto/hash_tab_dll"

type kvPair struct {
	k int
	v int
}

func eqInt(a, b int) bool {
	return a == b
}

func hashMod4(a int) uint64 {
	return uint64(a & 3)
}

func hashZero(_ int) uint64 {
	return 0
}

func eqKV(a, b kvPair) bool {
	return a.k == b.k
}

func hashKV(a kvPair) uint64 {
	return uint64(a.k & 3)
}

func buildTable(xs []int) *hash_tab_dll.HashTab[int] {
	ht := hash_tab_dll.NewHashTabFunc(eqInt, hashMod4, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht
}

func buildKVTable(xs []int) *hash_tab_dll.HashTab[kvPair] {
	ht := hash_tab_dll.NewHashTabFunc(eqKV, hashKV, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(kvPair{k: xs[i], v: 1})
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

func specB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Targets and specs ---

// InsertSearch: Search returns a handle holding k iff k appeared in xs.
func InsertSearch(xs []int, k int) (val int, found bool) {
	ht := buildTable(xs)
	el, ok := ht.Search(k)
	if ok {
		val = el.GetData()
	}
	return val, ok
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

// SearchDeleteFound: Search returns a live handle that DeleteFound splices out in O(1).
func SearchDeleteFound(xs []int, k int) (found bool, deleted bool, still bool, count int) {
	ht := buildTable(xs)
	el, ok := ht.Search(k)
	found = ok
	if ok {
		deleted = ht.DeleteFound(el)
	}
	still = ht.Contains(k)
	count = ht.Len()
	return
}

// go2lean:spec SearchDeleteFound
func SpecSearchDeleteFound(xs []int, k int, found bool, deleted bool, still bool, count int) bool {
	want := specHas(xs, k)
	return found == want && deleted == want && !still && count == specDistinct(xs)-specB2I(want)
}

// HandleSurvivesReplace: a handle from Search stays live across an Insert
// replacement, observes the new payload, and can then be removed by DeleteFound.
func HandleSurvivesReplace(xs []int, k int) (addedFirst bool, observedVal int, deleted bool, still bool, count int) {
	ht := buildKVTable(xs)
	addedFirst = ht.Insert(kvPair{k: k, v: 1})
	el, ok := ht.Search(kvPair{k: k})
	if ok {
		ht.Insert(kvPair{k: k, v: 2})
		observedVal = el.GetData().v
		deleted = ht.DeleteFound(el)
	}
	still = ht.Contains(kvPair{k: k})
	count = ht.Len()
	return
}

// go2lean:spec HandleSurvivesReplace
func SpecHandleSurvivesReplace(xs []int, k int, addedFirst bool, observedVal int, deleted bool, still bool, count int) bool {
	wasIn := specHas(xs, k)
	return addedFirst == !wasIn &&
		observedVal == 2 &&
		deleted &&
		!still &&
		count == specDistinct(xs)-specB2I(wasIn)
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

// ZeroHashAllCollide: constant hash 0 forces all entries into one dll bucket.
func ZeroHashAllCollide(xs []int, k int) (found bool, count int) {
	ht := hash_tab_dll.NewHashTabFunc(eqInt, hashZero, 5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht.Contains(k), ht.Len()
}

// go2lean:spec ZeroHashAllCollide
func SpecZeroHashAllCollide(xs []int, k int, found bool, count int) bool {
	return found == specHas(xs, k) && count == specDistinct(xs)
}
