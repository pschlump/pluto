// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Reusable Dafny specification primitives for Pluto Phase 0 and beyond:
// total orders, sequences, sortedness, multisets/permutations, binary min-heap
// invariants, and finite-map refinement helpers.

module PlutoSpecs {

  // -------------------------------------------------------------------------
  // 1. Comparators (int specialization + generic three-way contract)
  // -------------------------------------------------------------------------

  // Matches Go's cmp.Compare[int] / pluto heap.Compare[int].
  function CmpInt(a: int, b: int): int {
    if a < b then -1 else if a > b then 1 else 0
  }

  // Generic three-way comparator law predicate over a value type T(!new).
  ghost predicate IsTotalOrder<T(!new)>(cmp: (T, T) -> int) {
    (forall a: T :: cmp(a, a) == 0) &&
    (forall a: T, b: T :: cmp(a, b) < 0 <==> cmp(b, a) > 0) &&
    (forall a: T, b: T :: cmp(a, b) == 0 <==> cmp(b, a) == 0) &&
    (forall a: T, b: T, c: T :: cmp(a, b) <= 0 && cmp(b, c) <= 0 ==> cmp(a, c) <= 0) &&
    (forall a: T, b: T, c: T :: cmp(a, b) < 0 && cmp(b, c) <= 0 ==> cmp(a, c) < 0) &&
    (forall a: T, b: T, c: T :: cmp(a, b) <= 0 && cmp(b, c) < 0 ==> cmp(a, c) < 0)
  }

  lemma CmpIntIsTotalOrder()
    ensures IsTotalOrder(CmpInt)
  {}

  // The same contract as an object: a comparator class whose Compare is a
  // named function, so it can be called from compiled code and used as a
  // quantifier trigger inside class contracts (where a field of function
  // type cannot).
  trait ThreeWayOrder {
    function Compare(a: int, b: int): int
  }

  // Go's cmp.Compare[int]: the ordering the natural-key constructors
  // install (NewBinarySearchST, ranges.Closed, ...).
  class NaturalOrder extends ThreeWayOrder {
    constructor () { }

    function Compare(a: int, b: int): int {
      if a < b then -1 else if a > b then 1 else 0
    }
  }

  lemma NaturalOrderIsTotalOrder(o: NaturalOrder)
    ensures IsTotalOrder(o.Compare)
  {
  }

  // As a function, that ordering is CmpInt, point for point.
  lemma NaturalOrderIsCmpInt(o: NaturalOrder)
    ensures forall a, b :: o.Compare(a, b) == CmpInt(a, b)
  {
  }

  // -------------------------------------------------------------------------
  // 2. Sequences and Sortedness
  // -------------------------------------------------------------------------

  ghost predicate SortedInt(s: seq<int>) {
    forall i, j :: 0 <= i < j < |s| ==> s[i] <= s[j]
  }

  ghost predicate SortedIntRange(s: seq<int>, lo: int, hi: int)
    requires 0 <= lo <= hi <= |s|
  {
    forall i, j :: lo <= i < j < hi ==> s[i] <= s[j]
  }

  // h-sortedness: every stride-h subsequence is non-decreasing.
  // For h == 1, HSortedInt(s, 1) is equivalent to SortedInt(s).
  ghost predicate HSortedInt(s: seq<int>, h: int)
    requires h >= 1
  {
    forall i :: h <= i < |s| ==> s[i - h] <= s[i]
  }

  lemma OneSortedImpliesSorted(s: seq<int>)
    requires HSortedInt(s, 1)
    ensures SortedInt(s)
  {
    forall i, j | 0 <= i < j < |s|
      ensures s[i] <= s[j]
    {
      OneSortedTransitive(s, i, j);
    }
  }

  lemma OneSortedTransitive(s: seq<int>, i: int, j: int)
    requires HSortedInt(s, 1)
    requires 0 <= i < j < |s|
    ensures s[i] <= s[j]
    decreases j - i
  {
    if j == i + 1 {
      assert s[j - 1] <= s[j];
    } else {
      OneSortedTransitive(s, i, j - 1);
      assert s[j - 1] <= s[j];
    }
  }

  // -------------------------------------------------------------------------
  // 3. Multisets and Permutations
  // -------------------------------------------------------------------------

  ghost predicate IsPermutation<T>(a: seq<T>, b: seq<T>) {
    multiset(a) == multiset(b)
  }

  lemma SwapPreservesMultiset<T>(s: seq<T>, i: int, j: int)
    requires 0 <= i < |s| && 0 <= j < |s|
    ensures multiset(s[i := s[j]][j := s[i]]) == multiset(s)
  {
    var s1 := s[i := s[j]];
    var s2 := s1[j := s[i]];
    if i == j {
      assert s2 == s;
    } else {
      assert s2[i] == s[j] && s2[j] == s[i];
      forall x: T
        ensures multiset(s2)[x] == multiset(s)[x]
      {
        assert multiset(s1) == multiset(s) - multiset{s[i]} + multiset{s[j]};
        assert multiset(s2) == multiset(s1) - multiset{s1[j]} + multiset{s[i]};
        assert s1[j] == s[j];
      }
    }
  }

  // -------------------------------------------------------------------------
  // 4. Binary Min-Heap Predicate and Root-Minimum Lemma
  // -------------------------------------------------------------------------

  function Parent(i: int): int
    requires i > 0
  {
    (i - 1) / 2
  }

  function LeftChild(i: int): int {
    2 * i + 1
  }

  function RightChild(i: int): int {
    2 * i + 2
  }

  ghost predicate IsMinHeap(s: seq<int>) {
    forall i :: 1 <= i < |s| ==> s[Parent(i)] <= s[i]
  }

  // Every element in a valid min-heap is >= the root s[0].
  lemma MinHeapRootIsMin(s: seq<int>, k: int)
    requires IsMinHeap(s)
    requires 0 <= k < |s|
    ensures s[0] <= s[k]
    decreases k
  {
    if k > 0 {
      var p := Parent(k);
      assert 0 <= p < k;
      assert s[p] <= s[k];
      MinHeapRootIsMin(s, p);
    }
  }

  lemma MinHeapRootIsMinAll(s: seq<int>)
    requires IsMinHeap(s)
    requires |s| > 0
    ensures forall k :: 0 <= k < |s| ==> s[0] <= s[k]
  {
    forall k | 0 <= k < |s|
      ensures s[0] <= s[k]
    {
      MinHeapRootIsMin(s, k);
    }
  }

  // -------------------------------------------------------------------------
  // 5. Finite Map and Result / Error Conventions
  // -------------------------------------------------------------------------

  datatype Result<T, E> = Ok(value: T) | Err(err: E)

  datatype Option<T> = None | Some(value: T)

  // Abstract finite-map update with Pluto's replace-on-duplicate convention.
  function MapPut<K(==), V>(m: map<K, V>, k: K, v: V): map<K, V> {
    m[k := v]
  }

  function MapDelete<K(==), V>(m: map<K, V>, k: K): map<K, V> {
    m - {k}
  }
}
