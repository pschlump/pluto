/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package multimap_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/multimap_int"
)

func TestSpecsHold(t *testing.T) {
	for _, a := range []int{-2, 0, 3} {
		for _, b := range []int{-1, 0, 4} {
			for _, c := range []int{-3, 0, 5} {
				values, n, k := multimap_int.ListBatch(a, b, c)
				if !multimap_int.SpecListBatch(a, b, c, values, n, k) {
					t.Fatalf("ListBatch(%d,%d,%d)", a, b, c)
				}
				one, two, n, k := multimap_int.SetBatch(a, b, c)
				if !multimap_int.SpecSetBatch(a, b, c, one, two, n, k) {
					t.Fatalf("SetBatch(%d,%d,%d)", a, b, c)
				}
				one, two, n, k = multimap_int.SortedBatch(a, b, c)
				if !multimap_int.SpecSortedBatch(a, b, c, one, two, n, k) {
					t.Fatalf("SortedBatch(%d,%d,%d)", a, b, c)
				}
				entries := multimap_int.GlobalOrder(a, b, c)
				if !multimap_int.SpecGlobalOrder(a, b, c, entries) {
					t.Fatalf("GlobalOrder(%d,%d,%d) = %v", a, b, c, entries)
				}
			}
		}
	}
}
