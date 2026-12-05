// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 5 Dafny model for pluto/priority_queue (priority_queue/pq.go):
// a priority queue composing the Phase 1 binary heap (dafny/heap.dfy), keeping
// its own comparator copy so that All yields genuinely sorted order.
//
// Proves multiset refinement for Insert/Pop/Delete/UpdatePriority, root-minimum
// for Peek/Pop, first-match Search, Truncate, and that All returns the
// elements in sorted order WITHOUT modifying the queue.

include "../specs/common.dfy"
include "heap.dfy"

module PriorityQueueModel {
  import opened PlutoSpecs
  import opened HeapModel

  class PriorityQueue {
    const h: IntHeap

    ghost function Items(): multiset<int>
      reads this, h
    {
      multiset(h.data)
    }

    constructor ()
      ensures fresh(h) && h.Valid() && Items() == multiset{}
    {
      h := new IntHeap();
    }

    function Len(): int
      reads this, h
      ensures Len() == |h.data|
    {
      h.Len()
    }

    function IsEmpty(): bool
      reads this, h
      ensures IsEmpty() <==> |h.data| == 0
    {
      h.Len() == 0
    }

    function Peek(): (int, bool)
      reads this, h
      requires h.Valid()
      ensures var (v, ok) := Peek();
              (ok <==> |h.data| > 0) &&
              (ok ==> v == h.data[0] && (forall y :: y in Items() ==> v <= y))
    {
      if |h.data| > 0 then (MinHeapRootIsMinAll(h.data); h.Peek()) else h.Peek()
    }

    method Insert(x: int)
      requires h.Valid()
      modifies this, h
      ensures h.Valid() && Items() == old(Items()) + multiset{x}
    {
      h.Push(x);
    }

    method Pop() returns (rv: int, ok: bool)
      requires h.Valid()
      modifies this, h
      ensures h.Valid()
      ensures old(|h.data|) == 0 ==> !ok && rv == 0 && h.data == old(h.data)
      ensures old(|h.data|) > 0 ==>
        ok && Items() + multiset{rv} == old(Items()) &&
        (forall y :: y in old(Items()) ==> rv <= y)
    {
      rv, ok := h.Pop();
    }

    method UpdatePriority(pos: int, newVal: int) returns (ok: bool)
      requires h.Valid()
      modifies this, h
      ensures h.Valid()
      ensures (pos < 0 || pos >= old(|h.data|)) ==> !ok && h.data == old(h.data)
      ensures (0 <= pos < old(|h.data|)) ==>
        ok && Items() == old(Items()) - multiset{old(h.data[pos])} + multiset{newVal}
    {
      ok := h.Fix(pos, newVal);
    }

    method Delete(pos: int) returns (rv: int, ok: bool)
      requires h.Valid()
      modifies this, h
      ensures h.Valid()
      ensures (pos < 0 || pos >= old(|h.data|)) ==> !ok && rv == 0 && h.data == old(h.data)
      ensures (0 <= pos < old(|h.data|)) ==>
        ok && rv == old(h.data[pos]) && Items() + multiset{rv} == old(Items())
    {
      rv, ok := h.Delete(pos);
    }

    method Search(target: int) returns (found: bool, pos: int)
      requires h.Valid()
      ensures (found ==> (0 <= pos < |h.data| && h.data[pos] == target &&
                      (forall k :: 0 <= k < pos ==> h.data[k] != target)))
      ensures (!found ==> (pos == -1 && (forall k :: 0 <= k < |h.data| ==> h.data[k] != target)))
    {
      pos := -1;
      found := false;
      var i := 0;
      while i < |h.data|
        invariant 0 <= i <= |h.data|
        invariant pos == -1 && !found
        invariant forall k :: 0 <= k < i ==> h.data[k] != target
        decreases |h.data| - i
      {
        if h.data[i] == target {
          return true, i;
        }
        i := i + 1;
      }
    }

    method Truncate()
      requires h.Valid()
      modifies this, h
      ensures h.Valid() && Items() == multiset{}
    {
      h.data := [];
    }

    // Mirrors pq.go:All — a private snapshot heap is built from the current
    // elements and drained in sorted order; the queue itself is unchanged.
    method All() returns (out: seq<int>)
      requires h.Valid()
      ensures SortedInt(out) && multiset(out) == multiset(h.data)
      ensures h.data == old(h.data)
    {
      var snapshot := new IntHeap();
      var i := 0;
      while i < h.Len()
        invariant snapshot.Valid()
        invariant 0 <= i <= h.Len()
        invariant multiset(snapshot.data) == multiset(h.data[..i])
        decreases h.Len() - i
      {
        snapshot.Push(h.data[i]);
        assert h.data[..i + 1] == h.data[..i] + [h.data[i]];
        i := i + 1;
      }
      assert h.data[..i] == h.data;

      out := [];
      while snapshot.Len() > 0
        invariant snapshot.Valid()
        invariant SortedInt(out)
        invariant multiset(out) + multiset(snapshot.data) == multiset(h.data)
        invariant forall a, y :: 0 <= a < |out| && y in multiset(snapshot.data) ==> out[a] <= y
        decreases |snapshot.data|
      {
        ghost var before := multiset(snapshot.data);
        var v, _ := snapshot.Pop();
        assert v in before;
        assert multiset(snapshot.data) <= before;
        out := out + [v];
      }
    }
  }
}
