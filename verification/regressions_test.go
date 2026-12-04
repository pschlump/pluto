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
	"errors"
	"slices"
	"testing"

	"github.com/pschlump/pluto/bag"
	"github.com/pschlump/pluto/dll"
	"github.com/pschlump/pluto/dqueue"
	"github.com/pschlump/pluto/evicting_queue"
	"github.com/pschlump/pluto/heap"
	"github.com/pschlump/pluto/merge_sort"
	"github.com/pschlump/pluto/queue"
	"github.com/pschlump/pluto/queue_dll"
	"github.com/pschlump/pluto/quicklist"
	"github.com/pschlump/pluto/shell_sort"
	"github.com/pschlump/pluto/sll"
	"github.com/pschlump/pluto/stack"
	"github.com/pschlump/pluto/stream"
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

// TestEvictingQueueWrapAndFastPathRegression pins capacity-0/1 wraparound,
// two-segment Slice materialization, rotation-independent Equal ignoring
// capacity, and fast-path PushAll (len(values) >= capacity) parity.
func TestEvictingQueueWrapAndFastPathRegression(t *testing.T) {
	q0 := evicting_queue.NewQueue[int](0)
	q0.Push(1)
	q0.PushAll([]int{2, 3})
	if q0.Len() != 0 || q0.RemainingCapacity() != 0 {
		t.Fatalf("cap=0 queue retained elements: len=%d rem=%d", q0.Len(), q0.RemainingCapacity())
	}

	// Build identical logical sequence [4, 5, 6] at two different ring rotations
	// and two different capacities, then assert Equal ignores both rotation and capacity.
	qA := evicting_queue.NewQueue[int](3)
	qA.PushAll([]int{1, 2, 3, 4, 5})
	qA.Pop()
	qA.Push(6) // wrapped ring holding [4, 5, 6] with head != 0

	qB := evicting_queue.NewQueue[int](5)
	qB.PushAll([]int{4, 5, 6}) // unwrapped ring holding [4, 5, 6] with head == 0

	if !slices.Equal(qA.Slice(), []int{4, 5, 6}) || !qA.Equal(qB) || !qB.Equal(qA) {
		t.Fatalf("wrapped vs unwrapped Equal failed: qA=%v qB=%v", qA.Slice(), qB.Slice())
	}
}

// TestLinearContainersDrainAndBidirectionalRegression pins Phase 2 edge cases:
// stack top-down Slice vs backing order, queue full-drain & refill, bag
// insertion-order preservation, queue_dll single-element drain, and dqueue
// alternating PushFront/PopBack + PushBack/PopFront.
func TestLinearContainersDrainAndBidirectionalRegression(t *testing.T) {
	var st stack.Stack[int]
	st.Push(1)
	st.Push(2)
	st.Push(3)
	if !slices.Equal(st.Slice(), []int{3, 2, 1}) {
		t.Fatalf("stack Slice must be top-down: got %v", st.Slice())
	}

	var q queue.Queue[int]
	q.Push(10)
	if v, err := q.Dequeue(); err != nil || v != 10 {
		t.Fatalf("queue Dequeue=%d,%v", v, err)
	}
	q.Enqueue(20)
	if v, err := q.Peek(); err != nil || v != 20 {
		t.Fatalf("queue refill Peek=%d,%v", v, err)
	}

	var b1, b2 bag.Bag[int]
	b1.Add(1)
	b1.Add(2)
	b2.Add(2)
	b2.Add(1)
	if b1.Equal(&b2) || !slices.Equal(b1.Slice(), []int{1, 2}) {
		t.Fatalf("bag must preserve insertion order: b1=%v b2=%v", b1.Slice(), b2.Slice())
	}

	var qd queue_dll.Queue[int]
	qd.Push(1)
	qd.Push(2)
	if err := qd.Pop(); err != nil {
		t.Fatalf("queue_dll Pop: %v", err)
	}
	if v, err := qd.Dequeue(); err != nil || v != 2 || !qd.IsEmpty() {
		t.Fatalf("queue_dll drain mismatch: v=%d err=%v empty=%v", v, err, qd.IsEmpty())
	}
	qd.Enqueue(99)
	if !slices.Equal(qd.Slice(), []int{99}) {
		t.Fatalf("queue_dll refill after drain failed: %v", qd.Slice())
	}

	var dq dqueue.Deque[int]
	dq.PushFront(2)
	dq.PushFront(1)
	dq.PushBack(3)
	if v, err := dq.PopBack(); err != nil || v != 3 {
		t.Fatalf("dqueue PopBack=%d,%v, want 3", v, err)
	}
	if v, err := dq.PopFront(); err != nil || v != 1 {
		t.Fatalf("dqueue PopFront=%d,%v, want 1", v, err)
	}
	if v, err := dq.PopBack(); err != nil || v != 2 || !dq.IsEmpty() {
		t.Fatalf("dqueue final PopBack=%d,%v empty=%v", v, err, dq.IsEmpty())
	}
}

// TestPhase3DllQuickListStreamRegressions pins Phase 3 boundary witnesses:
//   - dll Trim/TrimTail + ReverseSearch last-match + in-place Reverse;
//   - quicklist fill=1 split, cascading merge after DeleteRange, and LTRIM;
//   - stream 0-0 rejection, PEL survival across Delete/TrimMaxLen, and
//     AutoClaim reporting deletedIDs.
func TestPhase3DllQuickListStreamRegressions(t *testing.T) {
	// dll: ReverseSearch finds last occurrence; TrimTail + Reverse preserves links.
	d := dll.NewDll[int]()
	for _, v := range []int{1, 2, 1, 3, 2} {
		d.AppendAtTail(v)
	}
	if _, pos := d.ReverseSearch(1); pos != 2 {
		t.Fatalf("dll ReverseSearch(1) pos=%d, want 2", pos)
	}
	if err := d.TrimTail(3); err != nil {
		t.Fatalf("dll TrimTail(3): %v", err)
	}
	d.Reverse()
	if !slices.Equal(d.Slice(), []int{2, 3, 1}) {
		t.Fatalf("dll after TrimTail(3)+Reverse: got %v, want [2 3 1]", d.Slice())
	}

	// quicklist: fill=1 split + multi-segment DeleteRange + LTRIM.
	q := quicklist.NewQuickList(quicklist.WithSegmentFill[int](1))
	for i := 0; i < 6; i++ {
		q.PushTail(i)
	}
	if !q.InsertBefore(3, 99) {
		t.Fatal("quicklist fill=1 InsertBefore failed")
	}
	if removed := q.DeleteRange(2, 4); removed != 3 {
		t.Fatalf("quicklist DeleteRange(2,4)=%d, want 3", removed)
	}
	q.Trim(-3, -1)
	if !slices.Equal(q.Slice(), []int{1, 4, 5}) {
		t.Fatalf("quicklist after DeleteRange+Trim: got %v, want [1 4 5]", q.Slice())
	}

	// stream: 0-0 rejected, Delete leaves PEL intact, AutoClaim reports deletedIDs.
	var st stream.Stream
	if _, err := st.Add(stream.MinID, nil); !errors.Is(err, stream.ErrIDTooSmall) {
		t.Fatalf("stream Add(0-0) err=%v, want ErrIDTooSmall", err)
	}
	id1, err := st.Add(stream.ID{Ms: 10, Seq: stream.AutoSeq}, [][2]string{{"k", "v1"}})
	if err != nil {
		t.Fatalf("stream Add 1: %v", err)
	}
	id2, err := st.Add(stream.ID{Ms: 10, Seq: stream.AutoSeq}, [][2]string{{"k", "v2"}})
	if err != nil {
		t.Fatalf("stream Add 2: %v", err)
	}
	if err := st.CreateGroup("g", stream.MinID); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	got := st.ReadGroup("g", "c1", stream.MinID, 0)
	if len(got) != 2 || got[0].ID != id1 || got[1].ID != id2 {
		t.Fatalf("ReadGroup delivered %v", got)
	}
	// Delete id1 from stream — PEL must keep id1 until AutoClaim drops and reports it.
	if !st.Delete(id1) {
		t.Fatal("Delete(id1) returned false")
	}
	if st.LastID() != id2 {
		t.Fatalf("LastID regressed after Delete: %v", st.LastID())
	}
	claimed, _, deleted := st.AutoClaim("g", "c2", 0, stream.MinID, 0)
	if len(claimed) != 1 || claimed[0].ID != id2 || len(deleted) != 1 || deleted[0] != id1 {
		t.Fatalf("AutoClaim mismatch: claimed=%v deleted=%v", claimed, deleted)
	}
}
