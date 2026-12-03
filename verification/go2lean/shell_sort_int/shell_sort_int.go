/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package shell_sort_int provides concrete int wrappers and go2lean specs
// directly calling pluto/shell_sort.Sort[int].
package shell_sort_int

import "github.com/pschlump/pluto/shell_sort"

// SortInt copies xs, sorts the copy with pluto/shell_sort.Sort[int], and
// returns the sorted slice. Copying keeps the input slice intact so Go
// postcondition specs can compare input and output multisets directly.
func SortInt(xs []int) []int {
	out := make([]int, len(xs))
	copy(out, xs)
	shell_sort.Sort(out)
	return out
}

// SpecSortIntSorted checks that SortInt returns a non-decreasing slice of the
// same length as its input.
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

// SpecSortIntPermutation checks that SortInt preserves element multiplicities
// (output is a permutation of input).
//
// go2lean:spec SortInt
func SpecSortIntPermutation(xs []int, ret []int) bool {
	if len(ret) != len(xs) {
		return false
	}
	for i := 0; i < len(xs); i++ {
		v := xs[i]
		cIn := 0
		for j := 0; j < len(xs); j++ {
			if xs[j] == v {
				cIn++
			}
		}
		cOut := 0
		for j := 0; j < len(ret); j++ {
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
