// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 4 Dafny model for pluto/string_sort (string_sort/string_sort.go,
// lsd.go, msd.go, quick3.go), split into focused modules (StringSortCore,
// LSDSortMod, MSDSortMod, Quick3StringMod) for clean, fast Z3 contexts.
//
// Models byte-wise Go strings (`seq<int>` with bytes in 0..255) and verifies:
//   - LSDSort(a, w): w stable counting passes (least significant byte first)
//   - MSDSort(a): most-significant-byte-first counting with -1 sentinel + cutoff 15
//   - Quick3String(a): 3-way radix quicksort with med3 pivot + cutoff 15

module StringSortCore {

  const R: int := 256
  const InsertCutoff: int := 15

  predicate {:opaque} ValidBStr(s: seq<int>) {
    forall i :: 0 <= i < |s| ==> 0 <= s[i] < R
  }

  lemma ValidBStrByte(s: seq<int>, d: int)
    requires ValidBStr(s) && 0 <= d < |s|
    ensures 0 <= s[d] < R
  {
    reveal ValidBStr();
  }

  function ByteAt(s: seq<int>, d: int): int
    requires d >= 0
  {
    if d < |s| then s[d] else -1
  }

  // Exact byte-wise lexicographic comparison from offset d onward, matching
  // Go's native `v[d:] < w[d:]` (prefix sorts before longer string).
  function BStrCmpFrom(a: seq<int>, b: seq<int>, d: int): int
    requires d >= 0
    decreases (if |a| > |b| then |a| else |b|) - d + 1
  {
    var ca := ByteAt(a, d);
    var cb := ByteAt(b, d);
    if ca < cb then -1
    else if ca > cb then 1
    else if ca == -1 then 0
    else BStrCmpFrom(a, b, d + 1)
  }

  function BStrCmp(a: seq<int>, b: seq<int>): int {
    BStrCmpFrom(a, b, 0)
  }

  lemma BStrCmpFromTotal(a: seq<int>, b: seq<int>, c: seq<int>, d: int)
    requires d >= 0
    ensures BStrCmpFrom(a, a, d) == 0
    ensures BStrCmpFrom(a, b, d) < 0 <==> BStrCmpFrom(b, a, d) > 0
    ensures BStrCmpFrom(a, b, d) == 0 <==> BStrCmpFrom(b, a, d) == 0
    ensures BStrCmpFrom(a, b, d) <= 0 && BStrCmpFrom(b, c, d) <= 0 ==> BStrCmpFrom(a, c, d) <= 0
    ensures BStrCmpFrom(a, b, d) < 0 && BStrCmpFrom(b, c, d) <= 0 ==> BStrCmpFrom(a, c, d) < 0
    ensures BStrCmpFrom(a, b, d) <= 0 && BStrCmpFrom(b, c, d) < 0 ==> BStrCmpFrom(a, c, d) < 0
    decreases (if |a| >= |b| && |a| >= |c| then |a| else if |b| >= |c| then |b| else |c|) - d + 1
  {
    var ca := ByteAt(a, d);
    var cb := ByteAt(b, d);
    var cc := ByteAt(c, d);
    if ca == cb && cb == cc && ca != -1 {
      BStrCmpFromTotal(a, b, c, d + 1);
    }
  }

  lemma BStrCmpPrefixSame(a: seq<int>, b: seq<int>, d: int)
    requires ValidBStr(a) && ValidBStr(b) && d >= 0
    requires forall k :: 0 <= k < d ==> ByteAt(a, k) == ByteAt(b, k)
    ensures BStrCmp(a, b) == BStrCmpFrom(a, b, d)
  {
    BStrCmpPrefixSameFrom(a, b, 0, d);
  }

  lemma BStrCmpPrefixSameFrom(a: seq<int>, b: seq<int>, cur: int, d: int)
    requires ValidBStr(a) && ValidBStr(b) && 0 <= cur <= d
    requires forall k :: cur <= k < d ==> ByteAt(a, k) == ByteAt(b, k)
    ensures BStrCmpFrom(a, b, cur) == BStrCmpFrom(a, b, d)
    decreases d - cur
  {
    if cur < d {
      if ByteAt(a, cur) == -1 {
        if cur < |a| { ValidBStrByte(a, cur); }
        if cur < |b| { ValidBStrByte(b, cur); }
        assert cur >= |a| && cur >= |b|;
        assert ByteAt(a, d) == -1 && ByteAt(b, d) == -1;
      } else {
        BStrCmpPrefixSameFrom(a, b, cur + 1, d);
      }
    }
  }

  ghost predicate {:opaque} HasPrefix(s: seq<int>, ref: seq<int>, d: int)
    requires d >= 0
  {
    forall p :: 0 <= p < d ==> ByteAt(s, p) == ByteAt(ref, p)
  }

  lemma HasPrefixStepViaRef(s: seq<int>, ref: seq<int>, bRef: seq<int>, d: int)
    requires d >= 0 && HasPrefix(s, ref, d) && HasPrefix(bRef, ref, d) && ByteAt(s, d) == ByteAt(bRef, d)
    ensures HasPrefix(s, bRef, d + 1)
  {
    reveal HasPrefix();
  }

  lemma HasPrefixStep(s: seq<int>, ref: seq<int>, d: int)
    requires d >= 0 && HasPrefix(s, ref, d) && ByteAt(s, d) == ByteAt(ref, d)
    ensures HasPrefix(s, ref, d + 1)
  {
    reveal HasPrefix();
  }

  lemma HasPrefixZero(s: seq<int>, ref: seq<int>)
    ensures HasPrefix(s, ref, 0)
  {
    reveal HasPrefix();
  }

  lemma BStrCmpSameHasPrefix(a: seq<int>, b: seq<int>, ref: seq<int>, d: int)
    requires ValidBStr(a) && ValidBStr(b) && d >= 0
    requires HasPrefix(a, ref, d) && HasPrefix(b, ref, d)
    ensures BStrCmp(a, b) == BStrCmpFrom(a, b, d)
  {
    reveal HasPrefix();
    BStrCmpPrefixSame(a, b, d);
  }

  lemma SharePrefixFromHasPrefix(s: seq<seq<int>>, ref: seq<int>, d: int)
    requires d >= 0
    requires forall i :: 0 <= i < |s| ==> HasPrefix(s[i], ref, d)
    ensures SharePrefix(s, d)
  {
    reveal HasPrefix();
    reveal SharePrefix();
  }

  lemma SharePrefixToHasPrefix(s: seq<seq<int>>, d: int)
    requires d >= 0 && |s| > 0 && SharePrefix(s, d)
    ensures forall i :: 0 <= i < |s| ==> HasPrefix(s[i], s[0], d)
  {
    reveal HasPrefix();
    reveal SharePrefix();
  }

  ghost predicate {:opaque} SortedBStr(s: seq<seq<int>>) {
    forall i, j :: 0 <= i < j < |s| ==> BStrCmp(s[i], s[j]) <= 0
  }

  ghost predicate {:opaque} SharePrefix(s: seq<seq<int>>, d: int)
    requires d >= 0
  {
    forall i, j, k :: 0 <= i < |s| && 0 <= j < |s| && 0 <= k < d ==> ByteAt(s[i], k) == ByteAt(s[j], k)
  }

  lemma SortedBStrEmptyOrSingle(s: seq<seq<int>>)
    requires |s| <= 1
    ensures SortedBStr(s)
  {
    reveal SortedBStr();
  }

  lemma SortedBStrFromPairwise(s: seq<seq<int>>)
    requires forall i, j :: 0 <= i < j < |s| ==> BStrCmp(s[i], s[j]) <= 0
    ensures SortedBStr(s)
  {
    reveal SortedBStr();
  }

  lemma SortedBStrConcat(a: seq<seq<int>>, b: seq<seq<int>>)
    requires SortedBStr(a) && SortedBStr(b)
    requires forall i, j :: 0 <= i < |a| && 0 <= j < |b| ==> BStrCmp(a[i], b[j]) <= 0
    ensures SortedBStr(a + b)
  {
    reveal SortedBStr();
  }

  lemma SharePrefixFromCommon(s: seq<seq<int>>, ref: seq<int>, d: int)
    requires d >= 0
    requires forall i, p :: 0 <= i < |s| && 0 <= p < d ==> ByteAt(s[i], p) == ByteAt(ref, p)
    ensures SharePrefix(s, d)
  {
    reveal SharePrefix();
    forall i, j, p | 0 <= i < |s| && 0 <= j < |s| && 0 <= p < d
      ensures ByteAt(s[i], p) == ByteAt(s[j], p)
    {
      assert ByteAt(s[i], p) == ByteAt(ref, p);
      assert ByteAt(s[j], p) == ByteAt(ref, p);
    }
  }

  lemma SharePrefixToRef(s: seq<seq<int>>, d: int)
    requires d >= 0 && |s| > 0 && SharePrefix(s, d)
    ensures forall i, p :: 0 <= i < |s| && 0 <= p < d ==> ByteAt(s[i], p) == ByteAt(s[0], p)
  {
    reveal SharePrefix();
  }

  lemma ElemInPermutedSlice(s1: seq<seq<int>>, s2: seq<seq<int>>, idx: int)
    requires multiset(s1) == multiset(s2) && 0 <= idx < |s1|
    ensures exists j :: 0 <= j < |s2| && s2[j] == s1[idx]
  {
    assert s1[idx] in multiset(s1);
    assert s1[idx] in multiset(s2);
  }

  lemma StartsMonotone(starts: seq<int>, a: int, b: int)
    requires 0 <= a <= b < |starts|
    requires forall k :: 0 <= k < |starts| - 1 ==> starts[k] <= starts[k + 1]
    ensures starts[a] <= starts[b]
    decreases b - a
  {
    if a < b {
      StartsMonotone(starts, a, b - 1);
    }
  }

  ghost function MaxKeyLen(s: seq<seq<int>>): int
    ensures MaxKeyLen(s) >= 0
    ensures forall k :: 0 <= k < |s| ==> |s[k]| <= MaxKeyLen(s)
    decreases |s|
  {
    if |s| == 0 then 0
    else
      var rest := MaxKeyLen(s[1..]);
      if |s[0]| > rest then |s[0]| else rest
  }

  lemma SwapBStrMultiset(s: seq<seq<int>>, i: int, j: int)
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

  method SwapBStr(a: array<seq<int>>, i: int, j: int, lo: int, hi: int)
    requires 0 <= lo <= i <= hi < a.Length
    requires 0 <= lo <= j <= hi < a.Length
    modifies a
    ensures forall m :: 0 <= m < a.Length && m != i && m != j ==> a[m] == old(a[m])
    ensures a[i] == old(a[j]) && a[j] == old(a[i])
    ensures multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
  {
    ghost var s := a[lo..hi + 1];
    SwapBStrMultiset(s, i - lo, j - lo);
    var tmp := a[i];
    a[i] := a[j];
    a[j] := tmp;
  }

  // Shared insertion sort cutoff (string_sort.go:insertion).
  method InsertionFrom(a: array<seq<int>>, lo: int, hi: int, d: int)
    requires 0 <= lo && hi < a.Length && d >= 0
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i])
    requires lo <= hi ==> SharePrefix(a[lo..hi + 1], d)
    modifies a
    ensures forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
    ensures forall i :: 0 <= i < a.Length ==> ValidBStr(a[i])
    ensures lo <= hi ==> SortedBStr(a[lo..hi + 1])
    ensures lo <= hi ==> multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
  {
    if hi <= lo {
      if lo == hi {
        SortedBStrEmptyOrSingle(a[lo..hi + 1]);
      }
      return;
    }
    SharePrefixToRef(a[lo..hi + 1], d);
    ghost var ref := a[lo];
    assert forall k, p :: lo <= k <= hi && 0 <= p < d ==> ByteAt(a[k], p) == ByteAt(ref, p) by {
      forall k, p | lo <= k <= hi && 0 <= p < d
        ensures ByteAt(a[k], p) == ByteAt(ref, p)
      {
        assert a[k] == a[lo..hi + 1][k - lo] && ref == a[lo..hi + 1][0];
      }
    }
    SortedBStrEmptyOrSingle(a[lo..lo + 1]);
    var i := lo + 1;
    while i <= hi
      invariant lo + 1 <= i <= hi + 1
      invariant forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
      invariant forall m :: 0 <= m < a.Length ==> ValidBStr(a[m])
      invariant forall k, p :: lo <= k <= hi && 0 <= p < d ==> ByteAt(a[k], p) == ByteAt(ref, p)
      invariant multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
      invariant SortedBStr(a[lo..i])
      decreases hi + 1 - i
    {
      assert forall p, q :: lo <= p < q < i ==> BStrCmp(a[p], a[q]) <= 0 by {
        reveal SortedBStr();
        forall p, q | lo <= p < q < i
          ensures BStrCmp(a[p], a[q]) <= 0
        {
          assert a[p] == a[lo..i][p - lo] && a[q] == a[lo..i][q - lo];
        }
      }
      var j := i;
      while j > lo && BStrCmpFrom(a[j], a[j - 1], d) < 0
        invariant lo <= j <= i
        invariant forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
        invariant forall m :: 0 <= m < a.Length ==> ValidBStr(a[m])
        invariant forall k, p :: lo <= k <= hi && 0 <= p < d ==> ByteAt(a[k], p) == ByteAt(ref, p)
        invariant multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
        invariant forall p, q :: lo <= p < q <= i && q != j ==> BStrCmp(a[p], a[q]) <= 0
        invariant forall q :: j < q <= i ==> BStrCmp(a[j], a[q]) < 0
        decreases j - lo
      {
        assert forall k :: 0 <= k < d ==> ByteAt(a[j], k) == ByteAt(ref, k) == ByteAt(a[j - 1], k);
        BStrCmpPrefixSame(a[j], a[j - 1], d);
        SwapBStr(a, j - 1, j, lo, hi);
        forall p, q | lo <= p < q <= i && q != j - 1
          ensures BStrCmp(a[p], a[q]) <= 0
        {
          if p == j - 1 || q == j {
            BStrCmpFromTotal(a[p], a[j], a[q], 0);
          }
        }
        forall q | j - 1 < q <= i
          ensures BStrCmp(a[j - 1], a[q]) < 0
        {
          if q > j {
            BStrCmpFromTotal(a[j - 1], a[j], a[q], 0);
          }
        }
        j := j - 1;
      }
      if j > lo {
        assert forall k :: 0 <= k < d ==> ByteAt(a[j], k) == ByteAt(ref, k) == ByteAt(a[j - 1], k);
        BStrCmpPrefixSame(a[j], a[j - 1], d);
        BStrCmpFromTotal(a[j - 1], a[j], a[j], 0);
      }
      forall p, q | lo <= p < q <= i
        ensures BStrCmp(a[p], a[q]) <= 0
      {
        if q == j && p < j - 1 {
          BStrCmpFromTotal(a[p], a[j - 1], a[j], 0);
        }
      }
      SortedBStrFromPairwise(a[lo..i + 1]);
      i := i + 1;
    }
  }

  // Stable key-indexed counting pass primitives.
  ghost function FilterBucket(s: seq<seq<int>>, d: int, target: int, shift: int): seq<seq<int>>
    requires d >= 0
    decreases |s|
  {
    if |s| == 0 then []
    else
      var rest := FilterBucket(s[..|s| - 1], d, target, shift);
      if ByteAt(s[|s| - 1], d) + shift == target then rest + [s[|s| - 1]] else rest
  }

  lemma FilterBucketConcat(a: seq<seq<int>>, b: seq<seq<int>>, d: int, target: int, shift: int)
    requires d >= 0
    ensures FilterBucket(a + b, d, target, shift) == FilterBucket(a, d, target, shift) + FilterBucket(b, d, target, shift)
    decreases |b|
  {
    if |b| == 0 {
      assert a + b == a;
    } else {
      assert (a + b)[..|a + b| - 1] == a + b[..|b| - 1];
      FilterBucketConcat(a, b[..|b| - 1], d, target, shift);
    }
  }

  lemma FilterBucketMember(s: seq<seq<int>>, d: int, r: int, shift: int, idx: int)
    requires d >= 0 && 0 <= idx < |FilterBucket(s, d, r, shift)|
    ensures exists origIdx :: (0 <= origIdx < |s| && s[origIdx] == FilterBucket(s, d, r, shift)[idx] &&
            ByteAt(s[origIdx], d) + shift == r)
    decreases |s|
  {
    var s' := s[..|s| - 1];
    var fb' := FilterBucket(s', d, r, shift);
    if idx < |fb'| {
      FilterBucketMember(s', d, r, shift, idx);
    } else {
      assert s[|s| - 1] == FilterBucket(s, d, r, shift)[idx];
    }
  }

  ghost function ConcatBuckets(s: seq<seq<int>>, d: int, numKeys: int, shift: int): seq<seq<int>>
    requires d >= 0 && numKeys >= 0
    decreases numKeys
  {
    if numKeys == 0 then []
    else ConcatBuckets(s, d, numKeys - 1, shift) + FilterBucket(s, d, numKeys - 1, shift)
  }

  lemma ConcatBucketsEmpty(d: int, numKeys: int, shift: int)
    requires d >= 0 && numKeys >= 0
    ensures ConcatBuckets([], d, numKeys, shift) == []
    decreases numKeys
  {
    if numKeys > 0 {
      ConcatBucketsEmpty(d, numKeys - 1, shift);
    }
  }

  lemma ConcatBucketsUnchanged(s': seq<seq<int>>, x: seq<int>, d: int, limit: int, shift: int)
    requires d >= 0 && limit >= 0
    requires ByteAt(x, d) + shift >= limit
    ensures ConcatBuckets(s' + [x], d, limit, shift) == ConcatBuckets(s', d, limit, shift)
    decreases limit
  {
    if limit > 0 {
      FilterBucketConcat(s', [x], d, limit - 1, shift);
      ConcatBucketsUnchanged(s', x, d, limit - 1, shift);
    }
  }

  lemma ConcatBucketsAppendOne(s': seq<seq<int>>, x: seq<int>, d: int, numKeys: int, shift: int)
    requires d >= 0 && numKeys >= 0
    requires 0 <= ByteAt(x, d) + shift < numKeys
    ensures multiset(ConcatBuckets(s' + [x], d, numKeys, shift)) ==
            multiset(ConcatBuckets(s', d, numKeys, shift)) + multiset{x}
    decreases numKeys
  {
    var r := numKeys - 1;
    FilterBucketConcat(s', [x], d, r, shift);
    if ByteAt(x, d) + shift == r {
      ConcatBucketsUnchanged(s', x, d, r, shift);
      assert FilterBucket([x], d, r, shift) == [x];
    } else {
      assert FilterBucket([x], d, r, shift) == [];
      ConcatBucketsAppendOne(s', x, d, r, shift);
    }
  }

  lemma ConcatBucketsMultiset(s: seq<seq<int>>, d: int, numKeys: int, shift: int)
    requires d >= 0 && numKeys >= 0
    requires forall i :: 0 <= i < |s| ==> 0 <= ByteAt(s[i], d) + shift < numKeys
    ensures multiset(ConcatBuckets(s, d, numKeys, shift)) == multiset(s)
    decreases |s|
  {
    if |s| == 0 {
      ConcatBucketsEmpty(d, numKeys, shift);
    } else {
      var s' := s[..|s| - 1];
      var x := s[|s| - 1];
      assert s == s' + [x];
      ConcatBucketsMultiset(s', d, numKeys, shift);
      ConcatBucketsAppendOne(s', x, d, numKeys, shift);
    }
  }

  lemma ReconstructConcat(
    res: seq<seq<int>>, orig: seq<seq<int>>, starts: seq<int>, d: int, limit: int, shift: int
  )
    requires d >= 0 && 0 <= limit < |starts|
    requires starts[0] == 0 && 0 <= starts[limit] <= |res|
    requires forall r {:trigger starts[r]} :: 0 <= r < limit ==>
      0 <= starts[r] <= starts[r + 1] <= |res| &&
      res[starts[r]..starts[r + 1]] == FilterBucket(orig, d, r, shift)
    ensures res[..starts[limit]] == ConcatBuckets(orig, d, limit, shift)
    decreases limit
  {
    if limit > 0 {
      ReconstructConcat(res, orig, starts, d, limit - 1, shift);
      assert res[..starts[limit]] == res[..starts[limit - 1]] + res[starts[limit - 1]..starts[limit]];
    }
  }

  lemma FindBucketForIdx(starts: seq<int>, idx: int, numKeys: int) returns (r: int)
    requires numKeys >= 1 && |starts| == numKeys + 1
    requires starts[0] == 0 && 0 <= idx < starts[numKeys]
    requires forall k :: 0 <= k < numKeys ==> starts[k] <= starts[k + 1]
    ensures 0 <= r < numKeys && starts[r] <= idx < starts[r + 1]
    decreases numKeys
  {
    if idx >= starts[numKeys - 1] {
      return numKeys - 1;
    }
    r := FindBucketForIdx(starts[..numKeys], idx, numKeys - 1);
  }

  // Frequency histogram count[r+1] = |FilterBucket(orig, d, r, shift)|.
  method CountFreqs(orig: seq<seq<int>>, d: int, numKeys: int, shift: int)
    returns (count: array<int>)
    requires d >= 0 && numKeys >= 1
    requires forall i :: 0 <= i < |orig| ==> 0 <= ByteAt(orig[i], d) + shift < numKeys
    ensures fresh(count) && count.Length == numKeys + 1 && count[0] == 0
    ensures forall r :: 0 <= r < numKeys ==> count[r + 1] == |FilterBucket(orig, d, r, shift)|
  {
    var n := |orig|;
    count := new int[numKeys + 1](_ => 0);
    var i := 0;
    while i < n
      invariant 0 <= i <= n
      invariant count[0] == 0
      invariant forall r :: 0 <= r < numKeys ==> count[r + 1] == |FilterBucket(orig[..i], d, r, shift)|
      decreases n - i
    {
      var key := ByteAt(orig[i], d) + shift;
      assert orig[..i + 1] == orig[..i] + [orig[i]];
      forall r | 0 <= r < numKeys
        ensures FilterBucket(orig[..i + 1], d, r, shift) ==
          FilterBucket(orig[..i], d, r, shift) + (if r == key then [orig[i]] else [])
      {
        FilterBucketConcat(orig[..i], [orig[i]], d, r, shift);
      }
      count[key + 1] := count[key + 1] + 1;
      i := i + 1;
    }
    assert orig[..n] == orig;
  }

  // Computes bucket start offsets starts[0..numKeys+1] via frequency count + prefix sum.
  method ComputeBucketStarts(orig: seq<seq<int>>, d: int, numKeys: int, shift: int)
    returns (starts: seq<int>)
    requires d >= 0 && numKeys >= 1
    requires forall i :: 0 <= i < |orig| ==> 0 <= ByteAt(orig[i], d) + shift < numKeys
    ensures |starts| == numKeys + 1 && starts[0] == 0 && starts[numKeys] == |orig|
    ensures forall r :: 0 <= r <= numKeys ==> 0 <= starts[r] <= |orig|
    ensures forall r :: 0 <= r < numKeys ==>
      starts[r] <= starts[r + 1] && starts[r + 1] - starts[r] == |FilterBucket(orig, d, r, shift)|
  {
    var n := |orig|;
    var count := CountFreqs(orig, d, numKeys, shift);
    var r := 0;
    while r < numKeys
      invariant 0 <= r <= numKeys
      invariant count[0] == 0
      invariant count[r] == |ConcatBuckets(orig, d, r, shift)|
      invariant forall q :: 0 <= q <= r ==> 0 <= count[q] <= count[r]
      invariant forall q :: 0 <= q < r ==> count[q] <= count[q + 1] && count[q + 1] - count[q] == |FilterBucket(orig, d, q, shift)|
      invariant forall q :: r < q <= numKeys ==> count[q] == |FilterBucket(orig, d, q - 1, shift)|
      decreases numKeys - r
    {
      count[r + 1] := count[r + 1] + count[r];
      r := r + 1;
    }
    starts := count[..];
    ConcatBucketsMultiset(orig, d, numKeys, shift);
    assert |ConcatBuckets(orig, d, numKeys, shift)| == |multiset(ConcatBuckets(orig, d, numKeys, shift))|;
    assert |orig| == |multiset(orig)|;
    assert starts[numKeys] == |ConcatBuckets(orig, d, numKeys, shift)| == n;
  }

  // Distributes `orig` stably into a fresh array according to `starts`.
  method {:isolate_assertions} DistributeStable(orig: seq<seq<int>>, starts: seq<int>, d: int, numKeys: int, shift: int)
    returns (aux: array<seq<int>>)
    requires d >= 0 && numKeys >= 1 && |starts| == numKeys + 1
    requires starts[0] == 0 && starts[numKeys] == |orig|
    requires forall i :: 0 <= i < |orig| ==> 0 <= ByteAt(orig[i], d) + shift < numKeys
    requires forall r :: 0 <= r <= numKeys ==> 0 <= starts[r] <= |orig|
    requires forall r :: 0 <= r < numKeys ==>
      starts[r] <= starts[r + 1] && starts[r + 1] - starts[r] == |FilterBucket(orig, d, r, shift)|
    ensures fresh(aux) && aux.Length == |orig|
    ensures forall r :: 0 <= r < numKeys ==>
      aux[starts[r]..starts[r + 1]] == FilterBucket(orig, d, r, shift)
    ensures aux[..] == ConcatBuckets(orig, d, numKeys, shift)
    ensures multiset(aux[..]) == multiset(orig)
  {
    var n := |orig|;
    aux := new seq<int>[n](_ => []);
    var pos := new int[numKeys](k requires 0 <= k < numKeys => starts[k]);
    var i := 0;
    while i < n
      invariant 0 <= i <= n
      invariant forall q {:trigger pos[q]} :: 0 <= q < numKeys ==>
        0 <= starts[q] <= pos[q] <= starts[q + 1] <= n &&
        pos[q] == starts[q] + |FilterBucket(orig[..i], d, q, shift)| &&
        aux[starts[q]..pos[q]] == FilterBucket(orig[..i], d, q, shift)
      decreases n - i
    {
      var elem := orig[i];
      var key := ByteAt(elem, d) + shift;
      assert orig[..i + 1] == orig[..i] + [elem];
      forall q | 0 <= q < numKeys
        ensures FilterBucket(orig[..i + 1], d, q, shift) ==
          FilterBucket(orig[..i], d, q, shift) + (if q == key then [elem] else [])
      {
        FilterBucketConcat(orig[..i], [elem], d, q, shift);
      }
      assert |FilterBucket(orig[..i + 1], d, key, shift)| <= |FilterBucket(orig, d, key, shift)| by {
        assert orig == orig[..i + 1] + orig[i + 1..];
        FilterBucketConcat(orig[..i + 1], orig[i + 1..], d, key, shift);
      }
      assert pos[key] < starts[key + 1] <= n;
      ghost var oldKeySlice := aux[starts[key]..pos[key]];
      ghost var oldAux := aux[..];
      aux[pos[key]] := elem;
      assert aux[starts[key]..pos[key] + 1] == oldKeySlice + [elem];
      forall q | 0 <= q < numKeys && q != key
        ensures aux[starts[q]..pos[q]] == oldAux[starts[q]..pos[q]]
      {
        if q < key {
          StartsMonotone(starts, q + 1, key);
          assert pos[q] <= starts[q + 1] <= starts[key] <= pos[key];
        } else {
          StartsMonotone(starts, key + 1, q);
          assert pos[key] < starts[key + 1] <= starts[q];
        }
      }
      pos[key] := pos[key] + 1;
      i := i + 1;
    }
    assert orig[..n] == orig;
    forall r | 0 <= r < numKeys
      ensures aux[..][starts[r]..starts[r + 1]] == FilterBucket(orig, d, r, shift)
    {
      assert pos[r] == starts[r + 1];
      assert aux[..][starts[r]..starts[r + 1]] == aux[starts[r]..starts[r + 1]];
    }
    ReconstructConcat(aux[..], orig, starts, d, numKeys, shift);
    assert aux[..n] == aux[..];
    ConcatBucketsMultiset(orig, d, numKeys, shift);
  }

  // Exact stable key-indexed counting pass on a[lo..hi+1].
  method CountingPass(a: array<seq<int>>, lo: int, hi: int, d: int, numKeys: int, shift: int)
    returns (starts: seq<int>)
    requires 0 <= lo <= hi < a.Length && d >= 0 && numKeys >= 1
    requires forall i :: lo <= i <= hi ==> 0 <= ByteAt(a[i], d) + shift < numKeys
    modifies a
    ensures forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
    ensures |starts| == numKeys + 1 && starts[0] == 0 && starts[numKeys] == hi - lo + 1
    ensures forall r :: 0 <= r <= numKeys ==> 0 <= starts[r] <= hi - lo + 1
    ensures forall r :: 0 <= r < numKeys ==> starts[r] <= starts[r + 1]
    ensures forall r :: 0 <= r < numKeys ==>
      a[lo + starts[r]..lo + starts[r + 1]] == FilterBucket(old(a[lo..hi + 1]), d, r, shift)
    ensures a[lo..hi + 1] == ConcatBuckets(old(a[lo..hi + 1]), d, numKeys, shift)
    ensures multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
  {
    var n := hi - lo + 1;
    var orig := a[lo..hi + 1];
    assert orig == old(a[lo..hi + 1]);
    starts := ComputeBucketStarts(orig, d, numKeys, shift);
    var aux := DistributeStable(orig, starts, d, numKeys, shift);
    var i := 0;
    while i < n
      modifies a
      invariant 0 <= i <= n
      invariant forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
      invariant forall m :: 0 <= m < i ==> a[lo + m] == aux[m]
      decreases n - i
    {
      a[lo + i] := aux[i];
      i := i + 1;
    }
    assert a[lo..hi + 1] == aux[..] by {
      assert |a[lo..hi + 1]| == |aux[..]| == n;
      forall m | 0 <= m < n
        ensures a[lo..hi + 1][m] == aux[..][m]
      {
        assert a[lo..hi + 1][m] == a[lo + m] == aux[m];
      }
    }
    forall r | 0 <= r < numKeys
      ensures a[lo + starts[r]..lo + starts[r + 1]] == FilterBucket(orig, d, r, shift)
    {
      assert a[lo + starts[r]..lo + starts[r + 1]] == a[lo..hi + 1][starts[r]..starts[r + 1]];
      assert aux[..][starts[r]..starts[r + 1]] == aux[starts[r]..starts[r + 1]];
    }
  }
}

module LSDSortMod {
  import opened StringSortCore

  function BStrCmpRange(a: seq<int>, b: seq<int>, d: int, w: int): int
    requires 0 <= d <= w <= |a| && w <= |b|
    decreases w - d
  {
    if d == w then 0
    else if a[d] < b[d] then -1
    else if a[d] > b[d] then 1
    else BStrCmpRange(a, b, d + 1, w)
  }

  ghost predicate SortedRange(s: seq<seq<int>>, d: int, w: int)
    requires 0 <= d <= w
    requires forall k :: 0 <= k < |s| ==> |s[k]| >= w
  {
    forall i, j :: 0 <= i < j < |s| ==> BStrCmpRange(s[i], s[j], d, w) <= 0
  }

  lemma FilterBucketPreservesSortedRange(s: seq<seq<int>>, d: int, w: int, r: int)
    requires 0 <= d < w
    requires forall k :: 0 <= k < |s| ==> |s[k]| >= w
    requires SortedRange(s, d + 1, w)
    ensures var fb := FilterBucket(s, d, r, 0);
            (forall k :: 0 <= k < |fb| ==> |fb[k]| >= w && fb[k][d] == r) &&
            SortedRange(fb, d + 1, w)
    decreases |s|
  {
    if |s| > 0 {
      var s' := s[..|s| - 1];
      FilterBucketPreservesSortedRange(s', d, w, r);
      var fb' := FilterBucket(s', d, r, 0);
      if s[|s| - 1][d] == r {
        forall k | 0 <= k < |fb'|
          ensures BStrCmpRange(fb'[k], s[|s| - 1], d + 1, w) <= 0
        {
          FilterBucketMember(s', d, r, 0, k);
        }
      }
    }
  }

  method LSDPass(a: array<seq<int>>, d: int, w: int)
    requires 0 <= d < w && a.Length >= 2
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| >= w
    requires SortedRange(a[..], d + 1, w)
    modifies a
    ensures forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| >= w
    ensures multiset(a[..]) == old(multiset(a[..]))
    ensures SortedRange(a[..], d, w)
  {
    ghost var before := a[..];
    assert a[0..a.Length] == before;
    forall i | 0 <= i < a.Length
      ensures 0 <= ByteAt(a[i], d) < R
    {
      ValidBStrByte(a[i], d);
    }
    var starts := CountingPass(a, 0, a.Length - 1, d, R, 0);
    assert a[0..a.Length] == a[..];
    assert multiset(a[..]) == multiset(before);
    forall i | 0 <= i < a.Length
      ensures ValidBStr(a[i]) && |a[i]| >= w
    {
      assert a[i] in multiset(a[..]);
      assert a[i] in multiset(before);
    }
    forall i, j | 0 <= i < j < a.Length
      ensures BStrCmpRange(a[i], a[j], d, w) <= 0
    {
      var ri := FindBucketForIdx(starts, i, R);
      var rj := FindBucketForIdx(starts, j, R);
      if ri > rj {
        StartsMonotone(starts, rj + 1, ri);
        assert false;
      }
      FilterBucketPreservesSortedRange(before, d, w, ri);
      FilterBucketPreservesSortedRange(before, d, w, rj);
      assert a[i] == FilterBucket(before, d, ri, 0)[i - starts[ri]];
      assert a[j] == FilterBucket(before, d, rj, 0)[j - starts[rj]];
      assert a[i][d] == ri && a[j][d] == rj;
      if ri == rj {
        assert BStrCmpRange(a[i], a[j], d + 1, w) <= 0;
      }
    }
  }

  // Mirrors string_sort/lsd.go:LSDSort.
  method LSDSort(a: array<seq<int>>, w: int)
    requires w >= 0
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| >= w
    modifies a
    ensures forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| >= w
    ensures multiset(a[..]) == old(multiset(a[..]))
    ensures SortedRange(a[..], 0, w)
  {
    if a.Length <= 1 || w == 0 {
      return;
    }
    var d := w - 1;
    while d >= 0
      invariant -1 <= d < w
      invariant forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| >= w
      invariant multiset(a[..]) == old(multiset(a[..]))
      invariant SortedRange(a[..], d + 1, w)
      decreases d + 1
    {
      LSDPass(a, d, w);
      d := d - 1;
    }
  }
}

module MSDSortMod {
  import opened StringSortCore

  // Sorts each non-empty byte bucket b = 1..R after CountingPass.
  method MSDBucketsLoop(
    a: array<seq<int>>,
    lo: int,
    hi: int,
    d: int,
    starts: seq<int>,
    ghost ref: seq<int>,
    ghost maxLen: int
  )
    requires 0 <= lo <= hi < a.Length && d >= 0
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
    requires |starts| == R + 2 && starts[0] == 0 && starts[R + 1] == hi - lo + 1
    requires forall r :: 0 <= r <= R + 1 ==> 0 <= starts[r] <= hi - lo + 1
    requires forall r :: 0 <= r <= R ==> starts[r] <= starts[r + 1]
    requires forall k :: lo <= k <= hi ==> HasPrefix(a[k], ref, d)
    requires forall b, idx :: 0 <= b <= R && lo + starts[b] <= idx < lo + starts[b + 1] ==>
      ByteAt(a[idx], d) == b - 1
    requires SortedBStr(a[lo..lo + starts[1]])
    modifies a
    ensures forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
    ensures forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
    ensures SortedBStr(a[lo..hi + 1])
    ensures multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
    decreases maxLen + 1 - d, hi - lo, 0
  {
    ghost var afterCount := a[lo..hi + 1];
    var b := 1;
    while b <= R
      invariant 1 <= b <= R + 1
      invariant forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
      invariant forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
      invariant multiset(a[lo..hi + 1]) == multiset(afterCount)
      invariant forall k :: lo <= k <= hi ==> HasPrefix(a[k], ref, d)
      invariant SortedBStr(a[lo..lo + starts[b]])
      invariant forall k :: lo <= k < lo + starts[b] ==> ByteAt(a[k], d) < b - 1
      invariant forall k :: lo + starts[b] <= k <= hi ==> a[k] == afterCount[k - lo]
      decreases R + 1 - b
    {
      if starts[b] < starts[b + 1] {
        var bLo := lo + starts[b];
        var bHi := lo + starts[b + 1] - 1;
        ghost var prePrefix := a[lo..bLo];
        ghost var preBucket := a[bLo..bHi + 1];
        ghost var preSuffix := a[bHi + 1..hi + 1];
        ghost var preAll := a[lo..hi + 1];
        assert preAll == prePrefix + preBucket + preSuffix;
        assert forall k :: bLo <= k <= bHi ==> ByteAt(a[k], d) == b - 1;
        assert d < maxLen by {
          assert ByteAt(a[bLo], d) == b - 1 >= 0;
        }
        ghost var bRef := a[bLo];
        forall k | 0 <= k < bHi - bLo + 1
          ensures HasPrefix(preBucket[k], bRef, d + 1)
        {
          assert preBucket[k] == a[bLo + k];
          HasPrefixStepViaRef(a[bLo + k], ref, bRef, d);
        }
        SharePrefixFromHasPrefix(preBucket, bRef, d + 1);
        MSDSortRange(a, bLo, bHi, d + 1, maxLen);
        ghost var curBucket := a[bLo..bHi + 1];
        assert a[lo..bLo] == prePrefix;
        assert a[bHi + 1..hi + 1] == preSuffix;
        assert a[lo..hi + 1] == prePrefix + curBucket + preSuffix;
        assert multiset(a[lo..hi + 1]) == multiset(preAll);
        forall k | bLo <= k <= bHi
          ensures ByteAt(a[k], d) == b - 1 && HasPrefix(a[k], ref, d)
        {
          assert a[k] == curBucket[k - bLo];
          ElemInPermutedSlice(curBucket, preBucket, k - bLo);
        }
        forall i, j | 0 <= i < |prePrefix| && 0 <= j < |curBucket|
          ensures BStrCmp(prePrefix[i], curBucket[j]) <= 0
        {
          assert prePrefix[i] == a[lo + i] && curBucket[j] == a[bLo + j];
          assert ByteAt(a[lo + i], d) < b - 1 == ByteAt(a[bLo + j], d);
          BStrCmpSameHasPrefix(a[lo + i], a[bLo + j], ref, d);
        }
        SortedBStrConcat(prePrefix, curBucket);
        assert a[lo..lo + starts[b + 1]] == prePrefix + curBucket;
      }
      b := b + 1;
    }
    assert lo + starts[R + 1] == hi + 1;
  }

  // Mirrors string_sort/msd.go:msdSort.
  method {:isolate_assertions} MSDSortRange(a: array<seq<int>>, lo: int, hi: int, d: int, ghost maxLen: int)
    requires 0 <= lo && hi < a.Length && d >= 0
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
    requires lo <= hi ==> SharePrefix(a[lo..hi + 1], d)
    modifies a
    ensures forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
    ensures forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
    ensures lo <= hi ==> SortedBStr(a[lo..hi + 1])
    ensures lo <= hi ==> multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
    decreases maxLen + 1 - d, hi - lo, 1
  {
    if hi <= lo + InsertCutoff {
      InsertionFrom(a, lo, hi, d);
      if lo <= hi {
        forall i | lo <= i <= hi
          ensures ValidBStr(a[i]) && |a[i]| <= maxLen
        {
          ElemInPermutedSlice(a[lo..hi + 1], old(a[lo..hi + 1]), i - lo);
        }
      }
      return;
    }

    SharePrefixToHasPrefix(a[lo..hi + 1], d);
    ghost var orig := a[lo..hi + 1];
    ghost var ref := orig[0];
    forall i | lo <= i <= hi
      ensures 0 <= ByteAt(a[i], d) + 1 < R + 1
    {
      if d < |a[i]| {
        ValidBStrByte(a[i], d);
      }
    }
    var starts := CountingPass(a, lo, hi, d, R + 1, 1);
    forall i | lo <= i <= hi
      ensures ValidBStr(a[i]) && |a[i]| <= maxLen && HasPrefix(a[i], ref, d)
    {
      ElemInPermutedSlice(a[lo..hi + 1], orig, i - lo);
    }
    forall b, idx | 0 <= b <= R && lo + starts[b] <= idx < lo + starts[b + 1]
      ensures ByteAt(a[idx], d) == b - 1
    {
      FilterBucketMember(orig, d, b, 1, idx - (lo + starts[b]));
    }
    forall i, j | lo <= i < j < lo + starts[1]
      ensures BStrCmp(a[i], a[j]) <= 0
    {
      assert ByteAt(a[i], d) == -1 && ByteAt(a[j], d) == -1;
      BStrCmpSameHasPrefix(a[i], a[j], ref, d);
    }
    SortedBStrFromPairwise(a[lo..lo + starts[1]]);
    MSDBucketsLoop(a, lo, hi, d, starts, ref, maxLen);
  }

  method MSDSort(a: array<seq<int>>)
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i])
    modifies a
    ensures multiset(a[..]) == old(multiset(a[..]))
    ensures SortedBStr(a[..])
  {
    if a.Length <= 1 {
      SortedBStrEmptyOrSingle(a[..]);
      return;
    }
    ghost var maxLen := MaxKeyLen(a[..]);
    SharePrefixFromCommon(a[..], a[0], 0);
    assert a[0..a.Length] == a[..];
    MSDSortRange(a, 0, a.Length - 1, 0, maxLen);
    assert a[0..a.Length] == a[..];
  }
}

module Quick3StringMod {
  import opened StringSortCore

  function Med3(a: int, b: int, c: int): int {
    if a < b then
      if b < c then b else if a < c then c else a
    else
      if a < c then a else if b < c then c else b
  }

  method Partition3Byte(a: array<seq<int>>, lo: int, hi: int, d: int) returns (lt: int, gt: int, v: int)
    requires 0 <= lo < hi < a.Length && d >= 0
    modifies a
    ensures forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
    ensures multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
    ensures lo <= lt <= gt <= hi
    ensures forall k :: lo <= k < lt ==> ByteAt(a[k], d) < v
    ensures forall k :: lt <= k <= gt ==> ByteAt(a[k], d) == v
    ensures forall k :: gt < k <= hi ==> ByteAt(a[k], d) > v
  {
    var mid := lo + (hi - lo) / 2;
    v := Med3(ByteAt(a[lo], d), ByteAt(a[mid], d), ByteAt(a[hi], d));
    ghost var pivElem := if ByteAt(a[lo], d) == v then a[lo] else if ByteAt(a[mid], d) == v then a[mid] else a[hi];
    assert a[lo] == a[lo..hi + 1][0] && a[mid] == a[lo..hi + 1][mid - lo] && a[hi] == a[lo..hi + 1][hi - lo];
    assert pivElem in multiset(a[lo..hi + 1]) && ByteAt(pivElem, d) == v;

    lt := lo;
    var i := lo;
    gt := hi;
    while i <= gt
      invariant lo <= lt <= i <= gt + 1 <= hi + 1
      invariant forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
      invariant multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
      invariant forall k :: lo <= k < lt ==> ByteAt(a[k], d) < v
      invariant forall k :: lt <= k < i ==> ByteAt(a[k], d) == v
      invariant forall k :: gt < k <= hi ==> ByteAt(a[k], d) > v
      decreases gt + 1 - i
    {
      var t := ByteAt(a[i], d);
      if t < v {
        SwapBStr(a, lt, i, lo, hi);
        lt := lt + 1;
        i := i + 1;
      } else if t > v {
        SwapBStr(a, i, gt, lo, hi);
        gt := gt - 1;
      } else {
        i := i + 1;
      }
    }
    assert pivElem in multiset(a[lo..hi + 1]);
    ghost var w :| 0 <= w < hi - lo + 1 && a[lo..hi + 1][w] == pivElem;
    assert lt <= lo + w <= gt;
  }

  // Mirrors string_sort/quick3.go:q3sort.
  method {:isolate_assertions} Q3Sort(a: array<seq<int>>, lo: int, hi: int, d: int, ghost maxLen: int)
    requires 0 <= lo && hi < a.Length && d >= 0
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
    requires lo <= hi ==> SharePrefix(a[lo..hi + 1], d)
    modifies a
    ensures forall m :: 0 <= m < a.Length && (m < lo || m > hi) ==> a[m] == old(a[m])
    ensures forall i :: 0 <= i < a.Length ==> ValidBStr(a[i]) && |a[i]| <= maxLen
    ensures lo <= hi ==> SortedBStr(a[lo..hi + 1])
    ensures lo <= hi ==> multiset(a[lo..hi + 1]) == old(multiset(a[lo..hi + 1]))
    decreases maxLen + 1 - d, hi - lo
  {
    if hi <= lo + InsertCutoff {
      InsertionFrom(a, lo, hi, d);
      if lo <= hi {
        forall i | lo <= i <= hi
          ensures ValidBStr(a[i]) && |a[i]| <= maxLen
        {
          ElemInPermutedSlice(a[lo..hi + 1], old(a[lo..hi + 1]), i - lo);
        }
      }
      return;
    }

    SharePrefixToHasPrefix(a[lo..hi + 1], d);
    ghost var orig := a[lo..hi + 1];
    ghost var ref := orig[0];
    var lt, gt, v := Partition3Byte(a, lo, hi, d);
    ghost var leftOrig := a[lo..lt];
    ghost var midOrig := a[lt..gt + 1];
    ghost var rightOrig := a[gt + 1..hi + 1];
    assert a[lo..hi + 1] == leftOrig + midOrig + rightOrig;
    forall i | lo <= i <= hi
      ensures ValidBStr(a[i]) && |a[i]| <= maxLen && HasPrefix(a[i], ref, d)
    {
      ElemInPermutedSlice(a[lo..hi + 1], orig, i - lo);
    }

    if v >= 0 {
      assert d < maxLen by {
        assert ByteAt(a[lt], d) == v >= 0;
      }
      ghost var midSlice := a[lt..gt + 1];
      ghost var midRef := a[lt];
      forall idx | 0 <= idx < |midSlice|
        ensures HasPrefix(midSlice[idx], midRef, d + 1)
      {
        assert midSlice[idx] == a[lt + idx];
        HasPrefixStepViaRef(a[lt + idx], ref, midRef, d);
      }
      SharePrefixFromHasPrefix(midSlice, midRef, d + 1);
      Q3Sort(a, lt, gt, d + 1, maxLen);
      assert a[lo..lt] == leftOrig && a[gt + 1..hi + 1] == rightOrig;
    } else {
      forall i, j | lt <= i < j <= gt
        ensures BStrCmp(a[i], a[j]) <= 0
      {
        assert ByteAt(a[i], d) == v && ByteAt(a[j], d) == v;
        if d < |a[i]| { ValidBStrByte(a[i], d); }
        if d < |a[j]| { ValidBStrByte(a[j], d); }
        assert v == -1;
        BStrCmpSameHasPrefix(a[i], a[j], ref, d);
      }
      SortedBStrFromPairwise(a[lt..gt + 1]);
    }
    ghost var sortedMid := a[lt..gt + 1];
    assert a[lo..lt] == leftOrig && a[gt + 1..hi + 1] == rightOrig;

    if lt - lo < hi - gt {
      if lo < lt {
        SharePrefixFromHasPrefix(a[lo..lt], ref, d);
        Q3Sort(a, lo, lt - 1, d, maxLen);
      } else {
        SortedBStrEmptyOrSingle(a[lo..lt]);
      }
      ghost var sortedLeft := a[lo..lt];
      assert a[lt..gt + 1] == sortedMid && a[gt + 1..hi + 1] == rightOrig;
      if gt < hi {
        SharePrefixFromHasPrefix(a[gt + 1..hi + 1], ref, d);
        Q3Sort(a, gt + 1, hi, d, maxLen);
      } else {
        SortedBStrEmptyOrSingle(a[gt + 1..hi + 1]);
      }
      assert a[lo..lt] == sortedLeft && a[lt..gt + 1] == sortedMid;
    } else {
      if gt < hi {
        SharePrefixFromHasPrefix(a[gt + 1..hi + 1], ref, d);
        Q3Sort(a, gt + 1, hi, d, maxLen);
      } else {
        SortedBStrEmptyOrSingle(a[gt + 1..hi + 1]);
      }
      ghost var sortedRight := a[gt + 1..hi + 1];
      assert a[lo..lt] == leftOrig && a[lt..gt + 1] == sortedMid;
      if lo < lt {
        SharePrefixFromHasPrefix(a[lo..lt], ref, d);
        Q3Sort(a, lo, lt - 1, d, maxLen);
      } else {
        SortedBStrEmptyOrSingle(a[lo..lt]);
      }
      assert a[lt..gt + 1] == sortedMid && a[gt + 1..hi + 1] == sortedRight;
    }

    ghost var sL := a[lo..lt];
    ghost var sM := a[lt..gt + 1];
    ghost var sR := a[gt + 1..hi + 1];
    assert a[lo..hi + 1] == sL + sM + sR by {
      assert a[lo..lt] == sL && a[lt..gt + 1] == sM && a[gt + 1..hi + 1] == sR;
    }
    assert multiset(sL) == multiset(leftOrig);
    assert multiset(sM) == multiset(midOrig);
    assert multiset(sR) == multiset(rightOrig);
    assert multiset(a[lo..hi + 1]) == multiset(leftOrig) + multiset(midOrig) + multiset(rightOrig);
    forall i | 0 <= i < |sL|
      ensures ByteAt(sL[i], d) < v && HasPrefix(sL[i], ref, d)
    {
      ElemInPermutedSlice(sL, leftOrig, i);
    }
    forall i | 0 <= i < |sM|
      ensures ByteAt(sM[i], d) == v && HasPrefix(sM[i], ref, d)
    {
      ElemInPermutedSlice(sM, midOrig, i);
    }
    forall j | 0 <= j < |sR|
      ensures ByteAt(sR[j], d) > v && HasPrefix(sR[j], ref, d)
    {
      ElemInPermutedSlice(sR, rightOrig, j);
    }
    forall i, j | 0 <= i < |sM| && 0 <= j < |sR|
      ensures BStrCmp(sM[i], sR[j]) <= 0
    {
      assert ByteAt(sM[i], d) == v && ByteAt(sR[j], d) > v;
      BStrCmpSameHasPrefix(sM[i], sR[j], ref, d);
    }
    SortedBStrConcat(sM, sR);
    ghost var sMR := sM + sR;
    forall i, j | 0 <= i < |sL| && 0 <= j < |sMR|
      ensures BStrCmp(sL[i], sMR[j]) <= 0
    {
      assert ByteAt(sL[i], d) < v;
      if j < |sM| {
        assert sMR[j] == sM[j] && ByteAt(sMR[j], d) == v;
      } else {
        assert sMR[j] == sR[j - |sM|] && ByteAt(sMR[j], d) > v;
      }
      BStrCmpSameHasPrefix(sL[i], sMR[j], ref, d);
    }
    SortedBStrConcat(sL, sMR);
    assert a[lo..hi + 1] == sL + sMR;
  }

  method Quick3String(a: array<seq<int>>)
    requires forall i :: 0 <= i < a.Length ==> ValidBStr(a[i])
    modifies a
    ensures multiset(a[..]) == old(multiset(a[..]))
    ensures SortedBStr(a[..])
  {
    if a.Length <= 1 {
      SortedBStrEmptyOrSingle(a[..]);
      return;
    }
    ghost var maxLen := MaxKeyLen(a[..]);
    SharePrefixFromCommon(a[..], a[0], 0);
    assert a[0..a.Length] == a[..];
    Q3Sort(a, 0, a.Length - 1, 0, maxLen);
    assert a[0..a.Length] == a[..];
  }
}
