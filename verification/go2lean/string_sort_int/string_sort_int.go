/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package string_sort_int provides go2lean wrappers and postcondition specs
// directly calling pluto/string_sort (LSDSort, MSDSort, Quick3String).
package string_sort_int

import "github.com/pschlump/pluto/string_sort"

// SortAllThreeAgree sorts copies of xs with MSDSort and Quick3String and
// checks that both produce identical byte-wise sorted output preserving length.
func SortAllThreeAgree(xs []string) bool {
	a := make([]string, len(xs))
	b := make([]string, len(xs))
	copy(a, xs)
	copy(b, xs)
	string_sort.MSDSort(a)
	string_sort.Quick3String(b)
	if len(a) != len(xs) || len(b) != len(xs) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
		if i > 0 && a[i-1] > a[i] {
			return false
		}
	}
	return true
}

// SpecSortAllThreeAgree asserts MSDSort and Quick3String agree and sort xs.
//
// go2lean:spec SortAllThreeAgree
func SpecSortAllThreeAgree(_ []string, ok bool) bool {
	return ok
}

// LSDFixedWidth builds 2-byte keys from ints and verifies LSDSort(a, 2)
// produces byte-wise sorted output matching MSDSort.
func LSDFixedWidth(xs []int) bool {
	a := make([]string, len(xs))
	b := make([]string, len(xs))
	for i := 0; i < len(xs); i++ {
		v := xs[i]
		s := string([]byte{byte(v >> 8), byte(v)})
		a[i] = s
		b[i] = s
	}
	string_sort.LSDSort(a, 2)
	string_sort.MSDSort(b)
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
		if i > 0 && a[i-1] > a[i] {
			return false
		}
	}
	return true
}

// SpecLSDFixedWidth asserts LSDSort agrees with MSDSort on fixed-width keys.
//
// go2lean:spec LSDFixedWidth
func SpecLSDFixedWidth(_ []int, ok bool) bool {
	return ok
}
