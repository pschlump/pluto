/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package multiway_merge_int provides concrete wrappers and go2lean specs
// directly calling pluto/multiway_merge.MergeK and MergeKFunc.
package multiway_merge_int

import "github.com/pschlump/pluto/multiway_merge"

type Pair struct {
	Key int
	Tag int
}

// cmpPair is written with < / > and never as a.Key - b.Key: a subtracting
// comparator overflows on extreme keys and stops being a total order.
func cmpPair(a, b Pair) int {
	if a.Key < b.Key {
		return -1
	}
	if a.Key > b.Key {
		return 1
	}
	return 0
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// sortSmall is a plain insertion sort using the non-overflowing comparator.
func sortSmall(xs []int) []int {
	out := make([]int, len(xs))
	copy(out, xs)
	for i := 1; i < len(out); i++ {
		v := out[i]
		j := i - 1
		for j >= 0 && cmpInt(out[j], v) > 0 {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = v
	}
	return out
}

// MergeTwoSorted sorts a and b, tags every element with its global input
// position (a before b), merges the two runs with MergeKFunc, and checks
// sortedness and stream-order stability on ties.
func MergeTwoSorted(a []int, b []int) bool {
	sa := sortSmall(a)
	sb := sortSmall(b)
	pa := make([]Pair, len(sa))
	pb := make([]Pair, len(sb))
	for i := 0; i < len(sa); i++ {
		pa[i] = Pair{Key: sa[i], Tag: i}
	}
	for i := 0; i < len(sb); i++ {
		pb[i] = Pair{Key: sb[i], Tag: len(sa) + i}
	}
	merged := multiway_merge.MergeKFunc(cmpPair, pa, pb)
	if len(merged) != len(sa)+len(sb) {
		return false
	}
	for i := 1; i < len(merged); i++ {
		if merged[i-1].Key > merged[i].Key {
			return false
		}
		if merged[i-1].Key == merged[i].Key && merged[i-1].Tag >= merged[i].Tag {
			return false
		}
	}
	return true
}

// SpecMergeTwoSorted asserts sorted and stable 2-way merge via MergeKFunc.
//
// go2lean:spec MergeTwoSorted
func SpecMergeTwoSorted(_ []int, _ []int, ok bool) bool {
	return ok
}

// MergeKEmpty asserts the documented empty-input contract: no streams yields
// an empty non-nil slice, and nil/empty streams contribute nothing.
func MergeKEmpty() bool {
	out := multiway_merge.MergeK[int]()
	if out == nil || len(out) != 0 {
		return false
	}
	one := multiway_merge.MergeK[int](nil, []int{}, []int{4})
	return len(one) == 1 && one[0] == 4
}

// SpecMergeKEmpty asserts MergeK's nil/empty-stream tolerance.
//
// go2lean:spec MergeKEmpty
func SpecMergeKEmpty(ok bool) bool {
	return ok
}
