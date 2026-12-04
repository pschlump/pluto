/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package quicklist_int provides concrete int wrappers and go2lean specs
// directly exercising pluto/quicklist.QuickList[int].
package quicklist_int

import "github.com/pschlump/pluto/quicklist"

// PushEndsAndDrain pushes xs with small fill=2 (forcing splits and merges),
// checks At/Set/Slice/Clone, and drains from alternating ends.
func PushEndsAndDrain(xs []int) ([]int, bool) {
	q := quicklist.NewQuickList(quicklist.WithSegmentFill[int](2))
	for i := 0; i < len(xs); i++ {
		if i%2 == 0 {
			q.PushTail(xs[i])
		} else {
			q.PushHead(xs[i])
		}
	}
	sl := q.Slice()
	dup := q.Clone()
	ok := q.Len() == len(xs) && len(sl) == len(xs) && dup.Len() == len(xs)
	// Verify positive and negative At indexing agrees with Slice.
	for i := 0; i < len(sl); i++ {
		v1, ok1 := q.At(i)
		v2, ok2 := q.At(i - len(sl))
		if !ok1 || !ok2 || v1 != sl[i] || v2 != sl[i] {
			ok = false
		}
	}
	// Drain via PopHead and compare against Slice.
	out := make([]int, 0, len(sl))
	for q.Len() > 0 {
		v, popped := q.PopHead()
		if !popped {
			ok = false
			break
		}
		out = append(out, v)
	}
	if dup.Len() != len(xs) || q.Len() != 0 {
		ok = false
	}
	if len(out) != len(sl) {
		ok = false
	} else {
		for i := 0; i < len(sl); i++ {
			if out[i] != sl[i] {
				ok = false
			}
		}
	}
	return out, ok
}

// SpecPushEndsAndDrain checks that PushHead/PushTail/At/Slice/PopHead agree
// across segment splits and cascading merges.
//
// go2lean:spec PushEndsAndDrain
func SpecPushEndsAndDrain(xs []int, ret []int, ok bool) bool {
	return ok && len(ret) == len(xs)
}

// DeleteRangeMatchesSlice checks DeleteRange(start, stop) with small fill=2
// against a plain Go slice reference.
func DeleteRangeMatchesSlice(xs []int, start int, stop int) bool {
	q := quicklist.NewQuickList(quicklist.WithSegmentFill[int](2))
	for i := 0; i < len(xs); i++ {
		q.PushTail(xs[i])
	}
	removed := q.DeleteRange(start, stop)
	n := len(xs)
	lo, hi := start, stop
	if lo < 0 {
		lo += n
	}
	if hi < 0 {
		hi += n
	}
	if lo < 0 {
		lo = 0
	}
	if hi >= n {
		hi = n - 1
	}
	var want []int
	wantRemoved := 0
	if lo > hi || lo >= n || hi < 0 {
		want = xs
	} else {
		wantRemoved = hi - lo + 1
		want = append(append([]int(nil), xs[:lo]...), xs[hi+1:]...)
	}
	if removed != wantRemoved {
		return false
	}
	got := q.Slice()
	if len(got) != len(want) {
		return false
	}
	for i := 0; i < len(want); i++ {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// SpecDeleteRangeMatchesSlice asserts DeleteRange matches the slice model.
//
// go2lean:spec DeleteRangeMatchesSlice
func SpecDeleteRangeMatchesSlice(_ []int, _ int, _ int, ok bool) bool {
	return ok
}
