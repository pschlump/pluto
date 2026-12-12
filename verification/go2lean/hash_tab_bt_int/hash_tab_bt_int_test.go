/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hash_tab_bt_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/hash_tab_bt_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{
		nil,
		{},
		{0},
		{5, 3, 7, 2, 4, 6, 8},
		{-2, -1, 0, 1, 2, 0, -2},
		{10, 2, 8, 6, 4, 12, 1},
		{7, 7, 7},
	}
	probes := []int{-3, -2, 0, 1, 5, 7, 10, 99}

	for _, xs := range samples {
		if b, e, a := hash_tab_bt_int.TruncateClears(xs); !hash_tab_bt_int.SpecTruncateClears(xs, b, e, a) {
			t.Fatalf("TruncateClears(%v) = (%d, %v, %d)", xs, b, e, a)
		}
		if ch, c := hash_tab_bt_int.DeleteFuncEven(xs); !hash_tab_bt_int.SpecDeleteFuncEven(xs, ch, c) {
			t.Fatalf("DeleteFuncEven(%v) = (%v, %d)", xs, ch, c)
		}
		if c, s := hash_tab_bt_int.SingleBucketSortedWalk(xs); !hash_tab_bt_int.SpecSingleBucketSortedWalk(xs, c, s) {
			t.Fatalf("SingleBucketSortedWalk(%v) = (%d, %v)", xs, c, s)
		}
		for _, k := range probes {
			if v, f := hash_tab_bt_int.InsertSearch(xs, k); !hash_tab_bt_int.SpecInsertSearch(xs, k, v, f) {
				t.Fatalf("InsertSearch(%v, %d) = (%d, %v)", xs, k, v, f)
			}
			if a, c := hash_tab_bt_int.InsertReplace(xs, k); !hash_tab_bt_int.SpecInsertReplace(xs, k, a, c) {
				t.Fatalf("InsertReplace(%v, %d) = (%v, %d)", xs, k, a, c)
			}
			if d, s, c := hash_tab_bt_int.DeleteRemoves(xs, k); !hash_tab_bt_int.SpecDeleteRemoves(xs, k, d, s, c) {
				t.Fatalf("DeleteRemoves(%v, %d) = (%v, %v, %d)", xs, k, d, s, c)
			}
			if d, st, so, c := hash_tab_bt_int.DeleteSingleBucketSorted(xs, k); !hash_tab_bt_int.SpecDeleteSingleBucketSorted(xs, k, d, st, so, c) {
				t.Fatalf("DeleteSingleBucketSorted(%v, %d) = (%v, %v, %v, %d)", xs, k, d, st, so, c)
			}
			if b, a, o := hash_tab_bt_int.CloneEqualIndependent(xs, k); !hash_tab_bt_int.SpecCloneEqualIndependent(xs, k, b, a, o) {
				t.Fatalf("CloneEqualIndependent(%v, %d) = (%v, %v, %v)", xs, k, b, a, o)
			}
		}
		for _, ys := range samples {
			if a, r, c := hash_tab_bt_int.InsertDeleteSlice(xs, ys); !hash_tab_bt_int.SpecInsertDeleteSlice(xs, ys, a, r, c) {
				t.Fatalf("InsertDeleteSlice(%v, %v) = (%v, %v, %d)", xs, ys, a, r, c)
			}
		}
	}
}
