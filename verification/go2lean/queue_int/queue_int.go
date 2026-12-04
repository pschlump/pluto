/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package queue_int provides concrete int wrappers and go2lean specs
// directly exercising pluto/queue.Queue[int].
package queue_int

import "github.com/pschlump/pluto/queue"

// EnqueueAllAndDequeueAll enqueues every element of xs into a zero-value
// Queue[int], verifies Slice()/Clone(), then dequeues all elements.
func EnqueueAllAndDequeueAll(xs []int) ([]int, bool) {
	var q queue.Queue[int]
	for i := 0; i < len(xs); i++ {
		if i%2 == 0 {
			q.Push(xs[i])
		} else {
			q.Enqueue(xs[i])
		}
	}
	sl := q.Slice()
	dup := q.Clone()
	ok := len(sl) == len(xs) && dup.Len() == len(xs)
	for i := 0; i < len(sl); i++ {
		if sl[i] != xs[i] {
			ok = false
		}
	}
	out := make([]int, 0, len(xs))
	for !q.IsEmpty() {
		head, err1 := q.Peek()
		v, err2 := q.Dequeue()
		if err1 != nil || err2 != nil || head != v {
			ok = false
			break
		}
		out = append(out, v)
	}
	if dup.Len() != len(xs) || q.Len() != 0 {
		ok = false
	}
	if _, err := q.Dequeue(); err == nil {
		ok = false
	}
	return out, ok
}

// SpecEnqueueAllAndDequeueAllFIFO checks exact FIFO sequence preservation.
//
// go2lean:spec EnqueueAllAndDequeueAll
func SpecEnqueueAllAndDequeueAllFIFO(xs []int, ret []int, ok bool) bool {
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
