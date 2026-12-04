/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package bag_int provides concrete int wrappers and go2lean specs
// directly exercising pluto/bag.Bag[int].
package bag_int

import "github.com/pschlump/pluto/bag"

// AddAllAndSlice adds every element of xs to a zero-value Bag[int], verifies
// Clone() independence and Truncate(), and returns the insertion-order Slice().
func AddAllAndSlice(xs []int) ([]int, bool) {
	var b bag.Bag[int]
	for i := 0; i < len(xs); i++ {
		b.Add(xs[i])
	}
	sl := b.Slice()
	dup := b.Clone()
	ok := b.Len() == len(xs) && dup.Len() == len(xs) && b.IsEmpty() == (len(xs) == 0)
	b.Truncate()
	if !b.IsEmpty() || b.Len() != 0 || dup.Len() != len(xs) {
		ok = false
	}
	return sl, ok
}

// SpecAddAllAndSliceInsertionOrder checks that Bag preserves exact insertion order.
//
// go2lean:spec AddAllAndSlice
func SpecAddAllAndSliceInsertionOrder(xs []int, ret []int, ok bool) bool {
	if !ok || len(ret) != len(xs) {
		return false
	}
	for i := 0; i < len(xs); i++ {
		if ret[i] != xs[i] {
			return false
		}
	}
	return true
}
