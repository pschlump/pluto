// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 5 Dafny model for pluto/stable_pq (stable_pq/stable_pq.go):
// a stable min-priority queue: a binary heap over (key, seq) items ordered
// lexicographically, where seq is a strictly increasing insertion stamp that
// is never reset (it survives Truncate).
//
// Proves:
//   - the stamp is strictly increasing on Insert, and every stored stamp is
//     in [1, stamp]; all stored stamps are distinct;
//   - multiset refinement for Insert/Pop/Truncate, and that Pop/Head returns a
//     least item under the (key, seq) order;
//   - the STABILITY theorem: draining the queue (All / successive Pops) yields
//     items in (key, seq) order, so among equal keys the earlier-inserted item
//     comes out first (FIFO), and All does not modify the queue;
//   - total termination.

include "../specs/bheap.dfy"

module StablePQModel {
  import opened BHeap

  datatype Item = Item(key: int, stamp: int)

  // Lexicographic (key, seq) order: smaller (older) stamp wins a key tie.
  function ItemLe(a: Item, b: Item): bool {
    a.key < b.key || (a.key == b.key && a.stamp <= b.stamp)
  }

  lemma ItemLeIsTotalPreorder()
    ensures IsTotalPreorder(ItemLe)
  {
  }

  // All stored stamps are pairwise distinct.
  ghost predicate NoDupSeq(s: seq<Item>) {
    forall i, j :: 0 <= i < |s| && 0 <= j < |s| && i != j ==> s[i].stamp != s[j].stamp
  }

  lemma TwoOccurrences(s: seq<Item>, x: Item)
    requires x in multiset(s) && multiset(s)[x] >= 2
    ensures exists a, b :: 0 <= a < |s| && 0 <= b < |s| && a != b && s[a] == x && s[b] == x
  {
    var a :| 0 <= a < |s| && s[a] == x;
    var rest := s[..a] + s[a + 1..];
    assert s == s[..a] + [s[a]] + s[a + 1..];
    assert multiset(rest) == multiset(s) - multiset{x};
    assert x in multiset(rest);
    var c :| 0 <= c < |rest| && rest[c] == x;
    var b := if c < a then c else c + 1;
    assert s[b] == x && b != a;
  }

  lemma DistinctIndicesMultiset2(s: seq<Item>, i: int, j: int)
    requires 0 <= i < |s| && 0 <= j < |s| && i != j && s[i] == s[j]
    ensures multiset(s)[s[i]] >= 2
  {
    var a := if i < j then i else j;
    var b := if i < j then j else i;
    assert s == s[..a] + [s[a]] + s[a + 1..b] + [s[b]] + s[b + 1..];
  }

  // Distinctness of stamps depends only on the multiset of items.
  lemma NoDupSubMultiset(big: seq<Item>, small: seq<Item>)
    requires NoDupSeq(big) && multiset(small) <= multiset(big)
    ensures NoDupSeq(small)
  {
    forall i, j | 0 <= i < |small| && 0 <= j < |small| && i != j
      ensures small[i].stamp != small[j].stamp
    {
      if small[i].stamp == small[j].stamp {
        assert small[i] in multiset(small) && small[j] in multiset(small);
        var a :| 0 <= a < |big| && big[a] == small[i];
        var b :| 0 <= b < |big| && big[b] == small[j];
        assert a == b;
        assert small[i] == small[j];
        DistinctIndicesMultiset2(small, i, j);
        assert multiset(big)[small[i]] >= 2;
        TwoOccurrences(big, small[i]);
      }
    }
  }

  // Adding one freshly stamped item (stamp above every existing stamp).
  lemma NoDupPush(prev: seq<Item>, now: seq<Item>, x: Item, t: int)
    requires NoDupSeq(prev)
    requires multiset(now) == multiset(prev) + multiset{x}
    requires forall i :: 0 <= i < |prev| ==> prev[i].stamp <= t
    requires x.stamp > t
    ensures NoDupSeq(now)
  {
    forall i, j | 0 <= i < |now| && 0 <= j < |now| && i != j
      ensures now[i].stamp != now[j].stamp
    {
      assert now[i] in multiset(now) && now[j] in multiset(now);
      assert multiset(prev)[now[i]] >= 1 || now[i] == x;
      assert multiset(prev)[now[j]] >= 1 || now[j] == x;
      if now[i] == x && now[j] == x {
        DistinctIndicesMultiset2(now, i, j);
        assert multiset(prev)[x] >= 1;
        assert x in multiset(prev);
        var a :| 0 <= a < |prev| && prev[a] == x;
        assert prev[a].stamp <= t < x.stamp;
      } else if now[i] == x {
        var b :| 0 <= b < |prev| && prev[b] == now[j];
        assert now[j].stamp <= t < now[i].stamp;
      } else if now[j] == x {
        var a :| 0 <= a < |prev| && prev[a] == now[i];
        assert now[i].stamp <= t < now[j].stamp;
      } else {
        var a :| 0 <= a < |prev| && prev[a] == now[i];
        var b :| 0 <= b < |prev| && prev[b] == now[j];
        if now[i].stamp == now[j].stamp {
          assert a == b;
          assert now[i] == now[j];
          DistinctIndicesMultiset2(now, i, j);
          assert multiset(prev)[now[i]] >= 2;
          TwoOccurrences(prev, now[i]);
          assert false;
        }
      }
    }
  }

  class StablePQ {
    const h: Heap<Item>
    var stamp: int

    ghost predicate Valid()
      reads this, h
    {
      h.le == ItemLe && h.Valid() && stamp >= 0 &&
      (forall i :: 0 <= i < |h.data| ==> 1 <= h.data[i].stamp <= stamp) &&
      NoDupSeq(h.data)
    }

    constructor ()
      ensures fresh(h) && Valid() && stamp == 0 && |h.data| == 0
    {
      h := new Heap<Item>(ItemLe);
      stamp := 0;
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

    // The minimum item — among equal keys, the oldest.
    function Head(): Item
      requires Valid() && |h.data| > 0
      reads this, h
      ensures forall y :: y in multiset(h.data) ==> ItemLe(Head(), y)
    {
      ItemLeIsTotalPreorder();
      h.Head()
    }

    // Mirrors stable_pq.go:Insert — stamps the key with stamp+1, first stamp 1.
    method Insert(key: int)
      requires Valid()
      modifies this, h
      ensures Valid() && stamp == old(stamp) + 1
      ensures multiset(h.data) == old(multiset(h.data)) + multiset{Item(key, stamp)}
      ensures forall i :: 0 <= i < |old(h.data)| ==> old(h.data[i].stamp) < stamp
    {
      ItemLeIsTotalPreorder();
      ghost var oldData := h.data;
      stamp := stamp + 1;
      var newItem := Item(key, stamp);
      h.Push(newItem);
      NoDupPush(oldData, h.data, newItem, old(stamp));
      forall i | 0 <= i < |h.data|
        ensures 1 <= h.data[i].stamp <= stamp
      {
        assert h.data[i] in multiset(h.data);
        if h.data[i] != newItem {
          assert h.data[i] in multiset(oldData);
          var j :| 0 <= j < |oldData| && oldData[j] == h.data[i];
          assert 1 <= oldData[j].stamp <= old(stamp);
        }
      }
    }

    // Mirrors stable_pq.go:Pop — removes and returns the minimum item.
    method Pop() returns (item: Item, ok: bool)
      requires Valid()
      modifies this, h
      ensures Valid() && stamp == old(stamp)
      ensures old(|h.data|) == 0 ==> !ok && h.data == old(h.data)
      ensures old(|h.data|) > 0 ==>
        ok && item == old(h.data[0]) &&
        multiset(h.data) + multiset{item} == old(multiset(h.data)) &&
        (forall y :: y in old(multiset(h.data)) ==> ItemLe(item, y))
    {
      ItemLeIsTotalPreorder();
      item := Item(0, 0);
      ghost var oldData := h.data;
      var head := Item(0, 0);
      if h.Len() > 0 {
        head := h.data[0];
      }
      ok := h.Pop();
      if ok {
        item := head;
        NoDupSubMultiset(oldData, h.data);
        forall i | 0 <= i < |h.data|
          ensures 1 <= h.data[i].stamp <= stamp
        {
          assert h.data[i] in multiset(h.data);
          assert h.data[i] in multiset(oldData);
          var j :| 0 <= j < |oldData| && oldData[j] == h.data[i];
          assert 1 <= oldData[j].stamp <= stamp;
        }
      }
    }

    // Mirrors stable_pq.go:Truncate — the stamp keeps counting, never resets.
    method Truncate()
      requires Valid()
      modifies this, h
      ensures Valid() && |h.data| == 0 && stamp == old(stamp)
    {
      h.Truncate();
    }

    // Mirrors stable_pq.go:All — drains a private snapshot in (key, seq) order.
    method All() returns (out: seq<Item>)
      requires Valid()
      ensures SortedBy(out, ItemLe) && multiset(out) == multiset(h.data)
    {
      ItemLeIsTotalPreorder();
      var snapshot := new Heap<Item>(ItemLe);
      var i := 0;
      while i < h.Len()
        invariant snapshot.Valid() && snapshot.le == ItemLe
        invariant 0 <= i <= h.Len()
        invariant multiset(snapshot.data) == multiset(h.data[..i])
        decreases h.Len() - i
      {
        snapshot.Push(h.data[i]);
        assert h.data[..i + 1] == h.data[..i] + [h.data[i]];
        i := i + 1;
      }
      assert h.data[..h.Len()] == h.data;
      out := snapshot.Drain();
      assert multiset(out) == multiset(h.data);
    }
  }

  // THE STABILITY THEOREM. A drain of a stable queue is ordered by key, and
  // among equal keys by insertion stamp ascending — first in, first out.
  lemma StableFIFO(items: seq<Item>, out: seq<Item>)
    requires NoDupSeq(items)
    requires SortedBy(out, ItemLe) && multiset(out) == multiset(items)
    ensures forall i, j :: 0 <= i < j < |out| ==>
              out[i].key < out[j].key ||
              (out[i].key == out[j].key && out[i].stamp < out[j].stamp)
  {
    NoDupSubMultiset(items, out);
    forall i, j | 0 <= i < j < |out|
      ensures out[i].key < out[j].key ||
              (out[i].key == out[j].key && out[i].stamp < out[j].stamp)
    {
      assert ItemLe(out[i], out[j]);
    }
  }
}
