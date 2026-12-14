module CountMinDDSketch {
  function Minimum(values: seq<nat>): nat
    requires |values| > 0
    ensures Minimum(values) in values
    ensures forall index :: 0 <= index < |values| ==> Minimum(values) <= values[index]
    decreases |values|
  {
    if |values| == 1 then values[0]
    else
      var rest := Minimum(values[1..]);
      if values[0] < rest then values[0] else rest
  }

  function CellsAt(cells: seq<nat>, positions: seq<nat>): seq<nat>
    requires forall index :: 0 <= index < |positions| ==> positions[index] < |cells|
  {
    if |positions| == 0 then [] else [cells[positions[0]]] + CellsAt(cells, positions[1..])
  }

  lemma MinimumLowerBound(values: seq<nat>, actual: nat)
    requires |values| > 0
    requires forall index :: 0 <= index < |values| ==> actual <= values[index]
    ensures actual <= Minimum(values)
  {
    if |values| > 1 {
      MinimumLowerBound(values[1..], actual);
    }
  }

  predicate CanAdd(current: nat, increment: nat, maximum: nat)
  {
    current <= maximum && increment <= maximum - current
  }

  function Totals(counts: seq<nat>): nat
  {
    if |counts| == 0 then 0 else counts[0] + Totals(counts[1..])
  }

  function MergeCounts(left: seq<nat>, right: seq<nat>): seq<nat>
    requires |left| == |right|
    ensures |MergeCounts(left, right)| == |left|
  {
    if |left| == 0 then [] else [left[0] + right[0]] + MergeCounts(left[1..], right[1..])
  }

  lemma MergeTotal(left: seq<nat>, right: seq<nat>)
    requires |left| == |right|
    ensures Totals(MergeCounts(left, right)) == Totals(left) + Totals(right)
  {
  }

  function Rank(quantile: nat, count: nat): nat
    requires quantile <= 1000 && count > 0
    ensures Rank(quantile, count) < count
  {
    quantile * (count - 1) / 1000
  }

  function SelectIndex(counts: seq<nat>, rank: nat): nat
    requires rank < Totals(counts)
    ensures SelectIndex(counts, rank) < |counts|
    ensures counts[SelectIndex(counts, rank)] > 0
    decreases |counts|
  {
    if rank < counts[0] then 0 else 1 + SelectIndex(counts[1..], rank - counts[0])
  }

  lemma SelectedBucket(counts: seq<nat>, rank: nat)
    requires rank < Totals(counts)
    ensures var index := SelectIndex(counts, rank);
      index < |counts| && counts[index] > 0
  {
  }

  method CheckModel()
  {
    MergeTotal([2, 3], [1, 4]);
    assert Totals(MergeCounts([2, 3], [1, 4])) == 10;
    assert Rank(500, 5) == 2;
    SelectedBucket([2, 1, 2], 3);
    assert SelectIndex([2, 1, 2], 3) == 2;
    assert Minimum([9, 4, 7]) == 4;
    MinimumLowerBound([9, 4, 7], 4);
    assert CanAdd(10, 5, 15) && !CanAdd(10, 6, 15);
  }
}
