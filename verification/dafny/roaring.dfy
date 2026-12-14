module Roaring {
  const ArrayThreshold: nat := 4096
  const BitmapWords: nat := 1024
  const LowBits: nat := 65536

  function High(value: nat): nat { value / LowBits }
  function Low(value: nat): nat { value % LowBits }
  function Join(high: nat, low: nat): nat
    requires low < LowBits
  { high * LowBits + low }

  lemma SplitJoin(value: nat)
    ensures Join(High(value), Low(value)) == value
  {
  }

  predicate OrderedUnique(values: seq<nat>)
  {
    forall i, j :: 0 <= i < j < |values| ==> values[i] < values[j]
  }

  function Rank(values: seq<nat>, value: nat): nat
    ensures Rank(values, value) <= |values|
  {
    if |values| == 0 then 0
    else (if values[0] <= value then 1 else 0) + Rank(values[1..], value)
  }

  function Select(values: seq<nat>, index: nat): nat
    requires OrderedUnique(values) && index < |values|
    decreases |values|
  {
    if index == 0 then values[0] else Select(values[1..], index - 1)
  }

  lemma RankBelow(values: seq<nat>, value: nat)
    requires OrderedUnique(values) && |values| > 0 && value < values[0]
    ensures Rank(values, value) == 0
  {
    if |values| > 1 {
      RankBelow(values[1..], value);
    }
  }

  lemma SelectRank(values: seq<nat>, index: nat)
    requires OrderedUnique(values) && index < |values|
    ensures Rank(values, Select(values, index)) == index + 1
    decreases |values|
  {
    if index == 0 {
      if |values| > 1 {
        RankBelow(values[1..], values[0]);
      }
    } else {
      SelectRank(values[1..], index - 1);
    }
  }

  predicate BitMembership(words: seq<nat>, position: nat)
    requires position < |words| * 64
  {
    (words[position / 64] / Pow2(position % 64)) % 2 == 1
  }

  function Pow2(exponent: nat): nat
    ensures Pow2(exponent) > 0
  {
    if exponent == 0 then 1 else 2 * Pow2(exponent - 1)
  }

  lemma SetAlgebra(left: set<nat>, right: set<nat>, value: nat)
    ensures (value in left * right) == (value in left && value in right)
    ensures (value in left + right) == (value in left || value in right)
    ensures (value in left - right) == (value in left && value !in right)
    ensures (value in (left - right) + (right - left)) == ((value in left) != (value in right))
  {
  }

  method CheckModel()
  {
    SplitJoin(65537);
    SelectRank([1, 3, 65537], 0);
    SelectRank([1, 3, 65537], 1);
    SelectRank([1, 3, 65537], 2);
    SetAlgebra({1, 3}, {3, 5}, 3);
    assert BitmapWords * 64 == LowBits;
    assert BitMembership([4], 2);
  }
}
