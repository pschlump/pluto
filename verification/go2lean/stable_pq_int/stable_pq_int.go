/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package stable_pq_int provides concrete wrappers and go2lean specs
// directly calling pluto/stable_pq.StablePQ.
package stable_pq_int

import "github.com/pschlump/pluto/stable_pq"

type Tagged struct {
	Key int
	Tag int
}

func cmpKey(a, b Tagged) int {
	if a.Key < b.Key {
		return -1
	}
	if a.Key > b.Key {
		return 1
	}
	return 0
}

// DrainStable inserts keys with strictly increasing tags and verifies that Pop
// yields items sorted by Key and, on ties, strictly by ascending Tag (FIFO).
func DrainStable(keys []int) bool {
	q := stable_pq.NewStablePQFunc(cmpKey)
	for i := 0; i < len(keys); i++ {
		q.Insert(Tagged{Key: keys[i], Tag: i + 1})
	}
	prevKey := 0
	prevTag := 0
	count := 0
	for !q.IsEmpty() {
		it, ok := q.Pop()
		if !ok {
			return false
		}
		if count > 0 {
			if it.Key < prevKey {
				return false
			}
			if it.Key == prevKey && it.Tag <= prevTag {
				return false
			}
		}
		prevKey = it.Key
		prevTag = it.Tag
		count++
	}
	return count == len(keys)
}

// SpecDrainStable asserts FIFO tie-breaking stability on equal keys.
//
// go2lean:spec DrainStable
func SpecDrainStable(_ []int, ok bool) bool {
	return ok
}

// TruncatePreservesFIFO checks that FIFO stability continues after Truncate.
func TruncatePreservesFIFO(xs []int) bool {
	q := stable_pq.NewStablePQFunc(cmpKey)
	q.Insert(Tagged{Key: 1, Tag: 1})
	q.Truncate()
	if !q.IsEmpty() {
		return false
	}
	for i := 0; i < len(xs); i++ {
		q.Insert(Tagged{Key: xs[i] % 2, Tag: i + 2})
	}
	prevKey := 0
	prevTag := 0
	count := 0
	for !q.IsEmpty() {
		it, ok := q.Pop()
		if !ok {
			return false
		}
		if count > 0 && (it.Key < prevKey || (it.Key == prevKey && it.Tag <= prevTag)) {
			return false
		}
		prevKey = it.Key
		prevTag = it.Tag
		count++
	}
	return count == len(xs)
}

// SpecTruncatePreservesFIFO asserts post-Truncate FIFO ordering.
//
// go2lean:spec TruncatePreservesFIFO
func SpecTruncatePreservesFIFO(_ []int, ok bool) bool {
	return ok
}
