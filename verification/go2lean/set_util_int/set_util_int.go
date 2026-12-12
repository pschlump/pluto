/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package set_util_int provides concrete int wrappers and go2lean specs
// directly calling pluto/set_util.Cartesian and set_util.PowerSet on small
// bounded inputs.
package set_util_int

import "github.com/pschlump/pluto/set_util"

func capSlice4(xs []int) []int {
	if len(xs) > 4 {
		return xs[:4]
	}
	return xs
}

// --- Spec-only pure helpers ---

func specCapLen4(xs []int) int {
	if len(xs) > 4 {
		return 4
	}
	return len(xs)
}

func specPow2(n int) int {
	if n <= 0 {
		return 1
	}
	if n > 6 {
		n = 6
	}
	p := 1
	for i := 0; i < n; i++ {
		p *= 2
	}
	return p
}

// --- Targets and specs ---

// CartesianPairCountAndOrder checks exact cardinality len(a)*len(b) and exact
// odometer order for two bounded slices.
func CartesianPairCountAndOrder(a, b []int) (count int, ordered bool) {
	aa := capSlice4(a)
	bb := capSlice4(b)
	ordered = true
	for tup := range set_util.Cartesian(aa, bb) {
		if len(tup) != 2 {
			ordered = false
		} else {
			ai := count / len(bb)
			bi := count % len(bb)
			if ai >= len(aa) || tup[0] != aa[ai] || tup[1] != bb[bi] {
				ordered = false
			}
		}
		count++
	}
	return
}

// go2lean:spec CartesianPairCountAndOrder
func SpecCartesianPairCountAndOrder(a, b []int, count int, ordered bool) bool {
	return count == specCapLen4(a)*specCapLen4(b) && ordered
}

// CartesianEmptyArgs yields exactly 1 empty tuple.
func CartesianEmptyArgs() (count int, firstEmpty bool) {
	for tup := range set_util.Cartesian[int]() {
		if count == 0 {
			firstEmpty = len(tup) == 0
		}
		count++
	}
	return
}

// go2lean:spec CartesianEmptyArgs
func SpecCartesianEmptyArgs(count int, firstEmpty bool) bool {
	return count == 1 && firstEmpty
}

// PowerSetCountAndBinaryOrder checks exact 2^n subsets and LSB-first binary
// inclusion order for a bounded slice of length <= 4.
func PowerSetCountAndBinaryOrder(xs []int) (count int, matches bool) {
	vs := capSlice4(xs)
	matches = true
	for sub := range set_util.PowerSet(vs) {
		pos := 0
		for i := 0; i < len(vs); i++ {
			if (count>>uint(i))&1 == 1 {
				if pos >= len(sub) || sub[pos] != vs[i] {
					matches = false
				}
				pos++
			}
		}
		if pos != len(sub) {
			matches = false
		}
		count++
	}
	return
}

// go2lean:spec PowerSetCountAndBinaryOrder
func SpecPowerSetCountAndBinaryOrder(xs []int, count int, matches bool) bool {
	return count == specPow2(specCapLen4(xs)) && matches
}

// PowerSetEarlyStop yields at most limit subsets when the caller stops early.
func PowerSetEarlyStop(xs []int, limit int) int {
	vs := capSlice4(xs)
	if limit <= 0 {
		return 0
	}
	n := 0
	for range set_util.PowerSet(vs) {
		n++
		if n == limit {
			break
		}
	}
	return n
}

// go2lean:spec PowerSetEarlyStop
func SpecPowerSetEarlyStop(xs []int, limit int, got int) bool {
	if limit <= 0 {
		return got == 0
	}
	total := specPow2(specCapLen4(xs))
	if limit < total {
		return got == limit
	}
	return got == total
}
