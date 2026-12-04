// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 2 Dafny model for pluto/evicting_queue (evicting_queue/evicting_queue.go):
// fixed-capacity FIFO ring buffer with division-free `wrap`, two-segment
// materialization, automatic oldest-element eviction, and fast-path PushAll.
//
// Proves:
//   - ring representation invariant (`0 <= head < cap`, `0 <= length <= cap`);
//   - division-free `wrap(index)` stays in `[0, cap)` for all `[0, 2*cap)`;
//   - exact logical sequence refinement for Push, PushAll (both fast and
//     incremental paths), Pop, Peek, Clear, Slice (two-segment equivalence),
//     Clone, and rotation-independent Equal (ignoring capacity);
//   - bounds safety and total termination.

module EvictingQueueModel {

  // Pure mathematical specification of bounded FIFO eviction: keep at most the
  // newest `cap` elements of `s`.
  ghost function SuffixCap(s: seq<int>, cap: int): seq<int>
    requires cap >= 0
  {
    if |s| <= cap then s else s[|s| - cap..]
  }

  lemma SuffixCapAppendOne(s: seq<int>, x: int, cap: int)
    requires cap >= 0 && |s| <= cap
    ensures SuffixCap(s + [x], cap) ==
      (if cap == 0 then []
       else if |s| == cap then s[1..] + [x]
       else s + [x])
  {}

  lemma SuffixCapAssoc(a: seq<int>, b: seq<int>, x: int, cap: int)
    requires cap >= 0
    ensures SuffixCap(SuffixCap(a + b, cap) + [x], cap) == SuffixCap(a + (b + [x]), cap)
  {
    assert (a + b) + [x] == a + (b + [x]);
  }

  class EvictingQueue {
    const data: array<int>
    var head: int
    var length: int

    ghost predicate Valid()
      reads this, data
    {
      0 <= length <= data.Length &&
      (data.Length == 0 ==> head == 0) &&
      (data.Length > 0 ==> 0 <= head < data.Length)
    }

    // Division-free ring index reduction matching evicting_queue.go:wrap.
    function Wrap(index: int): int
      reads this
      requires data.Length > 0
      requires 0 <= index < 2 * data.Length
      ensures 0 <= Wrap(index) < data.Length
    {
      if index >= data.Length then index - data.Length else index
    }

    // Abstract oldest-to-newest logical sequence.
    ghost function LogicalSeq(): seq<int>
      reads this, data
      requires Valid()
    {
      if length == 0 then []
      else
        var s := data[..];
        var h := head;
        var cap := data.Length;
        var n := length;
        seq(n, k requires 0 <= k < n => s[if h + k >= cap then h + k - cap else h + k])
    }

    constructor (capacity: int)
      requires capacity >= 0
      ensures Valid()
      ensures fresh(data)
      ensures data.Length == capacity
      ensures head == 0 && length == 0
      ensures LogicalSeq() == []
    {
      data := new int[capacity](_ => 0);
      head := 0;
      length := 0;
    }

    function Capacity(): int
      reads this
    {
      data.Length
    }

    function Len(): int
      reads this
    {
      length
    }

    function RemainingCapacity(): int
      reads this, data
      requires Valid()
      ensures RemainingCapacity() == Capacity() - Len()
      ensures 0 <= RemainingCapacity() <= Capacity()
    {
      data.Length - length
    }

    predicate IsEmpty()
      reads this
    {
      length == 0
    }

    // Mirrors evicting_queue.go:Push.
    method Push(value: int)
      requires Valid()
      modifies this, data
      ensures Valid()
      ensures LogicalSeq() == SuffixCap(old(LogicalSeq()) + [value], Capacity())
    {
      var cap := data.Length;
      if cap == 0 {
        return;
      }
      ghost var oldLog := LogicalSeq();
      SuffixCapAppendOne(oldLog, value, cap);
      if length == cap {
        var oldHead := head;
        data[oldHead] := value;
        head := Wrap(oldHead + 1);
        forall k | 0 <= k < cap - 1
          ensures LogicalSeq()[k] == oldLog[k + 1]
        {
          var idx := Wrap(head + k);
          assert idx == Wrap(oldHead + k + 1);
          assert idx != oldHead;
        }
        assert LogicalSeq()[cap - 1] == value;
        return;
      }
      var tailPos := Wrap(head + length);
      data[tailPos] := value;
      length := length + 1;
      forall k | 0 <= k < old(length)
        ensures LogicalSeq()[k] == oldLog[k]
      {
        assert Wrap(head + k) != tailPos;
      }
      assert LogicalSeq()[old(length)] == value;
    }

    // Mirrors evicting_queue.go:PushAll (both fast path and incremental path).
    method PushAll(values: seq<int>)
      requires Valid()
      modifies this, data
      ensures Valid()
      ensures LogicalSeq() == SuffixCap(old(LogicalSeq()) + values, Capacity())
    {
      if |values| == 0 {
        assert old(LogicalSeq()) + values == old(LogicalSeq());
        return;
      }
      var cap := data.Length;
      if cap == 0 {
        return;
      }
      ghost var oldLog := LogicalSeq();
      if |values| >= cap {
        var start := |values| - cap;
        var i := 0;
        while i < cap
          invariant 0 <= i <= cap
          invariant forall k :: 0 <= k < i ==> data[k] == values[start + k]
          decreases cap - i
        {
          data[i] := values[start + i];
          i := i + 1;
        }
        head := 0;
        length := cap;
        assert LogicalSeq() == values[start..];
        assert (oldLog + values)[|oldLog + values| - cap..] == values[start..];
        return;
      }
      var idx := 0;
      while idx < |values|
        invariant 0 <= idx <= |values|
        invariant Valid()
        invariant LogicalSeq() == SuffixCap(oldLog + values[..idx], cap)
        decreases |values| - idx
      {
        ghost var prefix := values[..idx];
        assert values[..idx + 1] == prefix + [values[idx]];
        SuffixCapAssoc(oldLog, prefix, values[idx], cap);
        Push(values[idx]);
        idx := idx + 1;
      }
      assert values[..|values|] == values;
    }

    // Mirrors evicting_queue.go:Pop (clears vacated slot and resets head on drain).
    method Pop() returns (value: int, ok: bool)
      requires Valid()
      modifies this, data
      ensures Valid()
      ensures old(length) == 0 ==> !ok && value == 0 && LogicalSeq() == []
      ensures old(length) > 0 ==>
        ok && value == old(LogicalSeq()[0]) &&
        old(LogicalSeq()) == [value] + LogicalSeq() &&
        (length == 0 ==> head == 0)
    {
      if length == 0 {
        return 0, false;
      }
      ghost var oldLog := LogicalSeq();
      var oldHead := head;
      value := data[oldHead];
      data[oldHead] := 0;
      head := Wrap(oldHead + 1);
      length := length - 1;
      if length == 0 {
        head := 0;
      } else {
        forall k | 0 <= k < length
          ensures LogicalSeq()[k] == oldLog[k + 1]
        {
          assert Wrap(head + k) == Wrap(oldHead + k + 1);
          assert Wrap(head + k) != oldHead;
        }
      }
      return value, true;
    }

    // Mirrors evicting_queue.go:Peek.
    function Peek(): (int, bool)
      reads this, data
      requires Valid()
      ensures var (v, ok) := Peek();
              if length == 0 then !ok && v == 0
              else ok && v == LogicalSeq()[0]
    {
      if length == 0 then (0, false)
      else (data[head], true)
    }

    // Mirrors evicting_queue.go:Clear.
    method Clear()
      requires Valid()
      modifies this, data
      ensures Valid()
      ensures head == 0 && length == 0 && LogicalSeq() == []
      ensures forall k :: 0 <= k < data.Length ==> data[k] == 0
    {
      var i := 0;
      while i < data.Length
        invariant 0 <= i <= data.Length
        invariant forall k :: 0 <= k < i ==> data[k] == 0
        decreases data.Length - i
      {
        data[i] := 0;
        i := i + 1;
      }
      head := 0;
      length := 0;
    }

    // Mirrors evicting_queue.go:segments + Slice (proves two-segment copy == LogicalSeq).
    method Slice() returns (out: seq<int>)
      requires Valid()
      ensures out == LogicalSeq()
    {
      if length == 0 {
        return [];
      }
      var end := head + length;
      if end <= data.Length {
        out := data[head..end];
        assert forall k :: 0 <= k < length ==> out[k] == LogicalSeq()[k];
        return out;
      }
      var first := data[head..];
      var second := data[..end - data.Length];
      out := first + second;
      forall k | 0 <= k < length
        ensures out[k] == LogicalSeq()[k]
      {
        if k < |first| {
          assert out[k] == data[head + k];
        } else {
          assert out[k] == data[k - |first|];
          assert Wrap(head + k) == head + k - data.Length == k - |first|;
        }
      }
      return out;
    }

    // Mirrors evicting_queue.go:Clone (independent array, head == 0, same capacity & logical contents).
    method Clone() returns (dup: EvictingQueue)
      requires Valid()
      ensures fresh(dup) && fresh(dup.data)
      ensures dup.Valid()
      ensures dup.Capacity() == Capacity()
      ensures dup.head == 0 && dup.length == length
      ensures dup.LogicalSeq() == LogicalSeq()
    {
      dup := new EvictingQueue(data.Length);
      var elems := Slice();
      var i := 0;
      while i < length
        invariant 0 <= i <= length
        invariant dup.head == 0
        invariant forall k :: 0 <= k < i ==> dup.data[k] == elems[k]
        decreases length - i
      {
        dup.data[i] := elems[i];
        i := i + 1;
      }
      dup.length := length;
      assert forall k :: 0 <= k < length ==> dup.LogicalSeq()[k] == elems[k];
    }

    // Mirrors evicting_queue.go:Equal (rotation-independent, ignores capacity).
    method Equal(other: EvictingQueue) returns (eq: bool)
      requires Valid() && other.Valid()
      ensures eq <==> (LogicalSeq() == other.LogicalSeq())
    {
      if length != other.length {
        return false;
      }
      if length == 0 {
        return true;
      }
      var pos := head;
      var otherPos := other.head;
      var i := 0;
      while i < length
        invariant 0 <= i <= length
        invariant pos == Wrap(head + i)
        invariant otherPos == other.Wrap(other.head + i)
        invariant forall k :: 0 <= k < i ==> LogicalSeq()[k] == other.LogicalSeq()[k]
        decreases length - i
      {
        if data[pos] != other.data[otherPos] {
          assert LogicalSeq()[i] != other.LogicalSeq()[i];
          return false;
        }
        pos := Wrap(pos + 1);
        otherPos := other.Wrap(otherPos + 1);
        i := i + 1;
      }
      assert LogicalSeq() == other.LogicalSeq();
      return true;
    }
  }
}
