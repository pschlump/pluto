/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package priority_queue_int provides concrete int wrappers and go2lean specs
// directly calling pluto/priority_queue.PriorityQueue[int].
package priority_queue_int

import "github.com/pschlump/pluto/priority_queue"

// DrainSorted inserts xs into a fresh PriorityQueue[int] and drains via Pop.
func DrainSorted(xs []int) []int {
	q := priority_queue.NewPriorityQueue[int]()
	for i := 0; i < len(xs); i++ {
		q.Insert(xs[i])
	}
	out := make([]int, 0, len(xs))
	for !q.IsEmpty() {
		v, ok := q.Pop()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// SpecDrainSorted checks ascending order and multiset preservation.
//
// go2lean:spec DrainSorted
func SpecDrainSorted(xs []int, ret []int) bool {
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

// PeekMatchesFirstPop checks that Peek returns the same minimum element that
// Pop removes and leaves Len unchanged until Pop runs.
func PeekMatchesFirstPop(xs []int) bool {
	q := priority_queue.NewPriorityQueue[int]()
	for i := 0; i < len(xs); i++ {
		q.Insert(xs[i])
	}
	if len(xs) == 0 {
		_, ok := q.Peek()
		return !ok
	}
	pv, pok := q.Peek()
	if !pok || q.Len() != len(xs) {
		return false
	}
	v, ok := q.Pop()
	return ok && v == pv && q.Len() == len(xs)-1
}

// SpecPeekMatchesFirstPop asserts Peek/Pop agreement.
//
// go2lean:spec PeekMatchesFirstPop
func SpecPeekMatchesFirstPop(_ []int, ok bool) bool {
	return ok
}
