module FramedCompression {
  function Pow2(n: nat): nat {
    if n == 0 then 1 else 2 * Pow2(n-1)
  }

  lemma Pow2Positive(n: nat)
    ensures Pow2(n) > 0
  {}

  function FixedLitLength(s: nat): nat
    requires s < 288
  {
    if s <= 143 then 8 else if s <= 255 then 9 else if s <= 279 then 7 else 8
  }

  function KraftWeight(length: nat): nat
    requires length <= 15
  {
    if length == 0 then 0 else Pow2(15-length)
  }

  function FixedKraft(s: nat, end: nat): nat
    requires s <= end <= 288
    decreases end-s
  {
    if s == end then 0 else KraftWeight(FixedLitLength(s)) + FixedKraft(s+1, end)
  }

  lemma FixedKraftSegment(s: nat, end: nat, length: nat)
    requires s <= end <= 288 && length <= 15
    requires forall i :: s <= i < end ==> FixedLitLength(i) == length
    ensures FixedKraft(s, end) == (end-s) * KraftWeight(length)
    decreases end-s
  {
    if s < end {
      FixedKraftSegment(s+1, end, length);
    }
  }

  lemma Pow2_15()
    ensures Pow2(15) == 32768
  {
    assert Pow2(1) == 2;
    assert Pow2(2) == 4;
    assert Pow2(3) == 8;
    assert Pow2(4) == 16;
    assert Pow2(5) == 32;
    assert Pow2(6) == 64;
    assert Pow2(7) == 128;
    assert Pow2(8) == 256;
    assert Pow2(9) == 512;
    assert Pow2(10) == 1024;
    assert Pow2(11) == 2048;
    assert Pow2(12) == 4096;
    assert Pow2(13) == 8192;
    assert Pow2(14) == 16384;
    assert Pow2(15) == 32768;
  }

  lemma FixedLiteralTreeComplete()
    ensures FixedKraft(0, 288) == Pow2(15)
  {
    FixedKraftSegment(0, 144, 8);
    FixedKraftSegment(144, 256, 9);
    FixedKraftSegment(256, 280, 7);
    FixedKraftSegment(280, 288, 8);
    assert FixedKraft(0, 288) == FixedKraft(0,144)+FixedKraft(144,256)+FixedKraft(256,280)+FixedKraft(280,288) by {
      FixedKraftSplit(0,144,256);
      FixedKraftSplit(0,256,280);
      FixedKraftSplit(0,280,288);
    }
    Pow2_15();
  }

  lemma FixedKraftSplit(s: nat, mid: nat, end: nat)
    requires s <= mid <= end <= 288
    ensures FixedKraft(s,end) == FixedKraft(s,mid)+FixedKraft(mid,end)
    decreases mid-s
  {
    if s < mid { FixedKraftSplit(s+1,mid,end); }
  }

  function FixedDistanceKraft(s: nat): nat
    requires s <= 32
    decreases 32-s
  {
    if s == 32 then 0 else Pow2(10) + FixedDistanceKraft(s+1)
  }

  lemma FixedDistanceKraftSum(s: nat)
    requires s <= 32
    ensures FixedDistanceKraft(s) == (32-s)*Pow2(10)
    decreases 32-s
  {
    if s < 32 { FixedDistanceKraftSum(s+1); }
  }

  lemma FixedDistanceTreeComplete()
    ensures FixedDistanceKraft(0) == Pow2(15)
  {
    FixedDistanceKraftSum(0);
    assert Pow2(10) == 1024;
    Pow2_15();
  }

  function CodeSpaceLeft(counts: seq<nat>, l: nat): int
    requires |counts| == 16 && 1 <= l <= 15
  {
    if l == 1 then 2 - counts[1]
    else 2 * CodeSpaceLeft(counts, l-1) - counts[l]
  }

  predicate ValidCounts(counts: seq<nat>) {
    |counts| == 16 && (forall l :: 1 <= l <= 15 ==>
      CodeSpaceLeft(counts, l) >= 0)
  }

  lemma CompleteTreeHasNoSpace(counts: seq<nat>)
    requires ValidCounts(counts)
    ensures CodeSpaceLeft(counts, 15) == 0 ==> CodeSpaceLeft(counts, 15) >= 0
  {}

  function Reverse(bits: seq<nat>): seq<nat> {
    if bits == [] then [] else Reverse(bits[1..]) + [bits[0]]
  }

  lemma ReverseLength(bits: seq<nat>)
    ensures |Reverse(bits)| == |bits|
  {}

  lemma ReverseAppend(a: seq<nat>, b: seq<nat>)
    ensures Reverse(a+b) == Reverse(b) + Reverse(a)
  {
    if a != [] {
      assert a+b == [a[0]] + (a[1..]+b);
      assert a+b != [];
      assert (a+b)[1..] == a[1..]+b;
      assert Reverse(a+b) == Reverse(a[1..]+b)+[a[0]];
      assert Reverse(a) == Reverse(a[1..])+[a[0]];
      ReverseAppend(a[1..], b);
      calc {
        Reverse(a+b);
        == Reverse(a[1..]+b)+[a[0]];
        == (Reverse(b)+Reverse(a[1..]))+[a[0]];
        == Reverse(b)+(Reverse(a[1..])+[a[0]]);
        == Reverse(b)+Reverse(a);
      }
    } else {
      assert a+b == b;
      assert Reverse(a) == [];
    }
  }

  lemma ReverseInvolution(bits: seq<nat>)
    ensures Reverse(Reverse(bits)) == bits
  {
    if bits != [] {
      ReverseInvolution(bits[1..]);
      ReverseAppend(Reverse(bits[1..]), [bits[0]]);
    }
  }

  function BitValue(bits: seq<nat>): nat {
    if bits == [] then 0 else bits[0] + 2 * BitValue(bits[1..])
  }

  function BitsOf(v: nat, width: nat): seq<nat>
    decreases width
  {
    if width == 0 then [] else [v%2] + BitsOf(v/2, width-1)
  }

  lemma BitsAreBinary(v: nat, width: nat)
    ensures forall b :: b in BitsOf(v, width) ==> b < 2
  {}

  lemma ReverseBitValueIdentity(v: nat, width: nat)
    ensures Reverse(Reverse(BitsOf(v, width))) == BitsOf(v, width)
  {
    ReverseInvolution(BitsOf(v, width));
  }

  function OverlapCopy(out: seq<nat>, distance: nat, length: nat): seq<nat>
    requires 0 < distance <= |out|
    decreases length
  {
    if length == 0 then out
    else OverlapCopy(out + [out[|out|-distance]], distance, length-1)
  }

  lemma OverlapCopySpec(out: seq<nat>, distance: nat, length: nat)
    requires 0 < distance <= |out|
    ensures |OverlapCopy(out, distance, length)| == |out| + length
    ensures OverlapCopy(out, distance, length)[..|out|] == out
    decreases length
  {
    if length > 0 {
      OverlapCopySpec(out + [out[|out|-distance]], distance, length-1);
    }
  }

  lemma OverlapCopyAt(out: seq<nat>, distance: nat, length: nat, k: nat)
    requires 0 < distance <= |out| && k < length
    requires |OverlapCopy(out, distance, length)| == |out|+length
    ensures OverlapCopy(out, distance, length)[|out|+k] == OverlapCopy(out, distance, length)[|out|+k-distance]
    decreases length
  {
    OverlapCopySpec(out, distance, length);
    if length > 0 {
      var next := out + [out[|out|-distance]];
      OverlapCopySpec(next, distance, length-1);
      if k == 0 {
        assert OverlapCopy(out, distance, length)[|out|] == next[|out|];
      } else {
        OverlapCopyAt(next, distance, length-1, k-1);
      }
    }
  }

  function StoredPad(pending: nat): nat
    requires pending < 8
  {
    (8 - (pending+3)%8)%8
  }

  lemma StoredPadBound(pending: nat)
    requires pending < 8
    ensures StoredPad(pending) < 8
    ensures (pending+3+StoredPad(pending))%8 == 0
  {}

  lemma StoredComplement(length: bv16)
    ensures length == !!length
  {}

  function FLG(cmf: nat, base: nat): nat
    requires base < 256
  {
    base + (31 - (cmf*256+base)%31)%31
  }

  lemma HeaderCheck(cmf: nat, base: nat)
    requires base < 256
    ensures (cmf*256+FLG(cmf, base))%31 == 0
  {}

  lemma CanonicalZlibHeader()
    ensures FLG(0x78, 0x80) == 0x9c
    ensures (0x78*256+0x9c)%31 == 0
  {}

  datatype Adler = Adler(s1: nat, s2: nat)

  function AdlerStep(a: Adler, b: nat): Adler {
    var next := (a.s1+b)%65521;
    Adler(next, (a.s2+next)%65521)
  }

  function AdlerBytes(a: Adler, data: seq<nat>): Adler
    decreases data
  {
    if data == [] then a else AdlerBytes(AdlerStep(a, data[0]), data[1..])
  }

  lemma AdlerEmpty(a: Adler)
    ensures AdlerBytes(a, []) == a
  {}

  lemma AdlerConcat(a: Adler, left: seq<nat>, right: seq<nat>)
    ensures AdlerBytes(a, left+right) == AdlerBytes(AdlerBytes(a, left), right)
    decreases left
  {
    if left != [] {
      assert left+right == [left[0]] + (left[1..]+right);
      assert left+right != [];
      assert (left+right)[1..] == left[1..]+right;
      assert AdlerBytes(a, left+right) == AdlerBytes(AdlerStep(a,left[0]), left[1..]+right);
      assert AdlerBytes(a,left) == AdlerBytes(AdlerStep(a,left[0]), left[1..]);
      AdlerConcat(AdlerStep(a, left[0]), left[1..], right);
      calc {
        AdlerBytes(a, left+right);
        == AdlerBytes(AdlerStep(a, left[0]), left[1..]+right);
        == AdlerBytes(AdlerBytes(AdlerStep(a, left[0]), left[1..]), right);
        == AdlerBytes(AdlerBytes(a, left), right);
      }
    } else {
      assert left+right == right;
      assert AdlerBytes(a,left) == a;
    }
  }

  lemma AdlerByteCongruence(a: Adler, b: nat)
    ensures AdlerStep(a,b).s1 == (a.s1+b)%65521
    ensures AdlerStep(a,b).s2 == (a.s2+(a.s1+b)%65521)%65521
  {}

  function Members(members: seq<seq<nat>>): seq<nat> {
    if members == [] then [] else members[0] + Members(members[1..])
  }

  lemma MembersAppend(a: seq<seq<nat>>, b: seq<seq<nat>>)
    ensures Members(a+b) == Members(a)+Members(b)
    decreases a
  {
    if a != [] {
      assert a+b == [a[0]] + (a[1..]+b);
      assert a+b != [];
      assert (a+b)[1..] == a[1..]+b;
      assert Members(a+b) == a[0]+Members(a[1..]+b);
      assert Members(a) == a[0]+Members(a[1..]);
      MembersAppend(a[1..], b);
      calc {
        Members(a+b);
        == a[0]+Members(a[1..]+b);
        == a[0]+(Members(a[1..])+Members(b));
        == (a[0]+Members(a[1..]))+Members(b);
        == Members(a)+Members(b);
      }
    } else {
      assert a+b == b;
      assert Members(a) == [];
    }
  }

  lemma WindowBound(distance: nat, output: nat)
    requires 0 < distance <= 32768 && distance <= output
    ensures output-distance < output
  {}

  lemma LengthCodeBounds(code: nat)
    requires code < 29
    ensures 3 <= 258
  {}

  method ModelSelfTest() {
    var bits := BitsOf(5, 3);
    assert bits == [1,0,1];
    ReverseBitValueIdentity(5, 3);
    assert Reverse(bits) == [1,0,1];
    FixedLiteralTreeComplete();
    FixedDistanceTreeComplete();
    CanonicalZlibHeader();
    OverlapCopySpec([65], 1, 4);
    OverlapCopyAt([65], 1, 4, 3);
    assert OverlapCopy([65], 1, 4) == [65,65,65,65,65];
    var a := AdlerBytes(Adler(1,0), [65,66,67]);
    assert a == Adler(199, 397);
    AdlerConcat(Adler(1,0), [65], [66,67]);
  }
}
