module ClassicCodecs {
  datatype HTree = Leaf(symbol: bv8) | Node(left: HTree, right: HTree)

  function Nodes(t: HTree): nat {
    match t case Leaf(_) => 1 case Node(l, r) => 1+Nodes(l)+Nodes(r)
  }
  function Leaves(t: HTree): nat {
    match t case Leaf(_) => 1 case Node(l, r) => Leaves(l)+Leaves(r)
  }
  lemma FullTreeNodeBound(t: HTree)
    ensures Nodes(t) == 2*Leaves(t)-1
  {
    match t {
      case Leaf(_) =>
      case Node(l, r) =>
        FullTreeNodeBound(l);
        FullTreeNodeBound(r);
    }
  }
  lemma AlphabetTrieBound(t: HTree)
    requires Leaves(t) <= 256
    ensures Nodes(t) <= 511
  {
    FullTreeNodeBound(t);
  }

  function Repeat(bit: bool, n: nat): seq<bool>
    decreases n
  {
    if n == 0 then [] else [bit]+Repeat(bit, n-1)
  }
  lemma RepeatLength(bit: bool, n: nat)
    ensures |Repeat(bit, n)| == n
    decreases n
  {
    if n > 0 { RepeatLength(bit, n-1); }
  }
  function Sum(counts: seq<nat>): nat {
    if |counts| == 0 then 0 else counts[0]+Sum(counts[1..])
  }
  function ExpandCounts(counts: seq<nat>, phase: bool): seq<bool>
    decreases counts
  {
    if |counts| == 0 then []
    else Repeat(phase, counts[0])+ExpandCounts(counts[1..], !phase)
  }
  lemma ExpandCountsLength(counts: seq<nat>, phase: bool)
    ensures |ExpandCounts(counts, phase)| == Sum(counts)
    decreases counts
  {
    if |counts| > 0 {
      RepeatLength(phase, counts[0]);
      ExpandCountsLength(counts[1..], !phase);
    }
  }
  lemma WholeByteExpansion(counts: seq<nat>)
    requires Sum(counts)%8 == 0
    ensures |ExpandCounts(counts, false)|%8 == 0
  {
    ExpandCountsLength(counts, false);
  }

  function Reverse(s: seq<bool>): seq<bool> {
    if |s| == 0 then [] else Reverse(s[1..])+[s[0]]
  }
  function BitsOf(x: nat, width: nat): seq<bool>
    requires x < Pow2(width)
    decreases width
  {
    if width == 0 then [] else BitsOf(x/2, width-1)+[x%2 == 1]
  }
  function ValueOf(bits: seq<bool>): nat {
    if |bits| == 0 then 0 else 2*ValueOf(bits[..|bits|-1])+if bits[|bits|-1] then 1 else 0
  }
  lemma ValueOfAppend(prefix: seq<bool>, bit: bool)
    ensures ValueOf(prefix+[bit]) == 2*ValueOf(prefix)+if bit then 1 else 0
  {}
  lemma BitsValueRoundTrip(x: nat, width: nat)
    requires x < Pow2(width)
    ensures |BitsOf(x, width)| == width
    ensures ValueOf(BitsOf(x, width)) == x
    decreases width
  {
    if width > 0 {
      BitsValueRoundTrip(x/2, width-1);
      ValueOfAppend(BitsOf(x/2, width-1), x%2 == 1);
    }
  }

  function EncoderAfterAdd(code: nat, width: nat): nat
    requires 9 <= width < 16
  {
    if code+1 == Pow2(width) then width+1 else width
  }
  function DecoderAfterAdd(code: nat, width: nat): nat
    requires 9 <= width < 16
  {
    if code+1 == Pow2(width)-1 then width+1 else width
  }
  lemma WideningLockstep(encoderNext: nat, decoderNext: nat, width: nat)
    requires 9 <= width < 16
    requires encoderNext == decoderNext+1
    ensures EncoderAfterAdd(encoderNext, width) == DecoderAfterAdd(decoderNext, width)
  {
    assert encoderNext+1 == Pow2(width) <==> decoderNext+1 == Pow2(width)-1;
  }
  function ClearState(): (nat, nat, int) {
    (9, 257, -1)
  }
  lemma ClearRestartsDictionary()
    ensures ClearState() == (9, 257, -1)
  {}

  function Pow2(n: nat): nat
    ensures Pow2(n) > 0
    decreases n
  {
    if n == 0 then 1 else 2*Pow2(n-1)
  }
}
