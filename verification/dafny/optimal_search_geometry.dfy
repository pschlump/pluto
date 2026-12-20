module OptimalSearchGeometry {
  function Sum(xs: seq<int>): int {
    if |xs| == 0 then 0 else xs[0] + Sum(xs[1..])
  }

  function Weight(successful: seq<int>, gaps: seq<int>, i: nat, j: nat): int
    requires i <= j <= |successful|
    requires |gaps| == |successful| + 1
  {
    Sum(successful[i..j]) + Sum(gaps[i..j+1])
  }

  function RootCandidate(successful: seq<int>, gaps: seq<int>, i: nat, j: nat, root: nat): int
    requires i <= root < j <= |successful|
    requires |gaps| == |successful| + 1
    decreases j - i, 0
  {
    OptimalCost(successful, gaps, i, root) + OptimalCost(successful, gaps, root + 1, j)
  }

  function BestCandidate(successful: seq<int>, gaps: seq<int>, i: nat, j: nat, root: nat): int
    requires i <= root < j <= |successful|
    requires |gaps| == |successful| + 1
    decreases j - i, 1, j - root
  {
    if root + 1 == j then RootCandidate(successful, gaps, i, j, root)
    else
      var rest := BestCandidate(successful, gaps, i, j, root + 1);
      var current := RootCandidate(successful, gaps, i, j, root);
      if current <= rest then current else rest
  }

  function LowestRoot(successful: seq<int>, gaps: seq<int>, i: nat, j: nat, root: nat): nat
    requires i <= root < j <= |successful|
    requires |gaps| == |successful| + 1
    decreases j - root
  {
    if root + 1 == j then root
    else if RootCandidate(successful, gaps, i, j, root) <= BestCandidate(successful, gaps, i, j, root + 1)
    then root else LowestRoot(successful, gaps, i, j, root + 1)
  }

  function OptimalCost(successful: seq<int>, gaps: seq<int>, i: nat, j: nat): int
    requires i <= j <= |successful|
    requires |gaps| == |successful| + 1
    decreases j - i, 2
  {
    if i == j then 0
    else Weight(successful, gaps, i, j) + BestCandidate(successful, gaps, i, j, i)
  }

  lemma LowestRootCorrect(successful: seq<int>, gaps: seq<int>, i: nat, j: nat, root: nat)
    requires i <= root < j <= |successful|
    requires |gaps| == |successful| + 1
    ensures i <= LowestRoot(successful, gaps, i, j, root) < j
    ensures RootCandidate(successful, gaps, i, j, LowestRoot(successful, gaps, i, j, root)) == BestCandidate(successful, gaps, i, j, root)
    ensures forall r :: root <= r < j ==> BestCandidate(successful, gaps, i, j, root) <= RootCandidate(successful, gaps, i, j, r)
    ensures forall r :: root <= r < LowestRoot(successful, gaps, i, j, root) ==> BestCandidate(successful, gaps, i, j, root) < RootCandidate(successful, gaps, i, j, r)
    decreases j - root
  {
    if root + 1 < j {
      LowestRootCorrect(successful, gaps, i, j, root + 1);
    }
  }

  lemma EmptyIntervalCost(successful: seq<int>, gaps: seq<int>, i: nat)
    requires i <= |successful|
    requires |gaps| == |successful| + 1
    ensures OptimalCost(successful, gaps, i, i) == 0
  {}

  datatype Tree = Empty | Node(root: nat, left: Tree, right: Tree)

  function BuildTree(successful: seq<int>, gaps: seq<int>, i: nat, j: nat): Tree
    requires i <= j <= |successful|
    requires |gaps| == |successful| + 1
    decreases j - i
  {
    if i == j then Empty
    else
      LowestRootCorrect(successful, gaps, i, j, i);
      var root := LowestRoot(successful, gaps, i, j, i);
      Node(root, BuildTree(successful, gaps, i, root), BuildTree(successful, gaps, root + 1, j))
  }

  predicate ValidShape(tree: Tree, i: nat, j: nat) {
    match tree
    case Empty => i == j
    case Node(root, left, right) => i <= root < j && ValidShape(left, i, root) && ValidShape(right, root + 1, j)
  }

  function NodeCount(tree: Tree): nat {
    match tree
    case Empty => 0
    case Node(_, left, right) => 1 + NodeCount(left) + NodeCount(right)
  }

  lemma BuildTreeCorrect(successful: seq<int>, gaps: seq<int>, i: nat, j: nat)
    requires i <= j <= |successful|
    requires |gaps| == |successful| + 1
    ensures ValidShape(BuildTree(successful, gaps, i, j), i, j)
    ensures NodeCount(BuildTree(successful, gaps, i, j)) == j - i
    decreases j - i
  {
    if i < j {
      LowestRootCorrect(successful, gaps, i, j, i);
      var root := LowestRoot(successful, gaps, i, j, i);
      BuildTreeCorrect(successful, gaps, i, root);
      BuildTreeCorrect(successful, gaps, root + 1, j);
    }
  }

  predicate ValidCostTable(cost: seq<seq<seq<int>>>, n: nat) {
    |cost| == n && forall i :: 0 <= i < n ==>
      |cost[i]| == n && forall j :: 0 <= j < n ==> |cost[i][j]| == n
  }

  function PolygonCandidate(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat, k: nat): int
    requires n > 0 && ValidCostTable(cost, n)
    requires 0 <= i < k < j < n
    decreases j - i, 0
  {
    PolygonCost(cost, n, i, k) + PolygonCost(cost, n, k, j) + cost[i][k][j]
  }

  function BestPolygonCandidate(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat, k: nat): int
    requires n > 0 && ValidCostTable(cost, n)
    requires 0 <= i < k < j < n
    decreases j - i, 1, j - k
  {
    if k + 1 == j then PolygonCandidate(cost, n, i, j, k)
    else
      var current := PolygonCandidate(cost, n, i, j, k);
      var rest := BestPolygonCandidate(cost, n, i, j, k + 1);
      if current <= rest then current else rest
  }

  function LowestPolygonRoot(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat, k: nat): nat
    requires n > 0 && ValidCostTable(cost, n)
    requires 0 <= i < k < j < n
    decreases j - k
  {
    if k + 1 == j then k
    else if PolygonCandidate(cost, n, i, j, k) <= BestPolygonCandidate(cost, n, i, j, k + 1)
    then k else LowestPolygonRoot(cost, n, i, j, k + 1)
  }

  function PolygonCost(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat): int
    requires n > 0 && ValidCostTable(cost, n)
    requires i <= j < n
    decreases j - i, 2
  {
    if j - i < 2 then 0 else BestPolygonCandidate(cost, n, i, j, i + 1)
  }

  lemma LowestPolygonRootCorrect(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat, k: nat)
    requires n > 0 && ValidCostTable(cost, n)
    requires 0 <= i < k < j < n
    ensures i < LowestPolygonRoot(cost, n, i, j, k) < j
    ensures PolygonCandidate(cost, n, i, j, LowestPolygonRoot(cost, n, i, j, k)) == BestPolygonCandidate(cost, n, i, j, k)
    ensures forall r :: k <= r < j ==> BestPolygonCandidate(cost, n, i, j, k) <= PolygonCandidate(cost, n, i, j, r)
    decreases j - k
  {
    if k + 1 < j {
      LowestPolygonRootCorrect(cost, n, i, j, k + 1);
    }
  }

  datatype Triangulation = Edge | Triangle(root: nat, left: Triangulation, right: Triangulation)

  function BuildTriangulation(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat): Triangulation
    requires n > 0 && ValidCostTable(cost, n)
    requires i <= j < n
    decreases j - i
  {
    if j - i < 2 then Edge
    else
      LowestPolygonRootCorrect(cost, n, i, j, i + 1);
      var root := LowestPolygonRoot(cost, n, i, j, i + 1);
      Triangle(root, BuildTriangulation(cost, n, i, root), BuildTriangulation(cost, n, root, j))
  }

  function TriangleCount(triangulation: Triangulation): nat {
    match triangulation
    case Edge => 0
    case Triangle(_, left, right) => 1 + TriangleCount(left) + TriangleCount(right)
  }

  lemma TriangulationCount(cost: seq<seq<seq<int>>>, n: nat, i: nat, j: nat)
    requires n > 0 && ValidCostTable(cost, n)
    requires i <= j < n
    ensures TriangleCount(BuildTriangulation(cost, n, i, j)) == if j - i < 2 then 0 else j - i - 1
    decreases j - i
  {
    if j - i >= 2 {
      LowestPolygonRootCorrect(cost, n, i, j, i + 1);
      var root := LowestPolygonRoot(cost, n, i, j, i + 1);
      TriangulationCount(cost, n, i, root);
      TriangulationCount(cost, n, root, j);
    }
  }

  predicate RoutePermutation(route: seq<int>, n: nat) {
    |route| == n && (forall i :: 0 <= i < n ==> 0 <= route[i] < n) &&
    (forall i, j :: 0 <= i < j < n ==> route[i] != route[j])
  }

  predicate ValidDistanceTable(dist: seq<seq<int>>, n: nat) {
    |dist| == n && forall i :: 0 <= i < n ==> |dist[i]| == n
  }

  function PathCost(dist: seq<seq<int>>, n: nat, route: seq<int>, start: nat): int
    requires n > 0 && ValidDistanceTable(dist, n)
    requires start < n && |route| > 0
    requires forall i :: 0 <= i < |route| ==> 0 <= route[i] < n
    decreases |route|
  {
    if |route| == 1 then dist[route[0]][start]
    else dist[route[0]][route[1]] + PathCost(dist, n, route[1..], start)
  }

  function TourCost(dist: seq<seq<int>>, n: nat, route: seq<int>): int
    requires n > 0 && ValidDistanceTable(dist, n)
    requires RoutePermutation(route, n)
  {
    PathCost(dist, n, route, route[0])
  }

  predicate LexLess(a: seq<int>, b: seq<int>) {
    exists k :: 0 <= k < |a| && 0 <= k < |b| &&
      (forall i :: 0 <= i < k ==> a[i] == b[i]) && a[k] < b[k]
  }

  function BestTourCost(dist: seq<seq<int>>, n: nat, tours: seq<seq<int>>): int
    requires n > 0 && ValidDistanceTable(dist, n)
    requires |tours| > 0
    requires forall tour :: tour in tours ==> RoutePermutation(tour, n)
    decreases tours
  {
    if |tours| == 1 then TourCost(dist, n, tours[0])
    else
      var head := TourCost(dist, n, tours[0]);
      var tail := BestTourCost(dist, n, tours[1..]);
      if head <= tail then head else tail
  }

  lemma BestTourCostCorrect(dist: seq<seq<int>>, n: nat, tours: seq<seq<int>>) returns (best: seq<int>)
    requires n > 0 && ValidDistanceTable(dist, n)
    requires |tours| > 0
    requires forall tour :: tour in tours ==> RoutePermutation(tour, n)
    ensures best in tours && TourCost(dist, n, best) == BestTourCost(dist, n, tours)
    ensures exists tour :: tour in tours && TourCost(dist, n, tour) == BestTourCost(dist, n, tours)
    ensures forall tour :: tour in tours ==> BestTourCost(dist, n, tours) <= TourCost(dist, n, tour)
    decreases tours
  {
    if |tours| == 1 {
      best := tours[0];
      return;
    }
    var tailBest := BestTourCostCorrect(dist, n, tours[1..]);
    var headCost := TourCost(dist, n, tours[0]);
    var tailCost := TourCost(dist, n, tailBest);
    if headCost <= tailCost {
      best := tours[0];
      assert BestTourCost(dist, n, tours) == headCost;
      assert forall tour :: tour in tours[1..] ==> headCost <= TourCost(dist, n, tour);
    } else {
      best := tailBest;
      assert best in tours;
      assert BestTourCost(dist, n, tours) == tailCost;
      assert tailCost < headCost;
    }
  }

  lemma BranchAndBoundPrune(bound: int, incumbent: int, completion: int)
    requires bound <= completion
    requires bound > incumbent
    ensures completion > incumbent
  {}
}
