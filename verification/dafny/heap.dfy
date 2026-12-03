// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 0 Dafny model for pluto/heap (heap/heap.go):
// exact 0-based binary min-heap operations (Push, Pop, Peek, Delete, Fix,
// up, down), verified for heap-order preservation, multiset refinement,
// out-of-range safety, and total termination.

include "../specs/common.dfy"

module HeapModel {
  import opened PlutoSpecs

  // Unified single-node violation predicate on prefix s[..n]:
  // every parent-child edge not incident to `bad` holds, and `bad`'s parent
  // (if any) is <= `bad`'s children (the bridge across `bad`).
  ghost predicate AlmostMinHeapAt(s: seq<int>, n: int, bad: int)
    requires 0 <= n <= |s|
    requires 0 <= bad < n
  {
    (forall k :: 1 <= k < n && k != bad && Parent(k) != bad ==> s[Parent(k)] <= s[k]) &&
    (bad > 0 && LeftChild(bad) < n ==> s[Parent(bad)] <= s[LeftChild(bad)]) &&
    (bad > 0 && RightChild(bad) < n ==> s[Parent(bad)] <= s[RightChild(bad)])
  }

  // Upward-only violation at `bad`: `bad` is already <= its children.
  ghost predicate AlmostMinHeapUp(s: seq<int>, bad: int)
    requires 0 <= bad < |s|
  {
    AlmostMinHeapAt(s, |s|, bad) &&
    (LeftChild(bad) < |s| ==> s[bad] <= s[LeftChild(bad)]) &&
    (RightChild(bad) < |s| ==> s[bad] <= s[RightChild(bad)])
  }

  // Downward-only violation at `bad` in s[..n]: `bad`'s parent is already <= `bad`.
  ghost predicate AlmostMinHeapDown(s: seq<int>, n: int, bad: int)
    requires 0 <= n <= |s|
    requires 0 <= bad < n
  {
    AlmostMinHeapAt(s, n, bad) &&
    (bad > 0 ==> s[Parent(bad)] <= s[bad])
  }

  lemma ParentOfChildren(i: int)
    requires i >= 0
    ensures Parent(LeftChild(i)) == i
    ensures Parent(RightChild(i)) == i
  {}

  lemma DownStepLemma(s: seq<int>, n: int, i: int, j: int)
    requires 0 <= n <= |s|
    requires 0 <= i < j < n
    requires j == LeftChild(i) || j == RightChild(i)
    requires AlmostMinHeapAt(s, n, i)
    requires s[j] < s[i]
    requires LeftChild(i) < n ==> s[j] <= s[LeftChild(i)]
    requires RightChild(i) < n ==> s[j] <= s[RightChild(i)]
    ensures AlmostMinHeapDown(s[i := s[j]][j := s[i]], n, j)
  {
    var s' := s[i := s[j]][j := s[i]];
    assert s'[i] == s[j] && s'[j] == s[i];
    assert Parent(j) == i;
    forall k | 1 <= k < n && k != j && Parent(k) != j
      ensures s'[Parent(k)] <= s'[k]
    {
      if k == i {
        // Parent(i) <= s[j] == s'[i] from bridge in AlmostMinHeapAt(s, n, i).
      } else if Parent(k) == i {
        // k is the other child of i; s'[i] == s[j] <= s[k] == s'[k].
        assert k == LeftChild(i) || k == RightChild(i);
      } else {
        assert Parent(k) != i && k != i;
      }
    }
    if LeftChild(j) < n {
      assert Parent(LeftChild(j)) == j;
      assert s[j] <= s[LeftChild(j)];
    }
    if RightChild(j) < n {
      assert Parent(RightChild(j)) == j;
      assert s[j] <= s[RightChild(j)];
    }
  }

  class IntHeap {
    var data: seq<int>

    ghost predicate Valid()
      reads this
    {
      IsMinHeap(data)
    }

    constructor ()
      ensures Valid()
      ensures data == []
      ensures multiset(data) == multiset{}
    {
      data := [];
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
              if |data| == 0 then !ok && v == 0
              else ok && v == data[0] && (forall k :: 0 <= k < |data| ==> v <= data[k])
    {
      if |data| == 0 then (0, false)
      else
        MinHeapRootIsMinAll(data);
        (data[0], true)
    }

    // Mirrors heap.go's up(j): note Pluto's `compare(data[j], data[i]) > 0`
    // (strictly greater breaks; equal still swaps up). Modeling the exact
    // Pluto condition keeps traces identical.
    method Up(j0: int)
      requires 0 <= j0 < |data|
      requires AlmostMinHeapUp(data, j0)
      modifies this
      ensures Valid()
      ensures |data| == old(|data|)
      ensures multiset(data) == old(multiset(data))
    {
      var j := j0;
      while j > 0
        invariant 0 <= j < |data|
        invariant |data| == old(|data|)
        invariant multiset(data) == old(multiset(data))
        invariant AlmostMinHeapUp(data, j)
        decreases j
      {
        var i := (j - 1) / 2;
        if data[j] > data[i] {
          break;
        }
        ParentOfChildren(i);
        ParentOfChildren(j);
        if i > 0 {
          ParentOfChildren(Parent(i));
        }
        SwapPreservesMultiset(data, i, j);
        data := data[i := data[j]][j := data[i]];
        j := i;
      }
    }

    // Mirrors heap.go's down(i0, n). Accepts the general AlmostMinHeapAt
    // precondition (used by Delete and Fix as well as Pop):
    //  - if Down moves at least once (moved == true), the entire prefix
    //    data[..n] becomes a valid min-heap;
    //  - if Down does not move (moved == false), data is unchanged and
    //    data[i0] <= its children (so AlmostMinHeapUp holds on data[..n]).
    method Down(i0: int, n: int) returns (moved: bool)
      requires 0 <= n <= |data|
      requires n == 0 || (0 <= i0 < n && AlmostMinHeapAt(data, n, i0))
      modifies this
      ensures |data| == old(|data|)
      ensures data[n..] == old(data[n..])
      ensures multiset(data[..n]) == old(multiset(data[..n]))
      ensures multiset(data) == old(multiset(data))
      ensures moved ==> IsMinHeap(data[..n])
      ensures !moved ==> data == old(data) && (n == 0 || AlmostMinHeapUp(data[..n], i0))
    {
      if n == 0 {
        return false;
      }
      var i := i0;
      while true
        invariant i0 <= i < n
        invariant |data| == old(|data|)
        invariant data[n..] == old(data[n..])
        invariant multiset(data[..n]) == old(multiset(data[..n]))
        invariant multiset(data) == old(multiset(data))
        invariant i == i0 ==> data == old(data) && AlmostMinHeapAt(data, n, i0)
        invariant i > i0 ==> AlmostMinHeapDown(data, n, i)
        decreases n - i
      {
        var j1 := 2 * i + 1;
        if j1 >= n {
          break;
        }
        var j := j1;
        var j2 := j1 + 1;
        if j2 < n && data[j2] < data[j1] {
          j := j2;
        }
        if data[j] >= data[i] {
          break;
        }
        DownStepLemma(data, n, i, j);
        ghost var oldPrefix := data[..n];
        SwapPreservesMultiset(oldPrefix, i, j);
        SwapPreservesMultiset(data, i, j);
        data := data[i := data[j]][j := data[i]];
        assert data[..n] == oldPrefix[i := oldPrefix[j]][j := oldPrefix[i]];
        i := j;
      }
      if i == i0 {
        ParentOfChildren(i0);
      } else {
        assert forall k :: 1 <= k < n ==> data[Parent(k)] <= data[k] by {
          forall k | 1 <= k < n
            ensures data[Parent(k)] <= data[k]
          {
            if Parent(k) == i {
              assert k == LeftChild(i) || k == RightChild(i);
            }
          }
        }
      }
      return i > i0;
    }

    method Push(x: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures |data| == old(|data|) + 1
      ensures multiset(data) == old(multiset(data)) + multiset{x}
    {
      data := data + [x];
      Up(|data| - 1);
    }

    method Pop() returns (rv: int, found: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(|data|) == 0 ==> !found && rv == 0 && data == []
      ensures old(|data|) > 0 ==>
        found &&
        |data| == old(|data|) - 1 &&
        (forall k :: 0 <= k < old(|data|) ==> rv <= old(data[k])) &&
        multiset(data) + multiset{rv} == old(multiset(data))
    {
      if |data| == 0 {
        return 0, false;
      }
      MinHeapRootIsMinAll(data);
      var n := |data| - 1;
      SwapPreservesMultiset(data, 0, n);
      data := data[0 := data[n]][n := data[0]];
      assert data[n] == old(data[0]);
      if n > 0 {
        var _ := Down(0, n);
      }
      rv := data[n];
      assert data == data[..n] + [rv];
      data := data[..n];
      return rv, true;
    }

    method Delete(ii: int) returns (rv: int, found: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (ii < 0 || ii >= old(|data|)) ==> !found && rv == 0 && data == old(data)
      ensures (0 <= ii < old(|data|)) ==>
        found &&
        rv == old(data[ii]) &&
        |data| == old(|data|) - 1 &&
        multiset(data) + multiset{rv} == old(multiset(data))
    {
      if ii < 0 || ii >= |data| {
        return 0, false;
      }
      var n := |data| - 1;
      if n != ii {
        ParentOfChildren(ii);
        SwapPreservesMultiset(data, ii, n);
        data := data[ii := data[n]][n := data[ii]];
        var moved := Down(ii, n);
        if !moved {
          var tail := data[n];
          assert data == data[..n] + [tail];
          data := data[..n];
          Up(ii);
          return tail, true;
        }
      }
      rv := data[n];
      assert data == data[..n] + [rv];
      data := data[..n];
      return rv, true;
    }

    method Fix(ii: int, newValue: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (ii < 0 || ii >= old(|data|)) ==> !ok && data == old(data)
      ensures (0 <= ii < old(|data|)) ==>
        ok &&
        |data| == old(|data|) &&
        multiset(data) == old(multiset(data)) - multiset{old(data[ii])} + multiset{newValue}
    {
      if ii < 0 || ii >= |data| {
        return false;
      }
      ParentOfChildren(ii);
      data := data[ii := newValue];
      var moved := Down(ii, |data|);
      if !moved {
        Up(ii);
      }
      return true;
    }
  }
}
