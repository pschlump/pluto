/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package ordering_int provides concrete int wrappers and go2lean specs
// directly calling pluto/ordering (Natural, Reverse, Min, Max, IsOrdered,
// LeastOf, GreatestOf).
package ordering_int

import (
	"slices"

	"github.com/pschlump/pluto/ordering"
)

// LeastOfCheck runs Natural[int]().LeastOf(xs, k) (k clamped to [0, 8]) and
// verifies exact agreement with sorting xs and taking the first min(k, len(xs)).
func LeastOfCheck(xs []int, k int) bool {
	if k < 0 {
		k = 0
	}
	if k > 8 {
		k = 8
	}
	nat := ordering.Natural[int]()
	got := nat.LeastOf(slices.Values(xs), k)
	sorted := nat.SortedCopy(xs)
	wantLen := len(xs)
	if k < wantLen {
		wantLen = k
	}
	if len(got) != wantLen {
		return false
	}
	for i := 0; i < wantLen; i++ {
		if got[i] != sorted[i] {
			return false
		}
	}
	if !nat.IsOrdered(slices.Values(got)) {
		return false
	}
	// Also verify GreatestOf matches the reversed tail of sorted.
	great := nat.GreatestOf(slices.Values(xs), k)
	if len(great) != wantLen {
		return false
	}
	for i := 0; i < wantLen; i++ {
		if great[i] != sorted[len(sorted)-1-i] {
			return false
		}
	}
	return true
}

// SpecLeastOfCheck asserts LeastOf and GreatestOf match SortedCopy.
//
// go2lean:spec LeastOfCheck
func SpecLeastOfCheck(_ []int, _ int, ok bool) bool {
	return ok
}
