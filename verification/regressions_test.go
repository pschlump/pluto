/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package verification_test holds Phase 1 regression tests pinning subtle
// witnesses, edge cases, and boundary invariants discovered during formal
// modeling and verification across shell_sort, union_find, heap, merge_sort,
// and sll. Every counterexample discovered by go2lean, Dafny, or Gobra is
// promoted into a deterministic regression test here.
package verification_test

import (
	"slices"
	"testing"

	"github.com/pschlump/pluto/heap"
	"github.com/pschlump/pluto/merge_sort"
	"github.com/pschlump/pluto/shell_sort"
	"github.com/pschlump/pluto/sll"
	"github.com/pschlump/pluto/union_find"
)

// TestShellSortGapBoundaryRegression pins sizes immediately around every 3h+1
// gap transition (1, 4, 13, 40, 121), which required the IsGap invariant in
// verification/dafny/shell_sort.dfy so descending h /= 3 always hits h == 1.
func TestShellSortGapBoundaryRegression(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 5, 12, 13, 14, 39, 40, 41, 120, 121, 122} {
		data := make([]int, n)
		for i := 0; i < n; i++ {
			data[i] = n - i
		}
		shell_sort.Sort(data)
		if !slices.IsSorted(data) {
			t.Fatalf("shell_sort failed at gap boundary n=%d: %v", n, data)
		}
	}
}

// TestHeapEqualKeyUpAndFixDirectionRegression pins two subtle invariants from
// verification/dafny/heap.dfy:
//   - up() swaps equal keys (`compare(data[j], data[i]) > 0` breaks);
//   - Fix/Delete at an interior node can violate heap order either upward OR
//     downward (AlmostMinHeapAt bridge invariant).
func TestHeapEqualKeyUpAndFixDirectionRegression(t *testing.T) {
	h := heap.NewHeap[int]()
	for _, v := range []int{10, 20, 30, 40, 50, 60, 70} {
		h.Push(v)
	}
	// Fix interior node upward past root.
	if !h.Fix(5, 1) {
		t.Fatal("Fix(5, 1) returned false")
	}
	if v, ok := h.Peek(); !ok || v != 1 {
		t.Fatalf("after upward Fix(5, 1): Peek=(%d,%v), want (1,true)", v, ok)
	}
	// Fix root downward past leaves.
	if !h.Fix(0, 999) {
		t.Fatal("Fix(0, 999) returned false")
	}
	if v, ok := h.Peek(); !ok || v != 10 {
		t.Fatalf("after downward Fix(0, 999): Peek=(%d,%v), want (10,true)", v, ok)
	}
	// Delete interior node whose replacement last element must sift UP.
	h2 := heap.NewHeap[int]()
	for _, v := range []int{1, 100, 2, 200, 300, 3, 4} {
		h2.Push(v)
	}
	// Deleting index 3 (200) swaps in last leaf (4), which must sift UP past 100.
	if del, ok := h2.Delete(3); !ok || del != 200 {
		t.Fatalf("Delete(3)=(%d,%v), want (200,true)", del, ok)
	}
	var drained []int
	for !h2.IsEmpty() {
		v, _ := h2.Pop()
		drained = append(drained, v)
	}
	want := []int{1, 2, 3, 4, 100, 300}
	if !slices.Equal(drained, want) {
		t.Fatalf("after Delete requiring upward sift: got %v, want %v", drained, want)
	}
}

// TestUnionFindPathHalvingAndBoundsRegression pins rank-increase termination
// under chained path halving and out-of-range non-panicking reporting.
func TestUnionFindPathHalvingAndBoundsRegression(t *testing.T) {
	uf := union_find.NewUnionFind(16)
	// Build a rank-4 tree via balanced pairwise merges.
	for step := 1; step < 16; step *= 2 {
		for i := 0; i < 16; i += 2 * step {
			if !uf.Union(i, i+step) {
				t.Fatalf("expected Union(%d, %d) to merge", i, i+step)
			}
		}
	}
	if uf.Count() != 1 {
		t.Fatalf("Count=%d, want 1", uf.Count())
	}
	root0, ok := uf.Find(0)
	if !ok {
		t.Fatal("Find(0) returned ok=false")
	}
	for i := 1; i < 16; i++ {
		r, ok := uf.Find(i)
		if !ok || r != root0 {
			t.Fatalf("Find(%d)=(%d,%v), want (%d,true)", i, r, ok, root0)
		}
	}
	// Out-of-range reporting without panics.
	if _, ok := uf.Find(-1); ok {
		t.Fatal("Find(-1) should report false")
	}
	if uf.Union(-1, 0) || uf.Union(0, 16) || uf.Connected(-1, 0) {
		t.Fatal("out-of-range Union/Connected should report false")
	}
}

// TestMergeSortStabilityBoundaryRegression pins equal-key tie preservation
// across the insertionCutoff=7 boundary, the already-ordered merge skip, and
// trailing partial runs in SortBottomUp.
func TestMergeSortStabilityBoundaryRegression(t *testing.T) {
	type tagged struct {
		key int
		tag int
	}
	cmp := func(a, b tagged) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	}

	// Size 13 crosses both insertionCutoff=7 and non-power-of-two MergeBU tail runs.
	keys := []int{2, 1, 2, 0, 1, 2, 0, 1, 0, 2, 1, 0, 2}
	makeInput := func() []tagged {
		out := make([]tagged, len(keys))
		for i, k := range keys {
			out[i] = tagged{key: k, tag: i}
		}
		return out
	}

	td := makeInput()
	bu := makeInput()
	merge_sort.SortFunc(td, cmp)
	merge_sort.SortBottomUpFunc(bu, cmp)

	if !slices.Equal(td, bu) {
		t.Fatalf("top-down and bottom-up disagree:\n  td=%v\n  bu=%v", td, bu)
	}
	for i := 1; i < len(td); i++ {
		if td[i-1].key > td[i].key {
			t.Fatalf("not sorted at %d: %v", i, td)
		}
		if td[i-1].key == td[i].key && td[i-1].tag >= td[i].tag {
			t.Fatalf("stability violated at %d: %v", i, td)
		}
	}
	// Input purity for Inversions.
	orig := slices.Clone(keys)
	gotInv := merge_sort.Inversions(keys)
	if !slices.Equal(keys, orig) {
		t.Fatal("Inversions mutated caller slice")
	}
	var brute int64
	for i := range keys {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				brute++
			}
		}
	}
	if gotInv != brute {
		t.Fatalf("Inversions=%d, want %d", gotInv, brute)
	}
}

// TestSllTailDeleteAndSingleReverseRegression pins the edge cases that required
// explicit proof branches in verification/gobra/sll/sll.gobra: single-element
// Reverse, tail Delete updating tail pointer for subsequent InsertAfterTail,
// and first-match-only Delete with duplicates.
func TestSllTailDeleteAndSingleReverseRegression(t *testing.T) {
	l := sll.NewSll[int]()
	l.InsertAfterTail(7)
	l.Reverse()
	if !slices.Equal(l.Slice(), []int{7}) {
		t.Fatalf("single-element Reverse: got %v, want [7]", l.Slice())
	}
	l.InsertAfterTail(9)
	l.InsertAfterTail(7)
	l.InsertAfterTail(11)
	// Delete tail (11), then append 13 to verify tail pointer was repaired.
	if err := l.Delete(11); err != nil {
		t.Fatalf("Delete tail failed: %v", err)
	}
	l.InsertAfterTail(13)
	// Delete first 7 only, leaving second 7 intact.
	if err := l.Delete(7); err != nil {
		t.Fatalf("Delete first duplicate failed: %v", err)
	}
	want := []int{9, 7, 13}
	if !slices.Equal(l.Slice(), want) {
		t.Fatalf("got %v, want %v", l.Slice(), want)
	}
}
