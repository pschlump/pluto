/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package cuckoo_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/cuckoo_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {0}, {1, 2, 3}, {-2, -1, 0, 1, 2, 0, -2}, {4, 8, 12, 16, 1, 5}}
	probes := []int{-3, -2, 0, 1, 4, 8, 99}
	for _, xs := range samples {
		if b, e, a := cuckoo_int.TruncateClears(xs); !cuckoo_int.SpecTruncateClears(xs, b, e, a) {
			t.Fatalf("TruncateClears(%v)", xs)
		}
		if ch, c := cuckoo_int.DeleteFuncEven(xs); !cuckoo_int.SpecDeleteFuncEven(xs, ch, c) {
			t.Fatalf("DeleteFuncEven(%v)", xs)
		}
		if ok, v := cuckoo_int.WalkCompletes(xs); !cuckoo_int.SpecWalkCompletes(xs, ok, v) {
			t.Fatalf("WalkCompletes(%v)", xs)
		}
		for _, k := range probes {
			if v, f := cuckoo_int.InsertSearch(xs, k); !cuckoo_int.SpecInsertSearch(xs, k, v, f) {
				t.Fatalf("InsertSearch(%v, %d)", xs, k)
			}
			if a, c := cuckoo_int.InsertReplace(xs, k); !cuckoo_int.SpecInsertReplace(xs, k, a, c) {
				t.Fatalf("InsertReplace(%v, %d)", xs, k)
			}
			if d, s, c := cuckoo_int.DeleteRemoves(xs, k); !cuckoo_int.SpecDeleteRemoves(xs, k, d, s, c) {
				t.Fatalf("DeleteRemoves(%v, %d)", xs, k)
			}
			if b, a, o := cuckoo_int.CloneEqualIndependent(xs, k); !cuckoo_int.SpecCloneEqualIndependent(xs, k, b, a, o) {
				t.Fatalf("CloneEqualIndependent(%v, %d)", xs, k)
			}
		}
	}
}
