/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hash_tab_dll_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/hash_tab_dll_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{
		nil,
		{},
		{0},
		{1, 2, 3},
		{-2, -1, 0, 1, 2, 0, -2},
		{4, 8, 12, 16, 1, 5, 9},
		{7, 7, 7},
	}
	probes := []int{-3, -2, 0, 1, 4, 7, 9, 99}

	for _, xs := range samples {
		if b, e, a := hash_tab_dll_int.TruncateClears(xs); !hash_tab_dll_int.SpecTruncateClears(xs, b, e, a) {
			t.Fatalf("TruncateClears(%v) = (%d, %v, %d)", xs, b, e, a)
		}
		if ch, c := hash_tab_dll_int.DeleteFuncEven(xs); !hash_tab_dll_int.SpecDeleteFuncEven(xs, ch, c) {
			t.Fatalf("DeleteFuncEven(%v) = (%v, %d)", xs, ch, c)
		}
		for _, k := range probes {
			if v, f := hash_tab_dll_int.InsertSearch(xs, k); !hash_tab_dll_int.SpecInsertSearch(xs, k, v, f) {
				t.Fatalf("InsertSearch(%v, %d) = (%d, %v)", xs, k, v, f)
			}
			if a, c := hash_tab_dll_int.InsertReplace(xs, k); !hash_tab_dll_int.SpecInsertReplace(xs, k, a, c) {
				t.Fatalf("InsertReplace(%v, %d) = (%v, %d)", xs, k, a, c)
			}
			if d, s, c := hash_tab_dll_int.DeleteRemoves(xs, k); !hash_tab_dll_int.SpecDeleteRemoves(xs, k, d, s, c) {
				t.Fatalf("DeleteRemoves(%v, %d) = (%v, %v, %d)", xs, k, d, s, c)
			}
			if f, d, s, c := hash_tab_dll_int.SearchDeleteFound(xs, k); !hash_tab_dll_int.SpecSearchDeleteFound(xs, k, f, d, s, c) {
				t.Fatalf("SearchDeleteFound(%v, %d) = (%v, %v, %v, %d)", xs, k, f, d, s, c)
			}
			if af, ov, d, s, c := hash_tab_dll_int.HandleSurvivesReplace(xs, k); !hash_tab_dll_int.SpecHandleSurvivesReplace(xs, k, af, ov, d, s, c) {
				t.Fatalf("HandleSurvivesReplace(%v, %d) = (%v, %d, %v, %v, %d)", xs, k, af, ov, d, s, c)
			}
			if b, a, o := hash_tab_dll_int.CloneEqualIndependent(xs, k); !hash_tab_dll_int.SpecCloneEqualIndependent(xs, k, b, a, o) {
				t.Fatalf("CloneEqualIndependent(%v, %d) = (%v, %v, %v)", xs, k, b, a, o)
			}
			if f, c := hash_tab_dll_int.ZeroHashAllCollide(xs, k); !hash_tab_dll_int.SpecZeroHashAllCollide(xs, k, f, c) {
				t.Fatalf("ZeroHashAllCollide(%v, %d) = (%v, %d)", xs, k, f, c)
			}
		}
	}
}
