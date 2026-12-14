/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bimap_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/bimap_int"
)

func TestSpecsHold(t *testing.T) {
	for key := -2; key <= 4; key++ {
		for value := -2; value <= 4; value++ {
			c, n, v1, f1, k2, f2, r := bimap_int.ConflictRollback(key, value)
			if !bimap_int.SpecConflictRollback(key, value, c, n, v1, f1, k2, f2, r) {
				t.Fatalf("ConflictRollback(%d,%d)", key, value)
			}
			n, ov, del, v1, f1, k2, f2 := bimap_int.ForceAndDelete(key, value)
			if !bimap_int.SpecForceAndDelete(key, value, n, ov, del, v1, f1, k2, f2) {
				t.Fatalf("ForceAndDelete(%d,%d)", key, value)
			}
		}
	}
}
