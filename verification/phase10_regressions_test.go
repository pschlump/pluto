/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"math"
	"slices"
	"testing"

	"github.com/pschlump/pluto/cuckoo"
	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/hash_set"
	"github.com/pschlump/pluto/iter_util"
	"github.com/pschlump/pluto/map_util"
	"github.com/pschlump/pluto/set_util"
	"github.com/pschlump/pluto/set_view"
)

// TestPhase10CuckooSetsAndViewsRegressions pins the boundary behaviours,
// nil/zero-value tolerance, documented panics, float64/FMA/NaN edge cases,
// and go2lean model-gap witnesses for the seven Phase 10 packages.
func TestPhase10CuckooSetsAndViewsRegressions(t *testing.T) {
	eqInt := func(a, b int) bool { return a == b }
	hashInt := func(a int) uint64 { return uint64(a) * 0x9E3779B97F4A7C15 }

	t.Run("cuckoo", func(t *testing.T) {
		mustPanic(t, "cuckoo.NewHashTab(4)", func() { cuckoo.NewHashTab[int](4, 0.85, 0.20) })
		mustPanic(t, "cuckoo.NewHashTabFunc nil eq", func() { cuckoo.NewHashTabFunc[int](nil, hashInt, 5, 0.85, 0.20) })
		mustPanic(t, "cuckoo.NewHashTabFunc nil hash", func() { cuckoo.NewHashTabFunc[int](eqInt, nil, 5, 0.85, 0.20) })
		mustPanic(t, "cuckoo.NewHashTabFunc n < 5", func() { cuckoo.NewHashTabFunc[int](eqInt, hashInt, 4, 0.85, 0.20) })

		var nilTab *cuckoo.HashTab[int]
		if !nilTab.IsEmpty() || nilTab.Len() != 0 || nilTab.Length() != 0 || nilTab.Capacity() != 0 || nilTab.Saturation() != 0 {
			t.Fatal("nil cuckoo read mismatch")
		}
		if nilTab.Contains(1) || nilTab.Delete(1) || nilTab.Slice() != nil || nilTab.Clone() != nil || nilTab.String() != "[]" {
			t.Fatal("nil cuckoo Search/Delete/Slice/Clone/String mismatch")
		}
		if items, next := nilTab.Scan(0, 5); items != nil || next != 0 {
			t.Fatal("nil cuckoo Scan should return (nil, 0)")
		}
		if nilTab.InsertSlice(nil) || nilTab.InsertIter(nil) {
			t.Fatal("nil cuckoo empty batch should return false")
		}
		nilTab.Truncate()
		mustPanic(t, "nil cuckoo Insert", func() { nilTab.Insert(1) })
		mustPanic(t, "nil cuckoo InsertSlice non-empty", func() { nilTab.InsertSlice([]int{1}) })
		mustPanic(t, "nil cuckoo InsertIter non-empty", func() { nilTab.InsertIter(slices.Values([]int{1})) })

		var zeroTab cuckoo.HashTab[int]
		if !zeroTab.IsEmpty() || zeroTab.Capacity() != 0 || zeroTab.Contains(1) || zeroTab.Delete(1) {
			t.Fatal("zero cuckoo reads should behave as empty")
		}
		mustPanic(t, "zero cuckoo Insert", func() { zeroTab.Insert(1) })
		mustPanic(t, "zero cuckoo InsertSlice non-empty", func() { zeroTab.InsertSlice([]int{1}) })

		// NaN, negative, zero, and inverted grow/shrink thresholds all select safe defaults.
		for _, pair := range [][2]float64{
			{math.NaN(), math.NaN()},
			{-1, -1},
			{0, 0},
			{0.5, 0.5},  // inverted -> defaults
			{0.3, 0.8},  // inverted -> defaults
			{0.8, 0.75}, // shrink clamped to 0.4
		} {
			ht := cuckoo.NewHashTabFunc(eqInt, hashInt, 5, pair[0], pair[1])
			if ht.Capacity() != 256 {
				t.Fatalf("cuckoo cap for thresholds %v = %d, want 256", pair, ht.Capacity())
			}
			ht.InsertSlice([]int{1, 2, 3})
			if ht.Len() != 3 {
				t.Fatalf("cuckoo len = %d, want 3", ht.Len())
			}
		}

		// Pathological collision panic: >4 elements sharing base hash 0.
		bad := cuckoo.NewHashTabFunc(eqInt, func(int) uint64 { return 0 }, 5, 0.85, 0.20)
		bad.Insert(1)
		mustPanic(t, "cuckoo pathological collision panic", func() { bad.Insert(2) })
		// After panic, table retains element 1 cleanly (rollback kept slot 0 intact).
		if !bad.Contains(1) || bad.Len() != 1 {
			t.Fatalf("cuckoo post-panic state corrupted: len=%d has1=%v", bad.Len(), bad.Contains(1))
		}
	})

	t.Run("hash_set", func(t *testing.T) {
		mustPanic(t, "hash_set.NewHashSetFunc nil eq", func() { hash_set.NewHashSetFunc[int](nil, hashInt) })
		mustPanic(t, "hash_set.NewHashSetFunc nil hash", func() { hash_set.NewHashSetFunc[int](eqInt, nil) })
		mustPanic(t, "hash_set.FromSliceFunc nil eq", func() { hash_set.FromSliceFunc[int](nil, hashInt, []int{1}) })
		mustPanic(t, "hash_set.FromSliceFunc nil hash", func() { hash_set.FromSliceFunc[int](eqInt, nil, []int{1}) })

		var nilSet *hash_set.HashSet[int]
		if !nilSet.IsEmpty() || nilSet.Len() != 0 || nilSet.Contains(1) || nilSet.Delete(1) || nilSet.Slice() != nil || nilSet.Clone() != nil || nilSet.String() != "[]" {
			t.Fatal("nil hash_set read mismatch")
		}
		if nilSet.Eq() != nil || nilSet.Hash() != nil {
			t.Fatal("nil hash_set Eq/Hash should be nil")
		}
		if !nilSet.IsSubsetOf(hash_set.NewHashSet[int]()) || !nilSet.IsDisjointWith(hash_set.NewHashSet[int]()) {
			t.Fatal("nil hash_set subset/disjoint mismatch")
		}
		if nilSet.InsertSlice(nil) || nilSet.InsertIter(nil) {
			t.Fatal("nil hash_set empty batch insert should return false")
		}
		nilSet.Union(hash_set.FromSlice([]int{1}), nil) // nil receiver is a no-op
		nilSet.Truncate()
		mustPanic(t, "nil hash_set Insert", func() { nilSet.Insert(1) })
		mustPanic(t, "nil hash_set InsertSlice non-empty", func() { nilSet.InsertSlice([]int{1}) })
		mustPanic(t, "nil hash_set InsertIter non-empty", func() { nilSet.InsertIter(slices.Values([]int{1})) })

		var zeroSet hash_set.HashSet[int]
		if !zeroSet.IsEmpty() || zeroSet.Contains(1) || zeroSet.Delete(1) {
			t.Fatal("zero hash_set reads should behave as empty")
		}
		mustPanic(t, "zero hash_set Insert", func() { zeroSet.Insert(1) })
		// Zero-value adoption from zz when yy is nil.
		zeroSet.Union(nil, hash_set.FromSliceFunc(eqInt, hashInt, []int{7, 8}))
		if !zeroSet.Contains(7) || !zeroSet.Contains(8) || zeroSet.Len() != 2 {
			t.Fatal("zero hash_set failed to adopt zz's eq/hash")
		}
	})

	t.Run("set_view", func(t *testing.T) {
		mustPanic(t, "set_view.Filter nil predicate", func() {
			set_view.Filter[int](hash_set.NewHashSet[int](), nil)
		})
		var nilView *set_view.SetView[int]
		if nilView.Contains(1) || nilView.Len() != 0 || !nilView.IsEmpty() {
			t.Fatal("nil SetView read mismatch")
		}
		var nilMut *set_view.MutableView[int]
		if nilMut.Contains(1) || nilMut.Delete(1) || nilMut.Len() != 0 || !nilMut.IsEmpty() {
			t.Fatal("nil MutableView read mismatch")
		}
		if added, err := nilMut.Insert(1); added || err != nil {
			t.Fatalf("nil MutableView.Insert = (%v, %v), want (false, nil)", added, err)
		}
		nilMut.Truncate()

		// Wrap(nil) / Filter(nil, pred) tolerate nil backing set.
		w := set_view.Wrap[int](nil)
		if w.Contains(1) || w.Delete(1) || !w.IsEmpty() {
			t.Fatal("Wrap(nil) read mismatch")
		}
		if added, err := w.Insert(1); added || err != nil {
			t.Fatalf("Wrap(nil).Insert = (%v, %v), want (false, nil)", added, err)
		}
	})

	t.Run("set_util", func(t *testing.T) {
		// Each yielded tuple/subset is an independent slice: mutating one does not affect the next.
		var prev []int
		for tup := range set_util.Cartesian([]int{1, 2}, []int{3, 4}) {
			if prev != nil && prev[0] != 999 {
				t.Fatal("Cartesian reused backing slice across iterations")
			}
			tup[0] = 999
			prev = tup
		}
		var prevSub []int
		for sub := range set_util.PowerSet([]int{1, 2}) {
			if len(prevSub) > 0 && prevSub[0] != 888 {
				t.Fatal("PowerSet reused backing slice across iterations")
			}
			if len(sub) > 0 {
				sub[0] = 888
			}
			prevSub = sub
		}
	})

	t.Run("map_util", func(t *testing.T) {
		mustPanic(t, "map_util.UniqueIndex nil key", func() {
			_, _ = map_util.UniqueIndex[int, int]([]int{1}, nil)
		})
		mustPanic(t, "map_util.UniqueIndexFunc nil key", func() {
			_, _ = map_util.UniqueIndexFunc[int, int](eqInt, hashInt, []int{1}, nil)
		})
		mustPanic(t, "map_util.DifferenceFunc nil equal", func() {
			_ = map_util.DifferenceFunc[int, int](nil, nil, nil)
		})

		// Pin the exact two go2lean v0.1.3 spurious-probe witness inputs for
		// UniqueIndexFunc (caused by opaque bound method values lookup$bound/
		// getOrAdd$bound in immutable/hashIndex), confirming real Go handles
		// both cleanly with zero panic and exact results.
		w1 := []int{1062147688336549073, 2541104282491002651, 5394047589315793651, 8797659533360908600, 5854565966045740104, 8373095959049215512, 7}
		m1, err := map_util.UniqueIndexFunc(eqInt, func(a int) uint64 { return uint64(a & 7) }, w1, func(v int) int { return v })
		if err != nil || m1.Len() != len(w1) {
			t.Fatalf("UniqueIndexFunc witness 1 failed: err=%v len=%d", err, m1.Len())
		}
		if _, found := m1.Get(-2); found {
			t.Fatal("UniqueIndexFunc witness 1 falsely found -2")
		}
		w2 := []int{-7, -2, -6, 8, -4}
		m2, err := map_util.UniqueIndexFunc(eqInt, func(a int) uint64 { return uint64(a & 7) }, w2, func(v int) int { return v })
		if err != nil || m2.Len() != len(w2) {
			t.Fatalf("UniqueIndexFunc witness 2 failed: err=%v len=%d", err, m2.Len())
		}
		if _, found := m2.Get(2); found {
			t.Fatal("UniqueIndexFunc witness 2 falsely found 2")
		}
	})

	t.Run("iter_util", func(t *testing.T) {
		seq := iter_util.FromSlice([]int{1, 2, 3})
		mustPanic(t, "iter_util.Filter nil keep", func() { _ = iter_util.Filter[int](seq, nil) })
		mustPanic(t, "iter_util.Map nil transform", func() { _ = iter_util.Map[int, int](seq, nil) })
		mustPanic(t, "iter_util.Take negative", func() { _ = iter_util.Take(seq, -1) })
		mustPanic(t, "iter_util.Skip negative", func() { _ = iter_util.Skip(seq, -1) })
		mustPanic(t, "iter_util.Partition size 0", func() { _ = iter_util.Partition(seq, 0) })
		mustPanic(t, "iter_util.Partition negative", func() { _ = iter_util.Partition(seq, -2) })
		mustPanic(t, "iter_util.ElementsEqualFunc nil equal", func() { _ = iter_util.ElementsEqualFunc(seq, seq, nil) })

		// Take(seq, 0) and At(seq, -1) never start the input sequence.
		started := false
		guardSeq := func(yield func(int) bool) {
			started = true
			yield(1)
		}
		_ = iter_util.ToSlice(iter_util.Take(guardSeq, 0))
		if _, ok := iter_util.At(guardSeq, -1); ok || started {
			t.Fatal("Take(0) or At(-1) started the input sequence")
		}
	})

	t.Run("g_lib", func(t *testing.T) {
		// Unfused FMA product pin guarantees CCW(a, b, b) == 0 even for non-exact
		// binary fractions on arm64 (where FMA contraction otherwise produces nonzero error).
		a := g_lib.Point2D{X: 0.1, Y: 0.2}
		b := g_lib.Point2D{X: 0.3, Y: 0.7}
		if got := g_lib.CCW(a, b, b); got != 0 {
			t.Fatalf("CCW(a, b, b) = %d, want 0", got)
		}
		if got := g_lib.Area2(a, b, b); got != 0 {
			t.Fatalf("Area2(a, b, b) = %v, want 0", got)
		}
		// NaN coordinates: CCW reports 0, RectHV.Contains and Intersects report false.
		nanPt := g_lib.Point2D{X: math.NaN(), Y: 1}
		if g_lib.CCW(a, b, nanPt) != 0 {
			t.Fatal("CCW with NaN should report 0")
		}
		r := g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 10, Ymax: 10}
		if r.Contains(nanPt) {
			t.Fatal("RectHV.Contains(NaN) should be false")
		}
		nanRect := g_lib.RectHV{Xmin: math.NaN(), Ymin: 0, Xmax: 10, Ymax: 10}
		if r.Intersects(nanRect) {
			t.Fatal("RectHV.Intersects(NaN rect) should be false")
		}
		// Inverted rectangle contains nothing.
		inv := g_lib.RectHV{Xmin: 5, Ymin: 0, Xmax: 2, Ymax: 10}
		if inv.Contains(g_lib.Point2D{X: 3, Y: 5}) {
			t.Fatal("inverted RectHV should contain no point")
		}
		// Ptr isolation.
		v := 42
		p := g_lib.Ptr(v)
		v = 99
		if *p != 42 {
			t.Fatalf("*Ptr(42) mutated to %d", *p)
		}
		// FormatSorted deterministic rendering.
		if got := g_lib.FormatSorted([]int{3, 1, 2}, func(x int) string { return string(rune('a' + x - 1)) }); got != "[a b c]" {
			t.Fatalf("FormatSorted = %q, want \"[a b c]\"", got)
		}
	})
}
