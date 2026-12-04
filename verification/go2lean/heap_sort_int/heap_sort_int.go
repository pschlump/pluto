/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package heap_sort_int provides concrete int wrappers and go2lean specs
// directly calling pluto/heap_sort.HeapSort[int].
package heap_sort_int

import "github.com/pschlump/pluto/heap_sort"

// SortAsc inserts xs via InsertArray and drains ascending via Sort().
func SortAsc(xs []int) []int {
	hs := heap_sort.NewHeapSort[int]()
	hs.InsertArray(xs)
	return hs.Sort()
}

// SpecSortAsc checks ascending order and multiset preservation.
//
// go2lean:spec SortAsc
func SpecSortAsc(xs []int, ret []int) bool {
	if len(ret) != len(xs) {
		return false
	}
	for i := 1; i < len(ret); i++ {
		if ret[i-1] > ret[i] {
			return false
		}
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

// SortDesc inserts xs via InsertArray and drains descending via SortDown().
func SortDesc(xs []int) []int {
	hs := heap_sort.NewHeapSort[int]()
	hs.InsertArray(xs)
	return hs.SortDown()
}

// SpecSortDesc checks descending order and exact length preservation.
//
// go2lean:spec SortDesc
func SpecSortDesc(xs []int, ret []int) bool {
	if len(ret) != len(xs) {
		return false
	}
	for i := 1; i < len(ret); i++ {
		if ret[i-1] < ret[i] {
			return false
		}
	}
	return true
}
