module ProbabilisticStructures {
  predicate ValidPositions(m: nat, positions: seq<nat>)
    requires m > 0
  {
    forall i :: 0 <= i < |positions| ==> positions[i] < m
  }

  predicate AllSet(bits: seq<bool>, positions: seq<nat>)
    requires |bits| > 0 && ValidPositions(|bits|, positions)
  {
    forall i :: 0 <= i < |positions| ==> bits[positions[i]]
  }

  function SetPositions(bits: seq<bool>, positions: seq<nat>): seq<bool>
    requires |bits| > 0 && ValidPositions(|bits|, positions)
    ensures |SetPositions(bits, positions)| == |bits|
    decreases |positions|
  {
    if positions == [] then bits
    else
      var p := positions[0];
      var next := bits[p := true];
      assert ValidPositions(|next|, positions[1..]);
      SetPositions(next, positions[1..])
  }

  lemma SetPositionsContains(bits: seq<bool>, positions: seq<nat>)
    requires |bits| > 0 && ValidPositions(|bits|, positions)
    ensures AllSet(SetPositions(bits, positions), positions)
    decreases |positions|
  {
    if positions != [] {
      var p := positions[0];
      var next := bits[p := true];
      SetPositionsContains(next, positions[1..]);
      assert SetPositions(bits, positions) == SetPositions(next, positions[1..]);
      assert AllSet(SetPositions(next, positions[1..]), positions[1..]);
      assert positions[1..] == positions[1..];
      forall i {:trigger positions[1..][i]} | 0 <= i < |positions[1..]|
        ensures SetPositions(next, positions[1..])[positions[i+1]]
      {
        assert positions[1..][i] == positions[i+1];
      }
      if p in positions[1..] {
        var j :| 0 <= j < |positions[1..]| && positions[1..][j] == p;
        assert SetPositions(next, positions[1..])[p];
      } else {
        SetPositionsUnaffected(next, positions[1..], p);
        assert next[p];
      }
    }
  }

  lemma SetPositionsUnaffected(bits: seq<bool>, positions: seq<nat>, p: nat)
    requires |bits| > 0 && ValidPositions(|bits|, positions)
    requires p < |bits| && p !in positions
    ensures SetPositions(bits, positions)[p] == bits[p]
    decreases |positions|
  {
    if positions != [] {
      SetPositionsUnaffected(bits[positions[0] := true], positions[1..], p);
    }
  }

  function MergeBits(left: seq<bool>, right: seq<bool>): seq<bool>
    requires |left| == |right|
    ensures |MergeBits(left, right)| == |left|
  {
    if left == [] then [] else [left[0] || right[0]] + MergeBits(left[1..], right[1..])
  }

  lemma MergeBitsIndex(left: seq<bool>, right: seq<bool>, i: nat)
    requires |left| == |right| && i < |left|
    ensures MergeBits(left, right)[i] == (left[i] || right[i])
  {
    if i > 0 {
      MergeBitsIndex(left[1..], right[1..], i-1);
    }
  }

  lemma MergeBitsLeft(bits: seq<bool>, other: seq<bool>, positions: seq<nat>)
    requires |bits| == |other|
    requires |bits| > 0 && ValidPositions(|bits|, positions)
    requires AllSet(bits, positions)
    ensures AllSet(MergeBits(bits, other), positions)
  {
    forall i | 0 <= i < |positions|
      ensures MergeBits(bits, other)[positions[i]]
    {
      var p := positions[i];
      assert bits[p];
      MergeBitsIndex(bits, other, p);
    }
  }

  function KMStep(h2: nat, m: nat): nat
    requires m > 0
    ensures 0 < KMStep(h2, m) < m || (m == 1 && KMStep(h2, m) == 1)
  {
    if h2 % m == 0 then 1 else h2 % m
  }

  function KMPosition(h1: nat, step: nat, m: nat, i: nat): nat
    requires m > 0
    ensures KMPosition(h1, step, m, i) < m
  {
    (h1 + i * step) % m
  }

  function GuavaPosition(h1: bv64, h2: bv64, m: nat, i: nat): nat
    requires m > 0 && i <= 0xffffffffffffffff
    ensures GuavaPosition(h1, h2, m, i) < m
  {
    ((((h1 + (i as bv64) * h2) & 0x7fffffffffffffff) as nat) % m)
  }

  function Pow2(n: nat): nat
    ensures Pow2(n) > 0
  {
    if n == 0 then 1 else 2 * Pow2(n-1)
  }

  function RankRemainder(remainder: nat, fuel: nat): nat
    requires remainder < Pow2(fuel)
    ensures 1 <= RankRemainder(remainder, fuel) <= fuel + 1
    decreases fuel
  {
    if remainder == 0 then fuel + 1
    else if remainder % 2 == 1 || fuel == 0 then 1
    else
      assert remainder / 2 < Pow2(fuel-1) by {
        assert remainder < 2 * Pow2(fuel-1);
      }
      1 + RankRemainder(remainder / 2, fuel - 1)
  }

  function HLLIndex(hash: nat): nat
    requires hash < Pow2(64)
    ensures HLLIndex(hash) < Pow2(14)
  {
    hash % Pow2(14)
  }

  function HLLRank(hash: nat): nat
    requires hash < Pow2(64)
    ensures 1 <= HLLRank(hash) <= 51
  {
    assert hash / Pow2(14) < Pow2(50) by {
      assert Pow2(64) == Pow2(14) * Pow2(50);
    }
    RankRemainder(hash / Pow2(14), 50)
  }

  lemma OddHashRank(hash: nat)
    requires hash < Pow2(64) && (hash / Pow2(14)) % 2 == 1
    ensures HLLRank(hash) == 1
  {}

  function MergeRegisters(left: seq<nat>, right: seq<nat>): seq<nat>
    requires |left| == |right|
    ensures |MergeRegisters(left, right)| == |left|
  {
    if left == [] then []
    else [if left[0] >= right[0] then left[0] else right[0]] + MergeRegisters(left[1..], right[1..])
  }

  lemma MergeRegistersBounds(left: seq<nat>, right: seq<nat>, i: nat)
    requires |left| == |right| && i < |left|
    ensures MergeRegisters(left, right)[i] >= left[i]
    ensures MergeRegisters(left, right)[i] >= right[i]
    ensures MergeRegisters(left, right)[i] == left[i] || MergeRegisters(left, right)[i] == right[i]
  {
    if i > 0 {
      MergeRegistersBounds(left[1..], right[1..], i-1);
    }
  }

  lemma MergeRegistersIdempotent(registers: seq<nat>)
    ensures MergeRegisters(registers, registers) == registers
  {}

  function RealPow(base: real, exponent: nat): real
    ensures base >= 0.0 ==> RealPow(base, exponent) >= 0.0
  {
    if exponent == 0 then 1.0 else base * RealPow(base, exponent-1)
  }

  lemma RealPowMonotone(x: real, y: real, exponent: nat)
    requires 0.0 <= x <= y
    ensures RealPow(x, exponent) <= RealPow(y, exponent)
  {
    if exponent > 0 {
      RealPowMonotone(x, y, exponent-1);
      var a := RealPow(x, exponent-1);
      var b := RealPow(y, exponent-1);
      assert 0.0 <= a <= b;
      assert x * a <= x * b;
      assert x * b <= y * b;
      assert RealPow(x, exponent) == x * a;
      assert RealPow(y, exponent) == y * b;
    }
  }

  lemma BloomConditionalFPPBound(saturation: real, hashes: nat, bound: real)
    requires 0.0 <= saturation <= 1.0
    requires RealPow(saturation, hashes) <= bound
    ensures 0.0 <= RealPow(saturation, hashes) <= bound
  {}

  lemma HLLStandardErrorConstant()
    ensures (104.0 / 100.0) / 128.0 == 13.0 / 1600.0
    ensures 13.0 / 1600.0 < 1.0 / 100.0
  {}

  predicate ValidHistogram(histogram: seq<nat>)
  {
    |histogram| == 64 &&
    (forall i :: 1 <= i < |histogram| ==> histogram[i] >= 0)
  }

  function HistogramTotal(histogram: seq<nat>): nat
  {
    if histogram == [] then 0 else histogram[0] + HistogramTotal(histogram[1..])
  }

  lemma LinearCountingPositive(registers: nat, zeros: nat)
    requires 0 < zeros <= registers
    ensures registers as real / zeros as real >= 1.0
  {}
}
