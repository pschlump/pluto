/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package stats_int connects exact-rank integer selection to stats.Quantiles.
package stats_int

import "github.com/pschlump/pluto/stats"

// ExactQuantileCheck routes a clamped exact Type-7 rank through selection and
// checks that it returns one result. Value equality is checked by the Go/Dafny
// differential route because go2lean treats float comparisons as havoc.
func ExactQuantileCheck(xs []int, k int) bool {
	if len(xs) == 0 {
		return true
	}
	if k < 0 {
		k = 0
	}
	if k >= len(xs) {
		k = len(xs) - 1
	}
	values := make([]float64, len(xs))
	for i, value := range xs {
		values[i] = float64(value)
	}
	scale := len(xs) - 1
	if scale == 0 {
		scale = 1
	}
	got, err := stats.Quantiles(values, scale, k)
	return err == nil && len(got) == 1
}

// SpecExactQuantileCheck states successful exact-rank selection.
//
// go2lean:spec ExactQuantileCheck
func SpecExactQuantileCheck(_ []int, _ int, ok bool) bool {
	return ok
}
