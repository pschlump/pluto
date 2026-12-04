// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 4 Dafny model for pluto/ordering (ordering/ordering.go):
// verifies:
//   - comparator combinator total-order preservation (Natural, AllEqual,
//     Reverse, Then, ByKey, Lexicographical);
//   - Min / Max (retaining first equal extremum), IsOrdered, IsStrictlyOrdered;
//   - bounded worst-first max-heap top-k selection (LeastOf and GreatestOf):
//     exact O(k) heap invariant, sub-multiset + discarded-bound invariant,
//     sorted output containing the exact min(k, n) least/greatest elements,
//     and total termination.

include "../specs/common.dfy"

module OrderingModel {
  import opened PlutoSpecs

  // -------------------------------------------------------------------------
  // 1. Comparator combinators preserve IsTotalOrder
  // -------------------------------------------------------------------------

  function AllEqualCmp<T(!new)>(): (T, T) -> int {
    (a, b) => 0
  }

  function ReverseCmp<T(!new)>(c: (T, T) -> int): (T, T) -> int {
    (a, b) => c(b, a)
  }

  function ThenCmp<T(!new)>(primary: (T, T) -> int, secondary: (T, T) -> int): (T, T) -> int {
    (a, b) =>
      var r := primary(a, b);
      if r != 0 then r else secondary(a, b)
  }

  function ByKeyCmp<T(!new), K(!new)>(key: T -> K, keyOrder: (K, K) -> int): (T, T) -> int {
    (a, b) => keyOrder(key(a), key(b))
  }

  function LexCmpFrom<T(!new)>(elem: (T, T) -> int, a: seq<T>, b: seq<T>, idx: int): int
    requires 0 <= idx
    decreases (if |a| < |b| then |a| else |b|) - idx + 1
  {
    if idx >= |a| || idx >= |b| then CmpInt(|a|, |b|)
    else
      var r := elem(a[idx], b[idx]);
      if r != 0 then r else LexCmpFrom(elem, a, b, idx + 1)
  }

  function LexCmp<T(!new)>(elem: (T, T) -> int): (seq<T>, seq<T>) -> int {
    (a, b) => LexCmpFrom(elem, a, b, 0)
  }

  lemma AllEqualIsTotalOrder<T(!new)>()
    ensures IsTotalOrder(AllEqualCmp<T>())
  {}

  lemma ReversePreservesTotalOrder<T(!new)>(c: (T, T) -> int)
    requires IsTotalOrder(c)
    ensures IsTotalOrder(ReverseCmp(c))
  {}

  lemma ThenPreservesTotalOrder<T(!new)>(p: (T, T) -> int, s: (T, T) -> int)
    requires IsTotalOrder(p) && IsTotalOrder(s)
    ensures IsTotalOrder(ThenCmp(p, s))
  {}

  lemma ByKeyPreservesTotalOrder<T(!new), K(!new)>(key: T -> K, ko: (K, K) -> int)
    requires IsTotalOrder(ko)
    ensures IsTotalOrder(ByKeyCmp(key, ko))
  {}

  lemma LexCmpFromLaws<T(!new)>(elem: (T, T) -> int, a: seq<T>, b: seq<T>, c: seq<T>, idx: int)
    requires IsTotalOrder(elem) && idx >= 0
    ensures LexCmpFrom(elem, a, a, idx) == 0
    ensures LexCmpFrom(elem, a, b, idx) < 0 <==> LexCmpFrom(elem, b, a, idx) > 0
    ensures LexCmpFrom(elem, a, b, idx) == 0 <==> LexCmpFrom(elem, b, a, idx) == 0
    ensures LexCmpFrom(elem, a, b, idx) <= 0 && LexCmpFrom(elem, b, c, idx) <= 0 ==> LexCmpFrom(elem, a, c, idx) <= 0
    ensures LexCmpFrom(elem, a, b, idx) < 0 && LexCmpFrom(elem, b, c, idx) <= 0 ==> LexCmpFrom(elem, a, c, idx) < 0
    ensures LexCmpFrom(elem, a, b, idx) <= 0 && LexCmpFrom(elem, b, c, idx) < 0 ==> LexCmpFrom(elem, a, c, idx) < 0
    decreases (if |a| >= |b| && |a| >= |c| then |a| else if |b| >= |c| then |b| else |c|) - idx + 1
  {
    if idx < |a| && idx < |b| && idx < |c| {
      var ab := elem(a[idx], b[idx]);
      var bc := elem(b[idx], c[idx]);
      if ab == 0 && bc == 0 {
        LexCmpFromLaws(elem, a, b, c, idx + 1);
      }
    } else if idx < |a| && idx < |b| {
      if elem(a[idx], b[idx]) == 0 {
        LexCmpFromLaws(elem, a, b, c, idx + 1);
      }
    }
  }

  lemma LexPreservesTotalOrder<T(!new)>(elem: (T, T) -> int)
    requires IsTotalOrder(elem)
    ensures IsTotalOrder(LexCmp(elem))
  {
    forall a: seq<T>, b: seq<T>, c: seq<T>
      ensures LexCmp(elem)(a, a) == 0
      ensures LexCmp(elem)(a, b) < 0 <==> LexCmp(elem)(b, a) > 0
      ensures LexCmp(elem)(a, b) == 0 <==> LexCmp(elem)(b, a) == 0
      ensures LexCmp(elem)(a, b) <= 0 && LexCmp(elem)(b, c) <= 0 ==> LexCmp(elem)(a, c) <= 0
      ensures LexCmp(elem)(a, b) < 0 && LexCmp(elem)(b, c) <= 0 ==> LexCmp(elem)(a, c) < 0
      ensures LexCmp(elem)(a, b) <= 0 && LexCmp(elem)(b, c) < 0 ==> LexCmp(elem)(a, c) < 0
    {
      LexCmpFromLaws(elem, a, b, c, 0);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Min, Max, IsOrdered, IsStrictlyOrdered (specialized to int)
  // -------------------------------------------------------------------------

  method MinSeq(values: seq<int>) returns (rv: int, found: bool)
    ensures |values| == 0 ==> !found && rv == 0
    ensures |values| > 0 ==>
      found && rv in values && (forall k :: 0 <= k < |values| ==> rv <= values[k])
  {
    if |values| == 0 {
      return 0, false;
    }
    rv := values[0];
    var i := 1;
    while i < |values|
      invariant 1 <= i <= |values|
      invariant rv in values[..i]
      invariant forall k :: 0 <= k < i ==> rv <= values[k]
      decreases |values| - i
    {
      if values[i] < rv {
        rv := values[i];
      }
      i := i + 1;
    }
    return rv, true;
  }

  method MaxSeq(values: seq<int>) returns (rv: int, found: bool)
    ensures |values| == 0 ==> !found && rv == 0
    ensures |values| > 0 ==>
      found && rv in values && (forall k :: 0 <= k < |values| ==> values[k] <= rv)
  {
    if |values| == 0 {
      return 0, false;
    }
    rv := values[0];
    var i := 1;
    while i < |values|
      invariant 1 <= i <= |values|
      invariant rv in values[..i]
      invariant forall k :: 0 <= k < i ==> values[k] <= rv
      decreases |values| - i
    {
      if values[i] > rv {
        rv := values[i];
      }
      i := i + 1;
    }
    return rv, true;
  }

  method IsOrderedSeq(values: seq<int>, strict: bool) returns (ok: bool)
    ensures !strict ==> (ok <==> SortedInt(values))
    ensures strict ==> (ok <==> (forall i, j :: 0 <= i < j < |values| ==> values[i] < values[j]))
  {
    if |values| <= 1 {
      return true;
    }
    var i := 1;
    while i < |values|
      invariant 1 <= i <= |values|
      invariant !strict ==> SortedInt(values[..i])
      invariant strict ==> (forall a, b :: 0 <= a < b < i ==> values[a] < values[b])
      decreases |values| - i
    {
      if values[i - 1] > values[i] || (strict && values[i - 1] == values[i]) {
        return false;
      }
      i := i + 1;
    }
    return true;
  }

  // -------------------------------------------------------------------------
  // 3. Bounded worst-first max-heap top-k: LeastOf & GreatestOf
  // -------------------------------------------------------------------------

  ghost predicate IsMaxHeap(s: seq<int>) {
    forall i :: 1 <= i < |s| ==> s[Parent(i)] >= s[i]
  }

  lemma MaxHeapRootIsMax(s: seq<int>, k: int)
    requires IsMaxHeap(s) && 0 <= k < |s|
    ensures s[k] <= s[0]
    decreases k
  {
    if k > 0 {
      MaxHeapRootIsMax(s, Parent(k));
    }
  }

  lemma MaxHeapRootIsMaxAll(s: seq<int>)
    requires IsMaxHeap(s) && |s| > 0
    ensures forall k :: 0 <= k < |s| ==> s[k] <= s[0]
  {
    forall k | 0 <= k < |s|
      ensures s[k] <= s[0]
    {
      MaxHeapRootIsMax(s, k);
    }
  }

  // Mirrors ordering.go:up (max-heap sift up).
  method MaxHeapUp(s0: seq<int>, idx0: int) returns (s: seq<int>)
    requires 0 <= idx0 < |s0|
    requires forall k :: 1 <= k < |s0| && k != idx0 ==> s0[Parent(k)] >= s0[k]
    requires idx0 > 0 && LeftChild(idx0) < |s0| ==> s0[Parent(idx0)] >= s0[LeftChild(idx0)]
    requires idx0 > 0 && RightChild(idx0) < |s0| ==> s0[Parent(idx0)] >= s0[RightChild(idx0)]
    ensures |s| == |s0| && multiset(s) == multiset(s0) && IsMaxHeap(s)
  {
    s := s0;
    var index := idx0;
    while index > 0
      invariant 0 <= index < |s| && |s| == |s0| && multiset(s) == multiset(s0)
      invariant forall k :: 1 <= k < |s| && k != index ==> s[Parent(k)] >= s[k]
      invariant index > 0 && LeftChild(index) < |s| ==> s[Parent(index)] >= s[LeftChild(index)]
      invariant index > 0 && RightChild(index) < |s| ==> s[Parent(index)] >= s[RightChild(index)]
      decreases index
    {
      var p := (index - 1) / 2;
      if s[p] >= s[index] {
        return s;
      }
      assert Parent(LeftChild(p)) == p && Parent(RightChild(p)) == p;
      if p > 0 {
        assert Parent(LeftChild(Parent(p))) == Parent(p) && Parent(RightChild(Parent(p))) == Parent(p);
      }
      SwapPreservesMultiset(s, p, index);
      s := s[p := s[index]][index := s[p]];
      index := p;
    }
  }

  // Mirrors ordering.go:down (max-heap sift down from root 0).
  method MaxHeapDown(s0: seq<int>) returns (s: seq<int>)
    requires |s0| > 0
    requires forall k :: 1 <= k < |s0| && Parent(k) != 0 ==> s0[Parent(k)] >= s0[k]
    ensures |s| == |s0| && multiset(s) == multiset(s0) && IsMaxHeap(s)
  {
    s := s0;
    var index := 0;
    while true
      invariant 0 <= index < |s| && |s| == |s0| && multiset(s) == multiset(s0)
      invariant forall k :: 1 <= k < |s| && Parent(k) != index ==> s[Parent(k)] >= s[k]
      invariant index > 0 && LeftChild(index) < |s| ==> s[Parent(index)] >= s[LeftChild(index)]
      invariant index > 0 && RightChild(index) < |s| ==> s[Parent(index)] >= s[RightChild(index)]
      decreases |s| - index
    {
      var left := 2 * index + 1;
      if left >= |s| {
        return s;
      }
      var worst := left;
      var right := left + 1;
      if right < |s| && s[right] > s[left] {
        worst := right;
      }
      if s[index] >= s[worst] {
        return s;
      }
      assert Parent(LeftChild(worst)) == worst && Parent(RightChild(worst)) == worst;
      assert Parent(worst) == index;
      SwapPreservesMultiset(s, index, worst);
      s := s[index := s[worst]][worst := s[index]];
      index := worst;
    }
  }

  // Simple verified insertion sort on a sequence of size <= k (mirrors slices.SortFunc).
  method SortSeqAsc(s0: seq<int>) returns (s: seq<int>)
    ensures |s| == |s0| && multiset(s) == multiset(s0) && SortedInt(s)
  {
    s := s0;
    if |s| <= 1 {
      return;
    }
    var i := 1;
    while i < |s|
      invariant 1 <= i <= |s| && |s| == |s0| && multiset(s) == multiset(s0)
      invariant SortedInt(s[..i])
      decreases |s| - i
    {
      var j := i;
      while j > 0 && s[j - 1] > s[j]
        invariant 0 <= j <= i && |s| == |s0| && multiset(s) == multiset(s0)
        invariant forall a, b :: 0 <= a < b <= i && b != j ==> s[a] <= s[b]
        invariant forall b :: j < b <= i ==> s[j] < s[b]
        decreases j
      {
        SwapPreservesMultiset(s, j - 1, j);
        s := s[j - 1 := s[j]][j := s[j - 1]];
        j := j - 1;
      }
      i := i + 1;
    }
  }

  // Mirrors ordering.go:LeastOf (bounded max-heap top-k least elements, ascending).
  // Proves `out` is sorted, has length min(count, |values|), and there exists a
  // discarded multiset `rest` such that:
  //   multiset(out) + rest == multiset(values), and
  //   every element of `out` is <= every element in `rest`!
  method LeastOf(values: seq<int>, count: int) returns (out: seq<int>, ghost rest: multiset<int>)
    requires count >= 0
    ensures |out| == (if count < |values| then count else |values|)
    ensures SortedInt(out)
    ensures multiset(out) + rest == multiset(values)
    ensures forall x, y :: x in multiset(out) && y in rest ==> x <= y
  {
    if count == 0 {
      return [], multiset(values);
    }
    var heap: seq<int> := [];
    rest := multiset{};
    var i := 0;
    while i < |values|
      invariant 0 <= i <= |values|
      invariant |heap| == (if i < count then i else count)
      invariant IsMaxHeap(heap)
      invariant multiset(heap) + rest == multiset(values[..i])
      invariant forall x, y :: x in multiset(heap) && y in rest ==> x <= y
      decreases |values| - i
    {
      var v := values[i];
      assert values[..i + 1] == values[..i] + [v];
      if |heap| < count {
        heap := MaxHeapUp(heap + [v], |heap|);
      } else {
        MaxHeapRootIsMaxAll(heap);
        if v < heap[0] {
          var evicted := heap[0];
          assert evicted in multiset(heap);
          assert multiset(heap[0 := v]) == multiset(heap) - multiset{evicted} + multiset{v};
          heap := MaxHeapDown(heap[0 := v]);
          rest := rest + multiset{evicted};
        } else {
          rest := rest + multiset{v};
        }
      }
      i := i + 1;
    }
    assert values[..|values|] == values;
    out := SortSeqAsc(heap);
  }

  // Mirrors ordering.go:GreatestOf (via negated/reversed ordering, descending).
  method GreatestOf(values: seq<int>, count: int) returns (out: seq<int>, ghost rest: multiset<int>)
    requires count >= 0
    ensures |out| == (if count < |values| then count else |values|)
    ensures forall a, b :: 0 <= a < b < |out| ==> out[a] >= out[b]
    ensures multiset(out) + rest == multiset(values)
    ensures forall x, y :: x in multiset(out) && y in rest ==> x >= y
  {
    var neg := seq(|values|, i requires 0 <= i < |values| => -values[i]);
    var negOut, negRest := LeastOf(neg, count);
    out := seq(|negOut|, i requires 0 <= i < |negOut| => -negOut[i]);
    rest := multiset(values) - multiset(out);
    NegMultisetSplit(values, neg, negOut, negRest, out);
  }

  lemma NegMultisetSplit(
    values: seq<int>, neg: seq<int>, negOut: seq<int>, negRest: multiset<int>, out: seq<int>
  )
    requires |neg| == |values| && (forall i :: 0 <= i < |values| ==> neg[i] == -values[i])
    requires |out| == |negOut| && (forall i :: 0 <= i < |out| ==> out[i] == -negOut[i])
    requires multiset(negOut) + negRest == multiset(neg)
    requires forall x, y :: x in multiset(negOut) && y in negRest ==> x <= y
    ensures multiset(out) <= multiset(values)
    ensures var rest := multiset(values) - multiset(out);
            multiset(out) + rest == multiset(values) &&
            (forall x, y :: x in multiset(out) && y in rest ==> x >= y)
  {
    NegSeqMultiset(values, neg);
    NegSeqMultiset(out, negOut);
    forall v: int
      ensures multiset(out)[v] <= multiset(values)[v]
    {
      assert multiset(out)[v] == multiset(negOut)[-v];
      assert multiset(values)[v] == multiset(neg)[-v];
    }
    var rest := multiset(values) - multiset(out);
    forall x, y | x in multiset(out) && y in rest
      ensures x >= y
    {
      assert -x in multiset(negOut);
      assert multiset(neg)[-y] == multiset(values)[y] == multiset(out)[y] + rest[y] > multiset(out)[y] == multiset(negOut)[-y];
      assert -y in negRest;
    }
  }

  lemma NegSeqMultiset(a: seq<int>, b: seq<int>)
    requires |a| == |b| && (forall i :: 0 <= i < |a| ==> b[i] == -a[i])
    ensures forall v: int :: multiset(a)[v] == multiset(b)[-v]
    decreases |a|
  {
    if |a| > 0 {
      NegSeqMultiset(a[..|a| - 1], b[..|b| - 1]);
      assert a == a[..|a| - 1] + [a[|a| - 1]];
      assert b == b[..|b| - 1] + [b[|b| - 1]];
    }
  }
}
