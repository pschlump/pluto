/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package fenwick_tree_int provides concrete int wrappers and go2lean specs
// directly calling pluto/fenwick_tree.FenwickTree[int].  The specs re-derive
// every answer as a plain sum over the data.
package fenwick_tree_int

import "github.com/pschlump/pluto/fenwick_tree"

// sumOf adds data[from..to], both inclusive; ends outside the slice are
// brought to it.
func sumOf(data []int, from, to int) int {
	if from < 0 {
		from = 0
	}
	if to >= len(data) {
		to = len(data) - 1
	}
	sum := 0
	for i := from; i <= to; i++ {
		sum += data[i]
	}
	return sum
}

// ValueIsElement: a tree built from data reads data[i] back, and reports
// nothing out of range.
func ValueIsElement(data []int, i int) (val int, ok bool) {
	if len(data) == 0 {
		return 0, false
	}
	val, ok = fenwick_tree.NewFenwickTreeFrom[int](data).Value(i)
	return
}

// SpecValueIsElement.
//
// go2lean:spec ValueIsElement
func SpecValueIsElement(data []int, i int, val int, ok bool) bool {
	return ok == (0 <= i && i < len(data)) && (ok == false || val == data[i])
}

// RangeSumIsSum: RangeSum(lo, hi) is the sum of data[lo..hi], both
// inclusive, when both ends are in range and in order.
func RangeSumIsSum(data []int, lo, hi int) (val int, ok bool) {
	if len(data) == 0 {
		return 0, false
	}
	val, ok = fenwick_tree.NewFenwickTreeFrom[int](data).RangeSum(lo, hi)
	return
}

// SpecRangeSumIsSum.
//
// go2lean:spec RangeSumIsSum
func SpecRangeSumIsSum(data []int, lo, hi int, val int, ok bool) bool {
	inRange := 0 <= lo && lo <= hi && hi < len(data)
	return ok == inRange && (ok == false || val == sumOf(data, lo, hi))
}

// AddThenSum: Sum(i) is the prefix sum through i, plus delta when Add(i,
// delta) was accepted.
func AddThenSum(data []int, i, delta int) (accepted bool, val int) {
	if len(data) == 0 {
		return false, 0
	}
	ft := fenwick_tree.NewFenwickTreeFrom[int](data)
	accepted = ft.Add(i, delta)
	val = ft.Sum(i)
	return
}

// SpecAddThenSum: Add is accepted exactly in range; Sum is the prefix sum
// through i (zero when i is past either end).
//
// go2lean:spec AddThenSum
func SpecAddThenSum(data []int, i, delta int, accepted bool, val int) bool {
	want := 0
	for k := 0; k <= i && k < len(data); k++ {
		want += data[k]
	}
	if i < 0 || len(data) <= i {
		want = 0 // Sum is zero past either end
	}
	return accepted == (0 <= i && i < len(data)) && val == want+b2i(accepted)*delta
}

// b2i is 1 for true.
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// SetThenValue: after Set(i, v), slot i reads v and the prefix sum through
// i changed by v - data[i].
func SetThenValue(data []int, i, v int) (accepted bool, val int, ok bool, sum int) {
	if len(data) == 0 {
		return false, 0, false, 0
	}
	ft := fenwick_tree.NewFenwickTreeFrom[int](data)
	accepted = ft.Set(i, v)
	val, ok = ft.Value(i)
	sum = ft.Sum(i)
	return
}

// SpecSetThenValue.
//
// go2lean:spec SetThenValue
func SpecSetThenValue(data []int, i, v int, accepted bool, val int, ok bool, sum int) bool {
	want := 0
	for k := 0; k <= i && k < len(data); k++ {
		want += data[k]
	}
	if i < 0 {
		want = 0
	}
	return accepted == (0 <= i && i < len(data)) && ok == accepted &&
		(accepted == false || (val == v && sum == want+v-data[i]))
}

// ZerosSum: a tree of n zeros (1 <= n <= 64; a bigger one is not built)
// sums to zero; Add is accepted exactly in range and shows in the prefix
// sums from its slot on.
func ZerosSum(n, i, j int) (accepted bool, sum int, length int) {
	if n < 1 || n > 64 {
		return false, 0, 0
	}
	ft := fenwick_tree.NewFenwickTree[int](n)
	accepted = ft.Add(i, 7)
	sum = ft.Sum(j)
	length = ft.Len()
	return
}

// SpecZerosSum: the one Add is visible in the prefix sum of j exactly when
// i is a slot and i <= j.
//
// go2lean:spec ZerosSum
func SpecZerosSum(n, i, j int, accepted bool, sum int, length int) bool {
	if n < 1 || n > 64 {
		return accepted == false && sum == 0 && length == 0
	}
	inRange := 0 <= i && i < n
	visible := accepted && i <= j && j < n
	return accepted == inRange && sum == b2i(visible)*7 && length == n
}
