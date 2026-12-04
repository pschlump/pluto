// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 2 Dafny model for pluto/queue (queue/queue.go, queue/capabilities.go):
// slice-window FIFO queue verified for FIFO sequence refinement, Push/Enqueue,
// Pop, Dequeue, Peek, Truncate, Slice, order-sensitive Equal, independent Clone,
// bounds safety, and total termination.

module QueueModel {

  class IntQueue {
    var data: seq<int>

    constructor ()
      ensures data == []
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
    {
      data := data + [t];
    }

    method Enqueue(t: int)
      modifies this
      ensures data == old(data) + [t]
    {
      Push(t);
    }

    method Pop() returns (ok: bool)
      modifies this
      ensures old(|data|) == 0 ==> !ok && data == []
      ensures old(|data|) > 0 ==> ok && data == old(data[1..])
    {
      if |data| == 0 {
        return false;
      }
      data := data[1..];
      return true;
    }

    method Dequeue() returns (rv: int, ok: bool)
      modifies this
      ensures old(|data|) == 0 ==> !ok && rv == 0 && data == []
      ensures old(|data|) > 0 ==>
        ok && rv == old(data[0]) && old(data) == [rv] + data
    {
      if |data| == 0 {
        return 0, false;
      }
      rv := data[0];
      data := data[1..];
      return rv, true;
    }

    function Peek(): (int, bool)
      reads this
      ensures var (v, ok) := Peek();
              if |data| == 0 then !ok && v == 0
              else ok && v == data[0]
    {
      if |data| == 0 then (0, false)
      else (data[0], true)
    }

    method Truncate()
      modifies this
      ensures data == []
    {
      data := [];
    }

    method Slice() returns (items: seq<int>)
      ensures items == data
    {
      items := data;
    }

    method Equal(other: IntQueue) returns (eq: bool)
      ensures eq <==> (data == other.data)
    {
      if |data| != |other.data| {
        return false;
      }
      var i := 0;
      while i < |data|
        invariant 0 <= i <= |data|
        invariant forall k :: 0 <= k < i ==> data[k] == other.data[k]
        decreases |data| - i
      {
        if data[i] != other.data[i] {
          return false;
        }
        i := i + 1;
      }
      assert data == other.data;
      return true;
    }

    method Clone() returns (dup: IntQueue)
      ensures fresh(dup)
      ensures dup.data == data
    {
      dup := new IntQueue();
      dup.data := data;
    }
  }
}
