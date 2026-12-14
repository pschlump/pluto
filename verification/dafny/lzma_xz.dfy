module LZMAXZ {
  const ProbabilityBits: nat := 11
  const ProbabilityTotal: nat := 2048
  const MoveBits: nat := 5
  const InitialProbability: nat := 1024
  const States: nat := 12
  const MaxMatchLength: nat := 273

  predicate ValidProperties(props: nat) {
    props < 9 * 5 * 5
  }

  function Pb(props: nat): nat { props / 45 }
  function Lp(props: nat): nat { (props / 9) % 5 }
  function Lc(props: nat): nat { props % 9 }

  lemma PropertiesRoundTrip(props: nat)
    requires ValidProperties(props)
    ensures 45*Pb(props) + 9*Lp(props) + Lc(props) == props
    ensures Pb(props) < 5 && Lp(props) < 5 && Lc(props) < 9
  {}

  function ProbabilityStep(p: nat, bit: nat): nat
    requires p < ProbabilityTotal
    requires bit <= 1
  {
    if bit == 0 then p + (ProbabilityTotal-p)/32 else p-p/32
  }

  lemma ProbabilityBounds(p: nat, bit: nat)
    requires p < ProbabilityTotal && bit <= 1
    ensures ProbabilityStep(p,bit) < ProbabilityTotal
  {}

  function RangeStep(range: nat): nat {
    if range >= 16777216 then range else range*256
  }

  lemma RangeStepBound(range: nat)
    requires range >= 65536
    ensures RangeStep(range) >= 16777216
  {}

  function LowNormalize(low: nat): nat
    decreases low / (4294967296)
  {
    if low < 4294967296 then low else LowNormalize(low % (4294967296))
  }

  lemma LowNormalization(low: nat)
    ensures LowNormalize(low) < 4294967296
    decreases low / (4294967296)
  {}

  function BTree(symbols: nat, m: nat, bit: nat): (nat,nat)
    requires bit <= 1
  {
    (2*m+bit, symbols*2+bit)
  }

  lemma BTreeBounds(symbols: nat, m: nat, bit: nat, numBits: nat)
    requires bit <= 1 && numBits > 0
    requires symbols < Pow2(numBits-1) && m < Pow2(numBits-1)
    ensures BTree(symbols,m,bit).0 < Pow2(numBits)
    ensures BTree(symbols,m,bit).1 < Pow2(numBits)
  {
    Pow2Monotonic(numBits-1,numBits);
  }

  function ReverseBitTree(symbols: nat, m: nat, bit: nat, i: nat): (nat,nat)
    requires bit <= 1
  {
    (2*m+bit, symbols + bit*Pow2(i))
  }

  function DistSlot(distance: nat): nat
    decreases distance
  {
    if distance < 4 then distance
    else 2*HighestBit(distance) + ((distance / Pow2(HighestBit(distance)-1)) % 2)
  }

  function HighestBit(n: nat): nat
    requires n > 0
    decreases n
  {
    if n == 1 then 0 else 1 + HighestBit(n/2)
  }

  lemma DistSlotSmall(distance: nat)
    requires distance < 4
    ensures DistSlot(distance) == distance
  {}

  function SlotBase(slot: nat): nat
  {
    if slot < 4 then 0
    else (2 + slot%2) * Pow2(slot/2-1)
  }

  function SlotFooterBits(slot: nat): nat
  {
    if slot < 4 then 0 else slot/2-1
  }

  lemma SlotBaseExample()
    ensures DistSlot(4) == 4 && SlotBase(4) == 4 && SlotFooterBits(4) == 1
    ensures DistSlot(5) == 4 && SlotBase(5) == 6 && SlotFooterBits(5) == 1
    ensures DistSlot(6) == 5 && SlotBase(6) == 8 && SlotFooterBits(6) == 2
  {
    assert Pow2(1) == 2;
    assert Pow2(2) == 4;
  }

  function LengthSlot(length: nat): nat
    requires 2 <= length <= MaxMatchLength
  {
    if length < 10 then length-2
    else if length < 18 then length-10
    else length-18
  }

  lemma LengthSlotBounds(length: nat)
    requires 2 <= length <= MaxMatchLength
    ensures length < 10 ==> LengthSlot(length) < 8
    ensures 10 <= length < 18 ==> LengthSlot(length) < 8
    ensures length >= 18 ==> LengthSlot(length) < 256
  {}

  function Pow2(n: nat): nat
    ensures Pow2(n) > 0
  {
    if n == 0 then 1 else 2*Pow2(n-1)
  }

  lemma Pow2Monotonic(a: nat, b: nat)
    requires a <= b
    ensures Pow2(a) <= Pow2(b)
    decreases b-a
  {
    if a < b { Pow2Monotonic(a,b-1); }
  }

  predicate StateNext(state: nat, kind: nat) {
    state < States && kind <= 3 &&
    if kind == 0 then state < 4 || state == 7 || state == 8 || state == 9
    else if kind == 1 then state < 7 || state == 10 || state == 11
    else if kind == 2 then state == 7 || state == 8 || state == 9 || state == 11
    else state < 7
  }

  lemma StateClosed(state: nat, kind: nat)
    requires StateNext(state,kind)
    ensures (if kind == 0 then
        if state < 7 then 0 else if state < 10 then 1 else 3
      else if kind == 1 then
        if state < 7 then 1 else if state < 10 then 2 else 3
      else if kind == 2 then
        if state < 7 then 2 else if state < 10 then 1 else 2
      else if state < 7 then 3 else 1) < States
  {}

  function VLI(bytes: seq<nat>): (nat,nat)
  {
    VLIAcc(bytes,0,0,1)
  }

  function VLIAcc(bytes: seq<nat>, i: nat, value: nat, place: nat): (nat,nat)
    requires i <= |bytes|
    decreases |bytes|-i
  {
    if i == |bytes| then (value,i)
    else if bytes[i] < 128 then (value+bytes[i]*place,i+1)
    else VLIAcc(bytes,i+1,value+(bytes[i]-128)*place,place*128)
  }

  lemma VLIExamples()
    ensures VLI([0]) == (0,1)
    ensures VLI([127]) == (127,1)
    ensures VLI([128,1]) == (128,2)
    ensures VLI([255,127]) == (16383,2)
  {}

  function Padding(size: nat): nat { (4-size%4)%4 }

  lemma PaddingBound(size: nat)
    ensures Padding(size) < 4 && (size+Padding(size))%4 == 0
  {}

  function LZMA2Reset(control: nat): nat
    requires control >= 128
  {
    (control / 32) % 4
  }

  function UnpackedSize(control: nat, middle: nat, low: nat): nat
    requires 128 <= control < 256 && middle < 256 && low < 256
  {
    (control % 32)*65536 + middle*256 + low + 1
  }

  lemma LZMA2Examples()
    ensures LZMA2Reset(128) == 0
    ensures LZMA2Reset(160) == 1
    ensures LZMA2Reset(192) == 2
    ensures LZMA2Reset(224) == 3
    ensures UnpackedSize(128,0,0) == 1
    ensures UnpackedSize(255,255,255) == 31*65536 + 255*256 + 255 + 1
  {}

  function EndMarkerDistance(): nat { 0xFFFFFFFF }

  lemma EndMarker()
    ensures EndMarkerDistance() == 4294967295
  {}
}
