// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 5 Dafny model for pluto/multiway_pq (multiway_pq/multiway_pq.go):
// a d-ary min-heap (branching factor d >= 2 fixed at construction) stored in
// a flat sequence where node i has children d*i+1 .. d*i+d and parent (i-1)/d.
//
// Proves for all d >= 2:
//   - d-ary heap-order preservation for Push, Pop, Delete, Fix, Truncate, and
//     bottom-up AppendHeap + Heapify rebuild;
//   - exact multiset refinement for every mutating operation;
//   - Peek and Pop return a minimum element of the heap;
//   - out-of-range Delete/Fix and empty Pop/Peek leave the heap unchanged;
//   - total termination for every operation and recursive Heapify.

include "../specs/common.dfy"

module MultiwayPQModel {
  import opened PlutoSpecs

  function {:opaque} DParent(d: int, i: int): int
    requires d >= 2 && i > 0
    ensures 0 <= DParent(d, i) < i
  {
    (i - 1) / d
  }

  lemma DParentBounds(d: int, i: int)
    requires d >= 2 && i > 0
    ensures 0 <= DParent(d, i) < i
    ensures d * DParent(d, i) + 1 <= i <= d * DParent(d, i) + d
  {
    reveal DParent();
    var p := (i - 1) / d;
    var r := (i - 1) % d;
    assert 0 <= r < d;
    assert i - 1 == d * p + r;
    assert p >= 0;
    assert p < i;
  }

  lemma IsChildIffParent(d: int, k: int, p: int)
    requires d >= 2 && k >= 1 && p >= 0
    ensures (d * p + 1 <= k <= d * p + d) <==> DParent(d, k) == p
  {
    reveal DParent();
    DParentBounds(d, k);
    if d * p + 1 <= k <= d * p + d {
      var q := (k - 1) / d;
      var r := (k - 1) % d;
      assert d * p <= k - 1 < d * (p + 1);
      assert k - 1 == d * q + r && 0 <= r < d;
      if q < p {
        assert d * q + r <= d * (p - 1) + (d - 1) == d * p - 1;
      } else if q > p {
        assert d * q + r >= d * (p + 1);
      }
      assert q == p;
    }
  }

  ghost predicate IsDHeap(s: seq<int>, d: int)
    requires d >= 2
  {
    forall i :: 1 <= i < |s| ==> s[DParent(d, i)] <= s[i]
  }

  // Heap order on s[..n] except at a single node `bad`, with the bridge from
  // bad's parent to all of bad's children.
  ghost predicate DHeapAt(s: seq<int>, d: int, n: int, bad: int)
    requires d >= 2 && 0 <= n <= |s| && 0 <= bad < n
  {
    (forall k :: 1 <= k < n && k != bad && DParent(d, k) != bad ==> s[DParent(d, k)] <= s[k]) &&
    (bad > 0 ==> forall k :: 1 <= k < n && DParent(d, k) == bad ==> s[DParent(d, bad)] <= s[k])
  }

  // Upward-only violation at `bad`: `bad` is already <= all of its children.
  ghost predicate DHeapUp(s: seq<int>, d: int, bad: int)
    requires d >= 2 && 0 <= bad < |s|
  {
    DHeapAt(s, d, |s|, bad) &&
    (forall k :: 1 <= k < |s| && DParent(d, k) == bad ==> s[bad] <= s[k])
  }

  // Downward-only violation at `bad` in s[..n]: `bad`'s parent is <= `bad`.
  ghost predicate DHeapDown(s: seq<int>, d: int, n: int, bad: int)
    requires d >= 2 && 0 <= n <= |s| && 0 <= bad < n
  {
    DHeapAt(s, d, n, bad) &&
    (bad > 0 ==> s[DParent(d, bad)] <= s[bad])
  }

  // Suffix heap order used by bottom-up Heapify: every edge whose parent is >= start holds.
  ghost predicate SuffixDHeap(s: seq<int>, d: int, n: int, start: int)
    requires d >= 2 && 0 <= n <= |s| && 0 <= start <= n
  {
    forall k :: 1 <= k < n && DParent(d, k) >= start ==> s[DParent(d, k)] <= s[k]
  }

  ghost predicate InSubtree(d: int, root: int, x: int)
    requires d >= 2 && root >= 0 && x >= 0
    decreases x
  {
    x == root || (x > root && (DParentBounds(d, x); InSubtree(d, root, DParent(d, x))))
  }

  lemma InSubtreeTrans(d: int, a: int, b: int, x: int)
    requires d >= 2 && 0 <= a <= b <= x
    requires InSubtree(d, a, b) && InSubtree(d, b, x)
    ensures InSubtree(d, a, x)
    decreases x
  {
    if x > b {
      DParentBounds(d, x);
      InSubtreeTrans(d, a, b, DParent(d, x));
    }
  }

  lemma DRootMin(s: seq<int>, d: int, k: int)
    requires d >= 2 && IsDHeap(s, d) && 0 <= k < |s|
    ensures s[0] <= s[k]
    decreases k
  {
    if k > 0 {
      DParentBounds(d, k);
      var p := DParent(d, k);
      DRootMin(s, d, p);
      assert s[0] <= s[p] <= s[k];
    }
  }

  lemma DRootMinAll(s: seq<int>, d: int)
    requires d >= 2 && IsDHeap(s, d) && |s| > 0
    ensures forall y :: y in multiset(s) ==> s[0] <= y
  {
    forall y | y in multiset(s)
      ensures s[0] <= y
    {
      var k :| 0 <= k < |s| && s[k] == y;
      DRootMin(s, d, k);
    }
  }

  // One sift-up step: swapping j > 0 with its parent i = DParent(d, j) when s[j] <= s[i].
  lemma DUpStep(s: seq<int>, d: int, i: int, j: int)
    requires d >= 2 && 0 < j < |s| && i == DParent(d, j)
    requires DHeapUp(s, d, j)
    requires s[j] <= s[i]
    ensures DHeapUp(s[i := s[j]][j := s[i]], d, i)
  {
    DParentBounds(d, j);
    var s' := s[i := s[j]][j := s[i]];
    assert s'[i] == s[j] && s'[j] == s[i];
    forall k | 1 <= k < |s'| && k != i && DParent(d, k) != i
      ensures s'[DParent(d, k)] <= s'[k]
    {
      DParentBounds(d, k);
      if DParent(d, k) == j {
        assert s'[j] == s[i] && s'[k] == s[k];
        assert s[i] <= s[k];
      } else {
        assert k != j && DParent(d, k) != j;
      }
    }
    if i > 0 {
      DParentBounds(d, i);
      var gp := DParent(d, i);
      assert gp < i < j;
      assert s[gp] <= s[i];
      forall k | 1 <= k < |s'| && DParent(d, k) == i
        ensures s'[gp] <= s'[k]
      {
        if k == j {
          assert s'[gp] == s[gp] <= s[i] == s'[j];
        } else {
          assert s[i] <= s[k];
          assert s'[gp] == s[gp] <= s[i] <= s[k] == s'[k];
        }
      }
    }
    forall k | 1 <= k < |s'| && DParent(d, k) == i
      ensures s'[i] <= s'[k]
    {
      if k == j {
        assert s'[i] == s[j] <= s[i] == s'[j];
      } else {
        assert s[i] <= s[k];
        assert s'[i] == s[j] <= s[i] <= s[k] == s'[k];
      }
    }
  }

  // One sift-down step: swapping i with its smallest child j leaves a
  // downward-only violation at j.
  lemma DDownStep(s: seq<int>, d: int, n: int, i: int, j: int)
    requires d >= 2 && 0 <= n <= |s| && 0 <= i < j < n
    requires DParent(d, j) == i
    requires DHeapAt(s, d, n, i)
    requires s[j] < s[i]
    requires forall k :: 1 <= k < n && DParent(d, k) == i ==> s[j] <= s[k]
    ensures DHeapDown(s[i := s[j]][j := s[i]], d, n, j)
  {
    var s' := s[i := s[j]][j := s[i]];
    assert s'[i] == s[j] && s'[j] == s[i];
    forall k | 1 <= k < n && k != j && DParent(d, k) != j
      ensures s'[DParent(d, k)] <= s'[k]
    {
      DParentBounds(d, k);
      if k == i {
        assert i > 0;
        assert s'[DParent(d, i)] == s[DParent(d, i)] <= s[j] == s'[i];
      } else if DParent(d, k) == i {
        assert s'[i] == s[j] <= s[k] == s'[k];
      } else {
        assert k != i && DParent(d, k) != i;
      }
    }
    forall k | 1 <= k < n && DParent(d, k) == j
      ensures s'[i] <= s'[k]
    {
      DParentBounds(d, k);
      assert k > j > i;
      assert s[j] <= s[k];
      assert s'[i] == s[j] <= s[k] == s'[k];
    }
    assert s'[i] <= s'[j];
  }

  class DHeap {
    const d: int
    var data: seq<int>

    constructor (branching: int)
      requires branching >= 2
      ensures d == branching && data == [] && Valid()
    {
      d := branching;
      data := [];
    }

    ghost predicate Valid()
      reads this
    {
      d >= 2 && IsDHeap(data, d)
    }

    function D(): int
      reads this
    {
      d
    }

    function Len(): int
      reads this
    {
      |data|
    }

    function Peek(): (int, bool)
      requires Valid()
      reads this
      ensures var (v, ok) := Peek();
              (ok <==> |data| > 0) &&
              (ok ==> v == data[0] && (forall y :: y in multiset(data) ==> v <= y))
    {
      if |data| == 0 then (0, false)
      else (DRootMinAll(data, d); (data[0], true))
    }

    // Mirrors multiway_pq.go:up.
    method Up(j0: int)
      requires d >= 2 && 0 <= j0 < |data| && DHeapUp(data, d, j0)
      modifies this
      ensures Valid() && |data| == old(|data|) && multiset(data) == old(multiset(data))
    {
      var j := j0;
      while j > 0
        invariant 0 <= j < |data| && |data| == old(|data|)
        invariant multiset(data) == old(multiset(data))
        invariant DHeapUp(data, d, j)
        decreases j
      {
        DParentBounds(d, j);
        var i := DParent(d, j);
        if data[j] > data[i] {
          break;
        }
        DUpStep(data, d, i, j);
        SwapPreservesMultiset(data, i, j);
        data := data[i := data[j]][j := data[i]];
        j := i;
      }
      forall k | 1 <= k < |data|
        ensures data[DParent(d, k)] <= data[k]
      {
        DParentBounds(d, k);
      }
    }

    // Scans node i's children (d*i+1 .. min(d*i+d, n-1)) for a minimum child.
    // Returns -1 when node i has no children < n. Factored out so Down and
    // Heapify never mix the nonlinear product d*i with heap-order quantifiers.
    method SmallestChild(i: int, n: int) returns (j: int)
      requires d >= 2 && 0 <= i < n <= |data|
      ensures j == -1 ==> forall c :: 1 <= c < n ==> DParent(d, c) != i
      ensures j != -1 ==>
        i < j < n && DParent(d, j) == i &&
        (forall c :: 1 <= c < n && DParent(d, c) == i ==> data[j] <= data[c])
    {
      var j1 := d * i + 1;
      if j1 >= n {
        forall c | 1 <= c < n
          ensures DParent(d, c) != i
        {
          if DParent(d, c) == i {
            IsChildIffParent(d, c, i);
          }
        }
        return -1;
      }
      j := j1;
      var k := j1 + 1;
      while k < j1 + d && k < n
        invariant j1 <= j < k <= n
        invariant k <= j1 + d
        invariant forall c :: j1 <= c < k ==> data[j] <= data[c]
        decreases n - k
      {
        if data[k] < data[j] {
          j := k;
        }
        k := k + 1;
      }
      IsChildIffParent(d, j, i);
      forall c | 1 <= c < n && DParent(d, c) == i
        ensures data[j] <= data[c]
      {
        IsChildIffParent(d, c, i);
        assert j1 <= c < j1 + d && c < n;
      }
    }

    // Mirrors multiway_pq.go:down.
    method Down(i0: int, n: int) returns (moved: bool)
      requires d >= 2 && 0 <= n <= |data|
      requires n == 0 || (0 <= i0 < n && DHeapAt(data, d, n, i0))
      modifies this
      ensures |data| == old(|data|) && data[n..] == old(data[n..])
      ensures multiset(data[..n]) == old(multiset(data[..n]))
      ensures multiset(data) == old(multiset(data))
      ensures moved ==> IsDHeap(data[..n], d)
      ensures !moved ==> data == old(data) && (n == 0 || DHeapUp(data[..n], d, i0))
    {
      if n == 0 {
        return false;
      }
      var i := i0;
      while true
        invariant i0 <= i < n
        invariant |data| == old(|data|) && data[n..] == old(data[n..])
        invariant multiset(data[..n]) == old(multiset(data[..n]))
        invariant multiset(data) == old(multiset(data))
        invariant i == i0 ==> data == old(data) && DHeapAt(data, d, n, i0)
        invariant i > i0 ==> DHeapDown(data, d, n, i)
        decreases n - i
      {
        var j := SmallestChild(i, n);
        if j == -1 || data[j] >= data[i] {
          break;
        }
        DDownStep(data, d, n, i, j);
        ghost var oldPrefix := data[..n];
        SwapPreservesMultiset(oldPrefix, i, j);
        SwapPreservesMultiset(data, i, j);
        data := data[i := data[j]][j := data[i]];
        assert data[..n] == oldPrefix[i := oldPrefix[j]][j := oldPrefix[i]];
        i := j;
      }
      return i > i0;
    }

    method Push(x: int)
      requires Valid()
      modifies this
      ensures Valid() && |data| == old(|data|) + 1
      ensures multiset(data) == old(multiset(data)) + multiset{x}
    {
      data := data + [x];
      var last := |data| - 1;
      forall k | 1 <= k < |data| && DParent(d, k) == last
        ensures data[last] <= data[k]
      {
        DParentBounds(d, k);
      }
      Up(last);
    }

    method Pop() returns (rv: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(|data|) == 0 ==> !ok && rv == 0 && data == old(data)
      ensures old(|data|) > 0 ==>
        ok && |data| == old(|data|) - 1 &&
        multiset(data) + multiset{rv} == old(multiset(data)) &&
        (forall y :: y in old(multiset(data)) ==> rv <= y)
    {
      if |data| == 0 {
        return 0, false;
      }
      DRootMinAll(data, d);
      var n := |data| - 1;
      SwapPreservesMultiset(data, 0, n);
      data := data[0 := data[n]][n := data[0]];
      rv := data[n];
      if n > 0 {
        var _ := Down(0, n);
      }
      assert data == data[..n] + [rv];
      data := data[..n];
      return rv, true;
    }

    method Delete(ii: int) returns (rv: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (ii < 0 || ii >= old(|data|)) ==> !ok && rv == 0 && data == old(data)
      ensures (0 <= ii < old(|data|)) ==>
        ok && |data| == old(|data|) - 1 &&
        rv == old(data[ii]) &&
        multiset(data) + multiset{rv} == old(multiset(data))
    {
      if ii < 0 || ii >= |data| {
        return 0, false;
      }
      var n := |data| - 1;
      if n != ii {
        ghost var d0 := data;
        SwapPreservesMultiset(data, ii, n);
        data := data[ii := data[n]][n := data[ii]];
        assert data[n] == d0[ii];
        forall k | 1 <= k < n && DParent(d, k) == ii
          ensures ii > 0 ==> data[DParent(d, ii)] <= data[k]
        {
          if ii > 0 {
            DParentBounds(d, ii);
            DParentBounds(d, k);
            assert d0[DParent(d, ii)] <= d0[ii] <= d0[k];
          }
        }
        ghost var d1 := data;
        var moved := Down(ii, n);
        assert data[n] == d0[ii];
        assert multiset(data[..n]) == multiset(d1[..n]);
        if !moved {
          rv := data[n];
          assert data == data[..n] + [rv];
          data := data[..n];
          Up(ii);
          return rv, true;
        }
      }
      rv := data[n];
      assert data == data[..n] + [rv];
      assert rv == old(data[ii]) by {
        if n == ii {
          assert data == old(data);
        }
      }
      data := data[..n];
      return rv, true;
    }

    method Fix(ii: int, newValue: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (ii < 0 || ii >= old(|data|)) ==> !ok && data == old(data)
      ensures (0 <= ii < old(|data|)) ==>
        ok && |data| == old(|data|) &&
        multiset(data) == old(multiset(data)) - multiset{old(data[ii])} + multiset{newValue}
    {
      if ii < 0 || ii >= |data| {
        return false;
      }
      ghost var d0 := data;
      data := data[ii := newValue];
      forall k | 1 <= k < |data| && DParent(d, k) == ii
        ensures ii > 0 ==> data[DParent(d, ii)] <= data[k]
      {
        if ii > 0 {
          DParentBounds(d, ii);
          DParentBounds(d, k);
          assert d0[DParent(d, ii)] <= d0[ii] <= d0[k];
        }
      }
      var moved := Down(ii, |data|);
      if !moved {
        Up(ii);
      }
      return true;
    }

    method Truncate()
      requires Valid()
      modifies this
      ensures Valid() && data == []
    {
      data := [];
    }

    // Mirrors multiway_pq.go:Heapify(n, i) — restores the subtree rooted at i
    // assuming every node > i already satisfies heap order below it.
    method Heapify(n: int, i: int)
      requires d >= 2 && 0 <= i < n <= |data|
      requires SuffixDHeap(data, d, n, i + 1)
      modifies this
      ensures |data| == old(|data|) && data[n..] == old(data[n..])
      ensures multiset(data) == old(multiset(data))
      ensures SuffixDHeap(data, d, n, i)
      ensures forall x :: 0 <= x < |data| && !InSubtree(d, i, x) ==> data[x] == old(data[x])
      ensures data[i] == old(data[i]) || (exists c :: 1 <= c < n && DParent(d, c) == i && data[i] == old(data[c]))
      decreases n - i
    {
      var j := SmallestChild(i, n);
      if j != -1 && data[j] < data[i] {
        var smallest := j;
        ghost var before := data;
        SwapPreservesMultiset(data, i, smallest);
        data := data[i := data[smallest]][smallest := data[i]];
        forall c | 1 <= c < n && DParent(d, c) >= smallest + 1
          ensures data[DParent(d, c)] <= data[c]
        {
          assert c > DParent(d, c) > smallest > i;
        }
        ghost var afterSwap := data;
        Heapify(n, smallest);

        forall x | 0 <= x < |data| && !InSubtree(d, i, x)
          ensures data[x] == before[x]
        {
          assert InSubtree(d, i, smallest);
          if InSubtree(d, smallest, x) {
            InSubtreeTrans(d, i, smallest, x);
          }
          assert !InSubtree(d, smallest, x);
          assert x != i && x != smallest;
        }
        assert !InSubtree(d, smallest, i);
        assert data[i] == afterSwap[i] == before[smallest];

        forall c | 1 <= c < n && DParent(d, c) >= i
          ensures data[DParent(d, c)] <= data[c]
        {
          var p := DParent(d, c);
          if p >= smallest {
            // Covered by SuffixDHeap(data, d, n, smallest).
          } else if p > i {
            assert !InSubtree(d, smallest, p);
            assert c != smallest;
            assert !InSubtree(d, smallest, c);
            assert data[p] == afterSwap[p] == before[p];
            assert data[c] == afterSwap[c] == before[c];
          } else {
            assert p == i;
            if c == smallest {
              if data[smallest] == afterSwap[smallest] {
                assert data[i] == before[smallest] <= before[i] == data[smallest];
              } else {
                var gc :| 1 <= gc < n && DParent(d, gc) == smallest && data[smallest] == afterSwap[gc];
                assert gc > smallest > i;
                assert before[smallest] <= before[gc] == afterSwap[gc];
                assert data[i] <= data[smallest];
              }
            } else {
              assert !InSubtree(d, smallest, c);
              assert data[c] == afterSwap[c] == before[c];
              assert data[i] == before[smallest] <= before[c];
            }
          }
        }
      }
    }

    // Mirrors the documented AppendHeap + bottom-up Heapify idiom in multiway_pq.go:333.
    method AppendAndHeapify(batch: seq<int>)
      requires Valid()
      modifies this
      ensures Valid() && multiset(data) == old(multiset(data)) + multiset(batch)
    {
      data := data + batch;
      var n := |data|;
      if n >= 2 {
        var i := DParent(d, n - 1);
        DParentBounds(d, n - 1);
        assert d * (i + 1) + 1 >= n;
        // Initially SuffixDHeap(data, d, n, i + 1) holds vacuously: no index < n has parent >= i + 1.
        forall c | 1 <= c < n && DParent(d, c) >= i + 1
          ensures data[DParent(d, c)] <= data[c]
        {
          DParentBounds(d, c);
          assert c >= d * (i + 1) + 1 >= n;
        }
        while i >= 0
          invariant -1 <= i < n
          invariant |data| == n
          invariant multiset(data) == old(multiset(data)) + multiset(batch)
          invariant SuffixDHeap(data, d, n, i + 1)
          decreases i + 1
        {
          Heapify(n, i);
          i := i - 1;
        }
      }
    }
  }
}
