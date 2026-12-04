// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 4 Dafny model for pluto/heap_sort (heap_sort/heap_sort.go, plus
// heap.go:AppendHeap/Heapify):
// verifies bottom-up Floyd Heapify (InsertArray), single-element Insert,
// ascending Sort() drain, descending SortDown() drain, Truncate, exact
// multiset preservation, sortedness, and total termination.

include "../specs/common.dfy"
include "heap.dfy"

module HeapSortModel {
  import opened PlutoSpecs
  import opened HeapModel

  // Subtree min-heap property from index `from` onward in `s`: every node at
  // index >= `from` is <= its children (so `from == 0` is `IsMinHeap(s)`).
  ghost predicate SubtreesMinHeapFrom(s: seq<int>, from: int)
    requires 0 <= from <= |s|
  {
    forall k :: from <= k < |s| ==>
      (LeftChild(k) < |s| ==> s[k] <= s[LeftChild(k)]) &&
      (RightChild(k) < |s| ==> s[k] <= s[RightChild(k)])
  }

  lemma SubtreesFromZeroIsMinHeap(s: seq<int>)
    requires SubtreesMinHeapFrom(s, 0)
    ensures IsMinHeap(s)
  {
    forall i | 1 <= i < |s|
      ensures s[Parent(i)] <= s[i]
    {
      var p := Parent(i);
      assert i == LeftChild(p) || i == RightChild(p);
    }
  }

  // Recursive sift-down matching heap.go:Heapify(n, i).
  // Given that all nodes at index > `from` (and every strict descendant of `i`)
  // already satisfy parent <= child, Heapify restores the subtree rooted at `i`.
  method HeapifySubtree(s: seq<int>, from: int, i: int) returns (out: seq<int>)
    requires 0 <= from <= i < |s|
    requires forall k :: from <= k < |s| && k != i ==>
      (LeftChild(k) < |s| ==> s[k] <= s[LeftChild(k)]) &&
      (RightChild(k) < |s| ==> s[k] <= s[RightChild(k)])
    requires i > from && Parent(i) >= from ==>
      (LeftChild(i) < |s| ==> s[Parent(i)] <= s[LeftChild(i)]) &&
      (RightChild(i) < |s| ==> s[Parent(i)] <= s[RightChild(i)])
    ensures |out| == |s|
    ensures multiset(out) == multiset(s)
    ensures out[..i] == s[..i]
    ensures SubtreesMinHeapFrom(out, from)
    decreases |s| - i
  {
    var n := |s|;
    var smallest := i;
    var l := 2 * i + 1;
    var r := 2 * i + 2;
    if l < n && s[l] < s[smallest] {
      smallest := l;
    }
    if r < n && s[r] < s[smallest] {
      smallest := r;
    }
    if smallest == i {
      return s;
    }
    SwapPreservesMultiset(s, i, smallest);
    var swapped := s[i := s[smallest]][smallest := s[i]];
    assert swapped[..i] == s[..i];
    forall k | from <= k < n && k != smallest
      ensures (LeftChild(k) < n ==> swapped[k] <= swapped[LeftChild(k)]) &&
              (RightChild(k) < n ==> swapped[k] <= swapped[RightChild(k)])
    {
      if k == i {
        // swapped[i] == s[smallest] <= s[l], s[r], s[i]
      } else if i > 0 && k == Parent(i) {
        assert swapped[k] == s[Parent(i)] <= s[smallest] == swapped[i];
      } else {
        assert LeftChild(k) != i && RightChild(k) != i;
        assert LeftChild(k) != smallest && RightChild(k) != smallest;
      }
    }
    assert Parent(smallest) == i;
    out := HeapifySubtree(swapped, from, smallest);
  }

  class HeapSorter {
    var h: IntHeap

    ghost predicate Valid()
      reads this, h
    {
      h.Valid()
    }

    ghost function Elements(): multiset<int>
      reads this, h
    {
      multiset(h.data)
    }

    constructor ()
      ensures Valid() && fresh(h)
      ensures Elements() == multiset{}
    {
      h := new IntHeap();
    }

    function Len(): int
      reads this, h
    {
      h.Len()
    }

    predicate IsEmpty()
      reads this, h
    {
      h.Len() == 0
    }

    method Insert(x: int)
      requires Valid()
      modifies h
      ensures Valid()
      ensures Elements() == old(Elements()) + multiset{x}
    {
      h.Push(x);
    }

    // Mirrors heap_sort.go:InsertArray (AppendHeap + bottom-up Floyd Heapify).
    method InsertArray(batch: seq<int>)
      requires Valid()
      modifies h
      ensures Valid()
      ensures Elements() == old(Elements()) + multiset(batch)
    {
      var s := h.data + batch;
      var n := |s|;
      if n <= 1 {
        h.data := s;
        return;
      }
      var i := n / 2 - 1;
      assert SubtreesMinHeapFrom(s, i + 1);
      while i >= 0
        invariant -1 <= i < n / 2
        invariant |s| == n
        invariant multiset(s) == old(multiset(h.data)) + multiset(batch)
        invariant SubtreesMinHeapFrom(s, i + 1)
        decreases i + 1
      {
        s := HeapifySubtree(s, i, i);
        i := i - 1;
      }
      SubtreesFromZeroIsMinHeap(s);
      h.data := s;
    }

    // Mirrors heap_sort.go:Sort (ascending drain; empties sorter).
    method Sort() returns (rv: seq<int>)
      requires Valid()
      modifies h
      ensures Valid()
      ensures h.Len() == 0
      ensures SortedInt(rv)
      ensures multiset(rv) == old(Elements())
    {
      var n := h.Len();
      rv := [];
      var step := 0;
      while step < n
        invariant 0 <= step <= n
        invariant Valid()
        invariant h.Len() == n - step
        invariant |rv| == step
        invariant SortedInt(rv)
        invariant multiset(rv) + multiset(h.data) == old(Elements())
        invariant forall a, b :: 0 <= a < |rv| && 0 <= b < |h.data| ==> rv[a] <= h.data[b]
        decreases n - step
      {
        ghost var prevData := h.data;
        var v, _ := h.Pop();
        assert v in multiset(prevData);
        assert forall a :: 0 <= a < |rv| ==> rv[a] <= v;
        forall b | 0 <= b < |h.data|
          ensures v <= h.data[b] && (forall a :: 0 <= a < |rv| ==> rv[a] <= h.data[b])
        {
          assert h.data[b] in multiset(prevData);
        }
        rv := rv + [v];
        step := step + 1;
      }
    }

    // Mirrors heap_sort.go:SortDown (descending drain; empties sorter).
    method SortDown() returns (rv: seq<int>)
      requires Valid()
      modifies h
      ensures Valid()
      ensures h.Len() == 0
      ensures forall a, b :: 0 <= a < b < |rv| ==> rv[a] >= rv[b]
      ensures multiset(rv) == old(Elements())
    {
      var asc := Sort();
      var n := |asc|;
      rv := seq(n, i requires 0 <= i < n => asc[n - 1 - i]);
      ReversePreservesMultiset(asc, rv);
    }

    method Truncate()
      requires Valid()
      modifies h
      ensures Valid()
      ensures h.Len() == 0 && Elements() == multiset{}
    {
      h.data := [];
    }
  }

  lemma ReversePreservesMultiset(a: seq<int>, b: seq<int>)
    requires |a| == |b|
    requires forall i :: 0 <= i < |a| ==> b[i] == a[|a| - 1 - i]
    ensures multiset(b) == multiset(a)
    decreases |a|
  {
    if |a| > 0 {
      var a' := a[..|a| - 1];
      var b' := b[1..];
      assert a == a' + [a[|a| - 1]];
      assert b == [b[0]] + b';
      ReversePreservesMultiset(a', b');
    }
  }
}
