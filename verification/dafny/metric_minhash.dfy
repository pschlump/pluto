module MetricMinHash {
  function Abs(value: int): nat
  {
    if value < 0 then -value else value
  }

  predicate Prune(edge: nat, distance: nat, radius: nat)
  {
    Abs(edge - distance) <= radius
  }

  lemma PruningComplete(queryNode: nat, nodeChild: nat, queryChild: nat, radius: nat)
    requires queryChild <= queryNode + nodeChild
    requires queryNode <= queryChild + nodeChild
    requires nodeChild <= queryNode + queryChild
    requires queryChild <= radius
    ensures Prune(nodeChild, queryNode, radius)
  {
    if nodeChild >= queryNode {
      assert nodeChild - queryNode <= queryChild;
    } else {
      assert queryNode - nodeChild <= queryChild;
    }
  }

  function EqualCount(left: seq<nat>, right: seq<nat>): nat
    requires |left| == |right|
    ensures EqualCount(left, right) <= |left|
  {
    if |left| == 0 then 0
    else (if left[0] == right[0] then 1 else 0) + EqualCount(left[1..], right[1..])
  }

  function EmptySimilarity(leftEmpty: bool, rightEmpty: bool): nat
  {
    if leftEmpty && rightEmpty then 1 else 0
  }

  predicate BandEqual(left: seq<nat>, right: seq<nat>, band: nat, rows: nat)
    requires |left| == |right|
  {
    band * rows + rows <= |left| &&
    left[band * rows .. band * rows + rows] == right[band * rows .. band * rows + rows]
  }

  predicate AnyBand(left: seq<nat>, right: seq<nat>, bands: nat, rows: nat)
    requires |left| == |right|
  {
    exists band :: 0 <= band < bands && BandEqual(left, right, band, rows)
  }

  lemma SharedBandIsCandidate(left: seq<nat>, right: seq<nat>, bands: nat, rows: nat, band: nat)
    requires |left| == |right|
    requires band < bands && BandEqual(left, right, band, rows)
    ensures AnyBand(left, right, bands, rows)
  {
  }

  predicate ResultBefore(leftDistance: nat, leftOrder: nat, rightDistance: nat, rightOrder: nat)
  {
    leftDistance < rightDistance || (leftDistance == rightDistance && leftOrder < rightOrder)
  }

  lemma ResultOrderTransitive(d1: nat, o1: nat, d2: nat, o2: nat, d3: nat, o3: nat)
    requires ResultBefore(d1, o1, d2, o2) && ResultBefore(d2, o2, d3, o3)
    ensures ResultBefore(d1, o1, d3, o3)
  {
  }

  method CheckModel()
  {
    PruningComplete(6, 4, 2, 2);
    SharedBandIsCandidate([4, 8, 15, 16], [4, 8, 23, 42], 2, 2, 0);
    assert EqualCount([4, 8, 15], [4, 8, 15]) == 3;
    assert EmptySimilarity(true, true) == 1;
    assert EmptySimilarity(true, false) == 0;
    ResultOrderTransitive(1, 0, 1, 2, 2, 0);
  }
}
