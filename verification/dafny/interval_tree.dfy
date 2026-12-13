module IntervalTree {
  datatype Entry = Entry(lo: nat, hi: nat, value: int)

  predicate WellFormed(e: Entry) { e.lo <= e.hi }
  predicate WellFormedSeq(xs: seq<Entry>) {
    forall i :: 0 <= i < |xs| ==> WellFormed(xs[i])
  }

  predicate SameKey(a: Entry, b: Entry) { a.lo == b.lo && a.hi == b.hi }
  predicate Less(a: Entry, b: Entry) {
    a.lo < b.lo || (a.lo == b.lo && a.hi < b.hi)
  }
  predicate LessEq(a: Entry, b: Entry) { Less(a, b) || SameKey(a, b) }
  predicate Increasing(xs: seq<Entry>) {
    forall i, j :: 0 <= i < j < |xs| ==> Less(xs[i], xs[j])
  }

  function Elements(xs: seq<Entry>): set<Entry> { set x | x in xs }

  lemma HeadLeast(xs: seq<Entry>)
    requires Increasing(xs) && xs != []
    ensures forall x :: x in Elements(xs) ==> LessEq(xs[0], x)
  {
    forall x | x in Elements(xs)
      ensures LessEq(xs[0], x)
    {
      if x != xs[0] { assert x in xs[1..]; }
    }
  }

  lemma Prepend(x: Entry, tail: seq<Entry>)
    requires Increasing(tail)
    requires forall y :: y in Elements(tail) ==> Less(x, y)
    ensures Increasing([x] + tail)
    ensures Elements([x] + tail) == Elements(tail) + {x}
  {
    if tail != [] {
      HeadLeast(tail);
      assert tail[0] in Elements(tail);
      assert Less(x, tail[0]);
    }
    forall i, j | 0 <= i < j < |tail| + 1
      ensures Less(([x] + tail)[i], ([x] + tail)[j])
    {
      if i == 0 { assert ([x] + tail)[j] in Elements(tail); }
    }
  }

  function Put(xs: seq<Entry>, e: Entry): seq<Entry>
    requires Increasing(xs) && WellFormedSeq(xs) && WellFormed(e)
    ensures Increasing(Put(xs, e)) && WellFormedSeq(Put(xs, e))
    ensures forall x :: x in Put(xs, e) <==>
      x == e || (x in xs && !SameKey(x, e))
  {
    if xs == [] || Less(e, xs[0]) then [e] + xs
    else if SameKey(e, xs[0]) then [e] + xs[1..]
    else
      var tail := Put(xs[1..], e);
      HeadLeast(xs);
      assert forall y :: y in Elements(tail) ==> Less(xs[0], y);
      Prepend(xs[0], tail);
      [xs[0]] + tail
  }

  function Delete(xs: seq<Entry>, lo: nat, hi: nat): seq<Entry>
    requires Increasing(xs) && WellFormedSeq(xs)
    ensures Increasing(Delete(xs, lo, hi)) && WellFormedSeq(Delete(xs, lo, hi))
    ensures forall x :: x in Delete(xs, lo, hi) <==>
      x in xs && (x.lo != lo || x.hi != hi)
  {
    if xs == [] || xs[0].lo > lo || (xs[0].lo == lo && xs[0].hi > hi) then xs
    else if xs[0].lo == lo && xs[0].hi == hi then xs[1..]
    else
      var tail := Delete(xs[1..], lo, hi);
      HeadLeast(xs);
      assert forall y :: y in Elements(tail) ==> Less(xs[0], y);
      Prepend(xs[0], tail);
      [xs[0]] + tail
  }

  predicate Overlap(a: Entry, q: Entry) {
    a.lo <= q.hi && q.lo <= a.hi
  }

  function Matching(xs: seq<Entry>, q: Entry): set<Entry> {
    set x | x in xs && Overlap(x, q)
  }

  function AllOverlaps(xs: seq<Entry>, q: Entry): seq<Entry>
    requires Increasing(xs)
    ensures Increasing(AllOverlaps(xs, q))
    ensures Elements(AllOverlaps(xs, q)) == Matching(xs, q)
  {
    if xs == [] then []
    else
      var tail := AllOverlaps(xs[1..], q);
      if Overlap(xs[0], q) then
        HeadLeast(xs);
        assert forall y :: y in Elements(tail) ==> Less(xs[0], y);
        Prepend(xs[0], tail);
        [xs[0]] + tail
      else tail
  }

  function Stab(xs: seq<Entry>, p: nat): seq<Entry>
    requires Increasing(xs)
    ensures Increasing(Stab(xs, p))
    ensures forall x :: x in Stab(xs, p) <==>
      x in xs && x.lo <= p <= x.hi
  {
    var result := AllOverlaps(xs, Entry(p, p, 0));
    assert Elements(result) == Matching(xs, Entry(p, p, 0));
    forall x | x in result
      ensures x in xs && x.lo <= p <= x.hi
    {
      assert x in Elements(result);
    }
    forall x | x in xs && x.lo <= p <= x.hi
      ensures x in result
    {
      assert x in Matching(xs, Entry(p, p, 0));
      assert x in Elements(result);
    }
    result
  }

  function AnyOverlap(xs: seq<Entry>, q: Entry): (Entry, bool)
    requires Increasing(xs)
    ensures AnyOverlap(xs, q).1 == (Matching(xs, q) != {})
    ensures AnyOverlap(xs, q).1 ==>
      AnyOverlap(xs, q).0 in xs && Overlap(AnyOverlap(xs, q).0, q)
  {
    var found := AllOverlaps(xs, q);
    if found == [] then
      assert Matching(xs, q) == {};
      (Entry(0, 0, 0), false)
    else
      assert found[0] in Elements(found);
      assert Matching(xs, q) != {};
      assert found[0] in xs && Overlap(found[0], q);
      (found[0], true)
  }

  datatype AugTree = Empty | Node(left: AugTree, entry: Entry, maxHi: nat, right: AugTree)

  function Inorder(t: AugTree): seq<Entry> {
    match t
    case Empty => []
    case Node(l, e, _, r) => Inorder(l) + [e] + Inorder(r)
  }

  function TrueMax(t: AugTree): nat {
    match t
    case Empty => 0
    case Node(l, e, _, r) =>
      var lm := TrueMax(l);
      var rm := TrueMax(r);
      if e.hi >= lm && e.hi >= rm then e.hi
      else if lm >= rm then lm else rm
  }

  predicate Cached(t: AugTree) {
    match t
    case Empty => true
    case Node(l, _, m, r) => m == TrueMax(t) && Cached(l) && Cached(r)
  }

  function Make(l: AugTree, e: Entry, r: AugTree): AugTree
    requires Cached(l) && Cached(r)
    ensures Cached(Make(l, e, r))
    ensures TrueMax(Make(l, e, r)) ==
      if e.hi >= TrueMax(l) && e.hi >= TrueMax(r) then e.hi
      else if TrueMax(l) >= TrueMax(r) then TrueMax(l) else TrueMax(r)
  {
    var lm := TrueMax(l);
    var rm := TrueMax(r);
    var m := if e.hi >= lm && e.hi >= rm then e.hi
      else if lm >= rm then lm else rm;
    Node(l, e, m, r)
  }

  function RotateLeft(t: AugTree): AugTree
    requires t.Node? && t.right.Node? && Cached(t)
    ensures Inorder(RotateLeft(t)) == Inorder(t)
    ensures Cached(RotateLeft(t))
  {
    assert Cached(t.left) && Cached(t.right);
    assert Cached(t.right.left) && Cached(t.right.right);
    var inner := Make(t.left, t.entry, t.right.left);
    Make(inner, t.right.entry, t.right.right)
  }

  function RotateRight(t: AugTree): AugTree
    requires t.Node? && t.left.Node? && Cached(t)
    ensures Inorder(RotateRight(t)) == Inorder(t)
    ensures Cached(RotateRight(t))
  {
    assert Cached(t.left) && Cached(t.right);
    assert Cached(t.left.left) && Cached(t.left.right);
    var inner := Make(t.left.right, t.entry, t.right);
    Make(t.left.left, t.left.entry, inner)
  }

  lemma CachedMaxWitness(t: AugTree)
    requires Cached(t) && t.Node?
    ensures TrueMax(t) == t.entry.hi ||
      (t.left.Node? && TrueMax(t) == TrueMax(t.left)) ||
      (t.right.Node? && TrueMax(t) == TrueMax(t.right))
  {}
}
