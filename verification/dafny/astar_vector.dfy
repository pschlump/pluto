module AstarVector {
  function Relax(previous: int, current: nat, cost: nat): int
    ensures previous >= 0 ==> Relax(previous, current, cost) <= previous
    ensures Relax(previous, current, cost) >= 0
  {
    if previous < 0 || current + cost < previous then current + cost else previous
  }

  function PathCost(edges: seq<nat>): nat
  {
    if |edges| == 0 then 0 else edges[0] + PathCost(edges[1..])
  }

  predicate Stale(entryCost: int, bestCost: int)
  {
    bestCost >= 0 && entryCost != bestCost
  }

  function FrontierPriority(cost: nat, heuristic: nat): nat { cost + heuristic }

  predicate Better(distanceA: int, firstA: int, distanceB: int, firstB: int)
    requires distanceA >= 0 && distanceB >= 0
  {
    distanceA < distanceB || (distanceA == distanceB && firstA < firstB)
  }

  lemma BetterTransitive(a: int, af: int, b: int, bf: int, c: int, cf: int)
    requires a >= 0 && b >= 0 && c >= 0
    requires Better(a, af, b, bf) && Better(b, bf, c, cf)
    ensures Better(a, af, c, cf)
  {
  }

  function SquaredDistance(a: seq<int>, b: seq<int>): nat
    requires |a| == |b|
    decreases |a|
  {
    if |a| == 0 then 0
    else (a[0] - b[0]) * (a[0] - b[0]) + SquaredDistance(a[1..], b[1..])
  }

  lemma IdenticalDistance(a: seq<int>)
    ensures SquaredDistance(a, a) == 0
  {
    if |a| > 0 {
      IdenticalDistance(a[1..]);
    }
  }

  lemma Reopening()
    ensures Relax(Relax(-1, 0, 4), 1, 2) == 3
  {
  }

  function NearestIndex(part: seq<int>, centers: seq<seq<int>>): nat
    requires |centers| > 0
    requires forall center :: center in centers ==> |center| == |part|
    ensures NearestIndex(part, centers) < |centers|
    decreases |centers|
  {
    if |centers| == 1 then 0
    else
      var tail := NearestIndex(part, centers[1..]);
      if SquaredDistance(part, centers[0]) <= SquaredDistance(part, centers[1..][tail]) then 0
      else tail + 1
  }

  lemma NearestIndexProperties(part: seq<int>, centers: seq<seq<int>>)
    requires |centers| > 0
    requires forall center :: center in centers ==> |center| == |part|
    ensures NearestIndex(part, centers) < |centers|
    ensures forall j :: 0 <= j < |centers| ==>
      SquaredDistance(part, centers[NearestIndex(part, centers)]) <= SquaredDistance(part, centers[j])
    ensures forall j :: 0 <= j < NearestIndex(part, centers) ==>
      SquaredDistance(part, centers[NearestIndex(part, centers)]) < SquaredDistance(part, centers[j])
  {
    if |centers| > 1 {
      NearestIndexProperties(part, centers[1..]);
      var nearest := NearestIndex(part, centers);
      forall j | 0 <= j < |centers|
        ensures SquaredDistance(part, centers[nearest]) <= SquaredDistance(part, centers[j])
      {
        if j > 0 {
          assert centers[1..][j-1] == centers[j];
        }
      }
      forall j | 0 <= j < nearest
        ensures SquaredDistance(part, centers[nearest]) < SquaredDistance(part, centers[j])
      {
        if j > 0 {
          assert centers[1..][j-1] == centers[j];
        }
      }
    }
  }

  function DecodeCenter(centers: seq<seq<int>>, code: nat): seq<int>
    requires code < |centers|
  {
    centers[code]
  }

  lemma DecodeNearest(part: seq<int>, centers: seq<seq<int>>)
    requires |centers| > 0
    requires forall center :: center in centers ==> |center| == |part|
    ensures DecodeCenter(centers, NearestIndex(part, centers)) == centers[NearestIndex(part, centers)]
  {
    NearestIndexProperties(part, centers);
  }

  method CheckModel()
  {
    IdenticalDistance([2, -3, 5]);
    BetterTransitive(1, 0, 2, 0, 2, 1);
    Reopening();
    NearestIndexProperties([9], [[0], [10], [20]]);
    assert NearestIndex([9], [[0], [10], [20]]) == 1;
    assert NearestIndex([5], [[0], [10]]) == 0;
    assert DecodeCenter([[0], [10]], 1) == [10];
    assert PathCost([1, 2, 1]) == 4;
    assert Stale(5, 3);
    assert FrontierPriority(3, 0) == 3;
  }
}
