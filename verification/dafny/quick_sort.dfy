// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 4 Dafny model for pluto/quick_sort (quick_sort/quick_sort.go):
// Dijkstra 3-way (Dutch-national-flag) quicksort with median-of-3 pivot
// selection, insertion-sort cutoff (12), and recurse-smaller / iterate-larger
// loop discipline.
//
// Verifies sortedness, multiset permutation preservation, bounds safety, and
// total termination across every path.

include "../specs/common.dfy"

module QuickSortModel {
  import opened PlutoSpecs

  const InsertionCutoff: int := 12

  // Swap two indices in place, preserving multiset and elements outside [lo..hi].
  method Swap(data: array<int>, i: int, j: int, lo: int, hi: int)
    requires 0 <= lo <= i <= hi < data.Length
    requires 0 <= lo <= j <= hi < data.Length
    modifies data
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures data[lo..hi + 1] == old(data[lo..hi + 1])[i - lo := old(data[j])][j - lo := old(data[i])]
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures data[i] == old(data[j]) && data[j] == old(data[i])
    ensures forall k :: 0 <= k < data.Length && k != i && k != j ==> data[k] == old(data[k])
  {
    ghost var s := data[lo..hi + 1];
    SwapPreservesMultiset(s, i - lo, j - lo);
    var tmp := data[i];
    data[i] := data[j];
    data[j] := tmp;
  }

  // Mirrors quick_sort.go:insertionSort on data[lo..hi] (inclusive).
  method InsertionSort(data: array<int>, lo: int, hi: int)
    requires 0 <= lo && hi < data.Length
    modifies data
    ensures forall m :: 0 <= m < data.Length && (m < lo || m > hi) ==> data[m] == old(data[m])
    ensures lo <= hi ==> SortedInt(data[lo..hi + 1])
    ensures lo <= hi ==> multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
  {
    if hi <= lo {
      return;
    }
    var i := lo + 1;
    while i <= hi
      invariant lo + 1 <= i <= hi + 1
      invariant forall m :: 0 <= m < data.Length && (m < lo || m > hi) ==> data[m] == old(data[m])
      invariant SortedInt(data[lo..i])
      invariant multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
      decreases hi + 1 - i
    {
      var j := i;
      while j > lo && data[j - 1] > data[j]
        invariant lo <= j <= i
        invariant forall m :: 0 <= m < data.Length && (m < lo || m > hi) ==> data[m] == old(data[m])
        invariant multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
        invariant forall a, b :: lo <= a < b <= i && b != j ==> data[a] <= data[b]
        invariant forall b :: j < b <= i ==> data[j] < data[b]
        decreases j - lo
      {
        Swap(data, j - 1, j, lo, hi);
        j := j - 1;
      }
      i := i + 1;
    }
  }

  // Median-of-3 pivot placement + Dutch-national-flag 3-way partition.
  // Returns (lt, gt) with lo <= lt <= gt <= hi and:
  //   data[lo..lt] < pivot, data[lt..gt+1] == pivot, data[gt+1..hi+1] > pivot.
  method Partition3Way(data: array<int>, lo: int, hi: int) returns (lt: int, gt: int)
    requires 0 <= lo < hi < data.Length
    modifies data
    ensures forall m :: 0 <= m < data.Length && (m < lo || m > hi) ==> data[m] == old(data[m])
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures lo <= lt <= gt <= hi
    ensures forall k :: lo <= k < lt ==> data[k] < data[lt]
    ensures forall k :: lt <= k <= gt ==> data[k] == data[lt]
    ensures forall k :: gt < k <= hi ==> data[k] > data[lt]
  {
    var mid := lo + (hi - lo) / 2;
    if data[mid] < data[lo] {
      Swap(data, lo, mid, lo, hi);
    }
    if data[hi] < data[lo] {
      Swap(data, lo, hi, lo, hi);
    }
    if data[hi] < data[mid] {
      Swap(data, mid, hi, lo, hi);
    }
    Swap(data, lo, mid, lo, hi);

    var v := data[lo];
    lt := lo;
    var i := lo + 1;
    gt := hi;
    while i <= gt
      invariant lo <= lt < i <= gt + 1 <= hi + 1
      invariant forall m :: 0 <= m < data.Length && (m < lo || m > hi) ==> data[m] == old(data[m])
      invariant multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
      invariant forall k :: lo <= k < lt ==> data[k] < v
      invariant forall k :: lt <= k < i ==> data[k] == v
      invariant forall k :: gt < k <= hi ==> data[k] > v
      decreases gt + 1 - i
    {
      if data[i] < v {
        Swap(data, lt, i, lo, hi);
        lt := lt + 1;
        i := i + 1;
      } else if data[i] > v {
        Swap(data, i, gt, lo, hi);
        gt := gt - 1;
      } else {
        i := i + 1;
      }
    }
  }

  // Mirrors quick_sort.go:sort3way (median-of-3 + 3-way Dutch partition +
  // insertion cutoff 12; tail-recuring on the larger side is semantically
  // identical to the loop and preserves every swap in order).
  method {:isolate_assertions} Sort3Way(data: array<int>, lo: int, hi: int)
    requires 0 <= lo && hi < data.Length
    modifies data
    ensures forall m :: 0 <= m < data.Length && (m < lo || m > hi) ==> data[m] == old(data[m])
    ensures lo <= hi ==> SortedInt(data[lo..hi + 1])
    ensures lo <= hi ==> multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    decreases hi - lo
  {
    if hi - lo < InsertionCutoff {
      InsertionSort(data, lo, hi);
      return;
    }
    var lt, gt := Partition3Way(data, lo, hi);
    var piv := data[lt];
    ghost var afterPart := data[lo..hi + 1];
    ghost var leftOrig := data[lo..lt];
    ghost var midOrig := data[lt..gt + 1];
    ghost var rightOrig := data[gt + 1..hi + 1];
    assert afterPart == leftOrig + midOrig + rightOrig;

    if lt - lo < hi - gt {
      if lo < lt {
        Sort3Way(data, lo, lt - 1);
      }
      assert data[lt..gt + 1] == midOrig;
      assert data[gt + 1..hi + 1] == rightOrig;
      ghost var sortedLeft := data[lo..lt];
      if gt < hi {
        Sort3Way(data, gt + 1, hi);
      }
      assert data[lo..lt] == sortedLeft;
      assert data[lt..gt + 1] == midOrig;
    } else {
      if gt < hi {
        Sort3Way(data, gt + 1, hi);
      }
      assert data[lo..lt] == leftOrig;
      assert data[lt..gt + 1] == midOrig;
      ghost var sortedRight := data[gt + 1..hi + 1];
      if lo < lt {
        Sort3Way(data, lo, lt - 1);
      }
      assert data[lt..gt + 1] == midOrig;
      assert data[gt + 1..hi + 1] == sortedRight;
    }

    assert data[lt..gt + 1] == midOrig;
    assert data[lo..hi + 1] == data[lo..lt] + data[lt..gt + 1] + data[gt + 1..hi + 1];
    assert data[lo..hi + 1] == data[lo..lt] + midOrig + data[gt + 1..hi + 1];
    assert multiset(data[lo..lt]) == multiset(leftOrig);
    assert multiset(data[gt + 1..hi + 1]) == multiset(rightOrig);
    assert multiset(data[lo..hi + 1]) == multiset(leftOrig) + multiset(midOrig) + multiset(rightOrig);
    forall k | lo <= k < lt
      ensures data[k] < piv
    {
      assert data[k] in multiset(leftOrig);
    }
    forall k | gt < k <= hi
      ensures data[k] > piv
    {
      assert data[k] in multiset(rightOrig);
    }
    assert SortedInt(data[lo..lt]);
    assert SortedInt(data[gt + 1..hi + 1]);
  }

  method QuickSort(data: array<int>)
    modifies data
    ensures SortedInt(data[..])
    ensures multiset(data[..]) == old(multiset(data[..]))
  {
    if data.Length <= 1 {
      return;
    }
    assert data[0..data.Length] == data[..];
    Sort3Way(data, 0, data.Length - 1);
    assert data[0..data.Length] == data[..];
  }
}
