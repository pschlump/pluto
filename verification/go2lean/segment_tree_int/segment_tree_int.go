/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package segment_tree_int provides concrete int wrappers and go2lean specs
// directly calling pluto/segment_tree.SegmentTree[int] (the sum monoid).
// The specs re-derive every answer as a plain sum over the data.
package segment_tree_int

import "github.com/pschlump/pluto/segment_tree"

// sumOf adds data[from..to], both inclusive, with data[at] replaced by v
// when replaced; ends outside the slice are brought to it.
func sumOf(data []int, from, to, at, v int, replaced bool) int {
	if from < 0 {
		from = 0
	}
	if to >= len(data) {
		to = len(data) - 1
	}
	sum := 0
	for i := from; i <= to; i++ {
		x := data[i]
		if replaced && i == at {
			x = v
		}
		sum += x
	}
	return sum
}

// ValueIsElement: a tree built from data reads data[i] back, and reports
// nothing out of range.
func ValueIsElement(data []int, i int) (val int, ok bool) {
	if len(data) == 0 {
		return 0, false
	}
	val, ok = segment_tree.NewSegmentTree[int](data).Value(i)
	return
}

// SpecValueIsElement.
//
// go2lean:spec ValueIsElement
func SpecValueIsElement(data []int, i int, val int, ok bool) bool {
	return ok == (0 <= i && i < len(data)) && (ok == false || val == data[i])
}

// QueryIsSum: Query(lo, hi) is the sum of data[lo..hi], both inclusive,
// when both ends are in range and in order.
func QueryIsSum(data []int, lo, hi int) (val int, ok bool) {
	if len(data) == 0 {
		return 0, false
	}
	val, ok = segment_tree.NewSegmentTree[int](data).Query(lo, hi)
	return
}

// SpecQueryIsSum.
//
// go2lean:spec QueryIsSum
func SpecQueryIsSum(data []int, lo, hi int, val int, ok bool) bool {
	inRange := 0 <= lo && lo <= hi && hi < len(data)
	return ok == inRange && (ok == false || val == sumOf(data, lo, hi, 0, 0, false))
}

// UpdateThenQuery: after Update(i, v) is accepted, Value(i) is v and a
// query over a range holding i sums with v in place of data[i].
func UpdateThenQuery(data []int, i, v, lo, hi int) (accepted bool, val int, ok bool, query int, queryOK bool) {
	if len(data) == 0 {
		return false, 0, false, 0, false
	}
	st := segment_tree.NewSegmentTree[int](data)
	accepted = st.Update(i, v)
	val, ok = st.Value(i)
	query, queryOK = st.Query(lo, hi)
	return
}

// SpecUpdateThenQuery.
//
// go2lean:spec UpdateThenQuery
func SpecUpdateThenQuery(data []int, i, v, lo, hi int, accepted bool, val int, ok bool, query int, queryOK bool) bool {
	inRange := 0 <= i && i < len(data)
	queryInRange := 0 <= lo && lo <= hi && hi < len(data)
	if accepted != inRange || ok != inRange || queryOK != queryInRange {
		return false
	}
	if accepted && val != v {
		return false
	}
	if queryOK == false {
		return query == 0
	}
	if accepted && lo <= i && i <= hi {
		return query == sumOf(data, lo, hi, i, v, true)
	}
	return query == sumOf(data, lo, hi, 0, 0, false)
}

// LenEmpty: a tree's length is its data's; only the empty data build is
// refused, and the wrapper then reports nothing.
func LenEmpty(data []int) (n int, empty bool) {
	if len(data) == 0 {
		return 0, true
	}
	st := segment_tree.NewSegmentTree[int](data)
	return st.Len(), st.IsEmpty()
}

// SpecLenEmpty.
//
// go2lean:spec LenEmpty
func SpecLenEmpty(data []int, n int, empty bool) bool {
	return n == len(data) && empty == (len(data) == 0)
}
