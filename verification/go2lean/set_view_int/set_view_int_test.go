/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package set_view_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/set_view_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {-2, -1}, {0, 1, 2}, {-3, -1, 0, 2, 4, -1}}
	probes := []int{-3, -1, 0, 2, 5}
	for _, xs := range samples {
		if ve, bl := set_view_int.FilteredTruncateKeepsHidden(xs); !set_view_int.SpecFilteredTruncateKeepsHidden(xs, ve, bl) {
			t.Fatalf("FilteredTruncateKeepsHidden(%v)", xs)
		}
		for _, k := range probes {
			if a, eo, bh, bl := set_view_int.FilteredInsertDomain(xs, k); !set_view_int.SpecFilteredInsertDomain(xs, k, a, eo, bh, bl) {
				t.Fatalf("FilteredInsertDomain(%v, %d)", xs, k)
			}
			if d, bh := set_view_int.FilteredDeleteProtectsHidden(xs, k); !set_view_int.SpecFilteredDeleteProtectsHidden(xs, k, d, bh) {
				t.Fatalf("FilteredDeleteProtectsHidden(%v, %d)", xs, k)
			}
		}
		for _, ys := range samples {
			if n := set_view_int.UnionViewLenDedups(xs, ys); !set_view_int.SpecUnionViewLenDedups(xs, ys, n) {
				t.Fatalf("UnionViewLenDedups(%v, %v)", xs, ys)
			}
			for _, k := range probes {
				u, i, d, sd := set_view_int.AlgebraicViewsContains(xs, ys, k)
				if !set_view_int.SpecAlgebraicViewsContains(xs, ys, k, u, i, d, sd) {
					t.Fatalf("AlgebraicViewsContains(%v, %v, %d)", xs, ys, k)
				}
			}
		}
	}
}
