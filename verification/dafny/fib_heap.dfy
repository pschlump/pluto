// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 6 Dafny model for pluto/fib_heap (fib_heap/fib_heap.go): the indexed
// Fibonacci priority queue — a circular doubly-linked root list with a min
// pointer, heap-ordered trees, lazy insert, extract-min with degree
// consolidation, and decrease-key with cut + cascading cuts.
//
// A ring (the root list, or a node's child list) is modeled as the sequence of
// trees in right-pointer order STARTING AT THE POINTER (q.min for the root
// list, q.child for a child list).  Every Go operation only walks .right from
// the pointer and touches .left of the pointer, so this is an exact image of
// the linked structure — including which index wins a tie.
//
// Proves, for every operation:
//   - Valid: heap-ordered trees with all indices pairwise distinct (GoodF),
//     roots unmarked, the pointer target a true minimum (HeadMin), Len equal
//     to the node count, and every index in 0..n-1;
//   - Insert (the lazy O(1) splice; a duplicate index goes through changeNode),
//     Truncate and Peek;
//   - decrease-key: the node keeps its place or is cut to the root list with
//     the cascading cuts running up its ancestor chain; Valid is preserved and
//     exactly index k's binding changes;
//   - consolidate: equal-degree roots are linked until every degree occurs
//     once, the minimum becomes the pointer target, and nothing is lost;
//   - extract (Pop, Delete, and the increase direction of Change): a node is
//     removed from any position, its children are promoted, and the queue
//     stays valid with exactly k's binding removed;
//   - All drains a private snapshot in non-decreasing value order, yielding
//     every present index exactly once, without touching the receiver.
//
// NOT proved: the amortized complexity bounds (they rest on the Fibonacci
// size lemma, which is a history property of link times).

include "../specs/common.dfy"

module FibHeapModel {
  import opened PlutoSpecs

  datatype FForest = FNil | FCons(head: FTree, tail: FForest)
  datatype FTree = FTree(value: int, idx: int, mark: bool, children: FForest)

  function FLen(f: FForest): int
    decreases f
  {
    match f
    case FNil => 0
    case FCons(h, tl) => 1 + FLen(tl)
  }

  function Deg(t: FTree): int {
    FLen(t.children)
  }

  function Idx(t: FTree): set<int>
    decreases t
  {
    {t.idx} + FIdx(t.children)
  }

  function FIdx(f: FForest): set<int>
    decreases f
  {
    match f
    case FNil => {}
    case FCons(h, tl) => Idx(h) + FIdx(tl)
  }

  // The index -> value bindings stored below a node / in a ring.
  function Items(t: FTree): map<int, int>
    decreases t
  {
    Map1(t.idx, t.value) + FItems(t.children)
  }

  function FItems(f: FForest): map<int, int>
    decreases f
  {
    match f
    case FNil => map[]
    case FCons(h, tl) => Items(h) + FItems(tl)
  }

  function Map1(k: int, v: int): map<int, int> {
    map[][k := v]
  }

  function Size(t: FTree): int
    decreases t
  {
    1 + FSize(t.children)
  }

  function FSize(f: FForest): int
    decreases f
  {
    match f
    case FNil => 0
    case FCons(h, tl) => Size(h) + FSize(tl)
  }

  // Appends t as the predecessor of the pointer (last in right order).
  function FSnoc(f: FForest, t: FTree): FForest
    decreases f
  {
    match f
    case FNil => FCons(t, FNil)
    case FCons(h, tl) => FCons(h, FSnoc(tl, t))
  }

  function FAppend(a: FForest, b: FForest): FForest
    decreases a
  {
    match a
    case FNil => b
    case FCons(h, tl) => FCons(h, FAppend(tl, b))
  }

  // The first i trees, and everything from position i on.
  function FTake(f: FForest, i: int): FForest
    decreases i
  {
    if i <= 0 then
      FNil
    else
      match f
      case FNil => FNil
      case FCons(h, tl) => FCons(h, FTake(tl, i - 1))
  }

  function FSkip(f: FForest, i: int): FForest
    decreases f, i
  {
    if i <= 0 then
      f
    else
      match f
      case FNil => FNil
      case FCons(h, tl) => FSkip(tl, i - 1)
  }

  function FAt(f: FForest, i: int): FTree
    decreases f, i
  {
    match f
    case FNil => FTree(0, -1, false, FNil)
    case FCons(h, tl) => if i <= 0 then h else FAt(tl, i - 1)
  }

  function FUpdateAt(f: FForest, i: int, t: FTree): FForest
    decreases f, i
  {
    match f
    case FNil => FNil
    case FCons(h, tl) => if i <= 0 then FCons(t, tl) else FCons(h, FUpdateAt(tl, i - 1, t))
  }

  function FRemoveAt(f: FForest, i: int): FForest
    decreases f, i
  {
    match f
    case FNil => FNil
    case FCons(h, tl) => if i <= 0 then tl else FCons(h, FRemoveAt(tl, i - 1))
  }

  // Position of the first tree holding index k.
  function FFind(f: FForest, k: int): int
    requires k in FIdx(f)
    decreases f
  {
    match f
    case FNil => 0
    case FCons(h, tl) =>
      if k in Idx(h) then 0 else 1 + FFind(tl, k)
  }

  lemma FLenNonNeg(f: FForest)
    ensures 0 <= FLen(f) && 0 <= FSize(f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        FLenNonNeg(tl);
        SizePos(h);
  }

  lemma SizePos(t: FTree)
    ensures 1 <= Size(t)
    decreases t
  {
    FLenNonNeg(t.children);
  }

  lemma FFindBounds(f: FForest, k: int)
    requires k in FIdx(f)
    ensures 0 <= FFind(f, k) < FLen(f) && k in Idx(FAt(f, FFind(f, k)))
    decreases f
  {
    FLenNonNeg(f);
    match f
      case FNil =>
      case FCons(h, tl) =>
        FLenNonNeg(tl);
        assert k in FIdx(tl) || k in Idx(h);
        if k in Idx(h) {
          assert FFind(f, k) == 0;
          assert FLen(f) == 1 + FLen(tl);
          assert FAt(f, 0) == h;
        } else {
          assert k in FIdx(tl);
          FFindBounds(tl, k);
          assert FFind(f, k) == 1 + FFind(tl, k);
          FAtSkip(f, 1, 1 + FFind(tl, k));
        }
  }

  // The node holding index k inside the forest (structural lookup).
  function FNodeOf(f: FForest, k: int): FTree
    requires k in FIdx(f)
    decreases f
  {
    match f
    case FNil => FTree(0, -1, false, FNil)
    case FCons(h, tl) =>
      if k in Idx(h) then (if h.idx == k then h else FNodeOf(h.children, k)) else FNodeOf(tl, k)
  }

  lemma FNodeOfIdx(f: FForest, k: int)
    requires k in FIdx(f)
    ensures FNodeOf(f, k).idx == k
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if k in Idx(h) {
          if h.idx != k {
            FNodeOfIdx(h.children, k);
          }
        } else {
          FNodeOfIdx(tl, k);
        }
  }

  function NodeOf(t: FTree, k: int): FTree
    requires k in Idx(t)
    decreases t
  {
    if t.idx == k then t else FNodeOf(t.children, k)
  }

  lemma NodeOfIdx(t: FTree, k: int)
    requires k in Idx(t)
    ensures NodeOf(t, k).idx == k
    decreases t
  {
    if t.idx != k {
      FNodeOfIdx(t.children, k);
    }
  }

  // ---- ring algebra -------------------------------------------------------

  lemma FAppendIdx(a: FForest, b: FForest)
    ensures FIdx(FAppend(a, b)) == FIdx(a) + FIdx(b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => FAppendIdx(tl, b);
  }

  lemma FAppendItems(a: FForest, b: FForest)
    ensures FItems(FAppend(a, b)) == FItems(a) + FItems(b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => FAppendItems(tl, b);
  }

  lemma FAppendSize(a: FForest, b: FForest)
    ensures FSize(FAppend(a, b)) == FSize(a) + FSize(b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => FAppendSize(tl, b);
  }

  lemma FAppendLen(a: FForest, b: FForest)
    ensures FLen(FAppend(a, b)) == FLen(a) + FLen(b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => FAppendLen(tl, b);
  }

  lemma Map1Facts(k: int, v: int)
    ensures Map1(k, v).Keys == {k} && Map1(k, v)[k] == v && Map1(k, v)[k := v] == Map1(k, v)
  {
  }

  // Updating a key owned by one operand of a disjoint union.
  lemma MapUpdateRight(m1: map<int, int>, m2: map<int, int>, k: int, v: int)
    requires k in m2.Keys && k !in m1.Keys
    ensures (m1 + m2)[k := v] == m1 + m2[k := v]
  {
    assert (m1 + m2)[k := v].Keys == m1.Keys + m2.Keys;
    assert (m1 + m2[k := v]).Keys == m1.Keys + m2.Keys;
  }

  lemma MapUpdateLeft(m1: map<int, int>, m2: map<int, int>, k: int, v: int)
    requires k in m1.Keys && k !in m2.Keys
    ensures (m1 + m2)[k := v] == m1[k := v] + m2
  {
    assert (m1 + m2)[k := v].Keys == m1.Keys + m2.Keys;
    assert (m1[k := v] + m2).Keys == m1.Keys + m2.Keys;
    forall kk | kk in m1.Keys + m2.Keys
      ensures (m1 + m2)[k := v][kk] == (m1[k := v] + m2)[kk]
    {
      if kk in m2.Keys {
        assert (m1 + m2)[kk] == m2[kk] && (m1[k := v] + m2)[kk] == m2[kk];
      } else if kk == k {
        assert (m1 + m2)[k := v][k] == v && m1[k := v][k] == v;
      }
    }
  }

  // An element of one of two disjoint sets is outside the other.
  lemma DisjointNotIn(a: set<int>, b: set<int>, k: int)
    requires k in a && a * b == {}
    ensures k !in b
  {
    assert k !in a * b;
  }

  // Disjoint map union is commutative and associative.
  lemma MapUnionComm(a: map<int, int>, b: map<int, int>)
    requires a.Keys * b.Keys == {}
    ensures a + b == b + a
  {
    assert (a + b).Keys == a.Keys + b.Keys;
    assert (b + a).Keys == b.Keys + a.Keys;
    forall k | k in a.Keys + b.Keys
      ensures (a + b)[k] == (b + a)[k]
    {
      if k in a.Keys {
        DisjointNotIn(a.Keys, b.Keys, k);
      } else {
        assert k in b.Keys;
        DisjointNotIn(b.Keys, a.Keys, k);
      }
    }
  }

  lemma MapUnionSwap(a: map<int, int>, b: map<int, int>, c: map<int, int>)
    requires a.Keys * b.Keys == {} && a.Keys * c.Keys == {} && b.Keys * c.Keys == {}
    ensures (a + b) + c == (a + c) + b
  {
    assert ((a + b) + c).Keys == a.Keys + b.Keys + c.Keys;
    assert ((a + c) + b).Keys == a.Keys + c.Keys + b.Keys;
    forall k | k in a.Keys + b.Keys + c.Keys
      ensures ((a + b) + c)[k] == ((a + c) + b)[k]
    {
      if k in a.Keys {
        DisjointNotIn(a.Keys, b.Keys, k);
        DisjointNotIn(a.Keys, c.Keys, k);
      } else if k in b.Keys {
        DisjointNotIn(b.Keys, c.Keys, k);
      }
    }
  }

  lemma MapUnionAssoc(a: map<int, int>, b: map<int, int>, c: map<int, int>)
    requires a.Keys * b.Keys == {} && a.Keys * c.Keys == {} && b.Keys * c.Keys == {}
    ensures (a + b) + c == a + (b + c)
  {
    MapUnionComm(a + b, c);
    MapUnionSwap(c, a, b);
    MapUnionComm(c, a);
  }

  lemma FAppendAssoc(a: FForest, b: FForest, c: FForest)
    ensures FAppend(FAppend(a, b), c) == FAppend(a, FAppend(b, c))
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => FAppendAssoc(tl, b, c);
  }

  lemma FSnocAppend(f: FForest, t: FTree)
    ensures FSnoc(f, t) == FAppend(f, FCons(t, FNil))
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FSnocAppend(tl, t);
  }

  lemma FTakeSkip(f: FForest, i: int)
    requires 0 <= i <= FLen(f)
    ensures FAppend(FTake(f, i), FSkip(f, i)) == f
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FTakeSkip(tl, i - 1);
        }
  }

  lemma FLenTake(f: FForest, i: int)
    requires 0 <= i <= FLen(f)
    ensures FLen(FTake(f, i)) == i
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FLenTake(tl, i - 1);
        }
  }

  lemma FLenSkip(f: FForest, i: int)
    requires 0 <= i <= FLen(f)
    ensures FLen(FSkip(f, i)) == FLen(f) - i
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FLenSkip(tl, i - 1);
        }
  }

  lemma FAtTake(f: FForest, i: int, j: int)
    requires 0 <= j < i <= FLen(f)
    ensures FAt(FTake(f, i), j) == FAt(f, j)
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if j > 0 {
          FAtTake(tl, i - 1, j - 1);
        }
  }

  lemma FAtSkip(f: FForest, i: int, j: int)
    requires 0 <= i <= j < FLen(f)
    ensures FAt(FSkip(f, i), j - i) == FAt(f, j)
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FAtSkip(tl, i - 1, j - 1);
        }
  }

  // f[p] := t expressed with take/skip.
  // The tree at position i contributes its indices to the ring.
  lemma FAtIdx(f: FForest, i: int)
    requires 0 <= i < FLen(f)
    ensures Idx(FAt(f, i)) <= FIdx(f)
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FAtIdx(tl, i - 1);
        }
  }

  lemma FUpdateAtSplit(f: FForest, i: int, t: FTree)
    requires 0 <= i < FLen(f)
    ensures FUpdateAt(f, i, t) == FAppend(FTake(f, i), FCons(t, FSkip(f, i + 1)))
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FUpdateAtSplit(tl, i - 1, t);
        }
  }

  lemma FRemoveAtSplit(f: FForest, i: int)
    requires 0 <= i < FLen(f)
    ensures FRemoveAt(f, i) == FAppend(FTake(f, i), FSkip(f, i + 1))
    decreases f, i
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if i > 0 {
          FRemoveAtSplit(tl, i - 1);
        }
  }

  // ---- well-formedness ----------------------------------------------------

  // Every tree in the ring has a root value >= lo.
  ghost predicate AtLeast(lo: int, f: FForest)
    decreases f
  {
    match f
    case FNil => true
    case FCons(h, tl) => lo <= h.value && AtLeast(lo, tl)
  }

  // Heap-ordered trees, with all indices in the ring pairwise distinct.
  ghost predicate GoodF(f: FForest)
    decreases f
  {
    match f
    case FNil => true
    case FCons(h, tl) => GoodT(h) && Idx(h) * FIdx(tl) == {} && GoodF(tl)
  }

  ghost predicate GoodT(t: FTree)
    decreases t
  {
    t.idx !in FIdx(t.children) && GoodF(t.children) && AtLeast(t.value, t.children)
  }

  ghost predicate Unmarked(f: FForest)
    decreases f
  {
    match f
    case FNil => true
    case FCons(h, tl) => !h.mark && Unmarked(tl)
  }

  lemma GoodFAppend(a: FForest, b: FForest)
    ensures GoodF(FAppend(a, b)) <==> GoodF(a) && GoodF(b) && FIdx(a) * FIdx(b) == {}
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) =>
        GoodFAppend(tl, b);
        FAppendIdx(tl, b);
  }

  lemma AtLeastAppend(lo: int, a: FForest, b: FForest)
    ensures AtLeast(lo, FAppend(a, b)) <==> AtLeast(lo, a) && AtLeast(lo, b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => AtLeastAppend(lo, tl, b);
  }

  lemma UnmarkedAppend(a: FForest, b: FForest)
    ensures Unmarked(FAppend(a, b)) <==> Unmarked(a) && Unmarked(b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => UnmarkedAppend(tl, b);
  }

  lemma ForestMin(lo: int, f: FForest)
    requires GoodF(f) && AtLeast(lo, f)
    ensures forall k :: k in FItems(f).Keys ==> lo <= FItems(f)[k]
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        TreeMin(h);
        ForestMin(lo, tl);
        ItemsKeys(h);
        FItemsKeys(tl);
        assert lo <= h.value;
  }

  lemma TreeMin(t: FTree)
    requires GoodT(t)
    ensures forall k :: k in Items(t).Keys ==> t.value <= Items(t)[k]
    decreases t
  {
    ForestMin(t.value, t.children);
  }

  // The ring's first tree (the pointer target) holds a minimum value.
  ghost predicate HeadMin(f: FForest)
  {
    f == FNil || (forall k :: k in FItems(f).Keys ==> f.head.value <= FItems(f)[k])
  }

  // insertNode: splice x in as the pointer's predecessor; x becomes the
  // pointer when it orders strictly before the current minimum.
  function FInsert(f: FForest, x: FTree): FForest {
    match f
    case FNil => FCons(x, FNil)
    case FCons(h, tl) => if x.value < h.value then FCons(x, f) else FSnoc(f, x)
  }

  lemma FInsertFacts(f: FForest, x: FTree)
    requires GoodF(f) && GoodT(x) && FIdx(f) * Idx(x) == {} && HeadMin(f)
    ensures GoodF(FInsert(f, x)) && FIdx(FInsert(f, x)) == FIdx(f) + Idx(x)
    ensures FItems(FInsert(f, x)) == FItems(f) + Items(x)
    ensures HeadMin(FInsert(f, x))
    ensures Unmarked(f) && !x.mark ==> Unmarked(FInsert(f, x))
  {
    FSnocAppend(f, x);
    FAppendIdx(f, FCons(x, FNil));
    FAppendItems(f, FCons(x, FNil));
    GoodFAppend(f, FCons(x, FNil));
    UnmarkedAppend(f, FCons(x, FNil));
    FItemsKeys(FCons(x, FNil));
    ItemsKeys(x);
    FItemsKeys(f);
    TreeMin(x);
    MapUnionComm(FItems(f), Items(x));
    var g := FInsert(f, x);
    forall k | k in FItems(g).Keys
      ensures g.head.value <= FItems(g)[k]
    {
      if f.FCons? && !(x.value < f.head.value) {
        assert g.head == f.head;
        if k in Items(x).Keys {
          assert f.head.value <= x.value;
          assert FItems(g)[k] == Items(x)[k];
        }
      }
    }
  }

  lemma FInsertAtLeast(lo: int, f: FForest, x: FTree)
    requires AtLeast(lo, f) && lo <= x.value
    ensures AtLeast(lo, FInsert(f, x))
  {
    FSnocAppend(f, x);
    AtLeastAppend(lo, f, FCons(x, FNil));
  }

  // Promoting children to the root list clears their mark bits.
  function FUnmark(f: FForest): FForest
    decreases f
  {
    match f
    case FNil => FNil
    case FCons(h, tl) => FCons(FTree(h.value, h.idx, false, h.children), FUnmark(tl))
  }

  lemma FUnmarkFacts(f: FForest)
    ensures FIdx(FUnmark(f)) == FIdx(f) && FItems(FUnmark(f)) == FItems(f)
    ensures FSize(FUnmark(f)) == FSize(f) && FLen(FUnmark(f)) == FLen(f)
    ensures GoodF(FUnmark(f)) <==> GoodF(f)
    ensures Unmarked(FUnmark(f))
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        FUnmarkFacts(tl);
        var h2 := FTree(h.value, h.idx, false, h.children);
        assert GoodT(h2) <==> GoodT(h);
  }

  lemma FUnmarkAtLeast(lo: int, f: FForest)
    ensures AtLeast(lo, FUnmark(f)) <==> AtLeast(lo, f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FUnmarkAtLeast(lo, tl);
  }

  lemma AtLeastWeaken(lo1: int, lo2: int, f: FForest)
    requires lo2 <= lo1 && AtLeast(lo1, f)
    ensures AtLeast(lo2, f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => AtLeastWeaken(lo1, lo2, tl);
  }

  // FFind lands on the tree whose lookup is FNodeOf.
  lemma FNodeOfAt(f: FForest, k: int)
    requires k in FIdx(f)
    ensures 0 <= FFind(f, k) < FLen(f) && k in Idx(FAt(f, FFind(f, k)))
    ensures FNodeOf(f, k) == NodeOf(FAt(f, FFind(f, k)), k)
    decreases f
  {
    FLenNonNeg(f);
    match f
      case FNil =>
      case FCons(h, tl) =>
        FLenNonNeg(tl);
        if k in Idx(h) {
          assert FFind(f, k) == 0 && FAt(f, 0) == h;
        } else {
          assert k in FIdx(tl);
          FNodeOfAt(tl, k);
          assert FFind(f, k) == 1 + FFind(tl, k);
          FAtSkip(f, 1, 1 + FFind(tl, k));
        }
  }

  // The keys of the item maps are exactly the index sets.
  lemma FItemsKeys(f: FForest)
    ensures FItems(f).Keys == FIdx(f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        ItemsKeys(h);
        FItemsKeys(tl);
  }

  lemma ItemsKeys(t: FTree)
    ensures Items(t).Keys == Idx(t)
    decreases t
  {
    FItemsKeys(t.children);
    Map1Facts(t.idx, t.value);
  }

  // The item map holds each node's value under its index.
  lemma NodeValue(f: FForest, k: int)
    requires GoodF(f) && k in FIdx(f)
    ensures k in FItems(f).Keys && FItems(f)[k] == FNodeOf(f, k).value
    decreases f
  {
    FItemsKeys(f);
    match f
      case FNil =>
      case FCons(h, tl) =>
        assert GoodT(h);
        ItemsKeys(h);
        FItemsKeys(tl);
        Map1Facts(h.idx, h.value);
        assert FItems(f)[k] == (Items(h) + FItems(tl))[k];
        if h.idx == k {
          assert FNodeOf(f, k) == h;
          assert Items(h) == Map1(h.idx, h.value) + FItems(h.children);
          FItemsKeys(h.children);
          DisjointNotIn({k}, FIdx(h.children), k);
        } else if k in Idx(h) {
          assert k in FIdx(h.children);
          NodeValue(h.children, k);
          assert FNodeOf(f, k) == FNodeOf(h.children, k);
          assert Items(h) == Map1(h.idx, h.value) + FItems(h.children);
          FItemsKeys(h.children);
          DisjointNotIn({h.idx}, FIdx(h.children), h.idx);
        } else {
          assert k in FIdx(tl);
          NodeValue(tl, k);
        }
  }

  lemma FSnocHead(f: FForest, t: FTree)
    requires f != FNil
    ensures FSnoc(f, t) != FNil && FSnoc(f, t).head == f.head
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if tl == FNil {
        } else {
          FSnocHead(tl, t);
        }
  }

  // A subtree h2 just lost a child: mark it the first time, cut it to the
  // spill list the second time (and report that ITS parent lost a child).
  function React(h2: FTree, rest: FForest, spill: FForest): (FForest, FForest, bool) {
    if h2.mark then
      (rest, FSnoc(spill, FTree(h2.value, h2.idx, false, h2.children)), true)
    else
      (FCons(FTree(h2.value, h2.idx, true, h2.children), rest), spill, false)
  }

  // Within the sibling ring f, the subtree at position i holds index k.
  // Give k the value v (v <= its old value); cut it out of its parent when
  // `force` (extract) or when v orders before the parent's value pv
  // (decrease-key).  Returns the remaining ring, the cut subtrees (deepest
  // first — the order Go splices them into the root list), and whether the
  // tree at position i was itself cut.
  function ProcessChild(f: FForest, i: int, k: int, v: int, pv: int, force: bool): (FForest, FForest, bool)
    decreases f, i
  {
    match f
    case FNil => (FNil, FNil, false)
    case FCons(h, tl) =>
      if i == 0 then
        if h.idx == k then
          if force || v < pv then
            (tl, FCons(FTree(v, k, false, h.children), FNil), true)
          else
            (FCons(FTree(v, k, h.mark, h.children), tl), FNil, false)
        else if k in Idx(h) then
          if ProcessTree(h, k, v, force).2 then
            React(FTree(h.value, h.idx, h.mark, ProcessTree(h, k, v, force).0), tl,
                  ProcessTree(h, k, v, force).1)
          else
            (FCons(FTree(h.value, h.idx, h.mark, ProcessTree(h, k, v, force).0), tl),
             ProcessTree(h, k, v, force).1, false)
        else
          (f, FNil, false)
      else
        (FCons(h, ProcessChild(tl, i - 1, k, v, pv, force).0),
         ProcessChild(tl, i - 1, k, v, pv, force).1,
         ProcessChild(tl, i - 1, k, v, pv, force).2)
  }

  function ProcessTree(t: FTree, k: int, v: int, force: bool): (FForest, FForest, bool)
    decreases t
  {
    if t.idx != k && k in Idx(t) then
      ProcessChild(t.children, FFind(t.children, k), k, v, t.value, force)
    else
      (t.children, FNil, false)
  }

  ghost predicate ProcessOK(f: FForest, i: int, k: int, v: int, pv: int, force: bool)
    requires 0 <= i < FLen(f) && k in Idx(FAt(f, i))
  {
    var (f2, spill, lost) := ProcessChild(f, i, k, v, pv, force);
    var node := NodeOf(FAt(f, i), k);
    FIdx(f2) + FIdx(spill) == FIdx(f) &&
    FSize(f2) + FSize(spill) == FSize(f) &&
    FLen(f2) == FLen(f) - (if lost then 1 else 0) &&
    (lost ==> spill != FNil) && (force ==> spill != FNil) &&
    (spill != FNil ==> spill.FCons? && spill.head == FTree(v, k, false, node.children)) &&
    (GoodF(f) ==> (spill == FNil <==> k in FIdx(f2))) &&
    (forall lo :: lo <= pv && AtLeast(lo, f) && GoodF(f) ==> AtLeast(lo, f2)) &&
    (GoodF(f) ==>
       GoodF(f2) && GoodF(spill) && Unmarked(spill) && FIdx(f2) * FIdx(spill) == {} &&
       FItems(f2) + FItems(spill) == FItems(f)[k := v])
  }

  lemma {:isolate_assertions} ProcessChildCorrect(f: FForest, i: int, k: int, v: int, pv: int, force: bool)
    requires 0 <= i < FLen(f) && k in Idx(FAt(f, i))
    requires v <= NodeOf(FAt(f, i), k).value
    ensures ProcessOK(f, i, k, v, pv, force)
    decreases f, i
  {
    var (f2, spill, lost) := ProcessChild(f, i, k, v, pv, force);
    var node := NodeOf(FAt(f, i), k);
    NodeOfIdx(FAt(f, i), k);
    FLenNonNeg(f);
    assert FItems(FNil) == map[] && FIdx(FNil) == {};
    match f
      case FNil =>
      case FCons(h, tl) =>
        FLenNonNeg(tl);
        assert FItems(f) == Items(h) + FItems(tl) && FIdx(f) == Idx(h) + FIdx(tl);
        if i == 0 {
          assert FAt(f, 0) == h && node == NodeOf(h, k);
          if h.idx == k {
            assert node == h;
            var cut := FTree(v, k, false, h.children);
            var keep := FTree(v, k, h.mark, h.children);
            assert Idx(cut) == Idx(keep) == Idx(h);
            assert Items(cut) == Items(keep) == Map1(k, v) + FItems(h.children);
            assert Items(h) == Map1(k, h.value) + FItems(h.children);
            assert FItems(FCons(cut, FNil)) == Items(cut) && FIdx(FCons(cut, FNil)) == Idx(cut);
            if GoodF(f) {
              assert GoodT(h);
              assert AtLeast(h.value, h.children) && GoodF(h.children);
              AtLeastWeaken(h.value, v, h.children);
              assert GoodT(cut) && GoodT(keep);
              ItemsKeys(h);
              FItemsKeys(tl);
              FItemsKeys(h.children);
              assert k !in FItems(tl).Keys && k !in FItems(h.children).Keys;
              MapUpdateRight(FItems(tl), Items(h), k, v);
              MapUpdateLeft(Map1(k, h.value), FItems(h.children), k, v);
              Map1Facts(k, h.value);
              MapUnionComm(Items(keep), FItems(tl));
              DisjointNotIn(Idx(h), FIdx(tl), k);
              assert k !in FIdx(tl);
              assert spill == FNil <==> k in FIdx(f2);
            }
            if force || v < pv {
              assert ProcessChild(f, i, k, v, pv, force) == (tl, FCons(cut, FNil), true);
            } else {
              assert ProcessChild(f, i, k, v, pv, force) == (FCons(keep, tl), FNil, false);
            }
          } else {
            assert node == FNodeOf(h.children, k);
            FNodeOfAt(h.children, k);
            ProcessTreeCorrect(h, k, v, force);
            var (c2, sp, l) := ProcessTree(h, k, v, force);
            var h2 := FTree(h.value, h.idx, h.mark, c2);
            var hm := FTree(h.value, h.idx, true, c2);
            var hu := FTree(h.value, h.idx, false, c2);
            assert Idx(h2) == Idx(hm) == Idx(hu);
            assert Items(h2) == Items(hm) == Items(hu);
            assert GoodT(hu) <== GoodT(h2);
            assert FItems(FCons(hu, FNil)) == Items(hu) && FIdx(FCons(hu, FNil)) == Idx(hu);
            assert ProcessChild(f, i, k, v, pv, force) ==
                   (if l then React(h2, tl, sp) else (FCons(h2, tl), sp, false));
            if l {
              assert sp.FCons?;
              assert sp.head == FTree(v, k, false, node.children);
              FSnocHead(sp, hu);
              FSnocAppend(sp, hu);
              FAppendIdx(sp, FCons(hu, FNil));
              FAppendItems(sp, FCons(hu, FNil));
              FAppendSize(sp, FCons(hu, FNil));
              FAppendLen(sp, FCons(hu, FNil));
              GoodFAppend(sp, FCons(hu, FNil));
              UnmarkedAppend(sp, FCons(hu, FNil));
              if h.mark {
                assert ProcessChild(f, i, k, v, pv, force) == (tl, FSnoc(sp, hu), true);
              } else {
                assert ProcessChild(f, i, k, v, pv, force) == (FCons(hm, tl), sp, false);
              }
            } else {
              assert ProcessChild(f, i, k, v, pv, force) == (FCons(h2, tl), sp, false);
              assert sp != FNil ==> sp.head == FTree(v, k, false, node.children);
              assert force ==> sp != FNil;
            }
            if GoodF(f) {
              assert GoodT(h);
              assert Idx(h) * FIdx(tl) == {};
              assert FIdx(sp) <= Idx(h);
              ItemsKeys(h);
              ItemsKeys(h2);
              FItemsKeys(tl);
              FItemsKeys(sp);
              DisjointNotIn(Idx(h), FIdx(tl), k);
              assert k !in FIdx(tl);
              assert sp == FNil <==> k in FIdx(c2);
              assert spill == FNil <==> k in FIdx(f2);
              assert Items(h)[k := v] == Items(h2) + FItems(sp);
              assert k in Items(h).Keys && k !in FItems(tl).Keys;
              MapUpdateRight(FItems(tl), Items(h), k, v);
              MapUnionComm(Items(h2), FItems(sp));
              MapUnionComm(FItems(tl), FItems(sp) + Items(hu));
              MapUnionSwap(Items(hm), FItems(tl), FItems(sp));
            }
          }
        } else {
          FAtSkip(f, 1, i);
          FAtIdx(tl, i - 1);
          assert 0 <= i - 1 < FLen(tl);
          assert NodeOf(FAt(tl, i - 1), k) == node;
          ProcessChildCorrect(tl, i - 1, k, v, pv, force);
          var (tl2, sp, l) := ProcessChild(tl, i - 1, k, v, pv, force);
          assert ProcessChild(f, i, k, v, pv, force) == (FCons(h, tl2), sp, l);
          FAppendIdx(tl2, sp);
          FAppendItems(tl2, sp);
          FAppendSize(tl2, sp);
          FAppendLen(tl2, sp);
          GoodFAppend(tl2, sp);
          AtLeastAppend(0, tl2, sp);
          UnmarkedAppend(tl2, sp);
          if GoodF(f) {
            assert Idx(h) * FIdx(tl) == {};
            assert FIdx(sp) <= FIdx(tl);
            ItemsKeys(h);
            FItemsKeys(tl);
            FItemsKeys(tl2);
            FItemsKeys(sp);
            DisjointNotIn(FIdx(tl), Idx(h), k);
            assert k in FItems(tl).Keys && k !in Items(h).Keys;
            assert FItems(f)[k := v] == Items(h) + FItems(tl)[k := v];
            MapUpdateRight(Items(h), FItems(tl), k, v);
            assert FItems(f2) + FItems(spill) == Items(h) + (FItems(tl2) + FItems(sp));
            MapUnionAssoc(Items(h), FItems(tl2), FItems(sp));
          }
        }
  }

  ghost predicate ProcessTreeOK(t: FTree, k: int, v: int, force: bool)
    requires k in Idx(t) && t.idx != k
  {
    var (c2, spill, lost) := ProcessTree(t, k, v, force);
    var h2 := FTree(t.value, t.idx, t.mark, c2);
    var node := NodeOf(t, k);
    Idx(h2) + FIdx(spill) == Idx(t) &&
    Size(h2) + FSize(spill) == Size(t) &&
    (lost ==> spill != FNil) && (force ==> spill != FNil) &&
    (spill != FNil ==> spill.FCons? && spill.head == FTree(v, k, false, node.children)) &&
    (GoodT(t) ==>
       (spill == FNil <==> k in FIdx(c2)) &&
       GoodT(h2) && GoodF(spill) && Unmarked(spill) && Idx(h2) * FIdx(spill) == {} &&
       Items(h2) + FItems(spill) == Items(t)[k := v])
  }

  lemma {:isolate_assertions} ProcessTreeCorrect(t: FTree, k: int, v: int, force: bool)
    requires k in Idx(t) && t.idx != k
    requires v <= NodeOf(t, k).value
    ensures ProcessTreeOK(t, k, v, force)
    decreases t
  {
    assert k in FIdx(t.children);
    FNodeOfAt(t.children, k);
    NodeOfIdx(t, k);
    assert NodeOf(t, k) == NodeOf(FAt(t.children, FFind(t.children, k)), k);
    ProcessChildCorrect(t.children, FFind(t.children, k), k, v, t.value, force);
    var (c2, spill, lost) := ProcessTree(t, k, v, force);
    var h2 := FTree(t.value, t.idx, t.mark, c2);
    var node := NodeOf(t, k);
    assert c2 == ProcessChild(t.children, FFind(t.children, k), k, v, t.value, force).0;
    assert spill == ProcessChild(t.children, FFind(t.children, k), k, v, t.value, force).1;
    assert lost == ProcessChild(t.children, FFind(t.children, k), k, v, t.value, force).2;
    assert Idx(h2) == {t.idx} + FIdx(c2) && Idx(t) == {t.idx} + FIdx(t.children);
    assert Items(h2) == Map1(t.idx, t.value) + FItems(c2);
    assert Items(t) == Map1(t.idx, t.value) + FItems(t.children);
    if GoodT(t) {
      assert AtLeast(t.value, t.children) && GoodF(t.children);
      assert FItems(c2) + FItems(spill) == FItems(t.children)[k := v];
      ItemsKeys(t);
      FItemsKeys(c2);
      FItemsKeys(spill);
      FItemsKeys(t.children);
      Map1Facts(t.idx, t.value);
      MapUpdateRight(Map1(t.idx, t.value), FItems(t.children), k, v);
      MapUnionAssoc(Map1(t.idx, t.value), FItems(c2), FItems(spill));
      assert GoodT(h2) && GoodF(spill) && Unmarked(spill) && Idx(h2) * FIdx(spill) == {};
      assert spill == FNil <==> k in FIdx(c2);
      assert lost ==> spill != FNil;
      assert force ==> spill != FNil;
      assert spill != FNil ==> spill.FCons? && spill.head == FTree(v, k, false, node.children);
      assert Items(h2) + FItems(spill) == Items(t)[k := v];
    }
  }

  // ---- the queue ----------------------------------------------------------

  lemma FSkipCons(f: FForest, p: int)
    requires 0 <= p < FLen(f)
    ensures FSkip(f, p) == FCons(FAt(f, p), FSkip(f, p + 1))
    decreases f, p
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if p > 0 {
          FSkipCons(tl, p - 1);
        }
  }

  // Splitting a good ring at position p yields three pairwise-disjoint good parts.
  lemma GoodFSplit(f: FForest, p: int)
    requires GoodF(f) && 0 <= p < FLen(f)
    ensures GoodF(FTake(f, p)) && GoodT(FAt(f, p)) && GoodF(FSkip(f, p + 1))
    ensures FIdx(FTake(f, p)) * Idx(FAt(f, p)) == {}
    ensures FIdx(FTake(f, p)) * FIdx(FSkip(f, p + 1)) == {}
    ensures Idx(FAt(f, p)) * FIdx(FSkip(f, p + 1)) == {}
    ensures FItems(FTake(f, p)).Keys * Items(FAt(f, p)).Keys == {}
    ensures FItems(FTake(f, p)).Keys * FItems(FSkip(f, p + 1)).Keys == {}
    ensures Items(FAt(f, p)).Keys * FItems(FSkip(f, p + 1)).Keys == {}
    ensures FIdx(FTake(f, p)) + Idx(FAt(f, p)) + FIdx(FSkip(f, p + 1)) == FIdx(f)
    ensures FItems(FTake(f, p)) + (Items(FAt(f, p)) + FItems(FSkip(f, p + 1))) == FItems(f)
    ensures FSize(FTake(f, p)) + Size(FAt(f, p)) + FSize(FSkip(f, p + 1)) == FSize(f)
    ensures FLen(FTake(f, p)) == p && FLen(FSkip(f, p + 1)) == FLen(f) - p - 1
    ensures Unmarked(f) ==>
       Unmarked(FTake(f, p)) && !FAt(f, p).mark && Unmarked(FSkip(f, p + 1))
  {
    var a := FTake(f, p);
    var b := FAt(f, p);
    var c := FSkip(f, p + 1);
    FTakeSkip(f, p);
    FSkipCons(f, p);
    assert f == FAppend(a, FCons(b, c));
    GoodFAppend(a, FCons(b, c));
    UnmarkedAppend(a, FCons(b, c));
    UnmarkedAppend(FCons(b, FNil), c);
    FAppendIdx(a, FCons(b, c));
    FAppendIdx(FCons(b, FNil), c);
    FAppendItems(a, FCons(b, c));
    FAppendItems(FCons(b, FNil), c);
    FAppendSize(a, FCons(b, c));
    FAppendSize(FCons(b, FNil), c);
    FAppendLen(a, FCons(b, c));
    FLenTake(f, p);
    FLenSkip(f, p + 1);
    FItemsKeys(a);
    ItemsKeys(b);
    FItemsKeys(c);
    assert FItems(FCons(b, FNil)) == Items(b);
  }

  // The appended ring starts with g's head.
  lemma FAtAppend(f: FForest, g: FForest)
    requires g != FNil
    ensures FAt(FAppend(f, g), FLen(f)) == g.head
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FAtAppend(tl, g);
  }

  lemma FAtZero(f: FForest)
    requires f != FNil
    ensures FAt(f, 0) == f.head
    decreases f
  {
  }

  // The children of a tree (named for use in specifications).
  function c2Of(t: FTree): FForest {
    t.children
  }

  lemma FSizePos(f: FForest)
    ensures 0 <= FLen(f) && 0 <= FSize(f) && (f == FNil || 1 <= FSize(f))
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        FSizePos(tl);
        SizePos(h);
  }

  // X + (U + T) == U + (X + T) for pairwise disjoint maps.
  lemma MapHeadRotate(x: map<int, int>, u: map<int, int>, t: map<int, int>)
    requires x.Keys * u.Keys == {} && x.Keys * t.Keys == {} && u.Keys * t.Keys == {}
    ensures x + (u + t) == u + (x + t)
  {
    MapUnionComm(x, u + t);
    MapUnionSwap(u, x, t);
    MapUnionAssoc(u, x, t);
  }

  // Map union is congruent in its right operand.
  lemma MapUnionCong(a: map<int, int>, b1: map<int, int>, b2: map<int, int>)
    requires b1 == b2 && a.Keys * b1.Keys == {}
    ensures a + b1 == a + b2
  {
    assert b1.Keys == b2.Keys;
    assert (a + b1).Keys == a.Keys + b1.Keys;
    assert (a + b2).Keys == a.Keys + b2.Keys;
    forall kk | kk in a.Keys + b1.Keys
      ensures (a + b1)[kk] == (a + b2)[kk]
    {
      if kk in b1.Keys {
        DisjointNotIn(b1.Keys, a.Keys, kk);
      }
      MapUnionValue(a, b1, kk);
      MapUnionValue(a, b2, kk);
    }
  }

  // (A + (B + C)) + D == A + ((B + D) + C) for pairwise disjoint maps.
  lemma MapMiddleSwap(a: map<int, int>, b: map<int, int>, c: map<int, int>, d: map<int, int>)
    requires a.Keys * b.Keys == {} && a.Keys * c.Keys == {} && a.Keys * d.Keys == {}
    requires b.Keys * c.Keys == {} && b.Keys * d.Keys == {} && c.Keys * d.Keys == {}
    ensures (a + (b + c)) + d == a + ((b + d) + c)
  {
    MapUnionAssoc(a, b + c, d);
    MapUnionSwap(b, c, d);
  }

  // The value of a key owned by the middle operand of a disjoint union.
  lemma MapMiddleValue(a: map<int, int>, b: map<int, int>, c: map<int, int>, kk: int)
    requires kk in b.Keys && kk !in a.Keys && kk !in c.Keys
    ensures (a + (b + c))[kk] == b[kk]
  {
    assert (b + c)[kk] == b[kk];
  }

  // Re-joining the three parts of a split with the middle tree replaced.
  lemma GoodFJoin(f: FForest, p: int, b2: FTree)
    requires GoodF(f) && 0 <= p < FLen(f)
    requires GoodT(b2) && !b2.mark
    requires FIdx(FTake(f, p)) * Idx(b2) == {} && FIdx(FSkip(f, p + 1)) * Idx(b2) == {}
    ensures var g := FUpdateAt(f, p, b2);
            GoodF(g) && (Unmarked(f) ==> Unmarked(g)) &&
            FIdx(g) == (FIdx(f) - Idx(FAt(f, p))) + Idx(b2) &&
            FItems(g) == FItems(FTake(f, p)) + (Items(b2) + FItems(FSkip(f, p + 1))) &&
            FSize(g) == FSize(f) - Size(FAt(f, p)) + Size(b2) && FLen(g) == FLen(f) &&
            g.head == (if p == 0 then b2 else f.head) && FAt(g, p) == b2
  {
    GoodFSplit(f, p);
    FUpdateAtSplit(f, p, b2);
    var a := FTake(f, p);
    var c := FSkip(f, p + 1);
    var g := FUpdateAt(f, p, b2);
    assert g == FAppend(a, FCons(b2, c));
    GoodFAppend(a, FCons(b2, c));
    UnmarkedAppend(a, FCons(b2, c));
    UnmarkedAppend(FCons(b2, FNil), c);
    FAppendIdx(a, FCons(b2, c));
    FAppendItems(a, FCons(b2, c));
    FAppendSize(a, FCons(b2, c));
    FAppendLen(a, FCons(b2, c));
    FItemsKeys(a);
    ItemsKeys(b2);
    FItemsKeys(c);
    assert FItems(FCons(b2, FNil)) == Items(b2);
    if p == 0 {
      assert a == FNil;
    } else {
      FLenTake(f, p);
      assert a != FNil;
    }
    FLenTake(f, p);
    FAtAppend(a, FCons(b2, c));
  }

  lemma MapUpdateMiddle(a: map<int, int>, b: map<int, int>, c: map<int, int>, k: int, v: int)
    requires k in b.Keys && k !in a.Keys && k !in c.Keys
    requires a.Keys * b.Keys == {} && a.Keys * c.Keys == {} && b.Keys * c.Keys == {}
    ensures (a + (b + c))[k := v] == a + (b[k := v] + c)
  {
    MapUpdateRight(a, b + c, k, v);
    MapUpdateLeft(b, c, k, v);
  }

  // Adding a fresh key is a map update.
  lemma MapUnionIsUpdate(m: map<int, int>, k: int, v: int)
    requires k !in m.Keys
    ensures m + Map1(k, v) == m[k := v]
  {
    Map1Facts(k, v);
    assert (m + Map1(k, v)).Keys == m.Keys + {k};
    assert m[k := v].Keys == m.Keys + {k};
    forall kk | kk in m.Keys + {k}
      ensures (m + Map1(k, v))[kk] == m[k := v][kk]
    {
      if kk != k {
        assert kk !in Map1(k, v).Keys;
      }
    }
  }

  lemma FAppendNilRight(f: FForest)
    ensures FAppend(f, FNil) == f
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FAppendNilRight(tl);
  }

  // Rotating a ring (new pointer target at position p) keeps its content.
  lemma FRotateFacts(f: FForest, p: int)
    requires GoodF(f) && 0 <= p < FLen(f)
    ensures var r := FAppend(FSkip(f, p), FTake(f, p));
            FIdx(r) == FIdx(f) && FItems(r) == FItems(f) && FSize(r) == FSize(f) &&
            FLen(r) == FLen(f) && r.head == FAt(f, p) &&
            GoodF(r) && (Unmarked(f) <==> Unmarked(r))
  {
    FTakeSkip(f, p);
    FSkipCons(f, p);
    var a := FTake(f, p);
    var c := FSkip(f, p);
    assert f == FAppend(a, c);
    GoodFAppend(a, c);
    FAppendIdx(a, c);
    FAppendItems(a, c);
    var r := FAppend(c, a);
    FAppendIdx(c, a);
    FAppendItems(c, a);
    FAppendSize(c, a);
    FAppendLen(c, a);
    GoodFAppend(c, a);
    UnmarkedAppend(c, a);
    UnmarkedAppend(a, c);
    FItemsKeys(c);
    FItemsKeys(a);
    if a == FNil {
      FAppendNilRight(c);
    } else {
      MapUnionComm(FItems(c), FItems(a));
    }
    assert r.head == FAt(f, p);
    FAppendLen(a, c);
    FAppendSize(a, c);
    assert FLen(f) == FLen(a) + FLen(c) && FSize(f) == FSize(a) + FSize(c);
    assert FItems(f) == FItems(a) + FItems(c) && FIdx(f) == FIdx(a) + FIdx(c);
    assert FIdx(r) == FIdx(f) && FItems(r) == FItems(f) && FSize(r) == FSize(f) && FLen(r) == FLen(f);
  }

  // A rebuilt ring keeps the minimum at its head when every value is
  // unchanged except k's, and the head is either the old head (with a value
  // not above v) or a tree holding v (with v not above the old head value).
  lemma HeadMinRebuild(oldRing: FForest, newRing: FForest, k: int, v: int)
    requires oldRing != FNil && newRing != FNil && HeadMin(oldRing)
    requires FItems(newRing).Keys == FItems(oldRing).Keys
    requires forall kk :: kk in FItems(oldRing).Keys && kk != k ==>
              FItems(newRing)[kk] == FItems(oldRing)[kk]
    requires k in FItems(oldRing).Keys && FItems(newRing)[k] == v
    requires (newRing.head.value == oldRing.head.value && oldRing.head.value <= v) ||
             (newRing.head.value == v && v <= oldRing.head.value)
    ensures HeadMin(newRing)
  {
    FItemsKeys(newRing);
    forall kk | kk in FItems(newRing).Keys
      ensures newRing.head.value <= FItems(newRing)[kk]
    {
      if kk != k {
        assert oldRing.head.value <= FItems(oldRing)[kk];
      }
    }
  }

  // The map without key k.
  function MapWithout(m: map<int, int>, k: int): map<int, int> {
    map i | i in m.Keys && i != k :: m[i]
  }

  lemma MapWithoutFacts(m: map<int, int>, k: int)
    ensures MapWithout(m, k).Keys == m.Keys - {k}
    ensures forall kk :: kk in m.Keys && kk != k ==>
              kk in MapWithout(m, k).Keys && MapWithout(m, k)[kk] == m[kk]
  {
  }

  lemma MapWithoutFreshUpdate(m: map<int, int>, k: int, v: int)
    requires k !in m.Keys
    ensures MapWithout(m[k := v], k) == m
  {
    MapWithoutFacts(m[k := v], k);
    assert m[k := v].Keys == m.Keys + {k};
    assert (m.Keys + {k}) - {k} == m.Keys;
    forall kk | kk in m.Keys
      ensures m[k := v][kk] == m[kk]
    {
    }
  }

  lemma MapRemoveHead(k: int, v: int, rest: map<int, int>)
    requires k !in rest.Keys
    ensures MapWithout(Map1(k, v) + rest, k) == rest
  {
    MapUnionIsUpdate(rest, k, v);
    MapWithoutFreshUpdate(rest, k, v);
  }

  // MapWithout(A + (B + C), k) == A + (MapWithout(B, k) + C) when only B holds k.
  lemma MapRemoveMiddle(a: map<int, int>, b: map<int, int>, c: map<int, int>, k: int)
    requires k in b.Keys && k !in a.Keys && k !in c.Keys
    requires a.Keys * b.Keys == {} && a.Keys * c.Keys == {} && b.Keys * c.Keys == {}
    ensures MapWithout(a + (b + c), k) == a + (MapWithout(b, k) + c)
  {
    MapWithoutFacts(a + (b + c), k);
    MapWithoutFacts(b, k);
    assert (a + (b + c)).Keys == a.Keys + b.Keys + c.Keys;
    assert MapWithout(b, k).Keys == b.Keys - {k};
    assert (a + (MapWithout(b, k) + c)).Keys == a.Keys + (b.Keys - {k}) + c.Keys;
    forall kk | kk in a.Keys + b.Keys + c.Keys
      ensures kk != k ==> MapWithout(a + (b + c), k)[kk] == (a + (MapWithout(b, k) + c))[kk]
    {
      if kk != k {
        assert (b + c).Keys == b.Keys + c.Keys;
        assert (MapWithout(b, k) + c).Keys == (b.Keys - {k}) + c.Keys;
        if kk in a.Keys {
          DisjointNotIn(a.Keys, b.Keys, kk);
          DisjointNotIn(a.Keys, c.Keys, kk);
          DisjointNotIn(a.Keys, b.Keys - {k}, kk);
        }
        MapUnionValue(a, b + c, kk);
        MapUnionValue(a, MapWithout(b, k) + c, kk);
        if kk in b.Keys {
          MapMiddleValue(a, MapWithout(b, k), c, kk);
          MapMiddleValue(a, b, c, kk);
        } else if kk in c.Keys {
          MapUnionValue(MapWithout(b, k), c, kk);
          MapUnionValue(b, c, kk);
        }
      }
    }
  }

  // The value of a disjoint union at an owned key.
  lemma MapUnionValue(a: map<int, int>, b: map<int, int>, kk: int)
    requires kk in a.Keys + b.Keys
    requires kk !in a.Keys || kk !in b.Keys
    ensures kk in (a + b).Keys && (a + b)[kk] == (if kk in b.Keys then b[kk] else a[kk])
  {
  }

  // ---- consolidation helpers ---------------------------------------------

  // Is t one of the trees of the ring?
  ghost predicate InRing(t: FTree, f: FForest)
    decreases f
  {
    match f
      case FNil => false
      case FCons(h, tl) => h == t || InRing(t, tl)
  }

  // Remove the (first) tree equal to t from the ring.
  function FRemoveTree(f: FForest, t: FTree): FForest
    decreases f
  {
    match f
    case FNil => FNil
    case FCons(h, tl) => if h == t then tl else FCons(h, FRemoveTree(tl, t))
  }

  lemma InRingIdx(f: FForest, t: FTree)
    ensures InRing(t, f) ==> Idx(t) <= FIdx(f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if h != t {
          InRingIdx(tl, t);
        }
  }

  lemma FRemoveTreeFacts(f: FForest, t: FTree)
    requires GoodF(f) && InRing(t, f)
    ensures var g := FRemoveTree(f, t);
            GoodT(t) && GoodF(g) && (Unmarked(f) ==> Unmarked(g)) &&
            FIdx(g) + Idx(t) == FIdx(f) && FIdx(g) * Idx(t) == {} &&
            FItems(g).Keys * Items(t).Keys == {} &&
            FItems(g) + Items(t) == FItems(f) && FSize(g) + Size(t) == FSize(f) &&
            FLen(g) == FLen(f) - 1
    decreases f
  {
    InRingIdx(f, t);
    ItemsKeys(t);
    FLenNonNeg(f);
    match f
      case FNil =>
      case FCons(h, tl) =>
        FItemsKeys(tl);
        ItemsKeys(h);
        if h == t {
          var g := tl;
          GoodFAppend(FCons(h, FNil), g);
          UnmarkedAppend(FCons(h, FNil), g);
          FAppendIdx(FCons(h, FNil), g);
          FAppendItems(FCons(h, FNil), g);
          FAppendSize(FCons(h, FNil), g);
          FAppendLen(FCons(h, FNil), g);
          MapUnionComm(FItems(g), Items(h));
          assert FItems(FCons(h, FNil)) == Items(h) && FIdx(FCons(h, FNil)) == Idx(h);
          assert FIdx(g) * Idx(t) == {};
        } else {
          FRemoveTreeFacts(tl, t);
          var g := FCons(h, FRemoveTree(tl, t));
          GoodFAppend(FCons(h, FNil), FRemoveTree(tl, t));
          UnmarkedAppend(FCons(h, FNil), FRemoveTree(tl, t));
          FAppendIdx(FCons(h, FNil), FRemoveTree(tl, t));
          FAppendItems(FCons(h, FNil), FRemoveTree(tl, t));
          FAppendSize(FCons(h, FNil), FRemoveTree(tl, t));
          FAppendLen(FCons(h, FNil), FRemoveTree(tl, t));
          assert FItems(FCons(h, FNil)) == Items(h) && FIdx(FCons(h, FNil)) == Idx(h);
          FItemsKeys(FRemoveTree(tl, t));
          assert Idx(t) <= FIdx(tl);
          assert FIdx(g) * Idx(t) == {};
        }
  }

  // fib_heap.go:link — child becomes parent's newest child; marks cleared.
  function LinkTrees(parent: FTree, child: FTree): FTree {
    FTree(parent.value, parent.idx, false,
          FSnoc(parent.children, FTree(child.value, child.idx, false, child.children)))
  }

  lemma LinkCorrect(parent: FTree, child: FTree)
    requires GoodT(parent) && GoodT(child) && parent.value <= child.value
    requires Idx(parent) * Idx(child) == {}
    ensures var z := LinkTrees(parent, child);
            GoodT(z) && !z.mark && Deg(z) == Deg(parent) + 1 &&
            Idx(z) == Idx(parent) + Idx(child) &&
            Items(z) == Items(parent) + Items(child) &&
            Size(z) == Size(parent) + Size(child)
  {
    var cb := FTree(child.value, child.idx, false, child.children);
    var cs := FSnoc(parent.children, cb);
    var z := LinkTrees(parent, child);
    assert z == FTree(parent.value, parent.idx, false, cs);
    assert GoodT(cb) <== GoodT(child);
    assert Idx(cb) == Idx(child) && Items(cb) == Items(child) && Size(cb) == Size(child);
    assert GoodT(parent) && AtLeast(parent.value, parent.children);
    FSnocAppend(parent.children, cb);
    FAppendIdx(parent.children, FCons(cb, FNil));
    FAppendItems(parent.children, FCons(cb, FNil));
    FAppendSize(parent.children, FCons(cb, FNil));
    FAppendLen(parent.children, FCons(cb, FNil));
    GoodFAppend(parent.children, FCons(cb, FNil));
    AtLeastAppend(parent.value, parent.children, FCons(cb, FNil));
    FLenNonNeg(parent.children);
    assert FIdx(FCons(cb, FNil)) == Idx(cb) && FItems(FCons(cb, FNil)) == Items(cb);
    assert FLen(FCons(cb, FNil)) == 1 && FSize(FCons(cb, FNil)) == Size(cb);
    ItemsKeys(parent);
    ItemsKeys(cb);
    FItemsKeys(parent.children);
    Map1Facts(parent.idx, parent.value);
    MapUnionAssoc(Map1(parent.idx, parent.value), FItems(parent.children), Items(cb));
    assert Items(parent) == Map1(parent.idx, parent.value) + FItems(parent.children);
    assert Idx(parent) == {parent.idx} + FIdx(parent.children);
  }

  lemma InRingSnoc(f: FForest, t: FTree, u: FTree)
    requires InRing(t, f)
    ensures InRing(t, FSnoc(f, u))
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if h != t {
          InRingSnoc(tl, t, u);
        }
  }

  lemma InRingSnocSelf(f: FForest, t: FTree)
    ensures InRing(t, FSnoc(f, t))
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if h != t {
          InRingSnocSelf(tl, t);
        }
  }

  lemma InRingRemoveTree(f: FForest, t: FTree, u: FTree)
    requires InRing(t, f) && InRing(u, f) && t != u
    ensures InRing(t, FRemoveTree(f, u))
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if h != u {
          assert InRing(u, tl);
          if h != t {
            InRingRemoveTree(tl, t, u);
          }
        }
  }

  lemma InRingSnocElim(f: FForest, t: FTree, u: FTree)
    requires InRing(t, FSnoc(f, u))
    ensures InRing(t, f) || t == u
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if h != t {
          InRingSnocElim(tl, t, u);
        }
  }

  lemma InRingRemoveSubset(f: FForest, t: FTree, u: FTree)
    requires InRing(t, FRemoveTree(f, u))
    ensures InRing(t, f)
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if h != u {
          if h != t {
            InRingRemoveSubset(tl, t, u);
          }
        }
  }

  lemma InRingHead(f: FForest)
    requires f != FNil
    ensures InRing(f.head, f)
    decreases f
  {
  }

  // Looking up the pointer target's index yields the pointer target.
  lemma FNodeOfHead(f: FForest)
    requires f != FNil
    ensures FNodeOf(f, f.head.idx) == f.head
    decreases f
  {
  }

  lemma FSizeZero(f: FForest)
    ensures FSize(f) == 0 <==> f == FNil
    decreases f
  {
    FSizePos(f);
  }

  lemma FLenZero(f: FForest)
    ensures FLen(f) == 0 <==> f == FNil
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FLenNonNeg(tl);
  }

  // One 2^degree slot per root: what consolidate leaves behind.
  function FDegrees(f: FForest): set<int>
    decreases f
  {
    match f
    case FNil => {}
    case FCons(h, tl) => {Deg(h)} + FDegrees(tl)
  }

  ghost predicate DistinctDegrees(f: FForest) {
    |FDegrees(f)| == FLen(f)
  }

  lemma FDegreesAppend(a: FForest, b: FForest)
    ensures FDegrees(FAppend(a, b)) == FDegrees(a) + FDegrees(b)
    decreases a
  {
    match a
      case FNil =>
      case FCons(h, tl) => FDegreesAppend(tl, b);
  }

  lemma FDegreesInsert(f: FForest, x: FTree)
    ensures FDegrees(FInsert(f, x)) == FDegrees(f) + {Deg(x)} && FLen(FInsert(f, x)) == FLen(f) + 1
  {
    FSnocAppend(f, x);
    FDegreesAppend(f, FCons(x, FNil));
    FAppendLen(f, FCons(x, FNil));
  }

  lemma DistinctDegreesInsert(f: FForest, x: FTree)
    requires DistinctDegrees(f) && Deg(x) !in FDegrees(f)
    ensures DistinctDegrees(FInsert(f, x))
  {
    FDegreesInsert(f, x);
    FLenNonNeg(f);
  }

  lemma MapUpdateSame(m: map<int, int>, k: int)
    requires k in m.Keys
    ensures m[k := m[k]] == m
  {
  }

  lemma MapEmptyLeft(m: map<int, int>)
    ensures map[] + m == m
  {
    assert (map[] + m).Keys == m.Keys;
    forall kk | kk in m.Keys
      ensures (map[] + m)[kk] == m[kk]
    {
    }
  }

  lemma MapWithoutUpdateBack(m: map<int, int>, k: int, v: int)
    requires k in m.Keys
    ensures MapWithout(m, k)[k := v] == m[k := v]
  {
    MapWithoutFacts(m, k);
    assert MapWithout(m, k)[k := v].Keys == (m.Keys - {k}) + {k};
    assert m[k := v].Keys == m.Keys;
    assert (m.Keys - {k}) + {k} == m.Keys;
    forall kk | kk in m.Keys
      ensures MapWithout(m, k)[k := v][kk] == m[k := v][kk]
    {
      if kk != k {
        assert kk in MapWithout(m, k).Keys;
      }
    }
  }

  lemma FAtAppendLeft(f: FForest, g: FForest, j: int)
    requires 0 <= j < FLen(f)
    ensures FAt(FAppend(f, g), j) == FAt(f, j)
    decreases f, j
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if j > 0 {
          FAtAppendLeft(tl, g, j - 1);
        }
  }

  // (A + (B + C) + (M + T)) + X == A + ((B + ((M + X) + T)) + C), pairwise disjoint.
  lemma ExtractItems(a: map<int, int>, b: map<int, int>, c: map<int, int>, m: map<int, int>, x: map<int, int>, t: map<int, int>)
    requires a.Keys * b.Keys == {} && a.Keys * c.Keys == {} && a.Keys * m.Keys == {}
    requires a.Keys * x.Keys == {} && a.Keys * t.Keys == {}
    requires b.Keys * c.Keys == {} && b.Keys * m.Keys == {} && b.Keys * x.Keys == {} && b.Keys * t.Keys == {}
    requires c.Keys * m.Keys == {} && c.Keys * x.Keys == {} && c.Keys * t.Keys == {}
    requires m.Keys * x.Keys == {} && m.Keys * t.Keys == {} && x.Keys * t.Keys == {}
    ensures (a + (b + c) + (m + t)) + x == a + ((b + ((m + x) + t)) + c)
  {
    MapUnionAssoc(m, t, x);
    MapUnionComm(t, x);
    MapUnionCong(m, t + x, x + t);
    MapUnionAssoc(m, x, t);
    assert (m + t) + x == (m + x) + t;
    MapUnionAssoc(a + (b + c), m + t, x);
    MapUnionCong(a + (b + c), (m + t) + x, (m + x) + t);
    MapUnionAssoc(a, b + c, (m + x) + t);
    MapUnionSwap(b, c, (m + x) + t);
    assert (a + (b + c) + (m + t)) + x == a + ((b + ((m + x) + t)) + c);
  }

  // A freshly built single node.
  lemma BareFacts(k: int, v: int)
    ensures var bare := FTree(v, k, false, FNil);
            GoodT(bare) && !bare.mark && Idx(bare) == {k} && Items(bare) == Map1(k, v) && Size(bare) == 1
  {
  }

  // Extending a prefix by its next root.
  lemma FTakeNext(f: FForest, p: int)
    requires 0 <= p < FLen(f)
    ensures FTake(f, p + 1) == FAppend(FTake(f, p), FCons(FAt(f, p), FNil))
    decreases f, p
  {
    match f
      case FNil =>
      case FCons(h, tl) =>
        if p > 0 {
          FTakeNext(tl, p - 1);
        }
  }

  // The whole ring is its own prefix.
  lemma FTakeAll(f: FForest)
    ensures FTake(f, FLen(f)) == f
    decreases f
  {
    match f
      case FNil =>
      case FCons(h, tl) => FTakeAll(tl);
  }

  // A prefix of a good ring shares no index with the root that follows it.
  lemma PrefixDisjointHead(f: FForest, p: int)
    requires GoodF(f) && 0 <= p < FLen(f)
    ensures FIdx(FTake(f, p)) * Idx(FAt(f, p)) == {}
  {
    GoodFSplit(f, p);
    FSkipCons(f, p);
    assert FIdx(FSkip(f, p)) == Idx(FAt(f, p)) + FIdx(FSkip(f, p + 1));
  }

  // Content of a one-element extension, in the order PlaceRoot reports it.
  lemma FIdxSnoc(f: FForest, t: FTree)
    ensures FIdx(FAppend(f, FCons(t, FNil))) == FIdx(f) + Idx(t)
  {
    FAppendIdx(f, FCons(t, FNil));
  }

  lemma FItemsSnoc(f: FForest, t: FTree)
    ensures FItems(FAppend(f, FCons(t, FNil))) == FItems(f) + Items(t)
  {
    FAppendItems(f, FCons(t, FNil));
    ItemsKeys(t);
    MapUnionComm(Items(t), map[]);
    MapEmptyLeft(Items(t));
  }

  lemma FSizeSnoc(f: FForest, t: FTree)
    ensures FSize(FAppend(f, FCons(t, FNil))) == FSize(f) + Size(t)
  {
    FAppendSize(f, FCons(t, FNil));
    FLenNonNeg(f);
  }

  // The degree table invariant: one unmarked, heap-ordered tree per degree,
  // pairwise disjoint, and mirrored exactly by the ghost forest `placed`.
  ghost predicate TableInv(table: map<int, FTree>, placed: FForest, top: int) {
    0 <= top && GoodF(placed) && Unmarked(placed) &&
    (forall d :: d in table.Keys ==>
       0 <= d <= top && GoodT(table[d]) && !table[d].mark && Deg(table[d]) == d) &&
    (forall d1, d2 :: d1 in table.Keys && d2 in table.Keys && d1 != d2 ==>
       Idx(table[d1]) * Idx(table[d2]) == {}) &&
    (forall d :: d in table.Keys ==> InRing(table[d], placed)) &&
    (forall t :: InRing(t, placed) ==> Deg(t) in table.Keys && table[Deg(t)] == t)
  }

  // Taking one entry out of the table (to link it) keeps the invariant.
  lemma {:isolate_assertions} RemoveEntryFacts(table: map<int, FTree>, placed: FForest, top: int, e: int)
    requires TableInv(table, placed, top) && e in table.Keys
    ensures var t := table[e]; var table2 := table - {e}; var placed2 := FRemoveTree(placed, t);
            (forall e2 :: e2 in table2.Keys ==> InRing(table2[e2], placed2)) &&
            (forall t2 :: InRing(t2, placed2) ==> Deg(t2) in table2.Keys && table2[Deg(t2)] == t2) &&
            GoodF(placed2) && Unmarked(placed2) && FIdx(placed2) * Idx(t) == {} &&
            FIdx(placed2) + Idx(t) == FIdx(placed) &&
            FItems(placed2) + Items(t) == FItems(placed) &&
            FSize(placed2) + Size(t) == FSize(placed) && table2.Keys == table.Keys - {e}
  {
    var t := table[e];
    var table2 := table - {e};
    var placed2 := FRemoveTree(placed, t);
    InRingIdx(placed, t);
    FRemoveTreeFacts(placed, t);
    FItemsKeys(placed2);
    forall e2 | e2 in table2.Keys
      ensures InRing(table2[e2], placed2)
    {
      assert e2 != e && table2[e2] == table[e2];
      InRingRemoveTree(placed, table[e2], t);
      assert table[e2] != t;
    }
    forall t2 | InRing(t2, placed2)
      ensures Deg(t2) in table2.Keys && table2[Deg(t2)] == t2
    {
      InRingRemoveSubset(placed, t2, t);
      InRingIdx(placed2, t2);
      assert Idx(t) != {};
      assert t2 != t;
      assert Deg(t2) != e;
    }
  }

  // Filing a tree under a free degree keeps the invariant.
  lemma {:isolate_assertions} FileEntryFacts(table: map<int, FTree>, placed: FForest, top: int, r: FTree, d: int)
    requires TableInv(table, placed, top) && d !in table.Keys
    requires GoodT(r) && !r.mark && Deg(r) == d && 0 <= d && FIdx(placed) * Idx(r) == {}
    ensures var table2 := table[d := r]; var placed2 := FSnoc(placed, r);
            TableInv(table2, placed2, if d > top then d else top) &&
            FIdx(placed2) == FIdx(placed) + Idx(r) &&
            FItems(placed2) == FItems(placed) + Items(r) &&
            FSize(placed2) == FSize(placed) + Size(r)
  {
    var table2 := table[d := r];
    var placed2 := FSnoc(placed, r);
    var top2 := if d > top then d else top;
    FSnocAppend(placed, r);
    FAppendIdx(placed, FCons(r, FNil));
    FAppendItems(placed, FCons(r, FNil));
    FAppendSize(placed, FCons(r, FNil));
    GoodFAppend(placed, FCons(r, FNil));
    UnmarkedAppend(placed, FCons(r, FNil));
    ItemsKeys(r);
    FItemsKeys(placed);
    FItemsKeys(placed2);
    assert FIdx(FCons(r, FNil)) == Idx(r) && FItems(FCons(r, FNil)) == Items(r);
    forall e | e in table2.Keys
      ensures InRing(table2[e], placed2)
    {
      if e != d {
        assert table2[e] == table[e];
        assert InRing(table[e], placed);
        InRingSnoc(placed, table[e], r);
        assert placed2 == FSnoc(placed, r);
      } else {
        assert table2[e] == r;
        InRingSnocSelf(placed, r);
      }
    }
    forall t | InRing(t, placed2)
      ensures Deg(t) in table2.Keys && table2[Deg(t)] == t
    {
      InRingSnocElim(placed, t, r);
      if t != r {
        assert Deg(t) != d;
        assert table2[Deg(t)] == table[Deg(t)];
      } else {
        assert Deg(t) == d;
      }
    }
    forall e | e in table2.Keys
      ensures e != d ==> Idx(table2[d]) * Idx(table2[e]) == {}
    {
      if e != d {
        InRingIdx(placed, table2[e]);
      }
    }
  }

  // fib_heap.go:consolidate for ONE root — link it with the same-degree table
  // entry until its degree is free (the smaller value becomes the parent; the
  // incoming root stays the parent on a tie), then file it.
  method {:vcs_split_on_every_assert} {:time_limit 60} PlaceRoot(table: map<int, FTree>, ghost placed: FForest, top: int, rStart: FTree)
    returns (table2: map<int, FTree>, ghost placed2: FForest, top2: int)
    requires TableInv(table, placed, top) && GoodT(rStart) && !rStart.mark
    requires FIdx(placed) * Idx(rStart) == {}
    ensures TableInv(table2, placed2, top2) && top <= top2
    ensures FIdx(placed2) == FIdx(placed) + Idx(rStart)
    ensures FItems(placed2) == FItems(placed) + Items(rStart)
    ensures FSize(placed2) == FSize(placed) + Size(rStart)
  {
    table2 := table;
    placed2 := placed;
    top2 := top;
    var r := rStart;
    var d := Deg(rStart);
    FItemsKeys(placed);
    ItemsKeys(rStart);
    FLenNonNeg(rStart.children);
    while d in table2.Keys
      invariant TableInv(table2, placed2, top2)
      invariant 0 <= d && GoodT(r) && !r.mark && Deg(r) == d
      invariant FIdx(placed2) + Idx(r) == FIdx(placed) + Idx(rStart)
      invariant FItems(placed2) + Items(r) == FItems(placed) + Items(rStart)
      invariant FSize(placed2) + Size(r) == FSize(placed) + Size(rStart)
      invariant FIdx(placed2) * Idx(r) == {}
      decreases |table2.Keys|
    {
      var other := table2[d];
      ghost var placedOld := placed2;
      RemoveEntryFacts(table2, placed2, top2, d);
      assert FIdx(FRemoveTree(placedOld, other)) + Idx(other) == FIdx(placedOld);
      assert FIdx(FRemoveTree(placedOld, other)) * Idx(other) == {};
      placed2 := FRemoveTree(placed2, other);
      var parent := r;
      var child := other;
      if other.value < r.value {
        parent := other;
        child := r;
      }
      assert Idx(parent) + Idx(child) == Idx(r) + Idx(other);
      assert Idx(parent) * Idx(child) == {};
      LinkCorrect(parent, child);
      FItemsKeys(placed2);
      ItemsKeys(parent);
      ItemsKeys(child);
      var rNew := LinkTrees(parent, child);
      assert GoodT(rNew) && !rNew.mark && Deg(rNew) == Deg(parent) + 1;
      assert Idx(rNew) == Idx(parent) + Idx(child);
      assert Items(rNew) == Items(parent) + Items(child) && Size(rNew) == Size(parent) + Size(child);
      assert FIdx(placed2) + Idx(rNew) == FIdx(placed) + Idx(rStart);
      assert FSize(placed2) + Size(rNew) == FSize(placed) + Size(rStart);
      assert FIdx(placed2) * Idx(rNew) == {};
      assert FItems(placed2).Keys * Items(r).Keys == {};
      assert FItems(placed2).Keys * Items(other).Keys == {};
      assert Items(r).Keys * Items(other).Keys == {};
      if parent == r {
        MapUnionSwap(FItems(placed2), Items(r), Items(other));
        MapUnionAssoc(FItems(placed2), Items(r), Items(other));
      } else {
        MapUnionAssoc(FItems(placed2), Items(other), Items(r));
      }
      assert FItems(placed2) + Items(parent) + Items(child) == FItems(placedOld) + Items(r);
      assert FItems(placed2) + Items(rNew) == FItems(placed) + Items(rStart);
      r := rNew;
      table2 := table2 - {d};
      d := d + 1;
    }
    assert d !in table2.Keys;
    FileEntryFacts(table2, placed2, top2, r, d);
    table2 := table2[d := r];
    if d > top2 {
      top2 := d;
    }
    placed2 := FSnoc(placed2, r);
  }

  // Phase 1 of fib_heap.go:consolidate: file every root of the ring, in ring
  // order from the provisional minimum.
  // Phase 1 of fib_heap.go:consolidate: file every root of the ring, in ring
  // order from the provisional minimum.
  //
  // The loop invariant states `placed` as EQUAL to the prefix of the first i
  // roots (`FTake(r0, i)`), not as a partition equation over index unions.
  // A partition invariant (FIdx(placed) + FIdx(FSkip(r0, i)) == FIdx(r0), and
  // likewise for items, sizes and disjointness) needs a union to be
  // rearranged at every back edge, and that rearrangement set off quantifier
  // instantiation in a context carrying TableInv: three of those checks took
  // 22-27s each and crossed the 30s limit whenever the host was busy.  With a
  // single equality the back edge is congruence plus one lemma call.
  method {:isolate_assertions} LinkPhase(r0: FForest)
    returns (table: map<int, FTree>, ghost placed: FForest, top: int)
    requires GoodF(r0) && Unmarked(r0)
    ensures TableInv(table, placed, top)
    ensures FIdx(placed) == FIdx(r0) && FItems(placed) == FItems(r0) && FSize(placed) == FSize(r0)
  {
    table := map[];
    placed := FNil;
    top := 0;
    var i := 0;
    FLenNonNeg(r0);
    while i < FLen(r0)
      invariant 0 <= i <= FLen(r0)
      invariant TableInv(table, placed, top)
      invariant FIdx(placed) == FIdx(FTake(r0, i))
      invariant FItems(placed) == FItems(FTake(r0, i))
      invariant FSize(placed) == FSize(FTake(r0, i))
      decreases FLen(r0) - i
    {
      FLenNonNeg(r0);
      var r := FAt(r0, i);
      GoodFSplit(r0, i);
      PrefixDisjointHead(r0, i);
      ghost var pre := FTake(r0, i);
      assert FIdx(placed) * Idx(r) == {};
      table, placed, top := PlaceRoot(table, placed, top, r);
      FTakeNext(r0, i);
      FIdxSnoc(pre, r);
      FItemsSnoc(pre, r);
      FSizeSnoc(pre, r);
      i := i + 1;
    }
    FTakeAll(r0);
  }

  // Moving one tree from one forest to another (disjoint from both) keeps
  // the joined item map.
  lemma MoveItems(ringA: FForest, placedA: FForest, t: FTree, ringB: FForest, placedB: FForest)
    requires FItems(ringB) == FItems(ringA) + Items(t)
    requires FItems(placedB) + Items(t) == FItems(placedA)
    requires FItems(ringA).Keys * Items(t).Keys == {}
    requires Items(t).Keys * FItems(placedB).Keys == {}
    requires FItems(ringA).Keys * FItems(placedB).Keys == {}
    ensures FItems(ringB) + FItems(placedB) == FItems(ringA) + FItems(placedA)
  {
    MapUnionAssoc(FItems(ringA), Items(t), FItems(placedB));
    MapUnionComm(Items(t), FItems(placedB));
  }

  // Phase 2 of fib_heap.go:consolidate: re-splice the filed trees in degree
  // order (insertNode), which leaves the minimum as the pointer target and
  // every degree occurring exactly once.
  method {:isolate_assertions} RebuildPhase(r0: FForest, tbl0: map<int, FTree>, ghost placed0: FForest, top0: int)
    returns (ring: FForest)
    requires GoodF(r0) && Unmarked(r0) && r0 != FNil
    requires TableInv(tbl0, placed0, top0)
    requires FIdx(placed0) == FIdx(r0) && FItems(placed0) == FItems(r0) && FSize(placed0) == FSize(r0)
    ensures ring != FNil && GoodF(ring) && Unmarked(ring) && HeadMin(ring) && DistinctDegrees(ring)
    ensures FIdx(ring) == FIdx(r0) && FItems(ring) == FItems(r0) && FSize(ring) == FSize(r0)
  {
    var table := tbl0;
    var placed := placed0;
    var top := top0;
    ring := FNil;
    var d := 0;
    while d <= top
      invariant 0 <= d
      invariant forall e :: e in table.Keys ==> d <= e
      invariant TableInv(table, placed, top)
      invariant GoodF(ring) && Unmarked(ring) && HeadMin(ring) && DistinctDegrees(ring)
      invariant FIdx(ring) + FIdx(placed) == FIdx(r0) && FIdx(ring) * FIdx(placed) == {}
      invariant FItems(ring) + FItems(placed) == FItems(r0)
      invariant FSize(ring) + FSize(placed) == FSize(r0)
      invariant forall e :: e in FDegrees(ring) ==> e < d
      decreases top - d
    {
      if d in table.Keys {
        var t := table[d];
        ghost var placedOld := placed;
        ghost var ringOld := ring;
        RemoveEntryFacts(table, placed, top, d);
        placed := FRemoveTree(placed, t);
        FItemsKeys(ring);
        ItemsKeys(t);
        InRingIdx(placedOld, t);
        assert FIdx(ring) * Idx(t) == {};
        FInsertFacts(ring, t);
        assert Deg(t) == d && d !in FDegrees(ring);
        DistinctDegreesInsert(ring, t);
        FDegreesInsert(ring, t);
        ring := FInsert(ring, t);
        table := table - {d};
        FSnocAppend(ringOld, t);
        FAppendIdx(ringOld, FCons(t, FNil));
        FAppendItems(ringOld, FCons(t, FNil));
        FAppendSize(ringOld, FCons(t, FNil));
        FItemsKeys(placed);
        assert FIdx(ringOld) * FIdx(placed) == {};
        assert FIdx(ring) * FIdx(placed) == {};
        assert FIdx(ring) + FIdx(placed) == FIdx(ringOld) + FIdx(placedOld);
        assert FSize(ring) == FSize(ringOld) + Size(t);
        assert FSize(ring) + FSize(placed) == FSize(ringOld) + FSize(placedOld);
        MoveItems(ringOld, placedOld, t, ring, placed);
        assert FItems(ring).Keys * FItems(placed).Keys == {};
      }
      d := d + 1;
    }
    assert table.Keys == {} by {
      forall e | e in table.Keys
        ensures false
      {
        assert e <= top;
      }
    }
    assert placed == FNil by {
      if placed != FNil {
        InRingHead(placed);
      }
    }
    FSizePos(r0);
    FItemsKeys(ring);
    FItemsKeys(placed);
    assert FIdx(ring) == FIdx(r0) && FItems(ring) == FItems(r0) && FSize(ring) == FSize(r0);
  }

  class FibPQ {
    const n: int
    var roots: FForest
    var length: int

    constructor (cap: int)
      requires cap >= 1
      ensures n == cap && roots == FNil && length == 0 && Valid()
    {
      n := cap;
      roots := FNil;
      length := 0;
    }

    // Mirrors thorough_test.go:checkInvariants — heap-ordered trees with
    // ring/parent consistency (GoodF), roots unmarked, min is the pointer
    // target and a true minimum, Len equals the node count, indices in 0..n-1.
    ghost predicate Valid()
      reads this
    {
      n >= 1 && GoodF(roots) && Unmarked(roots) && HeadMin(roots) &&
      length == FSize(roots) &&
      (forall k :: k in FIdx(roots) ==> 0 <= k < n)
    }

    // The index -> value bindings of the queue (index_pq's map semantics).
    function Bindings(): map<int, int>
      reads this
    {
      FItems(roots)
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

    function Contains(k: int): bool
      reads this
      requires Valid()
      ensures Contains(k) <==> k in Bindings().Keys
    {
      FItemsKeys(roots);
      k in FIdx(roots)
    }

    function Value(k: int): (int, bool)
      reads this
      requires Valid()
      ensures var (v, ok) := Value(k);
              ok <==> k in Bindings().Keys && (ok ==> v == Bindings()[k])
    {
      FItemsKeys(roots);
      if k in FIdx(roots) then (FItems(roots)[k], true) else (0, false)
    }

    // Mirrors fib_heap.go:Peek — the minimum (index, value).
    method Peek() returns (k: int, v: int, ok: bool)
      requires Valid()
      ensures roots == old(roots) && length == old(length)
      ensures ok <==> roots != FNil
      ensures ok ==> (k == roots.head.idx && v == roots.head.value &&
                     (forall j :: j in Bindings().Keys ==> v <= Bindings()[j]))
    {
      if roots == FNil {
        return 0, 0, false;
      }
      return roots.head.idx, roots.head.value, true;
    }

    // Mirrors fib_heap.go:Truncate.
    method Truncate()
      requires Valid()
      modifies this
      ensures Valid() && roots == FNil && length == 0 && Bindings() == map[]
    {
      roots := FNil;
      length := 0;
    }

    // Mirrors fib_heap.go:changeNode for a decrease (or an equal value): the
    // node keeps its place when it still orders after its parent, else it is
    // cut to the root list and the cascading cuts run up its ancestor chain.
    // A value strictly below the minimum moves the min pointer to the node
    // (the ring is read from the min pointer).
    method {:isolate_assertions} ChangeAt(k: int, v: int)
      requires Valid() && k in Bindings().Keys && v <= Bindings()[k]
      modifies this
      ensures Valid() && length == old(length) && FIdx(roots) == old(FIdx(roots))
      ensures Bindings() == old(Bindings())[k := v]
      ensures roots != FNil && length > 0
      ensures v < old(roots.head.value) ==> roots.head.value == v
      ensures v >= old(roots.head.value) ==> roots.head.value == old(roots.head.value)
    {
      FItemsKeys(roots);
      FFindBounds(roots, k);
      FNodeOfAt(roots, k);
      NodeValue(roots, k);
      FSizePos(roots);
      var p := FFind(roots, k);
      var R := FAt(roots, p);
      var oldRoots := roots;
      ghost var oldB := Bindings();
      var A := FTake(oldRoots, p);
      var C := FSkip(oldRoots, p + 1);
      assert oldB[k] == NodeOf(R, k).value;
      assert oldRoots != FNil && p < FLen(oldRoots);
      GoodFSplit(oldRoots, p);
      FItemsKeys(A);
      FItemsKeys(C);
      assert oldB == FItems(A) + (Items(R) + FItems(C));
      MapUpdateMiddle(FItems(A), Items(R), FItems(C), k, v);
      var R2: FTree;
      var spill: FForest;
      if R.idx == k {
        // A root: no parent to cut from; only the value (and min pointer) change.
        assert NodeOf(R, k) == R;
        R2 := FTree(v, k, false, R.children);
        spill := FNil;
        assert GoodT(R) && AtLeast(R.value, R.children);
        AtLeastWeaken(R.value, v, R.children);
        assert GoodT(R2) && Idx(R2) == Idx(R) && Size(R2) == Size(R);
        ItemsKeys(R);
        FItemsKeys(R.children);
        Map1Facts(k, R.value);
        Map1Facts(k, v);
        DisjointNotIn({k}, FIdx(R.children), k);
        assert Items(R) == Map1(k, R.value) + FItems(R.children);
        assert Items(R2) == Map1(k, v) + FItems(R.children);
        MapUpdateLeft(Map1(k, R.value), FItems(R.children), k, v);
        assert Items(R2) == Items(R)[k := v];
      } else {
        ProcessTreeCorrect(R, k, v, false);
        var (c2, sp, lost) := ProcessTree(R, k, v, false);
        R2 := FTree(R.value, R.idx, false, c2);
        spill := sp;
        assert Idx(R2) + FIdx(spill) == Idx(R);
        assert Size(R2) + FSize(spill) == Size(R);
        assert Items(R2) + FItems(spill) == Items(R)[k := v];
        assert GoodT(R2) && GoodF(spill) && Unmarked(spill) && Idx(R2) * FIdx(spill) == {};
        assert FIdx(spill) <= Idx(R);
      }
      FItemsKeys(spill);
      ItemsKeys(R2);
      assert FIdx(spill) <= Idx(R);
      GoodFJoin(oldRoots, p, R2);
      var U := FUpdateAt(oldRoots, p, R2);
      var newRing := FAppend(U, spill);
      FItemsKeys(U);
      FAppendIdx(U, spill);
      FAppendItems(U, spill);
      FAppendSize(U, spill);
      GoodFAppend(U, spill);
      UnmarkedAppend(U, spill);
      assert FIdx(U) * FIdx(spill) == {};
      assert FItems(U).Keys * FItems(spill).Keys == {};
      assert FIdx(U) + FIdx(spill) == FIdx(oldRoots);
      assert FSize(U) + FSize(spill) == FSize(oldRoots);
      assert FItems(U) == FItems(A) + (Items(R2) + FItems(C));
      MapUnionSwap(Items(R2), FItems(C), FItems(spill));
      MapMiddleSwap(FItems(A), Items(R2), FItems(C), FItems(spill));
      assert FItems(newRing) == oldB[k := v];
      if v < oldRoots.head.value {
        // The node is the new minimum: read the ring from it.
        if R.idx == k {
          if p != 0 {
            FRotateFacts(U, p);
            roots := FAppend(FSkip(U, p), FTake(U, p));
          } else {
            roots := U;
          }
          assert roots.head == R2;
        } else {
          // The node cannot have kept its place: heap order would be violated.
          assert GoodF(c2Of(R2)) && AtLeast(R.value, c2Of(R2));
          if spill == FNil {
            assert k in FIdx(c2Of(R2));
            ForestMin(R.value, c2Of(R2));
            FItemsKeys(c2Of(R2));
            Map1Facts(R.idx, R.value);
            DisjointNotIn({R.idx}, FIdx(c2Of(R2)), R.idx);
            assert FItems(c2Of(R2))[k] == Items(R2)[k];
            assert Items(R2)[k] == Items(R)[k := v][k] == v;
            MapMiddleValue(FItems(A), Items(R), FItems(C), R.idx);
            assert oldRoots.head.value <= oldB[R.idx] == R.value;
            assert R.value <= v;
            assert false;
          }
          assert spill.FCons? && spill.head.idx == k && spill.head.value == v;
          var x := spill.head;
          var T := spill.tail;
          FItemsKeys(T);
          ItemsKeys(x);
          Map1Facts(x.idx, x.value);
          DisjointNotIn({k}, FIdx(T), k);
          DisjointNotIn({k}, FIdx(U), k);
          assert FIdx(T) <= FIdx(spill);
          MapHeadRotate(Items(x), FItems(U), FItems(T));
          roots := FCons(x, FAppend(U, T));
          FAppendIdx(U, T);
          FAppendItems(U, T);
          FAppendSize(U, T);
          GoodFAppend(U, T);
          UnmarkedAppend(U, T);
          assert FIdx(roots) == FIdx(U) + (Idx(x) + FIdx(T)) == FIdx(oldRoots);
          assert GoodT(x) && Idx(x) * FIdx(T) == {} && Idx(x) * FIdx(U) == {};
          assert GoodF(FAppend(U, T)) && !x.mark && Unmarked(FAppend(U, T));
          assert FItems(roots) == oldB[k := v];
          assert FSize(roots) == FSize(oldRoots);
          assert GoodF(roots) && Unmarked(roots);
          assert roots.head == x && x.value == v;
        }
      } else {
        roots := newRing;
        if p == 0 {
          FAtZero(oldRoots);
          assert R.value == oldRoots.head.value;
        }
        assert roots.head.value == oldRoots.head.value;
      }
      FItemsKeys(roots);
      HeadMinRebuild(oldRoots, roots, k, v);
    }

    // Mirrors fib_heap.go:consolidate — link equal-degree roots until every
    // degree occurs once; the root list is then rebuilt in degree order with
    // the first strictly smaller insert (the minimum) as the pointer target.
    method Consolidate()
      requires GoodF(roots) && Unmarked(roots) && roots != FNil
      modifies this
      ensures GoodF(roots) && Unmarked(roots) && HeadMin(roots) && roots != FNil
      ensures FIdx(roots) == old(FIdx(roots)) && FItems(roots) == old(FItems(roots))
      ensures FSize(roots) == old(FSize(roots)) && length == old(length)
      ensures DistinctDegrees(roots)
    {
      var r0 := roots;
      var table, placed, top := LinkPhase(r0);
      var ring := RebuildPhase(r0, table, placed, top);
      roots := ring;
    }

    // The last step of fib_heap.go:extract once the node is bare at position q
    // of the ring P: unlink it, making its successor the pointer target, and
    // report the resulting ring (empty when it was the only root).
    //
    // Extracted from UnlinkAt so that this reasoning has a small context.  At
    // the end of the whole method its index-difference step was the slowest
    // check of the file (12s on a quiet host, 18s on a busy one).
    method {:isolate_assertions} UnlinkFromRing(P: FForest, q: int, k: int, v: int, ghost oldB: map<int, int>) returns (P2: FForest)
      requires GoodF(P) && Unmarked(P)
      requires 0 <= q < FLen(P) && FAt(P, q) == FTree(v, k, false, FNil)
      requires oldB == FItems(P)
      ensures FLen(P) == 1 ==> P2 == FNil
      ensures FLen(P) > 1 ==> P2 == FAppend(FSkip(P, q + 1), FTake(P, q)) && P2 != FNil
      ensures GoodF(P2) && Unmarked(P2)
      ensures FItems(P2) == MapWithout(oldB, k)
      ensures FIdx(P2) == FIdx(P) - {k}
      ensures FSize(P2) == FSize(P) - 1
    {
      FItemsKeys(P);
      GoodFSplit(P, q);
      GoodFSplit(P, q);
      var A := FTake(P, q);
      var C := FSkip(P, q + 1);
      FItemsKeys(A);
      FItemsKeys(C);
      assert FIdx(P) == FIdx(A) + {k} + FIdx(C);
      assert FItems(P) == FItems(A) + (Map1(k, v) + FItems(C));
      P2 := if FLen(P) == 1 then FNil else FAppend(C, A);
      if FLen(P) == 1 {
        FLenTake(P, q);
        FLenSkip(P, q + 1);
        FLenZero(A);
        FLenZero(C);
        MapEmptyLeft(Map1(k, v));
        MapRemoveHead(k, v, map[]);
        assert MapWithout(oldB, k) == map[];
      } else {
        FAppendIdx(C, A);
        FAppendItems(C, A);
        FAppendSize(C, A);
        FAppendLen(C, A);
        GoodFAppend(C, A);
        UnmarkedAppend(C, A);
        MapUnionComm(FItems(C), FItems(A));
        MapRemoveMiddle(FItems(A), Map1(k, v), FItems(C), k);
        MapRemoveHead(k, v, FItems(C));
        MapEmptyLeft(FItems(C));
        assert MapWithout(oldB, k) == FItems(A) + FItems(C) == FItems(P2);
        assert FIdx(P2) == FIdx(P) - {k};
        assert FSize(P2) == FSize(P) - 1;
        assert P2 != FNil;
      }
      if FLen(P) == 1 {
        FItemsKeys(P2);
        assert FItems(P2) == map[] && FIdx(P2) == {} && FSize(P2) == 0;
        assert FIdx(P) == {k} && FSize(P) == 1;
      }
    }

    // Mirrors fib_heap.go:extract — remove the node holding index k wherever
    // it is: a child is cut to the root list (with cascading cuts), its
    // children are promoted, the node is unlinked and its successor becomes
    // the provisional minimum, then the roots are consolidated.
    method {:isolate_assertions} UnlinkAt(k: int) returns (v: int)
      requires Valid() && k in Bindings().Keys
      modifies this
      ensures v == old(Bindings())[k]
      ensures Bindings() == MapWithout(old(Bindings()), k)
      ensures FIdx(roots) == old(FIdx(roots)) - {k}
      ensures length == old(length) - 1
      ensures GoodF(roots) && Unmarked(roots)
      ensures length == FSize(roots)
      ensures forall j :: j in FIdx(roots) ==> 0 <= j < n
    {
      FItemsKeys(roots);
      FFindBounds(roots, k);
      FNodeOfAt(roots, k);
      NodeValue(roots, k);
      FSizePos(roots);
      var p := FFind(roots, k);
      var R := FAt(roots, p);
      var oldRoots := roots;
      ghost var oldB := Bindings();
      v := FItems(roots)[k];
      assert v == oldB[k];
      var bare := FTree(v, k, false, FNil);
      GoodFSplit(oldRoots, p);
      var A0 := FTake(oldRoots, p);
      var C0 := FSkip(oldRoots, p + 1);
      FItemsKeys(A0);
      FItemsKeys(C0);
      ItemsKeys(R);
      FItemsKeys(R.children);
      Map1Facts(k, v);
      BareFacts(k, v);
      assert FIdx(FNil) == {} && FItems(FNil) == map[] && FSize(FNil) == 0;
      assert GoodT(bare) && Idx(bare) == {k} && Items(bare) == Map1(k, v) && Size(bare) == 1;
      assert oldB == FItems(A0) + (Items(R) + FItems(C0));
      assert Idx(R) == {R.idx} + FIdx(R.children);
      var P: FForest;
      var q: int;
      if R.idx == k {
        // A root: its children are promoted directly.
        assert FNodeOf(oldRoots, k) == R;
        assert GoodT(R) && GoodF(R.children);
        DisjointNotIn({k}, FIdx(R.children), k);
        assert Items(R) == Map1(k, v) + FItems(R.children);
        GoodFJoin(oldRoots, p, bare);
        var U := FUpdateAt(oldRoots, p, bare);
        var xc := FUnmark(R.children);
        FUnmarkFacts(R.children);
        FUnmarkAtLeast(R.value, R.children);
        FItemsKeys(xc);
        FItemsKeys(U);
        P := FAppend(U, xc);
        q := p;
        FAppendIdx(U, xc);
        FAppendItems(U, xc);
        FAppendSize(U, xc);
        FAppendLen(U, xc);
        GoodFAppend(U, xc);
        UnmarkedAppend(U, xc);
        FAtAppendLeft(U, xc, p);
        assert FIdx(U) * FIdx(R.children) == {};
        assert FIdx(U) + FIdx(xc) == FIdx(oldRoots);
        assert FItems(U) == FItems(A0) + (Map1(k, v) + FItems(C0));
        MapUnionAssoc(Map1(k, v), FItems(xc), FItems(C0));
        MapUnionSwap(Map1(k, v), FItems(C0), FItems(xc));
        MapUnionAssoc(Map1(k, v), FItems(xc), FItems(C0));
        MapUnionAssoc(FItems(A0), Map1(k, v) + FItems(C0), FItems(xc));
        assert FItems(P) == oldB;
        assert Size(R) == 1 + FSize(R.children) && Size(bare) == 1;
        assert FSize(U) == FSize(oldRoots) - Size(R) + 1;
        assert FSize(P) == FSize(oldRoots);
        FLenNonNeg(xc);
        assert q == p && FLen(P) == FLen(U) + FLen(xc) && p < FLen(U);
      } else {
        ProcessTreeCorrect(R, k, v, true);
        var (c2, spill, lost) := ProcessTree(R, k, v, true);
        assert spill != FNil;
        var x := spill.head;
        assert x == FTree(v, k, false, NodeOf(R, k).children);
        assert x.idx == k && x.value == v && !x.mark && GoodT(x);
        var xc := FUnmark(x.children);
        FUnmarkFacts(x.children);
        var R2 := FTree(R.value, R.idx, false, c2);
        GoodFJoin(oldRoots, p, R2);
        var U := FUpdateAt(oldRoots, p, R2);
        var V := FAppend(U, FCons(bare, spill.tail));
        P := FAppend(V, xc);
        q := FLen(oldRoots);
        FLenNonNeg(oldRoots);
        FAppendLen(U, FCons(bare, spill.tail));
        FAppendLen(V, xc);
        FLenNonNeg(spill.tail);
        FLenNonNeg(xc);
        FLenNonNeg(spill.tail);
        assert FLen(U) == FLen(oldRoots) == q && FLen(V) == FLen(U) + 1 + FLen(spill.tail);
        assert q < FLen(V);
        FItemsKeys(c2);
        FItemsKeys(spill);
        FItemsKeys(spill.tail);
        FItemsKeys(x.children);
        FItemsKeys(xc);
        ItemsKeys(R2);
        FItemsKeys(U);
        FItemsKeys(V);
        assert FIdx(xc) <= Idx(x);
        assert Idx(R2) + FIdx(spill) == Idx(R);
        assert FIdx(spill) == Idx(x) + FIdx(spill.tail);
        assert FIdx(U) + FIdx(spill) == FIdx(oldRoots);
        assert FIdx(U) * FIdx(spill) == {};
        FAppendIdx(U, FCons(bare, spill.tail));
        FAppendItems(U, FCons(bare, spill.tail));
        FAppendSize(U, FCons(bare, spill.tail));
        FAppendLen(U, FCons(bare, spill.tail));
        GoodFAppend(U, FCons(bare, spill.tail));
        UnmarkedAppend(U, FCons(bare, spill.tail));
        assert FIdx(V) + FIdx(xc) == FIdx(U) + FIdx(spill) == FIdx(oldRoots);
        assert FIdx(V) * FIdx(xc) == {};
        FAppendIdx(V, xc);
        FAppendItems(V, xc);
        FAppendSize(V, xc);
        FAppendLen(V, xc);
        GoodFAppend(V, xc);
        UnmarkedAppend(V, xc);
        FAtAppendLeft(V, xc, q);
        FAtAppend(U, FCons(bare, spill.tail));
        // Items: the node's children move from inside the node to the root
        // list; everything else stays put.
        MapUpdateSame(Items(R), k);
        assert Items(R2) + FItems(spill) == Items(R)[k := v];
        assert Items(x) == Map1(k, v) + FItems(x.children);
        var M := Map1(k, v);
        var X := FItems(xc);
        var T := FItems(spill.tail);
        assert FItems(spill) == (M + X) + T;
        assert FItems(U) == FItems(A0) + (Items(R2) + FItems(C0));
        assert FItems(V) == FItems(U) + (M + T);
        assert FItems(P) == (FItems(U) + (M + T)) + X;
        var SU := FItems(A0).Keys + Items(R2).Keys + FItems(C0).Keys;
        assert SU * M.Keys == {} && SU * X.Keys == {} && SU * T.Keys == {};
        assert M.Keys * X.Keys == {} && M.Keys * T.Keys == {} && X.Keys * T.Keys == {};
        ExtractItems(FItems(A0), Items(R2), FItems(C0), M, X, T);
        assert oldB == FItems(A0) + ((Items(R2) + ((M + X) + T)) + FItems(C0));
        assert FItems(P) == oldB;
        assert Size(x) == 1 + FSize(x.children);
        FLenNonNeg(xc);
        assert q < FLen(V) && FLen(P) == FLen(V) + FLen(xc);
        FAppendSize(U, FCons(bare, spill.tail));
        assert Size(bare) == 1;
        assert FSize(V) == FSize(U) + 1 + FSize(spill.tail);
        assert FSize(P) == FSize(oldRoots);
      }
      FItemsKeys(P);
      assert GoodF(P) && Unmarked(P);
      assert FIdx(P) == FIdx(oldRoots) && FItems(P) == oldB && FSize(P) == FSize(oldRoots);
      assert FAt(P, q) == bare && q < FLen(P) && P != FNil;
      var P2 := UnlinkFromRing(P, q, k, v, oldB);
      roots := P2;
      length := length - 1;
    }

    // Mirrors fib_heap.go:extract as a whole: unlink the node, then
    // consolidate the roots (exactly when any are left).
    method {:isolate_assertions} ExtractAt(k: int) returns (v: int)
      requires Valid() && k in Bindings().Keys
      modifies this
      ensures Valid() && v == old(Bindings())[k]
      ensures Bindings() == MapWithout(old(Bindings()), k)
      ensures FIdx(roots) == old(FIdx(roots)) - {k}
      ensures length == old(length) - 1 && DistinctDegrees(roots)
    {
      v := UnlinkAt(k);
      if roots != FNil {
        Consolidate();
      }
    }

    // Mirrors fib_heap.go:Insert — a fresh index is spliced lazily into the
    // root list in O(1); a present index goes through changeNode.
    method {:isolate_assertions} Insert(k: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (k < 0 || k >= n) ==> !ok && roots == old(roots) && length == old(length)
      ensures 0 <= k < n ==> ok && Bindings() == old(Bindings())[k := v]
      ensures 0 <= k < n && k !in old(Bindings()).Keys ==> length == old(length) + 1
      ensures 0 <= k < n && k in old(Bindings()).Keys ==> length == old(length)
    {
      if k < 0 || k >= n {
        return false;
      }
      FItemsKeys(roots);
      if k in FIdx(roots) {
        var _ := Change(k, v);
        return true;
      }
      var x := FTree(v, k, false, FNil);
      BareFacts(k, v);
      assert FIdx(roots) * Idx(x) == {};
      FInsertFacts(roots, x);
      FSnocAppend(roots, x);
      FAppendSize(roots, FCons(x, FNil));
      MapUnionIsUpdate(FItems(roots), k, v);
      roots := FInsert(roots, x);
      length := length + 1;
      FItemsKeys(roots);
      assert FIdx(roots) == old(FIdx(roots)) + {k};
      return true;
    }

    // Mirrors fib_heap.go:Change — the value of a present index changes in
    // either direction: a decrease repairs in place, an increase extracts the
    // node and re-inserts it with the new value.
    method {:isolate_assertions} Change(k: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures ok <==> (0 <= k < n && k in old(Bindings()).Keys)
      ensures !ok ==> roots == old(roots) && length == old(length)
      ensures ok ==> length == old(length) && Bindings() == old(Bindings())[k := v]
    {
      FItemsKeys(roots);
      if k < 0 || k >= n || k !in FIdx(roots) {
        return false;
      }
      ghost var oldB := Bindings();
      if v <= FItems(roots)[k] {
        ChangeAt(k, v);
      } else {
        var _ := ExtractAt(k);
        var x := FTree(v, k, false, FNil);
        BareFacts(k, v);
        FItemsKeys(roots);
        assert k !in FIdx(roots);
        assert FIdx(roots) * Idx(x) == {};
        FInsertFacts(roots, x);
        FSnocAppend(roots, x);
        FAppendSize(roots, FCons(x, FNil));
        MapUnionIsUpdate(FItems(roots), k, v);
        MapWithoutUpdateBack(oldB, k, v);
        roots := FInsert(roots, x);
        length := length + 1;
        FItemsKeys(roots);
        assert Bindings() == oldB[k := v];
      }
      return true;
    }

    // Mirrors fib_heap.go:DecreaseKey — only a strict decrease is accepted.
    method DecreaseKey(k: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures ok <==> (0 <= k < n && k in old(Bindings()).Keys && v < old(Bindings())[k])
      ensures !ok ==> roots == old(roots) && length == old(length)
      ensures ok ==> length == old(length) && Bindings() == old(Bindings())[k := v]
    {
      FItemsKeys(roots);
      if k < 0 || k >= n || k !in FIdx(roots) || v >= FItems(roots)[k] {
        return false;
      }
      ChangeAt(k, v);
      return true;
    }

    // Mirrors fib_heap.go:Delete.
    method {:isolate_assertions} Delete(k: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures ok <==> (0 <= k < n && k in old(Bindings()).Keys)
      ensures !ok ==> roots == old(roots) && length == old(length)
      ensures ok ==>
        (length == old(length) - 1 && Bindings() == MapWithout(old(Bindings()), k) &&
         DistinctDegrees(roots))
    {
      FItemsKeys(roots);
      if k < 0 || k >= n || k !in FIdx(roots) {
        return false;
      }
      var _ := ExtractAt(k);
      return true;
    }

    // Mirrors fib_heap.go:Pop — remove and return the minimum (index, value).
    method {:isolate_assertions} Pop() returns (k: int, v: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(roots) == FNil ==>
        (!ok && roots == old(roots) && length == old(length) && k == 0 && v == 0)
      ensures old(roots) != FNil ==>
        (ok && k == old(roots.head.idx) && v == old(roots.head.value) &&
         k in old(Bindings()).Keys && v == old(Bindings())[k] &&
         (forall j :: j in old(Bindings()).Keys ==> v <= old(Bindings())[j]) &&
         Bindings() == MapWithout(old(Bindings()), k) &&
         length == old(length) - 1 && DistinctDegrees(roots))
    {
      FItemsKeys(roots);
      if roots == FNil {
        return 0, 0, false;
      }
      ghost var oldB := Bindings();
      k := roots.head.idx;
      v := roots.head.value;
      assert FIdx(roots) == oldB.Keys && k in FIdx(roots);
      FNodeOfHead(roots);
      NodeValue(roots, k);
      assert oldB[k] == v;
      assert forall j :: j in oldB.Keys ==> v <= oldB[j];
      var _ := ExtractAt(k);
      assert Bindings() == MapWithout(oldB, k);
      return k, v, true;
    }

    // Mirrors fib_heap.go:All — a private snapshot (rebuilt index by index,
    // like clone()) is drained in priority order; the receiver is untouched.
    method {:isolate_assertions} All() returns (ks: seq<int>, vs: seq<int>)
      requires Valid()
      ensures |ks| == |vs| && SortedInt(vs)
      ensures forall i :: 0 <= i < |ks| ==> ks[i] in old(Bindings()).Keys && vs[i] == old(Bindings())[ks[i]]
      ensures forall i, j :: 0 <= i < j < |ks| ==> ks[i] != ks[j]
      ensures forall k :: k in old(Bindings()).Keys ==> k in ks
      ensures roots == old(roots) && length == old(length)
    {
      ghost var oldB := Bindings();
      FItemsKeys(roots);
      var snap := new FibPQ(n);
      var k := 0;
      while k < n
        invariant 0 <= k <= n
        invariant snap.Valid()
        invariant snap.Bindings().Keys == (set e | e in oldB.Keys && e < k)
        invariant forall kk :: kk < k && kk in oldB.Keys ==> snap.Bindings()[kk] == oldB[kk]
        invariant roots == old(roots) && length == old(length)
        decreases n - k
      {
        if k in FIdx(roots) {
          var _ := snap.Insert(k, FItems(roots)[k]);
        }
        k := k + 1;
      }
      assert snap.Bindings().Keys == oldB.Keys;
      assert snap.Bindings() == oldB by {
        FItemsKeys(roots);
        forall kk | kk in oldB.Keys
          ensures snap.Bindings()[kk] == oldB[kk]
        {
          assert kk < n;
        }
      }
      ks := [];
      vs := [];
      while snap.Len() > 0
        invariant snap.Valid()
        invariant SortedInt(vs) && |ks| == |vs|
        invariant forall i :: 0 <= i < |ks| ==> ks[i] in oldB.Keys && vs[i] == oldB[ks[i]]
        invariant forall i, j :: 0 <= i < j < |ks| ==> ks[i] != ks[j]
        invariant snap.Bindings().Keys <= oldB.Keys
        invariant forall kk :: kk in snap.Bindings().Keys ==> snap.Bindings()[kk] == oldB[kk]
        invariant forall kk :: kk in oldB.Keys && kk !in snap.Bindings().Keys ==> kk in ks
        invariant forall i :: 0 <= i < |ks| ==> ks[i] !in snap.Bindings().Keys
        invariant forall i, kk :: 0 <= i < |vs| && kk in snap.Bindings().Keys ==> vs[i] <= snap.Bindings()[kk]
        decreases snap.length
      {
        FSizeZero(snap.roots);
        ghost var before := snap.Bindings();
        ghost var ks0 := ks;
        ghost var vs0 := vs;
        var k2, v2, got := snap.Pop();
        assert got && k2 in before.Keys && v2 == before[k2];
        MapWithoutFacts(before, k2);
        FItemsKeys(snap.roots);
        assert snap.Bindings() == MapWithout(before, k2);
        assert snap.Bindings().Keys == before.Keys - {k2};
        ks := ks + [k2];
        vs := vs + [v2];
        forall i | 0 <= i < |ks|
          ensures ks[i] in oldB.Keys && vs[i] == oldB[ks[i]] && ks[i] !in snap.Bindings().Keys
        {
          if i < |ks0| {
            assert ks[i] == ks0[i] && vs[i] == vs0[i];
          } else {
            assert ks[i] == k2 && vs[i] == v2;
          }
        }
        forall i, j | 0 <= i < j < |ks|
          ensures ks[i] != ks[j]
        {
          if j < |ks0| {
          } else {
            assert ks[i] == ks0[i] && ks0[i] !in before.Keys && ks[j] == k2 && k2 in before.Keys;
          }
        }
        forall kk | kk in snap.Bindings().Keys
          ensures snap.Bindings()[kk] == oldB[kk]
        {
          assert kk in before.Keys;
          assert snap.Bindings()[kk] == before[kk];
        }
        forall kk | kk in oldB.Keys && kk !in snap.Bindings().Keys
          ensures kk in ks
        {
          if kk == k2 {
          } else {
            assert kk !in before.Keys;
          }
        }
        forall i, kk | 0 <= i < |vs| && kk in snap.Bindings().Keys
          ensures vs[i] <= snap.Bindings()[kk]
        {
          assert kk in before.Keys;
          if i < |vs0| {
            assert vs[i] == vs0[i] && vs0[i] <= before[kk];
          } else {
            assert vs[i] == v2 && v2 <= before[kk];
          }
        }
        assert SortedInt(vs) by {
          forall i, j | 0 <= i < j < |vs|
            ensures vs[i] <= vs[j]
          {
            if j < |vs0| {
            } else {
              assert vs[j] == v2 && vs[i] == vs0[i] && vs0[i] <= before[k2];
            }
          }
        }
      }
      FSizeZero(snap.roots);
      FSizePos(snap.roots);
      assert snap.Len() == snap.length;
      assert 0 <= snap.length && !(snap.Len() > 0);
      assert snap.length == 0;
      assert snap.roots == FNil;
      FItemsKeys(snap.roots);
      assert snap.Bindings().Keys == {};
    }

  }
}
