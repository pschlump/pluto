// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/set_util (set_util/set_util.go): lazy
// odometer Cartesian product and binary-inclusion PowerSet iterators,
// including early termination.
//
// Proves:
//   - Cartesian(inputs) yields 1 empty tuple when inputs is empty, 0 tuples
//     when any input slice is empty, and otherwise exactly ProductLens(inputs)
//     tuples in strict lexicographic odometer order (with mixed-radix rank
//     stepping by 1 per iteration, every tuple's element k drawn from
//     inputs[k], and pairwise-distinct index vectors covering all ranks);
//   - CartesianTake(inputs, limit) yields the exact prefix of length
//     min(limit, ProductLens(inputs)) without advancing further;
//   - PowerSet(values) yields exactly Pow2(|values|) subsets in exact
//     LSB-first binary-inclusion order (mask k = 0..2^n - 1), with each
//     subset preserving element order and all 2^n inclusion masks distinct;
//   - PowerSetTake(values, limit) yields the exact prefix of length
//     min(limit, Pow2(|values|)) without advancing further.
//
// Not modelled: Go's iter.Seq callback mechanics beyond early-stop prefix
// count, and memory-allocation independence (Dafny seq values are immutable).

module SetUtilModel {

  // -------------------------------------------------------------------------
  // 1. Odometer Cartesian product
  // -------------------------------------------------------------------------

  function ProductLens<T>(inputs: seq<seq<T>>): nat
    decreases |inputs|
  {
    if |inputs| == 0 then 1
    else |inputs[0]| * ProductLens(inputs[1..])
  }

  predicate AllNonEmpty<T>(inputs: seq<seq<T>>) {
    forall i :: 0 <= i < |inputs| ==> |inputs[i]| > 0
  }

  lemma ProductLensPos<T>(inputs: seq<seq<T>>)
    requires AllNonEmpty(inputs)
    ensures ProductLens(inputs) >= 1
    decreases |inputs|
  {
    if |inputs| > 0 {
      ProductLensPos(inputs[1..]);
    }
  }

  predicate ValidIdx<T>(inputs: seq<seq<T>>, idxs: seq<nat>) {
    |idxs| == |inputs| && forall i :: 0 <= i < |inputs| ==> idxs[i] < |inputs[i]|
  }

  // Mixed-radix odometer rank of a valid index vector.
  function OdometerRank<T>(inputs: seq<seq<T>>, idxs: seq<nat>): nat
    requires ValidIdx(inputs, idxs)
    decreases |inputs|
  {
    if |inputs| == 0 then 0
    else idxs[0] * ProductLens(inputs[1..]) + OdometerRank(inputs[1..], idxs[1..])
  }

  lemma OdometerRankBound<T>(inputs: seq<seq<T>>, idxs: seq<nat>)
    requires ValidIdx(inputs, idxs) && AllNonEmpty(inputs)
    ensures OdometerRank(inputs, idxs) < ProductLens(inputs)
    decreases |inputs|
  {
    if |inputs| > 0 {
      OdometerRankBound(inputs[1..], idxs[1..]);
      var p := ProductLens(inputs[1..]);
      assert idxs[0] + 1 <= |inputs[0]|;
      assert (idxs[0] + 1) * p <= |inputs[0]| * p;
    }
  }

  lemma OdometerRankZero<T>(inputs: seq<seq<T>>, idxs: seq<nat>)
    requires ValidIdx(inputs, idxs) && forall i :: 0 <= i < |idxs| ==> idxs[i] == 0
    ensures OdometerRank(inputs, idxs) == 0
    decreases |inputs|
  {
    if |inputs| > 0 {
      OdometerRankZero(inputs[1..], idxs[1..]);
    }
  }

  // Strict lexicographic order on equal-length index vectors.
  predicate LexLt(a: seq<nat>, b: seq<nat>)
    requires |a| == |b|
  {
    exists p :: 0 <= p < |a| && (forall j :: 0 <= j < p ==> a[j] == b[j]) && a[p] < b[p]
  }

  // Lower rank implies strictly smaller lexicographic order.
  lemma {:induction false} RankLtImpliesLexLt<T>(inputs: seq<seq<T>>, a: seq<nat>, b: seq<nat>)
    requires ValidIdx(inputs, a) && ValidIdx(inputs, b) && AllNonEmpty(inputs)
    requires OdometerRank(inputs, a) < OdometerRank(inputs, b)
    ensures LexLt(a, b)
    decreases |inputs|
  {
    if |inputs| > 0 {
      var p := ProductLens(inputs[1..]);
      OdometerRankBound(inputs[1..], a[1..]);
      OdometerRankBound(inputs[1..], b[1..]);
      if a[0] < b[0] {
        assert 0 < |a| && (forall j :: 0 <= j < 0 ==> a[j] == b[j]) && a[0] < b[0];
      } else if a[0] == b[0] {
        RankLtImpliesLexLt(inputs[1..], a[1..], b[1..]);
        var q: nat :| q < |a[1..]| && (forall j :: 0 <= j < q ==> a[1..][j] == b[1..][j]) && a[1..][q] < b[1..][q];
        assert q + 1 < |a| && (forall j :: 0 <= j < q + 1 ==> a[j] == b[j]) && a[q + 1] < b[q + 1];
      } else {
        var diff: nat := a[0] - (b[0] + 1);
        assert a[0] == b[0] + 1 + diff;
        assert a[0] * p == b[0] * p + p + diff * p;
        assert OdometerRank(inputs, a) >= b[0] * p + p;
        assert OdometerRank(inputs, b) < b[0] * p + p;
        assert false;
      }
    }
  }

  // Odometer step on suffix from position pos: carries from right to left.
  lemma {:induction false} OdometerCarryStep<T>(inputs: seq<seq<T>>, idxs: seq<nat>, next: seq<nat>, pos: nat)
    requires AllNonEmpty(inputs) && ValidIdx(inputs, idxs) && ValidIdx(inputs, next)
    requires pos < |inputs|
    requires forall j :: 0 <= j < pos ==> next[j] == idxs[j]
    requires next[pos] == idxs[pos] + 1
    requires forall j :: pos < j < |inputs| ==> idxs[j] == |inputs[j]| - 1 && next[j] == 0
    ensures OdometerRank(inputs, next) == OdometerRank(inputs, idxs) + 1
    decreases |inputs|
  {
    var p := ProductLens(inputs[1..]);
    if pos == 0 {
      OdometerRankMax(inputs[1..], idxs[1..]);
      OdometerRankZero(inputs[1..], next[1..]);
      assert next[0] * p == idxs[0] * p + p;
    } else {
      OdometerCarryStep(inputs[1..], idxs[1..], next[1..], pos - 1);
    }
  }

  lemma OdometerRankMax<T>(inputs: seq<seq<T>>, idxs: seq<nat>)
    requires AllNonEmpty(inputs) && ValidIdx(inputs, idxs)
    requires forall j :: 0 <= j < |inputs| ==> idxs[j] == |inputs[j]| - 1
    ensures OdometerRank(inputs, idxs) + 1 == ProductLens(inputs)
    decreases |inputs|
  {
    if |inputs| > 0 {
      OdometerRankMax(inputs[1..], idxs[1..]);
    }
  }

  function BuildTuple<T>(inputs: seq<seq<T>>, idxs: seq<nat>): seq<T>
    requires ValidIdx(inputs, idxs)
  {
    seq(|inputs|, i requires 0 <= i < |inputs| => inputs[i][idxs[i]])
  }

  // Go's Cartesian(inputs...) with optional early-stop limit (limit < 0 means full).
  method {:vcs_split_on_every_assert} Cartesian<T>(inputs: seq<seq<T>>, limit: int)
    returns (tuples: seq<seq<T>>, ghost idxsSeq: seq<seq<nat>>)
    ensures |tuples| == |idxsSeq|
    ensures |inputs| == 0 ==> (tuples == (if limit == 0 then [] else [[]]))
    ensures !AllNonEmpty(inputs) ==> tuples == []
    ensures |inputs| > 0 && AllNonEmpty(inputs) ==>
              |tuples| == (if limit < 0 || limit >= ProductLens(inputs) then ProductLens(inputs) else limit) &&
              (forall r :: 0 <= r < |tuples| ==>
                ValidIdx(inputs, idxsSeq[r]) &&
                OdometerRank(inputs, idxsSeq[r]) == r &&
                tuples[r] == BuildTuple(inputs, idxsSeq[r])) &&
              (forall a, b :: 0 <= a < b < |idxsSeq| ==> LexLt(idxsSeq[a], idxsSeq[b]))
  {
    tuples := [];
    idxsSeq := [];
    if |inputs| == 0 {
      if limit != 0 {
        tuples := [[]];
        idxsSeq := [[]];
      }
      return;
    }
    var c := 0;
    while c < |inputs|
      invariant 0 <= c <= |inputs|
      invariant forall i :: 0 <= i < c ==> |inputs[i]| > 0
      decreases |inputs| - c
    {
      if |inputs[c]| == 0 {
        return [], [];
      }
      c := c + 1;
    }
    ProductLensPos(inputs);
    var total := ProductLens(inputs);
    if limit == 0 {
      return [], [];
    }

    var indexes: seq<nat> := seq(|inputs|, i => 0);
    OdometerRankZero(inputs, indexes);
    var rank: nat := 0;

    while true
      invariant ValidIdx(inputs, indexes)
      invariant rank == OdometerRank(inputs, indexes) && rank < total
      invariant |tuples| == rank && |idxsSeq| == rank
      invariant limit < 0 || rank < limit
      invariant forall r :: 0 <= r < rank ==>
                  ValidIdx(inputs, idxsSeq[r]) &&
                  OdometerRank(inputs, idxsSeq[r]) == r &&
                  tuples[r] == BuildTuple(inputs, idxsSeq[r])
      decreases total - rank
    {
      var tuple := BuildTuple(inputs, indexes);
      tuples := tuples + [tuple];
      idxsSeq := idxsSeq + [indexes];
      rank := rank + 1;
      if limit >= 0 && rank == limit {
        break;
      }
      // Advance odometer right-to-left (exact Go loop).
      ghost var oldIndexes := indexes;
      var pos: int := |indexes| - 1;
      var done := false;
      while true
        invariant 0 <= pos < |indexes|
        invariant |indexes| == |inputs|
        invariant forall j :: 0 <= j <= pos ==> indexes[j] == oldIndexes[j]
        invariant forall j :: pos < j < |inputs| ==> oldIndexes[j] == |inputs[j]| - 1 && indexes[j] == 0
        decreases pos + 1
      {
        if indexes[pos] + 1 < |inputs[pos]| {
          indexes := indexes[pos := indexes[pos] + 1];
          OdometerCarryStep(inputs, oldIndexes, indexes, pos as nat);
          break;
        }
        indexes := indexes[pos := 0];
        pos := pos - 1;
        if pos < 0 {
          OdometerRankMax(inputs, oldIndexes);
          done := true;
          break;
        }
      }
      if done {
        break;
      }
      OdometerRankBound(inputs, indexes);
    }

    forall a, b | 0 <= a < b < |idxsSeq|
      ensures LexLt(idxsSeq[a], idxsSeq[b])
    {
      RankLtImpliesLexLt(inputs, idxsSeq[a], idxsSeq[b]);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Binary-inclusion PowerSet
  // -------------------------------------------------------------------------

  function {:opaque} Pow2(n: nat): nat
    ensures Pow2(n) >= 1
    decreases n
  {
    if n == 0 then 1 else 2 * Pow2(n - 1)
  }

  lemma Pow2Unfold(n: nat)
    ensures Pow2(n) == (if n == 0 then 1 else 2 * Pow2(n - 1))
  {
    reveal Pow2();
  }

  // LSB-first binary value of boolean inclusion mask.
  function BitMaskVal(inc: seq<bool>): nat
    decreases |inc|
  {
    if |inc| == 0 then 0
    else (if inc[0] then 1 else 0) + 2 * BitMaskVal(inc[1..])
  }

  lemma BitMaskBound(inc: seq<bool>)
    ensures BitMaskVal(inc) < Pow2(|inc|)
    decreases |inc|
  {
    Pow2Unfold(|inc|);
    if |inc| > 0 {
      BitMaskBound(inc[1..]);
    }
  }

  lemma BitMaskZero(inc: seq<bool>)
    requires forall i :: 0 <= i < |inc| ==> !inc[i]
    ensures BitMaskVal(inc) == 0
    decreases |inc|
  {
    if |inc| > 0 {
      BitMaskZero(inc[1..]);
    }
  }

  lemma BitMaskAllTrue(inc: seq<bool>)
    requires forall i :: 0 <= i < |inc| ==> inc[i]
    ensures BitMaskVal(inc) + 1 == Pow2(|inc|)
    decreases |inc|
  {
    Pow2Unfold(|inc|);
    if |inc| > 0 {
      BitMaskAllTrue(inc[1..]);
    }
  }

  // Flipping bits 0..pos-1 from true to false and bit pos from false to true
  // increments BitMaskVal by exactly 1.
  lemma BitMaskIncStep(oldInc: seq<bool>, newInc: seq<bool>, pos: nat)
    requires |oldInc| == |newInc| && pos < |oldInc|
    requires forall j :: 0 <= j < pos ==> oldInc[j] && !newInc[j]
    requires !oldInc[pos] && newInc[pos]
    requires forall j :: pos < j < |oldInc| ==> newInc[j] == oldInc[j]
    ensures BitMaskVal(newInc) == BitMaskVal(oldInc) + 1
    decreases pos
  {
    if pos == 0 {
      assert oldInc[1..] == newInc[1..];
    } else {
      BitMaskIncStep(oldInc[1..], newInc[1..], pos - 1);
    }
  }

  function BuildSubset<T>(values: seq<T>, inc: seq<bool>): seq<T>
    requires |values| == |inc|
    decreases |values|
  {
    if |values| == 0 then []
    else (if inc[0] then [values[0]] else []) + BuildSubset(values[1..], inc[1..])
  }

  // Go's PowerSet(values) with optional early-stop limit (limit < 0 means full).
  method {:vcs_split_on_every_assert} PowerSet<T>(values: seq<T>, limit: int)
    returns (subsets: seq<seq<T>>, ghost masks: seq<seq<bool>>)
    ensures |subsets| == |masks|
    ensures |subsets| == (if limit < 0 || limit >= Pow2(|values|) then Pow2(|values|) else limit)
    ensures forall r :: 0 <= r < |subsets| ==>
              |masks[r]| == |values| &&
              BitMaskVal(masks[r]) == r &&
              subsets[r] == BuildSubset(values, masks[r])
    ensures forall a, b :: 0 <= a < b < |masks| ==> masks[a] != masks[b]
  {
    subsets := [];
    masks := [];
    var total := Pow2(|values|);
    if limit == 0 {
      return [], [];
    }
    var included: seq<bool> := seq(|values|, i => false);
    BitMaskZero(included);
    var rank: nat := 0;

    while true
      invariant |included| == |values|
      invariant rank == BitMaskVal(included) && rank < total
      invariant |subsets| == rank && |masks| == rank
      invariant limit < 0 || rank < limit
      invariant forall r :: 0 <= r < rank ==>
                  |masks[r]| == |values| &&
                  BitMaskVal(masks[r]) == r &&
                  subsets[r] == BuildSubset(values, masks[r])
      decreases total - rank
    {
      var sub := BuildSubset(values, included);
      subsets := subsets + [sub];
      masks := masks + [included];
      rank := rank + 1;
      if limit >= 0 && rank == limit {
        break;
      }
      // LSB-first binary counter increment (exact Go loop).
      ghost var oldInc := included;
      var pos: nat := 0;
      var done := false;
      while true
        invariant 0 <= pos <= |values| && |included| == |values|
        invariant forall j :: 0 <= j < pos ==> oldInc[j] && !included[j]
        invariant forall j :: pos <= j < |values| ==> included[j] == oldInc[j]
        decreases |values| - pos
      {
        if pos == |values| {
          BitMaskAllTrue(oldInc);
          done := true;
          break;
        }
        var flipped := !included[pos];
        included := included[pos := flipped];
        if flipped {
          BitMaskIncStep(oldInc, included, pos);
          break;
        }
        pos := pos + 1;
      }
      if done {
        break;
      }
      BitMaskBound(included);
    }
  }
}
