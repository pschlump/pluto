/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package map_util_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/map_util_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {1}, {1, 2, 3}, {1, 2, 1}, {-2, 0, 5, 0}}
	probes := []int{-2, 0, 1, 2, 3, 9}
	for _, xs := range samples {
		for _, ys := range samples {
			for _, p := range probes {
				inC, inD, inL, inR, sL, sR, lL, lR := map_util_int.DifferencePartition(xs, ys, ys, xs, p)
				if !map_util_int.SpecDifferencePartition(xs, ys, ys, xs, p, inC, inD, inL, inR, sL, sR, lL, lR) {
					t.Fatalf("DifferencePartition(%v, %v, %d)", xs, ys, p)
				}
				c2, d2, l2, r2 := map_util_int.DifferenceFuncParity(xs, ys, ys, xs, p)
				if !map_util_int.SpecDifferenceFuncParity(xs, ys, ys, xs, p, c2, d2, l2, r2) {
					t.Fatalf("DifferenceFuncParity(%v, %v, %d)", xs, ys, p)
				}
			}
		}
	}
}
