// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Generic binary min-heap over an abstract total preorder `le`, shared by the
// Phase 5 models (stable_pq). It is the type-generic form of dafny/heap.dfy:
// the same representation invariant, the same "single violated node" proof
// predicates, and the same up/down arguments, with `<=` replaced by `le`.
//
// Proves for every operation: heap-order preservation, exact multiset
// refinement, the root being a least element, and total termination.

module BHeap {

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

  // `le` is reflexive, transitive, and total — a total preorder.
  ghost predicate IsTotalPreorder<T(!new)>(le: (T, T) -> bool) {
    (forall a: T :: le(a, a)) &&
    (forall a: T, b: T, c: T :: le(a, b) && le(b, c) ==> le(a, c)) &&
    (forall a: T, b: T :: le(a, b) || le(b, a))
  }

  ghost predicate IsHeap<T(!new)>(s: seq<T>, le: (T, T) -> bool) {
    forall i :: 1 <= i < |s| ==> le(s[Parent(i)], s[i])
  }

  ghost predicate SortedBy<T(!new)>(s: seq<T>, le: (T, T) -> bool) {
    forall i, j :: 0 <= i < j < |s| ==> le(s[i], s[j])
  }

  // Heap order on s[..n] with a single allowed violation at `bad`: every
  // parent/child edge not incident to `bad` holds, and `bad`'s parent (if any)
  // is <= `bad`'s children (the bridge across `bad`).
  ghost predicate HeapAt<T(!new)>(s: seq<T>, le: (T, T) -> bool, n: int, bad: int)
    requires 0 <= n <= |s| && 0 <= bad < n
  {
    (forall k :: 1 <= k < n && k != bad && Parent(k) != bad ==> le(s[Parent(k)], s[k])) &&
    (bad > 0 && LeftChild(bad) < n ==> le(s[Parent(bad)], s[LeftChild(bad)])) &&
    (bad > 0 && RightChild(bad) < n ==> le(s[Parent(bad)], s[RightChild(bad)]))
  }

  // Upward-only violation at `bad`: `bad` is already <= its children.
  ghost predicate HeapUp<T(!new)>(s: seq<T>, le: (T, T) -> bool, bad: int)
    requires 0 <= bad < |s|
  {
    HeapAt(s, le, |s|, bad) &&
    (LeftChild(bad) < |s| ==> le(s[bad], s[LeftChild(bad)])) &&
    (RightChild(bad) < |s| ==> le(s[bad], s[RightChild(bad)]))
  }

  // Downward-only violation at `bad` in s[..n]: `bad`'s parent is <= `bad`.
  ghost predicate HeapDown<T(!new)>(s: seq<T>, le: (T, T) -> bool, n: int, bad: int)
    requires 0 <= n <= |s| && 0 <= bad < n
  {
    HeapAt(s, le, n, bad) &&
    (bad > 0 ==> le(s[Parent(bad)], s[bad]))
  }

  lemma ParentOfChildren(i: int)
    requires i >= 0
    ensures Parent(LeftChild(i)) == i
    ensures Parent(RightChild(i)) == i
  {
  }

  lemma SwapMs<T(!new)>(s: seq<T>, i: int, j: int)
    requires 0 <= i < |s| && 0 <= j < |s|
    ensures multiset(s[i := s[j]][j := s[i]]) == multiset(s)
  {
    var s1 := s[i := s[j]];
    var s2 := s1[j := s[i]];
    if i == j {
      assert s2 == s;
    } else {
      assert multiset(s1) == multiset(s) - multiset{s[i]} + multiset{s[j]};
      assert multiset(s2) == multiset(s1) - multiset{s1[j]} + multiset{s[i]};
    }
  }

  // Every element of a valid heap is >= the root s[0].
  lemma RootLeast<T(!new)>(s: seq<T>, le: (T, T) -> bool, k: int)
    requires IsTotalPreorder(le) && IsHeap(s, le) && 0 <= k < |s|
    ensures le(s[0], s[k])
    decreases k
  {
    if k > 0 {
      var p := Parent(k);
      assert 0 <= p < k;
      RootLeast(s, le, p);
      assert le(s[0], s[p]) && le(s[p], s[k]);
    }
  }

  lemma RootLeastAll<T(!new)>(s: seq<T>, le: (T, T) -> bool)
    requires IsTotalPreorder(le) && IsHeap(s, le) && |s| > 0
    ensures forall y :: y in multiset(s) ==> le(s[0], y)
  {
    var k :| 0 <= k < |s| && s[k] == s[0];
    RootLeast(s, le, k);
    forall y | y in multiset(s)
      ensures le(s[0], y)
    {
      var idx :| 0 <= idx < |s| && s[idx] == y;
      RootLeast(s, le, idx);
    }
  }

  lemma SortedAppend<T(!new)>(s: seq<T>, le: (T, T) -> bool, x: T)
    requires IsTotalPreorder(le) && SortedBy(s, le)
    requires forall m :: 0 <= m < |s| ==> le(s[m], x)
    ensures SortedBy(s + [x], le)
  {
    forall i, j | 0 <= i < j < |s| + 1
      ensures le((s + [x])[i], (s + [x])[j])
    {
      if j == |s| {
        assert (s + [x])[j] == x && (s + [x])[i] == s[i];
      }
    }
  }

  // One sift-down step: swapping `i` with its smaller child `j` leaves a
  // downward-only violation at `j`.
  lemma DownStep<T(!new)>(s: seq<T>, le: (T, T) -> bool, n: int, i: int, j: int)
    requires IsTotalPreorder(le)
    requires 0 <= n <= |s| && 0 <= i < j < n
    requires j == LeftChild(i) || j == RightChild(i)
    requires HeapAt(s, le, n, i)
    requires !le(s[i], s[j])
    requires LeftChild(i) < n ==> le(s[j], s[LeftChild(i)])
    requires RightChild(i) < n ==> le(s[j], s[RightChild(i)])
    ensures HeapDown(s[i := s[j]][j := s[i]], le, n, j)
  {
    var s' := s[i := s[j]][j := s[i]];
    assert s'[i] == s[j] && s'[j] == s[i];
    assert Parent(j) == i;
    forall k | 1 <= k < n && k != j && Parent(k) != j
      ensures le(s'[Parent(k)], s'[k])
    {
      if k == i {
        // s'[Parent(i)] == s[Parent(i)] <= s[j] == s'[i], from the bridge in HeapAt(s, le, n, i).
      } else if Parent(k) == i {
        // k is the other child of i; s'[i] == s[j] <= s[k] == s'[k].
        assert k == LeftChild(i) || k == RightChild(i);
      } else {
        assert Parent(k) != i && k != i;
      }
    }
    if LeftChild(j) < n {
      assert Parent(LeftChild(j)) == j;
      assert le(s[j], s[LeftChild(j)]);
    }
    if RightChild(j) < n {
      assert Parent(RightChild(j)) == j;
      assert le(s[j], s[RightChild(j)]);
    }
  }

  class Heap<T(!new)> {
    const le: (T, T) -> bool
    var data: seq<T>

    constructor (order: (T, T) -> bool)
      ensures le == order && data == []
    {
      le := order;
      data := [];
    }

    ghost predicate Valid()
      reads this
    {
      IsHeap(data, le)
    }

    function Len(): int
      reads this
    {
      |data|
    }

    // The least element. Requires a non-empty heap.
    function Head(): T
      requires IsTotalPreorder(le) && Valid() && |data| > 0
      reads this
      ensures forall y :: y in multiset(data) ==> le(Head(), y)
    {
      RootLeastAll(data, le);
      data[0]
    }

    // Mirrors heap.go:up.
    method Up(j0: int)
      requires IsTotalPreorder(le) && 0 <= j0 < |data| && HeapUp(data, le, j0)
      modifies this
      ensures Valid() && |data| == old(|data|) && multiset(data) == old(multiset(data))
    {
      var j := j0;
      while j > 0
        invariant 0 <= j < |data| && |data| == old(|data|)
        invariant multiset(data) == old(multiset(data))
        invariant HeapUp(data, le, j)
        decreases j
      {
        var i := (j - 1) / 2;
        if !le(data[j], data[i]) {
          break;
        }
        ParentOfChildren(i);
        ParentOfChildren(j);
        if i > 0 {
          ParentOfChildren(Parent(i));
        }
        SwapMs(data, i, j);
        data := data[i := data[j]][j := data[i]];
        j := i;
      }
    }

    // Mirrors heap.go:down. If it moved at least once the whole prefix is a
    // valid heap; otherwise data is unchanged and `i0` is upward-consistent.
    method Down(i0: int, n: int) returns (moved: bool)
      requires IsTotalPreorder(le) && 0 <= n <= |data|
      requires n == 0 || (0 <= i0 < n && HeapAt(data, le, n, i0))
      modifies this
      ensures |data| == old(|data|) && data[n..] == old(data[n..])
      ensures multiset(data[..n]) == old(multiset(data[..n]))
      ensures multiset(data) == old(multiset(data))
      ensures moved ==> IsHeap(data[..n], le)
      ensures !moved ==> data == old(data) && (n == 0 || HeapUp(data[..n], le, i0))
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
        invariant i == i0 ==> data == old(data) && HeapAt(data, le, n, i0)
        invariant i > i0 ==> HeapDown(data, le, n, i)
        decreases n - i
      {
        var j1 := 2 * i + 1;
        if j1 >= n {
          break;
        }
        var j := j1;
        var j2 := j1 + 1;
        if j2 < n && !le(data[j1], data[j2]) {
          j := j2;
        }
        if le(data[i], data[j]) {
          break;
        }
        DownStep(data, le, n, i, j);
        ghost var oldPrefix := data[..n];
        SwapMs(oldPrefix, i, j);
        SwapMs(data, i, j);
        data := data[i := data[j]][j := data[i]];
        assert data[..n] == oldPrefix[i := oldPrefix[j]][j := oldPrefix[i]];
        i := j;
      }
      if i == i0 {
        ParentOfChildren(i0);
      } else {
        assert forall k :: 1 <= k < n ==> le(data[Parent(k)], data[k]) by {
          forall k | 1 <= k < n
            ensures le(data[Parent(k)], data[k])
          {
            if Parent(k) == i {
              assert k == LeftChild(i) || k == RightChild(i);
            }
          }
        }
      }
      return i > i0;
    }

    method Push(x: T)
      requires IsTotalPreorder(le) && Valid()
      modifies this
      ensures Valid() && |data| == old(|data|) + 1
      ensures multiset(data) == old(multiset(data)) + multiset{x}
    {
      data := data + [x];
      Up(|data| - 1);
    }

    // Removes the root. `ok` is false (and nothing changes) when empty.
    method Pop() returns (ok: bool)
      requires IsTotalPreorder(le) && Valid()
      modifies this
      ensures Valid()
      ensures old(|data|) == 0 ==> !ok && data == old(data)
      ensures old(|data|) > 0 ==>
        ok && |data| == old(|data|) - 1 &&
        multiset(data) + multiset{old(data[0])} == old(multiset(data)) &&
        (forall y :: y in old(multiset(data)) ==> le(old(data[0]), y))
    {
      if |data| == 0 {
        return false;
      }
      RootLeastAll(data, le);
      var n := |data| - 1;
      SwapMs(data, 0, n);
      data := data[0 := data[n]][n := data[0]];
      assert data[n] == old(data[0]);
      if n > 0 {
        var _ := Down(0, n);
      }
      assert data == data[..n] + [old(data[0])];
      SwapMs(old(data), 0, n);
      data := data[..n];
      return true;
    }

    // Removes position `ii`. `ok` is false (and nothing changes) if out of range.
    method Delete(ii: int) returns (ok: bool)
      requires IsTotalPreorder(le) && Valid()
      modifies this
      ensures Valid()
      ensures (ii < 0 || ii >= old(|data|)) ==> !ok && data == old(data)
      ensures (0 <= ii < old(|data|)) ==>
        ok && |data| == old(|data|) - 1 &&
        multiset(data) + multiset{old(data[ii])} == old(multiset(data))
    {
      if ii < 0 || ii >= |data| {
        return false;
      }
      var n := |data| - 1;
      if n != ii {
        ParentOfChildren(ii);
        ghost var d0 := data;
        SwapMs(data, ii, n);
        data := data[ii := data[n]][n := data[ii]];
        assert data[n] == d0[ii];
        assert multiset(data) == multiset(d0);
        ghost var d1 := data;
        var moved := Down(ii, n);
        assert data[n..] == d1[n..];
        assert data[n] == d0[ii];
        assert multiset(data[..n]) == multiset(d1[..n]);
        if !moved {
          var tail := data[n];
          assert data == data[..n] + [tail];
          data := data[..n];
          Up(ii);
          return true;
        }
      }
      assert data == data[..n] + [data[n]];
      assert data[n] == old(data[ii]) by {
        if n == ii {
          assert data == old(data);
        }
      }
      SwapMs(old(data), ii, n);
      data := data[..n];
      return true;
    }

    // Replaces position `ii` and re-sifts. `ok` is false if out of range.
    method Fix(ii: int, newValue: T) returns (ok: bool)
      requires IsTotalPreorder(le) && Valid()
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
      ParentOfChildren(ii);
      data := data[ii := newValue];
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

    // Removes every element and returns them in sorted order.
    method Drain() returns (out: seq<T>)
      requires IsTotalPreorder(le) && Valid()
      modifies this
      ensures Valid() && data == []
      ensures SortedBy(out, le) && multiset(out) == old(multiset(data))
    {
      out := [];
      while |data| > 0
        invariant Valid()
        invariant SortedBy(out, le)
        invariant multiset(out) + multiset(data) == old(multiset(data))
        invariant forall a :: 0 <= a < |out| ==> forall y :: y in multiset(data) ==> le(out[a], y)
        decreases |data|
      {
        RootLeastAll(data, le);
        var removed := data[0];
        assert forall y :: y in multiset(data) ==> le(removed, y);
        forall a | 0 <= a < |out|
          ensures le(out[a], removed)
        {
          assert removed in multiset(data);
        }
        SortedAppend(out, le, removed);
        var _ := Pop();
        out := out + [removed];
      }
    }
  }
}
