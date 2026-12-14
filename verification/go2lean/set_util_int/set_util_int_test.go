/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package set_util_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/set_util_int"
)

func TestSpecsHold(t *testing.T) {
	if c, fe := set_util_int.CartesianEmptyArgs(); !set_util_int.SpecCartesianEmptyArgs(c, fe) {
		t.Fatalf("CartesianEmptyArgs = (%d, %v)", c, fe)
	}
	samples := [][]int{nil, {}, {1}, {1, 2}, {1, 2, 3}, {1, 2, 3, 4, 5}}
	for _, a := range samples {
		if c, m := set_util_int.PowerSetCountAndBinaryOrder(a); !set_util_int.SpecPowerSetCountAndBinaryOrder(a, c, m) {
			t.Fatalf("PowerSetCountAndBinaryOrder(%v) = (%d, %v)", a, c, m)
		}
		for _, lim := range []int{-1, 0, 1, 3, 10, 20} {
			if g := set_util_int.PowerSetEarlyStop(a, lim); !set_util_int.SpecPowerSetEarlyStop(a, lim, g) {
				t.Fatalf("PowerSetEarlyStop(%v, %d) = %d", a, lim, g)
			}
		}
		for _, b := range samples {
			if c, o := set_util_int.CartesianPairCountAndOrder(a, b); !set_util_int.SpecCartesianPairCountAndOrder(a, b, c, o) {
				t.Fatalf("CartesianPairCountAndOrder(%v, %v) = (%d, %v)", a, b, c, o)
			}
		}
	}
}
