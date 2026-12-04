/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package stack_int provides concrete int wrappers and go2lean specs
// directly exercising pluto/stack.Stack[int].
package stack_int

import "github.com/pschlump/pluto/stack"

// PushAllAndPopAll pushes every element of xs onto a zero-value Stack[int],
// checks Slice() top-down order and Clone() independence, then pops all
// elements and returns the popped order.
func PushAllAndPopAll(xs []int) ([]int, bool) {
	var st stack.Stack[int]
	for i := 0; i < len(xs); i++ {
		st.Push(xs[i])
	}
	sl := st.Slice()
	dup := st.Clone()
	sliceOK := len(sl) == len(xs) && dup.Len() == len(xs)
	for i := 0; i < len(sl); i++ {
		if sl[i] != xs[len(xs)-1-i] {
			sliceOK = false
		}
	}
	out := make([]int, 0, len(xs))
	for !st.IsEmpty() {
		top, err1 := st.Peek()
		v, err2 := st.Pop()
		if err1 != nil || err2 != nil || top != v {
			sliceOK = false
			break
		}
		out = append(out, v)
	}
	// Draining st must not mutate its Clone, and empty Pop must report error.
	if dup.Len() != len(xs) || st.Len() != 0 {
		sliceOK = false
	}
	if _, err := st.Pop(); err == nil {
		sliceOK = false
	}
	return out, sliceOK
}

// SpecPushAllAndPopAllLIFO checks that Push + Pop returns xs in exact reverse
// (LIFO) order and every Slice/Peek/Clone invariant held.
//
// go2lean:spec PushAllAndPopAll
func SpecPushAllAndPopAllLIFO(xs []int, ret []int, ok bool) bool {
	if !ok || len(ret) != len(xs) {
		return false
	}
	for i := 0; i < len(xs); i++ {
		if ret[i] != xs[len(xs)-1-i] {
			return false
		}
	}
	return true
}
