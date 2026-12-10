// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/binary_search_st (binary_search_st/
// binary_search_st.go, rank.go, range_navigation.go): the ordered symbol
// table on two parallel arrays kept sorted by a caller-supplied three-way
// comparator — algs4 §3.1 BinarySearchST.
//
// Proves for every operation:
//   - the representation invariant: equal-length arrays whose keys are
//     strictly sorted by a comparator that is a consistent, transitive total
//     preorder;
//   - search is the lower bound (the insertion point): the first key that
//     does not order before the probe, with every earlier key ordering
//     before it — the loop invariant holds only because the table is
//     sorted;
//   - Put/Get/Delete/Contains refine a key->value table modulo the
//     comparator's equality (Put replaces a present key and inserts
//     otherwise; Delete removes exactly a present key; the sorted
//     invariant survives both);
//   - Floor/Ceil return the greatest key not after / least key not before
//     the probe, Lower/Higher the strict neighbours, each with the
//     extremal property stated;
//   - Rank is the position of a present key; AtIndex reads by position;
//   - CountRange counts, and DeleteRange removes, exactly the keys of the
//     closed range [lo, hi] (and report 0 when lo orders after hi);
//   - Range/All/Backward visit the right entries in order and stop at the
//     first refusal; DeleteFunc keeps exactly the surviving entries, in
//     order and still sorted;
//   - total termination.

include "../specs/common.dfy"

module BinarySearchSTModel {
  import opened PlutoSpecs

  // A three-way comparator that is a consistent, transitive total preorder.
  ghost predicate IsCmp<T(!new)>(cmp: (T, T) -> int) {
    (forall a, b :: cmp(a, b) < 0 <==> cmp(b, a) > 0) &&
    (forall a, b :: cmp(a, b) == 0 <==> cmp(b, a) == 0) &&
    (forall a :: cmp(a, a) == 0) &&
    (forall a, b, c :: cmp(a, b) < 0 && cmp(b, c) < 0 ==> cmp(a, c) < 0) &&
    (forall a, b, c :: cmp(a, b) == 0 && cmp(b, c) == 0 ==> cmp(a, c) == 0) &&
    (forall a, b, c :: cmp(a, b) < 0 && cmp(b, c) == 0 ==> cmp(a, c) < 0) &&
    (forall a, b, c :: cmp(a, b) == 0 && cmp(b, c) < 0 ==> cmp(a, c) < 0)
  }

  // IsCmp is exactly the Phase 0 contract PlutoSpecs.IsTotalOrder, with
  // its transitivity instances written out for the proofs below.
  lemma IsCmpIffTotalOrder<T(!new)>(cmp: (T, T) -> int)
    ensures IsCmp(cmp) <==> IsTotalOrder(cmp)
  {
    if IsCmp(cmp) {
      assert IsTotalOrder(cmp);
    }
    if IsTotalOrder(cmp) {
      forall a, b, c | cmp(a, b) == 0 && cmp(b, c) == 0
        ensures cmp(a, c) == 0
      {
        assert cmp(c, b) == 0 && cmp(b, a) == 0;
      }
      assert IsCmp(cmp);
    }
  }

  // Consecutive keys order strictly: no two stored keys are equal under cmp.
  ghost predicate StrictSorted<T(!new)>(s: seq<T>, cmp: (T, T) -> int) {
    forall i :: 0 <= i < |s| - 1 ==> cmp(s[i], s[i + 1]) < 0
  }

  lemma SortedAll<T(!new)>(s: seq<T>, cmp: (T, T) -> int, i: int, j: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && 0 <= i < j < |s|
    ensures cmp(s[i], s[j]) < 0
    decreases j - i
  {
    if j > i + 1 {
      SortedAll(s, cmp, i, j - 1);
      SortedAll(s, cmp, j - 1, j);
    }
  }

  // i is the lower bound of `key` in s: every key before i orders before
  // `key`, every key from i does not.
  ghost predicate LowerBound<T(!new)>(s: seq<T>, cmp: (T, T) -> int, key: T, i: int) {
    0 <= i <= |s| &&
    (forall j :: 0 <= j < i ==> cmp(s[j], key) < 0) &&
    (forall j :: i <= j < |s| ==> cmp(s[j], key) >= 0)
  }

  // At most one index of s is the lower bound of any key.
  lemma LowerBoundUnique<T(!new)>(s: seq<T>, cmp: (T, T) -> int, key: T, i: int, j: int)
    requires LowerBound(s, cmp, key, i) && LowerBound(s, cmp, key, j)
    ensures i == j
  {
    if i < j {
      assert cmp(s[i], key) < 0 && cmp(s[i], key) >= 0;
    } else if j < i {
      assert cmp(s[j], key) < 0 && cmp(s[j], key) >= 0;
    }
  }

  // A stored key equal (under cmp) to the probe sits exactly at the lower bound.
  lemma PresentAtLowerBound<T(!new)>(s: seq<T>, cmp: (T, T) -> int, key: T, i: int, j: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && LowerBound(s, cmp, key, i)
    requires 0 <= j < |s| && cmp(s[j], key) == 0
    ensures j == i
  {
    if j < i {
      assert cmp(s[j], key) < 0;
    } else if j > i {
      SortedAll(s, cmp, i, j);
      assert cmp(s[i], s[j]) < 0 && cmp(s[j], key) == 0;
      assert cmp(s[i], key) < 0;
    }
  }

  // Inserting a key that orders after the first i keys and before the rest.
  lemma SortedInsert<T(!new)>(s: seq<T>, cmp: (T, T) -> int, key: T, i: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && 0 <= i <= |s|
    requires forall j :: 0 <= j < i ==> cmp(s[j], key) < 0
    requires forall j :: i <= j < |s| ==> cmp(key, s[j]) < 0
    ensures StrictSorted(s[..i] + [key] + s[i..], cmp)
  {
    var t := s[..i] + [key] + s[i..];
    forall k | 0 <= k < |t| - 1
      ensures cmp(t[k], t[k + 1]) < 0
    {
      if k + 1 < i {
        assert t[k] == s[k] && t[k + 1] == s[k + 1];
      } else if k + 1 == i {
        assert t[k] == s[k] && t[k + 1] == key;
      } else if k == i {
        assert t[k] == key && t[k + 1] == s[i];
      } else {
        assert t[k] == s[k - 1] && t[k + 1] == s[k];
      }
    }
  }

  // Removing the key at index i keeps the rest strictly sorted.
  lemma SortedDelete<T(!new)>(s: seq<T>, cmp: (T, T) -> int, i: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && 0 <= i < |s|
    ensures StrictSorted(s[..i] + s[i + 1..], cmp)
  {
    var t := s[..i] + s[i + 1..];
    forall k | 0 <= k < |t| - 1
      ensures cmp(t[k], t[k + 1]) < 0
    {
      if k + 1 < i {
        assert t[k] == s[k] && t[k + 1] == s[k + 1];
      } else if k + 1 == i {
        assert t[k] == s[k] && t[k + 1] == s[i + 1];
        SortedAll(s, cmp, k, i + 1);
      } else {
        assert t[k] == s[k + 1] && t[k + 1] == s[k + 2];
      }
    }
  }

  // Removing a whole block [a, b) keeps the rest strictly sorted.
  lemma SortedDeleteBlock<T(!new)>(s: seq<T>, cmp: (T, T) -> int, a: int, b: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && 0 <= a <= b <= |s|
    ensures StrictSorted(s[..a] + s[b..], cmp)
  {
    var t := s[..a] + s[b..];
    forall k | 0 <= k < |t| - 1
      ensures cmp(t[k], t[k + 1]) < 0
    {
      if k + 1 < a {
        assert t[k] == s[k] && t[k + 1] == s[k + 1];
      } else if k + 1 == a {
        assert t[k] == s[k] && t[k + 1] == s[b];
        if b > a {
          SortedAll(s, cmp, k, b);
        }
      } else {
        assert t[k] == s[b + (k - a)] && t[k + 1] == s[b + (k - a) + 1];
      }
    }
  }

  // Does the stored key at index j order inside the closed range [lo, hi]?
  ghost predicate InRange<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, lo: T, hi: T, j: int) {
    0 <= j < |keys| && cmp(lo, keys[j]) <= 0 && cmp(keys[j], hi) <= 0
  }

  // The number of stored keys at positions [i, |keys|) inside [lo, hi],
  // as an explicit indicator sum.
  ghost function CountIn<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, lo: T, hi: T, i: int): int
    requires 0 <= i <= |keys|
    decreases |keys| - i
  {
    if i == |keys| then 0
    else (if InRange(keys, cmp, lo, hi, i) then 1 else 0) + CountIn(keys, cmp, lo, hi, i + 1)
  }

  // The indicator sum is the cardinality of the set of in-range positions.
  lemma CountInIsCard<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, lo: T, hi: T, i: int)
    requires 0 <= i <= |keys|
    ensures CountIn(keys, cmp, lo, hi, i) ==
            |set j | i <= j < |keys| && InRange(keys, cmp, lo, hi, j)|
    decreases |keys| - i
  {
    if i < |keys| {
      CountInIsCard(keys, cmp, lo, hi, i + 1);
      var tail := set j | i + 1 <= j < |keys| && InRange(keys, cmp, lo, hi, j);
      var full := set j | i <= j < |keys| && InRange(keys, cmp, lo, hi, j);
      assert i !in tail;
      if InRange(keys, cmp, lo, hi, i) {
        assert full == tail + {i};
      } else {
        assert full == tail;
      }
    }
  }

  // The exclusive end of the block of keys not after hi: the lower bound of
  // hi, extended by one when hi itself is stored.
  ghost function SpanEnd<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, hi: T, b: int): int
    requires 0 <= b <= |keys|
  {
    if b < |keys| && cmp(keys[b], hi) == 0 then b + 1 else b
  }

  // Lower bounds respect the order of the probes.
  lemma LowerBoundMonotone<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, lo: T, hi: T, a: int, b: int)
    requires IsCmp(cmp)
    requires LowerBound(keys, cmp, lo, a) && LowerBound(keys, cmp, hi, b)
    requires cmp(lo, hi) <= 0
    ensures a <= b
  {
    if b < a {
      assert cmp(keys[b], lo) < 0;
      assert cmp(keys[b], hi) >= 0;
      assert cmp(lo, keys[b]) <= 0;
    }
  }

  // In a sorted table, the positions of the keys inside [lo, hi] are exactly
  // the half-open block [a, e): a is the lower bound of lo and e the span
  // end of hi.
  lemma RangeIsBlock<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, lo: T, hi: T, a: int, b: int)
    requires IsCmp(cmp) && StrictSorted(keys, cmp)
    requires LowerBound(keys, cmp, lo, a) && LowerBound(keys, cmp, hi, b)
    requires cmp(lo, hi) <= 0
    ensures a <= SpanEnd(keys, cmp, hi, b)
    ensures forall j :: InRange(keys, cmp, lo, hi, j) <==> a <= j < SpanEnd(keys, cmp, hi, b)
  {
    LowerBoundMonotone(keys, cmp, lo, hi, a, b);
    var e := SpanEnd(keys, cmp, hi, b);
    forall j | 0 <= j < |keys|
      ensures InRange(keys, cmp, lo, hi, j) <==> a <= j < e
    {
      if j < a {
        assert cmp(keys[j], lo) < 0;
      } else if j < b {
        assert cmp(keys[j], hi) < 0;
      } else if j == b {
        if cmp(keys[j], hi) == 0 {
          assert e == b + 1;
        }
      } else {
        SortedAll(keys, cmp, b, j);
        assert cmp(keys[b], keys[j]) < 0;
      }
    }
  }

  // When the in-range positions are exactly [a, e), the indicator sum
  // counted from position i is the length of that block's tail.
  lemma CountBlock<T(!new)>(keys: seq<T>, cmp: (T, T) -> int, lo: T, hi: T, i: int, a: int, e: int)
    requires 0 <= i <= |keys| && 0 <= a <= e <= |keys|
    requires forall j :: InRange(keys, cmp, lo, hi, j) <==> a <= j < e
    ensures CountIn(keys, cmp, lo, hi, i) == (if i < a then e - a else if i < e then e - i else 0)
    decreases |keys| - i
  {
    if i < |keys| {
      CountBlock(keys, cmp, lo, hi, i + 1, a, e);
      if a <= i < e {
        assert InRange(keys, cmp, lo, hi, i);
      } else {
        assert !InRange(keys, cmp, lo, hi, i);
      }
    }
  }

  // The entries at positions [0, i) that fx keeps, in order — what
  // DeleteFunc leaves behind.
  ghost function KeepKeys(keys: seq<int>, vals: seq<int>, fx: (int, int) -> bool, i: int): seq<int>
    requires |keys| == |vals| && 0 <= i <= |keys|
    decreases i
  {
    if i == 0 then []
    else KeepKeys(keys, vals, fx, i - 1) + (if fx(keys[i - 1], vals[i - 1]) then [] else [keys[i - 1]])
  }

  ghost function KeepVals(keys: seq<int>, vals: seq<int>, fx: (int, int) -> bool, i: int): seq<int>
    requires |keys| == |vals| && 0 <= i <= |keys|
    decreases i
  {
    if i == 0 then []
    else KeepVals(keys, vals, fx, i - 1) + (if fx(keys[i - 1], vals[i - 1]) then [] else [vals[i - 1]])
  }

  lemma KeepLen(keys: seq<int>, vals: seq<int>, fx: (int, int) -> bool, i: int)
    requires |keys| == |vals| && 0 <= i <= |keys|
    ensures |KeepKeys(keys, vals, fx, i)| == |KeepVals(keys, vals, fx, i)|
    decreases i
  {
    if i > 0 {
      KeepLen(keys, vals, fx, i - 1);
    }
  }

  // Every surviving key is a stored key that fx keeps.
  lemma KeepElements(keys: seq<int>, vals: seq<int>, fx: (int, int) -> bool, i: int)
    requires |keys| == |vals| && 0 <= i <= |keys|
    ensures forall x :: x in KeepKeys(keys, vals, fx, i) ==>
            exists m :: 0 <= m < i && x == keys[m] && !fx(keys[m], vals[m])
    decreases i
  {
    if i > 0 {
      KeepElements(keys, vals, fx, i - 1);
      var k1 := KeepKeys(keys, vals, fx, i - 1);
      assert KeepKeys(keys, vals, fx, i) == k1 + (if fx(keys[i - 1], vals[i - 1]) then [] else [keys[i - 1]]);
    }
  }

  // Filtering a sorted table leaves it sorted.
  lemma KeepSorted(keys: seq<int>, vals: seq<int>, fx: (int, int) -> bool, i: int, cmp: (int, int) -> int)
    requires IsCmp(cmp) && |keys| == |vals| && 0 <= i <= |keys|
    requires StrictSorted(keys[..i], cmp)
    ensures StrictSorted(KeepKeys(keys, vals, fx, i), cmp)
    decreases i
  {
    if i > 0 {
      KeepSorted(keys, vals, fx, i - 1, cmp);
      var k1 := KeepKeys(keys, vals, fx, i - 1);
      var k := KeepKeys(keys, vals, fx, i);
      if !fx(keys[i - 1], vals[i - 1]) {
        assert k == k1 + [keys[i - 1]];
        if |k1| > 0 {
          KeepElements(keys, vals, fx, i - 1);
          assert k1[|k1| - 1] in k1;
          forall m | 0 <= m < i - 1 && k1[|k1| - 1] == keys[m]
            ensures cmp(k1[|k1| - 1], keys[i - 1]) < 0
          {
            SortedAll(keys[..i], cmp, m, i - 1);
          }
        }
        forall t | 0 <= t < |k| - 1
          ensures cmp(k[t], k[t + 1]) < 0
        {
          if t < |k1| - 1 {
            assert k[t] == k1[t] && k[t + 1] == k1[t + 1];
          }
        }
      }
    }
  }

  // A client of Range/All/Backward: Visit says whether to go on.  It must
  // not change while the iteration runs (the iteration never modifies it).
  trait Visitor {
    function Visit(k: int, v: int): bool
      reads this
  }

  // Two visitors, for clients of All / Backward / Range: go on while the
  // key is at most (at least) a limit, and stop at the first that is not.
  class KeyAtMost extends Visitor {
    const limit: int

    constructor(l: int) {
      limit := l;
    }

    function Visit(k: int, v: int): bool
      reads this
    {
      k <= limit
    }
  }

  class KeyAtLeast extends Visitor {
    const limit: int

    constructor(l: int) {
      limit := l;
    }

    function Visit(k: int, v: int): bool
      reads this
    {
      k >= limit
    }
  }

  // In a sorted sequence, `key` is present exactly when the key at its
  // lower bound compares equal to it.
  lemma PresentIff<T(!new)>(s: seq<T>, cmp: (T, T) -> int, key: T, i: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && LowerBound(s, cmp, key, i)
    ensures (i < |s| && cmp(s[i], key) == 0) <==>
            exists j :: 0 <= j < |s| && cmp(s[j], key) == 0
  {
    if i < |s| && cmp(s[i], key) == 0 {
      assert 0 <= i < |s| && cmp(s[i], key) == 0;
    } else {
      forall j | 0 <= j < |s| && cmp(s[j], key) == 0
        ensures false
      {
        PresentAtLowerBound(s, cmp, key, i, j);
      }
    }
  }

  // Floor has an answer exactly when some stored key does not order after
  // `key`: `key` itself, or something before its lower bound.
  lemma FloorExists<T(!new)>(s: seq<T>, cmp: (T, T) -> int, key: T, i: int)
    requires IsCmp(cmp) && StrictSorted(s, cmp) && LowerBound(s, cmp, key, i)
    ensures (0 < i || (i < |s| && cmp(s[i], key) == 0)) <==>
            exists j :: 0 <= j < |s| && cmp(s[j], key) <= 0
  {
    if 0 < i {
      assert 0 <= i - 1 < |s| && cmp(s[i - 1], key) < 0;
    }
    if i < |s| && cmp(s[i], key) == 0 {
      assert 0 <= i < |s| && cmp(s[i], key) <= 0;
    }
    forall j | 0 <= j < |s| && cmp(s[j], key) <= 0
      ensures 0 < i || (i < |s| && cmp(s[i], key) == 0)
    {
      if j >= i {
        PresentAtLowerBound(s, cmp, key, i, j);
      }
    }
  }

  // The ordered symbol table: keys and values on two parallel arrays, the
  // keys strictly sorted by cmp.  Keys and values are integers (values are
  // satellite data); the comparator is any Order satisfying IsCmp, so the
  // proofs cover both NewBinarySearchST (NaturalOrder) and
  // NewBinarySearchSTFunc (a caller's comparator).
  //
  // Read operations also return, as ghost results, the index their binary
  // search produced; since a lower bound is unique (LowerBoundUnique) the
  // postconditions below pin every result down completely.
  class ST {
    var keys: seq<int>
    var vals: seq<int>
    const cmp: ThreeWayOrder

    constructor (c: ThreeWayOrder)
      requires IsCmp(c.Compare)
      ensures Valid() && keys == [] && vals == [] && cmp == c
    {
      cmp := c;
      keys := [];
      vals := [];
    }

    ghost predicate Valid() reads this {
      IsCmp(cmp.Compare) && |keys| == |vals| && StrictSorted(keys, cmp.Compare)
    }

    // A stored key equal to `key` under the comparator.
    ghost predicate Present(key: int) reads this {
      exists i :: 0 <= i < |keys| && cmp.Compare(keys[i], key) == 0
    }

    function Len(): int reads this {
      |keys|
    }

    function IsEmpty(): bool reads this {
      |keys| == 0
    }

    // search: the lower bound of key, by the same half-open binary search.
    // The two invariants rule out [0, lo) and [hi, n); the unexplored
    // middle shrinks because the table is sorted — the keys between lo
    // and mid order before keys[mid], and those between mid and hi after.
    method Search(key: int) returns (lo: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, lo)
    {
      var hi := |keys|;
      lo := 0;
      while lo < hi
        invariant 0 <= lo <= hi <= |keys|
        invariant forall j :: 0 <= j < lo ==> cmp.Compare(keys[j], key) < 0
        invariant forall j :: hi <= j < |keys| ==> cmp.Compare(keys[j], key) >= 0
        decreases hi - lo
      {
        var mid := (lo + hi) / 2;
        if cmp.Compare(keys[mid], key) < 0 {
          forall j | lo <= j < mid
            ensures cmp.Compare(keys[j], key) < 0
          {
            SortedAll(keys, cmp.Compare, j, mid);
          }
          lo := mid + 1;
        } else {
          forall j | mid < j < hi
            ensures cmp.Compare(keys[j], key) >= 0
          {
            SortedAll(keys, cmp.Compare, mid, j);
            assert cmp.Compare(key, keys[j]) < 0;
          }
          hi := mid;
        }
      }
    }

    // Put: an equal key has its value replaced; otherwise the pair is
    // inserted at the lower bound, and the table stays sorted.
    method Put(key: int, val: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures Present(key)
      ensures old(Present(key)) ==>
              keys == old(keys) &&
              forall j :: 0 <= j < |keys| ==>
                  vals[j] == (if cmp.Compare(keys[j], key) == 0 then val else old(vals[j]))
      ensures !old(Present(key)) ==>
              |keys| == old(|keys|) + 1 &&
              exists i :: LowerBound(old(keys), cmp.Compare, key, i) &&
                  keys == old(keys[..i]) + [key] + old(keys[i..]) &&
                  vals == old(vals[..i]) + [val] + old(vals[i..])
    {
      var i := Search(key);
      if i < |keys| && cmp.Compare(keys[i], key) == 0 {
        vals := vals[i := val];
        forall j | 0 <= j < |keys|
          ensures vals[j] == (if cmp.Compare(keys[j], key) == 0 then val else old(vals[j]))
        {
          if j != i {
            if cmp.Compare(keys[j], key) == 0 {
              PresentAtLowerBound(keys, cmp.Compare, key, i, j);
              assert false;
            }
          }
        }
      } else {
        var k0, v0 := keys, vals;
        keys := k0[..i] + [key] + k0[i..];
        vals := v0[..i] + [val] + v0[i..];
        forall j | i <= j < |k0|
          ensures cmp.Compare(key, k0[j]) < 0
        {
          if cmp.Compare(k0[j], key) == 0 {
            PresentAtLowerBound(k0, cmp.Compare, key, i, j);
            assert false;
          }
        }
        SortedInsert(k0, cmp.Compare, key, i);
        assert keys[i] == key;
        assert cmp.Compare(key, key) == 0;
      }
    }

    method Get(key: int) returns (val: int, found: bool, ghost i: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures found <==> (i < |keys| && cmp.Compare(keys[i], key) == 0)
      ensures found <==> Present(key)
      ensures found ==> val == vals[i]
      ensures !found ==> val == 0
    {
      var lo := Search(key);
      i := lo;
      PresentIff(keys, cmp.Compare, key, lo);
      if lo < |keys| && cmp.Compare(keys[lo], key) == 0 {
        val, found := vals[lo], true;
      } else {
        val, found := 0, false;
      }
    }

    // Delete removes the key at the lower bound, when it is present.
    method Delete(key: int) returns (found: bool, ghost i: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures LowerBound(old(keys), cmp.Compare, key, i)
      ensures found <==> (i < |old(keys)| && cmp.Compare(old(keys[i]), key) == 0)
      ensures found <==> old(Present(key))
      ensures found ==>
              |keys| == |old(keys)| - 1 &&
              keys == old(keys[..i]) + old(keys[i + 1..]) &&
              vals == old(vals[..i]) + old(vals[i + 1..])
      ensures !found ==> keys == old(keys) && vals == old(vals)
    {
      var lo := Search(key);
      i := lo;
      PresentIff(keys, cmp.Compare, key, lo);
      if lo < |keys| && cmp.Compare(keys[lo], key) == 0 {
        var k0, v0 := keys, vals;
        keys := k0[..lo] + k0[lo + 1..];
        vals := v0[..lo] + v0[lo + 1..];
        SortedDelete(k0, cmp.Compare, lo);
        found := true;
      } else {
        found := false;
      }
    }

    method Contains(key: int) returns (found: bool, ghost i: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures found <==> (i < |keys| && cmp.Compare(keys[i], key) == 0)
      ensures found <==> Present(key)
    {
      var lo := Search(key);
      i := lo;
      PresentIff(keys, cmp.Compare, key, lo);
      found := lo < |keys| && cmp.Compare(keys[lo], key) == 0;
    }

    method FindMin() returns (key: int, val: int, found: bool)
      requires Valid()
      ensures found <==> 0 < |keys|
      ensures found ==> key == keys[0] && val == vals[0]
      ensures found ==> forall j :: 0 <= j < |keys| ==> cmp.Compare(key, keys[j]) <= 0
      ensures !found ==> key == 0 && val == 0
    {
      if 0 < |keys| {
        key, val, found := keys[0], vals[0], true;
        forall j | 0 <= j < |keys|
          ensures cmp.Compare(keys[0], keys[j]) <= 0
        {
          if j > 0 {
            SortedAll(keys, cmp.Compare, 0, j);
          }
        }
      } else {
        key, val, found := 0, 0, false;
      }
    }

    method FindMax() returns (key: int, val: int, found: bool)
      requires Valid()
      ensures found <==> 0 < |keys|
      ensures found ==> key == keys[|keys| - 1] && val == vals[|keys| - 1]
      ensures found ==> forall j :: 0 <= j < |keys| ==> cmp.Compare(keys[j], key) <= 0
      ensures !found ==> key == 0 && val == 0
    {
      if 0 < |keys| {
        key, val, found := keys[|keys| - 1], vals[|keys| - 1], true;
        forall j | 0 <= j < |keys|
          ensures cmp.Compare(keys[j], keys[|keys| - 1]) <= 0
        {
          if j < |keys| - 1 {
            SortedAll(keys, cmp.Compare, j, |keys| - 1);
          }
        }
      } else {
        key, val, found := 0, 0, false;
      }
    }

    method DeleteAtHead() returns (found: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures found <==> 0 < |old(keys)|
      ensures found ==> keys == old(keys[1..]) && vals == old(vals[1..])
      ensures !found ==> keys == old(keys) && vals == old(vals)
    {
      if 0 < |keys| {
        var k0, v0 := keys, vals;
        keys, vals := k0[1..], v0[1..];
        SortedDelete(k0, cmp.Compare, 0);
        found := true;
      } else {
        found := false;
      }
    }

    method DeleteAtTail() returns (found: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures found <==> 0 < |old(keys)|
      ensures found ==> keys == old(keys[..|keys| - 1]) && vals == old(vals[..|vals| - 1])
      ensures !found ==> keys == old(keys) && vals == old(vals)
    {
      if 0 < |keys| {
        var k0, v0 := keys, vals;
        keys, vals := k0[..|k0| - 1], v0[..|v0| - 1];
        SortedDelete(k0, cmp.Compare, |k0| - 1);
        found := true;
      } else {
        found := false;
      }
    }

    // Truncate: every entry goes, the comparator stays.
    method Truncate()
      requires Valid()
      modifies this
      ensures Valid() && keys == [] && vals == []
    {
      keys, vals := [], [];
    }

    // Floor: the greatest stored key that does not order after `key` —
    // `key` itself when it is stored, otherwise the key just before its
    // lower bound.
    method Floor(key: int) returns (k: int, val: int, found: bool, ghost i: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures found <==> (0 < i || (i < |keys| && cmp.Compare(keys[i], key) == 0))
      ensures found <==> exists j :: 0 <= j < |keys| && cmp.Compare(keys[j], key) <= 0
      ensures found && i < |keys| && cmp.Compare(keys[i], key) == 0 ==> k == keys[i] && val == vals[i]
      ensures found && !(i < |keys| && cmp.Compare(keys[i], key) == 0) ==> k == keys[i - 1] && val == vals[i - 1]
      ensures found ==> cmp.Compare(k, key) <= 0
      ensures found ==> forall j :: 0 <= j < |keys| && cmp.Compare(keys[j], key) <= 0 ==> cmp.Compare(keys[j], k) <= 0
      ensures !found ==> k == 0 && val == 0
    {
      var lo := Search(key);
      i := lo;
      FloorExists(keys, cmp.Compare, key, lo);
      if lo < |keys| && cmp.Compare(keys[lo], key) == 0 {
        k, val, found := keys[lo], vals[lo], true;
        forall j | 0 <= j < |keys| && cmp.Compare(keys[j], key) <= 0
          ensures cmp.Compare(keys[j], keys[lo]) <= 0
        {
          if j < lo {
            SortedAll(keys, cmp.Compare, j, lo);
          }
          if j > lo {
            PresentAtLowerBound(keys, cmp.Compare, key, lo, j);
          }
        }
      } else if 0 < lo {
        k, val, found := keys[lo - 1], vals[lo - 1], true;
        forall j | 0 <= j < |keys| && cmp.Compare(keys[j], key) <= 0
          ensures cmp.Compare(keys[j], keys[lo - 1]) <= 0
        {
          if j >= lo {
            PresentAtLowerBound(keys, cmp.Compare, key, lo, j);
          }
          if j < lo - 1 {
            SortedAll(keys, cmp.Compare, j, lo - 1);
          }
        }
      } else {
        k, val, found := 0, 0, false;
      }
    }

    // Ceil: the least stored key that does not order before `key`.
    method Ceil(key: int) returns (k: int, val: int, found: bool, ghost i: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures found <==> i < |keys|
      ensures found ==> k == keys[i] && val == vals[i] && cmp.Compare(key, k) <= 0
      ensures found ==> forall j :: 0 <= j < |keys| && cmp.Compare(key, keys[j]) <= 0 ==> cmp.Compare(k, keys[j]) <= 0
      ensures !found ==> k == 0 && val == 0
    {
      var lo := Search(key);
      i := lo;
      if lo < |keys| {
        k, val, found := keys[lo], vals[lo], true;
        forall j | 0 <= j < |keys| && cmp.Compare(key, keys[j]) <= 0
          ensures cmp.Compare(keys[lo], keys[j]) <= 0
        {
          if j < lo {
            assert cmp.Compare(keys[j], key) < 0;
          }
          if j > lo {
            SortedAll(keys, cmp.Compare, lo, j);
          }
        }
      } else {
        k, val, found := 0, 0, false;
      }
    }

    // Rank: the position of `key`, defined only when it is present.
    method Rank(key: int) returns (rank: int, found: bool, ghost i: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures found <==> (i < |keys| && cmp.Compare(keys[i], key) == 0)
      ensures found <==> Present(key)
      ensures found ==> rank == i
      ensures !found ==> rank == 0
    {
      var lo := Search(key);
      i := lo;
      PresentIff(keys, cmp.Compare, key, lo);
      if lo < |keys| && cmp.Compare(keys[lo], key) == 0 {
        rank, found := lo, true;
      } else {
        rank, found := 0, false;
      }
    }

    method AtIndex(idx: int) returns (k: int, val: int, found: bool)
      requires Valid()
      ensures found <==> 0 <= idx < |keys|
      ensures found ==> k == keys[idx] && val == vals[idx]
      ensures !found ==> k == 0 && val == 0
    {
      if 0 <= idx < |keys| {
        k, val, found := keys[idx], vals[idx], true;
      } else {
        k, val, found := 0, 0, false;
      }
    }

    // span: [a, b) is the block of entries whose keys lie in [lo, hi].
    method Span(lo: int, hi: int) returns (a: int, b: int, ghost j: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, lo, a)
      ensures LowerBound(keys, cmp.Compare, hi, j)
      ensures b == SpanEnd(keys, cmp.Compare, hi, j)
    {
      a := Search(lo);
      var b0 := Search(hi);
      j := b0;
      b := b0;
      if b0 < |keys| && cmp.Compare(keys[b0], hi) == 0 {
        b := b + 1;
      }
    }

    // CountRange: how many stored keys lie in [lo, hi]; 0 when lo orders
    // after hi or the table is empty.
    method CountRange(lo: int, hi: int) returns (n: int)
      requires Valid()
      ensures 0 <= n <= |keys|
      ensures 0 < |keys| && cmp.Compare(lo, hi) <= 0 ==>
              n == |set j | 0 <= j < |keys| && InRange(keys, cmp.Compare, lo, hi, j)|
      ensures (0 == |keys| || 0 < cmp.Compare(lo, hi)) ==> n == 0
    {
      if 0 < |keys| && cmp.Compare(lo, hi) <= 0 {
        var a, b, j := Span(lo, hi);
        n := b - a;
        RangeIsBlock(keys, cmp.Compare, lo, hi, a, j);
        CountBlock(keys, cmp.Compare, lo, hi, 0, a, b);
        CountInIsCard(keys, cmp.Compare, lo, hi, 0);
      } else {
        n := 0;
      }
    }

    // DeleteRange: exactly the entries with keys in [lo, hi] are removed,
    // in one splice, and the table stays sorted.  a and e are the ends of
    // the block that went.
    method DeleteRange(lo: int, hi: int) returns (deleted: int, ghost a: int, ghost e: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (0 == |old(keys)| || 0 < cmp.Compare(lo, hi)) ==>
              deleted == 0 && a == 0 && e == 0 && keys == old(keys) && vals == old(vals)
      ensures 0 < |old(keys)| && cmp.Compare(lo, hi) <= 0 ==>
              LowerBound(old(keys), cmp.Compare, lo, a) && a <= e <= |old(keys)| &&
              (forall j :: InRange(old(keys), cmp.Compare, lo, hi, j) <==> a <= j < e) &&
              keys == old(keys[..a]) + old(keys[e..]) && vals == old(vals[..a]) + old(vals[e..]) &&
              deleted == e - a
    {
      if 0 < |keys| && cmp.Compare(lo, hi) <= 0 {
        var a0, b0, j := Span(lo, hi);
        a, e := a0, b0;
        RangeIsBlock(keys, cmp.Compare, lo, hi, a0, j);
        var k0, v0 := keys, vals;
        keys := k0[..a0] + k0[b0..];
        vals := v0[..a0] + v0[b0..];
        SortedDeleteBlock(k0, cmp.Compare, a0, b0);
        deleted := b0 - a0;
      } else {
        deleted := 0;
        a, e := 0, 0;
      }
    }

    // Lower: the greatest stored key strictly before `key`.
    method Lower(key: int) returns (k: int, val: int, found: bool, ghost i: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures found <==> 0 < i
      ensures found <==> exists j :: 0 <= j < |keys| && cmp.Compare(keys[j], key) < 0
      ensures found ==> k == keys[i - 1] && val == vals[i - 1] && cmp.Compare(k, key) < 0
      ensures found ==> forall j :: 0 <= j < |keys| && cmp.Compare(keys[j], key) < 0 ==> cmp.Compare(keys[j], k) <= 0
      ensures !found ==> k == 0 && val == 0
    {
      var lo := Search(key);
      i := lo;
      if 0 < lo {
        k, val, found := keys[lo - 1], vals[lo - 1], true;
        assert 0 <= lo - 1 < |keys| && cmp.Compare(keys[lo - 1], key) < 0;
        forall j | 0 <= j < |keys| && cmp.Compare(keys[j], key) < 0
          ensures cmp.Compare(keys[j], keys[lo - 1]) <= 0
        {
          if j < lo - 1 {
            SortedAll(keys, cmp.Compare, j, lo - 1);
          }
        }
      } else {
        k, val, found := 0, 0, false;
        forall j | 0 <= j < |keys| && cmp.Compare(keys[j], key) < 0
          ensures false
        {
          assert cmp.Compare(keys[j], key) >= 0;
        }
      }
    }

    // Higher: the least stored key strictly after `key` (p is its position).
    method Higher(key: int) returns (k: int, val: int, found: bool, ghost i: int, ghost p: int)
      requires Valid()
      ensures LowerBound(keys, cmp.Compare, key, i)
      ensures p == (if i < |keys| && cmp.Compare(keys[i], key) == 0 then i + 1 else i)
      ensures found <==> p < |keys|
      ensures found <==> exists j :: 0 <= j < |keys| && cmp.Compare(key, keys[j]) < 0
      ensures found ==> k == keys[p] && val == vals[p] && cmp.Compare(key, k) < 0
      ensures found ==> forall j :: 0 <= j < |keys| && cmp.Compare(key, keys[j]) < 0 ==> cmp.Compare(k, keys[j]) <= 0
      ensures !found ==> k == 0 && val == 0
    {
      var lo := Search(key);
      i := lo;
      var q := lo;
      if lo < |keys| && cmp.Compare(keys[lo], key) == 0 {
        q := q + 1;
      }
      p := q;
      if q < |keys| {
        k, val, found := keys[q], vals[q], true;
        assert cmp.Compare(key, keys[q]) < 0 by {
          if q == lo + 1 {
            assert cmp.Compare(keys[lo], key) == 0;
          }
        }
        forall j | 0 <= j < |keys| && cmp.Compare(key, keys[j]) < 0
          ensures cmp.Compare(keys[q], keys[j]) <= 0
        {
          assert q <= j by {
            if j < lo {
              assert cmp.Compare(keys[j], key) < 0 && cmp.Compare(keys[j], key) > 0;
            }
            if j == lo && q == lo + 1 {
              assert cmp.Compare(keys[lo], key) == 0 && cmp.Compare(keys[lo], key) > 0;
            }
          }
          if j > q {
            SortedAll(keys, cmp.Compare, q, j);
          }
        }
      } else {
        k, val, found := 0, 0, false;
        forall j | 0 <= j < |keys| && cmp.Compare(key, keys[j]) < 0
          ensures false
        {
          assert q <= j by {
            if j < lo {
              assert cmp.Compare(keys[j], key) < 0 && cmp.Compare(keys[j], key) > 0;
            }
            if j == lo && q == lo + 1 {
              assert cmp.Compare(keys[lo], key) == 0 && cmp.Compare(keys[lo], key) > 0;
            }
          }
        }
      }
    }

    // Range: the entries with keys in [lo, hi] are visited in ascending
    // order until `visit` refuses one; count entries are visited.  When
    // visit accepts everything the walk completes (count is the whole
    // block); otherwise it stops at the first refusal, which is the last
    // visited entry (a refusal on the final entry still counts as an
    // incomplete walk).  An empty or inverted range visits nothing and
    // completes.
    method {:vcs_split_on_every_assert} Range(lo: int, hi: int, visit: Visitor) returns (completed: bool, count: int, a: int, e: int)
      requires Valid()
      ensures 0 <= a <= e <= |keys|
      ensures count <= e - a
      ensures completed ==> count == e - a
      ensures completed ==> forall j :: a <= j < a + count ==> visit.Visit(keys[j], vals[j])
      ensures forall j :: a <= j < a + count - 1 ==> visit.Visit(keys[j], vals[j])
      ensures !completed ==> 1 <= count && !visit.Visit(keys[a + count - 1], vals[a + count - 1])
      ensures (0 == |keys| || 0 < cmp.Compare(lo, hi)) ==> a == 0 && e == 0
      ensures 0 < |keys| && cmp.Compare(lo, hi) <= 0 ==>
              exists j :: LowerBound(keys, cmp.Compare, lo, a) && LowerBound(keys, cmp.Compare, hi, j) &&
                  e == SpanEnd(keys, cmp.Compare, hi, j)
    {
      if 0 < |keys| && cmp.Compare(lo, hi) <= 0 {
        var a0, b0, j := Span(lo, hi);
        a, e := a0, b0;
        count := 0;
        completed := true;
        while a0 + count < b0 && completed
          invariant 0 <= count && a0 + count <= b0
          invariant completed ==> forall j :: a0 <= j < a0 + count ==> visit.Visit(keys[j], vals[j])
          invariant forall j :: a0 <= j < a0 + count - 1 ==> visit.Visit(keys[j], vals[j])
          invariant !completed ==> 1 <= count && !visit.Visit(keys[a0 + count - 1], vals[a0 + count - 1])
          decreases b0 - a0 - count
        {
          if visit.Visit(keys[a0 + count], vals[a0 + count]) {
          } else {
            completed := false;
          }
          count := count + 1;
        }
      } else {
        a, e := 0, 0;
        count := 0;
        completed := true;
      }
    }

    // All: every entry, ascending, until `visit` refuses one (same
    // completed/count contract as Range over the whole table).
    method All(visit: Visitor) returns (completed: bool, count: int)
      requires Valid()
      ensures 0 <= count <= |keys|
      ensures completed ==> count == |keys|
      ensures completed ==> forall t :: 0 <= t < count ==> visit.Visit(keys[t], vals[t])
      ensures forall t :: 0 <= t < count - 1 ==> visit.Visit(keys[t], vals[t])
      ensures !completed ==> 1 <= count && !visit.Visit(keys[count - 1], vals[count - 1])
    {
      var i := 0;
      completed := true;
      while i < |keys| && completed
        invariant 0 <= i <= |keys|
        invariant completed ==> forall t :: 0 <= t < i ==> visit.Visit(keys[t], vals[t])
        invariant forall t :: 0 <= t < i - 1 ==> visit.Visit(keys[t], vals[t])
        invariant !completed ==> 1 <= i && !visit.Visit(keys[i - 1], vals[i - 1])
        decreases |keys| - i
      {
        if visit.Visit(keys[i], vals[i]) {
        } else {
          completed := false;
        }
        i := i + 1;
      }
      count := i;
    }

    // Backward: every entry, descending, until `visit` refuses one.
    method Backward(visit: Visitor) returns (completed: bool, count: int)
      requires Valid()
      ensures 0 <= count <= |keys|
      ensures completed ==> count == |keys|
      ensures completed ==> forall j :: |keys| - count <= j < |keys| ==> visit.Visit(keys[j], vals[j])
      ensures forall j :: |keys| - count + 1 <= j < |keys| ==> visit.Visit(keys[j], vals[j])
      ensures !completed ==> 1 <= count && !visit.Visit(keys[|keys| - count], vals[|keys| - count])
    {
      var i := 0;
      completed := true;
      while i < |keys| && completed
        invariant 0 <= i <= |keys|
        invariant completed ==> forall j :: |keys| - i <= j < |keys| ==> visit.Visit(keys[j], vals[j])
        invariant forall j :: |keys| - i + 1 <= j < |keys| ==> visit.Visit(keys[j], vals[j])
        invariant !completed ==> 1 <= i && !visit.Visit(keys[|keys| - i], vals[|keys| - i])
        decreases |keys| - i
      {
        if visit.Visit(keys[|keys| - 1 - i], vals[|keys| - 1 - i]) {
        } else {
          completed := false;
        }
        i := i + 1;
      }
      count := i;
    }

    // DeleteFunc: every entry fx keeps survives, in order and still
    // sorted; deleted reports whether anything went.
    method DeleteFunc(fx: (int, int) -> bool) returns (deleted: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures keys == KeepKeys(old(keys), old(vals), fx, |old(keys)|)
      ensures vals == KeepVals(old(keys), old(vals), fx, |old(keys)|)
      ensures deleted <==> exists j :: 0 <= j < |old(keys)| && fx(old(keys[j]), old(vals[j]))
    {
      var k0, v0 := keys, vals;
      var keepK: seq<int> := [];
      var keepV: seq<int> := [];
      deleted := false;
      var i := 0;
      while i < |k0|
        invariant 0 <= i <= |k0|
        invariant keepK == KeepKeys(k0, v0, fx, i)
        invariant keepV == KeepVals(k0, v0, fx, i)
        invariant deleted <==> exists j :: 0 <= j < i && fx(k0[j], v0[j])
        decreases |k0| - i
      {
        if fx(k0[i], v0[i]) {
          deleted := true;
        } else {
          keepK := keepK + [k0[i]];
          keepV := keepV + [v0[i]];
        }
        i := i + 1;
      }
      keys, vals := keepK, keepV;
      KeepLen(k0, v0, fx, |k0|);
      KeepSorted(k0, v0, fx, |k0|, cmp.Compare);
    }
  }
}
