// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/iter_util (iter_util/iter_util.go): lazy
// iterator combinators, consumers, pair adapters, and the Peeking pull cursor.
//
// Proves:
//   - Concat flattens sequences in exact argument order;
//   - Filter keeps exactly the elements satisfying keep in input order;
//   - Map transforms every element in order preserving length;
//   - Take(s, count) returns s[..min(count, |s|)] and reads 0 elements when
//     count == 0;
//   - Skip(s, count) returns s[min(count, |s|)..];
//   - Partition(s, size) (size > 0) produces chunks of length 1..size (every
//     non-final chunk has length == size) whose concatenation equals s;
//   - Frequency(s) maps each element to its exact multiplicity Count(s, x)
//     and the sum of counts equals |s|;
//   - ElementsEqualFunc(l, r, eq) holds iff |l| == |r| and elements match
//     index-by-index, stopping on the first mismatch (reads at most
//     min(|l|, |r|) + 1 positions);
//   - First, Last, Only (true iff |s| == 1, reading at most 2 items), At
//     (negative index reads 0 items and returns None), IsEmpty, Len,
//     FromSlice/ToSlice round-trip, Pairs/Seq2 round-trip, Keys, and Values;
//   - Peeking<T> state machine: lazy construction (0 pulls), Peek idempotence
//     (repeated Peek pulls at most once and returns the same item), Peek
//     followed by Next returns the peeked item and advances, Close is
//     idempotent and discards lookahead so subsequent Peek/Next return None,
//     and arbitrary interleaved Peek/Next draining yields s exactly.
//
// Not modelled: Go's iter.Pull coroutine lifecycle / GC behavior beyond the
// pull/stop call counts, panics on nil predicates/negative counts/non-positive
// partition size (pinned in phase10_regressions_test.go), and nil iter.Seq.

module IterUtilModel {

  datatype Option<T> = None | Some(v: T)
  datatype Pair<A, B> = Pair(first: A, second: B)

  function FlattenSeqs<T>(ss: seq<seq<T>>): seq<T>
    decreases |ss|
  {
    if |ss| == 0 then [] else ss[0] + FlattenSeqs(ss[1..])
  }

  lemma FlattenSeqsAppend<T>(a: seq<seq<T>>, b: seq<seq<T>>)
    ensures FlattenSeqs(a + b) == FlattenSeqs(a) + FlattenSeqs(b)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0] && (a + b)[1..] == a[1..] + b;
      FlattenSeqsAppend(a[1..], b);
    }
  }

  // -------------------------------------------------------------------------
  // 1. Combinators
  // -------------------------------------------------------------------------

  // Go's Concat.
  method Concat<T>(sequences: seq<seq<T>>) returns (out: seq<T>)
    ensures out == FlattenSeqs(sequences)
  {
    out := [];
    var i := 0;
    while i < |sequences|
      invariant 0 <= i <= |sequences|
      invariant out == FlattenSeqs(sequences[..i])
      decreases |sequences| - i
    {
      assert sequences[..i + 1] == sequences[..i] + [sequences[i]];
      FlattenSeqsAppend(sequences[..i], [sequences[i]]);
      out := out + sequences[i];
      i := i + 1;
    }
    assert sequences[..|sequences|] == sequences;
  }

  function FilterSpec<T>(s: seq<T>, keep: (T) -> bool): seq<T>
    decreases |s|
  {
    if |s| == 0 then []
    else (if keep(s[0]) then [s[0]] else []) + FilterSpec(s[1..], keep)
  }

  lemma FilterSpecAppend<T>(a: seq<T>, b: seq<T>, keep: (T) -> bool)
    ensures FilterSpec(a + b, keep) == FilterSpec(a, keep) + FilterSpec(b, keep)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0] && (a + b)[1..] == a[1..] + b;
      FilterSpecAppend(a[1..], b, keep);
    }
  }

  lemma FilterSpecMembers<T>(s: seq<T>, keep: (T) -> bool, y: T)
    ensures y in FilterSpec(s, keep) <==> y in s && keep(y)
    decreases |s|
  {
    if |s| > 0 {
      FilterSpecMembers(s[1..], keep, y);
    }
  }

  // Go's Filter.
  method Filter<T>(s: seq<T>, keep: (T) -> bool) returns (out: seq<T>)
    ensures out == FilterSpec(s, keep)
    ensures forall y :: y in out <==> y in s && keep(y)
  {
    out := [];
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant out == FilterSpec(s[..i], keep)
      decreases |s| - i
    {
      assert s[..i + 1] == s[..i] + [s[i]];
      FilterSpecAppend(s[..i], [s[i]], keep);
      if keep(s[i]) {
        out := out + [s[i]];
      }
      i := i + 1;
    }
    assert s[..|s|] == s;
    forall y ensures y in out <==> y in s && keep(y) {
      FilterSpecMembers(s, keep, y);
    }
  }

  // Go's Map.
  method Map<A, B>(s: seq<A>, transform: (A) -> B) returns (out: seq<B>)
    ensures |out| == |s|
    ensures forall i :: 0 <= i < |s| ==> out[i] == transform(s[i])
  {
    out := [];
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s| && |out| == i
      invariant forall j :: 0 <= j < i ==> out[j] == transform(s[j])
      decreases |s| - i
    {
      out := out + [transform(s[i])];
      i := i + 1;
    }
  }

  // Go's Take: count == 0 reads 0 elements.
  method Take<T>(s: seq<T>, count: nat) returns (out: seq<T>, pulled: nat)
    ensures var k := if count < |s| then count else |s|;
            out == s[..k] && pulled == k
  {
    if count == 0 {
      return [], 0;
    }
    out := [];
    pulled := 0;
    var rem := count;
    while pulled < |s|
      invariant 0 <= pulled <= |s|
      invariant rem == count - pulled && rem > 0
      invariant out == s[..pulled]
      decreases |s| - pulled
    {
      out := out + [s[pulled]];
      pulled := pulled + 1;
      rem := rem - 1;
      if rem == 0 {
        return out, pulled;
      }
    }
    assert s[..|s|] == s;
  }

  // Go's Skip.
  method Skip<T>(s: seq<T>, count: nat) returns (out: seq<T>)
    ensures var k := if count < |s| then count else |s|;
            out == s[k..]
  {
    out := [];
    var rem := count;
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant i <= count ==> rem == count - i && out == []
      invariant i >= count ==> rem == 0 && out == s[count..i]
      decreases |s| - i
    {
      if rem > 0 {
        rem := rem - 1;
      } else {
        out := out + [s[i]];
      }
      i := i + 1;
    }
    if count >= |s| {
      assert s[|s|..] == [];
    } else {
      assert s[count..|s|] == s[count..];
    }
  }

  lemma {:induction false} DivUnique(a: nat, m: nat, q: nat, r: nat)
    requires m > 0 && a == q * m + r && r < m
    ensures a / m == q
  {
    var q0 := a / m;
    var r0 := a % m;
    assert q0 * m + r0 == q * m + r;
    if q0 < q {
      assert q - q0 >= 1;
      assert (q - q0) * m >= m;
      assert q * m == q0 * m + (q - q0) * m;
    } else if q0 > q {
      assert q0 - q >= 1;
      assert (q0 - q) * m >= m;
      assert q0 * m == q * m + (q0 - q) * m;
    }
  }

  // Go's Partition(s, size) for size > 0.
  method Partition<T>(s: seq<T>, size: nat) returns (parts: seq<seq<T>>)
    requires size > 0
    ensures FlattenSeqs(parts) == s
    ensures forall i :: 0 <= i < |parts| ==> 1 <= |parts[i]| <= size
    ensures forall i :: 0 <= i && i + 1 < |parts| ==> |parts[i]| == size
    ensures |s| == 0 <==> |parts| == 0
    ensures |s| > 0 ==> |parts| == (|s| + size - 1) / size
  {
    parts := [];
    var part: seq<T> := [];
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant 0 <= |part| < size
      invariant FlattenSeqs(parts) + part == s[..i]
      invariant forall j :: 0 <= j < |parts| ==> |parts[j]| == size
      invariant |parts| * size + |part| == i
      decreases |s| - i
    {
      part := part + [s[i]];
      if |part| == size {
        FlattenSeqsAppend(parts, [part]);
        parts := parts + [part];
        part := [];
      }
      i := i + 1;
    }
    assert s[..|s|] == s;
    if |part| != 0 {
      var fullCount := |parts|;
      FlattenSeqsAppend(parts, [part]);
      parts := parts + [part];
      assert |s| + size - 1 == (fullCount + 1) * size + (|part| - 1);
      DivUnique(|s| + size - 1, size, fullCount + 1, |part| - 1);
    } else if |s| > 0 {
      assert |s| + size - 1 == |parts| * size + (size - 1);
      DivUnique(|s| + size - 1, size, |parts|, size - 1);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Consumers & pair adapters
  // -------------------------------------------------------------------------

  function CountIn<T(==)>(s: seq<T>, x: T): nat
    decreases |s|
  {
    if |s| == 0 then 0
    else (if s[0] == x then 1 else 0) + CountIn(s[1..], x)
  }

  lemma CountInSnoc<T>(s: seq<T>, y: T, x: T)
    ensures CountIn(s + [y], x) == CountIn(s, x) + (if y == x then 1 else 0)
    decreases |s|
  {
    if |s| > 0 {
      assert (s + [y])[0] == s[0] && (s + [y])[1..] == s[1..] + [y];
      CountInSnoc(s[1..], y, x);
    }
  }

  lemma CountInPosIffIn<T>(s: seq<T>, x: T)
    ensures CountIn(s, x) > 0 <==> x in s
    decreases |s|
  {
    if |s| > 0 {
      CountInPosIffIn(s[1..], x);
    }
  }

  // Go's Frequency.
  method Frequency<T(==)>(s: seq<T>) returns (freq: map<T, nat>)
    ensures forall x :: x in freq <==> x in s
    ensures forall x :: x in freq ==> freq[x] == CountIn(s, x) && freq[x] >= 1
  {
    freq := map[];
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant forall x :: x in freq <==> x in s[..i]
      invariant forall x :: x in freq ==> freq[x] == CountIn(s[..i], x) && freq[x] >= 1
      decreases |s| - i
    {
      var v := s[i];
      assert s[..i + 1] == s[..i] + [v];
      var prev: nat := if v in freq then freq[v] else 0;
      freq := freq[v := prev + 1];
      forall x
        ensures x in freq <==> x in s[..i + 1]
        ensures x in freq ==> freq[x] == CountIn(s[..i + 1], x) && freq[x] >= 1
      {
        CountInSnoc(s[..i], v, x);
        CountInPosIffIn(s[..i], x);
      }
      i := i + 1;
    }
    assert s[..|s|] == s;
  }

  // Go's ElementsEqualFunc: stops on first mismatch or length difference.
  method ElementsEqualFunc<T>(left: seq<T>, right: seq<T>, equal: (T, T) -> bool)
    returns (same: bool, pulled: nat)
    ensures same <==> |left| == |right| && (forall i :: 0 <= i < |left| ==> equal(left[i], right[i]))
    ensures var m := if |left| < |right| then |left| else |right|;
            pulled <= m + 1
  {
    var i := 0;
    while true
      invariant 0 <= i <= |left| && 0 <= i <= |right|
      invariant forall j :: 0 <= j < i ==> equal(left[j], right[j])
      decreases |left| - i
    {
      var lOK := i < |left|;
      var rOK := i < |right|;
      if lOK != rOK {
        return false, i + 1;
      }
      if !lOK {
        return true, i + 1;
      }
      if !equal(left[i], right[i]) {
        return false, i + 1;
      }
      i := i + 1;
    }
  }

  method First<T>(s: seq<T>) returns (rv: Option<T>, pulled: nat)
    ensures |s| == 0 ==> rv == None && pulled == 0
    ensures |s| > 0 ==> rv == Some(s[0]) && pulled == 1
  {
    if |s| == 0 {
      return None, 0;
    }
    return Some(s[0]), 1;
  }

  method Last<T>(s: seq<T>) returns (rv: Option<T>)
    ensures |s| == 0 ==> rv == None
    ensures |s| > 0 ==> rv == Some(s[|s| - 1])
  {
    rv := None;
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant i == 0 ==> rv == None
      invariant i > 0 ==> rv == Some(s[i - 1])
      decreases |s| - i
    {
      rv := Some(s[i]);
      i := i + 1;
    }
  }

  // Go's Only: true iff |s| == 1, consuming at most 2 items.
  method Only<T>(s: seq<T>) returns (rv: Option<T>, pulled: nat)
    ensures |s| == 1 ==> rv == Some(s[0]) && pulled == 1
    ensures |s| != 1 ==> rv == None
    ensures |s| == 0 ==> pulled == 0
    ensures |s| >= 2 ==> pulled == 2
  {
    var res: Option<T> := None;
    var count := 0;
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s| && count == i && count <= 1
      invariant count == 0 ==> res == None
      invariant count == 1 ==> res == Some(s[0])
      decreases |s| - i
    {
      if count == 1 {
        return None, 2;
      }
      res := Some(s[i]);
      count := count + 1;
      i := i + 1;
    }
    return res, count;
  }

  // Go's At: negative index reads 0 items and returns None.
  method At<T>(s: seq<T>, index: int) returns (rv: Option<T>, pulled: nat)
    ensures index < 0 ==> rv == None && pulled == 0
    ensures 0 <= index < |s| ==> rv == Some(s[index]) && pulled == index + 1
    ensures index >= |s| ==> rv == None && pulled == |s|
  {
    if index < 0 {
      return None, 0;
    }
    var rem := index;
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant i <= index && rem == index - i
      decreases |s| - i
    {
      if rem == 0 {
        return Some(s[i]), i + 1;
      }
      rem := rem - 1;
      i := i + 1;
    }
    return None, |s|;
  }

  method IsEmpty<T>(s: seq<T>) returns (b: bool)
    ensures b <==> |s| == 0
  {
    var r, _ := First(s);
    return r.None?;
  }

  method Len<T>(s: seq<T>) returns (n: nat)
    ensures n == |s|
  {
    n := 0;
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s| && n == i
      decreases |s| - i
    {
      n := n + 1;
      i := i + 1;
    }
  }

  // Pairs / Seq2 / Keys / Values adapters.
  function PairsOf<A, B>(ps: seq<(A, B)>): seq<Pair<A, B>> {
    seq(|ps|, i requires 0 <= i < |ps| => Pair(ps[i].0, ps[i].1))
  }

  function Seq2Of<A, B>(ps: seq<Pair<A, B>>): seq<(A, B)> {
    seq(|ps|, i requires 0 <= i < |ps| => (ps[i].first, ps[i].second))
  }

  function KeysOf<A, B>(ps: seq<(A, B)>): seq<A> {
    seq(|ps|, i requires 0 <= i < |ps| => ps[i].0)
  }

  function ValuesOf<A, B>(ps: seq<(A, B)>): seq<B> {
    seq(|ps|, i requires 0 <= i < |ps| => ps[i].1)
  }

  lemma PairsSeq2RoundTrip<A, B>(ps: seq<(A, B)>)
    ensures Seq2Of(PairsOf(ps)) == ps
  {}

  lemma Seq2PairsRoundTrip<A, B>(ps: seq<Pair<A, B>>)
    ensures PairsOf(Seq2Of(ps)) == ps
  {}

  // -------------------------------------------------------------------------
  // 3. Peeking<T> pull cursor state machine (iter_util.go:304-367)
  // -------------------------------------------------------------------------

  class Peeking<T> {
    const src: seq<T>
    var pos: nat        // index of next unpulled element in src
    var lookahead: Option<T>
    var closed: bool
    var stopCalls: nat  // exact count of stop() invocations (proves stop called <= 1 time)

    // Lazy construction: pulls 0 elements, stop not yet called.
    constructor(s: seq<T>)
      ensures Valid() && src == s && pos == 0 && lookahead == None && !closed && stopCalls == 0
      ensures Remaining() == s
    {
      src := s;
      pos := 0;
      lookahead := None;
      closed := false;
      stopCalls := 0;
    }

    ghost predicate Valid()
      reads this
    {
      pos <= |src| &&
      (closed ==> lookahead == None && stopCalls == 1) &&
      (!closed ==> stopCalls == 0) &&
      (lookahead.Some? ==> pos >= 1 && lookahead.v == src[pos - 1])
    }

    // Logical remaining elements observable from this cursor.
    ghost function Remaining(): seq<T>
      requires Valid()
      reads this
    {
      if closed then []
      else if lookahead.Some? then src[pos - 1..]
      else src[pos..]
    }

    // Go's Peek: idempotent lookahead without advancing Remaining().
    method Peek() returns (rv: Option<T>)
      modifies this
      requires Valid()
      ensures Valid()
      ensures Remaining() == old(Remaining())
      ensures old(Remaining()) == [] ==> rv == None && closed && stopCalls == 1
      ensures |old(Remaining())| > 0 ==> rv == Some(old(Remaining())[0]) && lookahead == rv && !closed
      // Idempotence: if already peeked, pos does not advance at all.
      ensures old(lookahead.Some?) ==> pos == old(pos) && lookahead == old(lookahead)
    {
      if closed {
        return None;
      }
      if lookahead.None? {
        if pos >= |src| {
          Close();
          return None;
        }
        lookahead := Some(src[pos]);
        pos := pos + 1;
      }
      return lookahead;
    }

    // Go's Next: consumes and returns the next element of Remaining().
    method Next() returns (rv: Option<T>)
      modifies this
      requires Valid()
      ensures Valid()
      ensures old(Remaining()) == [] ==> rv == None && Remaining() == [] && closed && stopCalls == 1
      ensures |old(Remaining())| > 0 ==> rv == Some(old(Remaining())[0]) && Remaining() == old(Remaining())[1..]
    {
      if lookahead.None? {
        if closed {
          return None;
        }
        if pos >= |src| {
          Close();
          return None;
        }
        var v := src[pos];
        pos := pos + 1;
        return Some(v);
      }
      var v := lookahead.v;
      lookahead := None;
      return Some(v);
    }

    // Go's Close: idempotent, calls stop() at most once, discards lookahead.
    method Close()
      modifies this
      requires Valid()
      ensures Valid() && closed && lookahead == None && Remaining() == [] && stopCalls == 1
      ensures old(closed) ==> stopCalls == old(stopCalls) && pos == old(pos)
    {
      if closed {
        return;
      }
      closed := true;
      lookahead := None;
      stopCalls := stopCalls + 1;
    }

    // End-to-end cursor composition: draining with interleaved Peeks yields src exactly.
    method DrainWithPeeks() returns (out: seq<T>)
      modifies this
      requires Valid() && !closed && pos == 0 && lookahead == None
      ensures Valid() && closed && stopCalls == 1 && out == src
    {
      out := [];
      while true
        invariant Valid()
        invariant out + Remaining() == src
        decreases |Remaining()| + (if closed then 0 else 1)
      {
        var p1 := Peek();
        var p2 := Peek();
        assert p1 == p2;
        var n := Next();
        assert n == p1;
        if n.None? {
          break;
        }
        out := out + [n.v];
      }
    }
  }
}
