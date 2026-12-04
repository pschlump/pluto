// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 3 Dafny model for pluto/quicklist (quicklist/quicklist.go, capabilities.go):
// segmented deque (Redis quicklist) proving:
//   - segment structural invariants: 1 <= |segs[k]| <= segCap (no empty/overfull
//     segments), and no adjacent pair sums to <= segCap/2 (enforced by cascading
//     MaybeMerge);
//   - exact Flatten(segs) sequence abstraction across PushHead, PushTail,
//     PopHead, PopTail, PeekHead, PeekTail, At, Set, InsertBefore, InsertAfter,
//     Delete, DeleteRange, Trim (Redis LTRIM), and MoveHeadToTail;
//   - Redis negative-index normalization (Norm, NormRange) and seek-based Locate;
//   - bounds safety and total termination.

module QuickListModel {

  ghost function Flatten(segs: seq<seq<int>>): seq<int>
    ensures |Flatten(segs)| == TotalLen(segs)
    decreases |segs|
  {
    if |segs| == 0 then []
    else segs[0] + Flatten(segs[1..])
  }

  ghost function TotalLen(segs: seq<seq<int>>): int
    decreases |segs|
  {
    if |segs| == 0 then 0
    else |segs[0]| + TotalLen(segs[1..])
  }

  lemma FlattenLen(segs: seq<seq<int>>)
    ensures |Flatten(segs)| == TotalLen(segs)
    decreases |segs|
  {
    if |segs| > 0 {
      FlattenLen(segs[1..]);
    }
  }

  lemma FlattenConcat(a: seq<seq<int>>, b: seq<seq<int>>)
    ensures Flatten(a + b) == Flatten(a) + Flatten(b)
    ensures TotalLen(a + b) == TotalLen(a) + TotalLen(b)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0] && (a + b)[1..] == a[1..] + b;
      FlattenConcat(a[1..], b);
    }
  }

  lemma FlattenSplitAt(segs: seq<seq<int>>, idx: int)
    requires 0 <= idx < |segs|
    ensures Flatten(segs) == Flatten(segs[..idx]) + segs[idx] + Flatten(segs[idx + 1..])
    ensures TotalLen(segs) == TotalLen(segs[..idx]) + |segs[idx]| + TotalLen(segs[idx + 1..])
  {
    assert segs == segs[..idx] + [segs[idx]] + segs[idx + 1..];
    FlattenConcat(segs[..idx], [segs[idx]]);
    FlattenConcat(segs[..idx] + [segs[idx]], segs[idx + 1..]);
    assert Flatten([segs[idx]]) == segs[idx];
  }

  lemma FlattenMergePair(segs: seq<seq<int>>, idx: int)
    requires 0 <= idx < |segs| - 1
    ensures var merged := segs[..idx] + [segs[idx] + segs[idx + 1]] + segs[idx + 2..];
            Flatten(merged) == Flatten(segs) && TotalLen(merged) == TotalLen(segs)
  {
    var merged := segs[..idx] + [segs[idx] + segs[idx + 1]] + segs[idx + 2..];
    assert segs == segs[..idx] + [segs[idx]] + [segs[idx + 1]] + segs[idx + 2..];
    FlattenConcat(segs[..idx], [segs[idx]]);
    FlattenConcat(segs[..idx] + [segs[idx]], [segs[idx + 1]]);
    FlattenConcat(segs[..idx] + [segs[idx]] + [segs[idx + 1]], segs[idx + 2..]);
    FlattenConcat(segs[..idx], [segs[idx] + segs[idx + 1]]);
    FlattenConcat(segs[..idx] + [segs[idx] + segs[idx + 1]], segs[idx + 2..]);
    assert Flatten([segs[idx]]) == segs[idx];
    assert Flatten([segs[idx + 1]]) == segs[idx + 1];
    assert Flatten([segs[idx] + segs[idx + 1]]) == segs[idx] + segs[idx + 1];
  }

  lemma FlattenSplitOne(segs: seq<seq<int>>, idx: int, left: seq<int>, right: seq<int>)
    requires 0 <= idx < |segs|
    requires segs[idx] == left + right
    ensures var split := segs[..idx] + [left, right] + segs[idx + 1..];
            Flatten(split) == Flatten(segs) && TotalLen(split) == TotalLen(segs)
  {
    var split := segs[..idx] + [left, right] + segs[idx + 1..];
    FlattenSplitAt(segs, idx);
    FlattenConcat(segs[..idx], [left, right]);
    FlattenConcat(segs[..idx] + [left, right], segs[idx + 1..]);
    assert Flatten([left, right]) == left + right;
  }

  lemma FlattenReplaceOne(segs: seq<seq<int>>, idx: int, newSeg: seq<int>)
    requires 0 <= idx < |segs|
    ensures Flatten(segs[idx := newSeg]) == Flatten(segs[..idx]) + newSeg + Flatten(segs[idx + 1..])
    ensures TotalLen(segs[idx := newSeg]) == TotalLen(segs[..idx]) + |newSeg| + TotalLen(segs[idx + 1..])
  {
    var s' := segs[idx := newSeg];
    assert s'[..idx] == segs[..idx] && s'[idx] == newSeg && s'[idx + 1..] == segs[idx + 1..];
    FlattenSplitAt(s', idx);
  }

  lemma FlattenRemoveOne(segs: seq<seq<int>>, idx: int)
    requires 0 <= idx < |segs|
    ensures Flatten(segs[..idx] + segs[idx + 1..]) == Flatten(segs[..idx]) + Flatten(segs[idx + 1..])
    ensures TotalLen(segs[..idx] + segs[idx + 1..]) == TotalLen(segs[..idx]) + TotalLen(segs[idx + 1..])
  {
    FlattenConcat(segs[..idx], segs[idx + 1..]);
  }

  ghost function PrefixPos(segs: seq<seq<int>>, segIdx: int, off: int): int
    requires 0 <= segIdx < |segs| && 0 <= off <= |segs[segIdx]|
    ensures 0 <= PrefixPos(segs, segIdx, off) <= TotalLen(segs)
  {
    FlattenSplitAt(segs, segIdx);
    TotalLen(segs[..segIdx]) + off
  }

  ghost predicate ValidSegBounds(segs: seq<seq<int>>, cap: int) {
    cap >= 1 && (forall k :: 0 <= k < |segs| ==> 1 <= |segs[k]| <= cap)
  }

  ghost predicate NoMergeablePairs(segs: seq<seq<int>>, cap: int) {
    forall k :: 0 <= k < |segs| - 1 ==> |segs[k]| + |segs[k + 1]| > cap / 2
  }

  // Relaxed invariant holding immediately after modifying segment `idx` before
  // cascading MaybeMerge runs: every pair NOT touching `idx` satisfies the
  // merge invariant.
  ghost predicate NoMergeableExcept(segs: seq<seq<int>>, cap: int, idx: int) {
    forall k :: 0 <= k < |segs| - 1 && k != idx - 1 && k != idx ==> |segs[k]| + |segs[k + 1]| > cap / 2
  }

  class QuickList {
    const segCap: int
    var segs: seq<seq<int>>
    var length: int

    ghost predicate Valid()
      reads this
    {
      ValidSegBounds(segs, segCap) &&
      NoMergeablePairs(segs, segCap) &&
      length == TotalLen(segs)
    }

    ghost function Elems(): seq<int>
      reads this
    {
      Flatten(segs)
    }

    constructor (fill: int)
      ensures Valid()
      ensures segCap == (if fill < 1 then 1 else fill)
      ensures segs == [] && length == 0 && Elems() == []
    {
      segCap := if fill < 1 then 1 else fill;
      segs := [];
      length := 0;
    }

    function Len(): int
      reads this
    {
      length
    }

    function MergeThreshold(): int
      reads this
    {
      segCap / 2
    }

    // Mirrors quicklist.go:norm.
    function Norm(i: int): (int, bool)
      reads this
      requires Valid()
      ensures var (idx, ok) := Norm(i);
              var raw := if i < 0 then i + length else i;
              if 0 <= raw < length then ok && idx == raw
              else !ok && idx == 0
    {
      var raw := if i < 0 then i + length else i;
      if raw < 0 || raw >= length then (0, false) else (raw, true)
    }

    // Mirrors quicklist.go:normRange.
    function NormRange(start: int, stop: int): (int, int, bool)
      reads this
      requires Valid()
      ensures var (lo, hi, ok) := NormRange(start, stop);
              ok ==> 0 <= lo <= hi < length
    {
      var n := length;
      var s := if start < 0 then start + n else start;
      var e := if stop < 0 then stop + n else stop;
      var s' := if s < 0 then 0 else s;
      var e' := if e >= n then n - 1 else e;
      if s' > e' || s' >= n || e' < 0 then (0, 0, false) else (s', e', true)
    }

    // Mirrors quicklist.go:locate (seeks from nearer end in O(S)).
    method Locate(i: int) returns (segIdx: int, off: int)
      requires Valid()
      requires 0 <= i < length
      ensures 0 <= segIdx < |segs|
      ensures 0 <= off < |segs[segIdx]|
      ensures TotalLen(segs[..segIdx]) + off == i
      ensures segs[segIdx][off] == Elems()[i]
    {
      FlattenLen(segs);
      if i < length / 2 {
        var s := 0;
        var rem := i;
        while rem >= |segs[s]|
          invariant 0 <= s < |segs|
          invariant 0 <= rem < TotalLen(segs[s..])
          invariant TotalLen(segs[..s]) + rem == i
          decreases |segs| - s
        {
          FlattenSplitAt(segs, s);
          assert segs[..s + 1] == segs[..s] + [segs[s]];
          FlattenConcat(segs[..s], [segs[s]]);
          rem := rem - |segs[s]|;
          s := s + 1;
        }
        FlattenSplitAt(segs, s);
        FlattenLen(segs[..s]);
        return s, rem;
      } else {
        var s := |segs| - 1;
        var j := length - 1 - i;
        assert segs[..s + 1] == segs;
        while j >= |segs[s]|
          invariant 0 <= s < |segs|
          invariant 0 <= j < TotalLen(segs[..s + 1])
          invariant TotalLen(segs[..s + 1]) - 1 - j == i
          decreases s
        {
          FlattenSplitAt(segs, s);
          assert segs[..s + 1] == segs[..s] + [segs[s]];
          FlattenConcat(segs[..s], [segs[s]]);
          j := j - |segs[s]|;
          s := s - 1;
        }
        FlattenSplitAt(segs, s);
        FlattenLen(segs[..s]);
        assert segs[..s + 1] == segs[..s] + [segs[s]];
        FlattenConcat(segs[..s], [segs[s]]);
        return s, |segs[s]| - 1 - j;
      }
    }

    // Mirrors quicklist.go:maybeMerge (cascading merge preferring prev then next).
    method MaybeMerge(idx0: int)
      requires ValidSegBounds(segs, segCap)
      requires length == TotalLen(segs)
      requires 0 <= idx0 < |segs|
      requires NoMergeableExcept(segs, segCap, idx0)
      modifies this
      ensures Valid()
      ensures Elems() == old(Elems())
      ensures length == old(length)
    {
      var idx := idx0;
      while true
        invariant ValidSegBounds(segs, segCap)
        invariant length == TotalLen(segs)
        invariant 0 <= idx < |segs|
        invariant NoMergeableExcept(segs, segCap, idx)
        invariant Elems() == old(Elems())
        decreases |segs|
      {
        if idx > 0 && |segs[idx - 1]| + |segs[idx]| <= segCap / 2 {
          FlattenMergePair(segs, idx - 1);
          segs := segs[..idx - 1] + [segs[idx - 1] + segs[idx]] + segs[idx + 1..];
          idx := idx - 1;
        } else if idx + 1 < |segs| && |segs[idx]| + |segs[idx + 1]| <= segCap / 2 {
          FlattenMergePair(segs, idx);
          segs := segs[..idx] + [segs[idx] + segs[idx + 1]] + segs[idx + 2..];
        } else {
          break;
        }
      }
    }

    // Mirrors quicklist.go:PushHead.
    method PushHead(v: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures Elems() == [v] + old(Elems())
    {
      if |segs| == 0 || |segs[0]| >= segCap {
        segs := [[v]] + segs;
        length := length + 1;
        assert segs[0] == [v] && segs[1..] == old(segs);
        // If |old(segs)| > 0, |old(segs)[0]| == segCap, so 1 + segCap > segCap/2!
        return;
      }
      var newHead := [v] + segs[0];
      FlattenReplaceOne(segs, 0, newHead);
      segs := segs[0 := newHead];
      length := length + 1;
    }

    // Mirrors quicklist.go:PushTail.
    method PushTail(v: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures Elems() == old(Elems()) + [v]
    {
      if |segs| == 0 || |segs[|segs| - 1]| >= segCap {
        FlattenConcat(segs, [[v]]);
        segs := segs + [[v]];
        length := length + 1;
        return;
      }
      var last := |segs| - 1;
      var newTail := segs[last] + [v];
      FlattenSplitAt(segs, last);
      FlattenReplaceOne(segs, last, newTail);
      segs := segs[last := newTail];
      length := length + 1;
    }

    // Mirrors quicklist.go:PopHead.
    method PopHead() returns (rv: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(length) == 0 ==> !ok && rv == 0 && Elems() == []
      ensures old(length) > 0 ==> ok && old(Elems()) == [rv] + Elems()
    {
      if length == 0 {
        return 0, false;
      }
      rv := segs[0][0];
      length := length - 1;
      if |segs[0]| == 1 {
        segs := segs[1..];
        if |segs| > 0 {
          MaybeMerge(0);
        }
      } else {
        var newHead := segs[0][1..];
        FlattenReplaceOne(segs, 0, newHead);
        segs := segs[0 := newHead];
        MaybeMerge(0);
      }
      return rv, true;
    }

    // Mirrors quicklist.go:PopTail.
    method PopTail() returns (rv: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(length) == 0 ==> !ok && rv == 0 && Elems() == []
      ensures old(length) > 0 ==> ok && old(Elems()) == Elems() + [rv]
    {
      if length == 0 {
        return 0, false;
      }
      var last := |segs| - 1;
      var s := segs[last];
      FlattenSplitAt(segs, last);
      rv := s[|s| - 1];
      length := length - 1;
      if |s| == 1 {
        segs := segs[..last];
        if |segs| > 0 {
          MaybeMerge(|segs| - 1);
        }
      } else {
        var newTail := s[..|s| - 1];
        FlattenReplaceOne(segs, last, newTail);
        segs := segs[last := newTail];
        MaybeMerge(last);
      }
      return rv, true;
    }

    // Mirrors quicklist.go:PeekHead / PeekTail.
    function PeekHead(): (int, bool)
      reads this
      requires Valid()
      ensures var (v, ok) := PeekHead();
              if length == 0 then !ok && v == 0
              else ok && v == Elems()[0]
    {
      if length == 0 then (0, false) else (segs[0][0], true)
    }

    function PeekTail(): (int, bool)
      reads this
      requires Valid()
      ensures var (v, ok) := PeekTail();
              if length == 0 then !ok && v == 0
              else ok && v == Elems()[length - 1]
    {
      if length == 0 then (0, false)
      else
        FlattenSplitAt(segs, |segs| - 1);
        (segs[|segs| - 1][|segs[|segs| - 1]| - 1], true)
    }

    // Mirrors quicklist.go:At.
    method At(i: int) returns (rv: int, ok: bool)
      requires Valid()
      ensures var (idx, valid) := Norm(i);
              if !valid then !ok && rv == 0
              else ok && rv == Elems()[idx]
    {
      var normIdx := Norm(i);
      if !normIdx.1 {
        return 0, false;
      }
      var segIdx, off := Locate(normIdx.0);
      return segs[segIdx][off], true;
    }

    // Mirrors quicklist.go:Set.
    method Set(i: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures length == old(length)
      ensures var (idx, valid) := old(Norm(i));
              if !valid then !ok && Elems() == old(Elems())
              else ok && Elems() == old(Elems())[idx := v]
    {
      var normIdx := Norm(i);
      if !normIdx.1 {
        return false;
      }
      var segIdx, off := Locate(normIdx.0);
      ghost var oldElems := Elems();
      FlattenSplitAt(segs, segIdx);
      var newSeg := segs[segIdx][off := v];
      FlattenReplaceOne(segs, segIdx, newSeg);
      segs := segs[segIdx := newSeg];
      assert Elems() == oldElems[normIdx.0 := v];
      return true;
    }

    // Mirrors quicklist.go:insertAt (inserts then splits at n/2 if n > segCap).
    method InsertAt(segIdx: int, off: int, v: int)
      requires Valid()
      requires 0 <= segIdx < |segs|
      requires 0 <= off <= |segs[segIdx]|
      modifies this
      ensures Valid()
      ensures length == old(length) + 1
      ensures var pos := old(PrefixPos(segs, segIdx, off));
              Elems() == old(Elems())[..pos] + [v] + old(Elems())[pos..]
    {
      ghost var oldElems := Elems();
      FlattenSplitAt(segs, segIdx);
      var s := segs[segIdx];
      var s' := s[..off] + [v] + s[off..];
      FlattenReplaceOne(segs, segIdx, s');
      segs := segs[segIdx := s'];
      length := length + 1;
      if |s'| > segCap {
        var mid := |s'| / 2;
        var left := s'[..mid];
        var right := s'[mid..];
        assert s' == left + right;
        assert |left| >= segCap / 2 && |right| >= segCap / 2;
        FlattenSplitOne(segs, segIdx, left, right);
        segs := segs[..segIdx] + [left, right] + segs[segIdx + 1..];
      }
      var pos := old(TotalLen(segs[..segIdx])) + off;
      assert oldElems[..pos] == Flatten(old(segs)[..segIdx]) + s[..off];
      assert oldElems[pos..] == s[off..] + Flatten(old(segs)[segIdx + 1..]);
    }

    // Mirrors quicklist.go:InsertBefore.
    method InsertBefore(i: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures var (idx, valid) := old(Norm(i));
              if !valid then !ok && Elems() == old(Elems())
              else ok && Elems() == old(Elems())[..idx] + [v] + old(Elems())[idx..]
    {
      var normIdx := Norm(i);
      if !normIdx.1 {
        return false;
      }
      if normIdx.0 == 0 {
        PushHead(v);
        return true;
      }
      var segIdx, off := Locate(normIdx.0);
      InsertAt(segIdx, off, v);
      return true;
    }

    // Mirrors quicklist.go:InsertAfter.
    method InsertAfter(i: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures var (idx, valid) := old(Norm(i));
              if !valid then !ok && Elems() == old(Elems())
              else ok && Elems() == old(Elems())[..idx + 1] + [v] + old(Elems())[idx + 1..]
    {
      var normIdx := Norm(i);
      if !normIdx.1 {
        return false;
      }
      if normIdx.0 == length - 1 {
        PushTail(v);
        return true;
      }
      var segIdx, off := Locate(normIdx.0);
      InsertAt(segIdx, off + 1, v);
      return true;
    }

    // Mirrors quicklist.go:Delete.
    method Delete(i: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures var (idx, valid) := old(Norm(i));
              if !valid then !ok && Elems() == old(Elems())
              else ok && Elems() == old(Elems())[..idx] + old(Elems())[idx + 1..]
    {
      var normIdx := Norm(i);
      if !normIdx.1 {
        return false;
      }
      var segIdx, off := Locate(normIdx.0);
      ghost var oldElems := Elems();
      FlattenSplitAt(segs, segIdx);
      var s := segs[segIdx];
      length := length - 1;
      if |s| == 1 {
        FlattenRemoveOne(segs, segIdx);
        segs := segs[..segIdx] + segs[segIdx + 1..];
        assert Elems() == oldElems[..normIdx.0] + oldElems[normIdx.0 + 1..];
        if segIdx > 0 {
          MaybeMerge(segIdx - 1);
        } else if |segs| > 0 {
          MaybeMerge(0);
        }
      } else {
        var s' := s[..off] + s[off + 1..];
        FlattenReplaceOne(segs, segIdx, s');
        segs := segs[segIdx := s'];
        assert Elems() == oldElems[..normIdx.0] + oldElems[normIdx.0 + 1..];
        MaybeMerge(segIdx);
      }
      return true;
    }

    // Mirrors quicklist.go:deleteRangeNorm + DeleteRange (inclusive [start, stop]).
    method DeleteRangeNorm(lo: int, hi: int) returns (removed: int)
      requires Valid()
      requires 0 <= lo <= hi < length
      modifies this
      ensures Valid()
      ensures removed == hi - lo + 1
      ensures length == old(length) - removed
      ensures Elems() == old(Elems())[..lo] + old(Elems())[hi + 1..]
    {
      removed := hi - lo + 1;
      var k := 0;
      while k < removed
        invariant 0 <= k <= removed
        invariant Valid()
        invariant length == old(length) - k
        invariant Elems() == old(Elems())[..lo] + old(Elems())[lo + k..]
        decreases removed - k
      {
        var _ := Delete(lo);
        k := k + 1;
      }
    }

    method DeleteRange(start: int, stop: int) returns (removed: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures var (lo, hi, ok) := old(NormRange(start, stop));
              if !ok then removed == 0 && Elems() == old(Elems())
              else removed == hi - lo + 1 && Elems() == old(Elems())[..lo] + old(Elems())[hi + 1..]
    {
      var r := NormRange(start, stop);
      if !r.2 {
        return 0;
      }
      removed := DeleteRangeNorm(r.0, r.1);
    }

    // Mirrors quicklist.go:Trim (Redis LTRIM: keep inclusive [start, stop]).
    method Trim(start: int, stop: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures var (lo, hi, ok) := old(NormRange(start, stop));
              if !ok then Elems() == []
              else Elems() == old(Elems())[lo..hi + 1]
    {
      var r := NormRange(start, stop);
      if !r.2 {
        segs := [];
        length := 0;
        return;
      }
      var lo := r.0;
      var hi := r.1;
      if hi < length - 1 {
        var _ := DeleteRangeNorm(hi + 1, length - 1);
      }
      if lo > 0 {
        var _ := DeleteRangeNorm(0, lo - 1);
      }
    }

    // Mirrors quicklist.go:MoveHeadToTail (works for both dst != this and self-rotation dst == this).
    method MoveHeadToTail(dst: QuickList) returns (rv: int, ok: bool)
      requires Valid() && dst.Valid()
      modifies this, dst
      ensures Valid() && dst.Valid()
      ensures old(length) == 0 ==> !ok && rv == 0 && Elems() == old(Elems()) && dst.Elems() == old(dst.Elems())
      ensures old(length) > 0 && dst == this ==>
        ok && rv == old(Elems()[0]) && Elems() == old(Elems())[1..] + [rv]
      ensures old(length) > 0 && dst != this ==>
        ok && rv == old(Elems()[0]) && Elems() == old(Elems())[1..] && dst.Elems() == old(dst.Elems()) + [rv]
    {
      var v, popped := PopHead();
      if !popped {
        return 0, false;
      }
      dst.PushTail(v);
      return v, true;
    }
  }
}
