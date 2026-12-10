/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package binary_search_st_int provides concrete int wrappers and go2lean
// specs directly calling pluto/binary_search_st.BinarySearchST[int, int]
// over the natural ordering of int.  A table is built by putting every
// element of xs with the value valueOf(key); the specs re-derive the answers
// from xs, each stating for itself which keys are in xs and what value they
// carry — no spec calls the functions' helpers — so that go2lean's mutants
// of a function are seen by its spec.
package binary_search_st_int

import "github.com/pschlump/pluto/binary_search_st"

// valueOf is the value every key is put with.
func valueOf(k int) int {
	return 3*k + 1
}

func build(xs []int) *binary_search_st.BinarySearchST[int, int] {
	st := binary_search_st.NewBinarySearchST[int, int]()
	for i := 0; i < len(xs); i++ {
		st.Put(xs[i], valueOf(xs[i]))
	}
	return st
}

func in(xs []int, i int) bool {
	return i >= 0 && i < len(xs)
}

// minOf and maxOf are the smallest and largest element of xs — 0 when it
// is empty.
func minOf(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	m := xs[0]
	for i := 1; i < len(xs); i++ {
		if xs[i] < m {
			m = xs[i]
		}
	}
	return m
}

func maxOf(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	m := xs[0]
	for i := 1; i < len(xs); i++ {
		if xs[i] > m {
			m = xs[i]
		}
	}
	return m
}

// PutGet: a key that was put is found with its value.
func PutGet(xs []int, i int) (val int, found bool) {
	if in(xs, i) {
		val, found = build(xs).Get(xs[i])
	}
	return
}

// SpecPutGet.
//
// go2lean:spec PutGet
func SpecPutGet(xs []int, i int, val int, found bool) bool {
	return found == (0 <= i && i < len(xs)) && (found == false || val == 3*xs[i]+1)
}

// DeleteRemoves: deleting a key that is in xs succeeds and removes it.
func DeleteRemoves(xs []int, i int) (deleted bool, still bool) {
	if in(xs, i) {
		st := build(xs)
		deleted = st.Delete(xs[i])
		still = st.Contains(xs[i])
	}
	return
}

// SpecDeleteRemoves.
//
// go2lean:spec DeleteRemoves
func SpecDeleteRemoves(xs []int, i int, deleted bool, still bool) bool {
	return deleted == (0 <= i && i < len(xs)) && still == false
}

// RankRoundTrip: Rank gives the position AtIndex reads back as the key.
func RankRoundTrip(xs []int, i int) (found bool, same bool) {
	if in(xs, i) {
		st := build(xs)
		rank, ok := st.Rank(xs[i])
		found = ok
		if ok {
			k, _, ok2 := st.AtIndex(rank)
			same = ok2 && k == xs[i]
		}
	}
	return
}

// SpecRankRoundTrip.
//
// go2lean:spec RankRoundTrip
func SpecRankRoundTrip(xs []int, i int, found bool, same bool) bool {
	return found == (0 <= i && i < len(xs)) && same == found
}

// distinct counts the different elements of xs.
func distinct(xs []int) int {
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

// SortedDistinct: All yields the keys strictly ascending, each once.
func SortedDistinct(xs []int) (count int, sorted bool) {
	st := build(xs)
	sorted = true
	prev := 0
	for k, _ := range st.All() {
		if count > 0 && prev >= k {
			sorted = false
		}
		prev = k
		count++
	}
	return count, sorted
}

// SpecSortedDistinct: strictly ascending, and as many keys as xs has
// different ones.
//
// go2lean:spec SortedDistinct
func SpecSortedDistinct(xs []int, count int, sorted bool) bool {
	return sorted && count == distinct(xs)
}

// MinMax: of a non-empty table, FindMin is the smallest and FindMax the
// largest key, with their values.
func MinMax(xs []int) (minKey int, maxKey int, ok bool) {
	if len(xs) > 0 {
		st := build(xs)
		k1, _, ok1 := st.FindMin()
		k2, _, ok2 := st.FindMax()
		minKey, maxKey, ok = k1, k2, ok1 && ok2
	}
	return
}

// SpecMinMax.
//
// go2lean:spec MinMax
func SpecMinMax(xs []int, minKey int, maxKey int, ok bool) bool {
	return ok == (len(xs) > 0) && (ok == false || (minKey == minOf(xs) && maxKey == maxOf(xs)))
}

// FloorCeil: Floor is the greatest key at or below the probe, Ceil the
// least key at or above it, each when there is one.
func FloorCeil(xs []int, probe int) (fl int, flOK bool, ce int, ceOK bool) {
	fl, _, flOK = build(xs).Floor(probe)
	ce, _, ceOK = build(xs).Ceil(probe)
	return
}

// SpecFloorCeil.
//
// go2lean:spec FloorCeil
func SpecFloorCeil(xs []int, probe int, fl int, flOK bool, ce int, ceOK bool) bool {
	wantFL, wantCE := 0, 0
	hasFL, hasCE := false, false
	for i := 0; i < len(xs); i++ {
		if xs[i] <= probe && (hasFL == false || wantFL < xs[i]) {
			wantFL = xs[i]
			hasFL = true
		}
		if probe <= xs[i] && (hasCE == false || xs[i] < wantCE) {
			wantCE = xs[i]
			hasCE = true
		}
	}
	if flOK != hasFL || ceOK != hasCE {
		return false
	}
	return (flOK == false || fl == wantFL) && (ceOK == false || ce == wantCE)
}

// RangeCount: CountRange is the number of different keys in [lo, hi].
func RangeCount(xs []int, lo, hi int) (n int) {
	return build(xs).CountRange(lo, hi)
}

// SpecRangeCount.
//
// go2lean:spec RangeCount
func SpecRangeCount(xs []int, lo, hi int, n int) bool {
	want := 0
	for i := 0; i < len(xs); i++ {
		if lo <= xs[i] && xs[i] <= hi {
			first := true
			for j := 0; j < i; j++ {
				if xs[j] == xs[i] {
					first = false
				}
			}
			if first {
				want++
			}
		}
	}
	return n == want
}

// DeleteRangeRemoves: DeleteRange reports how many keys in [lo, hi] went,
// and none is left.
func DeleteRangeRemoves(xs []int, lo, hi int) (deleted int, clean bool) {
	st := build(xs)
	deleted = st.DeleteRange(lo, hi)
	clean = true
	for k, _ := range st.All() {
		if lo <= k && k <= hi {
			clean = false
		}
	}
	return
}

// SpecDeleteRangeRemoves.
//
// go2lean:spec DeleteRangeRemoves
func SpecDeleteRangeRemoves(xs []int, lo, hi int, deleted int, clean bool) bool {
	want := 0
	for i := 0; i < len(xs); i++ {
		if lo <= xs[i] && xs[i] <= hi {
			first := true
			for j := 0; j < i; j++ {
				if xs[j] == xs[i] {
					first = false
				}
			}
			if first {
				want++
			}
		}
	}
	return clean && deleted == want
}

// DeleteHeadRemovesMin: DeleteAtHead removes the smallest key and leaves
// the next one as the minimum.
func DeleteHeadRemovesMin(xs []int) (ok bool, next int, nextOK bool, n int) {
	st := build(xs)
	ok = st.DeleteAtHead()
	if st.Len() > 0 { // a next key is left to read
		next, _, nextOK = st.FindMin()
	}
	n = st.Len()
	return
}

// SpecDeleteHeadRemovesMin.
//
// go2lean:spec DeleteHeadRemovesMin
func SpecDeleteHeadRemovesMin(xs []int, ok bool, next int, nextOK bool, n int) bool {
	want, has := 0, false
	for i := 0; i < len(xs); i++ {
		if minOf(xs) < xs[i] && (has == false || xs[i] < want) {
			want = xs[i]
			has = true
		}
	}
	if ok != (len(xs) > 0) || n != distinct(xs)-b2i(ok) || nextOK != has {
		return false
	}
	return nextOK == false || next == want
}

// b2i is 1 for true.
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// DeleteTailRemovesMax: DeleteAtTail removes the largest key and leaves
// the next one as the maximum.
func DeleteTailRemovesMax(xs []int) (ok bool, next int, nextOK bool, n int) {
	st := build(xs)
	ok = st.DeleteAtTail()
	if st.Len() > 0 { // a next key is left to read
		next, _, nextOK = st.FindMax()
	}
	n = st.Len()
	return
}

// SpecDeleteTailRemovesMax.
//
// go2lean:spec DeleteTailRemovesMax
func SpecDeleteTailRemovesMax(xs []int, ok bool, next int, nextOK bool, n int) bool {
	want, has := 0, false
	for i := 0; i < len(xs); i++ {
		if xs[i] < maxOf(xs) && (has == false || want < xs[i]) {
			want = xs[i]
			has = true
		}
	}
	if ok != (len(xs) > 0) || n != distinct(xs)-b2i(ok) || nextOK != has {
		return false
	}
	return nextOK == false || next == want
}
