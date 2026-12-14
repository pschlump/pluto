// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 6 Dafny model for pluto/binomial_queue (binomial_queue/binomial_queue.go):
// a forest of min-heap-ordered binomial trees, at most one tree per degree,
// kept in strictly increasing order of degree.  Merge is binary addition over
// the two forests with tree linking as the carry.
//
// Proves:
//   - every tree in the forest is a true binomial tree (child i has degree i,
//     root <= every element of its subtree) and a degree-k tree has exactly
//     2^k nodes, so Length is the binary counter sum of 2^degree over the
//     forest;
//   - MergeForest (binary addition with carry) preserves the forest
//     invariant and refines the exact multiset union, with total termination;
//   - multiset refinement for Insert, DeleteMin, Merge, Truncate, and that
//     FindMin/DeleteMin return a minimum element of the queue.

include "../specs/common.dfy"

module BinomialQueueModel {
  import opened PlutoSpecs

  // A node's children, in increasing order of degree; mirrors Go's
  // []*bqNode children slice with append-to-tail linking.
  datatype Forest = FNil | FCons(head: BTree, tail: Forest)

  datatype BTree = BTree(root: int, children: Forest)

  function SeqOfForest(f: Forest): seq<BTree>
    decreases f
  {
    match f
    case FNil => []
    case FCons(h, tl) => [h] + SeqOfForest(tl)
  }

  // Append-to-tail: link() makes the loser root the newest child.
  function Snoc(f: Forest, t: BTree): Forest
    decreases f
  {
    match f
    case FNil => FCons(t, FNil)
    case FCons(h, tl) => FCons(h, Snoc(tl, t))
  }

  function Deg(t: BTree): int {
    |SeqOfForest(t.children)|
  }

  function Elems(t: BTree): multiset<int>
    decreases t
  {
    multiset{t.root} + FElems(t.children)
  }

  function FElems(f: Forest): multiset<int>
    decreases f
  {
    match f
    case FNil => multiset{}
    case FCons(h, tl) => Elems(h) + FElems(tl)
  }

  function Size(t: BTree): int
    decreases t
  {
    1 + FSize(t.children)
  }

  function FSize(f: Forest): int
    decreases f
  {
    match f
    case FNil => 0
    case FCons(h, tl) => Size(h) + FSize(tl)
  }

  function ForestElems(ts: seq<BTree>): multiset<int>
    decreases |ts|
  {
    if |ts| == 0 then multiset{} else Elems(ts[0]) + ForestElems(ts[1..])
  }

  function ForestSize(ts: seq<BTree>): int
    decreases |ts|
  {
    if |ts| == 0 then 0 else Size(ts[0]) + ForestSize(ts[1..])
  }

  // The children of a node ordered lo, in degree order from `start`:
  // child i has degree start+i, a root >= lo, and is itself a valid tree.
  ghost predicate ChildrenOK(lo: int, f: Forest, start: int)
    decreases f
  {
    match f
    case FNil => true
    case FCons(h, tl) => Deg(h) == start && lo <= h.root && IsBTree(h) && ChildrenOK(lo, tl, start + 1)
  }

  // A true binomial tree: heap-ordered, and child i has degree i.
  ghost predicate {:opaque} IsBTree(t: BTree)
    decreases t
  {
    ChildrenOK(t.root, t.children, 0)
  }

  lemma ChildrenOKImplies(lo: int, f: Forest, start: int)
    requires ChildrenOK(lo, f, start)
    ensures forall i :: 0 <= i < |SeqOfForest(f)| ==>
              IsBTree(SeqOfForest(f)[i]) && Deg(SeqOfForest(f)[i]) == start + i && lo <= SeqOfForest(f)[i].root
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        ChildrenOKImplies(lo, tl, start + 1);
        forall i | 0 <= i < |SeqOfForest(f)|
          ensures IsBTree(SeqOfForest(f)[i]) && Deg(SeqOfForest(f)[i]) == start + i &&
                  lo <= SeqOfForest(f)[i].root
        {
          if i == 0 {
            assert SeqOfForest(f)[0] == h;
          } else {
            assert SeqOfForest(f)[i] == SeqOfForest(tl)[i - 1];
          }
        }
  }

  // Appending a valid tree of the next degree keeps the children valid.
  lemma ChildrenOKSnoc(lo: int, f: Forest, start: int, t: BTree)
    requires ChildrenOK(lo, f, start)
    requires Deg(t) == start + |SeqOfForest(f)| && lo <= t.root && IsBTree(t)
    ensures ChildrenOK(lo, Snoc(f, t), start)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => ChildrenOKSnoc(lo, tl, start + 1, t);
  }

  ghost predicate ValidForest(ts: seq<BTree>) {
    (forall i :: 0 <= i < |ts| ==> IsBTree(ts[i])) &&
    (forall i :: 0 <= i < |ts| - 1 ==> Deg(ts[i]) < Deg(ts[i + 1]))
  }

  lemma SeqOfForestSnoc(f: Forest, t: BTree)
    ensures SeqOfForest(Snoc(f, t)) == SeqOfForest(f) + [t]
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => SeqOfForestSnoc(tl, t);
  }

  lemma FElemsSnoc(f: Forest, t: BTree)
    ensures FElems(Snoc(f, t)) == FElems(f) + Elems(t)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FElemsSnoc(tl, t);
  }

  lemma SeqOfForestElems(f: Forest)
    ensures ForestElems(SeqOfForest(f)) == FElems(f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => SeqOfForestElems(tl);
  }

  lemma SeqOfForestSize(f: Forest)
    ensures ForestSize(SeqOfForest(f)) == FSize(f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => SeqOfForestSize(tl);
  }

  // The children of a valid tree are a valid forest (degrees 0..k-1 ascending).
  lemma ChildrenAreForest(t: BTree)
    requires IsBTree(t)
    ensures ValidForest(SeqOfForest(t.children))
  {
    reveal IsBTree();
    ChildrenOKImplies(t.root, t.children, 0);
  }

  lemma ForestElemsSplit(ts: seq<BTree>, n: int)
    requires 0 <= n <= |ts|
    ensures ForestElems(ts) == ForestElems(ts[..n]) + ForestElems(ts[n..])
    decreases n
  {
    if n > 0 {
      ForestElemsSplit(ts[1..], n - 1);
      assert ts[..n] == [ts[0]] + ts[1..][..n - 1];
      assert ts[n..] == ts[1..][n - 1..];
    }
  }

  // Removing the tree at index i drops exactly its elements.
  lemma ForestElemsRemove(ts: seq<BTree>, i: int)
    requires 0 <= i < |ts|
    ensures ForestElems(ts[..i] + ts[i + 1..]) + Elems(ts[i]) == ForestElems(ts)
  {
    ForestElemsSplit(ts[..i] + ts[i + 1..], i);
    ForestElemsSplit(ts, i);
    ForestElemsSplit(ts[i..], 1);
    assert ts[i..][..1] == [ts[i]];
  }

  lemma ForestElemsMembership(ts: seq<BTree>, e: int)
    requires e in ForestElems(ts)
    ensures exists i :: 0 <= i < |ts| && e in Elems(ts[i])
    decreases |ts|
  {
    if e in Elems(ts[0]) {
    } else {
      ForestElemsMembership(ts[1..], e);
    }
  }

  // Every element below a node ordered lo is >= lo.
  lemma FElemsRootMin(lo: int, f: Forest, start: int)
    requires ChildrenOK(lo, f, start)
    ensures forall e :: e in FElems(f) ==> lo <= e
    decreases f
  {
    reveal IsBTree();
    match f
      case FNil =>
      case FCons(h, tl) =>
        RootIsMin(h);
        FElemsRootMin(lo, tl, start + 1);
        forall e | e in FElems(f)
          ensures lo <= e
        {
          if e in Elems(h) {
            assert h.root <= e;
          }
        }
  }

  // The root of a valid binomial tree is <= every element of its subtree.
  lemma RootIsMin(t: BTree)
    requires IsBTree(t)
    ensures forall e :: e in Elems(t) ==> t.root <= e
    decreases t
  {
    reveal IsBTree();
    FElemsRootMin(t.root, t.children, 0);
    forall e | e in Elems(t)
      ensures t.root <= e
    {
      if e != t.root {
        assert e in FElems(t.children);
      }
    }
  }

  lemma StrictDegreesTail(ts: seq<BTree>, p: int, q: int)
    requires ValidForest(ts) && 0 <= p < q < |ts|
    ensures Deg(ts[p]) < Deg(ts[q])
    decreases q - p
  {
    if q > p + 1 {
      StrictDegreesTail(ts, p, q - 1);
    }
  }

  function Power2(k: int): int
    requires k >= 0
    decreases k
  {
    if k == 0 then 1 else 2 * Power2(k - 1)
  }

  function SumPow(k: int): int
    requires k >= 0
    decreases k
  {
    if k == 0 then 0 else SumPow(k - 1) + Power2(k - 1)
  }

  lemma OnePlusSumPow(k: int)
    requires k >= 0
    ensures 1 + SumPow(k) == Power2(k)
    decreases k
  {
    if k > 0 {
      OnePlusSumPow(k - 1);
    }
  }

  lemma FElemsCard(f: Forest)
    ensures |FElems(f)| == FSize(f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        ElemsCard(h);
        FElemsCard(tl);
  }

  lemma ElemsCard(t: BTree)
    ensures |Elems(t)| == Size(t)
    decreases t
  {
    FElemsCard(t.children);
    assert |multiset{t.root} + FElems(t.children)| == 1 + |FElems(t.children)|;
  }

  // Valid children ordered from degree `start` hold SumPow(start+n) - SumPow(start) nodes.
  lemma FSizeOfValidChildren(lo: int, f: Forest, start: int)
    requires ChildrenOK(lo, f, start) && start >= 0
    ensures FSize(f) == SumPow(start + |SeqOfForest(f)|) - SumPow(start)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        BTreeSizeIsPowerOfTwo(h);
        FSizeOfValidChildren(lo, tl, start + 1);
        assert SumPow(start + 1) == SumPow(start) + Power2(start);
        assert |SeqOfForest(f)| == 1 + |SeqOfForest(tl)|;
    }

  // A valid binomial tree of degree k has exactly 2^k nodes.
  lemma BTreeSizeIsPowerOfTwo(t: BTree)
    requires IsBTree(t)
    ensures Size(t) == Power2(Deg(t))
    decreases t
  {
    reveal IsBTree();
    FSizeOfValidChildren(t.root, t.children, 0);
    assert SumPow(0) == 0;
    OnePlusSumPow(Deg(t));
  }

  // The forest read as a binary counter: one 2^degree bit per tree.
  function BinarySum(ts: seq<BTree>): int
    decreases |ts|
  {
    if |ts| == 0 then 0 else Power2(Deg(ts[0])) + BinarySum(ts[1..])
  }

  // A valid forest's element count and node count both equal its binary counter.
  lemma ValidForestIsBinaryCounter(ts: seq<BTree>)
    requires ValidForest(ts)
    ensures |ForestElems(ts)| == ForestSize(ts) && ForestSize(ts) == BinarySum(ts)
    decreases |ts|
  {
    if |ts| > 0 {
      ElemsCard(ts[0]);
      BTreeSizeIsPowerOfTwo(ts[0]);
      ValidForestIsBinaryCounter(ts[1..]);
      assert |Elems(ts[0]) + ForestElems(ts[1..])| == |Elems(ts[0])| + |ForestElems(ts[1..])|;
    }
  }

  // Links two same-degree valid trees: the smaller root takes the other tree
  // as its newest (highest-degree) child.  Mirrors binomial_queue.go:link.
  function LinkTrees(x: BTree, y: BTree): BTree
    requires Deg(x) == Deg(y)
  {
    if x.root <= y.root then BTree(x.root, Snoc(x.children, y)) else BTree(y.root, Snoc(y.children, x))
  }

  lemma LinkCorrect(x: BTree, y: BTree)
    requires IsBTree(x) && IsBTree(y) && Deg(x) == Deg(y)
    ensures var z := LinkTrees(x, y);
            IsBTree(z) && Deg(z) == Deg(x) + 1 &&
            Elems(z) == Elems(x) + Elems(y) &&
            z.root <= x.root && z.root <= y.root
  {
    reveal IsBTree();
    SeqOfForestSnoc(x.children, y);
    SeqOfForestSnoc(y.children, x);
    FElemsSnoc(x.children, y);
    FElemsSnoc(y.children, x);
    if x.root <= y.root {
      ChildrenOKSnoc(x.root, x.children, 0, y);
    } else {
      ChildrenOKSnoc(y.root, y.children, 0, x);
    }
  }

  lemma ForestElemsSnoc(ts: seq<BTree>, t: BTree)
    ensures ForestElems(ts + [t]) == ForestElems(ts) + Elems(t)
    decreases |ts|
  {
    if |ts| == 0 {
      assert ts + [t] == [t];
    } else {
      ForestElemsSnoc(ts[1..], t);
      assert (ts + [t])[1..] == ts[1..] + [t];
    }
  }

  // Maybe a carry tree (Dafny option types do not apply to datatypes).
  datatype BOpt = BNone | BSome(value: BTree)

  // The carried tree, or a harmless placeholder when there is none.
  function OptVal(c: BOpt): BTree {
    match c
    case BNone => BTree(0, FNil)
    case BSome(v) => v
  }

  function CarryElems(c: BOpt): multiset<int> {
    if c.BSome? then Elems(c.value) else multiset{}
  }

  class BinomialQueue {
    var trees: seq<BTree>
    var length: int

    constructor ()
      ensures trees == [] && length == 0 && Valid()
    {
      trees := [];
      length := 0;
    }

    // Mirrors thorough_test.go:checkInvariants — strictly increasing degrees,
    // true binomial trees, and Length equal to the number of stored nodes.
    ghost predicate Valid()
      reads this
    {
      ValidForest(trees) && length == |ForestElems(trees)|
    }

    function Elements(): multiset<int>
      reads this
    {
      ForestElems(trees)
    }

    function Len(): int
      reads this
    {
      length
    }

    function IsEmpty(): bool
      reads this
    {
      length == 0
    }

    // Length is the binary counter: one 2^degree bit per tree in the forest.
    lemma LengthIsBinaryCounter()
      requires Valid()
      ensures length == BinarySum(trees)
    {
      ValidForestIsBinaryCounter(trees);
    }

    // Mirrors binomial_queue.go:minRoot — the index of the smallest root.
    method MinRoot() returns (mi: int)
      requires Valid() && length > 0
      ensures trees == old(trees) && length == old(length)
      ensures 0 <= mi < |trees| && forall k :: 0 <= k < |trees| ==> trees[mi].root <= trees[k].root
    {
      mi := 0;
      var i := 1;
      while i < |trees|
        invariant 1 <= i <= |trees| && 0 <= mi < i
        invariant forall k :: 0 <= k < i ==> trees[mi].root <= trees[k].root
        decreases |trees| - i
      {
        if trees[i].root < trees[mi].root {
          mi := i;
        }
        i := i + 1;
      }
    }

    // The smallest root of a valid forest is a minimum of all its elements.
    lemma MinRootIsMin(ts: seq<BTree>, mi: int)
      requires ValidForest(ts) && 0 <= mi < |ts|
      requires forall k :: 0 <= k < |ts| ==> ts[mi].root <= ts[k].root
      ensures forall e :: e in ForestElems(ts) ==> ts[mi].root <= e
    {
      forall e | e in ForestElems(ts)
        ensures ts[mi].root <= e
      {
        ForestElemsMembership(ts, e);
        var i :| 0 <= i < |ts| && e in Elems(ts[i]);
        RootIsMin(ts[i]);
      }
    }

    // Mirrors binomial_queue.go:FindMin (Peek is an alias).
    method FindMin() returns (rv: int, found: bool)
      requires Valid()
      ensures trees == old(trees) && length == old(length)
      ensures found <==> length > 0
      ensures found ==> forall e :: e in Elements() ==> rv <= e
    {
      if length == 0 {
        return 0, false;
      }
      var mi := MinRoot();
      rv := trees[mi].root;
      MinRootIsMin(trees, mi);
      return rv, true;
    }

    // Mirrors binomial_queue.go:mergeForest — binary addition of two valid
    // forests with tree linking as the carry.  length is NOT updated; the
    // caller accounts for the moved nodes (as in Go).
    method {:isolate_assertions} MergeForest(b: seq<BTree>)
      requires ValidForest(trees) && ValidForest(b)
      modifies this
      ensures ValidForest(trees)
      ensures ForestElems(trees) == old(ForestElems(trees)) + ForestElems(b)
      ensures length == old(length)
    {
      var a := trees;
      var i, j := 0, 0;
      var carry: BOpt := BNone;
      var out: seq<BTree> := [];
      ghost var thresh := 0;
      while i < |a| || j < |b| || carry.BSome?
        invariant 0 <= i <= |a| && 0 <= j <= |b| && 0 <= thresh
        invariant length == old(length)
        invariant ValidForest(out)
        invariant |out| == 0 || Deg(out[|out| - 1]) < thresh
        invariant forall k :: i <= k < |a| ==> Deg(a[k]) >= thresh
        invariant forall k :: j <= k < |b| ==> Deg(b[k]) >= thresh
        invariant carry.BSome? ==> IsBTree(carry.value) && Deg(carry.value) == thresh
        invariant ForestElems(out) + ForestElems(a[i..]) + ForestElems(b[j..]) + CarryElems(carry)
                   == ForestElems(a) + ForestElems(b)
        decreases |a| - i + |b| - j + (if carry.BSome? then 1 else 0)
      {
        // The smallest degree present at the head of either forest or in the carry.
        var d := -1;
        if i < |a| && (d < 0 || Deg(a[i]) < d) {
          d := Deg(a[i]);
        }
        if j < |b| && (d < 0 || Deg(b[j]) < d) {
          d := Deg(b[j]);
        }
        if carry.BSome? && (d < 0 || Deg(carry.value) < d) {
          d := Deg(carry.value);
        }
        ghost var i0, j0 := i, j;
        ghost var c0 := carry;
        // d is the degree of some head still present (ties keep the earliest).
        assert (i0 < |a| && Deg(a[i0]) == d) || (j0 < |b| && Deg(b[j0]) == d) ||
               (c0.BSome? && Deg(c0.value) == d) by {
          if i0 < |a| && (j0 >= |b| || Deg(a[i0]) <= Deg(b[j0])) &&
             (c0.BNone? || Deg(a[i0]) <= Deg(c0.value)) {
            assert d == Deg(a[i0]);
          } else if j0 < |b| && (c0.BNone? || Deg(b[j0]) <= Deg(c0.value)) {
            assert d == Deg(b[j0]);
          } else {
            assert c0.BSome?;
            assert d == Deg(c0.value);
          }
        }
        assert d >= 0;
        // Collect every tree of that degree (at most 3), in Go's group order:
        // a's tree, then b's, then the carry's.
        var fromA: BOpt := BNone;
        var fromB: BOpt := BNone;
        var fromC: BOpt := BNone;
        if i < |a| && Deg(a[i]) == d {
          fromA := BSome(a[i]);
          i := i + 1;
        }
        if j < |b| && Deg(b[j]) == d {
          fromB := BSome(b[j]);
          j := j + 1;
        }
        if carry.BSome? && Deg(carry.value) == d {
          fromC := BSome(carry.value);
          carry := BNone;
        }
        var n := (if fromA.BSome? then 1 else 0) + (if fromB.BSome? then 1 else 0) + (if fromC.BSome? then 1 else 0);
        assert 1 <= n <= 3;
        // A present carry has degree thresh <= d, so it is always collected.
        assert fromC.BSome? <==> c0.BSome? by {
          if c0.BSome? {
            assert Deg(c0.value) == thresh && thresh <= d;
          }
        }
        ghost var dA := if fromA.BSome? then Elems(a[i0]) else multiset{};
        ghost var dB := if fromB.BSome? then Elems(b[j0]) else multiset{};
        ghost var dC := if fromC.BSome? then Elems(c0.value) else multiset{};
        ghost var out0 := out;
        assert dC == CarryElems(c0);
        var first := if fromA.BSome? then fromA.value else if fromB.BSome? then fromB.value else fromC.value;
        var second := if fromA.BSome? then (if fromB.BSome? then fromB.value else OptVal(fromC))
                      else OptVal(fromC);
        var third := OptVal(fromC);
        assert IsBTree(first) && Deg(first) == d;
        assert n >= 2 ==> IsBTree(second) && Deg(second) == d;
        assert n == 3 ==> IsBTree(third) && Deg(third) == d;
        assert n == 3 ==> first == a[i0] && second == b[j0] && third == c0.value;
        assert n == 2 ==> dA + dB + dC == Elems(first) + Elems(second) by {
          if n == 2 {
            if fromA.BSome? && fromB.BSome? {
            } else if fromA.BSome? {
              assert fromC.BSome?;
            } else {
              assert fromC.BSome?;
            }
          }
        }

        // Element accounting: what left a/b the heads is in the group.
        assert ForestElems(a[i..]) + dA == ForestElems(a[i0..]) by {
          if fromA.BSome? {
            assert a[i0..][0] == a[i0] && a[i0..][1..] == a[i..];
          }
        }
        assert ForestElems(b[j..]) + dB == ForestElems(b[j0..]) by {
          if fromB.BSome? {
            assert b[j0..][0] == b[j0] && b[j0..][1..] == b[j..];
          }
        }

        if n == 1 {
          // 0 or 1 tree at this degree: it passes through.
          ForestElemsSnoc(out, first);
          assert ValidForest(out + [first]) by {
            forall k | 0 <= k < |out| + 1
              ensures IsBTree((out + [first])[k])
            {
            }
            forall k | 0 <= k < |out|
              ensures Deg((out + [first])[k]) < Deg((out + [first])[k + 1])
            {
            }
          }
          out := out + [first];
          assert ForestElems(out) == ForestElems(out0) + Elems(first);
          assert Elems(first) + CarryElems(carry) == CarryElems(c0) + dA + dB by {
            if fromA.BSome? {
              assert first == a[i0] && !fromB.BSome? && !fromC.BSome? && carry == c0;
            } else if fromB.BSome? {
              assert first == b[j0] && !fromC.BSome? && carry == c0;
            } else {
              assert fromC.BSome? && carry == BNone;
            }
          }
          assert ForestElems(out) + CarryElems(carry) == ForestElems(out0) + CarryElems(c0) + dA + dB;
        } else if n == 2 {
          // 1+1: link into the carry.
          LinkCorrect(first, second);
          carry := BSome(LinkTrees(first, second));
          assert Elems(LinkTrees(first, second)) == dA + dB + dC;
          assert ForestElems(out) + CarryElems(carry) == ForestElems(out0) + CarryElems(c0) + dA + dB;
        } else {
          // 1+1+1: one stays, the other two link into the carry.
          ForestElemsSnoc(out, first);
          assert ValidForest(out + [first]) by {
            forall k | 0 <= k < |out| + 1
              ensures IsBTree((out + [first])[k])
            {
            }
            forall k | 0 <= k < |out|
              ensures Deg((out + [first])[k]) < Deg((out + [first])[k + 1])
            {
            }
          }
          out := out + [first];
          LinkCorrect(second, third);
          carry := BSome(LinkTrees(second, third));
          assert Elems(first) + Elems(LinkTrees(second, third)) == dA + dB + dC;
          assert ForestElems(out) + CarryElems(carry) == ForestElems(out0) + CarryElems(c0) + dA + dB;
        }
        assert |out| == 0 || Deg(out[|out| - 1]) < d + 1;
        assert d >= thresh;

        // Everything still unprocessed now has degree >= d + 1.
        forall k | i <= k < |a|
          ensures Deg(a[k]) >= d + 1
        {
          assert k >= i0 && i0 < |a|;
          if k > i0 {
            StrictDegreesTail(a, i0, k);
          }
          if !fromA.BSome? {
            assert Deg(a[i0]) > d;
          }
        }
        forall k | j <= k < |b|
          ensures Deg(b[k]) >= d + 1
        {
          assert k >= j0 && j0 < |b|;
          if k > j0 {
            StrictDegreesTail(b, j0, k);
          }
          if !fromB.BSome? {
            assert Deg(b[j0]) > d;
          }
        }
        thresh := d + 1;
      }
      assert i == |a| && j == |b| && !carry.BSome?;
      assert a[|a|..] == [] && b[|b|..] == [];
      trees := out;
    }

    // Mirrors binomial_queue.go:Insert — a merge with a 1-node queue.
    method Insert(x: int)
      requires Valid()
      modifies this
      ensures Valid() && length == old(length) + 1
      ensures Elements() == old(Elements()) + multiset{x}
    {
      reveal IsBTree();
      assert IsBTree(BTree(x, FNil));
      assert Elems(BTree(x, FNil)) == multiset{x};
      assert ForestElems([]) == multiset{};
      assert ForestElems([BTree(x, FNil)]) == multiset{x};
      MergeForest([BTree(x, FNil)]);
      length := length + 1;
    }

    // Mirrors binomial_queue.go:DeleteMin — detach the smallest root and
    // merge its children (already a valid forest) back in.
    method DeleteMin() returns (rv: int, found: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(length) == 0 ==> !found && rv == 0 && trees == old(trees) && length == old(length)
      ensures old(length) > 0 ==>
        found && length == old(length) - 1 &&
        Elements() + multiset{rv} == old(Elements()) &&
        (forall e :: e in old(Elements()) ==> rv <= e)
    {
      if length == 0 {
        return 0, false;
      }
      var mi := MinRoot();
      var oldTrees := trees;
      var root := trees[mi];
      rv := root.root;
      MinRootIsMin(oldTrees, mi);
      ForestElemsRemove(oldTrees, mi);
      ChildrenAreForest(root);
      SeqOfForestElems(root.children);
      trees := oldTrees[..mi] + oldTrees[mi + 1..];
      MergeForest(SeqOfForest(root.children));
      assert Elements() + multiset{rv} == old(Elements());
      length := length - 1;
      return rv, true;
    }

    // Mirrors binomial_queue.go:Merge — absorb other, leaving it empty.
    method Merge(other: BinomialQueue)
      requires Valid() && other != this && other.Valid()
      modifies this, other
      ensures Valid() && other.Valid() && other.length == 0 && other.trees == []
      ensures length == old(length) + old(other.length)
      ensures Elements() == old(Elements()) + old(other.Elements())
    {
      if other.length == 0 {
        return;
      }
      ghost var oe := other.Elements();
      var ol := other.length;
      assert ol == |oe|;
      MergeForest(other.trees);
      assert Elements() == old(Elements()) + oe;
      length := length + ol;
      other.trees := [];
      other.length := 0;
    }

    // Mirrors binomial_queue.go:Truncate.
    method Truncate()
      requires Valid()
      modifies this
      ensures Valid() && trees == [] && length == 0
    {
      trees := [];
      length := 0;
    }
  }

  // Pre-order traversal (All / Slice / JSON order in Go): a node, then its
  // children in degree order.
  function FPre(f: Forest): seq<int>
    decreases f
  {
    match f
    case FNil => []
    case FCons(h, tl) => [h.root] + FPre(h.children) + FPre(tl)
  }

  function PreOrder(ts: seq<BTree>): seq<int>
    decreases |ts|
  {
    if |ts| == 0 then [] else [ts[0].root] + FPre(ts[0].children) + PreOrder(ts[1..])
  }
}
