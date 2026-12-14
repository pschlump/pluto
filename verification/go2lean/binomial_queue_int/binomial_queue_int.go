/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package binomial_queue_int provides concrete int wrappers and go2lean specs
// directly calling pluto/binomial_queue.BinomialQueue[int].
package binomial_queue_int

import "github.com/pschlump/pluto/binomial_queue"

// DrainSorted inserts xs into a fresh queue and drains via DeleteMin.
func DrainSorted(xs []int) []int {
	q := binomial_queue.NewBinomialQueue[int]()
	for i := 0; i < len(xs); i++ {
		q.Insert(xs[i])
	}
	out := make([]int, 0, len(xs))
	for {
		v, ok := q.DeleteMin()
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

// MergeDrain builds one queue per input slice, merges the second into the
// first (binary addition with tree linking as the carry), and drains.
func MergeDrain(a []int, b []int) []int {
	q := binomial_queue.NewBinomialQueue[int]()
	w := binomial_queue.NewBinomialQueue[int]()
	for i := 0; i < len(a); i++ {
		q.Insert(a[i])
	}
	for i := 0; i < len(b); i++ {
		w.Insert(b[i])
	}
	q.Merge(w)
	out := make([]int, 0, len(a)+len(b))
	for {
		v, ok := q.DeleteMin()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// SpecMergeDrain checks that the merged queue drains sorted with exactly the
// elements of both inputs.
//
// go2lean:spec MergeDrain
func SpecMergeDrain(a []int, b []int, ret []int) bool {
	if len(ret) != len(a)+len(b) {
		return false
	}
	for i := 1; i < len(ret); i++ {
		if ret[i-1] > ret[i] {
			return false
		}
	}
	for i := 0; i < len(a); i++ {
		v := a[i]
		cIn, cOut := 0, 0
		for j := 0; j < len(a); j++ {
			if a[j] == v {
				cIn++
			}
		}
		for j := 0; j < len(b); j++ {
			if b[j] == v {
				cIn++
			}
		}
		for j := 0; j < len(ret); j++ {
			if ret[j] == v {
				cOut++
			}
		}
		if cIn != cOut {
			return false
		}
	}
	for i := 0; i < len(b); i++ {
		found := false
		for j := 0; j < len(ret); j++ {
			if ret[j] == b[i] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// MergeEmptiesOther checks the documented Merge contract: the absorbed queue
// is left empty but still usable, and the receiver grew by the other's length.
func MergeEmptiesOther(a []int, b []int) bool {
	q := binomial_queue.NewBinomialQueue[int]()
	w := binomial_queue.NewBinomialQueue[int]()
	for i := 0; i < len(a); i++ {
		q.Insert(a[i])
	}
	for i := 0; i < len(b); i++ {
		w.Insert(b[i])
	}
	q.Merge(w)
	if w.Len() != 0 || q.Len() != len(a)+len(b) {
		return false
	}
	w.Insert(1) // still usable after being absorbed
	return w.Len() == 1 && q.Length() == len(a)+len(b)
}

// SpecMergeEmptiesOther asserts the post-Merge state of both queues.
//
// go2lean:spec MergeEmptiesOther
func SpecMergeEmptiesOther(_ []int, _ []int, ok bool) bool {
	return ok
}
