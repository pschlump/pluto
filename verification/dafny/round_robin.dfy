module RoundRobinModel {
  function Range(n: nat): seq<int>
    ensures |Range(n)| == n
    ensures forall i :: 0 <= i < n ==> Range(n)[i] == i
    ensures Distinct(Range(n))
  {
    seq(n, i => i)
  }

  function Rotate(rotation: seq<int>): seq<int>
    requires |rotation| >= 2
  {
    [rotation[0], rotation[|rotation| - 1]] + rotation[1..|rotation| - 1]
  }

  function PairUp(rotation: seq<int>): seq<int>
    requires |rotation| % 2 == 0
    decreases |rotation|
  {
    if |rotation| == 0 then []
    else [rotation[0], rotation[|rotation| - 1]] + PairUp(rotation[1..|rotation| - 1])
  }

  function Rounds(rotation: seq<int>, fuel: nat): seq<seq<int>>
    requires |rotation| >= 2
    requires |rotation| % 2 == 0
    decreases fuel
  {
    if fuel == 0 then [] else [PairUp(rotation)] + Rounds(Rotate(rotation), fuel - 1)
  }

  function Initial(size: nat): seq<int> {
    if size % 2 == 0 then Range(size) else Range(size) + [-1]
  }

  function Schedule(size: nat): seq<seq<int>>
    requires size >= 2
  {
    var padded := if size % 2 == 0 then size else size + 1;
    Rounds(Initial(size), padded - 1)
  }

  predicate Distinct(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] != xs[j]
  }

  lemma RangeDistinct(n: nat)
    ensures Distinct(Range(n))
    ensures forall x :: x in Range(n) ==> 0 <= x < n
    decreases n
  {
    if n > 0 {
      RangeDistinct(n - 1);
    }
  }

  lemma RotatePreserves(rotation: seq<int>)
    requires |rotation| >= 2
    ensures multiset(Rotate(rotation)) == multiset(rotation)
    ensures Distinct(rotation) ==> Distinct(Rotate(rotation))
  {
    assert Rotate(rotation) == [rotation[0], rotation[|rotation| - 1]] + rotation[1..|rotation| - 1];
    assert rotation == [rotation[0]] + rotation[1..|rotation| - 1] + [rotation[|rotation| - 1]];
    if Distinct(rotation) {
      assert forall x :: x in Rotate(rotation) ==> x in rotation;
      assert forall i, j :: 0 <= i < j < |Rotate(rotation)| ==> Rotate(rotation)[i] != Rotate(rotation)[j];
    }
  }

  lemma PairUpMembership(rotation: seq<int>, x: int)
    requires |rotation| % 2 == 0
    ensures x in PairUp(rotation) <==> x in rotation
    decreases |rotation|
  {
    if |rotation| > 0 {
      var inner := rotation[1..|rotation| - 1];
      PairUpMembership(inner, x);
      assert rotation == [rotation[0]] + inner + [rotation[|rotation| - 1]];
    }
  }

  lemma PairUpDistinct(rotation: seq<int>)
    requires |rotation| % 2 == 0
    requires Distinct(rotation)
    ensures Distinct(PairUp(rotation))
    decreases |rotation|
  {
    if |rotation| > 0 {
      assert |rotation| >= 2;
      var inner := rotation[1..|rotation| - 1];
      PairUpMembership(inner, rotation[0]);
      PairUpMembership(inner, rotation[|rotation| - 1]);
      PairUpDistinct(inner);
      assert rotation[0] !in PairUp(inner);
      assert rotation[|rotation| - 1] !in PairUp(inner);
    }
  }

  lemma ScheduleShape(size: nat)
    requires size >= 2
    ensures |Schedule(size)| == if size % 2 == 0 then size - 1 else size
    ensures forall round :: round in Schedule(size) ==> Distinct(round)
  {
    var padded := if size % 2 == 0 then size else size + 1;
    InitialDistinct(size);
    RoundsDistinct(Initial(size), padded - 1);
  }

  lemma InitialDistinct(size: nat)
    ensures Distinct(Initial(size))
  {
    RangeDistinct(size);
    if size % 2 == 1 {
      assert -1 !in Range(size);
    }
  }

  lemma RoundsDistinct(rotation: seq<int>, fuel: nat)
    requires |rotation| >= 2
    requires |rotation| % 2 == 0
    requires Distinct(rotation)
    ensures |Rounds(rotation, fuel)| == fuel
    ensures forall round :: round in Rounds(rotation, fuel) ==> Distinct(round)
    decreases fuel
  {
    if fuel > 0 {
      PairUpDistinct(rotation);
      RotatePreserves(rotation);
      RoundsDistinct(Rotate(rotation), fuel - 1);
    }
  }

  function PairCountInRound(round: seq<int>, a: int, b: int): nat {
    if |round| < 2 then 0
    else (if (round[0] == a && round[1] == b) || (round[0] == b && round[1] == a) then 1 else 0)
         + PairCountInRound(round[2..], a, b)
  }

  function PairCount(rounds: seq<seq<int>>, a: int, b: int): nat {
    if |rounds| == 0 then 0
    else PairCountInRound(rounds[0], a, b) + PairCount(rounds[1..], a, b)
  }

  predicate Complete(size: nat)
    requires size >= 2
  {
    forall a, b :: 0 <= a < b < size ==> PairCount(Schedule(size), a, b) == 1
  }

  lemma BoundedCircleCompleteness()
    ensures Complete(2) && Complete(3) && Complete(4)
  {
    assert Initial(2) == [0, 1];
    assert PairUp([0, 1]) == [0, 1];
    assert Schedule(2) == [[0, 1]];
    assert Initial(3) == [0, 1, 2, -1];
    assert Rotate([0, 1, 2, -1]) == [0, -1, 1, 2];
    assert Rotate([0, -1, 1, 2]) == [0, 2, -1, 1];
    assert PairUp([0, 1, 2, -1]) == [0, -1, 1, 2];
    assert PairUp([0, -1, 1, 2]) == [0, 2, -1, 1];
    assert PairUp([0, 2, -1, 1]) == [0, 1, 2, -1];
    assert Schedule(3) == [[0, -1, 1, 2], [0, 2, -1, 1], [0, 1, 2, -1]];
    assert Initial(4) == [0, 1, 2, 3];
    assert Rotate([0, 1, 2, 3]) == [0, 3, 1, 2];
    assert Rotate([0, 3, 1, 2]) == [0, 2, 3, 1];
    assert PairUp([0, 1, 2, 3]) == [0, 3, 1, 2];
    assert PairUp([0, 3, 1, 2]) == [0, 2, 3, 1];
    assert PairUp([0, 2, 3, 1]) == [0, 1, 2, 3];
    assert Schedule(4) == [[0, 3, 1, 2], [0, 2, 3, 1], [0, 1, 2, 3]];
    assert PairCount(Schedule(2), 0, 1) == 1;
    assert PairCount(Schedule(3), 0, 1) == 1;
    assert PairCount(Schedule(3), 0, 2) == 1;
    assert PairCount(Schedule(3), 1, 2) == 1;
    assert PairCount(Schedule(4), 0, 1) == 1;
    assert PairCount(Schedule(4), 0, 2) == 1;
    assert PairCount(Schedule(4), 0, 3) == 1;
    assert PairCount(Schedule(4), 1, 2) == 1;
    assert PairCount(Schedule(4), 1, 3) == 1;
    assert PairCount(Schedule(4), 2, 3) == 1;
  }
}
