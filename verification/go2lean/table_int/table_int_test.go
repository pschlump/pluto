/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package table_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/table_int"
)

func TestSpecsHold(t *testing.T) {
	for _, a := range []int{-3, 0, 5} {
		for _, b := range []int{-2, 0, 7} {
			min, found, n := table_int.TreeRoundTrip(a, b)
			if !table_int.SpecTreeRoundTrip(a, b, min, found, n) {
				t.Fatalf("TreeRoundTrip(%d,%d)", a, b)
			}
		}
	}
}
