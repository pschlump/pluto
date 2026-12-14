/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hash_set_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/hash_set_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {0}, {1, 2}, {2, 3}, {1, 2, 3}, {-1, 0, 1, 1}}
	probes := []int{-2, -1, 0, 1, 2, 3, 9}
	for _, xs := range samples {
		if b, e, a := hash_set_int.SelfMinusEmpties(xs); !hash_set_int.SpecSelfMinusEmpties(xs, b, e, a) {
			t.Fatalf("SelfMinusEmpties(%v)", xs)
		}
		for _, k := range probes {
			if h, c := hash_set_int.InsertContains(xs, k); !hash_set_int.SpecInsertContains(xs, k, h, c) {
				t.Fatalf("InsertContains(%v, %d)", xs, k)
			}
			if d, s, c := hash_set_int.DeleteRemoves(xs, k); !hash_set_int.SpecDeleteRemoves(xs, k, d, s, c) {
				t.Fatalf("DeleteRemoves(%v, %d)", xs, k)
			}
			if b, a, o := hash_set_int.CloneEqualIndependent(xs, k); !hash_set_int.SpecCloneEqualIndependent(xs, k, b, a, o) {
				t.Fatalf("CloneEqualIndependent(%v, %d)", xs, k)
			}
		}
		for _, ys := range samples {
			if eq, sub, psub, sup, psup, disj := hash_set_int.Relations(xs, ys); !hash_set_int.SpecRelations(xs, ys, eq, sub, psub, sup, psup, disj) {
				t.Fatalf("Relations(%v, %v)", xs, ys)
			}
			for _, k := range probes {
				u, i, m, s := hash_set_int.AlgebraContains(xs, ys, k)
				if !hash_set_int.SpecAlgebraContains(xs, ys, k, u, i, m, s) {
					t.Fatalf("AlgebraContains(%v, %v, %d)", xs, ys, k)
				}
				if h := hash_set_int.ZeroAdoptUnion(xs, ys, k); !hash_set_int.SpecZeroAdoptUnion(xs, ys, k, h) {
					t.Fatalf("ZeroAdoptUnion(%v, %v, %d)", xs, ys, k)
				}
			}
		}
	}
}
