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

  method CheckModel()
  {
    IdenticalDistance([2, -3, 5]);
    BetterTransitive(1, 0, 2, 0, 2, 1);
    Reopening();
    assert PathCost([1, 2, 1]) == 4;
    assert Stale(5, 3);
    assert FrontierPriority(3, 0) == 3;
  }
}
