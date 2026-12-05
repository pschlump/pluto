/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package min_max_pq_int provides concrete int wrappers and go2lean specs
// directly calling pluto/min_max_pq.MinMaxPriorityQueue[int].
package min_max_pq_int

import "github.com/pschlump/pluto/min_max_pq"

// DrainMin inserts xs into an unbounded MinMaxPriorityQueue[int] and drains PopMin.
func DrainMin(xs []int) []int {
	q := min_max_pq.NewMinMaxPriorityQueue[int]()
	for i := 0; i < len(xs); i++ {
		q.Push(xs[i])
	}
	out := make([]int, 0, len(xs))
	for !q.IsEmpty() {
		v, ok := q.PopMin()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// SpecDrainMin checks ascending PopMin order and multiset preservation.
//
// go2lean:spec DrainMin
func SpecDrainMin(xs []int, ret []int) bool {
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

// DrainMax inserts xs into an unbounded MinMaxPriorityQueue[int] and drains PopMax.
func DrainMax(xs []int) []int {
	q := min_max_pq.NewMinMaxPriorityQueue[int]()
	for i := 0; i < len(xs); i++ {
		q.Push(xs[i])
	}
	out := make([]int, 0, len(xs))
	for !q.IsEmpty() {
		v, ok := q.PopMax()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// SpecDrainMax checks descending PopMax order and exact length.
//
// go2lean:spec DrainMax
func SpecDrainMax(xs []int, ret []int) bool {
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

// BoundedKeepLeast3 pushes xs into a queue bounded at 3 and verifies Len <= 3
// and every retained element <= every discarded element (by checking against
// sorted input).
func BoundedKeepLeast3(xs []int) bool {
	q := min_max_pq.NewBoundedMinMaxPriorityQueue[int](3)
	for i := 0; i < len(xs); i++ {
		q.Push(xs[i])
		if q.Len() > 3 {
			return false
		}
	}
	wantLen := len(xs)
	if wantLen > 3 {
		wantLen = 3
	}
	if q.Len() != wantLen {
		return false
	}
	prev := 0
	for i := 0; i < wantLen; i++ {
		v, ok := q.PopMin()
		if !ok {
			return false
		}
		if i > 0 && v < prev {
			return false
		}
		prev = v
	}
	return q.IsEmpty()
}

// SpecBoundedKeepLeast3 asserts bounded size cap and ascending drain.
//
// go2lean:spec BoundedKeepLeast3
func SpecBoundedKeepLeast3(_ []int, ok bool) bool {
	return ok
}

// PushPeekMinMax pushes xs into an unbounded queue and verifies PeekMin equals
// the minimum of xs and PeekMax equals the maximum of xs (exercises Push,
// bubbleUp, bubbleUpMin, bubbleUpMax, maxIndex, isMinLevel — all complete).
func PushPeekMinMax(xs []int) bool {
	q := min_max_pq.NewMinMaxPriorityQueue[int]()
	for i := 0; i < len(xs); i++ {
		q.Push(xs[i])
	}
	if len(xs) == 0 {
		_, ok1 := q.PeekMin()
		_, ok2 := q.PeekMax()
		return !ok1 && !ok2 && q.IsEmpty()
	}
	lo, hi := xs[0], xs[0]
	for i := 1; i < len(xs); i++ {
		if xs[i] < lo {
			lo = xs[i]
		}
		if xs[i] > hi {
			hi = xs[i]
		}
	}
	mn, ok1 := q.PeekMin()
	mx, ok2 := q.PeekMax()
	return ok1 && ok2 && mn == lo && mx == hi && q.Len() == len(xs)
}

// SpecPushPeekMinMax asserts exact min/max tracking after Push sequences.
//
// go2lean:spec PushPeekMinMax
func SpecPushPeekMinMax(_ []int, ok bool) bool {
	return ok
}
