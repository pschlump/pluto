/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package immutable_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/immutable_int"
)

func TestSpecsHold(t *testing.T) {
	for _, a := range []int{-3, 0, 5} {
		for _, b := range []int{-2, 0, 7} {
			values, sub := immutable_int.ListIsolation(a, b)
			if !immutable_int.SpecListIsolation(a, b, values, sub) {
				t.Fatalf("ListIsolation(%d,%d)", a, b)
			}
			first, n := immutable_int.BuilderIsolation(a, b, 9)
			if !immutable_int.SpecBuilderIsolation(a, b, 9, first, n) {
				t.Fatalf("BuilderIsolation(%d,%d)", a, b)
			}
		}
	}
}
