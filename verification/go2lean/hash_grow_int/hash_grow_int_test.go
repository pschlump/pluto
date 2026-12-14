/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hash_grow_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/hash_grow_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{
		nil,
		{},
		{0},
		{1, 2, 3},
		{1, 2, 3, 4, 5},       // fills size-5 table 100% under sat=1.0
		{1, 2, 3, 4, 5, 6, 7}, // forces growth from 100%-full table!
		{-2, -1, 0, 1, 2, 0, -2},
		{4, 8, 12, 16, 20, 1, 5, 9},
	}
	probes := []int{-3, -2, 0, 1, 3, 5, 7, 99}
	batches := []int{-5, 0, 1, 2, 3, 10, 100}

	for _, xs := range samples {
		if b, e, sl, sn := hash_grow_int.TruncateClearsAndResetsScan(xs); !hash_grow_int.SpecTruncateClearsAndResetsScan(xs, b, e, sl, sn) {
			t.Fatalf("TruncateClearsAndResetsScan(%v) = (%d, %v, %d, %d)", xs, b, e, sl, sn)
		}
		if ch, c := hash_grow_int.DeleteFuncEven(xs); !hash_grow_int.SpecDeleteFuncEven(xs, ch, c) {
			t.Fatalf("DeleteFuncEven(%v) = (%v, %d)", xs, ch, c)
		}
		for _, batch := range batches {
			if c, af := hash_grow_int.ScanFullCoverage(xs, batch); !hash_grow_int.SpecScanFullCoverage(xs, batch, c, af) {
				t.Fatalf("ScanFullCoverage(%v, %d) = (%d, %v)", xs, batch, c, af)
			}
		}
		for _, k := range probes {
			if v, f, c := hash_grow_int.InsertSearchGrow(xs, k); !hash_grow_int.SpecInsertSearchGrow(xs, k, v, f, c) {
				t.Fatalf("InsertSearchGrow(%v, %d) = (%d, %v, %d)", xs, k, v, f, c)
			}
			if f, c := hash_grow_int.HashZeroRemapFullGrow(xs, k); !hash_grow_int.SpecHashZeroRemapFullGrow(xs, k, f, c) {
				t.Fatalf("HashZeroRemapFullGrow(%v, %d) = (%v, %d)", xs, k, f, c)
			}
			if d, s, ao, c := hash_grow_int.BackwardShiftDelete(xs, k); !hash_grow_int.SpecBackwardShiftDelete(xs, k, d, s, ao, c) {
				t.Fatalf("BackwardShiftDelete(%v, %d) = (%v, %v, %v, %d)", xs, k, d, s, ao, c)
			}
			if r, ov, nv, c := hash_grow_int.UpsertReturnsOld(xs, k); !hash_grow_int.SpecUpsertReturnsOld(xs, k, r, ov, nv, c) {
				t.Fatalf("UpsertReturnsOld(%v, %d) = (%v, %d, %d, %d)", xs, k, r, ov, nv, c)
			}
			if f, gv, sv, c := hash_grow_int.GetOrInsertKeepsExisting(xs, k); !hash_grow_int.SpecGetOrInsertKeepsExisting(xs, k, f, gv, sv, c) {
				t.Fatalf("GetOrInsertKeepsExisting(%v, %d) = (%v, %d, %d, %d)", xs, k, f, gv, sv, c)
			}
			if f, rv, s, c := hash_grow_int.RemoveReturnsValue(xs, k); !hash_grow_int.SpecRemoveReturnsValue(xs, k, f, rv, s, c) {
				t.Fatalf("RemoveReturnsValue(%v, %d) = (%v, %d, %v, %d)", xs, k, f, rv, s, c)
			}
			if rv, sv, c := hash_grow_int.UpsertFuncUpdatesPayload(xs, k); !hash_grow_int.SpecUpsertFuncUpdatesPayload(xs, k, rv, sv, c) {
				t.Fatalf("UpsertFuncUpdatesPayload(%v, %d) = (%d, %d, %d)", xs, k, rv, sv, c)
			}
			if b, a, o := hash_grow_int.CloneEqualIndependent(xs, k); !hash_grow_int.SpecCloneEqualIndependent(xs, k, b, a, o) {
				t.Fatalf("CloneEqualIndependent(%v, %d) = (%v, %v, %v)", xs, k, b, a, o)
			}
		}
	}
}
