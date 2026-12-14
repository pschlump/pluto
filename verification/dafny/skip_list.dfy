module SkipList {
  predicate Increasing(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] < xs[j]
  }

  function LowerBound(xs: seq<int>, key: int): nat
    ensures LowerBound(xs, key) <= |xs|
  {
    if xs == [] then 0
    else if xs[0] < key then 1 + LowerBound(xs[1..], key)
    else 0
  }

  function UpperBound(xs: seq<int>, key: int): nat
    ensures UpperBound(xs, key) <= |xs|
  {
    if xs == [] then 0
    else if xs[0] <= key then 1 + UpperBound(xs[1..], key)
    else 0
  }

  lemma BoundsSorted(xs: seq<int>, key: int)
    requires Increasing(xs)
    ensures forall i :: 0 <= i < LowerBound(xs, key) ==> xs[i] < key
    ensures forall i :: LowerBound(xs, key) <= i < |xs| ==> xs[i] >= key
    ensures forall i :: 0 <= i < UpperBound(xs, key) ==> xs[i] <= key
    ensures forall i :: UpperBound(xs, key) <= i < |xs| ==> xs[i] > key
  {
    if xs != [] {
      BoundsSorted(xs[1..], key);
    }
  }

  lemma BoundsOrder(xs: seq<int>, lo: int, hi: int)
    requires lo <= hi
    ensures LowerBound(xs, lo) <= UpperBound(xs, hi)
  {
    if xs != [] {
      BoundsOrder(xs[1..], lo, hi);
    }
  }

  function Put(xs: seq<int>, key: int): seq<int>
    requires Increasing(xs)
    ensures Increasing(Put(xs, key))
    ensures xs != [] && xs[0] <= key ==> Put(xs, key) != [] && Put(xs, key)[0] == xs[0]
    ensures forall x :: x in Put(xs, key) <==> x == key || x in xs
  {
    if xs == [] then [key]
    else if key < xs[0] then [key] + xs
    else if key == xs[0] then xs
    else [xs[0]] + Put(xs[1..], key)
  }

  function Delete(xs: seq<int>, key: int): seq<int>
    requires Increasing(xs)
    ensures Increasing(Delete(xs, key))
    ensures forall x :: x in Delete(xs, key) <==> x in xs && x != key
  {
    if xs == [] then []
    else if key < xs[0] then xs
    else if key == xs[0] then xs[1..]
    else [xs[0]] + Delete(xs[1..], key)
  }

  function AtIndex(xs: seq<int>, index: int): (int, bool)
    ensures 0 <= index < |xs| ==> AtIndex(xs, index).1 && AtIndex(xs, index).0 == xs[index]
    ensures index < 0 || index >= |xs| ==> !AtIndex(xs, index).1
  {
    if 0 <= index < |xs| then (xs[index], true) else (0, false)
  }

  function Rank(xs: seq<int>, key: int): int {
    LowerBound(xs, key)
  }

  function RankResult(xs: seq<int>, key: int): (int, bool) {
    var rank := Rank(xs, key);
    if 0 <= rank < |xs| && xs[rank] == key then (rank, true) else (0, false)
  }

  lemma RankAt(xs: seq<int>, key: int)
    requires Increasing(xs) && key in xs
    ensures 0 <= Rank(xs, key) < |xs|
    ensures xs[Rank(xs, key)] == key
    ensures AtIndex(xs, Rank(xs, key)) == (key, true)
  {
    BoundsSorted(xs, key);
    if xs != [] && xs[0] < key {
      RankAt(xs[1..], key);
    }
  }

  function Floor(xs: seq<int>, key: int): (int, bool)
    ensures Floor(xs, key).1 ==> Floor(xs, key).0 in xs && Floor(xs, key).0 <= key
  {
    if xs == [] then (0, false)
    else if xs[|xs|-1] <= key then (xs[|xs|-1], true)
    else Floor(xs[..|xs|-1], key)
  }

  function Ceil(xs: seq<int>, key: int): (int, bool)
    ensures Ceil(xs, key).1 ==> Ceil(xs, key).0 in xs && Ceil(xs, key).0 >= key
  {
    if xs == [] then (0, false)
    else if xs[0] >= key then (xs[0], true)
    else Ceil(xs[1..], key)
  }

  function Lower(xs: seq<int>, key: int): (int, bool)
    ensures Lower(xs, key).1 ==> Lower(xs, key).0 in xs && Lower(xs, key).0 < key
  {
    if xs == [] then (0, false)
    else if xs[|xs|-1] < key then (xs[|xs|-1], true)
    else Lower(xs[..|xs|-1], key)
  }

  function Higher(xs: seq<int>, key: int): (int, bool)
    ensures Higher(xs, key).1 ==> Higher(xs, key).0 in xs && Higher(xs, key).0 > key
  {
    if xs == [] then (0, false)
    else if xs[0] > key then (xs[0], true)
    else Higher(xs[1..], key)
  }

  lemma FloorComplete(xs: seq<int>, key: int, candidate: int)
    requires Increasing(xs) && candidate in xs && candidate <= key
    ensures Floor(xs, key).1 && candidate <= Floor(xs, key).0
  {
    if xs != [] && xs[|xs|-1] > key {
      assert candidate in xs[..|xs|-1];
      FloorComplete(xs[..|xs|-1], key, candidate);
    }
  }

  lemma CeilComplete(xs: seq<int>, key: int, candidate: int)
    requires Increasing(xs) && candidate in xs && candidate >= key
    ensures Ceil(xs, key).1 && Ceil(xs, key).0 <= candidate
  {
    if xs != [] && xs[0] < key {
      assert candidate in xs[1..];
      CeilComplete(xs[1..], key, candidate);
    }
  }

  function Range(xs: seq<int>, lo: int, hi: int): seq<int>
    requires Increasing(xs) && lo <= hi
  {
    if LowerBound(xs, lo) <= UpperBound(xs, hi)
    then xs[LowerBound(xs, lo)..UpperBound(xs, hi)]
    else []
  }

  lemma RangeExact(xs: seq<int>, lo: int, hi: int)
    requires Increasing(xs) && lo <= hi
    ensures Increasing(Range(xs, lo, hi))
    ensures forall x :: x in Range(xs, lo, hi) <==> x in xs && lo <= x <= hi
  {
    BoundsSorted(xs, lo);
    BoundsSorted(xs, hi);
    BoundsOrder(xs, lo, hi);
  }

  function CountRange(xs: seq<int>, lo: int, hi: int): nat
    requires Increasing(xs) && lo <= hi
  {
    |Range(xs, lo, hi)|
  }

  function DeleteRange(xs: seq<int>, lo: int, hi: int): seq<int>
    requires Increasing(xs) && lo <= hi
  {
    xs[..LowerBound(xs, lo)] + xs[UpperBound(xs, hi)..]
  }

  lemma DeleteRangeExact(xs: seq<int>, lo: int, hi: int)
    requires Increasing(xs) && lo <= hi
    ensures Increasing(DeleteRange(xs, lo, hi))
    ensures forall x :: x in DeleteRange(xs, lo, hi) <==> x in xs && (x < lo || x > hi)
  {
    BoundsSorted(xs, lo);
    BoundsSorted(xs, hi);
    BoundsOrder(xs, lo, hi);
  }

  function RemoveAt(xs: seq<int>, index: nat): seq<int>
    requires index < |xs|
  {
    xs[..index] + xs[index+1..]
  }

  lemma DeleteByRankExact(xs: seq<int>, index: nat)
    requires Increasing(xs) && index < |xs|
    ensures Increasing(RemoveAt(xs, index))
    ensures |RemoveAt(xs, index)| == |xs| - 1
    ensures forall x :: x in RemoveAt(xs, index) ==> x in xs && x != xs[index]
    ensures xs[index] !in RemoveAt(xs, index)
  {}

  datatype Hop = Hop(source: int, target: nat, span: nat)

  predicate ValidHop(h: Hop, nodeCount: nat) {
    -1 <= h.source < h.target <= nodeCount && h.span == h.target - h.source
  }

  predicate Chain(hops: seq<Hop>, nodeCount: nat) {
    (forall i :: 0 <= i < |hops| ==> ValidHop(hops[i], nodeCount)) &&
    forall i :: 0 <= i < |hops| - 1 ==> hops[i].target == hops[i+1].source
  }

  function SpanSum(hops: seq<Hop>): nat {
    if hops == [] then 0 else hops[0].span + SpanSum(hops[1..])
  }

  lemma ChainRank(hops: seq<Hop>, nodeCount: nat)
    requires Chain(hops, nodeCount)
    ensures SpanSum(hops) == if hops == [] then 0 else hops[|hops|-1].target - hops[0].source
  {
    if hops != [] {
      ChainRank(hops[1..], nodeCount);
    }
  }

  lemma TerminalSpan(hops: seq<Hop>, nodeCount: nat)
    requires Chain(hops, nodeCount) && hops != []
    requires hops[0].source == -1 && hops[|hops|-1].target == nodeCount
    ensures SpanSum(hops) == nodeCount + 1
  {
    ChainRank(hops, nodeCount);
  }
}
