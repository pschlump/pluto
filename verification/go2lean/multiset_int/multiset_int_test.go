/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package multiset_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/multiset_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {0}, {1}, {1, 1, 2}, {-3, 0, 4, 2, -3}, {3, 2, 1, 0, -1}}
	for _, xs := range samples {
		count, total, distinct := multiset_int.AddRemoveTotal(xs)
		if !multiset_int.SpecAddRemoveTotal(xs, count, total, distinct) {
			t.Fatalf("AddRemoveTotal(%v) = (%d,%d,%d)", xs, count, total, distinct)
		}
		entries := multiset_int.LinkedFirstOrder(xs)
		if !multiset_int.SpecLinkedFirstOrder(xs, entries) {
			t.Fatalf("LinkedFirstOrder(%v) = %v", xs, entries)
		}
	}
}
