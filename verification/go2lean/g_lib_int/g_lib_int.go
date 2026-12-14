/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package g_lib_int provides concrete int wrappers and go2lean specs directly
// calling pluto/g_lib's pure slice, search, deduplication, and integer math
// functions.  (Point2D/RectHV float64 + math.FMA planar predicates are proved
// over exact reals in verification/dafny/g_lib.dfy and differentially tested
// in phase10_diff_test.go.)
package g_lib_int

import "github.com/pschlump/pluto/g_lib"

// --- Spec-only pure helpers ---

func specHas(xs []int, k int) bool {
	for i := 0; i < len(xs); i++ {
		if xs[i] == k {
			return true
		}
	}
	return false
}

func specFirstIdx(xs []int, k int) int {
	for i := 0; i < len(xs); i++ {
		if xs[i] == k {
			return i
		}
	}
	return -1
}

// --- Targets and specs ---

func MinMaxPair(a, b int) (mn, mx int) {
	return g_lib.Min(a, b), g_lib.Max(a, b)
}

// go2lean:spec MinMaxPair
func SpecMinMaxPair(a, b, mn, mx int) bool {
	if a <= b {
		return mn == a && mx == b
	}
	return mn == b && mx == a
}

func MinMaxSlice(xs []int) (mn, mx int) {
	return g_lib.MinArray(xs), g_lib.MaxArray(xs)
}

// go2lean:spec MinMaxSlice
func SpecMinMaxSlice(xs []int, mn, mx int) bool {
	if len(xs) == 0 {
		return mn == 0 && mx == 0
	}
	hasMin, hasMax := false, false
	for i := 0; i < len(xs); i++ {
		if xs[i] < mn || xs[i] > mx {
			return false
		}
		if xs[i] == mn {
			hasMin = true
		}
		if xs[i] == mx {
			hasMax = true
		}
	}
	return hasMin && hasMax
}

func SearchOps(xs []int, needle int) (loc int, inA bool, has bool) {
	return g_lib.LocationInArray(xs, needle), g_lib.InArray(xs, needle), g_lib.ArrayHas(xs, needle)
}

// go2lean:spec SearchOps
func SpecSearchOps(xs []int, needle int, loc int, inA bool, has bool) bool {
	wantLoc := specFirstIdx(xs, needle)
	wantIn := wantLoc >= 0
	return loc == wantLoc && inA == wantIn && has == wantIn
}

func EqualSliceCheck(a, b []int) bool {
	return g_lib.EqualSlice(a, b)
}

// go2lean:spec EqualSliceCheck
func SpecEqualSliceCheck(a, b []int, got bool) bool {
	if len(a) != len(b) {
		return !got
	}
	same := true
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			same = false
		}
	}
	return got == same
}

func RemoveAtCheck(xs []int, pos int) []int {
	return g_lib.RemoveAt(xs, pos)
}

// go2lean:spec RemoveAtCheck
func SpecRemoveAtCheck(xs []int, pos int, got []int) bool {
	if pos < 0 || pos >= len(xs) {
		if len(got) != len(xs) {
			return false
		}
		for i := 0; i < len(xs); i++ {
			if got[i] != xs[i] {
				return false
			}
		}
		return true
	}
	if len(got) != len(xs)-1 {
		return false
	}
	for i := 0; i < pos; i++ {
		if got[i] != xs[i] {
			return false
		}
	}
	for i := pos + 1; i < len(xs); i++ {
		if got[i-1] != xs[i] {
			return false
		}
	}
	return true
}

func RemoveComparableCheck(xs []int, elem int) []int {
	return g_lib.RemoveComparable(xs, elem)
}

// go2lean:spec RemoveComparableCheck
func SpecRemoveComparableCheck(xs []int, elem int, got []int) bool {
	pos := 0
	for i := 0; i < len(xs); i++ {
		if xs[i] != elem {
			if pos >= len(got) || got[pos] != xs[i] {
				return false
			}
			pos++
		}
	}
	return pos == len(got)
}

func UniqueCheck(xs []int) []int {
	return g_lib.Unique(xs)
}

// go2lean:spec UniqueCheck
func SpecUniqueCheck(xs, got []int) bool {
	// No duplicates in got, and got preserves exact first-occurrence order.
	for i := 0; i < len(got); i++ {
		for j := i + 1; j < len(got); j++ {
			if got[i] == got[j] {
				return false
			}
		}
		if !specHas(xs, got[i]) {
			return false
		}
	}
	pos := 0
	for i := 0; i < len(xs); i++ {
		if specFirstIdx(xs, xs[i]) == i {
			if pos >= len(got) || got[pos] != xs[i] {
				return false
			}
			pos++
		}
	}
	return pos == len(got)
}

func PowSmall(base int, exp int) int {
	if exp > 6 {
		exp = 6
	}
	return g_lib.Pow(base, exp)
}

// go2lean:spec PowSmall
func SpecPowSmall(base, exp, got int) bool {
	e := exp
	if e > 6 {
		e = 6
	}
	want := 1
	for i := 0; i < e; i++ {
		want *= base
	}
	return got == want
}
