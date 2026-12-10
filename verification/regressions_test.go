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
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pschlump/pluto/bag"
	"github.com/pschlump/pluto/binary_search_st"
	"github.com/pschlump/pluto/binomial_queue"
	"github.com/pschlump/pluto/dll"
	"github.com/pschlump/pluto/dqueue"
	"github.com/pschlump/pluto/evicting_queue"
	"github.com/pschlump/pluto/fenwick_tree"
	"github.com/pschlump/pluto/fib_heap"
	"github.com/pschlump/pluto/heap"
	"github.com/pschlump/pluto/heap_sort"
	"github.com/pschlump/pluto/index_pq"
	"github.com/pschlump/pluto/merge_sort"
	"github.com/pschlump/pluto/min_max_pq"
	"github.com/pschlump/pluto/multiway_merge"
	"github.com/pschlump/pluto/multiway_pq"
	"github.com/pschlump/pluto/ordering"
	"github.com/pschlump/pluto/priority_queue"
	"github.com/pschlump/pluto/queue"
	"github.com/pschlump/pluto/queue_dll"
	"github.com/pschlump/pluto/quick_sort"
	"github.com/pschlump/pluto/quicklist"
	"github.com/pschlump/pluto/range_map"
	"github.com/pschlump/pluto/range_set"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/segment_tree"
	"github.com/pschlump/pluto/shell_sort"
	"github.com/pschlump/pluto/sll"
	"github.com/pschlump/pluto/sparse_vector"
	"github.com/pschlump/pluto/stable_pq"
	"github.com/pschlump/pluto/stack"
	"github.com/pschlump/pluto/stream"
	"github.com/pschlump/pluto/string_sort"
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

// TestPhase4SortingAndOrderingRegressions pins Phase 4 boundary witnesses:
//   - quick_sort at the insertionSortCutoff=12 boundary and on all-equal keys;
//   - heap_sort empty drains and mixed Insert/InsertArray reuse;
//   - multiway_merge stream-order stability on ties and the empty-stream cases;
//   - string_sort at insertCutoff=15, the prefix rule, and LSD's two panics;
//   - ordering LeastOf/GreatestOf at k = 0, k = n, and k > n.
func TestPhase4SortingAndOrderingRegressions(t *testing.T) {
	// quick_sort: sizes straddling the cutoff 12, all-equal, organ-pipe.
	for _, n := range []int{0, 1, 11, 12, 13, 23, 24, 25} {
		for _, shape := range []string{"equal", "sorted", "rev", "organ"} {
			a := make([]int, n)
			for i := range a {
				switch shape {
				case "equal":
					a[i] = 7
				case "sorted":
					a[i] = i
				case "rev":
					a[i] = n - i
				default:
					if i < n/2 {
						a[i] = i
					} else {
						a[i] = n - i
					}
				}
			}
			quick_sort.Sort(a)
			if !slices.IsSorted(a) {
				t.Fatalf("quick_sort n=%d shape=%s not sorted: %v", n, shape, a)
			}
		}
	}

	// heap_sort: empty drain, reuse after drain, mixed Insert + InsertArray.
	hs := heap_sort.NewHeapSort[int]()
	if out := hs.Sort(); len(out) != 0 {
		t.Fatalf("empty Sort = %v, want []", out)
	}
	hs.Insert(5)
	hs.InsertArray([]int{3, 9})
	hs.Insert(1)
	if got := hs.Sort(); !slices.Equal(got, []int{1, 3, 5, 9}) {
		t.Fatalf("mixed insert Sort = %v", got)
	}
	if !hs.IsEmpty() {
		t.Fatal("sorter not empty after Sort")
	}
	hs.InsertArray([]int{2, 1})
	if got := hs.SortDown(); !slices.Equal(got, []int{2, 1}) {
		t.Fatalf("reused SortDown = %v", got)
	}

	// multiway_merge: stream-order stability on ties, nil/empty streams.
	type pair struct{ key, tag int }
	cmp := func(a, b pair) int { return a.key - b.key }
	got := multiway_merge.MergeKFunc(cmp,
		[]pair{{1, 0}, {1, 1}, {3, 2}},
		nil,
		[]pair{{1, 10}, {2, 11}},
		[]pair{},
	)
	want := []pair{{1, 0}, {1, 1}, {1, 10}, {2, 11}, {3, 2}}
	if !slices.Equal(got, want) {
		t.Fatalf("MergeKFunc stability: got %v, want %v", got, want)
	}
	if out := multiway_merge.MergeK[int](); out == nil || len(out) != 0 {
		t.Fatalf("MergeK() = %#v, want empty non-nil", out)
	}

	// string_sort: at/beyond insertCutoff=15, prefix sorts first, binary-safe.
	keys := make([]string, 0, 20)
	for i := 0; i < 18; i++ { // 18 > 15 forces the recursive paths
		keys = append(keys, string([]byte{'a', byte('a' + i%3)})+string(rune('a'+i%4)))
	}
	keys = append(keys, "a", "a", "ab", "", "\x00\xff", "\xff\x00")
	for _, mode := range []string{"msd", "q3"} {
		a := slices.Clone(keys)
		if mode == "msd" {
			string_sort.MSDSort(a)
		} else {
			string_sort.Quick3String(a)
		}
		if !slices.IsSorted(a) {
			t.Fatalf("%s not byte-sorted: %q", mode, a)
		}
	}
	if a := slices.Clone(keys); !slices.Equal(func() []string {
		string_sort.MSDSort(a)
		return a
	}(), func() []string {
		b := slices.Clone(keys)
		string_sort.Quick3String(b)
		return b
	}()) {
		t.Fatal("MSDSort and Quick3String disagree on output permutation (both should match Go byte order)")
	}

	// LSD: the two documented panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("LSDSort(w = -1) should panic")
			}
		}()
		string_sort.LSDSort([]string{"ab"}, -1)
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("LSDSort with a key shorter than w should panic")
			}
		}()
		string_sort.LSDSort([]string{"a", "abc"}, 2)
	}()
	w2 := []string{"bb", "aa", "\x00\x01", "\xff\xff"}
	string_sort.LSDSort(w2, 2)
	if !slices.IsSorted(w2) {
		t.Fatalf("LSDSort w=2 not sorted: %q", w2)
	}

	// ordering: LeastOf/GreatestOf at k = 0, k = n, k > n.
	nat := ordering.Natural[int]()
	vals := []int{5, 1, 4, 1, 3}
	if got := nat.LeastOf(slices.Values(vals), 0); len(got) != 0 {
		t.Fatalf("LeastOf k=0 = %v", got)
	}
	if got := nat.LeastOf(slices.Values(vals), 2); !slices.Equal(got, []int{1, 1}) {
		t.Fatalf("LeastOf k=2 = %v", got)
	}
	if got := nat.GreatestOf(slices.Values(vals), 99); !slices.Equal(got, []int{5, 4, 3, 1, 1}) {
		t.Fatalf("GreatestOf k>n = %v", got)
	}
	if nat.IsStrictlyOrdered(slices.Values([]int{1, 2, 3})) != true || nat.IsStrictlyOrdered(slices.Values([]int{1, 1})) {
		t.Fatal("IsStrictlyOrdered wrong")
	}
}

// TestMultiwayMergeGo2leanWitness pins the exact input go2lean reported as a
// counterexample to stream-order stability (Phase 4). It reproduces only in
// go2lean's model, where index_pq.compare is an unmodeled call; on real Go the
// merge is stable. If this test ever fails, the model finding has become real.
//
// The comparator MUST be written with < / > and never as a.key - b.key: the
// witness contains MinInt64 beside MaxInt64, and a subtracting comparator
// overflows and reports the inputs as unsorted (violating MergeKFunc's
// documented precondition).
func TestMultiwayMergeGo2leanWitness(t *testing.T) {
	type pair struct{ key, tag int }
	cmp := func(a, b pair) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	}
	a := []int{1062147688336549073, 2541104282491002651, 5394047589315793651, 8797659533360908600, 5854565966045740104, 8373095959049215512, 2}
	b := []int{1, 2, 9223372036854775807, -1, 615732988165054429, 1357900131827847936, -9223372036854775808, -9223372036854775807}

	sa := slices.Clone(a)
	sb := slices.Clone(b)
	slices.Sort(sa)
	slices.Sort(sb)
	pa := make([]pair, len(sa))
	pb := make([]pair, len(sb))
	for i, v := range sa {
		pa[i] = pair{v, i}
	}
	for i, v := range sb {
		pb[i] = pair{v, len(sa) + i}
	}
	merged := multiway_merge.MergeKFunc(cmp, pa, pb)
	if len(merged) != len(pa)+len(pb) {
		t.Fatalf("merged length %d, want %d", len(merged), len(pa)+len(pb))
	}
	for i := 1; i < len(merged); i++ {
		if merged[i-1].key > merged[i].key {
			t.Fatalf("not sorted at %d: %v", i, merged)
		}
		if merged[i-1].key == merged[i].key && merged[i-1].tag >= merged[i].tag {
			t.Fatalf("stability violated at %d (equal keys out of stream order): %v", i, merged)
		}
	}
}

// TestPhase5PriorityQueueRegressions pins Phase 5 boundary witnesses:
//   - priority_queue non-destructive sorted All() and out-of-range UpdatePriority/Delete;
//   - multiway_pq d < 2 panic, d ∈ {2,3,4,8} AppendHeap+Heapify bottom-up rebuild;
//   - stable_pq monotonic FIFO stamp surviving Truncate;
//   - min_max_pq child-vs-grandchild tie during trickleDownMin and bounded equal-to-max discard;
//   - index_pq duplicate Insert replacement, out-of-range/absent Change/Delete, non-destructive All.
func TestPhase5PriorityQueueRegressions(t *testing.T) {
	// priority_queue: All is genuinely sorted and non-destructive.
	pq := priority_queue.NewPriorityQueue[int]()
	for _, v := range []int{9, 1, 5, 1, 3} {
		pq.Insert(v)
	}
	var drained []int
	for v := range pq.All() {
		drained = append(drained, v)
	}
	if !slices.Equal(drained, []int{1, 1, 3, 5, 9}) || pq.Len() != 5 {
		t.Fatalf("priority_queue All=%v len=%d", drained, pq.Len())
	}
	if pq.UpdatePriority(-1, 0) || pq.UpdatePriority(5, 0) {
		t.Fatal("priority_queue out-of-range UpdatePriority should report false")
	}
	if _, ok := pq.Delete(5); ok {
		t.Fatal("priority_queue out-of-range Delete should report false")
	}

	// multiway_pq: d < 2 panics; AppendHeap + Heapify restores d-ary heap.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("multiway_pq.NewDHeap(1) should panic")
			}
		}()
		_ = multiway_pq.NewDHeap[int](1)
	}()
	for _, d := range []int{2, 3, 4, 8} {
		h := multiway_pq.NewDHeap[int](d)
		h.AppendHeap([]int{7, 2, 9, 1, 5, 2, 8, 0, 4})
		for i := (h.Len() - 2) / h.D(); i >= 0; i-- {
			h.Heapify(h.Len(), i)
		}
		var out []int
		for !h.IsEmpty() {
			v, _ := h.Pop()
			out = append(out, v)
		}
		if !slices.Equal(out, []int{0, 1, 2, 2, 4, 5, 7, 8, 9}) {
			t.Fatalf("multiway_pq(d=%d) Heapify drain=%v", d, out)
		}
	}

	// stable_pq: FIFO stability survives Truncate.
	type tagItem struct{ key, tag int }
	cmpKey := func(a, b tagItem) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	}
	spq := stable_pq.NewStablePQFunc(cmpKey)
	spq.Insert(tagItem{1, 1})
	spq.Insert(tagItem{1, 2})
	spq.Truncate()
	for i := 3; i <= 8; i++ {
		spq.Insert(tagItem{key: i % 2, tag: i})
	}
	var tags []int
	for !spq.IsEmpty() {
		it, _ := spq.Pop()
		tags = append(tags, it.tag)
	}
	// key 0 tags: 4, 6, 8; key 1 tags: 3, 5, 7.
	if !slices.Equal(tags, []int{4, 6, 8, 3, 5, 7}) {
		t.Fatalf("stable_pq post-Truncate FIFO order=%v, want [4 6 8 3 5 7]", tags)
	}

	// min_max_pq: child/grandchild equal-value tie during trickleDownMin, and
	// bounded queue discarding incoming value >= current maximum.
	mm := min_max_pq.NewMinMaxPriorityQueue[int]()
	for _, v := range []int{1, 5, 20, 5, 10} {
		mm.Push(v)
	}
	var asc []int
	for !mm.IsEmpty() {
		v, _ := mm.PopMin()
		asc = append(asc, v)
	}
	if !slices.Equal(asc, []int{1, 5, 5, 10, 20}) {
		t.Fatalf("min_max_pq child/grandchild tie drain=%v", asc)
	}
	bm := min_max_pq.NewBoundedMinMaxPriorityQueue[int](3)
	for _, v := range []int{10, 2, 7, 10, 1, 9, 3} {
		bm.Push(v)
	}
	if bm.Len() != 3 {
		t.Fatalf("bounded min_max_pq len=%d, want 3", bm.Len())
	}
	var kept []int
	for !bm.IsEmpty() {
		v, _ := bm.PopMin()
		kept = append(kept, v)
	}
	if !slices.Equal(kept, []int{1, 2, 3}) {
		t.Fatalf("bounded min_max_pq kept=%v, want [1 2 3]", kept)
	}

	// index_pq: duplicate Insert replaces value, Change/Delete out-of-range safe, All non-destructive.
	ipq := index_pq.NewIndexPQ[int](4)
	if !ipq.Insert(2, 30) || !ipq.Insert(0, 10) || !ipq.Insert(2, 5) {
		t.Fatal("index_pq Insert failed")
	}
	if ipq.Len() != 2 {
		t.Fatalf("index_pq len=%d after replace, want 2", ipq.Len())
	}
	if k, v, ok := ipq.Peek(); !ok || k != 2 || v != 5 {
		t.Fatalf("index_pq Peek=(%d,%d,%v), want (2,5,true)", k, v, ok)
	}
	if ipq.Change(1, 99) || ipq.Change(-1, 99) || ipq.Delete(1) {
		t.Fatal("index_pq absent/out-of-range Change/Delete should return false")
	}
	var ks, vs []int
	for k, v := range ipq.All() {
		ks = append(ks, k)
		vs = append(vs, v)
	}
	if !slices.Equal(ks, []int{2, 0}) || !slices.Equal(vs, []int{5, 10}) || ipq.Len() != 2 {
		t.Fatalf("index_pq All=(%v,%v) len=%d", ks, vs, ipq.Len())
	}
}

// TestMinMaxPQGo2leanWitnesses replays every seed-42 counterexample go2lean
// reported for min_max_pq_int (Phase 5). Each reproduces only in go2lean's
// model because bestDescendant uses a closure mutating local variables and is
// modeled as havoc. On real Go all six witnesses succeed without panicking and
// satisfy exact sorted/bounded specs. If this test ever fails, a finding has
// become real.
func TestMinMaxPQGo2leanWitnesses(t *testing.T) {
	witnesses := [][]int{
		{3, 15, 0, 16},
		{3, -4, 7, 6, 6},
		{-6, 5, 3, -4, -7, 3, 3},
		{1062147688336549073, 2541104282491002651, 5394047589315793651, 8797659533360908600, 5854565966045740104, 8373095959049215512, 2},
		{1, 6, 7},
	}
	for wi, xs := range witnesses {
		wantAsc := slices.Clone(xs)
		slices.Sort(wantAsc)
		wantDesc := slices.Clone(wantAsc)
		slices.Reverse(wantDesc)

		// DrainMin
		qMin := min_max_pq.NewMinMaxPriorityQueue[int]()
		for _, v := range xs {
			qMin.Push(v)
		}
		var gotMin []int
		for !qMin.IsEmpty() {
			v, ok := qMin.PopMin()
			if !ok {
				t.Fatalf("witness %d PopMin ok=false", wi)
			}
			gotMin = append(gotMin, v)
		}
		if !slices.Equal(gotMin, wantAsc) {
			t.Fatalf("witness %d DrainMin=%v, want %v", wi, gotMin, wantAsc)
		}

		// DrainMax
		qMax := min_max_pq.NewMinMaxPriorityQueue[int]()
		for _, v := range xs {
			qMax.Push(v)
		}
		var gotMax []int
		for !qMax.IsEmpty() {
			v, ok := qMax.PopMax()
			if !ok {
				t.Fatalf("witness %d PopMax ok=false", wi)
			}
			gotMax = append(gotMax, v)
		}
		if !slices.Equal(gotMax, wantDesc) {
			t.Fatalf("witness %d DrainMax=%v, want %v", wi, gotMax, wantDesc)
		}

		// BoundedKeepLeast3
		qB := min_max_pq.NewBoundedMinMaxPriorityQueue[int](3)
		for _, v := range xs {
			qB.Push(v)
			if qB.Len() > 3 {
				t.Fatalf("witness %d bounded len=%d > 3", wi, qB.Len())
			}
		}
		var gotB []int
		for !qB.IsEmpty() {
			v, _ := qB.PopMin()
			gotB = append(gotB, v)
		}
		wantB := wantAsc
		if len(wantB) > 3 {
			wantB = wantB[:3]
		}
		if !slices.Equal(gotB, wantB) {
			t.Fatalf("witness %d BoundedKeepLeast3=%v, want %v", wi, gotB, wantB)
		}
	}
}

// TestPhase6MergeableHeapsRegressions pins Phase 6 boundary witnesses:
//   - binomial_queue: Merge empties the absorbed queue and leaves it usable,
//     self-merge and merging an empty queue are no-ops, the 3,1,2 forest
//     shape, and the three-situation panic contract;
//   - fib_heap: DecreaseKey refuses a non-decrease, Change in the increase
//     direction, Delete of an interior node, ties, the non-destructive All,
//     and the four-situation panic contract.
func TestPhase6MergeableHeapsRegressions(t *testing.T) {
	// binomial_queue: 3,1,2 inserts -> forest [B0:2, B1:(1 [3])] (package notes).
	q := binomial_queue.NewBinomialQueue[int]()
	for _, v := range []int{3, 1, 2} {
		q.Insert(v)
	}
	if got := q.Slice(); !slices.Equal(got, []int{2, 1, 3}) {
		t.Fatalf("binomial_queue 3,1,2 internal order: got %v, want [2 1 3]", got)
	}

	// Merge into an EMPTY receiver, then self-merge, then merge of an empty other.
	main := binomial_queue.NewBinomialQueue[int]()
	other := binomial_queue.NewBinomialQueue[int]()
	for _, v := range []int{5, 5, 0} {
		other.Insert(v)
	}
	before := other.Slice()
	main.Merge(other)
	if other.Len() != 0 || main.Len() != 3 || !slices.Equal(main.Slice(), before) {
		t.Fatalf("Merge into empty: other.Len=%d main.Len=%d main=%v before=%v", other.Len(), main.Len(), main.Slice(), before)
	}
	other.Insert(7) // the absorbed queue is still usable
	if other.Len() != 1 {
		t.Fatalf("absorbed queue not reusable: Len=%d", other.Len())
	}
	selfBefore := main.Slice()
	main.Merge(main) // self-merge is a documented no-op
	if main.Len() != 3 || !slices.Equal(main.Slice(), selfBefore) {
		t.Fatalf("self-merge changed the queue: Len=%d order=%v", main.Len(), main.Slice())
	}
	empty := binomial_queue.NewBinomialQueue[int]()
	main.Merge(empty) // merging an empty queue is a no-op
	if main.Len() != 3 || !slices.Equal(main.Slice(), selfBefore) {
		t.Fatalf("merging an empty queue changed the queue: Len=%d order=%v", main.Len(), main.Slice())
	}
	main.Merge(other)
	var drained []int
	for {
		v, ok := main.DeleteMin()
		if !ok {
			break
		}
		drained = append(drained, v)
	}
	if !slices.Equal(drained, []int{0, 5, 5, 7}) || main.Len() != 0 {
		t.Fatalf("merged drain: got %v, want [0 5 5 7]", drained)
	}

	// binomial_queue panic contract: exactly three situations.
	mustPanic(t, "NewBinomialQueueFunc(nil)", func() {
		binomial_queue.NewBinomialQueueFunc[int](nil)
	})
	mustPanic(t, "Insert on a nil queue", func() {
		var nilQ *binomial_queue.BinomialQueue[int]
		nilQ.Insert(1)
	})
	mustPanic(t, "Insert on a zero-value queue", func() {
		var zero binomial_queue.BinomialQueue[int]
		zero.Insert(1)
	})
	mustPanic(t, "Merge on a nil receiver with a non-empty other", func() {
		var nilQ *binomial_queue.BinomialQueue[int]
		nonEmpty := binomial_queue.NewBinomialQueue[int]()
		nonEmpty.Insert(1)
		nilQ.Merge(nonEmpty)
	})
	// Everything else tolerates nil and the zero value as an empty queue.
	var nilQ *binomial_queue.BinomialQueue[int]
	var zero binomial_queue.BinomialQueue[int]
	emptyOther := binomial_queue.NewBinomialQueue[int]()
	nilQ.Merge(emptyOther) // nil receiver with an EMPTY other: no-op, no panic
	if nilQ.Len() != 0 || zero.Length() != 0 || !nilQ.IsEmpty() || !zero.IsEmpty() {
		t.Fatal("nil/zero-value binomial queue is not empty")
	}
	if _, ok := nilQ.FindMin(); ok {
		t.Fatal("nil binomial queue FindMin reported found")
	}
	if _, ok := zero.Peek(); ok {
		t.Fatal("zero-value binomial queue Peek reported found")
	}
	if _, ok := nilQ.DeleteMin(); ok {
		t.Fatal("nil binomial queue DeleteMin reported found")
	}
	if s := nilQ.Slice(); len(s) != 0 {
		t.Fatalf("nil binomial queue Slice=%v, want empty", s)
	}
	nilQ.Truncate()
	zero.Truncate()

	// fib_heap: DecreaseKey refuses a non-decrease and changes nothing.
	fh := fib_heap.NewIndexFibonacciPQ[int](6)
	for i, v := range []int{40, 10, 30, 10, 20, 50} {
		if !fh.Insert(i, v) {
			t.Fatalf("fib_heap Insert(%d, %d) returned false", i, v)
		}
	}
	if fh.DecreaseKey(0, 40) || fh.DecreaseKey(0, 41) {
		t.Fatal("fib_heap DecreaseKey accepted a non-decrease")
	}
	if v, ok := fh.Value(0); !ok || v != 40 {
		t.Fatalf("refused DecreaseKey changed the value: (%d, %v)", v, ok)
	}
	if !fh.DecreaseKey(0, 39) {
		t.Fatal("fib_heap DecreaseKey refused a strict decrease")
	}

	// Change in the increase direction: extract + re-insert (changeNode).
	if !fh.Change(5, 5) || !fh.Change(5, 60) {
		t.Fatal("fib_heap Change returned false for a present index")
	}
	if v, ok := fh.Value(5); !ok || v != 60 {
		t.Fatalf("increase Change: Value(5)=(%d, %v), want (60, true)", v, ok)
	}

	// Delete an interior node; the removed index is gone for good.
	if !fh.Delete(2) || fh.Contains(2) || fh.Len() != 5 {
		t.Fatalf("fib_heap Delete: Contains(2)=%v Len=%d", fh.Contains(2), fh.Len())
	}
	if fh.Delete(2) || fh.Delete(-1) || fh.Delete(6) || fh.Change(2, 1) || fh.DecreaseKey(2, 0) {
		t.Fatal("fib_heap absent/out-of-range Change/Delete/DecreaseKey returned true")
	}
	if _, ok := fh.Value(2); ok {
		t.Fatal("fib_heap Value reports a deleted index")
	}

	// Pop yields non-decreasing values; a tie may return either index.
	fh.Truncate()
	for i, v := range []int{7, 3, 3, 9, 3} {
		fh.Insert(i, v)
	}
	var vals []int
	seen := map[int]bool{}
	for {
		k, v, ok := fh.Pop()
		if !ok {
			break
		}
		if seen[k] || v != []int{7, 3, 3, 9, 3}[k] {
			t.Fatalf("fib_heap Pop repeated or mis-valued index (%d, %d)", k, v)
		}
		seen[k] = true
		vals = append(vals, v)
	}
	if !slices.Equal(vals, []int{3, 3, 3, 7, 9}) || fh.Len() != 0 {
		t.Fatalf("fib_heap drain: got %v, want [3 3 3 7 9]", vals)
	}

	// All is non-destructive and yields every present index exactly once.
	fh.Truncate()
	for i, v := range []int{4, 1, 4, 1} {
		fh.Insert(i, v)
	}
	got := map[int]int{}
	for k, v := range fh.All() {
		if _, dup := got[k]; dup {
			t.Fatalf("fib_heap All yielded index %d twice", k)
		}
		got[k] = v
	}
	if fh.Len() != 4 || len(got) != 4 || got[1] != 1 || got[3] != 1 || got[0] != 4 || got[2] != 4 {
		t.Fatalf("fib_heap All: got %v, Len=%d", got, fh.Len())
	}

	// fib_heap panic contract: exactly four situations.
	mustPanic(t, "NewIndexFibonacciPQFunc(n, nil)", func() {
		fib_heap.NewIndexFibonacciPQFunc[int](4, nil)
	})
	mustPanic(t, "NewIndexFibonacciPQ(n < 1)", func() {
		fib_heap.NewIndexFibonacciPQ[int](0)
	})
	mustPanic(t, "Insert on a nil fib_heap", func() {
		var nilF *fib_heap.IndexFibonacciPQ[int]
		nilF.Insert(0, 1)
	})
	mustPanic(t, "Change on a zero-value fib_heap", func() {
		var zeroF fib_heap.IndexFibonacciPQ[int]
		zeroF.Change(0, 1)
	})
	// Everything else tolerates nil and the zero value as an empty queue.
	var nilF *fib_heap.IndexFibonacciPQ[int]
	var zeroF fib_heap.IndexFibonacciPQ[int]
	if nilF.Len() != 0 || !nilF.IsEmpty() || !zeroF.IsEmpty() || nilF.Contains(0) || zeroF.Contains(0) {
		t.Fatal("nil/zero-value fib_heap is not an empty queue")
	}
	if _, _, ok := nilF.Peek(); ok {
		t.Fatal("nil fib_heap Peek reported found")
	}
	if _, _, ok := nilF.Pop(); ok {
		t.Fatal("nil fib_heap Pop reported found")
	}
	if _, ok := nilF.Value(0); ok {
		t.Fatal("nil fib_heap Value reported found")
	}
	// Insert on a nil queue is one of the four documented panics (asserted above);
	// Delete and DecreaseKey tolerate it.
	if nilF.Delete(0) || nilF.DecreaseKey(0, -1) {
		t.Fatal("nil fib_heap accepted Delete/DecreaseKey")
	}
	nilF.Truncate()
	zeroF.Truncate()
}

// mustPanic fails the test if fn returns without panicking.
func mustPanic(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s should panic", what)
		}
	}()
	fn()
}

// TestFibHeapGo2leanWrapperWitness pins the exact input go2lean reported as a
// counterexample against the FIRST version of the Phase 6 wrapper
// go2lean/fib_heap_int.DecreaseDrain (seed 42, trial 6).  That wrapper
// decreased the LAST index by 100 and asserted it had become the minimum.
// For these values that is false — index 7 starts at 5651580146832650320,
// so even after subtracting 100 it is nowhere near the minimum at index 2 —
// so the counterexample was REAL for the wrapper's wrong assumption and the
// library was right.  The wrapper was fixed to decrease strictly below the
// smallest value.  This test pins the true behaviour on the witness: if it
// ever fails, the library has changed.
func TestFibHeapGo2leanWrapperWitness(t *testing.T) {
	xs := []int{100, 2, -8546187997773866486, -3293324143406558378, 6270807021708491174, -6124911535855999828, -2, 5651580146832650320}
	q := fib_heap.NewIndexFibonacciPQ[int](len(xs))
	for i, v := range xs {
		q.Insert(i, v)
	}

	// The wrapper's original step: a decrease that does NOT reach the minimum.
	if !q.DecreaseKey(7, xs[7]-100) {
		t.Fatal("DecreaseKey(7, xs[7]-100) returned false")
	}
	if k, v, ok := q.Peek(); !ok || k != 2 || v != xs[2] {
		t.Fatalf("after decreasing index 7 by 100: Peek=(%d, %d, %v), want index 2 (the true minimum)", k, v, ok)
	}

	// The corrected step: decrease strictly below every value in the queue.
	if !q.DecreaseKey(7, xs[2]-1) {
		t.Fatal("DecreaseKey(7, min-1) returned false")
	}
	if k, v, ok := q.Peek(); !ok || k != 7 || v != xs[2]-1 {
		t.Fatalf("after decreasing index 7 below the minimum: Peek=(%d, %d, %v), want (7, %d, true)", k, v, ok, xs[2]-1)
	}
	// Change back in the increase direction, then drain: every index exactly once, sorted.
	if !q.Change(7, xs[7]) {
		t.Fatal("Change(7, xs[7]) returned false")
	}
	want := slices.Clone(xs)
	slices.Sort(want)
	var got []int
	for {
		k, v, ok := q.Pop()
		if !ok {
			break
		}
		if v != xs[k] {
			t.Fatalf("Pop returned (%d, %d) but index %d holds %d", k, v, k, xs[k])
		}
		got = append(got, v)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("witness drain: got %v, want %v", got, want)
	}
}

// formatRangeInt prints an int range as its bounds read: [3,7), (3,7],
// (-inf,7], [3,+inf), (-inf,+inf).
func formatRangeInt(r ranges.Range[int]) string {
	var b strings.Builder
	lower, lowerBound, hasLower := r.LowerBound()
	upper, upperBound, hasUpper := r.UpperBound()
	if hasLower {
		if lowerBound == ranges.OpenBound {
			b.WriteString("(")
		} else {
			b.WriteString("[")
		}
		b.WriteString(strconv.Itoa(lower))
	} else {
		b.WriteString("(-inf")
	}
	b.WriteString(",")
	if hasUpper {
		b.WriteString(strconv.Itoa(upper))
		if upperBound == ranges.OpenBound {
			b.WriteString(")")
		} else {
			b.WriteString("]")
		}
	} else {
		b.WriteString("+inf)")
	}
	return b.String()
}

// formatEntries prints a range map's entries as "[0,5):1,[5,10]:2", in order.
func formatEntries(m *range_map.RangeMap[int, int]) string {
	parts := make([]string, 0, m.Len())
	for _, e := range m.EntriesSlice() {
		parts = append(parts, formatRangeInt(e.Range)+":"+strconv.Itoa(e.Value))
	}
	return strings.Join(parts, ",")
}

// formatSet prints a range set's stored ranges, in order.
func formatSet(s *range_set.RangeSet[int]) string {
	parts := make([]string, 0, s.Len())
	for _, r := range s.Slice() {
		parts = append(parts, formatRangeInt(r))
	}
	return strings.Join(parts, ",")
}

// TestPhase7ArraysRangesAndFenwickRegressions pins Phase 7 boundary
// witnesses — the ones the Dafny models had to state exactly and the ones
// the go2lean oracle work tripped over:
//   - binary_search_st: Rank of a missing key, AtIndex as its inverse for a
//     present one, the closed range of CountRange, and an iterator counting
//     the entry that refuses it;
//   - fenwick_tree, segment_tree, sparse_vector: out-of-range indices report
//     (and what Sum and Query return there), a zero put unmaps a slot;
//   - ranges: [a,a) and (a,b) with b = a+1 are different kinds of "nothing"
//     — the first is IsEmpty, the second only holds no integer; touching
//     open endpoints do not connect; the span includes the gap;
//   - range_set: a range holding no integer is stored and coalesces;
//   - range_map: touching neighbours stay apart, and what Put leaves of an
//     entry at equal endpoints — [a,b] minus (a,b] is [a,a], minus [a,b) is
//     [b,b];
//   - every documented panic of the seven packages, and nil where it is
//     tolerated.
func TestPhase7ArraysRangesAndFenwickRegressions(t *testing.T) {
	// binary_search_st: 3,1,4,1,5 — a duplicate key overwrites.
	st := binary_search_st.NewBinarySearchST[int, int]()
	for _, k := range []int{3, 1, 4, 1, 5} {
		st.Put(k, k*10)
	}
	if st.Len() != 4 {
		t.Fatalf("binary_search_st: duplicate key not overwritten: Len=%d", st.Len())
	}
	if rank, ok := st.Rank(2); ok || rank != 0 {
		t.Fatalf("binary_search_st Rank of a missing key = (%d, %v), want (0, false)", rank, ok)
	}
	rank, ok := st.Rank(4)
	if !ok || rank != 2 {
		t.Fatalf("binary_search_st Rank(4) = (%d, %v), want (2, true)", rank, ok)
	}
	if k, v, ok := st.AtIndex(rank); !ok || k != 4 || v != 40 {
		t.Fatalf("binary_search_st AtIndex(Rank(4)) = (%d, %d, %v), want (4, 40, true)", k, v, ok)
	}
	if _, _, ok := st.AtIndex(4); ok {
		t.Fatal("binary_search_st AtIndex(Len) reported found")
	}
	for _, c := range []struct{ lo, hi, n int }{{1, 3, 2}, {5, 5, 1}, {4, 2, 0}, {-9, 9, 4}} {
		if got := st.CountRange(c.lo, c.hi); got != c.n {
			t.Fatalf("binary_search_st CountRange(%d, %d) = %d, want %d", c.lo, c.hi, got, c.n)
		}
	}
	if k, _, ok := st.Floor(2); !ok || k != 1 {
		t.Fatalf("binary_search_st Floor(2) = (%d, _, %v), want (1, _, true)", k, ok)
	}
	if k, _, ok := st.Ceil(2); !ok || k != 3 {
		t.Fatalf("binary_search_st Ceil(2) = (%d, _, %v), want (3, _, true)", k, ok)
	}
	if _, _, ok := st.Lower(1); ok {
		t.Fatal("binary_search_st Lower of the minimum reported found")
	}
	if k, _, ok := st.Higher(4); !ok || k != 5 {
		t.Fatalf("binary_search_st Higher(4) = (%d, _, %v), want (5, _, true)", k, ok)
	}
	completed, count := true, 0
	for k, _ := range st.All() {
		count++
		if k > 3 {
			completed = false
			break
		}
	}
	if completed || count != 3 {
		t.Fatalf("binary_search_st All up to key > 3: completed=%v count=%d, want false 3 (1, 3, and the 4 that refuses)", completed, count)
	}
	if deleted := st.DeleteRange(1, 4); deleted != 3 || len(st.Keys()) != 1 || st.Keys()[0] != 5 {
		t.Fatalf("binary_search_st DeleteRange(1, 4): deleted=%d keys=%v, want 3 [5]", deleted, st.Keys())
	}
	mustPanic(t, "NewBinarySearchSTFunc(nil)", func() {
		binary_search_st.NewBinarySearchSTFunc[int, int](nil)
	})
	mustPanic(t, "Put on a nil binary_search_st", func() {
		var s *binary_search_st.BinarySearchST[int, int]
		s.Put(1, 1)
	})
	mustPanic(t, "Put on a zero-value binary_search_st", func() {
		var s binary_search_st.BinarySearchST[int, int]
		s.Put(1, 1)
	})
	var nilST *binary_search_st.BinarySearchST[int, int]
	if nilST.Len() != 0 || !nilST.IsEmpty() || nilST.Contains(1) {
		t.Fatal("nil binary_search_st is not an empty table")
	}
	if _, ok := nilST.Get(1); ok {
		t.Fatal("nil binary_search_st Get reported found")
	}
	if nilST.Delete(1) || nilST.DeleteAtHead() || nilST.DeleteAtTail() {
		t.Fatal("nil binary_search_st reported a deletion")
	}

	// fenwick_tree: 2, -1, 3; Add past the end is refused; Sum past the end is 0.
	ft := fenwick_tree.NewFenwickTreeFrom[int]([]int{2, -1, 3})
	if v, ok := ft.Value(1); !ok || v != -1 {
		t.Fatalf("fenwick_tree Value(1) = (%d, %v), want (-1, true)", v, ok)
	}
	if v, ok := ft.Value(3); ok || v != 0 {
		t.Fatalf("fenwick_tree Value(3) = (%d, %v), want (0, false)", v, ok)
	}
	if ft.Add(3, 1) || ft.Set(-1, 0) {
		t.Fatal("fenwick_tree accepted an out-of-range Add or Set")
	}
	ft.Add(1, 5)
	if s := ft.Sum(1); s != 6 {
		t.Fatalf("fenwick_tree Sum(1) = %d, want 6 (2 + 4)", s)
	}
	if s := ft.Sum(2); s != 9 {
		t.Fatalf("fenwick_tree Sum(2) = %d, want 9", s)
	}
	if s := ft.Sum(3); s != 0 {
		t.Fatalf("fenwick_tree Sum(3) = %d, want 0 (past the end)", s)
	}
	if s := ft.Sum(-1); s != 0 {
		t.Fatalf("fenwick_tree Sum(-1) = %d, want 0", s)
	}
	if v, ok := ft.RangeSum(1, 2); !ok || v != 7 {
		t.Fatalf("fenwick_tree RangeSum(1, 2) = (%d, %v), want (7, true)", v, ok)
	}
	if _, ok := ft.RangeSum(2, 1); ok {
		t.Fatal("fenwick_tree RangeSum with lo > hi reported ok")
	}
	mustPanic(t, "NewFenwickTree(n < 1)", func() { fenwick_tree.NewFenwickTree[int](0) })
	mustPanic(t, "NewFenwickTreeFrom(empty)", func() { fenwick_tree.NewFenwickTreeFrom[int](nil) })
	mustPanic(t, "Add on a nil fenwick_tree", func() {
		var f *fenwick_tree.FenwickTree[int]
		f.Add(0, 1)
	})
	mustPanic(t, "Set on a nil fenwick_tree", func() {
		var f *fenwick_tree.FenwickTree[int]
		f.Set(0, 1)
	})

	// segment_tree: 2, -1, 3 under +; a reversed or out-of-range query reports false.
	sg := segment_tree.NewSegmentTree[int]([]int{2, -1, 3})
	if v, ok := sg.Query(1, 2); !ok || v != 2 {
		t.Fatalf("segment_tree Query(1, 2) = (%d, %v), want (2, true)", v, ok)
	}
	if _, ok := sg.Query(2, 1); ok {
		t.Fatal("segment_tree reversed Query reported ok")
	}
	if _, ok := sg.Query(0, 3); ok {
		t.Fatal("segment_tree Query past the end reported ok")
	}
	sg.Update(1, 4)
	if v, ok := sg.Query(0, 2); !ok || v != 9 {
		t.Fatalf("segment_tree Query(0, 2) after Update = (%d, %v), want (9, true)", v, ok)
	}
	if sg.Update(3, 1) {
		t.Fatal("segment_tree accepted an out-of-range Update")
	}
	mustPanic(t, "NewSegmentTree(empty)", func() { segment_tree.NewSegmentTree[int](nil) })
	mustPanic(t, "NewSegmentTreeFunc(data, nil)", func() {
		segment_tree.NewSegmentTreeFunc[int]([]int{1}, nil, 0)
	})
	mustPanic(t, "Update on a nil segment_tree", func() {
		var s *segment_tree.SegmentTree[int]
		s.Update(0, 1)
	})

	// sparse_vector: a zero put unmaps; every operation of the package.
	sv := sparse_vector.NewSparseVector[int](3)
	sv.Put(1, 5)
	sv.Put(1, 0)
	if sv.NNz() != 0 {
		t.Fatalf("sparse_vector: a zero put did not unmap: NNz=%d", sv.NNz())
	}
	if _, ok := sv.Get(1); ok {
		t.Fatal("sparse_vector Get reported an unmapped slot")
	}
	if sv.Put(3, 1) {
		t.Fatal("sparse_vector Put accepted an out-of-range slot")
	}
	w := sparse_vector.NewSparseVector[int](3)
	w.Put(0, 2)
	sv.Put(0, 3)
	if got := sv.Plus(w).Dense(); !slices.Equal(got, []int{5, 0, 0}) {
		t.Fatalf("sparse_vector Plus = %v, want [5 0 0]", got)
	}
	if got := sv.Dot([]int{1, 1, 1}); got != 3 {
		t.Fatalf("sparse_vector Dot = %d, want 3", got)
	}
	if got := sv.DotSparse(w); got != 6 {
		t.Fatalf("sparse_vector DotSparse = %d, want 6", got)
	}
	if got := sv.Scale(2).Dense(); !slices.Equal(got, []int{6, 0, 0}) {
		t.Fatalf("sparse_vector Scale(2) = %v, want [6 0 0]", got)
	}
	sv.Axpy(3, w)
	if got := sv.Dense(); !slices.Equal(got, []int{9, 0, 0}) {
		t.Fatalf("sparse_vector Axpy(3, w) left %v, want [9 0 0]", got)
	}
	if got := sv.Clone().Dense(); !slices.Equal(got, []int{9, 0, 0}) {
		t.Fatalf("sparse_vector Clone = %v, want [9 0 0]", got)
	}
	// A vector as its own operand: the loop ranges its own map and only ever
	// overwrites or deletes the key it stands on, so v.Axpy(α, v) is (1+α)v —
	// and v.Axpy(-1, v) is the zero vector, every slot unmapped at once.
	self := sparse_vector.NewSparseVector[int](4)
	self.Put(0, 1)
	self.Put(2, 3)
	self.Put(3, -2)
	self.Axpy(2, self)
	if got := self.Dense(); !slices.Equal(got, []int{3, 0, 9, -6}) {
		t.Fatalf("sparse_vector v.Axpy(2, v) left %v, want [3 0 9 -6]", got)
	}
	self.Axpy(-1, self)
	if got := self.Dense(); !slices.Equal(got, []int{0, 0, 0, 0}) || self.NNz() != 0 {
		t.Fatalf("sparse_vector v.Axpy(-1, v) left %v (NNz %d), want the zero vector", got, self.NNz())
	}
	mustPanic(t, "NewSparseVector(d < 1)", func() { sparse_vector.NewSparseVector[int](0) })
	mustPanic(t, "Put on a nil sparse_vector", func() {
		var v *sparse_vector.SparseVector[int]
		v.Put(0, 1)
	})
	mustPanic(t, "Dot with a dense operand of another length", func() {
		sv.Dot([]int{1})
	})
	mustPanic(t, "DotSparse with an operand of another dimension", func() {
		sv.DotSparse(sparse_vector.NewSparseVector[int](4))
	})
	mustPanic(t, "Plus with an operand of another dimension", func() {
		sv.Plus(sparse_vector.NewSparseVector[int](4))
	})
	mustPanic(t, "Axpy on a nil sparse_vector", func() {
		var v *sparse_vector.SparseVector[int]
		v.Axpy(1, sv)
	})
	mustPanic(t, "Axpy with an operand of another dimension", func() {
		sv.Axpy(1, sparse_vector.NewSparseVector[int](4))
	})

	// ranges: two kinds of "nothing".
	domain := ranges.SignedDomain[int]()
	emptyForm := ranges.ClosedOpen[int](2, 2)
	if !emptyForm.IsEmpty() {
		t.Fatal("ranges: [2,2) does not report IsEmpty")
	}
	noInteger := ranges.Open[int](2, 3)
	if noInteger.IsEmpty() {
		t.Fatal("ranges: (2,3) reports IsEmpty — it holds no integer, but IsEmpty is about its endpoints")
	}
	if n, ok := ranges.NewContiguousSet(noInteger, domain).Len(); !ok || n != 0 {
		t.Fatalf("ranges: the set of (2,3) has Len (%d, %v), want (0, true)", n, ok)
	}
	whole := ranges.Closed[int](2, 5)
	if !whole.Encloses(emptyForm) || !whole.Encloses(noInteger) {
		t.Fatal("ranges: Encloses fails for a range that holds no integer")
	}
	// (-2,+inf) over int is -1..MaxInt64: 2^63 + 1 values, counted in a
	// uint64 that a signed count could not hold.
	set := ranges.NewContiguousSet(ranges.GreaterThan[int](-2), domain)
	if n, ok := set.Len(); !ok || n != 1<<63+1 {
		t.Fatalf("ranges: Len of (-2,+inf) = (%d, %v), want (2^63 + 1, true)", n, ok)
	}
	if rank, ok := set.Rank(0); !ok || rank != 1 {
		t.Fatalf("ranges: Rank(0) in (-2,+inf) = (%d, %v), want (1, true)", rank, ok)
	}
	if _, ok := set.Rank(-2); ok {
		t.Fatal("ranges: Rank of a point below the set reported ok")
	}
	openLower := ranges.ClosedOpen[int](0, 2)
	if openLower.IsConnected(ranges.OpenClosed[int](2, 4)) {
		t.Fatal("ranges: [0,2) and (2,4] are connected — two open endpoints that touch do not merge")
	}
	compatible := ranges.Closed[int](2, 4)
	if !openLower.IsConnected(compatible) {
		t.Fatal("ranges: [0,2) and [2,4] are not connected")
	}
	far := ranges.Closed[int](5, 6)
	if !openLower.Span(far).Contains(3) {
		t.Fatal("ranges: the span of [0,2) and [5,6] does not include the gap")
	}
	mustPanic(t, "ranges.Open(a, a)", func() { ranges.Open[int](2, 2) })
	mustPanic(t, "ranges with reversed endpoints", func() { ranges.Closed[int](3, 1) })
	mustPanic(t, "ranges: Intersection of disconnected ranges", func() { openLower.Intersection(far) })
	mustPanic(t, "ranges with a nil comparison function", func() {
		ranges.ClosedFunc[int](nil, 1, 2)
	})

	// range_set: (2,3) holds no integer but is stored, and coalesces with [2,2].
	rs := range_set.NewRangeSet[int]()
	rs.Add(ranges.ClosedOpen[int](2, 2))
	if !rs.IsEmpty() {
		t.Fatal("range_set: Add of [2,2) stored something")
	}
	rs.Add(noInteger)
	if rs.Len() != 1 || rs.Contains(2) || rs.Contains(3) {
		t.Fatalf("range_set: Add of (2,3): Len=%d Contains(2)=%v Contains(3)=%v, want 1 false false", rs.Len(), rs.Contains(2), rs.Contains(3))
	}
	rs.Add(ranges.Closed[int](2, 2))
	if got := formatSet(rs); got != "[2,3)" {
		t.Fatalf("range_set: (2,3) then [2,2] left %s, want [2,3)", got)
	}
	rs.Add(ranges.Closed[int](5, 6))
	rs.Remove(ranges.Open[int](5, 6))
	if got := formatSet(rs); got != "[2,3),[5,5],[6,6]" {
		t.Fatalf("range_set: Remove of (5,6) left %s, want [2,3),[5,5],[6,6]", got)
	}
	rs.Remove(ranges.ClosedOpen[int](5, 5))
	if rs.Len() != 3 {
		t.Fatalf("range_set: Remove of [5,5) changed the set: %s", formatSet(rs))
	}
	if !rs.Encloses(ranges.ClosedOpen[int](5, 5)) {
		t.Fatal("range_set: an empty operand is not enclosed")
	}
	mustPanic(t, "NewRangeSetFunc(nil)", func() { range_set.NewRangeSetFunc[int](nil) })
	mustPanic(t, "Add on a zero-value range_set", func() {
		var s range_set.RangeSet[int]
		s.Add(ranges.Closed[int](1, 2))
	})
	mustPanic(t, "Remove on a zero-value range_set", func() {
		var s range_set.RangeSet[int]
		s.Remove(ranges.Closed[int](1, 2))
	})

	// range_map: touching neighbours stay apart; fragments at equal endpoints.
	rm := range_map.NewRangeMap[int, int]()
	rm.Put(ranges.ClosedOpen[int](0, 5), 1)
	rm.Put(ranges.Closed[int](5, 10), 2)
	if got := formatEntries(rm); got != "[0,5):1,[5,10]:2" {
		t.Fatalf("range_map: touching Puts left %s, want [0,5):1,[5,10]:2", got)
	}
	for _, c := range []struct {
		v    int
		want int
		ok   bool
	}{{4, 1, true}, {5, 2, true}, {10, 2, true}, {11, 0, false}, {-1, 0, false}} {
		if val, ok := rm.Get(c.v); ok != c.ok || val != c.want {
			t.Fatalf("range_map Get(%d) = (%d, %v), want (%d, %v)", c.v, val, ok, c.want, c.ok)
		}
	}
	rm.Remove(ranges.Open[int](6, 8))
	// 6 is outside (6,8), so it stays mapped: the left fragment is [5,6].
	if got := formatEntries(rm); got != "[0,5):1,[5,6]:2,[8,10]:2" {
		t.Fatalf("range_map: Remove of (6,8) left %s, want [0,5):1,[5,6]:2,[8,10]:2", got)
	}
	left := range_map.NewRangeMap[int, int]()
	left.Put(ranges.Closed[int](-3, -2), 1)
	left.Put(ranges.OpenClosed[int](-3, -2), 2)
	if got := formatEntries(left); got != "[-3,-3]:1,(-3,-2]:2" {
		t.Fatalf("range_map: [a,b] then (a,b] left %s, want [-3,-3]:1,(-3,-2]:2", got)
	}
	right := range_map.NewRangeMap[int, int]()
	right.Put(ranges.Closed[int](-3, -2), 1)
	right.Put(ranges.ClosedOpen[int](-3, -2), 2)
	if got := formatEntries(right); got != "[-3,-2):2,[-2,-2]:1" {
		t.Fatalf("range_map: [a,b] then [a,b) left %s, want [-3,-2):2,[-2,-2]:1", got)
	}
	split := range_map.NewRangeMap[int, int]()
	split.Put(ranges.All[int](), 1)
	split.Put(ranges.Closed[int](math.MinInt64, -1), 2)
	if got := formatEntries(split); got != "(-inf,-9223372036854775808):1,[-9223372036854775808,-1]:2,(-1,+inf):1" {
		t.Fatalf("range_map: All then [min,-1] left %s", got)
	}
	if val, ok := split.Get(math.MinInt64); !ok || val != 2 {
		t.Fatalf("range_map: Get(min) = (%d, %v), want (2, true)", val, ok)
	}
	mustPanic(t, "NewRangeMapFunc(nil)", func() { range_map.NewRangeMapFunc[int, int](nil) })
	mustPanic(t, "Put on a zero-value range_map", func() {
		var m range_map.RangeMap[int, int]
		m.Put(ranges.Closed[int](1, 2), 1)
	})
	mustPanic(t, "Remove on a zero-value range_map", func() {
		var m range_map.RangeMap[int, int]
		m.Remove(ranges.Closed[int](1, 2))
	})
	mustPanic(t, "range_map Equal with a nil value equality", func() {
		rm.Equal(rm, nil)
	})
}
