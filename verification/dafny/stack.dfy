// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 2 Dafny model for pluto/stack (stack/stack.go, stack/capabilities.go):
// slice-backed LIFO stack verified for sequence abstraction, top-down Slice
// ordering, order-sensitive Equal, independent Clone, Truncate, bounds safety,
// and total termination.

module StackModel {

  // Reverses a sequence (stack's public Slice/All order is top-down = Rev(data)).
  ghost function RevSeq(s: seq<int>): seq<int>
    decreases |s|
  {
    if |s| == 0 then []
    else [s[|s| - 1]] + RevSeq(s[..|s| - 1])
  }

  lemma RevSeqLen(s: seq<int>)
    ensures |RevSeq(s)| == |s|
    decreases |s|
  {
    if |s| > 0 {
      RevSeqLen(s[..|s| - 1]);
    }
  }

  lemma RevSeqIndex(s: seq<int>, i: int)
    requires 0 <= i < |s|
    ensures |RevSeq(s)| == |s|
    ensures RevSeq(s)[i] == s[|s| - 1 - i]
    decreases |s|
  {
    RevSeqLen(s);
    if i > 0 {
      RevSeqIndex(s[..|s| - 1], i - 1);
    }
  }

  class IntStack {
    // Internal bottom-to-top backing slice (matches stack.go:data).
    var data: seq<int>

    // Abstract LIFO sequence, top element at index 0.
    ghost function TopDown(): seq<int>
      reads this
    {
      RevSeq(data)
    }

    constructor ()
      ensures data == []
      ensures TopDown() == []
    {
      data := [];
    }

    function Len(): int
      reads this
      ensures Len() == |data|
    {
      |data|
    }

    predicate IsEmpty()
      reads this
      ensures IsEmpty() <==> |data| == 0
    {
      |data| == 0
    }

    method Push(t: int)
      modifies this
      ensures data == old(data) + [t]
      ensures TopDown() == [t] + old(TopDown())
    {
      data := data + [t];
      assert data[..|data| - 1] == old(data);
    }

    method Pop() returns (rv: int, ok: bool)
      modifies this
      ensures old(|data|) == 0 ==> !ok && rv == 0 && data == []
      ensures old(|data|) > 0 ==>
        ok &&
        rv == old(data[|data| - 1]) &&
        data == old(data[..|data| - 1]) &&
        old(TopDown()) == [rv] + TopDown()
    {
      if |data| == 0 {
        return 0, false;
      }
      var last := |data| - 1;
      rv := data[last];
      data := data[..last];
      return rv, true;
    }

    function Peek(): (int, bool)
      reads this
      ensures var (v, ok) := Peek();
              if |data| == 0 then !ok && v == 0
              else ok && v == data[|data| - 1] && v == TopDown()[0]
    {
      if |data| == 0 then (0, false)
      else (data[|data| - 1], true)
    }

    method Truncate()
      modifies this
      ensures data == []
      ensures TopDown() == []
    {
      data := [];
    }

    // Mirrors stack/capabilities.go:Slice (top-down order).
    method Slice() returns (items: seq<int>)
      ensures items == TopDown()
    {
      items := [];
      var i := |data| - 1;
      while i >= 0
        invariant -1 <= i < |data|
        invariant |items| == |data| - 1 - i
        invariant forall k :: 0 <= k < |items| ==> items[k] == data[|data| - 1 - k]
        decreases i + 1
      {
        items := items + [data[i]];
        i := i - 1;
      }
      RevSeqLen(data);
      forall k | 0 <= k < |data|
        ensures items[k] == RevSeq(data)[k]
      {
        RevSeqIndex(data, k);
      }
    }

    // Mirrors stack/capabilities.go:Equal (order-sensitive sequence equality).
    method Equal(other: IntStack) returns (eq: bool)
      ensures eq <==> (data == other.data)
      ensures eq <==> (TopDown() == other.TopDown())
    {
      if |data| != |other.data| {
        RevSeqLen(data);
        RevSeqLen(other.data);
        return false;
      }
      var i := 0;
      while i < |data|
        invariant 0 <= i <= |data|
        invariant forall k :: 0 <= k < i ==> data[k] == other.data[k]
        decreases |data| - i
      {
        if data[i] != other.data[i] {
          RevSeqIndex(data, |data| - 1 - i);
          RevSeqIndex(other.data, |data| - 1 - i);
          return false;
        }
        i := i + 1;
      }
      assert data == other.data;
      return true;
    }

    // Mirrors stack/capabilities.go:Clone (fresh independent copy).
    method Clone() returns (dup: IntStack)
      ensures fresh(dup)
      ensures dup.data == data
      ensures dup.TopDown() == TopDown()
    {
      dup := new IntStack();
      dup.data := data;
    }
  }
}
