/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package g_lib_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/g_lib_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {5}, {3, 1, 4, 1, 5, 9, 2, 6, 5}, {-2, -2, 0, 2, -2}}
	for _, xs := range samples {
		if mn, mx := g_lib_int.MinMaxSlice(xs); !g_lib_int.SpecMinMaxSlice(xs, mn, mx) {
			t.Fatalf("MinMaxSlice(%v)", xs)
		}
		if got := g_lib_int.UniqueCheck(xs); !g_lib_int.SpecUniqueCheck(xs, got) {
			t.Fatalf("UniqueCheck(%v)", xs)
		}
		for _, k := range []int{-2, -1, 0, 1, 2, 5, 9} {
			if mn, mx := g_lib_int.MinMaxPair(k, 2); !g_lib_int.SpecMinMaxPair(k, 2, mn, mx) {
				t.Fatalf("MinMaxPair(%d, 2)", k)
			}
			if loc, inA, has := g_lib_int.SearchOps(xs, k); !g_lib_int.SpecSearchOps(xs, k, loc, inA, has) {
				t.Fatalf("SearchOps(%v, %d)", xs, k)
			}
			if got := g_lib_int.RemoveAtCheck(xs, k); !g_lib_int.SpecRemoveAtCheck(xs, k, got) {
				t.Fatalf("RemoveAtCheck(%v, %d)", xs, k)
			}
			if got := g_lib_int.RemoveComparableCheck(xs, k); !g_lib_int.SpecRemoveComparableCheck(xs, k, got) {
				t.Fatalf("RemoveComparableCheck(%v, %d)", xs, k)
			}
			if got := g_lib_int.PowSmall(k, 3); !g_lib_int.SpecPowSmall(k, 3, got) {
				t.Fatalf("PowSmall(%d, 3)", k)
			}
			if got := g_lib_int.PowSmall(k, -2); !g_lib_int.SpecPowSmall(k, -2, got) {
				t.Fatalf("PowSmall(%d, -2)", k)
			}
		}
		for _, ys := range samples {
			if got := g_lib_int.EqualSliceCheck(xs, ys); !g_lib_int.SpecEqualSliceCheck(xs, ys, got) {
				t.Fatalf("EqualSliceCheck(%v, %v)", xs, ys)
			}
		}
	}
}
