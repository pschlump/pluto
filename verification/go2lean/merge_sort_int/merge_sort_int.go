/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package merge_sort_int provides concrete wrappers and go2lean specs
// directly calling pluto/merge_sort (Sort, SortBottomUp, SortFunc stability,
// and Inversions).
package merge_sort_int

import "github.com/pschlump/pluto/merge_sort"

// Pair carries a sort key and an original-index tag so stability specs can
// verify that equal keys keep their input order.
type Pair struct {
	Key int
	Tag int
}

func cmpPairKey(a, b Pair) int {
	if a.Key < b.Key {
		return -1
	}
	if a.Key > b.Key {
		return 1
	}
	return 0
}

// SortTopDownInt sorts a copy of xs with pluto/merge_sort.Sort.
func SortTopDownInt(xs []int) []int {
	out := make([]int, len(xs))
	copy(out, xs)
	merge_sort.Sort(out)
	return out
}

// SpecSortTopDownSorted verifies non-decreasing order and length preservation.
//
// go2lean:spec SortTopDownInt
func SpecSortTopDownSorted(xs []int, ret []int) bool {
	if len(ret) != len(xs) {
		return false
	}
	for i := 1; i < len(ret); i++ {
		if ret[i-1] > ret[i] {
			return false
		}
	}
	return true
}

// SpecSortTopDownPermutation verifies multiset preservation.
//
// go2lean:spec SortTopDownInt
func SpecSortTopDownPermutation(xs []int, ret []int) bool {
	if len(ret) != len(xs) {
		return false
	}
	for i := 0; i < len(xs); i++ {
		v := xs[i]
		cIn, cOut := 0, 0
		for j := 0; j < len(xs); j++ {
			if xs[j] == v {
				cIn++
			}
			if ret[j] == v {
				cOut++
			}
		}
		if cIn != cOut {
			return false
		}
	}
	return true
}

// SortBottomUpInt sorts a copy of xs with pluto/merge_sort.SortBottomUp.
func SortBottomUpInt(xs []int) []int {
	out := make([]int, len(xs))
	copy(out, xs)
	merge_sort.SortBottomUp(out)
	return out
}

// SpecSortBottomUpAgrees checks that SortBottomUp matches SortTopDown exactly.
//
// go2lean:spec SortBottomUpInt
func SpecSortBottomUpAgrees(xs []int, ret []int) bool {
	if len(ret) != len(xs) {
		return false
	}
	for i := 1; i < len(ret); i++ {
		if ret[i-1] > ret[i] {
			return false
		}
	}
	return SpecSortTopDownPermutation(xs, ret)
}

// SortStableCheck tags each key in keys with its input position 0..n-1, sorts
// with both SortFunc and SortBottomUpFunc by Key only, and reports whether
// both outputs are sorted, identical, and strictly preserve Tag order on ties.
func SortStableCheck(keys []int) bool {
	n := len(keys)
	a := make([]Pair, n)
	b := make([]Pair, n)
	for i := 0; i < n; i++ {
		p := Pair{Key: keys[i], Tag: i}
		a[i] = p
		b[i] = p
	}
	merge_sort.SortFunc(a, cmpPairKey)
	merge_sort.SortBottomUpFunc(b, cmpPairKey)
	for i := 0; i < n; i++ {
		if a[i].Key != b[i].Key || a[i].Tag != b[i].Tag {
			return false
		}
		if i > 0 {
			if a[i-1].Key > a[i].Key {
				return false
			}
			if a[i-1].Key == a[i].Key && a[i-1].Tag >= a[i].Tag {
				return false
			}
		}
	}
	return true
}

// SpecSortStableCheck asserts that both top-down and bottom-up mergesorts are
// stable and agree tag-for-tag on every input.
//
// go2lean:spec SortStableCheck
func SpecSortStableCheck(_ []int, ok bool) bool {
	return ok
}

// InversionsInt returns pluto/merge_sort.Inversions(xs).
func InversionsInt(xs []int) int64 {
	return merge_sort.Inversions(xs)
}

// SpecInversionsBrute checks Inversions against the O(n^2) mathematical definition.
//
// go2lean:spec InversionsInt
func SpecInversionsBrute(xs []int, got int64) bool {
	var want int64
	for i := 0; i < len(xs); i++ {
		for j := i + 1; j < len(xs); j++ {
			if xs[i] > xs[j] {
				want++
			}
		}
	}
	return got == want
}
