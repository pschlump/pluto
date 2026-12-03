// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 1 Dafny model for pluto/union_find (union_find/union_find.go):
// exact union-by-rank with path halving in nlFind, verified for:
//   - forest acyclicity and strict rank increase along non-root edges;
//   - total termination of Find (rank increases strictly along every step);
//   - representative consistency (path halving preserves every element's root);
//   - exact partition refinement on Union and exact Count == number of roots;
//   - out-of-range reporting without panic or state mutation.

module UnionFindModel {

  // Canonical root of `p` in a valid rank-ordered parent forest.
  // Because rank strictly increases on every non-root parent step and is
  // bounded by `maxRank`, recursion terminates cleanly with `maxRank - rank[p]`.
  ghost function RootOf(parent: seq<int>, rank: seq<int>, maxRank: int, p: int): int
    requires |parent| == |rank|
    requires 0 <= p < |parent|
    requires forall i :: 0 <= i < |parent| ==>
      0 <= parent[i] < |parent| &&
      0 <= rank[i] <= maxRank &&
      (parent[i] != i ==> rank[i] < rank[parent[i]])
    ensures 0 <= RootOf(parent, rank, maxRank, p) < |parent|
    ensures parent[RootOf(parent, rank, maxRank, p)] == RootOf(parent, rank, maxRank, p)
    decreases maxRank - rank[p]
  {
    if parent[p] == p then p
    else RootOf(parent, rank, maxRank, parent[p])
  }

  ghost function RootSet(parent: seq<int>): set<int> {
    set i | 0 <= i < |parent| && parent[i] == i
  }

  // Path-halving shortcut at node `p` preserves every node's RootOf and the
  // set of roots, while maintaining strict rank increase.
  lemma PathHalvingPreservesRoots(parent: seq<int>, rank: seq<int>, maxRank: int, p: int)
    requires |parent| == |rank|
    requires 0 <= p < |parent|
    requires parent[p] != p
    requires forall i :: 0 <= i < |parent| ==>
      0 <= parent[i] < |parent| &&
      0 <= rank[i] <= maxRank &&
      (parent[i] != i ==> rank[i] < rank[parent[i]])
    ensures var parent' := parent[p := parent[parent[p]]];
            (forall i :: 0 <= i < |parent'| ==>
              0 <= parent'[i] < |parent'| &&
              0 <= rank[i] <= maxRank &&
              (parent'[i] != i ==> rank[i] < rank[parent'[i]])) &&
            RootSet(parent') == RootSet(parent) &&
            (forall x :: 0 <= x < |parent| ==>
              RootOf(parent', rank, maxRank, x) == RootOf(parent, rank, maxRank, x))
  {
    var gp := parent[parent[p]];
    var parent' := parent[p := gp];
    assert rank[p] < rank[parent[p]] <= rank[gp];
    assert gp != p;
    assert RootSet(parent') == RootSet(parent);

    forall x | 0 <= x < |parent|
      ensures RootOf(parent', rank, maxRank, x) == RootOf(parent, rank, maxRank, x)
    {
      PathHalvingPreservesRootFor(parent, parent', rank, maxRank, p, x);
    }
  }

  lemma PathHalvingPreservesRootFor(
    parent: seq<int>, parent': seq<int>, rank: seq<int>, maxRank: int, p: int, x: int
  )
    requires |parent| == |rank| && |parent'| == |parent|
    requires 0 <= p < |parent| && 0 <= x < |parent|
    requires forall i :: 0 <= i < |parent| ==>
      0 <= parent[i] < |parent| &&
      0 <= rank[i] <= maxRank &&
      (parent[i] != i ==> rank[i] < rank[parent[i]])
    requires parent[p] != p && parent' == parent[p := parent[parent[p]]]
    requires forall i :: 0 <= i < |parent'| ==>
      0 <= parent'[i] < |parent'| &&
      0 <= rank[i] <= maxRank &&
      (parent'[i] != i ==> rank[i] < rank[parent'[i]])
    ensures RootOf(parent', rank, maxRank, x) == RootOf(parent, rank, maxRank, x)
    decreases maxRank - rank[x]
  {
    if x == p {
      var par := parent[p];
      var gp := parent[par];
      if gp == par {
        assert parent'[p] == par && parent'[par] == par;
      } else {
        PathHalvingPreservesRootFor(parent, parent', rank, maxRank, p, gp);
      }
    } else if parent[x] == x {
      assert parent'[x] == x;
    } else {
      PathHalvingPreservesRootFor(parent, parent', rank, maxRank, p, parent[x]);
    }
  }

  // Attaching root `qRoot` under distinct root `pRoot` (with rank[pRoot] >= rank[qRoot],
  // incrementing rank[pRoot] when ranks are equal) preserves the forest invariant,
  // merges the two equivalence classes cleanly, and removes `qRoot` from RootSet.
  lemma LinkRootsRefinesPartition(
    parent: seq<int>, rank: seq<int>, maxRank: int, pRoot: int, qRoot: int
  )
    requires |parent| == |rank|
    requires 0 <= pRoot < |parent| && 0 <= qRoot < |parent|
    requires pRoot != qRoot
    requires parent[pRoot] == pRoot && parent[qRoot] == qRoot
    requires rank[pRoot] >= rank[qRoot]
    requires forall i :: 0 <= i < |parent| ==>
      0 <= parent[i] < |parent| &&
      0 <= rank[i] <= maxRank &&
      (parent[i] != i ==> rank[i] < rank[parent[i]])
    ensures var parent' := parent[qRoot := pRoot];
            var rank' := if rank[pRoot] == rank[qRoot] then rank[pRoot := rank[pRoot] + 1] else rank;
            var maxRank' := if rank[pRoot] == rank[qRoot] && rank[pRoot] == maxRank then maxRank + 1 else maxRank;
            (forall i :: 0 <= i < |parent'| ==>
              0 <= parent'[i] < |parent'| &&
              0 <= rank'[i] <= maxRank' &&
              (parent'[i] != i ==> rank'[i] < rank'[parent'[i]])) &&
            RootSet(parent') == RootSet(parent) - {qRoot} &&
            qRoot in RootSet(parent) &&
            (forall x :: 0 <= x < |parent| ==>
              RootOf(parent', rank', maxRank', x) ==
                (if RootOf(parent, rank, maxRank, x) == qRoot then pRoot
                 else RootOf(parent, rank, maxRank, x)))
  {
    var parent' := parent[qRoot := pRoot];
    var rank' := if rank[pRoot] == rank[qRoot] then rank[pRoot := rank[pRoot] + 1] else rank;
    var maxRank' := if rank[pRoot] == rank[qRoot] && rank[pRoot] == maxRank then maxRank + 1 else maxRank;
    assert qRoot in RootSet(parent);
    assert RootSet(parent') == RootSet(parent) - {qRoot};

    forall x | 0 <= x < |parent|
      ensures RootOf(parent', rank', maxRank', x) ==
        (if RootOf(parent, rank, maxRank, x) == qRoot then pRoot
         else RootOf(parent, rank, maxRank, x))
    {
      LinkRootsRefinesFor(parent, parent', rank, rank', maxRank, maxRank', pRoot, qRoot, x);
    }
  }

  lemma LinkRootsRefinesFor(
    parent: seq<int>, parent': seq<int>,
    rank: seq<int>, rank': seq<int>,
    maxRank: int, maxRank': int,
    pRoot: int, qRoot: int, x: int
  )
    requires |parent| == |rank| && |parent'| == |parent| && |rank'| == |rank|
    requires 0 <= pRoot < |parent| && 0 <= qRoot < |parent| && 0 <= x < |parent|
    requires pRoot != qRoot && parent[pRoot] == pRoot && parent[qRoot] == qRoot
    requires parent' == parent[qRoot := pRoot]
    requires rank' == (if rank[pRoot] == rank[qRoot] then rank[pRoot := rank[pRoot] + 1] else rank)
    requires forall i :: 0 <= i < |parent| ==>
      0 <= parent[i] < |parent| &&
      0 <= rank[i] <= maxRank &&
      (parent[i] != i ==> rank[i] < rank[parent[i]])
    requires forall i :: 0 <= i < |parent'| ==>
      0 <= parent'[i] < |parent'| &&
      0 <= rank'[i] <= maxRank' &&
      (parent'[i] != i ==> rank'[i] < rank'[parent'[i]])
    ensures RootOf(parent', rank', maxRank', x) ==
      (if RootOf(parent, rank, maxRank, x) == qRoot then pRoot
       else RootOf(parent, rank, maxRank, x))
    decreases maxRank - rank[x]
  {
    if x == qRoot {
      assert parent'[qRoot] == pRoot && parent'[pRoot] == pRoot;
    } else if parent[x] == x {
      assert parent'[x] == x;
    } else {
      LinkRootsRefinesFor(parent, parent', rank, rank', maxRank, maxRank', pRoot, qRoot, parent[x]);
    }
  }

  class UnionFind {
    var parent: array<int>
    var rank: array<int>
    var count: int
    ghost var maxRank: int
    // Abstract partition state: rep[i] is the current canonical representative of i.
    ghost var rep: seq<int>

    ghost predicate Valid()
      reads this, parent, rank
    {
      parent != rank &&
      parent.Length == rank.Length &&
      |rep| == parent.Length &&
      maxRank >= 0 &&
      (forall i :: 0 <= i < parent.Length ==>
        0 <= parent[i] < parent.Length &&
        0 <= rank[i] <= maxRank &&
        (parent[i] != i ==> rank[i] < rank[parent[i]])) &&
      (forall i :: 0 <= i < parent.Length ==>
        rep[i] == RootOf(parent[..], rank[..], maxRank, i)) &&
      count == |RootSet(parent[..])|
    }

    static ghost function RangeSet(n: int): set<int>
      requires n >= 0
      ensures |RangeSet(n)| == n
      ensures forall i :: i in RangeSet(n) <==> 0 <= i < n
      decreases n
    {
      if n == 0 then {} else RangeSet(n - 1) + {n - 1}
    }

    constructor (n: int)
      requires n >= 1
      ensures Valid()
      ensures fresh(parent) && fresh(rank)
      ensures parent.Length == n
      ensures count == n
      ensures forall i :: 0 <= i < n ==> rep[i] == i
    {
      parent := new int[n](i => i);
      rank := new int[n](_ => 0);
      count := n;
      maxRank := 0;
      rep := seq(n, i => i);
      new;
      assert RootSet(parent[..]) == RangeSet(n);
    }

    function Len(): int
      reads this
    {
      parent.Length
    }

    function Count(): int
      reads this
    {
      count
    }

    predicate InRange(p: int)
      reads this
    {
      0 <= p < parent.Length
    }

    // Mirrors union_find.go:nlFind with path halving.
    // Proves total termination via `decreases maxRank - rank[p]`,
    // representative consistency, and preservation of abstract `rep`.
    method nlFind(p0: int) returns (root: int)
      requires Valid()
      requires 0 <= p0 < parent.Length
      modifies parent
      ensures Valid()
      ensures rep == old(rep)
      ensures count == old(count)
      ensures root == rep[p0]
      ensures 0 <= root < parent.Length && parent[root] == root
    {
      var p := p0;
      while parent[p] != p
        invariant Valid()
        invariant 0 <= p < parent.Length
        invariant rep == old(rep)
        invariant count == old(count)
        invariant rep[p] == old(rep[p0])
        decreases maxRank - rank[p]
      {
        ghost var oldP := parent[..];
        PathHalvingPreservesRoots(oldP, rank[..], maxRank, p);
        parent[p] := parent[parent[p]];
        assert parent[..] == oldP[p := oldP[oldP[p]]];
        p := parent[p];
      }
      return p;
    }

    method Find(p: int) returns (root: int, ok: bool)
      requires Valid()
      modifies parent
      ensures Valid()
      ensures rep == old(rep)
      ensures count == old(count)
      ensures !InRange(p) ==> !ok && root == 0
      ensures InRange(p) ==> ok && root == rep[p]
    {
      if !InRange(p) {
        return 0, false;
      }
      root := nlFind(p);
      return root, true;
    }

    method Connected(p: int, q: int) returns (same: bool)
      requires Valid()
      modifies parent
      ensures Valid()
      ensures rep == old(rep)
      ensures count == old(count)
      ensures (!InRange(p) || !InRange(q)) ==> !same
      ensures (InRange(p) && InRange(q)) ==> same == (rep[p] == rep[q])
    {
      if !InRange(p) || !InRange(q) {
        return false;
      }
      var r1 := nlFind(p);
      var r2 := nlFind(q);
      return r1 == r2;
    }

    // Mirrors union_find.go:Union (union-by-rank).
    method Union(p: int, q: int) returns (merged: bool)
      requires Valid()
      modifies this, parent, rank
      ensures Valid()
      ensures parent == old(parent) && rank == old(rank)
      ensures (!InRange(p) || !InRange(q)) ==>
        !merged && rep == old(rep) && count == old(count)
      ensures (InRange(p) && InRange(q) && old(rep)[p] == old(rep)[q]) ==>
        !merged && rep == old(rep) && count == old(count)
      ensures (InRange(p) && InRange(q) && old(rep)[p] != old(rep)[q]) ==>
        merged &&
        count == old(count) - 1 &&
        (forall x, y :: 0 <= x < |old(rep)| && 0 <= y < |old(rep)| ==>
          ((rep[x] == rep[y]) <==>
            (old(rep)[x] == old(rep)[y] ||
             (old(rep)[x] == old(rep)[p] && old(rep)[y] == old(rep)[q]) ||
             (old(rep)[x] == old(rep)[q] && old(rep)[y] == old(rep)[p]))))
    {
      if !InRange(p) || !InRange(q) {
        return false;
      }
      var pRoot := nlFind(p);
      var qRoot := nlFind(q);
      if pRoot == qRoot {
        return false;
      }
      if rank[pRoot] < rank[qRoot] {
        pRoot, qRoot := qRoot, pRoot;
      }
      ghost var oldP := parent[..];
      ghost var oldR := rank[..];
      ghost var oldMax := maxRank;
      ghost var oldRep := rep;
      var n := parent.Length;
      LinkRootsRefinesPartition(oldP, oldR, oldMax, pRoot, qRoot);

      parent[qRoot] := pRoot;
      if rank[pRoot] == rank[qRoot] {
        if rank[pRoot] == maxRank {
          maxRank := maxRank + 1;
        }
        rank[pRoot] := rank[pRoot] + 1;
      }
      count := count - 1;
      rep := seq(n, i requires 0 <= i < n =>
        if oldRep[i] == qRoot then pRoot else oldRep[i]);
      assert (pRoot == oldRep[p] && qRoot == oldRep[q]) ||
             (pRoot == oldRep[q] && qRoot == oldRep[p]);
      return true;
    }
  }
}
