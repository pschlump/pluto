// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 1 Dafny model for pluto/merge_sort (merge_sort/merge_sort.go):
// split into focused modules (MergeSortCore, MergeSortBottomUp,
// MergeSortInversions) so Z3 contexts stay small and deterministic.
//
// Models elements with satellite tags `Item(key, tag)` and verifies:
//   - InsertionSort (cutoff = 7, hoisted-value strictly-greater shift):
//       sortedness, multiset permutation, stability, termination
//   - MergeInto (take-left-on-tie merge):
//       sortedness, multiset permutation, stability, termination
//   - SortTopDown (algs4 MergeX lineage with cutoff + ordered-skip):
//       sortedness, multiset permutation, stability, termination
//   - SortBottomUp (algs4 MergeBU iterative runs of width 1, 2, 4, ...):
//       sortedness, multiset permutation, stability, termination
//   - Inversions (top-down merge inversion count on a private copy):
//       exact equality with the mathematical pair-inversion count, purity

module MergeSortCore {

  datatype Item = Item(key: int, tag: int)

  const InsertionCutoff: int := 7

  ghost predicate {:opaque} SortedByKey(s: seq<Item>) {
    forall i, j :: 0 <= i < j < |s| ==> s[i].key <= s[j].key
  }

  lemma SortedEmptyOrSingle(s: seq<Item>)
    requires |s| <= 1
    ensures SortedByKey(s)
  {
    reveal SortedByKey();
  }

  lemma SortedConcatAdjacent(a: seq<Item>, b: seq<Item>)
    requires SortedByKey(a) && SortedByKey(b)
    requires |a| == 0 || |b| == 0 || a[|a| - 1].key <= b[0].key
    ensures SortedByKey(a + b)
  {
    reveal SortedByKey();
  }

  lemma SortedStepAdjacent(s: seq<Item>, idx: int)
    requires SortedByKey(s)
    requires 0 <= idx && idx + 1 < |s|
    ensures s[idx].key <= s[idx + 1].key
  {
    reveal SortedByKey();
  }

  lemma SortedInsertSplit(leftPart: seq<Item>, rightPart: seq<Item>, v: Item)
    requires SortedByKey(leftPart + rightPart)
    requires |leftPart| == 0 || leftPart[|leftPart| - 1].key <= v.key
    requires forall m :: 0 <= m < |rightPart| ==> v.key < rightPart[m].key
    ensures SortedByKey(leftPart + [v] + rightPart)
  {
    reveal SortedByKey();
    var both := leftPart + rightPart;
    forall a, b | 0 <= a < b < |leftPart|
      ensures leftPart[a].key <= leftPart[b].key
    {
      assert both[a] == leftPart[a] && both[b] == leftPart[b];
    }
    forall a, b | 0 <= a < b < |rightPart|
      ensures rightPart[a].key <= rightPart[b].key
    {
      assert both[|leftPart| + a] == rightPart[a] && both[|leftPart| + b] == rightPart[b];
    }
    AppendSorted(leftPart, v);
    SortedConcatAdjacent(leftPart + [v], rightPart);
  }

  // Exact subsequence of items in `s` whose key equals `k`, in order.
  ghost function FilterByKey(s: seq<Item>, k: int): seq<Item>
    decreases |s|
  {
    if |s| == 0 then []
    else
      var rest := FilterByKey(s[..|s| - 1], k);
      if s[|s| - 1].key == k then rest + [s[|s| - 1]] else rest
  }

  // Stability: for every key k, items with key k appear in the exact same order.
  ghost predicate {:opaque} Stable(before: seq<Item>, after: seq<Item>) {
    forall k: int {:trigger FilterByKey(after, k)} {:trigger FilterByKey(before, k)} ::
      FilterByKey(after, k) == FilterByKey(before, k)
  }

  lemma FilterByKeyConcat(a: seq<Item>, b: seq<Item>, k: int)
    ensures FilterByKey(a + b, k) == FilterByKey(a, k) + FilterByKey(b, k)
    decreases |b|
  {
    if |b| == 0 {
      assert a + b == a;
    } else {
      var bPrefix := b[..|b| - 1];
      assert (a + b)[..|a + b| - 1] == a + bPrefix;
      FilterByKeyConcat(a, bPrefix, k);
    }
  }

  lemma FilterByKeyEmpty(s: seq<Item>, k: int)
    requires forall i :: 0 <= i < |s| ==> s[i].key != k
    ensures FilterByKey(s, k) == []
    decreases |s|
  {
    if |s| > 0 {
      FilterByKeyEmpty(s[..|s| - 1], k);
    }
  }

  lemma StableRefl(s: seq<Item>)
    ensures Stable(s, s)
  {
    reveal Stable();
  }

  lemma StableTrans(a: seq<Item>, b: seq<Item>, c: seq<Item>)
    requires Stable(a, b) && Stable(b, c)
    ensures Stable(a, c)
  {
    reveal Stable();
  }

  lemma StableConcat(a1: seq<Item>, a2: seq<Item>, b1: seq<Item>, b2: seq<Item>)
    requires Stable(a1, a2) && Stable(b1, b2)
    ensures Stable(a1 + b1, a2 + b2)
  {
    reveal Stable();
    forall k: int
      ensures FilterByKey(a2 + b2, k) == FilterByKey(a1 + b1, k)
    {
      FilterByKeyConcat(a1, b1, k);
      FilterByKeyConcat(a2, b2, k);
    }
  }

  lemma StableSliceReplace(a: seq<Item>, b: seq<Item>, lo: int, hi: int)
    requires |a| == |b|
    requires 0 <= lo <= hi <= |a|
    requires a[..lo] == b[..lo] && a[hi..] == b[hi..]
    requires Stable(a[lo..hi], b[lo..hi])
    ensures Stable(a, b)
  {
    assert a == a[..lo] + a[lo..hi] + a[hi..];
    assert b == b[..lo] + b[lo..hi] + b[hi..];
    StableRefl(a[..lo]);
    StableRefl(a[hi..]);
    StableConcat(a[..lo], b[..lo], a[lo..hi], b[lo..hi]);
    StableConcat(a[..lo] + a[lo..hi], b[..lo] + b[lo..hi], a[hi..], b[hi..]);
  }

  lemma StableInsertStep(leftPart: seq<Item>, rightPart: seq<Item>, v: Item)
    requires forall m :: 0 <= m < |rightPart| ==> rightPart[m].key > v.key
    ensures Stable((leftPart + rightPart) + [v], leftPart + [v] + rightPart)
  {
    reveal Stable();
    forall k: int
      ensures FilterByKey(leftPart + [v] + rightPart, k) == FilterByKey((leftPart + rightPart) + [v], k)
    {
      FilterByKeyConcat(leftPart, rightPart, k);
      FilterByKeyConcat(leftPart + rightPart, [v], k);
      FilterByKeyConcat(leftPart, [v], k);
      FilterByKeyConcat(leftPart + [v], rightPart, k);
      if v.key == k {
        FilterByKeyEmpty(rightPart, k);
      } else {
        assert FilterByKey([v], k) == [];
      }
    }
  }

  lemma StableMergeTakeRight(out: seq<Item>, leftRem: seq<Item>, elem: Item, rightTail: seq<Item>)
    requires forall m :: 0 <= m < |leftRem| ==> leftRem[m].key > elem.key
    ensures Stable(out + leftRem + ([elem] + rightTail), (out + [elem]) + leftRem + rightTail)
  {
    reveal Stable();
    forall k: int
      ensures FilterByKey((out + [elem]) + leftRem + rightTail, k) ==
              FilterByKey(out + leftRem + ([elem] + rightTail), k)
    {
      FilterByKeyConcat(out, leftRem, k);
      FilterByKeyConcat(out + leftRem, [elem] + rightTail, k);
      FilterByKeyConcat([elem], rightTail, k);
      FilterByKeyConcat(out, [elem], k);
      FilterByKeyConcat(out + [elem], leftRem, k);
      FilterByKeyConcat((out + [elem]) + leftRem, rightTail, k);
      if elem.key == k {
        FilterByKeyEmpty(leftRem, k);
      } else {
        assert FilterByKey([elem], k) == [];
      }
    }
  }

  lemma AppendSorted(s: seq<Item>, x: Item)
    requires SortedByKey(s)
    requires |s| == 0 || s[|s| - 1].key <= x.key
    ensures SortedByKey(s + [x])
  {
    reveal SortedByKey();
  }

  lemma SortedSuffixLowerBound(s: seq<Item>, idx: int)
    requires SortedByKey(s)
    requires 0 <= idx < |s|
    ensures forall m :: 0 <= m < |s[idx..]| ==> s[idx..][m].key >= s[idx].key
  {
    reveal SortedByKey();
  }

  method CopyRange(src: array<Item>, dst: array<Item>, lo: int, hi: int)
    requires src != dst && src.Length == dst.Length
    requires 0 <= lo <= hi < src.Length
    modifies dst
    ensures dst[lo..hi + 1] == src[lo..hi + 1]
    ensures forall t :: lo <= t <= hi ==> dst[t] == src[t]
  {
    var c := lo;
    while c <= hi
      invariant lo <= c <= hi + 1
      invariant dst[lo..c] == src[lo..c]
      invariant forall t :: lo <= t < c ==> dst[t] == src[t]
      decreases hi + 1 - c
    {
      dst[c] := src[c];
      c := c + 1;
    }
  }

  // -------------------------------------------------------------------------
  // 1. Stable InsertionSort (algs4 MergeX cutoff path)
  // -------------------------------------------------------------------------

  method InsertOne(data: array<Item>, lo: int, i: int)
    requires 0 <= lo < i < data.Length
    requires SortedByKey(data[lo..i])
    modifies data
    ensures data[..lo] == old(data[..lo])
    ensures data[i + 1..] == old(data[i + 1..])
    ensures SortedByKey(data[lo..i + 1])
    ensures multiset(data[lo..i + 1]) == old(multiset(data[lo..i + 1]))
    ensures Stable(old(data[lo..i + 1]), data[lo..i + 1])
  {
    ghost var beforePass := data[lo..i];
    var v := data[i];
    assert old(data[lo..i + 1]) == beforePass + [v];
    var j := i;
    while j > lo && data[j - 1].key > v.key
      invariant lo <= j <= i
      invariant data[..lo] == old(data[..lo])
      invariant data[i + 1..] == old(data[i + 1..])
      invariant forall m :: lo <= m < j ==> data[m] == beforePass[m - lo]
      invariant forall m :: j < m <= i ==> data[m] == beforePass[m - 1 - lo]
      invariant forall m :: j < m <= i ==> data[m].key > v.key
      decreases j - lo
    {
      data[j] := data[j - 1];
      j := j - 1;
    }
    data[j] := v;

    ghost var leftPart := beforePass[..j - lo];
    ghost var rightPart := beforePass[j - lo..];
    assert beforePass == leftPart + rightPart;
    assert data[lo..i + 1] == leftPart + [v] + rightPart;
    assert forall m :: 0 <= m < |rightPart| ==> rightPart[m] == data[j + 1 + m];
    assert forall m :: 0 <= m < |rightPart| ==> rightPart[m].key > v.key;
    SortedInsertSplit(leftPart, rightPart, v);
    assert multiset(leftPart + [v] + rightPart) == multiset(leftPart) + multiset{v} + multiset(rightPart);
    assert multiset(beforePass + [v]) == multiset(leftPart) + multiset(rightPart) + multiset{v};
    StableInsertStep(leftPart, rightPart, v);
  }

  method InsertionSort(data: array<Item>, lo: int, hi: int)
    requires 0 <= lo <= hi < data.Length
    modifies data
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures SortedByKey(data[lo..hi + 1])
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures Stable(old(data[lo..hi + 1]), data[lo..hi + 1])
  {
    SortedEmptyOrSingle(data[lo..lo + 1]);
    StableRefl(data[lo..lo + 1]);
    var i := lo + 1;
    while i <= hi
      invariant lo + 1 <= i <= hi + 1
      invariant data[..lo] == old(data[..lo])
      invariant data[i..] == old(data[i..])
      invariant SortedByKey(data[lo..i])
      invariant multiset(data[lo..i]) == old(multiset(data[lo..i]))
      invariant Stable(old(data[lo..i]), data[lo..i])
      decreases hi + 1 - i
    {
      ghost var prevPrefix := data[lo..i];
      ghost var v := data[i];
      assert data[lo..i + 1] == prevPrefix + [v];
      assert old(data[lo..i + 1]) == old(data[lo..i]) + [v];
      StableRefl([v]);
      StableConcat(old(data[lo..i]), prevPrefix, [v], [v]);
      InsertOne(data, lo, i);
      StableTrans(old(data[lo..i + 1]), prevPrefix + [v], data[lo..i + 1]);
      i := i + 1;
    }
  }

  // -------------------------------------------------------------------------
  // 2. Stable MergeInto (take-left-on-tie)
  // -------------------------------------------------------------------------

  // Isolates the array write + slice-append fact so merge loops reason purely
  // over sequences without triggering array-update extensionality in Z3.
  method WriteElem(data: array<Item>, lo: int, k: int, hi: int, elem: Item)
    requires 0 <= lo <= k <= hi < data.Length
    modifies data
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures data[lo..k + 1] == old(data[lo..k]) + [elem]
    ensures data[k] == elem
  {
    data[k] := elem;
  }

  lemma DropOne(s: seq<Item>, idx: int)
    requires 0 <= idx < |s|
    ensures s[idx..][1..] == s[idx + 1..]
  {}

  lemma MultisetMoveLeft(out: seq<Item>, elem: Item, remL': seq<Item>, remR: seq<Item>)
    ensures multiset(out + [elem]) + multiset(remL') + multiset(remR) ==
            multiset(out) + multiset([elem] + remL') + multiset(remR)
  {
    assert multiset(out + [elem]) == multiset(out) + multiset{elem};
    assert multiset([elem] + remL') == multiset{elem} + multiset(remL');
  }

  lemma MultisetMoveRight(out: seq<Item>, remL: seq<Item>, elem: Item, remR': seq<Item>)
    ensures multiset(out + [elem]) + multiset(remL) + multiset(remR') ==
            multiset(out) + multiset(remL) + multiset([elem] + remR')
  {
    assert multiset(out + [elem]) == multiset(out) + multiset{elem};
    assert multiset([elem] + remR') == multiset{elem} + multiset(remR');
  }

  method {:isolate_assertions} MergeInto(data: array<Item>, aux: array<Item>, lo: int, mid: int, hi: int)
    requires data != aux
    requires data.Length == aux.Length
    requires 0 <= lo <= mid < hi < data.Length
    requires SortedByKey(data[lo..mid + 1])
    requires SortedByKey(data[mid + 1..hi + 1])
    modifies data, aux
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures SortedByKey(data[lo..hi + 1])
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures Stable(old(data[lo..hi + 1]), data[lo..hi + 1])
  {
    ghost var origLeft := data[lo..mid + 1];
    ghost var origRight := data[mid + 1..hi + 1];
    ghost var origRange := data[lo..hi + 1];
    assert origRange == origLeft + origRight;

    CopyRange(data, aux, lo, hi);
    assert aux[lo..mid + 1] == origLeft;
    assert aux[mid + 1..hi + 1] == origRight;
    ghost var out: seq<Item> := [];
    ghost var remL: seq<Item> := origLeft;
    ghost var remR: seq<Item> := origRight;
    assert data[lo..lo] == out;
    SortedEmptyOrSingle(out);
    assert out + remL + remR == origRange;
    assert multiset(out) + multiset(remL) + multiset(remR) == multiset(origRange);
    StableRefl(origRange);

    var i := lo;
    var j := mid + 1;
    var k := lo;
    while k <= hi
      invariant lo <= i <= mid + 1
      invariant mid + 1 <= j <= hi + 1
      invariant k == lo + (i - lo) + (j - (mid + 1))
      invariant lo <= k <= hi + 1
      invariant data[..lo] == old(data[..lo])
      invariant data[hi + 1..] == old(data[hi + 1..])
      invariant aux[lo..mid + 1] == origLeft
      invariant aux[mid + 1..hi + 1] == origRight
      invariant data[lo..k] == out
      invariant remL == origLeft[i - lo..]
      invariant remR == origRight[j - (mid + 1)..]
      invariant SortedByKey(out)
      invariant |out| > 0 && |remL| > 0 ==> out[|out| - 1].key <= remL[0].key
      invariant |out| > 0 && |remR| > 0 ==> out[|out| - 1].key <= remR[0].key
      invariant multiset(out) + multiset(remL) + multiset(remR) == multiset(origRange)
      invariant Stable(origRange, out + remL + remR)
      decreases hi + 1 - k
    {
      var takeLeft := i <= mid && (j > hi || aux[i].key <= aux[j].key);
      var elem: Item;
      if takeLeft {
        elem := aux[i];
        assert elem == remL[0];
        ghost var nextRemL := remL[1..];
        DropOne(origLeft, i - lo);
        assert remL == [elem] + nextRemL;
        MultisetMoveLeft(out, elem, nextRemL, remR);
        assert (out + [elem]) + nextRemL + remR == out + remL + remR;
        if i + 1 <= mid {
          SortedStepAdjacent(origLeft, i - lo);
        }
        remL := nextRemL;
        i := i + 1;
      } else {
        elem := aux[j];
        assert elem == remR[0];
        ghost var nextRemR := remR[1..];
        DropOne(origRight, j - (mid + 1));
        assert remR == [elem] + nextRemR;
        MultisetMoveRight(out, remL, elem, nextRemR);
        if i <= mid {
          SortedSuffixLowerBound(origLeft, i - lo);
          StableMergeTakeRight(out, remL, elem, nextRemR);
          StableTrans(origRange, out + remL + remR, (out + [elem]) + remL + nextRemR);
        } else {
          assert remL == [];
          assert (out + [elem]) + [] + nextRemR == out + remL + remR;
        }
        if j + 1 <= hi {
          SortedStepAdjacent(origRight, j - (mid + 1));
        }
        remR := nextRemR;
        j := j + 1;
      }
      AppendSorted(out, elem);
      WriteElem(data, lo, k, hi, elem);
      out := out + [elem];
      k := k + 1;
    }

    assert remL == [] && remR == [];
    assert out + [] + [] == out;
  }

  // -------------------------------------------------------------------------
  // 3. SortTopDown (algs4 MergeX lineage: cutoff = 7 + ordered-skip)
  // -------------------------------------------------------------------------

  method SortTopDownRange(data: array<Item>, aux: array<Item>, lo: int, hi: int)
    requires data != aux
    requires data.Length == aux.Length
    requires 0 <= lo <= hi < data.Length
    modifies data, aux
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures SortedByKey(data[lo..hi + 1])
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures Stable(old(data[lo..hi + 1]), data[lo..hi + 1])
    decreases hi - lo
  {
    if hi - lo < InsertionCutoff {
      InsertionSort(data, lo, hi);
      return;
    }
    var mid := lo + (hi - lo) / 2;
    ghost var origLeft := data[lo..mid + 1];
    ghost var origRight := data[mid + 1..hi + 1];
    assert old(data[lo..hi + 1]) == origLeft + origRight;

    SortTopDownRange(data, aux, lo, mid);
    ghost var sortedLeft := data[lo..mid + 1];
    assert data[mid + 1..hi + 1] == origRight;
    SortTopDownRange(data, aux, mid + 1, hi);
    ghost var sortedRight := data[mid + 1..hi + 1];
    assert data[lo..mid + 1] == sortedLeft;
    assert data[lo..hi + 1] == data[lo..mid + 1] + data[mid + 1..hi + 1];
    assert data[lo..hi + 1] == sortedLeft + sortedRight;
    StableConcat(origLeft, sortedLeft, origRight, sortedRight);

    if data[mid].key <= data[mid + 1].key {
      SortedConcatAdjacent(sortedLeft, sortedRight);
      return;
    }
    ghost var preMerge := data[lo..hi + 1];
    MergeInto(data, aux, lo, mid, hi);
    StableTrans(old(data[lo..hi + 1]), preMerge, data[lo..hi + 1]);
  }

  method SortTopDown(data: array<Item>)
    modifies data
    ensures SortedByKey(data[..])
    ensures multiset(data[..]) == old(multiset(data[..]))
    ensures Stable(old(data[..]), data[..])
  {
    if data.Length <= 1 {
      SortedEmptyOrSingle(data[..]);
      StableRefl(data[..]);
      return;
    }
    assert data[0..data.Length] == data[..];
    var aux := new Item[data.Length];
    SortTopDownRange(data, aux, 0, data.Length - 1);
    assert data[0..data.Length] == data[..];
  }
}

module MergeSortBottomUp {
  import opened MergeSortCore

  ghost function MinInt(a: int, b: int): int {
    if a < b then a else b
  }

  ghost predicate RunsSortedFrom(s: seq<Item>, width: int, lo: int)
    requires width >= 1 && lo >= 0
    decreases |s| - lo
  {
    if lo >= |s| then true
    else
      SortedByKey(s[lo..MinInt(lo + width, |s|)]) &&
      RunsSortedFrom(s, width, lo + width)
  }

  lemma RunsSortedFromFrame(s1: seq<Item>, s2: seq<Item>, width: int, lo: int)
    requires width >= 1 && 0 <= lo && |s1| == |s2|
    requires lo <= |s1| ==> s1[lo..] == s2[lo..]
    requires RunsSortedFrom(s1, width, lo)
    ensures RunsSortedFrom(s2, width, lo)
    decreases |s1| - lo
  {
    if lo < |s1| {
      var hi := MinInt(lo + width, |s1|);
      assert s1[lo..hi] == s2[lo..hi];
      RunsSortedFromFrame(s1, s2, width, lo + width);
    }
  }

  lemma RunsSortedWidthOne(s: seq<Item>, lo: int)
    requires 0 <= lo
    ensures RunsSortedFrom(s, 1, lo)
    decreases |s| - lo
  {
    if lo < |s| {
      SortedEmptyOrSingle(s[lo..MinInt(lo + 1, |s|)]);
      RunsSortedWidthOne(s, lo + 1);
    }
  }

  method {:isolate_assertions} BottomUpPassFrom(data: array<Item>, aux: array<Item>, width: int, lo: int)
    requires data != aux && data.Length == aux.Length
    requires 1 <= width < data.Length
    requires 0 <= lo
    requires RunsSortedFrom(data[..], width, lo)
    modifies data, aux
    ensures data[..MinInt(lo, data.Length)] == old(data[..MinInt(lo, data.Length)])
    ensures multiset(data[..]) == old(multiset(data[..]))
    ensures Stable(old(data[..]), data[..])
    ensures RunsSortedFrom(data[..], 2 * width, lo)
    decreases data.Length - lo
  {
    var n := data.Length;
    StableRefl(data[..]);
    if lo >= n - width {
      if lo < n {
        assert MinInt(lo + width, n) == n;
        assert MinInt(lo + 2 * width, n) == n;
      }
      return;
    }
    var mid := lo + width - 1;
    var hi := if lo + 2 * width - 1 < n - 1 then lo + 2 * width - 1 else n - 1;
    assert MinInt(lo + width, n) == mid + 1;
    assert MinInt(lo + 2 * width, n) == hi + 1;

    ghost var beforeRun := data[..];
    MergeInto(data, aux, lo, mid, hi);
    StableSliceReplace(beforeRun, data[..], lo, hi + 1);
    assert multiset(data[..]) == multiset(beforeRun) by {
      assert data[..] == data[..lo] + data[lo..hi + 1] + data[hi + 1..];
      assert beforeRun == beforeRun[..lo] + beforeRun[lo..hi + 1] + beforeRun[hi + 1..];
    }
    RunsSortedFromFrame(beforeRun, data[..], width, lo + 2 * width);

    ghost var afterMerge := data[..];
    BottomUpPassFrom(data, aux, width, lo + 2 * width);
    StableTrans(beforeRun, afterMerge, data[..]);
    assert data[..hi + 1] == afterMerge[..hi + 1];
    assert data[lo..hi + 1] == afterMerge[lo..hi + 1];
    assert data[..lo] == beforeRun[..lo];
  }

  method SortBottomUp(data: array<Item>)
    modifies data
    ensures SortedByKey(data[..])
    ensures multiset(data[..]) == old(multiset(data[..]))
    ensures Stable(old(data[..]), data[..])
  {
    var n := data.Length;
    StableRefl(data[..]);
    if n <= 1 {
      SortedEmptyOrSingle(data[..]);
      return;
    }
    RunsSortedWidthOne(data[..], 0);
    var aux := new Item[n];
    var width := 1;
    while width < n
      invariant 1 <= width
      invariant multiset(data[..]) == old(multiset(data[..]))
      invariant Stable(old(data[..]), data[..])
      invariant RunsSortedFrom(data[..], width, 0)
      decreases n - width
    {
      ghost var beforePass := data[..];
      BottomUpPassFrom(data, aux, width, 0);
      StableTrans(old(data[..]), beforePass, data[..]);
      width := width * 2;
    }
    assert MinInt(width, n) == n;
    assert data[0..n] == data[..];
  }
}

module MergeSortInversions {
  import opened MergeSortCore

  ghost function InvPairsWithRight(s: seq<Item>, x: Item): int
    decreases |s|
  {
    if |s| == 0 then 0
    else InvPairsWithRight(s[..|s| - 1], x) + (if s[|s| - 1].key > x.key then 1 else 0)
  }

  ghost function InvCount(s: seq<Item>): int
    decreases |s|
  {
    if |s| <= 1 then 0
    else InvCount(s[..|s| - 1]) + InvPairsWithRight(s[..|s| - 1], s[|s| - 1])
  }

  ghost function CrossInv(a: seq<Item>, b: seq<Item>): int
    decreases |b|
  {
    if |b| == 0 then 0
    else CrossInv(a, b[..|b| - 1]) + InvPairsWithRight(a, b[|b| - 1])
  }

  lemma InvPairsConcat(a: seq<Item>, b: seq<Item>, x: Item)
    ensures InvPairsWithRight(a + b, x) == InvPairsWithRight(a, x) + InvPairsWithRight(b, x)
    decreases |b|
  {
    if |b| == 0 {
      assert a + b == a;
    } else {
      assert (a + b)[..|a + b| - 1] == a + b[..|b| - 1];
      InvPairsConcat(a, b[..|b| - 1], x);
    }
  }

  lemma InvCountConcat(a: seq<Item>, b: seq<Item>)
    ensures InvCount(a + b) == InvCount(a) + InvCount(b) + CrossInv(a, b)
    decreases |b|
  {
    if |b| == 0 {
      assert a + b == a;
    } else if |b| == 1 {
      assert (a + b)[..|a + b| - 1] == a;
      assert b[..0] == [];
    } else {
      var bp := b[..|b| - 1];
      var last := b[|b| - 1];
      assert (a + b)[..|a + b| - 1] == a + bp;
      InvCountConcat(a, bp);
      InvPairsConcat(a, bp, last);
    }
  }

  lemma InvPairsMultiset(a: seq<Item>, b: seq<Item>, x: Item)
    requires multiset(a) == multiset(b)
    ensures InvPairsWithRight(a, x) == InvPairsWithRight(b, x)
    decreases |a|
  {
    if |a| == 0 {
      assert |b| == 0;
    } else {
      var y := a[|a| - 1];
      var a' := a[..|a| - 1];
      assert a == a' + [y];
      assert y in multiset(b);
      var idx :| 0 <= idx < |b| && b[idx] == y;
      var b' := b[..idx] + b[idx + 1..];
      assert b == (b[..idx] + [y]) + b[idx + 1..];
      assert multiset(a) == multiset(a') + multiset{y};
      assert multiset(b) == multiset(b') + multiset{y};
      assert multiset(a') == multiset(a) - multiset{y};
      assert multiset(b') == multiset(b) - multiset{y};
      assert multiset(a') == multiset(b');
      InvPairsMultiset(a', b', x);
      InvPairsConcat(b[..idx], [y], x);
      InvPairsConcat(b[..idx] + [y], b[idx + 1..], x);
      InvPairsConcat(b[..idx], b[idx + 1..], x);
    }
  }

  lemma CrossInvMultiset(a1: seq<Item>, a2: seq<Item>, b1: seq<Item>, b2: seq<Item>)
    requires multiset(a1) == multiset(a2)
    requires multiset(b1) == multiset(b2)
    ensures CrossInv(a1, b1) == CrossInv(a2, b2)
  {
    CrossInvLeft(a1, a2, b1);
    CrossInvRight(a2, b1, b2);
  }

  lemma CrossInvLeft(a1: seq<Item>, a2: seq<Item>, b: seq<Item>)
    requires multiset(a1) == multiset(a2)
    ensures CrossInv(a1, b) == CrossInv(a2, b)
    decreases |b|
  {
    if |b| > 0 {
      CrossInvLeft(a1, a2, b[..|b| - 1]);
      InvPairsMultiset(a1, a2, b[|b| - 1]);
    }
  }

  lemma CrossInvConcatRight(a: seq<Item>, b1: seq<Item>, b2: seq<Item>)
    ensures CrossInv(a, b1 + b2) == CrossInv(a, b1) + CrossInv(a, b2)
    decreases |b2|
  {
    if |b2| == 0 {
      assert b1 + b2 == b1;
    } else {
      assert (b1 + b2)[..|b1 + b2| - 1] == b1 + b2[..|b2| - 1];
      CrossInvConcatRight(a, b1, b2[..|b2| - 1]);
    }
  }

  lemma CrossInvRight(a: seq<Item>, b1: seq<Item>, b2: seq<Item>)
    requires multiset(b1) == multiset(b2)
    ensures CrossInv(a, b1) == CrossInv(a, b2)
    decreases |b1|
  {
    if |b1| == 0 {
      assert |b2| == 0;
    } else {
      var y := b1[|b1| - 1];
      var b1' := b1[..|b1| - 1];
      assert b1 == b1' + [y];
      assert y in multiset(b2);
      var idx :| 0 <= idx < |b2| && b2[idx] == y;
      var b2' := b2[..idx] + b2[idx + 1..];
      assert b2 == (b2[..idx] + [y]) + b2[idx + 1..];
      assert multiset(b1) == multiset(b1') + multiset{y};
      assert multiset(b2) == multiset(b2') + multiset{y};
      assert multiset(b1') == multiset(b1) - multiset{y};
      assert multiset(b2') == multiset(b2) - multiset{y};
      assert multiset(b1') == multiset(b2');
      CrossInvRight(a, b1', b2');
      CrossInvConcatRight(a, b2[..idx], [y]);
      CrossInvConcatRight(a, b2[..idx] + [y], b2[idx + 1..]);
      CrossInvConcatRight(a, b2[..idx], b2[idx + 1..]);
    }
  }

  lemma CrossInvConsLeft(x: Item, a: seq<Item>, b: seq<Item>)
    requires forall m :: 0 <= m < |b| ==> x.key <= b[m].key
    ensures CrossInv([x] + a, b) == CrossInv(a, b)
    decreases |b|
  {
    if |b| > 0 {
      CrossInvConsLeft(x, a, b[..|b| - 1]);
      InvPairsConcat([x], a, b[|b| - 1]);
      assert InvPairsWithRight([x], b[|b| - 1]) == 0;
    }
  }

  lemma CrossInvConsRight(a: seq<Item>, y: Item, b: seq<Item>)
    requires forall m :: 0 <= m < |a| ==> a[m].key > y.key
    ensures CrossInv(a, [y] + b) == |a| + CrossInv(a, b)
  {
    CrossInvConcatRight(a, [y], b);
    InvPairsAllGreater(a, y);
  }

  lemma InvPairsAllGreater(a: seq<Item>, y: Item)
    requires forall m :: 0 <= m < |a| ==> a[m].key > y.key
    ensures InvPairsWithRight(a, y) == |a|
    decreases |a|
  {
    if |a| > 0 {
      InvPairsAllGreater(a[..|a| - 1], y);
    }
  }

  lemma CrossInvEmptyLeft(b: seq<Item>)
    ensures CrossInv([], b) == 0
    decreases |b|
  {
    if |b| > 0 {
      CrossInvEmptyLeft(b[..|b| - 1]);
    }
  }

  method {:isolate_assertions} MergeCountInv(data: array<Item>, aux: array<Item>, lo: int, mid: int, hi: int) returns (cross: int)
    requires data != aux
    requires data.Length == aux.Length
    requires 0 <= lo <= mid < hi < data.Length
    requires SortedByKey(data[lo..mid + 1])
    requires SortedByKey(data[mid + 1..hi + 1])
    modifies data, aux
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures SortedByKey(data[lo..hi + 1])
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures cross == CrossInv(old(data[lo..mid + 1]), old(data[mid + 1..hi + 1]))
  {
    ghost var sortedLeft := data[lo..mid + 1];
    ghost var sortedRight := data[mid + 1..hi + 1];
    assert old(data[lo..hi + 1]) == sortedLeft + sortedRight;

    CopyRange(data, aux, lo, hi);
    assert aux[lo..mid + 1] == sortedLeft;
    assert aux[mid + 1..hi + 1] == sortedRight;
    ghost var out: seq<Item> := [];
    ghost var remL: seq<Item> := sortedLeft;
    ghost var remR: seq<Item> := sortedRight;
    assert data[lo..lo] == out;
    SortedEmptyOrSingle(out);

    cross := 0;
    var i := lo;
    var j := mid + 1;
    var k := lo;
    while k <= hi
      invariant lo <= i <= mid + 1
      invariant mid + 1 <= j <= hi + 1
      invariant k == lo + (i - lo) + (j - (mid + 1))
      invariant lo <= k <= hi + 1
      invariant data[..lo] == old(data[..lo])
      invariant data[hi + 1..] == old(data[hi + 1..])
      invariant aux[lo..mid + 1] == sortedLeft
      invariant aux[mid + 1..hi + 1] == sortedRight
      invariant data[lo..k] == out
      invariant remL == sortedLeft[i - lo..]
      invariant remR == sortedRight[j - (mid + 1)..]
      invariant SortedByKey(out)
      invariant |out| > 0 && |remL| > 0 ==> out[|out| - 1].key <= remL[0].key
      invariant |out| > 0 && |remR| > 0 ==> out[|out| - 1].key <= remR[0].key
      invariant multiset(out) + multiset(remL) + multiset(remR) ==
        multiset(sortedLeft) + multiset(sortedRight)
      invariant cross + CrossInv(remL, remR) == CrossInv(sortedLeft, sortedRight)
      decreases hi + 1 - k
    {
      var takeLeft := i <= mid && (j > hi || aux[i].key <= aux[j].key);
      var elem: Item;
      if takeLeft {
        elem := aux[i];
        assert elem == remL[0];
        ghost var nextRemL := remL[1..];
        DropOne(sortedLeft, i - lo);
        assert remL == [elem] + nextRemL;
        MultisetMoveLeft(out, elem, nextRemL, remR);
        if j <= hi {
          SortedSuffixLowerBound(sortedRight, j - (mid + 1));
          CrossInvConsLeft(elem, nextRemL, remR);
        }
        if i + 1 <= mid {
          SortedStepAdjacent(sortedLeft, i - lo);
          assert elem.key <= nextRemL[0].key;
        }
        if j <= hi {
          assert elem.key <= remR[0].key;
        }
        remL := nextRemL;
        i := i + 1;
      } else {
        elem := aux[j];
        assert elem == remR[0];
        ghost var nextRemR := remR[1..];
        DropOne(sortedRight, j - (mid + 1));
        assert remR == [elem] + nextRemR;
        MultisetMoveRight(out, remL, elem, nextRemR);
        if i <= mid {
          SortedSuffixLowerBound(sortedLeft, i - lo);
          CrossInvConsRight(remL, elem, nextRemR);
          cross := cross + (mid - i + 1);
          assert elem.key <= remL[0].key;
        } else {
          assert remL == [];
          CrossInvEmptyLeft(remR);
          CrossInvEmptyLeft(nextRemR);
        }
        if j + 1 <= hi {
          SortedStepAdjacent(sortedRight, j - (mid + 1));
          assert elem.key <= nextRemR[0].key;
        }
        remR := nextRemR;
        j := j + 1;
      }
      AppendSorted(out, elem);
      WriteElem(data, lo, k, hi, elem);
      out := out + [elem];
      k := k + 1;
    }

    assert remL == [] && remR == [];
  }

  method CountInversionsRange(data: array<Item>, aux: array<Item>, lo: int, hi: int) returns (inv: int)
    requires data != aux
    requires data.Length == aux.Length
    requires 0 <= lo <= hi < data.Length
    modifies data, aux
    ensures data[..lo] == old(data[..lo])
    ensures data[hi + 1..] == old(data[hi + 1..])
    ensures SortedByKey(data[lo..hi + 1])
    ensures multiset(data[lo..hi + 1]) == old(multiset(data[lo..hi + 1]))
    ensures inv == InvCount(old(data[lo..hi + 1]))
    decreases hi - lo
  {
    if hi <= lo {
      SortedEmptyOrSingle(data[lo..hi + 1]);
      return 0;
    }
    var mid := lo + (hi - lo) / 2;
    ghost var origLeft := data[lo..mid + 1];
    ghost var origRight := data[mid + 1..hi + 1];
    assert old(data[lo..hi + 1]) == origLeft + origRight;

    var leftInv := CountInversionsRange(data, aux, lo, mid);
    ghost var sortedLeft := data[lo..mid + 1];
    assert data[mid + 1..hi + 1] == origRight;
    var rightInv := CountInversionsRange(data, aux, mid + 1, hi);
    ghost var sortedRight := data[mid + 1..hi + 1];
    assert data[lo..mid + 1] == sortedLeft;

    InvCountConcat(origLeft, origRight);
    CrossInvMultiset(origLeft, sortedLeft, origRight, sortedRight);
    assert data[lo..hi + 1] == data[lo..mid + 1] + data[mid + 1..hi + 1];
    assert data[lo..hi + 1] == sortedLeft + sortedRight;

    var cross := MergeCountInv(data, aux, lo, mid, hi);
    return leftInv + rightInv + cross;
  }

  // Pure: copies input into a fresh array so caller's array is unmodified.
  method Inversions(data: array<Item>) returns (inv: int)
    ensures inv == InvCount(data[..])
  {
    var n := data.Length;
    if n <= 1 {
      return 0;
    }
    var a := new Item[n](i requires 0 <= i < n reads data => data[i]);
    var aux := new Item[n];
    assert a[0..n] == data[..];
    inv := CountInversionsRange(a, aux, 0, n - 1);
  }
}
