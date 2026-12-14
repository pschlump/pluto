// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/range_set (range_set/range_set.go): a
// coalescing set of ranges kept as a sorted slice of valid, non-empty,
// pairwise disconnected ranges.  This is the int specialization over any
// comparator satisfying PlutoSpecs.IsTotalOrder.
//
// The set is modelled WITHOUT a discrete domain (hasDomain == false), the
// configuration of NewRangeSet: canonical() is then the identity and
// adjacent(a, b) is exactly ranges.IsConnected(a, b), as in Go.
//
// Proves:
//   - the representation invariant Stored: every stored range is valid
//     and non-empty, and each one's upper cut is strictly before the next
//     one's lower cut (so stored cuts ascend with the index);
//   - lowerAfterUpper is ranges' compareLowerUpper, and the two binary
//     searches of connectedWindow return exactly the indices of the
//     stored ranges connected to the operand;
//   - Add coalesces: the connected run is replaced by the hull of the
//     operand and the run, the result is stored, and its point set is
//     the union;
//   - Remove subtracts: only the window changes, each window range keeps
//     its exact fragments (the part below the operand's lower bound, and
//     the part above its upper bound), the result is stored, and its
//     point set is the difference;
//   - RangeContaining finds the unique stored range holding a point;
//   - Encloses holds exactly when some stored range encloses the operand;
//   - total termination.
//
// Not modelled: SubRangeSet and Complement (the intersection and
// complement snapshots), Span, Equal, Clone, and the discrete-domain
// configuration (successor-adjacent coalescing).

include "ranges.dfy"

module RangeSetModel {
  import opened RangesModel
  import opened PlutoSpecs

  // -------------------------------------------------------------------------
  // 1. The stored form
  // -------------------------------------------------------------------------

  // Valid, non-empty ranges in ascending order, pairwise disconnected.
  //
  // {:opaque}: the adjacency law's trigger (an element) feeds its own body
  // (the next element), so leaving the definition visible made the solver
  // loop on every element term in a splice proof.  The lemmas below are
  // the only way in or out.
  // The stored form: valid, non-empty ranges in ascending order, each one's
  // upper cut at or before the next one's lower cut — and, when strict is
  // on, strictly before (range_set's pairwise-disconnected invariant).
  // With strict off this is range_map's invariant (touching allowed).
  ghost predicate {:opaque} StoredG(strict: bool, rs: seq<R>, cmp: (int, int) -> int) {
    (forall i :: 0 <= i < |rs| ==> BoundOK(rs[i], cmp) && !RangeIsEmpty(rs[i], cmp)) &&
    (forall i :: 0 <= i < |rs| - 1 ==>
      CutLe(cmp, UppCut(rs[i]), LowCut(rs[i + 1])) &&
      (!strict || !CutLe(cmp, LowCut(rs[i + 1]), UppCut(rs[i]))))
  }

  // range_set's own invariant: strictly separated.
  ghost predicate Stored(rs: seq<R>, cmp: (int, int) -> int) {
    StoredG(true, rs, cmp)
  }

  // The strict invariant implies the touching-allowed one.
  lemma StoredGWeaken(strict: bool, rs: seq<R>, cmp: (int, int) -> int)
    requires StoredG(true, rs, cmp)
    ensures StoredG(strict, rs, cmp)
  {
    reveal StoredG();
  }

  lemma StoredAt(strict: bool, rs: seq<R>, cmp: (int, int) -> int, i: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i < |rs|
    ensures BoundOK(rs[i], cmp) && !RangeIsEmpty(rs[i], cmp)
  {
    reveal StoredG();
    assert BoundOK(rs[i], cmp) && !RangeIsEmpty(rs[i], cmp);
  }

  lemma StoredAdj(strict: bool, rs: seq<R>, cmp: (int, int) -> int, i: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i < |rs| - 1
    ensures CutLe(cmp, UppCut(rs[i]), LowCut(rs[i + 1])) && (!strict || !CutLe(cmp, LowCut(rs[i + 1]), UppCut(rs[i])))
  {
    reveal StoredG();
    assert CutLe(cmp, UppCut(rs[i]), LowCut(rs[i + 1])) && (!strict || !CutLe(cmp, LowCut(rs[i + 1]), UppCut(rs[i])));
  }

  // A sequence whose elements are valid and non-empty and whose
  // consecutive elements are strictly ordered is stored.
  lemma StoredIntro(strict: bool, rs: seq<R>, cmp: (int, int) -> int)
    requires forall i :: 0 <= i < |rs| ==> BoundOK(rs[i], cmp) && !RangeIsEmpty(rs[i], cmp)
    requires forall i :: 0 <= i < |rs| - 1 ==>
      CutLe(cmp, UppCut(rs[i]), LowCut(rs[i + 1])) && (!strict || !CutLe(cmp, LowCut(rs[i + 1]), UppCut(rs[i])))
    ensures StoredG(strict, rs, cmp)
  {
    reveal StoredG();
  }

  // The first (the last) element of a non-empty stored block.
  lemma StoredFirst(strict: bool, rs: seq<R>, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && |rs| > 0
    ensures BoundOK(rs[0], cmp) && !RangeIsEmpty(rs[0], cmp)
  {
    StoredAt(strict, rs, cmp, 0);
  }

  lemma StoredLast(strict: bool, rs: seq<R>, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && |rs| > 0
    ensures BoundOK(rs[|rs| - 1], cmp) && !RangeIsEmpty(rs[|rs| - 1], cmp)
  {
    StoredAt(strict, rs, cmp, |rs| - 1);
  }

  // Two stored blocks concatenate to a stored block when the first's last
  // element lies strictly before the second's first (a vacuous condition
  // when either block is empty).  This is all the index arithmetic a
  // splice needs; the callers only supply the seam.
  lemma {:vcs_split_on_every_assert} StoredConcat(strict: bool, a: seq<R>, b: seq<R>, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && StoredG(strict, a, cmp) && StoredG(strict, b, cmp)
    requires |a| == 0 || |b| == 0 ||
      (CutLe(cmp, UppCut(a[|a| - 1]), LowCut(b[0])) && (!strict || !CutLe(cmp, LowCut(b[0]), UppCut(a[|a| - 1]))))
    ensures StoredG(strict, a + b, cmp)
  {
    var res := a + b;
    assert |res| == |a| + |b|;
    forall k | 0 <= k < |res|
      ensures BoundOK(res[k], cmp) && !RangeIsEmpty(res[k], cmp)
    {
      if k < |a| {
        assert res[k] == a[k];
        StoredAt(strict, a, cmp, k);
      } else {
        assert res[k] == b[k - |a|];
        StoredAt(strict, b, cmp, k - |a|);
      }
    }
    forall k | 0 <= k < |res| - 1
      ensures CutLe(cmp, UppCut(res[k]), LowCut(res[k + 1])) && (!strict || !CutLe(cmp, LowCut(res[k + 1]), UppCut(res[k])))
    {
      if k + 1 < |a| {
        assert res[k] == a[k] && res[k + 1] == a[k + 1];
        StoredAdj(strict, a, cmp, k);
      } else if k >= |a| {
        assert res[k] == b[k - |a|] && res[k + 1] == b[k + 1 - |a|];
        StoredAdj(strict, b, cmp, k - |a|);
      }
    }
    StoredIntro(strict, res, cmp);
  }

  // Stored cuts ascend with the index, and an earlier range lies strictly
  // before a later one.
  lemma StoredCuts(strict: bool, rs: seq<R>, cmp: (int, int) -> int, i: int, j: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i <= j < |rs|
    ensures CutLe(cmp, LowCut(rs[i]), LowCut(rs[j])) && CutLe(cmp, UppCut(rs[i]), UppCut(rs[j]))
    ensures i < j ==> CutLe(cmp, UppCut(rs[i]), LowCut(rs[j])) && (!strict || !CutLe(cmp, LowCut(rs[j]), UppCut(rs[i])))
    decreases j - i
  {
    if i < j {
      StoredCuts(strict, rs, cmp, i, j - 1);
      StoredAdj(strict, rs, cmp, j - 1);
      StoredAt(strict, rs, cmp, j - 1);
      StoredAt(strict, rs, cmp, j);
      CutLeTrans(cmp, LowCut(rs[j - 1]), UppCut(rs[j - 1]), LowCut(rs[j]));
      CutLeTrans(cmp, LowCut(rs[i]), LowCut(rs[j - 1]), LowCut(rs[j]));
      CutLeTrans(cmp, UppCut(rs[i]), UppCut(rs[j - 1]), UppCut(rs[j]));
      CutLeTrans(cmp, UppCut(rs[i]), UppCut(rs[j - 1]), LowCut(rs[j]));
      CutLeTrans(cmp, UppCut(rs[i]), LowCut(rs[j - 1]), LowCut(rs[j]));
      if strict && CutLe(cmp, LowCut(rs[j]), UppCut(rs[i])) {
        if i < j - 1 {
          // An earlier range: the induction hypothesis forbids this.
          CutLeTrans(cmp, LowCut(rs[j - 1]), LowCut(rs[j]), UppCut(rs[i]));
          assert false;
        } else {
          // The previous range: its adjacency forbids this.
          assert i == j - 1;
          assert false;
        }
      }
    }
  }

  // A range enclosed in rs[i] precedes a range enclosed in rs[j] strictly
  // whenever i precedes j.
  lemma EnclosedKeepOrder(strict: bool, rs: seq<R>, cmp: (int, int) -> int, i: int, j: int, x: R, y: R)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i < j < |rs|
    requires CutLe(cmp, LowCut(rs[i]), LowCut(x)) && CutLe(cmp, UppCut(x), UppCut(rs[i]))
    requires CutLe(cmp, LowCut(rs[j]), LowCut(y)) && CutLe(cmp, UppCut(y), UppCut(rs[j]))
    ensures CutLe(cmp, UppCut(x), LowCut(y)) && (!strict || !CutLe(cmp, LowCut(y), UppCut(x)))
  {
    StoredCuts(strict, rs, cmp, i, j);
    CutLeTrans(cmp, UppCut(x), UppCut(rs[i]), LowCut(rs[j]));
    CutLeTrans(cmp, UppCut(x), LowCut(rs[j]), LowCut(y));
    if strict && CutLe(cmp, LowCut(y), UppCut(x)) {
      CutLeTrans(cmp, LowCut(rs[j]), LowCut(y), UppCut(x));
      CutLeTrans(cmp, LowCut(rs[j]), UppCut(x), UppCut(rs[i]));
      assert false;
    }
  }

  // A stretch of a stored sequence is stored.
  lemma {:vcs_split_on_every_assert} StoredStretch(strict: bool, rs: seq<R>, cmp: (int, int) -> int, from: int, to: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= from <= to <= |rs|
    ensures StoredG(strict, rs[from..to], cmp)
  {
    assert |rs[from..to]| == to - from;
    forall k | 0 <= k < to - from
      ensures BoundOK(rs[from..to][k], cmp) && !RangeIsEmpty(rs[from..to][k], cmp)
    {
      assert rs[from..to][k] == rs[from + k];
      StoredAt(strict, rs, cmp, from + k);
    }
    forall k | 0 <= k < to - from - 1
      ensures CutLe(cmp, UppCut(rs[from..to][k]), LowCut(rs[from..to][k + 1])) &&
              (!strict || !CutLe(cmp, LowCut(rs[from..to][k + 1]), UppCut(rs[from..to][k])))
    {
      assert rs[from..to][k] == rs[from + k] && rs[from..to][k + 1] == rs[from + k + 1];
      StoredAdj(strict, rs, cmp, from + k);
    }
    StoredIntro(strict, rs[from..to], cmp);
  }

  // Replacing rs[lo..hi] by a stored block, joined to both neighbours
  // with strict seams, keeps the sequence stored.
  lemma {:vcs_split_on_every_assert} SpliceStored(strict: bool, rs: seq<R>, cmp: (int, int) -> int, lo: int, hi: int, mid: seq<R>)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && StoredG(strict, mid, cmp)
    requires 0 <= lo <= hi <= |rs|
    requires lo > 0 && |mid| > 0 ==>
      CutLe(cmp, UppCut(rs[lo - 1]), LowCut(mid[0])) && (!strict || !CutLe(cmp, LowCut(mid[0]), UppCut(rs[lo - 1])))
    requires hi < |rs| && |mid| > 0 ==>
      CutLe(cmp, UppCut(mid[|mid| - 1]), LowCut(rs[hi])) && (!strict || !CutLe(cmp, LowCut(rs[hi]), UppCut(mid[|mid| - 1])))
    requires lo > 0 && hi < |rs| && |mid| == 0 ==>
      CutLe(cmp, UppCut(rs[lo - 1]), LowCut(rs[hi])) && (!strict || !CutLe(cmp, LowCut(rs[hi]), UppCut(rs[lo - 1])))
    ensures StoredG(strict, rs[..lo] + mid + rs[hi..], cmp)
  {
    StoredStretch(strict, rs, cmp, 0, lo);
    StoredStretch(strict, rs, cmp, hi, |rs|);
    assert |rs[..lo]| == lo && |rs[hi..]| == |rs| - hi;
    // Prefix to block.
    if lo > 0 && |mid| > 0 {
      assert rs[..lo][lo - 1] == rs[lo - 1];
    }
    StoredConcat(strict, rs[..lo], mid, cmp);
    // (Prefix + block) to suffix.
    if hi < |rs| {
      assert rs[hi..][0] == rs[hi];
      if |mid| > 0 {
        assert (rs[..lo] + mid)[|rs[..lo] + mid| - 1] == mid[|mid| - 1];
      } else if lo > 0 {
        assert (rs[..lo] + mid)[|rs[..lo] + mid| - 1] == rs[lo - 1];
      }
    }
    assert rs[hi..] == rs[hi..|rs|];
    assert IsTotalOrder(cmp);
    assert StoredG(strict, rs[..lo] + mid, cmp);
    assert StoredG(strict, rs[hi..], cmp);
    StoredConcat(strict, rs[..lo] + mid, rs[hi..], cmp);
    assert (rs[..lo] + mid) + rs[hi..] == rs[..lo] + mid + rs[hi..];
  }

  // -------------------------------------------------------------------------
  // 2. Points and cuts
  // -------------------------------------------------------------------------

  // A point spans from its before-cut to its after-cut, and no further.
  lemma PointCuts(cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, At(v, false), At(v, true)) && !CutLe(cmp, At(v, true), At(v, false))
  {
  }

  // No cut lies strictly inside a point.
  lemma CutGap(cmp: (int, int) -> int, y: Cut, x: int)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, y, At(x, false)) || CutLe(cmp, At(x, true), y)
  {
    if y == NegInf || y == PosInf {
    } else {
      var w := y.value;
      if cmp(w, x) < 0 {
        assert CutLe(cmp, y, At(x, false));
      } else if cmp(w, x) > 0 {
        assert CutLe(cmp, At(x, true), y);
      }
    }
  }

  // Connectivity in cut terms.
  lemma ConnectedCuts(a: R, b: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures IsConnected(a, b, cmp) <==> CutLe(cmp, LowCut(a), UppCut(b)) && CutLe(cmp, LowCut(b), UppCut(a))
  {
    CompareLowerUpperSpec(a, b, cmp);
    CompareLowerUpperSpec(b, a, cmp);
  }

  // A point shared by two ranges makes them connected.
  lemma SharedPointConnects(a: R, b: R, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp) && RangeContains(a, cmp, v) && RangeContains(b, cmp, v)
    ensures IsConnected(a, b, cmp)
  {
    ContainsIsMember(a, cmp, v);
    ContainsIsMember(b, cmp, v);
    PointCuts(cmp, v);
    ConnectedCuts(a, b, cmp);
  }

  // A range that holds a point is not empty.
  lemma MemberNotEmpty(r: R, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp) && Member(r, cmp, v)
    ensures !RangeIsEmpty(r, cmp)
  {
    PointCuts(cmp, v);
    if RangeIsEmpty(r, cmp) {
      assert r.hasLower && r.hasUpper && cmp(r.lower, r.upper) == 0 && (r.lowerOpen || r.upperOpen);
      assert CutLe(cmp, UppCut(r), LowCut(r));
      CutLeTrans(cmp, At(v, true), UppCut(r), LowCut(r));
      CutLeTrans(cmp, At(v, true), LowCut(r), At(v, false));
      assert false;
    }
  }

  // A point lies in some range of a sequence.
  ghost predicate Union(rs: seq<R>, cmp: (int, int) -> int, v: int) {
    exists i :: 0 <= i < |rs| && RangeContains(rs[i], cmp, v)
  }

  lemma UnionAt(rs: seq<R>, cmp: (int, int) -> int, i: int, v: int)
    requires 0 <= i < |rs| && RangeContains(rs[i], cmp, v)
    ensures Union(rs, cmp, v)
  {
  }

  // The hull of two connected ranges holds exactly their points.
  lemma {:vcs_split_on_every_assert} SpanUnion(a: R, b: R, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp) && IsConnected(a, b, cmp)
    ensures RangeContains(Span(a, b, cmp), cmp, v) <==> RangeContains(a, cmp, v) || RangeContains(b, cmp, v)
  {
    var j := Span(a, b, cmp);
    ContainsIsMember(a, cmp, v);
    ContainsIsMember(b, cmp, v);
    ContainsIsMember(j, cmp, v);
    PointCuts(cmp, v);
    JoinSpec(a, b, cmp);
    ConnectedCuts(a, b, cmp);
    if RangeContains(j, cmp, v) && !RangeContains(a, cmp, v) && !RangeContains(b, cmp, v) {
      // Where v misses a and b: below or above each.
      var missBelowA := !CutLe(cmp, LowCut(a), At(v, false));
      var missAboveA := !CutLe(cmp, At(v, true), UppCut(a));
      var missBelowB := !CutLe(cmp, LowCut(b), At(v, false));
      var missAboveB := !CutLe(cmp, At(v, true), UppCut(b));
      CutGap(cmp, LowCut(a), v);
      CutGap(cmp, LowCut(b), v);
      CutGap(cmp, UppCut(a), v);
      CutGap(cmp, UppCut(b), v);
      assert CutLe(cmp, At(v, false), LowCut(j));
      assert CutLe(cmp, UppCut(j), At(v, false));
      if missBelowA && missBelowB {
        JoinBelow(a, b, cmp, At(v, true));
        CutLeTrans(cmp, At(v, true), LowCut(j), At(v, false));
        assert false;
      } else if missAboveB && missAboveA {
        JoinAbove(a, b, cmp, At(v, false));
        CutLeTrans(cmp, At(v, true), UppCut(j), At(v, false));
        assert false;
      } else if missBelowA {
        // v is below a and at or above b's end: b ends inside the gap.
        assert CutLe(cmp, At(v, true), LowCut(a));
        assert CutLe(cmp, UppCut(b), At(v, false));
        CutLeTrans(cmp, At(v, true), LowCut(a), UppCut(b));
        CutLeTrans(cmp, At(v, true), UppCut(b), At(v, false));
        assert false;
      } else {
        // v is at or above a's end and below b.
        assert !CutLe(cmp, At(v, true), UppCut(a));
        assert CutLe(cmp, UppCut(a), At(v, false));
        assert CutLe(cmp, At(v, true), LowCut(b));
        CutLeTrans(cmp, At(v, true), LowCut(b), UppCut(a));
        CutLeTrans(cmp, At(v, true), UppCut(a), At(v, false));
        assert false;
      }
    }
    if RangeContains(a, cmp, v) || RangeContains(b, cmp, v) {
      if RangeContains(a, cmp, v) {
        CutLeTrans(cmp, LowCut(j), LowCut(a), At(v, false));
        CutLeTrans(cmp, At(v, true), UppCut(a), UppCut(j));
      }
      if RangeContains(b, cmp, v) {
        CutLeTrans(cmp, LowCut(j), LowCut(b), At(v, false));
        CutLeTrans(cmp, At(v, true), UppCut(b), UppCut(j));
      }
    }
  }

  // The hull of two connected, valid, non-empty ranges is not empty.
  lemma {:vcs_split_on_every_assert} SpanNonEmpty(a: R, b: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && IsConnected(a, b, cmp)
    requires BoundOK(a, cmp) && BoundOK(b, cmp)
    requires !RangeIsEmpty(a, cmp) && !RangeIsEmpty(b, cmp)
    ensures !RangeIsEmpty(Span(a, b, cmp), cmp)
  {
    var j := Span(a, b, cmp);
    if RangeIsEmpty(j, cmp) {
      JoinSpec(a, b, cmp);
      SpanSpec(a, b, cmp);
      assert CutLe(cmp, UppCut(j), LowCut(j));
      // Both inputs are single cuts: a.lower == a.upper and b.lower == b.upper
      // under cmp, with closed endpoints.
      assert CutLe(cmp, UppCut(a), LowCut(a)) by {
        CutLeTrans(cmp, UppCut(a), UppCut(j), LowCut(j));
        CutLeTrans(cmp, UppCut(a), LowCut(j), LowCut(a));
      }
      assert CutLe(cmp, UppCut(b), LowCut(b)) by {
        CutLeTrans(cmp, UppCut(b), UppCut(j), LowCut(j));
        CutLeTrans(cmp, UppCut(b), LowCut(j), LowCut(b));
      }
      assert a.hasLower && a.hasUpper && b.hasLower && b.hasUpper;
      assert !a.lowerOpen && !a.upperOpen && !b.lowerOpen && !b.upperOpen;
      assert cmp(a.lower, a.upper) == 0 && cmp(b.lower, b.upper) == 0;
      assert LowCut(a) == At(a.lower, false) && LowCut(b) == At(b.lower, false);
      assert UppCut(a) == At(a.upper, true) && UppCut(b) == At(b.upper, true);
      // All six cuts coincide.
      assert CutLe(cmp, UppCut(a), LowCut(b)) by {
        CutLeTrans(cmp, UppCut(a), UppCut(j), LowCut(j));
        CutLeTrans(cmp, UppCut(a), LowCut(j), LowCut(b));
      }
      assert CutLe(cmp, UppCut(b), LowCut(a)) by {
        CutLeTrans(cmp, UppCut(b), UppCut(j), LowCut(j));
        CutLeTrans(cmp, UppCut(b), LowCut(j), LowCut(a));
      }
      assert cmp(a.lower, b.lower) == 0 && cmp(a.upper, b.upper) == 0;
      // The definition: closed lower from a (or b), closed upper.
      var wl := WithLower(a, b, cmp);
      assert wl.lowerOpen == false;
      var wu := WithUpper(wl, a, b, cmp);
      assert wu.upperOpen == false;
      assert j == wu;
      assert !(j.lowerOpen || j.upperOpen);
      assert false;
    }
  }


  // -------------------------------------------------------------------------
  // 3. The hull's cuts, as the splices use them
  // -------------------------------------------------------------------------

  // A cut below both lower cuts is below the hull's.
  lemma JoinBelow(a: R, b: R, cmp: (int, int) -> int, x: Cut)
    requires IsTotalOrder(cmp) && CutLe(cmp, x, LowCut(a)) && CutLe(cmp, x, LowCut(b))
    ensures CutLe(cmp, x, LowCut(Span(a, b, cmp)))
  {
    JoinSpec(a, b, cmp);
    if compareLower(a, b, cmp) <= 0 {
      CutLeTrans(cmp, x, LowCut(a), LowCut(Span(a, b, cmp)));
    } else {
      CutLeTrans(cmp, x, LowCut(b), LowCut(Span(a, b, cmp)));
    }
  }

  // A cut above both upper cuts is above the hull's.
  lemma JoinAbove(a: R, b: R, cmp: (int, int) -> int, y: Cut)
    requires IsTotalOrder(cmp) && CutLe(cmp, UppCut(a), y) && CutLe(cmp, UppCut(b), y)
    ensures CutLe(cmp, UppCut(Span(a, b, cmp)), y)
  {
    JoinSpec(a, b, cmp);
    if compareUpper(a, b, cmp) >= 0 {
      CutLeTrans(cmp, UppCut(Span(a, b, cmp)), UppCut(a), y);
    } else {
      CutLeTrans(cmp, UppCut(Span(a, b, cmp)), UppCut(b), y);
    }
  }

  // The hull takes its lower cut (its upper cut) from one of its inputs.
  lemma JoinLowerEither(a: R, b: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures LowCut(Span(a, b, cmp)) == LowCut(a) || LowCut(Span(a, b, cmp)) == LowCut(b)
  {
    JoinSpec(a, b, cmp);
  }

  lemma JoinUpperEither(a: R, b: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures UppCut(Span(a, b, cmp)) == UppCut(a) || UppCut(Span(a, b, cmp)) == UppCut(b)
  {
    JoinSpec(a, b, cmp);
  }

  // -------------------------------------------------------------------------
  // 4. The window of connected ranges
  // -------------------------------------------------------------------------

  // Go's lowerAfterUpper: positive when left's lower bound lies strictly
  // after right's upper bound — the same test as ranges' compareLowerUpper.
  function LowerAfterUpper(cmp: (int, int) -> int, left: R, right: R): int {
    if !left.hasLower || !right.hasUpper then
      -1
    else
      var order := cmp(left.lower, right.upper);
      if order == 0 && left.lowerOpen && right.upperOpen then 1 else order
  }

  lemma LowerAfterUpperCuts(cmp: (int, int) -> int, left: R, right: R)
    requires IsTotalOrder(cmp)
    ensures LowerAfterUpper(cmp, left, right) == compareLowerUpper(left, right, cmp)
    ensures LowerAfterUpper(cmp, left, right) <= 0 <==> CutLe(cmp, LowCut(left), UppCut(right))
  {
    CompareLowerUpperSpec(left, right, cmp);
  }

  // Both halves of IsConnected are monotone over a stored sequence, in
  // each direction: value's lower cut reaching an upper cut propagates
  // forward (its failing to reach one, backward); a lower cut not being
  // after value's upper cut propagates forward (its being after, backward).
  lemma ValueReachesForward(strict: bool, rs: seq<R>, cmp: (int, int) -> int, value: R, i: int, j: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i <= j < |rs|
    requires CutLe(cmp, LowCut(value), UppCut(rs[i]))
    ensures CutLe(cmp, LowCut(value), UppCut(rs[j]))
  {
    StoredCuts(strict, rs, cmp, i, j);
    CutLeTrans(cmp, LowCut(value), UppCut(rs[i]), UppCut(rs[j]));
  }

  lemma ValueReachesBackward(strict: bool, rs: seq<R>, cmp: (int, int) -> int, value: R, i: int, j: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i <= j < |rs|
    requires !CutLe(cmp, LowCut(value), UppCut(rs[j]))
    ensures !CutLe(cmp, LowCut(value), UppCut(rs[i]))
  {
    if CutLe(cmp, LowCut(value), UppCut(rs[i])) {
      ValueReachesForward(strict, rs, cmp, value, i, j);
      assert false;
    }
  }

  lemma LowerNotAfterBackward(strict: bool, rs: seq<R>, cmp: (int, int) -> int, value: R, i: int, j: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i <= j < |rs|
    requires CutLe(cmp, LowCut(rs[j]), UppCut(value))
    ensures CutLe(cmp, LowCut(rs[i]), UppCut(value))
  {
    StoredCuts(strict, rs, cmp, i, j);
    CutLeTrans(cmp, LowCut(rs[i]), LowCut(rs[j]), UppCut(value));
  }

  lemma LowerAfterForward(strict: bool, rs: seq<R>, cmp: (int, int) -> int, value: R, i: int, j: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && 0 <= i <= j < |rs|
    requires !CutLe(cmp, LowCut(rs[i]), UppCut(value))
    ensures !CutLe(cmp, LowCut(rs[j]), UppCut(value))
  {
    if CutLe(cmp, LowCut(rs[j]), UppCut(value)) {
      LowerNotAfterBackward(strict, rs, cmp, value, i, j);
      assert false;
    }
  }

  // Go's connectedWindow: the half-open window [lo, hi) of the stored
  // ranges connected to value, by two binary searches.  The first finds
  // the first range whose upper bound reaches value's lower bound, the
  // second the end of the run of ranges whose lower bound is not after
  // value's upper bound; each step propagates the tested index's result
  // over the stretch it decides, which is where monotonicity enters.
  method {:vcs_split_on_every_assert} ConnectedWindow(strict: bool, rs: seq<R>, cmp: (int, int) -> int, value: R) returns (lo: int, hi: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp)
    ensures 0 <= lo <= hi <= |rs|
    ensures forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(rs[i]))
    ensures forall i :: lo <= i < |rs| ==> CutLe(cmp, LowCut(value), UppCut(rs[i]))
    ensures forall i :: lo <= i < hi ==> CutLe(cmp, LowCut(rs[i]), UppCut(value))
    ensures forall i :: hi <= i < |rs| ==> !CutLe(cmp, LowCut(rs[i]), UppCut(value))
    ensures forall i :: 0 <= i < |rs| ==> (IsConnected(value, rs[i], cmp) <==> lo <= i < hi)
  {
    var end := |rs|;
    lo := 0;
    while lo < end
      invariant 0 <= lo <= end <= |rs|
      invariant forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(rs[i]))
      invariant forall i :: end <= i < |rs| ==> CutLe(cmp, LowCut(value), UppCut(rs[i]))
      decreases end - lo
    {
      var middle := (lo + end) / 2;
      LowerAfterUpperCuts(cmp, value, rs[middle]);
      if LowerAfterUpper(cmp, value, rs[middle]) > 0 {
        forall i | lo <= i < middle
          ensures !CutLe(cmp, LowCut(value), UppCut(rs[i]))
        {
          ValueReachesBackward(strict, rs, cmp, value, i, middle);
        }
        lo := middle + 1;
      } else {
        forall i | middle < i < end
          ensures CutLe(cmp, LowCut(value), UppCut(rs[i]))
        {
          ValueReachesForward(strict, rs, cmp, value, middle, i);
        }
        end := middle;
      }
    }
    hi := lo;
    end := |rs|;
    while hi < end
      invariant lo <= hi <= end <= |rs|
      invariant forall i :: lo <= i < hi ==> CutLe(cmp, LowCut(rs[i]), UppCut(value))
      invariant forall i :: end <= i < |rs| ==> !CutLe(cmp, LowCut(rs[i]), UppCut(value))
      decreases end - hi
    {
      var middle := (hi + end) / 2;
      LowerAfterUpperCuts(cmp, rs[middle], value);
      if LowerAfterUpper(cmp, rs[middle], value) > 0 {
        forall i | middle < i < end
          ensures !CutLe(cmp, LowCut(rs[i]), UppCut(value))
        {
          LowerAfterForward(strict, rs, cmp, value, middle, i);
        }
        end := middle;
      } else {
        forall i | hi <= i < middle
          ensures CutLe(cmp, LowCut(rs[i]), UppCut(value))
        {
          LowerNotAfterBackward(strict, rs, cmp, value, i, middle);
        }
        hi := middle + 1;
      }
    }
    forall i | 0 <= i < |rs|
      ensures IsConnected(value, rs[i], cmp) <==> lo <= i < hi
    {
      ConnectedCuts(value, rs[i], cmp);
    }
  }

  // -------------------------------------------------------------------------
  // 5. Fragments: what remains of a range around another
  // -------------------------------------------------------------------------

  // Go's makeBounds as a plain record.  (Go routes it through the
  // validating constructors; the fragments built below are always valid.)
  function MakeBounds(lower: int, lowerOpen: bool, hasLower: bool, upper: int, upperOpen: bool, hasUpper: bool): R {
    R(lower, upper, hasLower, hasUpper, lowerOpen, upperOpen)
  }

  // The part of existing below value's lower bound.
  function LeftFragment(existing: R, value: R): R {
    MakeBounds(existing.lower, existing.lowerOpen, existing.hasLower, value.lower, !value.lowerOpen, true)
  }

  // The part of existing above value's upper bound.
  function RightFragment(existing: R, value: R): R {
    MakeBounds(value.upper, !value.upperOpen, true, existing.upper, existing.upperOpen, existing.hasUpper)
  }

  // Does existing reach strictly below value's lower bound?
  function LeftCuts(existing: R, value: R, cmp: (int, int) -> int): bool {
    value.hasLower &&
    (!existing.hasLower || cmp(existing.lower, value.lower) < 0 ||
     (cmp(existing.lower, value.lower) == 0 && !existing.lowerOpen && value.lowerOpen))
  }

  // Does existing reach strictly above value's upper bound?
  function RightCuts(existing: R, value: R, cmp: (int, int) -> int): bool {
    value.hasUpper &&
    (!existing.hasUpper || cmp(value.upper, existing.upper) < 0 ||
     (cmp(value.upper, existing.upper) == 0 && !existing.upperOpen && value.upperOpen))
  }

  // Go's subtract for one window range: what remains of existing after
  // removing value — itself when they do not overlap, nothing when value
  // encloses it, otherwise its left and right fragments (an empty
  // fragment is never stored).
  function StepPiece(existing: R, value: R, cmp: (int, int) -> int): seq<R> {
    if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) then
      [existing]
    else if Encloses(value, existing, cmp) then
      []
    else
      (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(LeftFragment(existing, value), cmp) then
         [LeftFragment(existing, value)]
       else
         []) +
      (if RightCuts(existing, value, cmp) && !RangeIsEmpty(RightFragment(existing, value), cmp) then
         [RightFragment(existing, value)]
       else
         [])
  }

  lemma LeftFragmentCuts(existing: R, value: R)
    requires value.hasLower
    ensures LowCut(LeftFragment(existing, value)) == LowCut(existing)
    ensures UppCut(LeftFragment(existing, value)) == LowCut(value)
  {
  }

  lemma RightFragmentCuts(existing: R, value: R)
    requires value.hasUpper
    ensures LowCut(RightFragment(existing, value)) == UppCut(value)
    ensures UppCut(RightFragment(existing, value)) == UppCut(existing)
  {
  }

  // The fragment flags are exact: existing reaches strictly below
  // value's lower bound (above its upper bound).
  lemma {:vcs_split_on_every_assert} LeftCutsIff(existing: R, value: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && value.hasLower
    ensures LeftCuts(existing, value, cmp) <==>
      CutLe(cmp, LowCut(existing), LowCut(value)) && !CutLe(cmp, LowCut(value), LowCut(existing))
  {
    if existing.hasLower {
      var o := cmp(existing.lower, value.lower);
      if o == 0 {
        assert cmp(value.lower, existing.lower) == 0;
      } else if o < 0 {
        assert cmp(value.lower, existing.lower) > 0;
      } else {
        assert cmp(value.lower, existing.lower) < 0;
      }
    }
  }

  lemma {:vcs_split_on_every_assert} RightCutsIff(existing: R, value: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && value.hasUpper
    ensures RightCuts(existing, value, cmp) <==>
      CutLe(cmp, UppCut(value), UppCut(existing)) && !CutLe(cmp, UppCut(existing), UppCut(value))
  {
    if existing.hasUpper {
      var o := cmp(value.upper, existing.upper);
      if o == 0 {
        assert cmp(existing.upper, value.upper) == 0;
      } else if o < 0 {
        assert cmp(existing.upper, value.upper) > 0;
      } else {
        assert cmp(existing.upper, value.upper) < 0;
      }
    }
  }

  // A valid range whose cuts cross is empty, and only then.
  lemma CutsCollapseIffEmpty(r: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && BoundOK(r, cmp)
    ensures CutLe(cmp, UppCut(r), LowCut(r)) <==> RangeIsEmpty(r, cmp)
  {
    if r.hasLower && r.hasUpper {
      assert LowCut(r) == At(r.lower, r.lowerOpen) && UppCut(r) == At(r.upper, !r.upperOpen);
      if cmp(r.lower, r.upper) == 0 {
        assert cmp(r.upper, r.lower) == 0;
      }
    }
  }

  // The pieces of one range hold exactly its points outside value.
  lemma {:vcs_split_on_every_assert} StepPiecePoints(existing: R, value: R, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp) && BoundOK(existing, cmp) && BoundOK(value, cmp)
    requires !RangeIsEmpty(existing, cmp)
    ensures Union(StepPiece(existing, value, cmp), cmp, v) <==>
            (RangeContains(existing, cmp, v) && !RangeContains(value, cmp, v))
  {
    var ps := StepPiece(existing, value, cmp);
    PointCuts(cmp, v);
    assert Union(ps, cmp, v) <==> (exists k :: 0 <= k < |ps| && RangeContains(ps[k], cmp, v));
    if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
      assert ps == [existing];
      if RangeContains(existing, cmp, v) && RangeContains(value, cmp, v) {
        SharedPointConnects(existing, value, cmp, v);
        assert IsConnected(existing, value, cmp);
        // Connected, so the intersection is empty — yet it would hold v.
        IntersectionSpec(existing, value, cmp);
        IsEmptyHasNoPoints(Intersection(existing, value, cmp), cmp);
        assert false;
      }
      assert ps[0] == existing;
    } else if Encloses(value, existing, cmp) {
      assert ps == [];
      EnclosesSpec(value, existing, cmp);
      if RangeContains(existing, cmp, v) {
        assert RangeContains(value, cmp, v);
      }
    } else {
      ConnectedCuts(existing, value, cmp);
      var left := LeftFragment(existing, value);
      var right := RightFragment(existing, value);
      assert ps == (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(left, cmp) then [left] else []) +
                 (if RightCuts(existing, value, cmp) && !RangeIsEmpty(right, cmp) then [right] else []);
      EnclosesSpec(value, existing, cmp);
      // Value is not everything: it has a lower or an upper bound, and
      // whatever bound existing has, value does not reach past it.
      assert value.hasLower || value.hasUpper by {
        if !value.hasLower && !value.hasUpper {
          assert CutLe(cmp, LowCut(value), LowCut(existing)) && CutLe(cmp, UppCut(existing), UppCut(value));
          assert false;
        }
      }
      if RangeContains(existing, cmp, v) && !RangeContains(value, cmp, v) {
        // Outside value, a point of existing is below value's lower bound
        // or above its upper bound.
        ContainsIsMember(existing, cmp, v);
        ContainsIsMember(value, cmp, v);
        CutGap(cmp, LowCut(value), v);
        CutGap(cmp, UppCut(value), v);
        if CutLe(cmp, At(v, true), LowCut(value)) {
          assert value.hasLower;
          LeftFragmentCuts(existing, value);
          LeftCutsIff(existing, value, cmp);
          CutLeTrans(cmp, LowCut(existing), At(v, false), At(v, true));
          CutLeTrans(cmp, LowCut(existing), At(v, true), LowCut(value));
          assert !CutLe(cmp, LowCut(value), LowCut(existing)) by {
            if CutLe(cmp, LowCut(value), LowCut(existing)) {
              CutLeTrans(cmp, At(v, true), LowCut(value), LowCut(existing));
              CutLeTrans(cmp, At(v, true), LowCut(existing), At(v, false));
              assert false;
            }
          }
          ContainsIsMember(left, cmp, v);
          MemberNotEmpty(left, cmp, v);
          assert ps[0] == left;
          assert RangeContains(left, cmp, v);
        } else {
          // Not below the lower bound, and outside value: above the upper.
          // Not below the lower bound, so at or after it.
          CutGap(cmp, LowCut(value), v);
          assert CutLe(cmp, LowCut(value), At(v, false));
          // Outside value: above its upper bound.
          CutGap(cmp, UppCut(value), v);
          assert CutLe(cmp, UppCut(value), At(v, false));
          assert value.hasUpper;
          RightFragmentCuts(existing, value);
          RightCutsIff(existing, value, cmp);
          CutLeTrans(cmp, UppCut(value), At(v, false), At(v, true));
          CutLeTrans(cmp, UppCut(value), At(v, true), UppCut(existing));
          assert !CutLe(cmp, UppCut(existing), UppCut(value)) by {
            if CutLe(cmp, UppCut(existing), UppCut(value)) {
              CutLeTrans(cmp, At(v, true), UppCut(existing), UppCut(value));
              CutLeTrans(cmp, At(v, true), UppCut(value), At(v, false));
              assert false;
            }
          }
          ContainsIsMember(right, cmp, v);
          MemberNotEmpty(right, cmp, v);
          assert ps[|ps| - 1] == right;
          assert RangeContains(right, cmp, v);
        }
      }
      forall k | 0 <= k < |ps|
        ensures RangeContains(ps[k], cmp, v) ==> RangeContains(existing, cmp, v) && !RangeContains(value, cmp, v)
      {
        if RangeContains(ps[k], cmp, v) {
          ContainsIsMember(ps[k], cmp, v);
          if ps[k] == left {
            // from existing's lower bound up to value's
            assert value.hasLower;
            LeftFragmentCuts(existing, value);
            assert CutLe(cmp, At(v, true), LowCut(value));
            assert !CutLe(cmp, LowCut(value), At(v, false)) by {
              if CutLe(cmp, LowCut(value), At(v, false)) {
                CutLeTrans(cmp, At(v, true), LowCut(value), At(v, false));
                assert false;
              }
            }
            CutLeTrans(cmp, At(v, true), LowCut(value), UppCut(existing));
          } else {
            // from value's upper bound up to existing's
            assert value.hasUpper;
            RightFragmentCuts(existing, value);
            assert CutLe(cmp, UppCut(value), At(v, false));
            CutLeTrans(cmp, LowCut(existing), UppCut(value), At(v, false));
            assert !CutLe(cmp, At(v, true), UppCut(value)) by {
              if CutLe(cmp, At(v, true), UppCut(value)) {
                CutLeTrans(cmp, At(v, true), UppCut(value), At(v, false));
                assert false;
              }
            }
          }
          ContainsIsMember(existing, cmp, v);
          ContainsIsMember(value, cmp, v);
        }
      }
    }
  }

  // ...and each piece lies inside its range.
  lemma {:vcs_split_on_every_assert} StepPieceEnclosed(existing: R, value: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && BoundOK(existing, cmp) && BoundOK(value, cmp)
    requires !RangeIsEmpty(existing, cmp) && !RangeIsEmpty(value, cmp)
    ensures forall k :: 0 <= k < |StepPiece(existing, value, cmp)| ==>
      CutLe(cmp, LowCut(existing), LowCut(StepPiece(existing, value, cmp)[k])) &&
      CutLe(cmp, UppCut(StepPiece(existing, value, cmp)[k]), UppCut(existing))
  {
    var ps := StepPiece(existing, value, cmp);
    CutLeRefl(cmp, LowCut(existing));
    CutLeRefl(cmp, UppCut(existing));
    if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
      assert ps == [existing];
    } else if Encloses(value, existing, cmp) {
      assert ps == [];
    } else {
      ConnectedCuts(existing, value, cmp);
      var left := LeftFragment(existing, value);
      var right := RightFragment(existing, value);
      assert ps == (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(left, cmp) then [left] else []) +
                 (if RightCuts(existing, value, cmp) && !RangeIsEmpty(right, cmp) then [right] else []);
      // Stored pieces
      if LeftCuts(existing, value, cmp) {
        assert value.hasLower;
        LeftFragmentCuts(existing, value);
        LeftCutsIff(existing, value, cmp);
        assert BoundOK(left, cmp);
      }
      if RightCuts(existing, value, cmp) {
        assert value.hasUpper;
        RightFragmentCuts(existing, value);
        RightCutsIff(existing, value, cmp);
        assert BoundOK(right, cmp);
      }
      forall k | 0 <= k < |ps|
        ensures BoundOK(ps[k], cmp) && !RangeIsEmpty(ps[k], cmp)
      {
      }
      // The pair (left, right), when both are kept
      if |ps| == 2 {
        assert value.hasLower && value.hasUpper;
        LeftFragmentCuts(existing, value);
        RightFragmentCuts(existing, value);
        assert ps[0] == left && ps[1] == right;
        assert CutLe(cmp, UppCut(left), LowCut(right));
        CutsCollapseIffEmpty(value, cmp);
        assert !CutLe(cmp, LowCut(right), UppCut(left)) by {
          if CutLe(cmp, LowCut(right), UppCut(left)) {
            assert CutLe(cmp, UppCut(value), LowCut(value));
            assert false;
          }
        }
      }
      // Enclosure
      forall k | 0 <= k < |ps|
        ensures CutLe(cmp, LowCut(existing), LowCut(ps[k])) && CutLe(cmp, UppCut(ps[k]), UppCut(existing))
      {
        if value.hasLower {
          LeftFragmentCuts(existing, value);
        }
        if value.hasUpper {
          RightFragmentCuts(existing, value);
        }
      }
    }
  }

  // A stored piece of a single range, restated for use by the window.
  // A single range's pieces are stored.
  lemma {:vcs_split_on_every_assert} StepPieceStored(existing: R, value: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && BoundOK(existing, cmp) && BoundOK(value, cmp)
    requires !RangeIsEmpty(existing, cmp) && !RangeIsEmpty(value, cmp)
    ensures Stored(StepPiece(existing, value, cmp), cmp)
  {
    var ps := StepPiece(existing, value, cmp);
    ConnectedCuts(existing, value, cmp);
    // The definition, by its three cases.
    if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
      assert ps == [existing];
    } else if Encloses(value, existing, cmp) {
      assert ps == [];
    } else {
      assert ps == (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(LeftFragment(existing, value), cmp) then
                      [LeftFragment(existing, value)]
                    else
                      []) +
                 (if RightCuts(existing, value, cmp) && !RangeIsEmpty(RightFragment(existing, value), cmp) then
                      [RightFragment(existing, value)]
                  else
                      []);
    }
    forall k | 0 <= k < |ps|
      ensures BoundOK(ps[k], cmp) && !RangeIsEmpty(ps[k], cmp)
    {
      if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
        assert ps == [existing];
      } else if Encloses(value, existing, cmp) {
        assert ps == [];
      } else {
        var left := LeftFragment(existing, value);
        var right := RightFragment(existing, value);
        assert ps == (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(left, cmp) then [left] else []) +
                   (if RightCuts(existing, value, cmp) && !RangeIsEmpty(right, cmp) then [right] else []);
        if ps[k] == left {
          assert value.hasLower;
          LeftFragmentCuts(existing, value);
          LeftCutsIff(existing, value, cmp);
          assert BoundOK(left, cmp);
        } else {
          assert value.hasUpper;
          RightFragmentCuts(existing, value);
          RightCutsIff(existing, value, cmp);
          assert BoundOK(right, cmp);
        }
      }
    }
    forall t | 0 <= t < |ps| - 1
      ensures CutLe(cmp, UppCut(ps[t]), LowCut(ps[t + 1])) && !CutLe(cmp, LowCut(ps[t + 1]), UppCut(ps[t]))
    {
      if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
        assert ps == [existing];
      } else if Encloses(value, existing, cmp) {
        assert ps == [];
      } else {
        var left := LeftFragment(existing, value);
        var right := RightFragment(existing, value);
        assert ps == (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(left, cmp) then [left] else []) +
                   (if RightCuts(existing, value, cmp) && !RangeIsEmpty(right, cmp) then [right] else []);
        assert value.hasLower && value.hasUpper;
        LeftFragmentCuts(existing, value);
        RightFragmentCuts(existing, value);
        assert ps[0] == left && ps[1] == right;
        assert CutLe(cmp, UppCut(left), LowCut(right));
        CutsCollapseIffEmpty(value, cmp);
        assert !CutLe(cmp, LowCut(right), UppCut(left)) by {
          if CutLe(cmp, LowCut(right), UppCut(left)) {
            assert CutLe(cmp, UppCut(value), LowCut(value));
            assert false;
          }
        }
      }
    }
    assert forall k :: 0 <= k < |ps| ==> BoundOK(ps[k], cmp) && !RangeIsEmpty(ps[k], cmp);
    assert forall k :: 0 <= k < |ps| - 1 ==>
      CutLe(cmp, UppCut(ps[k]), LowCut(ps[k + 1])) && !CutLe(cmp, LowCut(ps[k + 1]), UppCut(ps[k]));
    StoredIntro(true, ps, cmp);
  }

  // One range leaves at most two pieces.
  lemma StepPieceLen(existing: R, value: R, cmp: (int, int) -> int)
    ensures |StepPiece(existing, value, cmp)| <= 2
  {
    var ps := StepPiece(existing, value, cmp);
    if !IsConnected(existing, value, cmp) {
      assert ps == [existing];
    } else if RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
      assert ps == [existing];
    } else if Encloses(value, existing, cmp) {
      assert ps == [];
    } else {
      assert ps == (if LeftCuts(existing, value, cmp) && !RangeIsEmpty(LeftFragment(existing, value), cmp) then
                      [LeftFragment(existing, value)]
                    else
                      []) +
                 (if RightCuts(existing, value, cmp) && !RangeIsEmpty(RightFragment(existing, value), cmp) then
                      [RightFragment(existing, value)]
                  else
                      []);
    }
  }

  // A point of one of two blocks is a point of their concatenation.
  lemma {:vcs_split_on_every_assert} UnionSplit(a: seq<R>, b: seq<R>, cmp: (int, int) -> int, v: int)
    ensures Union(a + b, cmp, v) <==> (Union(a, cmp, v) || Union(b, cmp, v))
  {
    if Union(a + b, cmp, v) {
      var k: int :| 0 <= k < |a + b| && RangeContains((a + b)[k], cmp, v);
      assert |a + b| == |a| + |b|;
      if k < |a| {
        assert (a + b)[k] == a[k];
        assert Union(a, cmp, v);
      } else {
        assert (a + b)[k] == b[k - |a|];
        assert Union(b, cmp, v);
      }
    }
    if Union(a, cmp, v) {
      var k: int :| 0 <= k < |a| && RangeContains(a[k], cmp, v);
      assert |a + b| == |a| + |b|;
      assert (a + b)[k] == a[k];
      assert Union(a + b, cmp, v);
    }
    if Union(b, cmp, v) {
      var k: int :| 0 <= k < |b| && RangeContains(b[k], cmp, v);
      assert |a + b| == |a| + |b|;
      assert (a + b)[|a| + k] == b[k];
      assert Union(a + b, cmp, v);
    }
  }

  // What remains of rs[lo..i) after subtracting value.
  ghost function {:opaque} Pieces(rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int): seq<R>
    requires 0 <= lo <= i <= |rs|
    decreases i - lo
  {
    if i == lo then [] else Pieces(rs, value, cmp, lo, i - 1) + StepPiece(rs[i - 1], value, cmp)
  }

  lemma PiecesEmpty(rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int)
    requires 0 <= lo <= |rs|
    ensures Pieces(rs, value, cmp, lo, lo) == []
  {
    reveal Pieces();
  }

  // The empty window: no pieces, no owners.
  lemma OwnersEmpty(rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int)
    requires 0 <= lo <= |rs|
    ensures Pieces(rs, value, cmp, lo, lo) == []
    ensures FirstOwner(rs, value, cmp, lo, lo) == -1 && LastOwner(rs, value, cmp, lo, lo) == -1
  {
    PiecesEmpty(rs, value, cmp, lo);
    reveal FirstOwner();
    reveal LastOwner();
  }

  lemma PiecesUnfold(rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires 0 <= lo <= i < |rs|
    ensures Pieces(rs, value, cmp, lo, i + 1) == Pieces(rs, value, cmp, lo, i) + StepPiece(rs[i], value, cmp)
  {
    reveal Pieces();
  }

  // x lies inside y as far as their cuts go.
  ghost predicate Inside(x: R, y: R, cmp: (int, int) -> int) {
    CutLe(cmp, LowCut(y), LowCut(x)) && CutLe(cmp, UppCut(x), UppCut(y))
  }

  // The window range the first (the last) piece of rs[lo..i) came from;
  // -1 when there are no pieces.
  ghost function {:opaque} FirstOwner(rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int): int
    requires 0 <= lo <= i <= |rs|
    decreases i - lo
  {
    if i == lo then
      -1
    else if FirstOwner(rs, value, cmp, lo, i - 1) >= 0 then
      FirstOwner(rs, value, cmp, lo, i - 1)
    else if |StepPiece(rs[i - 1], value, cmp)| > 0 then
      i - 1
    else
      -1
  }

  ghost function {:opaque} LastOwner(rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int): int
    requires 0 <= lo <= i <= |rs|
    decreases i - lo
  {
    if i == lo then
      -1
    else if |StepPiece(rs[i - 1], value, cmp)| > 0 then
      i - 1
    else
      LastOwner(rs, value, cmp, lo, i - 1)
  }

  // The pieces of a window are stored, at most two per range; the first
  // and the last of them lie inside the window range they came from.
  lemma {:vcs_split_on_every_assert} PiecesStored(strict: bool, rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= i <= |rs|
    ensures |Pieces(rs, value, cmp, lo, i)| <= 2 * (i - lo)
    ensures StoredG(strict, Pieces(rs, value, cmp, lo, i), cmp)
    ensures FirstOwner(rs, value, cmp, lo, i) >= 0 <==> |Pieces(rs, value, cmp, lo, i)| > 0
    ensures LastOwner(rs, value, cmp, lo, i) >= 0 <==> |Pieces(rs, value, cmp, lo, i)| > 0
    ensures FirstOwner(rs, value, cmp, lo, i) >= 0 ==>
      lo <= FirstOwner(rs, value, cmp, lo, i) < i &&
      Inside(Pieces(rs, value, cmp, lo, i)[0], rs[FirstOwner(rs, value, cmp, lo, i)], cmp)
    ensures LastOwner(rs, value, cmp, lo, i) >= 0 ==>
      lo <= LastOwner(rs, value, cmp, lo, i) < i &&
      Inside(Pieces(rs, value, cmp, lo, i)[|Pieces(rs, value, cmp, lo, i)| - 1],
             rs[LastOwner(rs, value, cmp, lo, i)], cmp)
    decreases i - lo
  {
    OwnersEmpty(rs, value, cmp, lo);
    // The empty window: nothing is stored.
    StoredIntro(strict, Pieces(rs, value, cmp, lo, lo), cmp);
    if i > lo {
      PiecesStored(strict, rs, value, cmp, lo, i - 1);
      PiecesUnfold(rs, value, cmp, lo, i - 1);
      StoredAt(strict, rs, cmp, i - 1);
      StepPieceStored(rs[i - 1], value, cmp);
      StoredGWeaken(strict, StepPiece(rs[i - 1], value, cmp), cmp);
      StepPieceEnclosed(rs[i - 1], value, cmp);
      StepPieceLen(rs[i - 1], value, cmp);
      var p0 := Pieces(rs, value, cmp, lo, i - 1);
      var one := StepPiece(rs[i - 1], value, cmp);
      var p1 := Pieces(rs, value, cmp, lo, i);
      var f0 := FirstOwner(rs, value, cmp, lo, i - 1);
      var l0 := LastOwner(rs, value, cmp, lo, i - 1);
      assert p1 == p0 + one;
      assert |p1| == |p0| + |one|;
      assert |Pieces(rs, value, cmp, lo, i - 1)| <= 2 * (i - 1 - lo);
      // The owners, by their definitions' three (two) cases.
      assert |p0| >= 0 && |one| >= 0;
      assert FirstOwner(rs, value, cmp, lo, i) ==
        (if f0 >= 0 then f0 else if |one| > 0 then i - 1 else -1) by {
        reveal FirstOwner();
      }
      assert LastOwner(rs, value, cmp, lo, i) ==
        (if |one| > 0 then i - 1 else l0) by {
        reveal LastOwner();
      }
      if |p0| > 0 && |one| > 0 {
        // The seam: the last piece so far lies inside a range before
        // rs[i - 1], and the first new one inside it.
        EnclosedKeepOrder(strict, rs, cmp, l0, i - 1, p0[|p0| - 1], one[0]);
      }
      StoredConcat(strict, p0, one, cmp);
      // The first piece: the earlier first, or the new range's.
      if f0 >= 0 {
        assert p1[0] == p0[0];
        assert Inside(p1[0], rs[f0], cmp);
      } else if |one| > 0 {
        assert p1[0] == one[0];
        StepPieceEnclosed(rs[i - 1], value, cmp);
        assert CutLe(cmp, LowCut(rs[i - 1]), LowCut(p1[0])) && CutLe(cmp, UppCut(p1[0]), UppCut(rs[i - 1]));
      }
      // The last piece: the new range's, or the earlier last.
      if |one| > 0 {
        assert p1[|p1| - 1] == one[|one| - 1];
        StepPieceEnclosed(rs[i - 1], value, cmp);
        assert CutLe(cmp, LowCut(rs[i - 1]), LowCut(p1[|p1| - 1])) &&
               CutLe(cmp, UppCut(p1[|p1| - 1]), UppCut(rs[i - 1]));
      } else if |p0| > 0 {
        assert p1[|p1| - 1] == p0[|p0| - 1];
        assert Inside(p1[|p1| - 1], rs[l0], cmp);
      }
    }
  }

  // The pieces of a window hold exactly the window's points outside value.
  lemma {:vcs_split_on_every_assert} PiecesPoints(strict: bool, rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= i <= |rs|
    ensures forall v :: Union(Pieces(rs, value, cmp, lo, i), cmp, v) <==>
            (exists j :: lo <= j < i && RangeContains(rs[j], cmp, v)) && !RangeContains(value, cmp, v)
    decreases i - lo
  {
    PiecesEmpty(rs, value, cmp, lo);
    if i > lo {
      PiecesPoints(strict, rs, value, cmp, lo, i - 1);
      PiecesUnfold(rs, value, cmp, lo, i - 1);
      StoredAt(strict, rs, cmp, i - 1);
      forall v
        ensures Union(Pieces(rs, value, cmp, lo, i), cmp, v) <==>
                (exists j :: lo <= j < i && RangeContains(rs[j], cmp, v)) && !RangeContains(value, cmp, v)
      {
        var p0 := Pieces(rs, value, cmp, lo, i - 1);
        var one := StepPiece(rs[i - 1], value, cmp);
        assert Pieces(rs, value, cmp, lo, i) == p0 + one;
        UnionSplit(p0, one, cmp, v);
        StepPiecePoints(rs[i - 1], value, cmp, v);
      }
    }
  }

  // Replacing rs[lo..hi] by one valid, non-empty range joined to both
  // neighbours with strict seams keeps the sequence stored.
  lemma {:vcs_split_on_every_assert} SpliceOne(rs: seq<R>, cmp: (int, int) -> int, lo: int, hi: int, m: R)
    requires IsTotalOrder(cmp) && Stored(rs, cmp) && BoundOK(m, cmp) && !RangeIsEmpty(m, cmp)
    requires 0 <= lo <= hi <= |rs|
    requires lo > 0 ==> CutLe(cmp, UppCut(rs[lo - 1]), LowCut(m)) && !CutLe(cmp, LowCut(m), UppCut(rs[lo - 1]))
    requires hi < |rs| ==> CutLe(cmp, UppCut(m), LowCut(rs[hi])) && !CutLe(cmp, LowCut(rs[hi]), UppCut(m))
    ensures Stored(rs[..lo] + [m] + rs[hi..], cmp)
  {
    StoredIntro(true, [m], cmp);
    SpliceStored(true, rs, cmp, lo, hi, [m]);
  }

  // -------------------------------------------------------------------------
  // 6. The operations
  // -------------------------------------------------------------------------

  // Go's Add: the run of stored ranges connected to value is replaced by
  // the hull of value and the run.  The hull is folded range by range, as
  // in Go; every stored range of the run is connected to the hull so far,
  // so each fold is a union of points and keeps the hull non-empty.
  method {:vcs_split_on_every_assert} Add(rs: seq<R>, cmp: (int, int) -> int, value: R) returns (res: seq<R>)
    requires IsTotalOrder(cmp) && Stored(rs, cmp)
    requires BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    ensures Stored(res, cmp)
    ensures forall v :: Union(res, cmp, v) <==> Union(rs, cmp, v) || RangeContains(value, cmp, v)
  {
    var lo, hi := ConnectedWindow(true, rs, cmp, value);
    var merged := value;
    var idx := lo;
    ghost var lowerFrom := -1;
    ghost var upperFrom := -1;
    while idx < hi
      invariant lo <= idx <= hi
      invariant BoundOK(merged, cmp) && !RangeIsEmpty(merged, cmp)
      invariant CutLe(cmp, LowCut(merged), LowCut(value)) && CutLe(cmp, UppCut(value), UppCut(merged))
      invariant CutLe(cmp, LowCut(value), UppCut(merged)) && CutLe(cmp, LowCut(merged), UppCut(value))
      invariant forall i :: lo <= i < idx ==>
        CutLe(cmp, LowCut(merged), LowCut(rs[i])) && CutLe(cmp, UppCut(rs[i]), UppCut(merged))
      invariant lowerFrom == -1 || lo <= lowerFrom < idx
      invariant lowerFrom == -1 ==> LowCut(merged) == LowCut(value)
      invariant lowerFrom != -1 ==> LowCut(merged) == LowCut(rs[lowerFrom])
      invariant upperFrom == -1 || lo <= upperFrom < idx
      invariant upperFrom == -1 ==> UppCut(merged) == UppCut(value)
      invariant upperFrom != -1 ==> UppCut(merged) == UppCut(rs[upperFrom])
      invariant forall v :: RangeContains(merged, cmp, v) <==>
                 RangeContains(value, cmp, v) || (exists i :: lo <= i < idx && RangeContains(rs[i], cmp, v))
      decreases hi - idx
    {
      StoredAt(true, rs, cmp, idx);
      CutLeTrans(cmp, LowCut(merged), LowCut(value), UppCut(rs[idx]));
      CutLeTrans(cmp, LowCut(rs[idx]), UppCut(value), UppCut(merged));
      ConnectedCuts(merged, rs[idx], cmp);
      SpanNonEmpty(merged, rs[idx], cmp);
      SpanSpec(merged, rs[idx], cmp);
      JoinSpec(merged, rs[idx], cmp);
      JoinLowerEither(merged, rs[idx], cmp);
      JoinUpperEither(merged, rs[idx], cmp);
      var next := Span(merged, rs[idx], cmp);
      CutLeTrans(cmp, LowCut(next), LowCut(merged), LowCut(value));
      CutLeTrans(cmp, UppCut(value), UppCut(merged), UppCut(next));
      CutLeTrans(cmp, LowCut(value), UppCut(value), UppCut(next));
      forall i | lo <= i < idx + 1
        ensures CutLe(cmp, LowCut(next), LowCut(rs[i])) && CutLe(cmp, UppCut(rs[i]), UppCut(next))
      {
        if i < idx {
          CutLeTrans(cmp, LowCut(next), LowCut(merged), LowCut(rs[i]));
          CutLeTrans(cmp, UppCut(rs[i]), UppCut(merged), UppCut(next));
        }
      }
      forall v
        ensures RangeContains(next, cmp, v) <==>
               RangeContains(value, cmp, v) || (exists i :: lo <= i < idx + 1 && RangeContains(rs[i], cmp, v))
      {
        SpanUnion(merged, rs[idx], cmp, v);
      }
      var beforeLower := LowCut(merged);
      var beforeUpper := UppCut(merged);
      if LowCut(next) == beforeLower {
        // the hull keeps its lower cut
      } else {
        lowerFrom := idx;
      }
      if UppCut(next) == beforeUpper {
      } else {
        upperFrom := idx;
      }
      merged := next;
      idx := idx + 1;
    }
    // The seams: the hull follows the range before the window strictly
    // and precedes the one after it strictly.
    if lo > 0 {
      if lowerFrom == -1 {
        CutLeTotal(cmp, LowCut(value), UppCut(rs[lo - 1]));
      } else {
        StoredCuts(true, rs, cmp, lo - 1, lowerFrom);
      }
      assert CutLe(cmp, UppCut(rs[lo - 1]), LowCut(merged)) && !CutLe(cmp, LowCut(merged), UppCut(rs[lo - 1]));
    }
    if hi < |rs| {
      if upperFrom == -1 {
        CutLeTotal(cmp, LowCut(rs[hi]), UppCut(value));
      } else {
        StoredCuts(true, rs, cmp, upperFrom, hi);
      }
      assert CutLe(cmp, UppCut(merged), LowCut(rs[hi])) && !CutLe(cmp, LowCut(rs[hi]), UppCut(merged));
    }
    SpliceOne(rs, cmp, lo, hi, merged);
    res := rs[..lo] + [merged] + rs[hi..];
    forall v
      ensures Union(res, cmp, v) <==> Union(rs, cmp, v) || RangeContains(value, cmp, v)
    {
      AddPoints(rs, cmp, lo, hi, merged, value, v);
    }
  }

  // A stored range holding a point lies before, inside, or after a window.
  lemma {:vcs_split_on_every_assert} SplitIndexContains(rs: seq<R>, cmp: (int, int) -> int, v: int, lo: int, hi: int)
    requires 0 <= lo <= hi <= |rs|
    ensures Union(rs, cmp, v) <==>
      ((exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v)) ||
       (exists j :: lo <= j < hi && RangeContains(rs[j], cmp, v)) ||
       (exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v)))
  {
    if Union(rs, cmp, v) {
      var j: int :| 0 <= j < |rs| && RangeContains(rs[j], cmp, v);
      if j < lo {
        assert exists j2 :: 0 <= j2 < lo && RangeContains(rs[j2], cmp, v);
      } else if j < hi {
        assert exists j2 :: lo <= j2 < hi && RangeContains(rs[j2], cmp, v);
      } else {
        assert exists j2 :: hi <= j2 < |rs| && RangeContains(rs[j2], cmp, v);
      }
    }
    if exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v) {
      var j: int :| 0 <= j < lo && RangeContains(rs[j], cmp, v);
      assert Union(rs, cmp, v);
    }
    if exists j :: lo <= j < hi && RangeContains(rs[j], cmp, v) {
      var j: int :| lo <= j < hi && RangeContains(rs[j], cmp, v);
      assert Union(rs, cmp, v);
    }
    if exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v) {
      var j: int :| hi <= j < |rs| && RangeContains(rs[j], cmp, v);
      assert Union(rs, cmp, v);
    }
  }

  // The points of a splice: the kept stretches, the block, in between.
  lemma {:vcs_split_on_every_assert} SplicePointsOne(rs: seq<R>, cmp: (int, int) -> int, lo: int, hi: int, m: R, v: int)
    requires 0 <= lo <= hi <= |rs|
    ensures Union(rs[..lo] + [m] + rs[hi..], cmp, v) <==>
      ((exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v)) || RangeContains(m, cmp, v) ||
       (exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v)))
  {
    var res := rs[..lo] + [m] + rs[hi..];
    assert |res| == lo + 1 + (|rs| - hi);
    assert Union(res, cmp, v) <==> (exists k :: 0 <= k < |res| && RangeContains(res[k], cmp, v));
    if exists k :: 0 <= k < |res| && RangeContains(res[k], cmp, v) {
      var k: int :| 0 <= k < |res| && RangeContains(res[k], cmp, v);
      if k < lo {
        assert res[k] == rs[k];
      } else if k == lo {
        assert res[k] == m;
      } else {
        assert res[k] == rs[hi + (k - lo - 1)];
      }
    }
    if exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v) {
      var j: int :| 0 <= j < lo && RangeContains(rs[j], cmp, v);
      assert res[j] == rs[j];
    }
    if RangeContains(m, cmp, v) {
      assert res[lo] == m;
    }
    if exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v) {
      var j: int :| hi <= j < |rs| && RangeContains(rs[j], cmp, v);
      assert res[lo + 1 + (j - hi)] == rs[j];
    }
  }

  lemma {:vcs_split_on_every_assert} SplicePointsMid(rs: seq<R>, cmp: (int, int) -> int, lo: int, hi: int, mid: seq<R>, v: int)
    requires 0 <= lo <= hi <= |rs|
    ensures Union(rs[..lo] + mid + rs[hi..], cmp, v) <==>
      ((exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v)) ||
       Union(mid, cmp, v) ||
       (exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v)))
  {
    var res := rs[..lo] + mid + rs[hi..];
    assert res == rs[..lo] + (mid + rs[hi..]);
    assert |res| == lo + |mid| + (|rs| - hi);
    assert Union(res, cmp, v) <==> (exists k :: 0 <= k < |res| && RangeContains(res[k], cmp, v));
    assert Union(mid, cmp, v) <==> (exists k :: 0 <= k < |mid| && RangeContains(mid[k], cmp, v));
    if exists k :: 0 <= k < |res| && RangeContains(res[k], cmp, v) {
      var k: int :| 0 <= k < |res| && RangeContains(res[k], cmp, v);
      if k < lo {
        assert res[k] == rs[k];
      } else if k < lo + |mid| {
        assert res[k] == mid[k - lo];
      } else {
        assert res[k] == rs[hi + (k - lo - |mid|)];
      }
    }
    if exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v) {
      var j: int :| 0 <= j < lo && RangeContains(rs[j], cmp, v);
      assert res[j] == rs[j];
    }
    if exists k :: 0 <= k < |mid| && RangeContains(mid[k], cmp, v) {
      var k: int :| 0 <= k < |mid| && RangeContains(mid[k], cmp, v);
      assert res[lo + k] == mid[k];
    }
    if exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v) {
      var j: int :| hi <= j < |rs| && RangeContains(rs[j], cmp, v);
      assert res[lo + |mid| + (j - hi)] == rs[j];
    }
  }

  // The point set of Add's result: the hull contributes exactly value's
  // points and the window's, so splicing it in adds exactly value.
  lemma {:vcs_split_on_every_assert} AddPoints(rs: seq<R>, cmp: (int, int) -> int, lo: int, hi: int, merged: R, value: R, v: int)
    requires 0 <= lo <= hi <= |rs|
    requires RangeContains(merged, cmp, v) <==>
            (RangeContains(value, cmp, v) || (exists j :: lo <= j < hi && RangeContains(rs[j], cmp, v)))
    ensures Union(rs[..lo] + [merged] + rs[hi..], cmp, v) <==>
            (Union(rs, cmp, v) || RangeContains(value, cmp, v))
  {
    SplicePointsOne(rs, cmp, lo, hi, merged, v);
    SplitIndexContains(rs, cmp, v, lo, hi);
  }


  // The point set of Remove's result: the pieces contribute exactly the
  // window's points outside value, and no range outside the window
  // shares a point with value.
  lemma {:vcs_split_on_every_assert} RemovePoints(rs: seq<R>, cmp: (int, int) -> int, lo: int, hi: int, pieces: seq<R>, value: R, v: int)
    requires IsTotalOrder(cmp) && 0 <= lo <= hi <= |rs|
    requires Union(pieces, cmp, v) <==>
            ((exists j :: lo <= j < hi && RangeContains(rs[j], cmp, v)) && !RangeContains(value, cmp, v))
    requires forall j :: 0 <= j < lo ==> !IsConnected(value, rs[j], cmp)
    requires forall j :: hi <= j < |rs| ==> !IsConnected(value, rs[j], cmp)
    ensures Union(rs[..lo] + pieces + rs[hi..], cmp, v) <==> Union(rs, cmp, v) && !RangeContains(value, cmp, v)
  {
    SplicePointsMid(rs, cmp, lo, hi, pieces, v);
    SplitIndexContains(rs, cmp, v, lo, hi);
    var inA := exists j :: 0 <= j < lo && RangeContains(rs[j], cmp, v);
    var inS := exists j :: hi <= j < |rs| && RangeContains(rs[j], cmp, v);
    var inV := RangeContains(value, cmp, v);
    // A stored range outside the window shares no point with value.
    if inA && inV {
      var j: int :| 0 <= j < lo && RangeContains(rs[j], cmp, v);
      SharedPointConnects(rs[j], value, cmp, v);
      ConnectedCuts(rs[j], value, cmp);
      assert false;
    }
    if inS && inV {
      var j: int :| hi <= j < |rs| && RangeContains(rs[j], cmp, v);
      SharedPointConnects(rs[j], value, cmp, v);
      ConnectedCuts(rs[j], value, cmp);
      assert false;
    }
  }

  // Go's Remove: the window is replaced by what remains of each of its
  // ranges after subtracting value.  Each range keeps itself when it does
  // not overlap value, nothing when value encloses it, and otherwise its
  // exact left and right fragments; empty fragments are never stored.
  // (Proved for either invariant; range_set's own is the strict one.)
  method {:vcs_split_on_every_assert} RemoveG(strict: bool, rs: seq<R>, cmp: (int, int) -> int, value: R) returns (res: seq<R>)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp)
    requires BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    ensures StoredG(strict, res, cmp)
    ensures forall v :: Union(res, cmp, v) <==> Union(rs, cmp, v) && !RangeContains(value, cmp, v)
  {
    var lo, hi := ConnectedWindow(strict, rs, cmp, value);
    var pieces: seq<R> := [];
    var idx := lo;
    PiecesEmpty(rs, value, cmp, lo);
    while idx < hi
      invariant lo <= idx <= hi
      invariant pieces == Pieces(rs, value, cmp, lo, idx)
      decreases hi - idx
    {
      PiecesUnfold(rs, value, cmp, lo, idx);
      var one := StepPiece(rs[idx], value, cmp);
      var j := 0;
      while j < |one|
        invariant 0 <= j <= |one|
        invariant pieces == Pieces(rs, value, cmp, lo, idx) + one[..j]
        decreases |one| - j
      {
        pieces := pieces + [one[j]];
        j := j + 1;
      }
      idx := idx + 1;
    }
    PiecesStored(strict, rs, value, cmp, lo, hi);
    PiecesPoints(strict, rs, value, cmp, lo, hi);
    // The seams: the first piece lies inside a window range, so it
    // follows the range before the window strictly; the last piece lies
    // inside a window range too, so it precedes the range after it.
    PiecesStored(strict, rs, value, cmp, lo, hi);
    PiecesPoints(strict, rs, value, cmp, lo, hi);
    if lo > 0 && |pieces| > 0 {
      var f := FirstOwner(rs, value, cmp, lo, hi);
      CutLeRefl(cmp, LowCut(rs[lo - 1]));
      CutLeRefl(cmp, UppCut(rs[lo - 1]));
      EnclosedKeepOrder(strict, rs, cmp, lo - 1, f, rs[lo - 1], pieces[0]);
    }
    if hi < |rs| && |pieces| > 0 {
      var l := LastOwner(rs, value, cmp, lo, hi);
      CutLeRefl(cmp, LowCut(rs[hi]));
      CutLeRefl(cmp, UppCut(rs[hi]));
      EnclosedKeepOrder(strict, rs, cmp, l, hi, pieces[|pieces| - 1], rs[hi]);
    }
    if lo > 0 && hi < |rs| && |pieces| == 0 {
      if lo < hi {
        StoredCuts(strict, rs, cmp, lo - 1, hi);
      } else {
        StoredAdj(strict, rs, cmp, lo - 1);
      }
    }
    SpliceStored(strict, rs, cmp, lo, hi, pieces);
    res := rs[..lo] + pieces + rs[hi..];
    // Nothing outside the window is connected to value.
    forall j | 0 <= j < |rs| && (j < lo || hi <= j)
      ensures !IsConnected(value, rs[j], cmp)
    {
      ConnectedCuts(value, rs[j], cmp);
    }
    forall v
      ensures Union(res, cmp, v) <==> Union(rs, cmp, v) && !RangeContains(value, cmp, v)
    {
      RemovePoints(rs, cmp, lo, hi, pieces, value, v);
    }
  }

  // -------------------------------------------------------------------------
  // 7. Lookups
  // -------------------------------------------------------------------------

  // Go's loop test in RangeContaining: the range's upper bound lies
  // strictly before v — exactly when the cut just after v is not at or
  // before the range's upper cut.
  lemma ReachCuts(r: R, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp)
    ensures (r.hasUpper && (cmp(r.upper, v) < 0 || (cmp(r.upper, v) == 0 && r.upperOpen))) <==>
      !CutLe(cmp, At(v, true), UppCut(r))
  {
    if r.hasUpper {
      if cmp(r.upper, v) < 0 {
        assert cmp(v, r.upper) > 0;
      } else if cmp(r.upper, v) > 0 {
        assert cmp(v, r.upper) < 0;
      } else {
        assert cmp(v, r.upper) == 0;
      }
    }
  }

  // Go's RangeContaining: the only stored range that can hold v is the
  // first whose upper bound reaches it.
  // (Proved for either invariant.)
  method {:vcs_split_on_every_assert} RangeContainingG(strict: bool, rs: seq<R>, cmp: (int, int) -> int, v: int) returns (r: R, found: bool)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp)
    ensures found <==> exists i :: 0 <= i < |rs| && RangeContains(rs[i], cmp, v)
    ensures found ==> exists i :: 0 <= i < |rs| && r == rs[i] && RangeContains(rs[i], cmp, v)
    ensures !found ==> r == R(0, 0, false, false, false, false)
  {
    var gt := R(v, 0, true, false, true, false);
    assert LowCut(gt) == At(v, true);
    var lo := 0;
    var hi := |rs|;
    while lo < hi
      invariant 0 <= lo <= hi <= |rs|
      invariant forall i :: 0 <= i < lo ==> !CutLe(cmp, At(v, true), UppCut(rs[i]))
      invariant forall i :: hi <= i < |rs| ==> CutLe(cmp, At(v, true), UppCut(rs[i]))
      decreases hi - lo
    {
      var middle := (lo + hi) / 2;
      ReachCuts(rs[middle], cmp, v);
      var rr := rs[middle];
      var has := rr.hasUpper;
      var order := 0;
      if has {
        order := cmp(rr.upper, v);
      }
      if has && (order < 0 || (order == 0 && rr.upperOpen)) {
        forall i | lo <= i < middle
          ensures !CutLe(cmp, At(v, true), UppCut(rs[i]))
        {
          ValueReachesBackward(strict, rs, cmp, gt, i, middle);
        }
        lo := middle + 1;
      } else {
        forall i | middle < i < hi
          ensures CutLe(cmp, At(v, true), UppCut(rs[i]))
        {
          ValueReachesForward(strict, rs, cmp, gt, middle, i);
        }
        hi := middle;
      }
    }
    found := lo < |rs| && RangeContains(rs[lo], cmp, v);
    if found {
      r := rs[lo];
      assert exists i :: 0 <= i < |rs| && r == rs[i] && RangeContains(rs[i], cmp, v);
    } else {
      r := R(0, 0, false, false, false, false);
      if exists i :: 0 <= i < |rs| && RangeContains(rs[i], cmp, v) {
        var i: int :| 0 <= i < |rs| && RangeContains(rs[i], cmp, v);
        // The only candidate is lo: an earlier range ends short of v, and
        // a later one starts after the cut just before v.
        PointCuts(cmp, v);
        ContainsIsMember(rs[i], cmp, v);
        CutLeTrans(cmp, At(v, false), At(v, true), UppCut(rs[i]));
        assert lo <= i by {
          if i < lo {
            assert !CutLe(cmp, At(v, true), UppCut(rs[i]));
          }
        }
        if lo < i {
          StoredCuts(strict, rs, cmp, lo, i);
          CutLeTrans(cmp, At(v, true), UppCut(rs[lo]), LowCut(rs[i]));
          CutLeTrans(cmp, At(v, true), LowCut(rs[i]), At(v, false));
          assert false;
        }
        assert false;
      }
    }
  }

  // range_set's own Remove: under its strict invariant.
  method Remove(rs: seq<R>, cmp: (int, int) -> int, value: R) returns (res: seq<R>)
    requires IsTotalOrder(cmp) && Stored(rs, cmp)
    requires BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    ensures Stored(res, cmp)
    ensures forall v :: Union(res, cmp, v) <==> Union(rs, cmp, v) && !RangeContains(value, cmp, v)
  {
    res := RemoveG(true, rs, cmp, value);
  }

  // range_set's own RangeContaining.
  method RangeContaining(rs: seq<R>, cmp: (int, int) -> int, v: int) returns (r: R, found: bool)
    requires IsTotalOrder(cmp) && Stored(rs, cmp)
    ensures found <==> exists i :: 0 <= i < |rs| && RangeContains(rs[i], cmp, v)
    ensures found ==> exists i :: 0 <= i < |rs| && r == rs[i] && RangeContains(rs[i], cmp, v)
    ensures !found ==> r == R(0, 0, false, false, false, false)
  {
    r, found := RangeContainingG(true, rs, cmp, v);
  }

  // Go's Encloses: an empty operand is always enclosed; otherwise the only
  // candidate is the first range whose upper bound reaches the operand's
  // lower bound.
  // (The operand is a valid range, as every range from the package's
  // constructors is; for a reversed one the bounds alone could "enclose"
  // it while it lies past the candidate's upper bound.)
  method {:vcs_split_on_every_assert} EnclosesAny(rs: seq<R>, cmp: (int, int) -> int, value: R) returns (yes: bool)
    requires IsTotalOrder(cmp) && Stored(rs, cmp) && BoundOK(value, cmp)
    ensures yes <==> RangeIsEmpty(value, cmp) || (exists i :: 0 <= i < |rs| && Encloses(rs[i], value, cmp))
  {
    if RangeIsEmpty(value, cmp) {
      yes := true;
      return;
    }
    var lo := 0;
    var hi := |rs|;
    while lo < hi
      invariant 0 <= lo <= hi <= |rs|
      invariant forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(rs[i]))
      invariant forall i :: hi <= i < |rs| ==> CutLe(cmp, LowCut(value), UppCut(rs[i]))
      decreases hi - lo
    {
      var middle := (lo + hi) / 2;
      LowerAfterUpperCuts(cmp, value, rs[middle]);
      if LowerAfterUpper(cmp, value, rs[middle]) > 0 {
        forall i | lo <= i < middle
          ensures !CutLe(cmp, LowCut(value), UppCut(rs[i]))
        {
          ValueReachesBackward(true, rs, cmp, value, i, middle);
        }
        lo := middle + 1;
      } else {
        forall i | middle < i < hi
          ensures CutLe(cmp, LowCut(value), UppCut(rs[i]))
        {
          ValueReachesForward(true, rs, cmp, value, middle, i);
        }
        hi := middle;
      }
    }
    yes := lo < |rs| && Encloses(rs[lo], value, cmp);
    if exists i :: 0 <= i < |rs| && Encloses(rs[i], value, cmp) {
      var i: int :| 0 <= i < |rs| && Encloses(rs[i], value, cmp);
      EnclosesSpec(rs[i], value, cmp);
      StoredAt(true, rs, cmp, i);
      CutLeTrans(cmp, LowCut(value), LowCut(rs[i]), UppCut(rs[i]));
      assert lo <= i by {
        if i < lo {
          assert !CutLe(cmp, LowCut(value), UppCut(rs[i]));
        }
      }
      // lo encloses value too: its range covers everything up to rs[i]'s
      // lower bound, and rs[i] covers the rest up to value's upper bound.
      EnclosesSpec(rs[lo], value, cmp);
      if lo < i {
        StoredCuts(true, rs, cmp, lo, i);
        CutLeTrans(cmp, UppCut(rs[lo]), LowCut(rs[i]), UppCut(rs[i]));
      }
      CutLeTrans(cmp, UppCut(rs[lo]), UppCut(rs[i]), UppCut(value));
      assert Encloses(rs[lo], value, cmp);
    }
  }

  // -------------------------------------------------------------------------
  // 6b. Where the pieces of one range sit around value
  // -------------------------------------------------------------------------

  // Every piece of a range lies before value — its upper cut at or before
  // value's lower cut — or after it — its lower cut at or after value's
  // upper cut; which, is decided by how its lower cut compares with
  // value's lower cut.  This is what lets a new entry for value find its
  // place among the pieces by lower bound alone.
  lemma {:vcs_split_on_every_assert} StepPieceOrder(existing: R, value: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && BoundOK(existing, cmp) && BoundOK(value, cmp)
    requires !RangeIsEmpty(existing, cmp) && !RangeIsEmpty(value, cmp)
    ensures forall k :: 0 <= k < |StepPiece(existing, value, cmp)| ==>
      (compareLower(StepPiece(existing, value, cmp)[k], value, cmp) <= 0 ==>
         CutLe(cmp, UppCut(StepPiece(existing, value, cmp)[k]), LowCut(value))) &&
      (compareLower(StepPiece(existing, value, cmp)[k], value, cmp) > 0 ==>
         CutLe(cmp, UppCut(value), LowCut(StepPiece(existing, value, cmp)[k])))
  {
    var ps := StepPiece(existing, value, cmp);
    CompareLowerSpec(existing, value, cmp);
    CutLeRefl(cmp, LowCut(value));
    CutLeRefl(cmp, UppCut(value));
    forall k | 0 <= k < |ps|
      ensures (compareLower(ps[k], value, cmp) <= 0 ==> CutLe(cmp, UppCut(ps[k]), LowCut(value))) &&
              (compareLower(ps[k], value, cmp) > 0 ==> CutLe(cmp, UppCut(value), LowCut(ps[k])))
    {
      if !IsConnected(existing, value, cmp) || RangeIsEmpty(Intersection(existing, value, cmp), cmp) {
        // Kept whole.  Its lower cut after value's: the ranges are
        // connected — value reaches it — or value ends before it starts.
        assert ps == [existing];
        assert ps[k] == existing;
        ConnectedCuts(existing, value, cmp);
        CutLeTotal(cmp, UppCut(value), LowCut(existing));
        CutLeTotal(cmp, UppCut(existing), LowCut(value));
        if compareLower(existing, value, cmp) <= 0 && !CutLe(cmp, UppCut(existing), LowCut(value)) {
          // Its lower cut at or before value's, its upper cut after
          // value's lower: the ranges are connected ...
          CutLeTrans(cmp, LowCut(existing), LowCut(value), UppCut(value));
          assert CutLe(cmp, LowCut(value), UppCut(existing)) by {
            CutLeTotal(cmp, UppCut(existing), LowCut(value));
          }
          assert IsConnected(existing, value, cmp);
          // ... and their intersection, which takes value's lower cut and
          // one of the upper cuts, is then not empty.
          MeetSpec(existing, value, cmp);
          IntersectionSpec(existing, value, cmp);
          CutsCollapseIffEmpty(Intersection(existing, value, cmp), cmp);
          assert CutLe(cmp, LowCut(Intersection(existing, value, cmp)), LowCut(value)) by {
            if compareLower(existing, value, cmp) == 0 {
              assert LowCut(Intersection(existing, value, cmp)) == LowCut(existing);
            }
          }
          if UppCut(Intersection(existing, value, cmp)) == UppCut(existing) {
            CutLeTrans(cmp, UppCut(Intersection(existing, value, cmp)), LowCut(Intersection(existing, value, cmp)),
              LowCut(value));
            assert false;
          } else {
            assert UppCut(Intersection(existing, value, cmp)) == UppCut(value);
            CutLeTrans(cmp, UppCut(Intersection(existing, value, cmp)), LowCut(Intersection(existing, value, cmp)),
              LowCut(value));
            CutLeTrans(cmp, UppCut(Intersection(existing, value, cmp)), LowCut(value),
              UppCut(Intersection(existing, value, cmp)));
            CutsCollapseIffEmpty(value, cmp);
            assert false;
          }
        }
      } else if Encloses(value, existing, cmp) {
        assert ps == [];
        assert false;
      } else {
        // Fragments.  value then has the bound each kept fragment needs.
        var left := LeftFragment(existing, value);
        var right := RightFragment(existing, value);
        var cutLeft := LeftCuts(existing, value, cmp) && !RangeIsEmpty(left, cmp);
        var cutRight := RightCuts(existing, value, cmp) && !RangeIsEmpty(right, cmp);
        assert ps == (if cutLeft then [left] else []) + (if cutRight then [right] else []);
        if ps[k] == left {
          LeftFragmentCuts(existing, value);
          LeftCutsIff(existing, value, cmp);
          CompareLowerSpec(left, value, cmp);
          assert LowCut(left) == LowCut(existing) && UppCut(left) == LowCut(value);
        } else {
          RightFragmentCuts(existing, value);
          CompareLowerSpec(right, value, cmp);
          assert LowCut(right) == UppCut(value) && UppCut(right) == UppCut(existing);
          CutsCollapseIffEmpty(value, cmp);
          CutLeTotal(cmp, LowCut(right), LowCut(value));
        }
      }
    }
  }

  // The pieces of a window, too, each lie before or after value, as
  // decided by their lower bound.
  lemma {:vcs_split_on_every_assert} PiecesOrder(strict: bool, rs: seq<R>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires IsTotalOrder(cmp) && StoredG(strict, rs, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= i <= |rs|
    ensures forall k :: 0 <= k < |Pieces(rs, value, cmp, lo, i)| ==>
      (compareLower(Pieces(rs, value, cmp, lo, i)[k], value, cmp) <= 0 ==>
         CutLe(cmp, UppCut(Pieces(rs, value, cmp, lo, i)[k]), LowCut(value))) &&
      (compareLower(Pieces(rs, value, cmp, lo, i)[k], value, cmp) > 0 ==>
         CutLe(cmp, UppCut(value), LowCut(Pieces(rs, value, cmp, lo, i)[k])))
    decreases i - lo
  {
    PiecesEmpty(rs, value, cmp, lo);
    if i > lo {
      PiecesOrder(strict, rs, value, cmp, lo, i - 1);
      PiecesUnfold(rs, value, cmp, lo, i - 1);
      StoredAt(strict, rs, cmp, i - 1);
      StepPieceOrder(rs[i - 1], value, cmp);
      var p0 := Pieces(rs, value, cmp, lo, i - 1);
      var one := StepPiece(rs[i - 1], value, cmp);
      assert Pieces(rs, value, cmp, lo, i) == p0 + one;
      assert |Pieces(rs, value, cmp, lo, i)| == |p0| + |one|;
    }
  }
}
