/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package evicting_queue_int provides concrete int wrappers and go2lean specs
// directly exercising pluto/evicting_queue.Queue[int].
package evicting_queue_int

import "github.com/pschlump/pluto/evicting_queue"

// PushThenDrain pushes xs into a ring of capacity cap (clamped to [0, 8]),
// checks Slice()/Clone()/RemainingCapacity(), and drains via Pop().
func PushThenDrain(cap int, xs []int) ([]int, bool) {
	if cap < 0 {
		cap = 0
	}
	if cap > 8 {
		cap = 8
	}
	q := evicting_queue.NewQueue[int](cap)
	for i := 0; i < len(xs); i++ {
		q.Push(xs[i])
	}
	sl := q.Slice()
	dup := q.Clone()
	ok := q.Capacity() == cap && q.RemainingCapacity() == cap-q.Len() && dup.Len() == q.Len()
	out := make([]int, 0, q.Len())
	for !q.IsEmpty() {
		hd, ok1 := q.Peek()
		v, ok2 := q.Pop()
		if !ok1 || !ok2 || hd != v {
			ok = false
			break
		}
		out = append(out, v)
	}
	if len(sl) != len(out) {
		ok = false
	} else {
		for i := 0; i < len(sl); i++ {
			if sl[i] != out[i] {
				ok = false
			}
		}
	}
	if _, popped := q.Pop(); popped {
		ok = false
	}
	return out, ok
}

// SpecPushThenDrainSuffix checks that an evicting queue of capacity cap retains
// exactly the newest min(len(xs), cap) elements in FIFO order.
//
// go2lean:spec PushThenDrain
func SpecPushThenDrainSuffix(cap int, xs []int, ret []int, ok bool) bool {
	if cap < 0 {
		cap = 0
	}
	if cap > 8 {
		cap = 8
	}
	if !ok {
		return false
	}
	wantLen := len(xs)
	if wantLen > cap {
		wantLen = cap
	}
	if len(ret) != wantLen {
		return false
	}
	start := len(xs) - wantLen
	for i := 0; i < wantLen; i++ {
		if ret[i] != xs[start+i] {
			return false
		}
	}
	return true
}

// PushAllMatchesStepByStep checks that PushAll (both fast and incremental paths)
// produces the exact same logical contents as calling Push element-by-element.
func PushAllMatchesStepByStep(cap int, initVals []int, batch []int) bool {
	if cap < 0 {
		cap = 0
	}
	if cap > 6 {
		cap = 6
	}
	q1 := evicting_queue.NewQueue[int](cap)
	q2 := evicting_queue.NewQueue[int](cap)
	for i := 0; i < len(initVals); i++ {
		q1.Push(initVals[i])
		q2.Push(initVals[i])
	}
	q1.PushAll(batch)
	for i := 0; i < len(batch); i++ {
		q2.Push(batch[i])
	}
	s1 := q1.Slice()
	s2 := q2.Slice()
	if len(s1) != len(s2) {
		return false
	}
	for i := 0; i < len(s1); i++ {
		if s1[i] != s2[i] {
			return false
		}
	}
	return true
}

// SpecPushAllMatchesStepByStep asserts fast-path and step-by-step PushAll agree.
//
// go2lean:spec PushAllMatchesStepByStep
func SpecPushAllMatchesStepByStep(_ int, _ []int, _ []int, ok bool) bool {
	return ok
}
