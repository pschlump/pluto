/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package heap_int provides concrete int wrappers and go2lean specs
// directly calling pluto/heap.Heap[int].
package heap_int

import "github.com/pschlump/pluto/heap"

// PushAllAndDrain pushes every element of xs into a fresh pluto/heap.NewHeap[int]()
// and pops all elements into a returned slice.
func PushAllAndDrain(xs []int) []int {
	h := heap.NewHeap[int]()
	for i := 0; i < len(xs); i++ {
		h.Push(xs[i])
	}
	out := make([]int, 0, len(xs))
	for !h.IsEmpty() {
		v, ok := h.Pop()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// SpecPushAllAndDrainSorted checks that draining a min-heap yields elements in
// non-decreasing order with exact length preservation.
//
// go2lean:spec PushAllAndDrain
func SpecPushAllAndDrainSorted(xs []int, ret []int) bool {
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

// SpecPushAllAndDrainPermutation checks that Push + Pop preserves the input multiset.
//
// go2lean:spec PushAllAndDrain
func SpecPushAllAndDrainPermutation(xs []int, ret []int) bool {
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

// PushAndFix pushes xs, calls Fix(idx, newVal), and drains the heap.
func PushAndFix(xs []int, idx int, newVal int) ([]int, bool) {
	h := heap.NewHeap[int]()
	for i := 0; i < len(xs); i++ {
		h.Push(xs[i])
	}
	ok := h.Fix(idx, newVal)
	out := make([]int, 0, h.Len())
	for !h.IsEmpty() {
		v, popped := h.Pop()
		if !popped {
			break
		}
		out = append(out, v)
	}
	return out, ok
}

// SpecPushAndFix checks Fix bounds reporting and heap-order preservation.
//
// go2lean:spec PushAndFix
func SpecPushAndFix(xs []int, idx int, newVal int, out []int, ok bool) bool {
	inRange := idx >= 0 && idx < len(xs)
	if ok != inRange {
		return false
	}
	if len(out) != len(xs) {
		return false
	}
	for i := 1; i < len(out); i++ {
		if out[i-1] > out[i] {
			return false
		}
	}
	return true
}

// PushAndDelete pushes xs, calls Delete(idx), and returns (deletedVal, ok, remainingCount).
func PushAndDelete(xs []int, idx int) (int, bool, int) {
	h := heap.NewHeap[int]()
	for i := 0; i < len(xs); i++ {
		h.Push(xs[i])
	}
	v, ok := h.Delete(idx)
	return v, ok, h.Len()
}

// SpecPushAndDelete checks Delete bounds reporting and resulting heap length.
//
// go2lean:spec PushAndDelete
func SpecPushAndDelete(xs []int, idx int, _ int, ok bool, rem int) bool {
	inRange := idx >= 0 && idx < len(xs)
	if ok != inRange {
		return false
	}
	if inRange {
		return rem == len(xs)-1
	}
	return rem == len(xs)
}
