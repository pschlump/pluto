// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/range_map (range_map/range_map.go): a map
// from disjoint ranges to values, kept as a sorted slice of entries whose
// ranges are valid, non-empty and pairwise disjoint.  Touching neighbours
// are kept apart ("adjacent mappings are not coalesced"), which is the
// touching-allowed form of range_set.dfy's invariant — StoredG(false, …) —
// so that file's lemmas about stored sequences, windows, pieces and splices
// are reused here.  This is the int specialization over any comparator
// satisfying PlutoSpecs.IsTotalOrder.  (The operations carry an M — PutM,
// RemoveM, RangeContainingM — as range_set's module opens alongside.)
//
// The map is modelled WITHOUT a discrete domain (hasDomain == false), the
// configuration of NewRangeMapFunc: canonical() is then the identity.
//
// Proves, for each operation, that the result is stored and maps every
// point to exactly the right value afterwards (Has: some entry holds the
// point and maps it to the value; Lookup: what a lookup from the front
// finds):
//   - PutM (Go's Put) replaces every mapping overlapping value by the new
//     one, preserving the non-overlapping fragments of partially covered
//     entries together with their values: value's points map to the new
//     value, all others as before.  The new entry is put back among the
//     pieces by the insertion sort's bubbling pass, which is shown to
//     stop at the place ordered by lower bound;
//   - RemoveM (Go's Remove) unmaps exactly value's points;
//   - RangeContainingM (Go's RangeContaining, so Get) finds the only
//     entry that can hold a point — the first whose upper bound reaches
//     it — and returns its range and value;
//   - Len and IsEmpty;
//   - three worked examples pin the theorems down on concrete maps.
//
// Not modelled: SubRangeMap, Clone, Equal, Clear, Entries, the nil
// receiver, an empty operand (Go returns early; the model takes valid,
// non-empty ones), and the discrete-domain configuration.

include "range_set.dfy"

module RangeMapModel {
  import opened RangeSetModel
  import opened RangesModel
  import opened PlutoSpecs

  // -------------------------------------------------------------------------
  // 1. Entries
  // -------------------------------------------------------------------------

  datatype E = E(rng: R, val: int)

  // The entries' ranges.
  function Ranges(es: seq<E>): seq<R> {
    seq(|es|, i requires 0 <= i < |es| => es[i].rng)
  }

  // Go's lowerCompare: an entry's lower bound against a range's, which is
  // ranges' compareLower on the entry's range.
  function lowerCompare(a: E, b: R, cmp: (int, int) -> int): int {
    compareLower(a.rng, b, cmp)
  }

  // The representation invariant: valid, non-empty ranges in ascending
  // order, no two sharing a point (touching allowed).
  ghost predicate StoredM(es: seq<E>, cmp: (int, int) -> int) {
    StoredG(false, Ranges(es), cmp)
  }

  lemma RangesAt(es: seq<E>, i: int)
    requires 0 <= i < |es|
    ensures |Ranges(es)| == |es| && Ranges(es)[i] == es[i].rng
  {
  }

  lemma RangesConcat(a: seq<E>, b: seq<E>)
    ensures Ranges(a + b) == Ranges(a) + Ranges(b)
  {
    assert |Ranges(a + b)| == |a| + |b|;
    assert |Ranges(a) + Ranges(b)| == |a| + |b|;
  }

  lemma RangesStretch(es: seq<E>, from: int, to: int)
    requires 0 <= from <= to <= |es|
    ensures Ranges(es[from..to]) == Ranges(es)[from..to]
  {
    assert |Ranges(es[from..to])| == to - from;
  }

  lemma RangesOne(e: E)
    ensures Ranges([e]) == [e.rng]
  {
  }

  lemma RangesEmpty()
    ensures Ranges([]) == []
  {
  }

  // What a splice holds, as ranges.
  lemma SpliceRanges(es: seq<E>, lo: int, hi: int, mid: seq<E>)
    requires 0 <= lo <= hi <= |es|
    ensures Ranges(es[..lo] + mid + es[hi..|es|]) == Ranges(es)[..lo] + Ranges(mid) + Ranges(es)[hi..]
  {
    RangesConcat(es[..lo], mid);
    RangesConcat(es[..lo] + mid, es[hi..|es|]);
    RangesStretch(es, 0, lo);
    RangesStretch(es, hi, |es|);
  }

  // A stretch of the entries is stored.
  lemma StoredMStretch(es: seq<E>, cmp: (int, int) -> int, from: int, to: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && 0 <= from <= to <= |es|
    ensures StoredM(es[from..to], cmp)
  {
    RangesStretch(es, from, to);
    StoredStretch(false, Ranges(es), cmp, from, to);
  }

  // The empty map is stored.
  lemma StoredMEmpty(cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures StoredM([], cmp)
  {
    RangesEmpty();
    StoredIntro(false, [], cmp);
  }

  lemma StoredMAt(es: seq<E>, cmp: (int, int) -> int, i: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && 0 <= i < |es|
    ensures BoundOK(es[i].rng, cmp) && !RangeIsEmpty(es[i].rng, cmp)
  {
    StoredAt(false, Ranges(es), cmp, i);
  }

  // No two entries of a stored map share a point.
  lemma StoredMDisjoint(es: seq<E>, cmp: (int, int) -> int, i: int, j: int, v: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && 0 <= i < j < |es|
    ensures !(RangeContains(es[i].rng, cmp, v) && RangeContains(es[j].rng, cmp, v))
  {
    StoredCuts(false, Ranges(es), cmp, i, j);
    ContainsIsMember(es[i].rng, cmp, v);
    ContainsIsMember(es[j].rng, cmp, v);
    PointCuts(cmp, v);
    CutLeTrans(cmp, At(v, true), UppCut(es[i].rng), LowCut(es[j].rng));
    CutLeTrans(cmp, At(v, true), LowCut(es[j].rng), At(v, false));
  }

  // -------------------------------------------------------------------------
  // 2. What is mapped where
  // -------------------------------------------------------------------------

  // Some entry of es[from..to) holds v, and maps it to w.
  ghost predicate HasBetween(es: seq<E>, cmp: (int, int) -> int, v: int, w: int, from: int, to: int) {
    exists j :: 0 <= j < |es| && from <= j < to && RangeContains(es[j].rng, cmp, v) && es[j].val == w
  }

  // Some entry holds v, and maps it to w.
  ghost predicate Has(es: seq<E>, cmp: (int, int) -> int, v: int, w: int) {
    HasBetween(es, cmp, v, w, 0, |es|)
  }

  // A stretch of the entries holds v with w exactly when one of its
  // entries does.
  lemma {:vcs_split_on_every_assert} HasStretch(es: seq<E>, cmp: (int, int) -> int, from: int, to: int, v: int, w: int)
    requires 0 <= from <= to <= |es|
    ensures Has(es[from..to], cmp, v, w) <==> HasBetween(es, cmp, v, w, from, to)
  {
    var part := es[from..to];
    assert |part| == to - from;
    if Has(part, cmp, v, w) {
      var k: int :| 0 <= k < |part| && RangeContains(part[k].rng, cmp, v) && part[k].val == w;
      assert part[k] == es[from + k];
      assert HasBetween(es, cmp, v, w, from, to);
    }
    if HasBetween(es, cmp, v, w, from, to) {
      var j: int :| 0 <= j < |es| && from <= j < to && RangeContains(es[j].rng, cmp, v) && es[j].val == w;
      assert part[j - from] == es[j];
      assert Has(part, cmp, v, w);
    }
  }

  // A map holds v through its first part or its second.
  lemma {:vcs_split_on_every_assert} HasSplit(a: seq<E>, b: seq<E>, cmp: (int, int) -> int, v: int, w: int)
    ensures Has(a + b, cmp, v, w) <==> Has(a, cmp, v, w) || Has(b, cmp, v, w)
  {
    var res := a + b;
    assert |res| == |a| + |b|;
    if Has(res, cmp, v, w) {
      var k: int :| 0 <= k < |res| && RangeContains(res[k].rng, cmp, v) && res[k].val == w;
      if k < |a| {
        assert res[k] == a[k];
        assert Has(a, cmp, v, w);
      } else {
        assert res[k] == b[k - |a|];
        assert Has(b, cmp, v, w);
      }
    }
    if Has(a, cmp, v, w) {
      var j: int :| 0 <= j < |a| && RangeContains(a[j].rng, cmp, v) && a[j].val == w;
      assert res[j] == a[j];
      assert Has(res, cmp, v, w);
    }
    if Has(b, cmp, v, w) {
      var j: int :| 0 <= j < |b| && RangeContains(b[j].rng, cmp, v) && b[j].val == w;
      assert res[|a| + j] == b[j];
      assert Has(res, cmp, v, w);
    }
  }

  // A map holds v through its first entry or through the rest.
  lemma {:vcs_split_on_every_assert} HasFront(es: seq<E>, cmp: (int, int) -> int, v: int, w: int)
    requires |es| > 0
    ensures Has(es, cmp, v, w) <==>
            (RangeContains(es[0].rng, cmp, v) && es[0].val == w) || Has(es[1..|es|], cmp, v, w)
  {
    assert es == [es[0]] + es[1..|es|];
    HasSplit([es[0]], es[1..|es|], cmp, v, w);
  }

  // What a spliced map holds: through the entries before the window,
  // through the block, or through the entries after it.
  lemma {:vcs_split_on_every_assert} HasSplice(es: seq<E>, cmp: (int, int) -> int, lo: int, hi: int, mid: seq<E>,
                                               v: int, w: int)
    requires 0 <= lo <= hi <= |es|
    ensures Has(es[..lo] + mid + es[hi..|es|], cmp, v, w) <==>
            HasBetween(es, cmp, v, w, 0, lo) || Has(mid, cmp, v, w) || HasBetween(es, cmp, v, w, hi, |es|)
  {
    var res := es[..lo] + mid + es[hi..|es|];
    HasStretch(es, cmp, 0, lo, v, w);
    HasStretch(es, cmp, hi, |es|, v, w);
        assert res == (es[..lo] + mid) + es[hi..|es|];
    assert res == es[..lo] + (mid + es[hi..|es|]);
    HasSplit(es[..lo] + mid, es[hi..|es|], cmp, v, w);
    HasSplit(es[..lo], mid, cmp, v, w);
    HasSplit(mid, es[hi..|es|], cmp, v, w);
  }

  // A map holds v through an entry before, inside, or after a window.
  lemma {:vcs_split_on_every_assert} HasWindowSplit(es: seq<E>, cmp: (int, int) -> int, v: int, w: int, lo: int, hi: int)
    requires 0 <= lo <= hi <= |es|
    ensures Has(es, cmp, v, w) <==>
            HasBetween(es, cmp, v, w, 0, lo) || HasBetween(es, cmp, v, w, lo, hi) ||
            HasBetween(es, cmp, v, w, hi, |es|)
  {
    HasStretch(es, cmp, 0, lo, v, w);
    HasStretch(es, cmp, lo, hi, v, w);
    HasStretch(es, cmp, hi, |es|, v, w);
    assert es == es[..lo] + es[lo..hi] + es[hi..|es|];
    assert es == (es[..lo] + es[lo..hi]) + es[hi..|es|];
    assert es == es[..lo] + (es[lo..hi] + es[hi..|es|]);
    HasSplit(es[..lo] + es[lo..hi], es[hi..|es|], cmp, v, w);
    HasSplit(es[..lo], es[lo..hi], cmp, v, w);
    HasSplit(es[lo..hi], es[hi..|es|], cmp, v, w);
  }

  // An entry outside the window shares no point with value; and whatever
  // the entries outside the window hold, the map holds.
  lemma {:vcs_split_on_every_assert} HasOutsideWindow(es: seq<E>, cmp: (int, int) -> int, value: R, lo: int, hi: int,
                                                      v: int, w: int)
    requires IsTotalOrder(cmp) && 0 <= lo <= hi <= |es|
    requires forall j :: 0 <= j < |es| && (j < lo || hi <= j) ==> !IsConnected(value, es[j].rng, cmp)
    ensures ((HasBetween(es, cmp, v, w, 0, lo) || HasBetween(es, cmp, v, w, hi, |es|)) &&
             RangeContains(value, cmp, v)) ==> false
    ensures (HasBetween(es, cmp, v, w, 0, lo) || HasBetween(es, cmp, v, w, hi, |es|)) ==> Has(es, cmp, v, w)
  {
    if HasBetween(es, cmp, v, w, 0, lo) {
      var j: int :| 0 <= j < |es| && 0 <= j < lo && RangeContains(es[j].rng, cmp, v) && es[j].val == w;
      assert Has(es, cmp, v, w);
      if RangeContains(value, cmp, v) {
        SharedPointConnects(value, es[j].rng, cmp, v);
        assert false;
      }
    }
    if HasBetween(es, cmp, v, w, hi, |es|) {
      var j: int :| 0 <= j < |es| && hi <= j < |es| && RangeContains(es[j].rng, cmp, v) && es[j].val == w;
      assert Has(es, cmp, v, w);
      if RangeContains(value, cmp, v) {
        SharedPointConnects(value, es[j].rng, cmp, v);
        assert false;
      }
    }
  }

  // What a lookup from the front finds at v: the value, and whether any
  // entry holds v.
  ghost function Lookup(es: seq<E>, cmp: (int, int) -> int, v: int): (int, bool)
    decreases |es|
  {
    if |es| == 0 then
      (0, false)
    else if RangeContains(es[0].rng, cmp, v) then
      (es[0].val, true)
    else
      Lookup(es[1..|es|], cmp, v)
  }

  // What Remove leaves at v: nothing on value, otherwise what es mapped.
  ghost function RemovedLookup(es: seq<E>, cmp: (int, int) -> int, value: R, v: int): (int, bool) {
    if RangeContains(value, cmp, v) then (0, false) else Lookup(es, cmp, v)
  }

  // What Put leaves at v: the new value on value, otherwise what es mapped.
  ghost function PuttedLookup(es: seq<E>, cmp: (int, int) -> int, value: R, mapped: int, v: int): (int, bool) {
    if RangeContains(value, cmp, v) then (mapped, true) else Lookup(es, cmp, v)
  }

  // In a stored map the lookup finds v exactly when an entry holds it, and
  // returns the value mapped there — the only one, as no two entries
  // share a point.
  lemma {:vcs_split_on_every_assert} LookupHas(es: seq<E>, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp)
    ensures Lookup(es, cmp, v).1 ==> Has(es, cmp, v, Lookup(es, cmp, v).0)
    ensures !Lookup(es, cmp, v).1 ==> Lookup(es, cmp, v) == (0, false)
    ensures forall w :: Has(es, cmp, v, w) ==> Lookup(es, cmp, v) == (w, true)
    decreases |es|
  {
    if |es| > 0 {
      StoredMStretch(es, cmp, 1, |es|);
      LookupHas(es[1..|es|], cmp, v);
      HasFront(es, cmp, v, Lookup(es[1..|es|], cmp, v).0);
      if RangeContains(es[0].rng, cmp, v) {
        forall w | Has(es, cmp, v, w)
          ensures es[0].val == w
        {
          HasFront(es, cmp, v, w);
          if Has(es[1..|es|], cmp, v, w) {
            var j: int :| 0 <= j < |es[1..|es|]| && RangeContains(es[1..|es|][j].rng, cmp, v) && es[1..|es|][j].val == w;
            StoredMDisjoint(es, cmp, 0, j + 1, v);
            assert false;
          }
        }
      } else {
        forall w | Has(es, cmp, v, w)
          ensures Lookup(es[1..|es|], cmp, v) == (w, true)
        {
          HasFront(es, cmp, v, w);
        }
      }
    }
  }

  // After a splice, what a lookup finds follows from what the map holds:
  // nothing on value, otherwise as the entries before mapped.
  lemma {:vcs_split_on_every_assert} RemovedLookupSpec(res: seq<E>, es: seq<E>, cmp: (int, int) -> int, value: R, v: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && StoredM(res, cmp)
    requires forall w :: Has(res, cmp, v, w) <==> !RangeContains(value, cmp, v) && Has(es, cmp, v, w)
    ensures Lookup(res, cmp, v) == RemovedLookup(es, cmp, value, v)
  {
    LookupHas(es, cmp, v);
    LookupHas(res, cmp, v);
    if RangeContains(value, cmp, v) {
      assert !Lookup(res, cmp, v).1;
    } else if Lookup(es, cmp, v).1 {
      assert Has(res, cmp, v, Lookup(es, cmp, v).0);
    } else {
      assert !Lookup(res, cmp, v).1;
    }
  }

  // ... and for Put: the new value on value, otherwise as before.
  lemma {:vcs_split_on_every_assert} PuttedLookupSpec(res: seq<E>, es: seq<E>, cmp: (int, int) -> int, value: R,
                                                      mapped: int, v: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && StoredM(res, cmp)
    requires forall w :: Has(res, cmp, v, w) <==>
            ((RangeContains(value, cmp, v) && mapped == w) ||
             (!RangeContains(value, cmp, v) && Has(es, cmp, v, w)))
    ensures Lookup(res, cmp, v) == PuttedLookup(es, cmp, value, mapped, v)
  {
    LookupHas(es, cmp, v);
    LookupHas(res, cmp, v);
    if RangeContains(value, cmp, v) {
      assert Has(res, cmp, v, mapped);
    } else if Lookup(es, cmp, v).1 {
      assert Has(res, cmp, v, Lookup(es, cmp, v).0);
    } else {
      assert !Lookup(res, cmp, v).1;
    }
  }

  // -------------------------------------------------------------------------
  // 3. What remains of the entries after subtracting a range
  // -------------------------------------------------------------------------

  // Go's subtract for one window entry: what remains of its range after
  // removing value (range_set's StepPiece), each piece carrying the
  // entry's value.
  //
  // {:opaque}: the lemma below is the only way in.
  function {:opaque} StepPieceE(e: E, value: R, cmp: (int, int) -> int): seq<E> {
    seq(|StepPiece(e.rng, value, cmp)|, k requires 0 <= k < |StepPiece(e.rng, value, cmp)| =>
        E(StepPiece(e.rng, value, cmp)[k], e.val))
  }

  lemma StepPieceEAt(e: E, value: R, cmp: (int, int) -> int, k: int)
    requires 0 <= k < |StepPiece(e.rng, value, cmp)|
    ensures |StepPieceE(e, value, cmp)| == |StepPiece(e.rng, value, cmp)|
    ensures StepPieceE(e, value, cmp)[k].rng == StepPiece(e.rng, value, cmp)[k]
    ensures StepPieceE(e, value, cmp)[k].val == e.val
  {
    reveal StepPieceE();
  }

  lemma StepPieceELen(e: E, value: R, cmp: (int, int) -> int)
    ensures |StepPieceE(e, value, cmp)| == |StepPiece(e.rng, value, cmp)|
  {
    reveal StepPieceE();
  }

  // A stretch of entries all carrying the same value holds v with w
  // exactly when it holds v at all, and w is that value.
  lemma {:vcs_split_on_every_assert} HasUniform(es: seq<E>, cmp: (int, int) -> int, v: int, w: int, w0: int)
    requires forall k :: 0 <= k < |es| ==> es[k].val == w0
    ensures Has(es, cmp, v, w) <==> w == w0 && Union(Ranges(es), cmp, v)
  {
    forall k | 0 <= k < |es|
      ensures Ranges(es)[k] == es[k].rng
    {
      RangesAt(es, k);
    }
    if Has(es, cmp, v, w) {
      var j: int :| 0 <= j < |es| && RangeContains(es[j].rng, cmp, v) && es[j].val == w;
      UnionAt(Ranges(es), cmp, j, v);
    }
    if w == w0 && Union(Ranges(es), cmp, v) {
      var j: int :| 0 <= j < |Ranges(es)| && RangeContains(Ranges(es)[j], cmp, v);
      assert Has(es, cmp, v, w);
    }
  }

  // The pieces of one entry hold exactly its points outside value, and
  // map them to its value.
  lemma {:vcs_split_on_every_assert} StepPieceEHas(e: E, value: R, cmp: (int, int) -> int, v: int, w: int)
    requires IsTotalOrder(cmp) && BoundOK(e.rng, cmp) && BoundOK(value, cmp)
    requires !RangeIsEmpty(e.rng, cmp)
    ensures Has(StepPieceE(e, value, cmp), cmp, v, w) <==>
            RangeContains(e.rng, cmp, v) && !RangeContains(value, cmp, v) && e.val == w
  {
    var ps := StepPiece(e.rng, value, cmp);
    var one := StepPieceE(e, value, cmp);
    StepPieceELen(e, value, cmp);
    forall k | 0 <= k < |ps|
      ensures Ranges(one)[k] == ps[k] && one[k].val == e.val
    {
      StepPieceEAt(e, value, cmp, k);
    }
    HasUniform(one, cmp, v, w, e.val);
    StepPiecePoints(e.rng, value, cmp, v);
    // The pieces hold v as ranges exactly when they hold it as entries.
    if Union(Ranges(one), cmp, v) {
      var j: int :| 0 <= j < |Ranges(one)| && RangeContains(Ranges(one)[j], cmp, v);
      UnionAt(ps, cmp, j, v);
    }
    if Union(ps, cmp, v) {
      var j: int :| 0 <= j < |ps| && RangeContains(ps[j], cmp, v);
      UnionAt(Ranges(one), cmp, j, v);
    }
  }

  // Go's subtract over a window, as a fold from the back.
  ghost function {:opaque} PiecesE(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int, i: int): seq<E>
    requires 0 <= lo <= i <= |es|
    decreases i - lo
  {
    if i == lo then [] else PiecesE(es, value, cmp, lo, i - 1) + StepPieceE(es[i - 1], value, cmp)
  }

  lemma PiecesEEmpty(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int)
    requires 0 <= lo <= |es|
    ensures PiecesE(es, value, cmp, lo, lo) == []
  {
    reveal PiecesE();
  }

  lemma PiecesEUnfold(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires 0 <= lo <= i < |es|
    ensures PiecesE(es, value, cmp, lo, i + 1) == PiecesE(es, value, cmp, lo, i) + StepPieceE(es[i], value, cmp)
  {
    reveal PiecesE();
  }

  // The ranges of the window's pieces are the window's pieces.
  lemma {:vcs_split_on_every_assert} PiecesERanges(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires 0 <= lo <= i <= |es|
    ensures Ranges(PiecesE(es, value, cmp, lo, i)) == Pieces(Ranges(es), value, cmp, lo, i)
    decreases i - lo
  {
    PiecesEEmpty(es, value, cmp, lo);
    PiecesEmpty(Ranges(es), value, cmp, lo);
    if i > lo {
      PiecesERanges(es, value, cmp, lo, i - 1);
      PiecesEUnfold(es, value, cmp, lo, i - 1);
      PiecesUnfold(Ranges(es), value, cmp, lo, i - 1);
      RangesConcat(PiecesE(es, value, cmp, lo, i - 1), StepPieceE(es[i - 1], value, cmp));
      RangesAt(es, i - 1);
      // The one entry's pieces, as ranges.
      var one := StepPieceE(es[i - 1], value, cmp);
      var ps := StepPiece(es[i - 1].rng, value, cmp);
      StepPieceELen(es[i - 1], value, cmp);
      forall k | 0 <= k < |ps|
        ensures Ranges(one)[k] == ps[k]
      {
        StepPieceEAt(es[i - 1], value, cmp, k);
      }
    }
  }

  // The pieces are stored.
  lemma PiecesEStored(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= i <= |es|
    ensures StoredM(PiecesE(es, value, cmp, lo, i), cmp)
    decreases i - lo
  {
    PiecesStored(false, Ranges(es), value, cmp, lo, i);
    PiecesERanges(es, value, cmp, lo, i);
  }

  // Every piece lies before value or after it, as its lower bound says.
  lemma PiecesEOrder(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int, i: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= i <= |es|
    ensures forall k :: 0 <= k < |PiecesE(es, value, cmp, lo, i)| ==>
      (compareLower(PiecesE(es, value, cmp, lo, i)[k].rng, value, cmp) <= 0 ==>
         CutLe(cmp, UppCut(PiecesE(es, value, cmp, lo, i)[k].rng), LowCut(value))) &&
      (compareLower(PiecesE(es, value, cmp, lo, i)[k].rng, value, cmp) > 0 ==>
         CutLe(cmp, UppCut(value), LowCut(PiecesE(es, value, cmp, lo, i)[k].rng)))
    decreases i - lo
  {
    PiecesOrder(false, Ranges(es), value, cmp, lo, i);
    PiecesERanges(es, value, cmp, lo, i);
    forall k | 0 <= k < |PiecesE(es, value, cmp, lo, i)|
      ensures PiecesE(es, value, cmp, lo, i)[k].rng == Pieces(Ranges(es), value, cmp, lo, i)[k]
    {
      RangesAt(PiecesE(es, value, cmp, lo, i), k);
    }
  }

  // The pieces hold exactly the window's points outside value, each
  // mapped as its entry mapped it.
  lemma {:vcs_split_on_every_assert} PiecesEHas(es: seq<E>, value: R, cmp: (int, int) -> int, lo: int, i: int, v: int, w: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= i <= |es|
    ensures Has(PiecesE(es, value, cmp, lo, i), cmp, v, w) <==>
            HasBetween(es, cmp, v, w, lo, i) && !RangeContains(value, cmp, v)
    decreases i - lo
  {
    PiecesEEmpty(es, value, cmp, lo);
    if i > lo {
      PiecesEHas(es, value, cmp, lo, i - 1, v, w);
      PiecesEUnfold(es, value, cmp, lo, i - 1);
      StoredMAt(es, cmp, i - 1);
      HasSplit(PiecesE(es, value, cmp, lo, i - 1), StepPieceE(es[i - 1], value, cmp), cmp, v, w);
      StepPieceEHas(es[i - 1], value, cmp, v, w);
    }
  }

  // -------------------------------------------------------------------------
  // 4. The block Put splices in
  // -------------------------------------------------------------------------

  // The pieces with the new entry at index.
  function PutMid(pieces: seq<E>, value: R, mapped: int, index: int): seq<E>
    requires 0 <= index <= |pieces|
  {
    pieces[..index] + [E(value, mapped)] + pieces[index..|pieces|]
  }

  lemma {:vcs_split_on_every_assert} PutMidRanges(pieces: seq<E>, value: R, mapped: int, index: int)
    requires 0 <= index <= |pieces|
    ensures Ranges(PutMid(pieces, value, mapped, index)) ==
            Ranges(pieces)[..index] + [value] + Ranges(pieces)[index..|pieces|]
    ensures Ranges(PutMid(pieces, value, mapped, index))[0] == (if index > 0 then Ranges(pieces)[0] else value)
    ensures Ranges(PutMid(pieces, value, mapped, index))[|pieces|] ==
            (if index < |pieces| then Ranges(pieces)[|pieces| - 1] else value)
  {
    RangesConcat(pieces[..index], [E(value, mapped)]);
    RangesConcat(pieces[..index] + [E(value, mapped)], pieces[index..|pieces|]);
    RangesStretch(pieces, 0, index);
    RangesStretch(pieces, index, |pieces|);
    RangesOne(E(value, mapped));
    var pr := Ranges(pieces);
    var rm := pr[..index] + [value] + pr[index..|pr|];
    assert |pr[..index]| == index && |pr[index..|pr|]| == |pr| - index;
    assert |rm| == |pr| + 1;
    assert rm == (pr[..index] + [value]) + pr[index..|pr|];
    if index > 0 {
      assert rm[0] == pr[..index][0];
    } else {
      assert pr[..index] == [];
    }
    if index < |pr| {
      assert rm[|pr|] == pr[index..|pr|][|pr| - index - 1];
    } else {
      assert pr[index..|pr|] == [];
    }
  }

  // What the block holds: what the pieces hold, or the new mapping.
  lemma {:vcs_split_on_every_assert} PutMidHas(pieces: seq<E>, value: R, mapped: int, index: int,
                                               cmp: (int, int) -> int, v: int, w: int)
    requires 0 <= index <= |pieces|
    ensures Has(PutMid(pieces, value, mapped, index), cmp, v, w) <==>
            Has(pieces, cmp, v, w) || (RangeContains(value, cmp, v) && mapped == w)
  {
    var one := [E(value, mapped)];
    var before := pieces[..index];
    var after := pieces[index..|pieces|];
    assert PutMid(pieces, value, mapped, index) == (before + one) + after;
    assert |one| == 1 && one[0] == E(value, mapped);
    HasSplit(before, one, cmp, v, w);
    HasSplit(before + one, after, cmp, v, w);
    HasSplit(before, after, cmp, v, w);
  }

  // The block is stored: its three parts are, and the seams between them
  // follow from where the pieces lie — a piece before the new entry ends
  // at or before value's lower cut, the new entry ends at or before the
  // lower cut of the piece after it.
  lemma {:vcs_split_on_every_assert} PutMidStored(pieces: seq<E>, value: R, mapped: int, index: int,
                                                  cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= index <= |pieces| && StoredG(false, Ranges(pieces), cmp)
    requires index > 0 ==> compareLower(pieces[index - 1].rng, value, cmp) <= 0
    requires index < |pieces| ==> compareLower(pieces[index].rng, value, cmp) > 0
    requires forall k :: 0 <= k < |pieces| ==>
      (compareLower(pieces[k].rng, value, cmp) <= 0 ==> CutLe(cmp, UppCut(pieces[k].rng), LowCut(value))) &&
      (compareLower(pieces[k].rng, value, cmp) > 0 ==> CutLe(cmp, UppCut(value), LowCut(pieces[k].rng)))
    ensures StoredG(false, Ranges(PutMid(pieces, value, mapped, index)), cmp)
    ensures Ranges(PutMid(pieces, value, mapped, index))[0] == (if index > 0 then Ranges(pieces)[0] else value)
    ensures Ranges(PutMid(pieces, value, mapped, index))[|pieces|] ==
            (if index < |pieces| then Ranges(pieces)[|pieces| - 1] else value)
  {
    var pr := Ranges(pieces);
    PutMidRanges(pieces, value, mapped, index);
    assert Ranges(PutMid(pieces, value, mapped, index)) == pr[..index] + [value] + pr[index..|pr|];
    StoredStretch(false, pr, cmp, 0, index);
    StoredStretch(false, pr, cmp, index, |pr|);
    StoredIntro(false, [value], cmp);
    if index > 0 {
      RangesAt(pieces, index - 1);
      CompareLowerSpec(pieces[index - 1].rng, value, cmp);
      assert CutLe(cmp, UppCut(pr[index - 1]), LowCut(value));
      assert (pr[..index] + [value])[index] == value;
    }
    if index < |pr| {
      RangesAt(pieces, index);
      CompareLowerSpec(pieces[index].rng, value, cmp);
      assert CutLe(cmp, UppCut(value), LowCut(pr[index]));
    }
    StoredConcat(false, pr[..index], [value], cmp);
    StoredConcat(false, pr[..index] + [value], pr[index..|pr|], cmp);
  }

  // The block is joined to the entries around the window: its first (its
  // last) range is a piece lying inside a window entry — or the new entry,
  // which the window's bounds place.  One seam per lemma.
  lemma {:vcs_split_on_every_assert} PutSeamBelow(es: seq<E>, cmp: (int, int) -> int, value: R, mapped: int,
                                                  lo: int, hi: int, pieces: seq<E>, index: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= hi <= |es| && pieces == PiecesE(es, value, cmp, lo, hi) && 0 <= index <= |pieces|
    requires forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(Ranges(es)[i]))
    requires forall i :: hi <= i < |es| ==> !CutLe(cmp, LowCut(Ranges(es)[i]), UppCut(value))
    ensures lo > 0 ==>
      CutLe(cmp, UppCut(Ranges(es)[lo - 1]), LowCut(Ranges(PutMid(pieces, value, mapped, index))[0]))
  {
    var rs := Ranges(es);
    var pr := Ranges(pieces);
    PutMidRanges(pieces, value, mapped, index);
    PiecesERanges(es, value, cmp, lo, hi);
    PiecesStored(false, rs, value, cmp, lo, hi);
    assert pr == Pieces(rs, value, cmp, lo, hi);
    if lo > 0 {
      if index > 0 {
        var f := FirstOwner(rs, value, cmp, lo, hi);
        CutLeRefl(cmp, LowCut(rs[lo - 1]));
        CutLeRefl(cmp, UppCut(rs[lo - 1]));
        EnclosedKeepOrder(false, rs, cmp, lo - 1, f, rs[lo - 1], pr[0]);
      } else {
        WindowSeams(es, cmp, value, lo, hi);
      }
    }
  }

  lemma {:vcs_split_on_every_assert} PutSeamAbove(es: seq<E>, cmp: (int, int) -> int, value: R, mapped: int,
                                                  lo: int, hi: int, pieces: seq<E>, index: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= hi <= |es| && pieces == PiecesE(es, value, cmp, lo, hi) && 0 <= index <= |pieces|
    requires forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(Ranges(es)[i]))
    requires forall i :: hi <= i < |es| ==> !CutLe(cmp, LowCut(Ranges(es)[i]), UppCut(value))
    ensures hi < |es| ==>
      CutLe(cmp, UppCut(Ranges(PutMid(pieces, value, mapped, index))[|pieces|]), LowCut(Ranges(es)[hi]))
  {
    var rs := Ranges(es);
    var pr := Ranges(pieces);
    PutMidRanges(pieces, value, mapped, index);
    PiecesERanges(es, value, cmp, lo, hi);
    PiecesStored(false, rs, value, cmp, lo, hi);
    assert pr == Pieces(rs, value, cmp, lo, hi);
    if hi < |es| {
      if index < |pr| {
        var l := LastOwner(rs, value, cmp, lo, hi);
        CutLeRefl(cmp, LowCut(rs[hi]));
        CutLeRefl(cmp, UppCut(rs[hi]));
        EnclosedKeepOrder(false, rs, cmp, l, hi, pr[|pr| - 1], rs[hi]);
      } else {
        WindowSeams(es, cmp, value, lo, hi);
      }
    }
  }

  // Both seams of the block Put splices in.
  lemma PutSeams(es: seq<E>, cmp: (int, int) -> int, value: R, mapped: int, lo: int, hi: int, pieces: seq<E>,
                 index: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= hi <= |es| && pieces == PiecesE(es, value, cmp, lo, hi) && 0 <= index <= |pieces|
    requires forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(Ranges(es)[i]))
    requires forall i :: hi <= i < |es| ==> !CutLe(cmp, LowCut(Ranges(es)[i]), UppCut(value))
    ensures lo > 0 ==>
      CutLe(cmp, UppCut(Ranges(es)[lo - 1]), LowCut(Ranges(PutMid(pieces, value, mapped, index))[0]))
    ensures hi < |es| ==>
      CutLe(cmp, UppCut(Ranges(PutMid(pieces, value, mapped, index))[|pieces|]), LowCut(Ranges(es)[hi]))
  {
    PutSeamBelow(es, cmp, value, mapped, lo, hi, pieces, index);
    PutSeamAbove(es, cmp, value, mapped, lo, hi, pieces, index);
  }

  // -------------------------------------------------------------------------
  // 5. The operations
  // -------------------------------------------------------------------------

  // The seams around a window: the entry before it ends at or before
  // value's lower cut, the one after it starts at or after value's upper
  // cut, and — with nothing in between — the two still follow each other.
  lemma {:vcs_split_on_every_assert} WindowSeams(es: seq<E>, cmp: (int, int) -> int, value: R, lo: int, hi: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && 0 <= lo <= hi <= |es|
    requires forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(Ranges(es)[i]))
    requires forall i :: hi <= i < |es| ==> !CutLe(cmp, LowCut(Ranges(es)[i]), UppCut(value))
    ensures lo > 0 ==> CutLe(cmp, UppCut(Ranges(es)[lo - 1]), LowCut(value))
    ensures hi < |es| ==> CutLe(cmp, UppCut(value), LowCut(Ranges(es)[hi]))
    ensures lo > 0 && hi < |es| ==> CutLe(cmp, UppCut(Ranges(es)[lo - 1]), LowCut(Ranges(es)[hi]))
  {
    var rs := Ranges(es);
    StoredStretch(false, rs, cmp, 0, lo);
    StoredStretch(false, rs, cmp, hi, |rs|);
    if lo > 0 {
      CutLeTotal(cmp, UppCut(value), LowCut(rs[lo - 1]));
    }
    if hi < |rs| {
      CutLeTotal(cmp, UppCut(rs[hi]), UppCut(value));
    }
    if lo > 0 && hi < |rs| {
      if lo < hi {
        StoredCuts(false, rs, cmp, lo - 1, hi);
      } else {
        StoredAdj(false, rs, cmp, lo - 1);
      }
    }
  }

  // What Put and Remove both start with: the window of the operand, and
  // what remains of each of its entries after subtracting it.
  method {:vcs_split_on_every_assert} WindowPieces(es: seq<E>, cmp: (int, int) -> int, value: R)
    returns (lo: int, hi: int, pieces: seq<E>)
    requires IsTotalOrder(cmp) && StoredM(es, cmp)
    requires BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    ensures 0 <= lo <= hi <= |es|
    ensures forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(Ranges(es)[i]))
    ensures forall i :: hi <= i < |es| ==> !CutLe(cmp, LowCut(Ranges(es)[i]), UppCut(value))
    ensures forall i :: 0 <= i < |es| ==> (IsConnected(value, es[i].rng, cmp) <==> lo <= i < hi)
    ensures pieces == PiecesE(es, value, cmp, lo, hi)
  {
    var rs := Ranges(es);
    lo, hi := ConnectedWindow(false, rs, cmp, value);
    // Go's loop over the window, appending each entry's pieces in order;
    // the fold it computes:
    pieces := [];
    var idx := lo;
    PiecesEEmpty(es, value, cmp, lo);
    while idx < hi
      invariant lo <= idx <= hi
      invariant pieces == PiecesE(es, value, cmp, lo, idx)
      decreases hi - idx
    {
      PiecesEUnfold(es, value, cmp, lo, idx);
      var one := StepPieceE(es[idx], value, cmp);
      var j := 0;
      while j < |one|
        invariant 0 <= j <= |one|
        invariant pieces == PiecesE(es, value, cmp, lo, idx) + one[..j]
        decreases |one| - j
      {
        pieces := pieces + [one[j]];
        j := j + 1;
      }
      idx := idx + 1;
    }
    forall i | 0 <= i < |es|
      ensures IsConnected(value, es[i].rng, cmp) <==> lo <= i < hi
    {
      RangesAt(es, i);
    }
  }

  // The seams for the pieces alone: the first piece lies inside a window
  // entry, so it follows the entry before the window; the last lies
  // inside one too, so it precedes the entry after it; with no piece, the
  // neighbours follow each other as before.
  lemma {:vcs_split_on_every_assert} PiecesSeams(es: seq<E>, cmp: (int, int) -> int, value: R, lo: int, hi: int,
                                                 pieces: seq<E>)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= hi <= |es| && pieces == PiecesE(es, value, cmp, lo, hi)
    requires forall i :: 0 <= i < lo ==> !CutLe(cmp, LowCut(value), UppCut(Ranges(es)[i]))
    requires forall i :: hi <= i < |es| ==> !CutLe(cmp, LowCut(Ranges(es)[i]), UppCut(value))
    ensures lo > 0 && |pieces| > 0 ==> CutLe(cmp, UppCut(Ranges(es)[lo - 1]), LowCut(Ranges(pieces)[0]))
    ensures hi < |es| && |pieces| > 0 ==>
      CutLe(cmp, UppCut(Ranges(pieces)[|pieces| - 1]), LowCut(Ranges(es)[hi]))
    ensures lo > 0 && hi < |es| && |pieces| == 0 ==>
      CutLe(cmp, UppCut(Ranges(es)[lo - 1]), LowCut(Ranges(es)[hi]))
  {
    var rs := Ranges(es);
    var pr := Ranges(pieces);
    PiecesERanges(es, value, cmp, lo, hi);
    PiecesStored(false, rs, value, cmp, lo, hi);
    assert pr == Pieces(rs, value, cmp, lo, hi);
    if lo > 0 && |pieces| > 0 {
      var f := FirstOwner(rs, value, cmp, lo, hi);
      CutLeRefl(cmp, LowCut(rs[lo - 1]));
      CutLeRefl(cmp, UppCut(rs[lo - 1]));
      EnclosedKeepOrder(false, rs, cmp, lo - 1, f, rs[lo - 1], pr[0]);
    }
    if hi < |es| && |pieces| > 0 {
      var l := LastOwner(rs, value, cmp, lo, hi);
      CutLeRefl(cmp, LowCut(rs[hi]));
      CutLeRefl(cmp, UppCut(rs[hi]));
      EnclosedKeepOrder(false, rs, cmp, l, hi, pr[|pr| - 1], rs[hi]);
    }
    if lo > 0 && hi < |es| && |pieces| == 0 {
      WindowSeams(es, cmp, value, lo, hi);
    }
  }

  // Nothing outside the window is connected to value.
  lemma OutsideWindow(es: seq<E>, cmp: (int, int) -> int, value: R, lo: int, hi: int)
    requires IsTotalOrder(cmp) && 0 <= lo <= hi <= |es|
    requires forall i :: 0 <= i < |es| ==> (IsConnected(value, es[i].rng, cmp) <==> lo <= i < hi)
    ensures forall j :: 0 <= j < |es| && (j < lo || hi <= j) ==> !IsConnected(value, es[j].rng, cmp)
  {
  }

  // What Remove's result maps: nothing on value, otherwise as before.
  lemma {:vcs_split_on_every_assert} RemoveHas(es: seq<E>, cmp: (int, int) -> int, value: R, lo: int, hi: int,
                                               pieces: seq<E>, v: int, w: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= hi <= |es| && pieces == PiecesE(es, value, cmp, lo, hi)
    requires forall i :: 0 <= i < |es| ==> (IsConnected(value, es[i].rng, cmp) <==> lo <= i < hi)
    ensures Has(es[..lo] + pieces + es[hi..|es|], cmp, v, w) <==>
            !RangeContains(value, cmp, v) && Has(es, cmp, v, w)
  {
    OutsideWindow(es, cmp, value, lo, hi);
    HasSplice(es, cmp, lo, hi, pieces, v, w);
    PiecesEHas(es, value, cmp, lo, hi, v, w);
    HasOutsideWindow(es, cmp, value, lo, hi, v, w);
    HasWindowSplit(es, cmp, v, w, lo, hi);
  }

  // What Put's result maps: the new value on value, otherwise as before.
  lemma {:vcs_split_on_every_assert} PutHas(es: seq<E>, cmp: (int, int) -> int, value: R, mapped: int, lo: int,
                                            hi: int, pieces: seq<E>, index: int, v: int, w: int)
    requires IsTotalOrder(cmp) && StoredM(es, cmp) && BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    requires 0 <= lo <= hi <= |es| && pieces == PiecesE(es, value, cmp, lo, hi) && 0 <= index <= |pieces|
    requires forall i :: 0 <= i < |es| ==> (IsConnected(value, es[i].rng, cmp) <==> lo <= i < hi)
    ensures Has(es[..lo] + PutMid(pieces, value, mapped, index) + es[hi..|es|], cmp, v, w) <==>
            ((RangeContains(value, cmp, v) && mapped == w) ||
             (!RangeContains(value, cmp, v) && Has(es, cmp, v, w)))
  {
    OutsideWindow(es, cmp, value, lo, hi);
    HasSplice(es, cmp, lo, hi, PutMid(pieces, value, mapped, index), v, w);
    PutMidHas(pieces, value, mapped, index, cmp, v, w);
    PiecesEHas(es, value, cmp, lo, hi, v, w);
    HasOutsideWindow(es, cmp, value, lo, hi, v, w);
    HasWindowSplit(es, cmp, v, w, lo, hi);
  }

  // Go's Remove: the run of entries connected to value is replaced by what
  // remains of each of them after subtracting value, each piece keeping
  // its entry's value.
  method {:vcs_split_on_every_assert} RemoveM(es: seq<E>, cmp: (int, int) -> int, value: R) returns (res: seq<E>)
    requires IsTotalOrder(cmp) && StoredM(es, cmp)
    requires BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    ensures StoredM(res, cmp)
    ensures forall v, w :: Has(res, cmp, v, w) <==> !RangeContains(value, cmp, v) && Has(es, cmp, v, w)
    ensures forall v :: Lookup(res, cmp, v) == RemovedLookup(es, cmp, value, v)
  {
    var lo, hi, pieces := WindowPieces(es, cmp, value);
    PiecesEStored(es, value, cmp, lo, hi);
    PiecesSeams(es, cmp, value, lo, hi, pieces);
    SpliceStored(false, Ranges(es), cmp, lo, hi, Ranges(pieces));
    SpliceRanges(es, lo, hi, pieces);
    res := es[..lo] + pieces + es[hi..|es|];
    forall v, w
      ensures Has(res, cmp, v, w) <==> !RangeContains(value, cmp, v) && Has(es, cmp, v, w)
    {
      RemoveHas(es, cmp, value, lo, hi, pieces, v, w);
    }
    forall v
      ensures Lookup(res, cmp, v) == RemovedLookup(es, cmp, value, v)
    {
      RemovedLookupSpec(res, es, cmp, value, v);
    }
  }

  // Go's Put: as Remove, with the new entry put back among the pieces —
  // appended, then bubbled left past every piece whose lower bound lies
  // after value's (the last pass of an insertion sort, stable: the pieces
  // are in ascending order, and each lies before value or after it).
  method {:vcs_split_on_every_assert} PutM(es: seq<E>, cmp: (int, int) -> int, value: R, mapped: int) returns (res: seq<E>)
    requires IsTotalOrder(cmp) && StoredM(es, cmp)
    requires BoundOK(value, cmp) && !RangeIsEmpty(value, cmp)
    ensures StoredM(res, cmp)
    ensures forall v, w :: Has(res, cmp, v, w) <==>
            ((RangeContains(value, cmp, v) && mapped == w) ||
             (!RangeContains(value, cmp, v) && Has(es, cmp, v, w)))
    ensures forall v :: Lookup(res, cmp, v) == PuttedLookup(es, cmp, value, mapped, v)
  {
    var lo, hi, pieces := WindowPieces(es, cmp, value);
    PiecesEStored(es, value, cmp, lo, hi);
    PiecesEOrder(es, value, cmp, lo, hi);
    // Go appends the new entry after the pieces, then bubbles it left.
    var sorted := PutMid(pieces, value, mapped, |pieces|);
    var index := |pieces|;
    while index > 0 && lowerCompare(sorted[index - 1], sorted[index].rng, cmp) > 0
      invariant 0 <= index < |sorted|
      invariant sorted == PutMid(pieces, value, mapped, index)
      invariant index < |pieces| ==> compareLower(pieces[index].rng, value, cmp) > 0
      decreases index
    {
      var moving := sorted[index];
      var before := sorted[index - 1];
      sorted := sorted[index - 1 := moving][index := before];
      index := index - 1;
    }
    // Where the bubble stopped: the piece before the new entry does not
    // lie after value; the one after it (bubbled past) does.
    assert index > 0 ==> compareLower(pieces[index - 1].rng, value, cmp) <= 0;
    assert index < |pieces| ==> compareLower(pieces[index].rng, value, cmp) > 0;
    var mid := sorted;
    assert mid == PutMid(pieces, value, mapped, index);
    PutMidRanges(pieces, value, mapped, index);
    PutMidStored(pieces, value, mapped, index, cmp);
    PutSeams(es, cmp, value, mapped, lo, hi, pieces, index);
    SpliceStored(false, Ranges(es), cmp, lo, hi, Ranges(mid));
    SpliceRanges(es, lo, hi, mid);
    res := es[..lo] + mid + es[hi..|es|];
    forall v, w
      ensures Has(res, cmp, v, w) <==>
              ((RangeContains(value, cmp, v) && mapped == w) ||
               (!RangeContains(value, cmp, v) && Has(es, cmp, v, w)))
    {
      PutHas(es, cmp, value, mapped, lo, hi, pieces, index, v, w);
    }
    forall v
      ensures Lookup(res, cmp, v) == PuttedLookup(es, cmp, value, mapped, v)
    {
      PuttedLookupSpec(res, es, cmp, value, mapped, v);
    }
  }

  // -------------------------------------------------------------------------
  // 6. Lookups and the size
  // -------------------------------------------------------------------------

  // The value of the first entry whose range is rng; 0 when there is none.
  function ValueOf(es: seq<E>, rng: R): int
    decreases |es|
  {
    if |es| == 0 then 0 else if es[0].rng == rng then es[0].val else ValueOf(es[1..|es|], rng)
  }

  lemma {:vcs_split_on_every_assert} ValueOfSpec(es: seq<E>, rng: R)
    ensures forall t :: 0 <= t < |es| && rng == es[t].rng ==>
            exists i :: 0 <= i < |es| && rng == es[i].rng && ValueOf(es, rng) == es[i].val
    ensures (forall t :: 0 <= t < |es| ==> rng != es[t].rng) ==> ValueOf(es, rng) == 0
    decreases |es|
  {
    if |es| > 0 && es[0].rng != rng {
      ValueOfSpec(es[1..|es|], rng);
      forall t | 1 <= t < |es| && rng == es[t].rng
        ensures exists i :: 0 <= i < |es| && rng == es[i].rng && ValueOf(es, rng) == es[i].val
      {
        assert es[1..|es|][t - 1] == es[t];
      }
      if forall t :: 0 <= t < |es[1..|es|]| ==> rng != es[1..|es|][t].rng {
        assert forall t :: 0 <= t < |es| ==> rng != es[t].rng;
      }
    }
  }

  // Go's RangeContaining — and so Get: the only entry that can hold a
  // point is the first whose upper bound reaches it.
  method {:vcs_split_on_every_assert} RangeContainingM(es: seq<E>, cmp: (int, int) -> int, v: int)
    returns (rng: R, mapped: int, found: bool)
    requires IsTotalOrder(cmp) && StoredM(es, cmp)
    ensures found <==> exists j :: 0 <= j < |es| && RangeContains(es[j].rng, cmp, v)
    ensures (exists w :: Has(es, cmp, v, w)) ==> found
    ensures found ==> exists j :: 0 <= j < |es| && rng == es[j].rng && mapped == es[j].val &&
                               RangeContains(es[j].rng, cmp, v)
    ensures found ==> Has(es, cmp, v, mapped) && Lookup(es, cmp, v) == (mapped, true)
    ensures !found ==> rng == R(0, 0, false, false, false, false) && mapped == 0
  {
    var r, f := RangeContainingG(false, Ranges(es), cmp, v);
    rng := r;
    found := f;
    if exists w :: Has(es, cmp, v, w) {
      ghost var w: int :| Has(es, cmp, v, w);
      ghost var j: int :| 0 <= j < |es| && RangeContains(es[j].rng, cmp, v) && es[j].val == w;
      RangesAt(es, j);
      assert exists i :: 0 <= i < |es| && RangeContains(Ranges(es)[i], cmp, v);
    }
    mapped := ValueOf(es, r);
    ValueOfSpec(es, r);
    if found {
      ghost var i: int :| 0 <= i < |es| && r == Ranges(es)[i] && RangeContains(Ranges(es)[i], cmp, v);
      RangesAt(es, i);
      ghost var j: int :| 0 <= j < |es| && r == es[j].rng && ValueOf(es, r) == es[j].val;
      assert RangeContains(es[j].rng, cmp, v);
      assert Has(es, cmp, v, mapped);
      LookupHas(es, cmp, v);
    } else if ValueOf(es, r) != 0 {
      // The zero range holds every point, so an entry with it would have held v.
      assert RangeContains(R(0, 0, false, false, false, false), cmp, v);
      assert !(forall t :: 0 <= t < |es| ==> r != es[t].rng);
      ghost var t: int :| 0 <= t < |es| && r == es[t].rng;
      RangesAt(es, t);
      assert RangeContains(es[t].rng, cmp, v);
      assert found;
    }
    forall j | 0 <= j < |es|
      ensures Ranges(es)[j] == es[j].rng
    {
      RangesAt(es, j);
    }
  }

  // Go's Len and IsEmpty.
  function Len(es: seq<E>): int {
    |es|
  }

  function IsEmpty(es: seq<E>): bool {
    Len(es) == 0
  }

  // A two-entry map is stored when its ranges are valid, non-empty and
  // ordered (the pieces of the worked example below).
  lemma StoredMPair(x: R, y: R, a: int, b: int, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp) && BoundOK(x, cmp) && BoundOK(y, cmp)
    requires !RangeIsEmpty(x, cmp) && !RangeIsEmpty(y, cmp) && CutLe(cmp, UppCut(x), LowCut(y))
    ensures StoredM([E(x, a), E(y, b)], cmp)
  {
    assert Ranges([E(x, a), E(y, b)]) == [x, y];
    StoredIntro(false, [x, y], cmp);
  }

  // -------------------------------------------------------------------------
  // 7. Worked examples
  // -------------------------------------------------------------------------

  // The theorems, on concrete maps.  Put: over [0, 10) → 1 and [10, 20) → 2
  // (touching neighbours), [5, 15) → 7 maps value's points to the new
  // value and every other point as before.
  method {:vcs_split_on_every_assert} WorkedExamplePut() {
    CmpIntIsTotalOrder();
    var x := ClosedOpen(CmpInt, 0, 10);
    var y := Closed(CmpInt, 10, 20);
    var value := ClosedOpen(CmpInt, 5, 15);
    var es := [E(x, 1), E(y, 2)];
    StoredMPair(x, y, 1, 2, CmpInt);
    assert RangeContains(x, CmpInt, 3) && !RangeContains(x, CmpInt, 17) && !RangeContains(x, CmpInt, 25);
    assert RangeContains(y, CmpInt, 17) && !RangeContains(y, CmpInt, 3) && !RangeContains(y, CmpInt, 25);
    assert RangeContains(value, CmpInt, 7) && RangeContains(value, CmpInt, 9);
    assert !RangeContains(value, CmpInt, 3) && !RangeContains(value, CmpInt, 17) && !RangeContains(value, CmpInt, 25);
    var r := PutM(es, CmpInt, value, 7);
    // What es maps, one step of the lookup at a time.
    assert es[0] == E(x, 1) && es[1] == E(y, 2) && es[1..|es|][0] == E(y, 2);
    var rest := es[1..|es|];
    assert rest[0] == E(y, 2) && rest[1..|rest|] == [];
    assert Lookup(es, CmpInt, 3) == (1, true) && Lookup(es, CmpInt, 17) == (2, true);
    assert Lookup(es, CmpInt, 25) == Lookup(rest, CmpInt, 25) && Lookup(rest, CmpInt, 25) == (0, false);
    assert Lookup(es, CmpInt, 25) == (0, false);
    // value's points map to the new value; all others as before.
    assert StoredM(r, CmpInt);
    assert Lookup(r, CmpInt, 7) == (7, true) && Lookup(r, CmpInt, 9) == (7, true);
    assert Lookup(r, CmpInt, 3) == (1, true) && Lookup(r, CmpInt, 17) == (2, true);
    assert Lookup(r, CmpInt, 25) == (0, false);
  }

  // Remove: over [0, 10) → 1 and [10, 20) → 2, unmapping (6, 8) unmaps
  // exactly its points.
  method {:vcs_split_on_every_assert} WorkedExampleRemove() {
    CmpIntIsTotalOrder();
    var x := ClosedOpen(CmpInt, 0, 10);
    var y := Closed(CmpInt, 10, 20);
    var cut := Open(CmpInt, 6, 8);
    var es := [E(x, 1), E(y, 2)];
    StoredMPair(x, y, 1, 2, CmpInt);
    assert RangeContains(x, CmpInt, 3) && RangeContains(x, CmpInt, 6) && RangeContains(x, CmpInt, 8);
    assert RangeContains(y, CmpInt, 17) && !RangeContains(y, CmpInt, 3);
    assert RangeContains(cut, CmpInt, 7);
    assert !RangeContains(cut, CmpInt, 3) && !RangeContains(cut, CmpInt, 6) && !RangeContains(cut, CmpInt, 8);
    assert !RangeContains(cut, CmpInt, 17) && !RangeContains(cut, CmpInt, 25);
    var q := RemoveM(es, CmpInt, cut);
    // What es maps, one step of the lookup at a time.
    assert es[0] == E(x, 1) && es[1] == E(y, 2) && es[1..|es|][0] == E(y, 2);
    var rest := es[1..|es|];
    assert rest[0] == E(y, 2) && rest[1..|rest|] == [];
    assert Lookup(es, CmpInt, 17) == (2, true);
    assert Lookup(es, CmpInt, 25) == Lookup(rest, CmpInt, 25) && Lookup(rest, CmpInt, 25) == (0, false);
    assert Lookup(es, CmpInt, 25) == (0, false);
    // Exactly cut's points are unmapped.
    assert StoredM(q, CmpInt);
    assert Lookup(q, CmpInt, 7) == (0, false);
    assert Lookup(q, CmpInt, 3) == (1, true) && Lookup(q, CmpInt, 6) == (1, true) && Lookup(q, CmpInt, 8) == (1, true);
    assert Lookup(q, CmpInt, 17) == (2, true) && Lookup(q, CmpInt, 25) == (0, false);
  }

  // RangeContaining — and so Get: over [5, 15) → 7 and [15, 20) → 2, a
  // point of an entry is found with its range and value, a point outside
  // every entry is not.
  method {:vcs_split_on_every_assert} WorkedExampleLookup() {
    CmpIntIsTotalOrder();
    var x := ClosedOpen(CmpInt, 5, 15);
    var y := Closed(CmpInt, 15, 20);
    var es := [E(x, 7), E(y, 2)];
    StoredMPair(x, y, 7, 2, CmpInt);
    assert RangeContains(x, CmpInt, 9) && !RangeContains(x, CmpInt, 3) && !RangeContains(x, CmpInt, 17);
    assert RangeContains(y, CmpInt, 17) && !RangeContains(y, CmpInt, 3);
    assert es[0] == E(x, 7) && es[1] == E(y, 2) && es[1..|es|][0] == E(y, 2);
    assert Has(es, CmpInt, 17, 2);
    assert Lookup(es, CmpInt, 17) == (2, true);
    var rng, m, f := RangeContainingM(es, CmpInt, 17);
    assert f && m == 2 && rng == y;
    var rng2, m2, f2 := RangeContainingM(es, CmpInt, 3);
    assert !f2 && rng2 == R(0, 0, false, false, false, false) && m2 == 0;
    assert Len(es) == 2 && !IsEmpty(es) && IsEmpty([]);
  }
}
