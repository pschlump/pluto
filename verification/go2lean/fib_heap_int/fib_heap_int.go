/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package fib_heap_int provides concrete int wrappers and go2lean specs
// directly calling pluto/fib_heap.IndexFibonacciPQ[int].
package fib_heap_int

import "github.com/pschlump/pluto/fib_heap"

// DrainSorted inserts index i with value xs[i] and drains via Pop; it
// returns the popped values in pop order.
func DrainSorted(xs []int) []int {
	q := fib_heap.NewIndexFibonacciPQ[int](len(xs) + 1)
	for i := 0; i < len(xs); i++ {
		q.Insert(i, xs[i])
	}
	out := make([]int, 0, len(xs))
	for {
		_, v, ok := q.Pop()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// SpecDrainSorted checks ascending pop order and multiset preservation.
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

// DecreaseDrain inserts every index, then exercises DecreaseKey (a strict
// decrease and a refused non-decrease) and Change in both directions before
// draining.  Every index must pop exactly once, never twice.
func DecreaseDrain(xs []int) bool {
	n := len(xs)
	if n == 0 {
		q := fib_heap.NewIndexFibonacciPQ[int](1)
		if ok := q.DecreaseKey(0, -1); ok {
			return false
		}
		_, _, ok := q.Pop()
		return !ok
	}
	q := fib_heap.NewIndexFibonacciPQ[int](n)
	for i := 0; i < n; i++ {
		if !q.Insert(i, xs[i]) {
			return false
		}
	}
	// A non-decrease is refused and changes nothing.
	if q.DecreaseKey(0, xs[0]) {
		return false
	}
	if v, ok := q.Value(0); !ok || v != xs[0] {
		return false
	}
	// Decrease the last index strictly below every value in the queue, then
	// raise it back with Change (the increase direction of changeNode).
	lowest := xs[0]
	for i := 1; i < n; i++ {
		if xs[i] < lowest {
			lowest = xs[i]
		}
	}
	if lowest == -9223372036854775808 {
		return true // no value orders strictly below it; nothing to test here
	}
	if !q.DecreaseKey(n-1, lowest-1) {
		return false
	}
	if k, _, ok := q.Peek(); !ok || k != n-1 {
		return false
	}
	if !q.Change(n-1, xs[n-1]) {
		return false
	}
	if v, ok := q.Value(n - 1); !ok || v != xs[n-1] {
		return false
	}
	seen := make([]bool, n)
	count := 0
	prev := 0
	for {
		k, v, ok := q.Pop()
		if !ok {
			break
		}
		if k < 0 || k >= n || seen[k] || v != xs[k] {
			return false
		}
		if count > 0 && v < prev {
			return false
		}
		seen[k] = true
		prev = v
		count++
	}
	return count == n
}

// SpecDecreaseDrain asserts decrease-key / change correctness on a full drain.
//
// go2lean:spec DecreaseDrain
func SpecDecreaseDrain(_ []int, ok bool) bool {
	return ok
}

// DeleteDrain inserts every index, deletes the even ones, and drains: only
// odd indices remain, each exactly once, in non-decreasing value order.
func DeleteDrain(xs []int) bool {
	n := len(xs)
	q := fib_heap.NewIndexFibonacciPQ[int](n + 1)
	for i := 0; i < n; i++ {
		if !q.Insert(i, xs[i]) {
			return false
		}
	}
	for i := 0; i < n; i += 2 {
		if !q.Delete(i) || q.Contains(i) {
			return false
		}
	}
	remaining := n / 2
	if q.Len() != remaining {
		return false
	}
	prev := 0
	count := 0
	for {
		k, v, ok := q.Pop()
		if !ok {
			break
		}
		if k < 0 || k >= n || k%2 == 0 || v != xs[k] {
			return false
		}
		if count > 0 && v < prev {
			return false
		}
		prev = v
		count++
	}
	return count == remaining
}

// SpecDeleteDrain asserts Delete removes exactly the deleted indices.
//
// go2lean:spec DeleteDrain
func SpecDeleteDrain(_ []int, ok bool) bool {
	return ok
}
