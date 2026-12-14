/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"math"
	"slices"
	"testing"

	"github.com/pschlump/pluto/hash_grow"
	"github.com/pschlump/pluto/hash_tab"
	"github.com/pschlump/pluto/hash_tab_bt"
	"github.com/pschlump/pluto/hash_tab_dll"
)

// TestPhase9ChainedAndProbingHashesRegressions pins the boundary behaviours,
// nil/zero-value read tolerance, documented panic contracts, and float64/Scan
// edge cases that the Phase 9 Dafny/Gobra/go2lean models take as preconditions
// or leave outside the model.
func TestPhase9ChainedAndProbingHashesRegressions(t *testing.T) {
	eqInt := func(a, b int) bool { return a == b }
	cmpInt := func(a, b int) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	}
	hashInt := func(a int) uint64 { return uint64(a) }

	t.Run("hash_tab", func(t *testing.T) {
		// Documented constructor panics.
		mustPanic(t, "hash_tab.NewHashTab(4)", func() { hash_tab.NewHashTab[int](4) })
		mustPanic(t, "hash_tab.NewHashTab(0)", func() { hash_tab.NewHashTab[int](0) })
		mustPanic(t, "hash_tab.NewHashTab(-3)", func() { hash_tab.NewHashTab[int](-3) })
		mustPanic(t, "hash_tab.NewHashTabFunc nil eq", func() { hash_tab.NewHashTabFunc[int](nil, hashInt, 5) })
		mustPanic(t, "hash_tab.NewHashTabFunc nil hash", func() { hash_tab.NewHashTabFunc[int](eqInt, nil, 5) })
		mustPanic(t, "hash_tab.NewHashTabFunc n < 5", func() { hash_tab.NewHashTabFunc[int](eqInt, hashInt, 4) })

		// Nil table: reads tolerate nil, writes panic (except empty batches).
		var nilTab *hash_tab.HashTab[int]
		if !nilTab.IsEmpty() || nilTab.Len() != 0 || nilTab.Length() != 0 {
			t.Fatal("nil hash_tab should report empty and len 0")
		}
		if _, ok := nilTab.Search(1); ok || nilTab.Contains(1) || nilTab.Delete(1) {
			t.Fatal("nil hash_tab Search/Contains/Delete should report false")
		}
		if nilTab.Slice() != nil || nilTab.Clone() != nil || nilTab.String() != "[]" || nilTab.StringFunc(nil) != "[]" {
			t.Fatal("nil hash_tab Slice/Clone/String mismatch")
		}
		if !nilTab.Equal(hash_tab.NewHashTab[int](5)) {
			t.Fatal("nil hash_tab should Equal empty hash_tab")
		}
		if nilTab.InsertSlice(nil) || nilTab.InsertIter(nil) || nilTab.InsertIter(slices.Values([]int{})) {
			t.Fatal("nil hash_tab empty batch insert should return false without panicking")
		}
		if nilTab.DeleteSlice([]int{1}) || nilTab.DeleteFunc(func(int) bool { return true }) {
			t.Fatal("nil hash_tab DeleteSlice/DeleteFunc should return false")
		}
		nilTab.Truncate()
		mustPanic(t, "nil hash_tab Insert", func() { nilTab.Insert(1) })
		mustPanic(t, "nil hash_tab InsertSlice non-empty", func() { nilTab.InsertSlice([]int{1}) })
		mustPanic(t, "nil hash_tab InsertIter non-empty", func() { nilTab.InsertIter(slices.Values([]int{1})) })

		// Zero-value table: reads tolerate zero value, non-empty writes panic.
		var zeroTab hash_tab.HashTab[int]
		if !zeroTab.IsEmpty() || zeroTab.Len() != 0 || zeroTab.Contains(1) || zeroTab.Delete(1) {
			t.Fatal("zero hash_tab reads should behave as empty")
		}
		if zeroTab.InsertSlice(nil) || zeroTab.InsertIter(nil) {
			t.Fatal("zero hash_tab empty batch insert should return false")
		}
		mustPanic(t, "zero hash_tab Insert", func() { zeroTab.Insert(1) })
		mustPanic(t, "zero hash_tab InsertSlice non-empty", func() { zeroTab.InsertSlice([]int{1}) })
		mustPanic(t, "zero hash_tab InsertIter non-empty", func() { zeroTab.InsertIter(slices.Values([]int{1})) })

		// Boundary n = 5 and deterministic String rendering.
		ht := hash_tab.NewHashTab[int](5)
		ht.InsertSlice([]int{3, 1, 2})
		if got := ht.String(); got != "[1 2 3]" {
			t.Fatalf("hash_tab String() = %q, want \"[1 2 3]\"", got)
		}
		if ht.DeleteFunc(nil) {
			t.Fatal("DeleteFunc(nil) should return false")
		}
	})

	t.Run("hash_tab_dll", func(t *testing.T) {
		mustPanic(t, "hash_tab_dll.NewHashTab(4)", func() { hash_tab_dll.NewHashTab[int](4) })
		mustPanic(t, "hash_tab_dll.NewHashTabFunc nil eq", func() { hash_tab_dll.NewHashTabFunc[int](nil, hashInt, 5) })
		mustPanic(t, "hash_tab_dll.NewHashTabFunc nil hash", func() { hash_tab_dll.NewHashTabFunc[int](eqInt, nil, 5) })
		mustPanic(t, "hash_tab_dll.NewHashTabFunc n < 5", func() { hash_tab_dll.NewHashTabFunc[int](eqInt, hashInt, 4) })

		var nilTab *hash_tab_dll.HashTab[int]
		if !nilTab.IsEmpty() || nilTab.Len() != 0 || nilTab.Length() != 0 {
			t.Fatal("nil hash_tab_dll should report empty")
		}
		if el, ok := nilTab.Search(1); el != nil || ok || nilTab.Delete(1) || nilTab.DeleteFound(nil) {
			t.Fatal("nil hash_tab_dll reads/deletes should report false")
		}
		if nilTab.Slice() != nil || nilTab.Clone() != nil || !nilTab.Equal(hash_tab_dll.NewHashTab[int](5)) {
			t.Fatal("nil hash_tab_dll Slice/Clone/Equal mismatch")
		}
		if nilTab.InsertSlice(nil) || nilTab.InsertIter(nil) {
			t.Fatal("nil hash_tab_dll empty batch insert should return false")
		}
		nilTab.Truncate()
		mustPanic(t, "nil hash_tab_dll Insert", func() { nilTab.Insert(1) })
		mustPanic(t, "nil hash_tab_dll InsertSlice non-empty", func() { nilTab.InsertSlice([]int{1}) })
		mustPanic(t, "nil hash_tab_dll InsertIter non-empty", func() { nilTab.InsertIter(slices.Values([]int{1})) })

		var zeroTab hash_tab_dll.HashTab[int]
		if !zeroTab.IsEmpty() || zeroTab.Contains(1) || zeroTab.Delete(1) || zeroTab.DeleteFound(nil) {
			t.Fatal("zero hash_tab_dll reads should behave as empty")
		}
		mustPanic(t, "zero hash_tab_dll Insert", func() { zeroTab.Insert(1) })
		mustPanic(t, "zero hash_tab_dll InsertSlice non-empty", func() { zeroTab.InsertSlice([]int{1}) })

		// DeleteFound(nil) on a populated table is tolerated and returns false.
		ht := hash_tab_dll.NewHashTab[int](5)
		ht.Insert(42)
		if ht.DeleteFound(nil) || ht.Len() != 1 {
			t.Fatal("DeleteFound(nil) on populated table should return false without modifying table")
		}
		if ht.DeleteFunc(nil) {
			t.Fatal("DeleteFunc(nil) should return false")
		}
	})

	t.Run("hash_tab_bt", func(t *testing.T) {
		mustPanic(t, "hash_tab_bt.NewHashTab(4)", func() { hash_tab_bt.NewHashTab[int](4) })
		mustPanic(t, "hash_tab_bt.NewHashTabFunc nil cmp", func() { hash_tab_bt.NewHashTabFunc[int](nil, hashInt, 5) })
		mustPanic(t, "hash_tab_bt.NewHashTabFunc nil hash", func() { hash_tab_bt.NewHashTabFunc[int](cmpInt, nil, 5) })
		mustPanic(t, "hash_tab_bt.NewHashTabFunc n < 5", func() { hash_tab_bt.NewHashTabFunc[int](cmpInt, hashInt, 4) })

		var nilTab *hash_tab_bt.HashTab[int]
		if !nilTab.IsEmpty() || nilTab.Len() != 0 || nilTab.Length() != 0 || nilTab.Contains(1) || nilTab.Delete(1) {
			t.Fatal("nil hash_tab_bt reads should behave as empty")
		}
		if nilTab.Slice() != nil || nilTab.Clone() != nil || !nilTab.Equal(hash_tab_bt.NewHashTab[int](5)) {
			t.Fatal("nil hash_tab_bt Slice/Clone/Equal mismatch")
		}
		if nilTab.InsertSlice(nil) || nilTab.InsertIter(nil) {
			t.Fatal("nil hash_tab_bt empty batch insert should return false")
		}
		nilTab.Truncate()
		mustPanic(t, "nil hash_tab_bt Insert", func() { nilTab.Insert(1) })
		mustPanic(t, "nil hash_tab_bt InsertSlice non-empty", func() { nilTab.InsertSlice([]int{1}) })
		mustPanic(t, "nil hash_tab_bt InsertIter non-empty", func() { nilTab.InsertIter(slices.Values([]int{1})) })

		var zeroTab hash_tab_bt.HashTab[int]
		if !zeroTab.IsEmpty() || zeroTab.Contains(1) || zeroTab.Delete(1) {
			t.Fatal("zero hash_tab_bt reads should behave as empty")
		}
		mustPanic(t, "zero hash_tab_bt Insert", func() { zeroTab.Insert(1) })
		mustPanic(t, "zero hash_tab_bt InsertSlice non-empty", func() { zeroTab.InsertSlice([]int{1}) })

		ht := hash_tab_bt.NewHashTab[int](5)
		ht.InsertSlice([]int{9, 1, 5})
		if got := ht.String(); got != "[1 5 9]" {
			t.Fatalf("hash_tab_bt String() = %q, want \"[1 5 9]\"", got)
		}
		if ht.DeleteFunc(nil) {
			t.Fatal("DeleteFunc(nil) should return false")
		}
	})

	t.Run("hash_grow", func(t *testing.T) {
		mustPanic(t, "hash_grow.NewHashTab(4, 0.5)", func() { hash_grow.NewHashTab[int](4, 0.5) })
		mustPanic(t, "hash_grow.NewHashTabFunc nil eq", func() { hash_grow.NewHashTabFunc[int](nil, hashInt, 5, 0.5) })
		mustPanic(t, "hash_grow.NewHashTabFunc nil hash", func() { hash_grow.NewHashTabFunc[int](eqInt, nil, 5, 0.5) })
		mustPanic(t, "hash_grow.NewHashTabFunc n < 5", func() { hash_grow.NewHashTabFunc[int](eqInt, hashInt, 4, 0.5) })

		var nilTab *hash_grow.HashTab[int]
		if !nilTab.IsEmpty() || nilTab.Len() != 0 || nilTab.Length() != 0 || nilTab.Contains(1) || nilTab.Delete(1) {
			t.Fatal("nil hash_grow reads should behave as empty")
		}
		if _, ok := nilTab.Remove(1); ok {
			t.Fatal("nil hash_grow Remove should return false")
		}
		if items, next := nilTab.Scan(0, 5); items != nil || next != 0 {
			t.Fatal("nil hash_grow Scan should return (nil, 0)")
		}
		if nilTab.Slice() != nil || nilTab.Clone() != nil || !nilTab.Equal(hash_grow.NewHashTab[int](5, 0.5)) {
			t.Fatal("nil hash_grow Slice/Clone/Equal mismatch")
		}
		if nilTab.InsertSlice(nil) || nilTab.InsertIter(nil) {
			t.Fatal("nil hash_grow empty batch insert should return false")
		}
		nilTab.Truncate()
		mustPanic(t, "nil hash_grow Insert", func() { nilTab.Insert(1) })
		mustPanic(t, "nil hash_grow Upsert", func() { nilTab.Upsert(1) })
		mustPanic(t, "nil hash_grow GetOrInsert", func() { nilTab.GetOrInsert(1) })
		mustPanic(t, "nil hash_grow UpsertFunc", func() { nilTab.UpsertFunc(1, func(e int, _ bool) int { return e }) })
		mustPanic(t, "nil hash_grow InsertSlice non-empty", func() { nilTab.InsertSlice([]int{1}) })
		mustPanic(t, "nil hash_grow InsertIter non-empty", func() { nilTab.InsertIter(slices.Values([]int{1})) })

		var zeroTab hash_grow.HashTab[int]
		if !zeroTab.IsEmpty() || zeroTab.Contains(1) || zeroTab.Delete(1) {
			t.Fatal("zero hash_grow reads should behave as empty")
		}
		if _, ok := zeroTab.Remove(1); ok {
			t.Fatal("zero hash_grow Remove should return false")
		}
		if items, next := zeroTab.Scan(0, 5); items != nil || next != 0 {
			t.Fatal("zero hash_grow Scan should return (nil, 0)")
		}
		mustPanic(t, "zero hash_grow Insert", func() { zeroTab.Insert(1) })
		mustPanic(t, "zero hash_grow Upsert", func() { zeroTab.Upsert(1) })
		mustPanic(t, "zero hash_grow GetOrInsert", func() { zeroTab.GetOrInsert(1) })
		mustPanic(t, "zero hash_grow UpsertFunc", func() { zeroTab.UpsertFunc(1, func(e int, _ bool) int { return e }) })

		// UpsertFunc nil callback panic on a valid table.
		ht := hash_grow.NewHashTab[int](5, 0.5)
		mustPanic(t, "hash_grow UpsertFunc nil fn", func() { ht.UpsertFunc(1, nil) })

		// NaN, -Inf, negative, and 0 saturation all default to 0.5 (so inserting 3 of 5 grows).
		for _, sat := range []float64{math.NaN(), math.Inf(-1), -0.5, 0.0} {
			g := hash_grow.NewHashTabFunc(eqInt, func(_ int) uint64 { return 0 }, 5, sat)
			g.InsertSlice([]int{1, 2, 3, 4, 5, 6})
			if g.Len() != 6 || !g.Contains(1) || !g.Contains(6) {
				t.Fatalf("hash_grow sat=%v failed basic inserts", sat)
			}
		}

		// +Inf saturation defers growth until completely full, then forced growth succeeds.
		gInf := hash_grow.NewHashTabFunc(eqInt, func(_ int) uint64 { return 0 }, 5, math.Inf(1))
		for i := 1; i <= 12; i++ {
			gInf.Insert(i)
		}
		if gInf.Len() != 12 {
			t.Fatalf("hash_grow sat=+Inf len = %d, want 12", gInf.Len())
		}
		for i := 1; i <= 12; i++ {
			if !gInf.Contains(i) {
				t.Fatalf("hash_grow sat=+Inf missing key %d", i)
			}
		}

		// UpsertFunc panic-atomicity on a 100%-full table: table stays unchanged and does not grow.
		gFull := hash_grow.NewHashTabFunc(eqInt, func(_ int) uint64 { return 0 }, 5, 1.0)
		gFull.InsertSlice([]int{1, 2, 3, 4, 5})
		mustPanic(t, "hash_grow UpsertFunc callback panic on full table", func() {
			gFull.UpsertFunc(6, func(int, bool) int { panic("boom") })
		})
		if gFull.Len() != 5 || gFull.Contains(6) {
			t.Fatalf("UpsertFunc panic mutated table: len=%d contains(6)=%v", gFull.Len(), gFull.Contains(6))
		}
		if gFull.DeleteFunc(nil) {
			t.Fatal("DeleteFunc(nil) should return false")
		}
	})
}
