include "framing.dfy"

module LZ4BZip2 {
  import F = FramedCompression

  function Pow2(n: nat): nat {
    if n == 0 then 1 else 2 * Pow2(n - 1)
  }

  predicate ValidOffset(out: seq<nat>, offset: nat) {
    0 < offset <= |out| && offset <= 65535
  }

  function LZ4Copy(out: seq<nat>, offset: nat, length: nat): seq<nat>
    requires ValidOffset(out, offset)
  {
    F.OverlapCopy(out, offset, length)
  }

  lemma LZ4CopySafe(out: seq<nat>, offset: nat, length: nat)
    requires ValidOffset(out, offset)
    ensures |LZ4Copy(out, offset, length)| == |out| + length
    ensures LZ4Copy(out, offset, length)[..|out|] == out
  {
    F.OverlapCopySpec(out, offset, length);
  }

  lemma LZ4CopyAt(out: seq<nat>, offset: nat, length: nat, k: nat)
    requires ValidOffset(out, offset) && k < length
    ensures |LZ4Copy(out, offset, length)| == |out| + length
    ensures LZ4Copy(out, offset, length)[|out| + k] == LZ4Copy(out, offset, length)[|out| + k - offset]
  {
    F.OverlapCopySpec(out, offset, length);
    F.OverlapCopyAt(out, offset, length, k);
  }

  function ZeroDigits(n: nat): seq<nat>
    ensures forall d :: d in ZeroDigits(n) ==> d == 0 || d == 1
  {
    if n == 0 then []
    else if n % 2 == 1 then [0] + ZeroDigits((n - 1) / 2)
    else [1] + ZeroDigits((n - 2) / 2)
  }

  function ZeroValueFrom(digits: seq<nat>, power: nat): nat {
    if digits == [] then 0
    else (if digits[0] == 0 then power else 2 * power) + ZeroValueFrom(digits[1..], 2 * power)
  }

  function ZeroValue(digits: seq<nat>): nat {
    ZeroValueFrom(digits, 1)
  }

  lemma ZeroRunRoundTripFrom(n: nat, power: nat)
    ensures ZeroValueFrom(ZeroDigits(n), power) == power * n
  {
    if n == 0 {
    } else if n % 2 == 1 {
      ZeroRunRoundTripFrom((n - 1) / 2, 2 * power);
    } else {
      ZeroRunRoundTripFrom((n - 2) / 2, 2 * power);
    }
  }

  lemma ZeroRunRoundTrip(n: nat)
    ensures ZeroValue(ZeroDigits(n)) == n
  {
    ZeroRunRoundTripFrom(n, 1);
  }

  function MTFStep(list: seq<nat>, pos: nat): (nat, seq<nat>)
    requires pos < |list|
  {
    (list[pos], [list[pos]] + list[..pos] + list[pos + 1..])
  }

  lemma MTFPreserves(list: seq<nat>, pos: nat)
    requires pos < |list|
    ensures MTFStep(list, pos).0 == list[pos]
    ensures |MTFStep(list, pos).1| == |list|
    ensures multiset(MTFStep(list, pos).1) == multiset(list)
  {
    assert list == list[..pos] + [list[pos]] + list[pos + 1..];
    assert MTFStep(list, pos).1 == [list[pos]] + list[..pos] + list[pos + 1..];
  }

  function CountByte(s: seq<nat>, b: nat): nat {
    if s == [] then 0 else (if s[0] == b then 1 else 0) + CountByte(s[1..], b)
  }

  lemma CountByteBound(s: seq<nat>, b: nat)
    ensures CountByte(s, b) <= |s|
  {
  }

  function LessCount(s: seq<nat>, b: nat): nat {
    if s == [] then 0 else (if s[0] < b then 1 else 0) + LessCount(s[1..], b)
  }

  lemma LessCountBound(s: seq<nat>, b: nat)
    ensures LessCount(s, b) <= |s|
  {
  }

  function RankBefore(s: seq<nat>, i: nat): nat
    requires i <= |s|
  {
    CountByte(s[..i], if i < |s| then s[i] else 0)
  }

  function BWTNext(last: seq<nat>, i: nat): nat
    requires i < |last|
  {
    LessCount(last, last[i]) + RankBefore(last, i)
  }

  lemma RankBeforeBound(last: seq<nat>, i: nat)
    requires i < |last|
    ensures RankBefore(last, i) < |last|
  {
    CountByteBound(last[..i], last[i]);
  }

  lemma BWTNextBound(last: seq<nat>, i: nat)
    requires i < |last|
    ensures BWTNext(last, i) < |last|
  {
    LessCountBound(last, last[i]);
    RankBeforeBound(last, i);
    assert LessCount(last, last[i]) + CountByte(last, last[i]) <= |last| by {
      LessPlusEqual(last, last[i]);
    }
    assert RankBefore(last, i) < CountByte(last, last[i]) by {
      RankStrict(last, i);
    }
  }

  lemma LessPlusEqual(s: seq<nat>, b: nat)
    ensures LessCount(s, b) + CountByte(s, b) <= |s|
  {
  }

  lemma RankStrict(last: seq<nat>, i: nat)
    requires i < |last|
    ensures RankBefore(last, i) < CountByte(last, last[i])
  {
    assert last == last[..i] + [last[i]] + last[i + 1..];
    assert RankBefore(last, i) == CountByte(last[..i], last[i]);
    assert last == (last[..i] + [last[i]]) + last[i + 1..];
    CountByteAppend(last[..i] + [last[i]], last[i + 1..], last[i]);
    CountByteAppend(last[..i], [last[i]], last[i]);
    assert CountByte(last, last[i]) == CountByte(last[..i], last[i]) + 1 + CountByte(last[i + 1..], last[i]);
  }

  lemma CountByteAppend(a: seq<nat>, b: seq<nat>, x: nat)
    ensures CountByte(a + b, x) == CountByte(a, x) + CountByte(b, x)
  {
    if a == [] {
      assert a + b == b;
    } else {
      assert a + b == [a[0]] + (a[1..] + b);
      CountByteAppend(a[1..], b, x);
    }
  }

  function BWTWalk(last: seq<nat>, ptr: nat, fuel: nat): seq<nat>
    requires ptr < |last|
    requires fuel <= |last|
    decreases fuel
  {
    if fuel == 0 then []
    else
      var next := BWTNext(last, ptr);
      BWTNextBound(last, ptr);
      [last[next]] + BWTWalk(last, next, fuel - 1)
  }

  lemma BWTWalkLength(last: seq<nat>, ptr: nat, fuel: nat)
    requires ptr < |last|
    requires fuel <= |last|
    ensures |BWTWalk(last, ptr, fuel)| == fuel
    decreases fuel
  {
    if fuel > 0 {
      BWTNextBound(last, ptr);
      BWTWalkLength(last, BWTNext(last, ptr), fuel - 1);
    }
  }

  function RLE1Chunks(run: nat): seq<nat> {
    if run == 0 then []
    else if run >= 4 then [if run >= 259 then 259 else run] + RLE1Chunks(if run >= 259 then run - 259 else 0)
    else [run]
  }

  function Sum(s: seq<nat>): nat {
    if s == [] then 0 else s[0] + Sum(s[1..])
  }

  lemma RLE1ChunksSpec(run: nat)
    ensures Sum(RLE1Chunks(run)) == run
    ensures forall c :: c in RLE1Chunks(run) ==> 0 < c <= 259
  {
  }
}
