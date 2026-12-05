// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 5 Dafny model for pluto/index_pq (index_pq/index_pq.go):
// an indexed min-priority queue over the index space 0..n-1 maintaining a
// binary heap of indices `pq`, its inverse position map `qp` (-1 when absent),
// and a value table `vals`.
//
// Proves:
//   - bijection invariant between pq and qp (qp[pq[i]] == i, pq[qp[k]] == k
//     when qp[k] != -1, all elements of pq distinct and in 0..n-1);
//   - min-heap order on the value view seq(|pq|, i => vals[pq[i]]);
//   - exact map refinement Bindings() for Insert (both new and replace),
//     Change, Delete, Pop, Contains, Value, Truncate;
//   - Peek and Pop return a minimum-value entry of Bindings();
//   - All drains a private snapshot in non-decreasing value order matching
//     Bindings() without modifying the receiver;
//   - total termination.

include "../specs/common.dfy"
include "heap.dfy"

module IndexPQModel {
  import opened PlutoSpecs
  import opened HeapModel

  ghost function View(pq: seq<int>, vals: seq<int>): seq<int>
    requires forall i :: 0 <= i < |pq| ==> 0 <= pq[i] < |vals|
  {
    seq(|pq|, i requires 0 <= i < |pq| => vals[pq[i]])
  }

  ghost predicate ValidBijection(n: int, pq: seq<int>, qp: seq<int>, vals: seq<int>) {
    n >= 1 && |qp| == n && |vals| == n && |pq| <= n &&
    (forall i :: 0 <= i < |pq| ==> 0 <= pq[i] < n && qp[pq[i]] == i) &&
    (forall k :: 0 <= k < n ==> qp[k] == -1 || (0 <= qp[k] < |pq| && pq[qp[k]] == k))
  }

  ghost function MapOf(n: int, qp: seq<int>, vals: seq<int>): map<int, int>
    requires n >= 1 && |qp| == n && |vals| == n
  {
    map k | 0 <= k < n && qp[k] != -1 :: vals[k]
  }

  lemma ViewSwap(pq: seq<int>, vals: seq<int>, i: int, j: int)
    requires 0 <= i < |pq| && 0 <= j < |pq|
    requires forall m :: 0 <= m < |pq| ==> 0 <= pq[m] < |vals|
    ensures var pq' := pq[i := pq[j]][j := pq[i]];
            (forall m :: 0 <= m < |pq'| ==> 0 <= pq'[m] < |vals|) &&
            View(pq', vals) == View(pq, vals)[i := View(pq, vals)[j]][j := View(pq, vals)[i]]
  {
  }

  class IndexPQ {
    const n: int
    var pq: seq<int>
    var qp: seq<int>
    var vals: seq<int>

    ghost predicate ValidStructure()
      reads this
    {
      ValidBijection(n, pq, qp, vals)
    }

    ghost predicate Valid()
      reads this
    {
      ValidStructure() && IsMinHeap(View(pq, vals))
    }

    ghost function Bindings(): map<int, int>
      requires ValidStructure()
      reads this
    {
      MapOf(n, qp, vals)
    }

    constructor (cap: int)
      requires cap >= 1
      ensures n == cap && Valid() && |pq| == 0 && Bindings() == map[]
    {
      n := cap;
      pq := [];
      qp := seq(cap, _ => -1);
      vals := seq(cap, _ => 0);
    }

    function Len(): int
      reads this
    {
      |pq|
    }

    function IsEmpty(): bool
      reads this
    {
      |pq| == 0
    }

    function Contains(k: int): bool
      requires ValidStructure()
      reads this
      ensures Contains(k) <==> k in Bindings()
    {
      0 <= k < n && qp[k] != -1
    }

    function Value(k: int): (int, bool)
      requires ValidStructure()
      reads this
      ensures var (v, ok) := Value(k);
              (ok <==> k in Bindings()) &&
              (ok ==> v == Bindings()[k])
    {
      if 0 <= k < n && qp[k] != -1 then (vals[k], true) else (0, false)
    }

    function Peek(): (int, int, bool)
      requires Valid()
      reads this
      ensures var (k, v, ok) := Peek();
              (ok <==> |pq| > 0) &&
              (ok ==> k in Bindings() && v == Bindings()[k] &&
                      (forall k2 :: k2 in Bindings() ==> v <= Bindings()[k2]))
    {
      if |pq| == 0 then (0, 0, false)
      else (
        PeekIsMin();
        (pq[0], vals[pq[0]], true)
      )
    }

    lemma PeekIsMin()
      requires Valid() && |pq| > 0
      ensures forall k2 :: k2 in Bindings() ==> vals[pq[0]] <= Bindings()[k2]
    {
      var v := View(pq, vals);
      MinHeapRootIsMinAll(v);
      forall k2 | k2 in Bindings()
        ensures vals[pq[0]] <= Bindings()[k2]
      {
        var pos := qp[k2];
        assert 0 <= pos < |pq| && pq[pos] == k2;
        assert v[pos] == vals[k2];
        assert v[pos] in multiset(v);
      }
    }

    // Mirrors index_pq.go:swap.
    method Swap(i: int, j: int)
      requires ValidStructure() && 0 <= i < |pq| && 0 <= j < |pq|
      modifies this
      ensures ValidStructure() && |pq| == old(|pq|) && vals == old(vals)
      ensures Bindings() == old(Bindings())
      ensures pq == old(pq)[i := old(pq)[j]][j := old(pq)[i]]
      ensures View(pq, vals) == old(View(pq, vals))[i := old(View(pq, vals))[j]][j := old(View(pq, vals))[i]]
    {
      var ki := pq[i];
      var kj := pq[j];
      ViewSwap(pq, vals, i, j);
      pq := pq[i := kj][j := ki];
      qp := qp[kj := i][ki := j];
      assert ValidStructure();
      assert Bindings() == old(Bindings());
    }

    // Mirrors index_pq.go:swim.
    method Swim(j0: int)
      requires ValidStructure() && 0 <= j0 < |pq|
      requires AlmostMinHeapUp(View(pq, vals), j0)
      modifies this
      ensures Valid() && |pq| == old(|pq|) && vals == old(vals)
      ensures Bindings() == old(Bindings())
    {
      var j := j0;
      while j > 0
        invariant ValidStructure() && 0 <= j < |pq| && |pq| == old(|pq|) && vals == old(vals)
        invariant Bindings() == old(Bindings())
        invariant AlmostMinHeapUp(View(pq, vals), j)
        decreases j
      {
        var i := (j - 1) / 2;
        if vals[pq[j]] >= vals[pq[i]] {
          break;
        }
        ParentOfChildren(i);
        ParentOfChildren(j);
        if i > 0 {
          ParentOfChildren(Parent(i));
        }
        Swap(i, j);
        j := i;
      }
    }

    // Mirrors index_pq.go:sink.
    method Sink(i0: int, sz: int) returns (moved: bool)
      requires ValidStructure() && 0 <= sz <= |pq|
      requires sz == 0 || (0 <= i0 < sz && AlmostMinHeapAt(View(pq, vals), sz, i0))
      modifies this
      ensures ValidStructure() && |pq| == old(|pq|) && vals == old(vals)
      ensures Bindings() == old(Bindings())
      ensures pq[sz..] == old(pq[sz..])
      ensures moved ==> IsMinHeap(View(pq, vals)[..sz])
      ensures !moved ==> pq == old(pq) && qp == old(qp) &&
                         (sz == 0 || AlmostMinHeapUp(View(pq, vals)[..sz], i0))
    {
      if sz == 0 {
        return false;
      }
      var i := i0;
      while true
        invariant ValidStructure() && i0 <= i < sz && |pq| == old(|pq|) && vals == old(vals)
        invariant Bindings() == old(Bindings())
        invariant pq[sz..] == old(pq[sz..])
        invariant i == i0 ==> pq == old(pq) && qp == old(qp) && AlmostMinHeapAt(View(pq, vals), sz, i0)
        invariant i > i0 ==> AlmostMinHeapDown(View(pq, vals), sz, i)
        decreases sz - i
      {
        var j1 := 2 * i + 1;
        if j1 >= sz {
          break;
        }
        var j := j1;
        var j2 := j1 + 1;
        if j2 < sz && vals[pq[j2]] < vals[pq[j1]] {
          j := j2;
        }
        if vals[pq[j]] >= vals[pq[i]] {
          break;
        }
        DownStepLemma(View(pq, vals), sz, i, j);
        Swap(i, j);
        i := j;
      }
      if i == i0 {
        ParentOfChildren(i0);
      } else {
        assert forall k :: 1 <= k < sz ==> View(pq, vals)[Parent(k)] <= View(pq, vals)[k] by {
          forall k | 1 <= k < sz
            ensures View(pq, vals)[Parent(k)] <= View(pq, vals)[k]
          {
            if Parent(k) == i {
              assert k == LeftChild(i) || k == RightChild(i);
            }
          }
        }
      }
      return i > i0;
    }

    // Mirrors index_pq.go:fix.
    method FixPos(pos: int)
      requires ValidStructure() && 0 <= pos < |pq|
      requires AlmostMinHeapAt(View(pq, vals), |pq|, pos)
      modifies this
      ensures Valid() && |pq| == old(|pq|) && vals == old(vals)
      ensures Bindings() == old(Bindings())
    {
      var moved := Sink(pos, |pq|);
      if !moved {
        Swim(pos);
      }
    }

    // Mirrors index_pq.go:deletePos.
    method DeletePos(pos: int) returns (k: int, v: int)
      requires Valid() && 0 <= pos < |pq|
      modifies this
      ensures Valid() && |pq| == old(|pq|) - 1
      ensures k == old(pq[pos]) && v == old(vals[pq[pos]])
      ensures k in old(Bindings()) && v == old(Bindings())[k]
      ensures Bindings() == old(Bindings()) - {k}
    {
      k := pq[pos];
      v := vals[k];
      var last := |pq| - 1;
      if pos != last {
        ParentOfChildren(pos);
        ghost var oldView := View(pq, vals);
        Swap(pos, last);
        assert pq[last] == k;
        assert AlmostMinHeapAt(View(pq, vals), last, pos) by {
          var vNow := View(pq, vals);
          assert vNow[..last] == oldView[pos := oldView[last]][..last];
        }
        var moved := Sink(pos, last);
        assert pq[last] == k && qp[k] == last;
        pq := pq[..last];
        qp := qp[k := -1];
        vals := vals[k := 0];
        assert ValidStructure();
        assert Bindings() == old(Bindings()) - {k};
        if !moved {
          Swim(pos);
        }
      } else {
        pq := pq[..last];
        qp := qp[k := -1];
        vals := vals[k := 0];
        assert ValidStructure();
        assert Bindings() == old(Bindings()) - {k};
      }
    }

    // Mirrors index_pq.go:Insert — adds k -> v, or replaces v if k is present.
    method Insert(k: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (k < 0 || k >= n) ==> !ok && Bindings() == old(Bindings())
      ensures (0 <= k < n) ==> ok && Bindings() == old(Bindings())[k := v]
    {
      if k < 0 || k >= n {
        return false;
      }
      if qp[k] != -1 {
        var pos := qp[k];
        ParentOfChildren(pos);
        ghost var oldView := View(pq, vals);
        vals := vals[k := v];
        assert View(pq, vals) == oldView[pos := v];
        FixPos(pos);
        return true;
      }
      var pos := |pq|;
      assert pos < n by {
        var present := set i | 0 <= i < |pq| :: pq[i];
        var full := RangeSet(n);
        RangeSetProps(n);
        assert present <= full - {k};
        CardinalityOfInjectiveSeq(pq, present);
        SubsetCardinality(present, full - {k});
        assert |full| == n;
        assert k in full;
        assert |full - {k}| == n - 1;
        assert |present| <= |full - {k}|;
      }
      ghost var oldView := View(pq, vals);
      qp := qp[k := pos];
      vals := vals[k := v];
      pq := pq + [k];
      assert ValidStructure();
      assert View(pq, vals) == oldView + [v];
      Swim(pos);
      return true;
    }

    // Mirrors index_pq.go:Change — replaces k's value if k is present.
    method Change(k: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (k < 0 || k >= n || k !in old(Bindings())) ==> !ok && Bindings() == old(Bindings())
      ensures (0 <= k < n && k in old(Bindings())) ==> ok && Bindings() == old(Bindings())[k := v]
    {
      if k < 0 || k >= n || qp[k] == -1 {
        return false;
      }
      var pos := qp[k];
      ParentOfChildren(pos);
      ghost var oldView := View(pq, vals);
      vals := vals[k := v];
      assert View(pq, vals) == oldView[pos := v];
      FixPos(pos);
      return true;
    }

    // Mirrors index_pq.go:Delete.
    method Delete(k: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (k < 0 || k >= n || k !in old(Bindings())) ==> !ok && Bindings() == old(Bindings())
      ensures (0 <= k < n && k in old(Bindings())) ==> ok && Bindings() == old(Bindings()) - {k}
    {
      if k < 0 || k >= n || qp[k] == -1 {
        return false;
      }
      var _, _ := DeletePos(qp[k]);
      return true;
    }

    // Mirrors index_pq.go:Pop.
    method Pop() returns (k: int, v: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(|pq|) == 0 ==> !ok && k == 0 && v == 0 && |pq| == 0 && Bindings() == old(Bindings())
      ensures old(|pq|) > 0 ==>
        ok && |pq| == old(|pq|) - 1 &&
        k in old(Bindings()) && v == old(Bindings())[k] &&
        Bindings() == old(Bindings()) - {k} &&
        (forall k2 :: k2 in old(Bindings()) ==> v <= old(Bindings())[k2])
    {
      if |pq| == 0 {
        return 0, 0, false;
      }
      PeekIsMin();
      k, v := DeletePos(0);
      return k, v, true;
    }

    // Mirrors index_pq.go:Truncate.
    method Truncate()
      requires Valid()
      modifies this
      ensures Valid() && |pq| == 0 && Bindings() == map[]
    {
      pq := [];
      qp := seq(n, _ => -1);
      vals := seq(n, _ => 0);
    }

    // Mirrors index_pq.go:All — clones into a private snapshot and drains in
    // priority order without modifying the receiver.
    method All() returns (keys: seq<int>, values: seq<int>)
      requires Valid()
      ensures |keys| == |values| == |pq|
      ensures SortedInt(values)
      ensures forall i :: 0 <= i < |keys| ==> keys[i] in Bindings() && values[i] == Bindings()[keys[i]]
      ensures forall i, j :: 0 <= i < j < |keys| ==> keys[i] != keys[j]
      ensures forall k :: k in Bindings() ==> k in keys
    {
      var snap := new IndexPQ(n);
      snap.pq := pq;
      snap.qp := qp;
      snap.vals := vals;
      assert snap.Valid() && snap.Bindings() == Bindings();

      keys := [];
      values := [];
      while snap.Len() > 0
        invariant snap.Valid()
        invariant |keys| == |values| && |keys| + |snap.pq| == |pq|
        invariant SortedInt(values)
        invariant forall i :: 0 <= i < |keys| ==> keys[i] in Bindings() && values[i] == Bindings()[keys[i]]
        invariant forall i, j :: 0 <= i < j < |keys| ==> keys[i] != keys[j]
        invariant forall k :: k in snap.Bindings() ==> k in Bindings() && snap.Bindings()[k] == Bindings()[k] && k !in keys
        invariant forall k :: k in Bindings() ==> k in keys || k in snap.Bindings()
        invariant forall i, k :: 0 <= i < |values| && k in snap.Bindings() ==> values[i] <= snap.Bindings()[k]
        decreases |snap.pq|
      {
        var k, v, _ := snap.Pop();
        keys := keys + [k];
        values := values + [v];
      }
    }
  }

  // Helper lemmas for proving |pq| < n when an index k is absent.
  lemma CardinalityOfInjectiveSeq(s: seq<int>, elems: set<int>)
    requires forall i, j :: 0 <= i < j < |s| ==> s[i] != s[j]
    requires elems == set i | 0 <= i < |s| :: s[i]
    ensures |elems| == |s|
    decreases |s|
  {
    if |s| == 0 {
      assert elems == {};
    } else {
      var prefix := s[..|s| - 1];
      var last := s[|s| - 1];
      var preElems := set i | 0 <= i < |prefix| :: prefix[i];
      CardinalityOfInjectiveSeq(prefix, preElems);
      assert last !in preElems;
      assert elems == preElems + {last};
    }
  }

  ghost function RangeSet(n: int): set<int>
    requires n >= 0
    decreases n
  {
    if n == 0 then {} else RangeSet(n - 1) + {n - 1}
  }

  lemma RangeSetProps(n: int)
    requires n >= 0
    ensures |RangeSet(n)| == n
    ensures forall m :: m in RangeSet(n) <==> 0 <= m < n
    decreases n
  {
    if n > 0 {
      RangeSetProps(n - 1);
      assert (n - 1) !in RangeSet(n - 1);
    }
  }

  lemma SubsetCardinality(a: set<int>, b: set<int>)
    requires a <= b
    ensures |a| <= |b|
    decreases |a|
  {
    if a != {} {
      var x :| x in a;
      SubsetCardinality(a - {x}, b - {x});
    }
  }
}
