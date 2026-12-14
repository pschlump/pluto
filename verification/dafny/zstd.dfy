module Zstd {
  function FrameWindow(descriptor: int): int
    requires 0 <= descriptor < 256
  {
    var base := Pow2(10 + descriptor / 8);
    base + (base / 8) * (descriptor % 8)
  }

  function Pow2(n: nat): nat
  {
    if n == 0 then 1 else 2 * Pow2(n - 1)
  }

  lemma Pow2Positive(n: nat)
    ensures Pow2(n) > 0
  {
    if n > 0 {
      Pow2Positive(n - 1);
    }
  }

  predicate ValidDescriptor(descriptor: int)
  {
    0 <= descriptor < 256 && descriptor % 16 < 8 && (descriptor / 16) % 2 == 0
  }

  datatype Block = Block(last: bool, kind: int, size: nat)

  function DecodeBlockHeader(header: nat): Block
  {
    Block(header % 2 == 1, (header / 2) % 4, header / 8)
  }

  function EncodeBlockHeader(block: Block): nat
    requires 0 <= block.kind < 4
  {
    (if block.last then 1 else 0) + 2 * block.kind + 8 * block.size
  }

  function OffsetValue(value: nat): nat
    requires value > 3
  {
    value - 3
  }

  predicate ValidOffset(value: nat, history: nat)
  {
    value > 3 && OffsetValue(value) <= history
  }

  function TotalShares(norm: seq<int>): nat
  {
    if norm == [] then 0
    else var n := norm[0];
      (if n < 0 then -n else n) + TotalShares(norm[1..])
  }

  predicate ValidNormalized(norm: seq<int>, accuracyLog: nat)
  {
    TotalShares(norm) == Pow2(accuracyLog)
  }

  function WeightTotal(weights: seq<nat>): nat
  {
    if weights == [] then 0 else
      (if weights[0] == 0 then 0 else Pow2(weights[0] - 1)) + WeightTotal(weights[1..])
  }

  function WeightOnes(weights: seq<nat>): nat
  {
    if weights == [] then 0 else (if weights[0] == 1 then 1 else 0) + WeightOnes(weights[1..])
  }

  predicate IsPowerOfTwo(n: nat)
  {
    n > 0 && (n == 1 || (n % 2 == 0 && IsPowerOfTwo(n / 2)))
  }

  predicate ValidHuffmanWeights(weights: seq<nat>)
  {
    WeightOnes(weights) >= 2 && WeightOnes(weights) % 2 == 0 && IsPowerOfTwo(WeightTotal(weights))
  }

  lemma BlockRoundTrip(block: Block)
    requires 0 <= block.kind < 4
    ensures DecodeBlockHeader(EncodeBlockHeader(block)) == block
  {
    var last := if block.last then 1 else 0;
    var header := EncodeBlockHeader(block);
    assert header % 2 == last;
    assert (header / 2) % 4 == block.kind;
    assert header / 8 == block.size;
  }

  lemma OffsetIsPositive(value: nat)
    requires value > 3
    ensures OffsetValue(value) > 0
    ensures value == OffsetValue(value) + 3
  {}

  lemma WindowAtLeastBase(descriptor: int)
    requires 0 <= descriptor < 256
    ensures FrameWindow(descriptor) >= Pow2(10 + descriptor / 8)
    ensures FrameWindow(descriptor) > 0
  {
    Pow2Positive(10 + descriptor / 8);
  }

  lemma SharesHaveExactTotal(norm: seq<int>, accuracyLog: nat)
    requires ValidNormalized(norm, accuracyLog)
    ensures TotalShares(norm) > 0
  {
    Pow2Positive(accuracyLog);
  }

  method CheckBlocks()
  {
    var b := Block(true, 2, 65536);
    BlockRoundTrip(b);
    assert DecodeBlockHeader(EncodeBlockHeader(b)) == b;
    assert FrameWindow(0) == 1024;
    assert OffsetValue(4) == 1;
  }
}
