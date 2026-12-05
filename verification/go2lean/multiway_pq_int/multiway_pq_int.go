/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package multiway_pq_int provides concrete int wrappers and go2lean specs
// directly calling pluto/multiway_pq.DHeap[int].
package multiway_pq_int

import "github.com/pschlump/pluto/multiway_pq"

// DrainD4 inserts xs into a 4-ary DHeap[int] and drains via Pop.
func DrainD4(xs []int) []int {
	h := multiway_pq.NewDHeap[int](4)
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

// SpecDrainD4 checks ascending order and multiset preservation for d=4.
//
// go2lean:spec DrainD4
func SpecDrainD4(xs []int, ret []int) bool {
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

// HeapifyD3 builds a 3-ary heap with AppendHeap + bottom-up Heapify and drains.
func HeapifyD3(xs []int) []int {
	h := multiway_pq.NewDHeap[int](3)
	h.AppendHeap(xs)
	for i := (h.Len() - 2) / h.D(); i >= 0; i-- {
		h.Heapify(h.Len(), i)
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

// SpecHeapifyD3 checks ascending order and exact length after AppendHeap+Heapify.
//
// go2lean:spec HeapifyD3
func SpecHeapifyD3(xs []int, ret []int) bool {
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
