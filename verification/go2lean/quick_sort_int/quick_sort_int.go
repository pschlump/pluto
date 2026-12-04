/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package quick_sort_int provides concrete int wrappers and go2lean specs
// directly calling pluto/quick_sort.Sort.
package quick_sort_int

import "github.com/pschlump/pluto/quick_sort"

// SortInt sorts a copy of xs using pluto/quick_sort.Sort.
func SortInt(xs []int) []int {
	out := make([]int, len(xs))
	copy(out, xs)
	quick_sort.Sort(out)
	return out
}

// SpecSortIntSorted checks non-decreasing order and length preservation.
//
// go2lean:spec SortInt
func SpecSortIntSorted(xs []int, ret []int) bool {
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

// SpecSortIntPermutation checks multiset preservation.
//
// go2lean:spec SortInt
func SpecSortIntPermutation(xs []int, ret []int) bool {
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
