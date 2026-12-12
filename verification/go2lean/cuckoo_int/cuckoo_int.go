/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package cuckoo_int provides concrete int wrappers and go2lean specs
// directly calling pluto/cuckoo.HashTab[int].  Every wrapper uses a
// deterministic bijective 64-bit hash via NewHashTabFunc so distinct ints
// never hit the pathological collision panic.  Target helpers and spec
// oracles are strictly disjoint.
package cuckoo_int

import "github.com/pschlump/pluto/cuckoo"

func eqInt(a, b int) bool {
	return a == b
}

// Spread 64-bit bijective mix (multiplication by odd constant + xorshift)
// so distinct integers always have distinct 64-bit base hashes.
func hashSpread(a int) uint64 {
	u := uint64(a) * 0x9E3779B97F4A7C15
	return u ^ (u >> 27)
}

func buildTable(xs []int) *cuckoo.HashTab[int] {
	ht := cuckoo.NewHashTabFunc(eqInt, hashSpread, 256, 0.85, 0.20)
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

func specB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Targets and specs ---

func InsertSearch(xs []int, k int) (val int, found bool) {
	ht := buildTable(xs)
	return ht.Search(k)
}

// go2lean:spec InsertSearch
func SpecInsertSearch(xs []int, k int, val int, found bool) bool {
	want := specHas(xs, k)
	return found == want && (!found || val == k)
}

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
