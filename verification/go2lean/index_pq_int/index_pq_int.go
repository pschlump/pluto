/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package index_pq_int provides concrete int wrappers and go2lean specs
// directly calling pluto/index_pq.IndexPQ[int].
package index_pq_int

import "github.com/pschlump/pluto/index_pq"

// InsertChangeDrain inserts keys 0..m-1 with values xs, bumps index 0 by -100
// via Change if non-empty, and drains via Pop checking non-decreasing values
// and exact count.
func InsertChangeDrain(xs []int) bool {
	if len(xs) == 0 {
		q := index_pq.NewIndexPQ[int](1)
		_, _, ok := q.Pop()
		return !ok && q.IsEmpty()
	}
	q := index_pq.NewIndexPQ[int](len(xs))
	for i := 0; i < len(xs); i++ {
		if !q.Insert(i, xs[i]) {
			return false
		}
	}
	if q.Len() != len(xs) {
		return false
	}
	// Replace index 0 with a smaller value via Change.
	minVal := xs[0]
	for i := 1; i < len(xs); i++ {
		if xs[i] < minVal {
			minVal = xs[i]
		}
	}
	if !q.Change(0, minVal) {
		return false
	}
	prev := 0
	count := 0
	for !q.IsEmpty() {
		k, v, ok := q.Pop()
		if !ok || k < 0 || k >= len(xs) || q.Contains(k) {
			return false
		}
		if count > 0 && v < prev {
			return false
		}
		prev = v
		count++
	}
	return count == len(xs)
}

// SpecInsertChangeDrain asserts Insert/Change/Pop ordering and membership.
//
// go2lean:spec InsertChangeDrain
func SpecInsertChangeDrain(_ []int, ok bool) bool {
	return ok
}

// DeleteAndReplace checks that Delete removes an index and Insert replaces an
// already-present index without growing Len.
func DeleteAndReplace(a, b, c int) bool {
	q := index_pq.NewIndexPQ[int](3)
	q.Insert(0, a)
	q.Insert(1, b)
	q.Insert(0, c) // replace index 0
	if q.Len() != 2 {
		return false
	}
	v0, ok := q.Value(0)
	if !ok || v0 != c {
		return false
	}
	if !q.Delete(1) || q.Contains(1) || q.Len() != 1 {
		return false
	}
	k, v, ok := q.Pop()
	return ok && k == 0 && v == c && q.IsEmpty()
}

// SpecDeleteAndReplace asserts duplicate-replace and Delete semantics.
//
// go2lean:spec DeleteAndReplace
func SpecDeleteAndReplace(_, _, _ int, ok bool) bool {
	return ok
}
