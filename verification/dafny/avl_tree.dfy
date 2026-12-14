// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 15 model of pluto/avl_tree: cached-height AVL rotations and a
// sorted-sequence model of map and linear set operations.

module PlutoAVLTree {
  datatype AVL = Empty | Node(left: AVL, value: int, height: int, right: AVL)

  function Max(a: int, b: int): int { if a >= b then a else b }
  function Abs(a: int): int { if a < 0 then -a else a }
  function Height(t: AVL): int { match t case Empty => 0 case Node(_, _, h, _) => h }

  function Inorder(t: AVL): seq<int>
    decreases t
  {
    match t case Empty => [] case Node(l, v, _, r) => Inorder(l) + [v] + Inorder(r)
  }

  predicate Sorted(s: seq<int>) {
    forall i, j :: 0 <= i < j < |s| ==> s[i] < s[j]
  }

  predicate Ordered(t: AVL) { Sorted(Inorder(t)) }
  predicate Cached(t: AVL) {
    match t
    case Empty => true
    case Node(l, _, h, r) => h == Max(Height(l), Height(r)) + 1 && Cached(l) && Cached(r)
  }
  predicate Balanced(t: AVL) {
    match t
    case Empty => true
    case Node(l, _, _, r) => Abs(Height(l) - Height(r)) <= 1 && Balanced(l) && Balanced(r)
  }
  predicate Valid(t: AVL) { Cached(t) && Ordered(t) && Balanced(t) }

  function MakeNode(l: AVL, v: int, r: AVL): AVL {
    Node(l, v, Max(Height(l), Height(r)) + 1, r)
  }

  function RotateRight(t: AVL): AVL
    requires t.Node? && t.left.Node?
    ensures Inorder(RotateRight(t)) == Inorder(t)
  {
    var Node(Node(a, x, _, b), y, _, c) := t;
    MakeNode(a, x, MakeNode(b, y, c))
  }

  function RotateLeft(t: AVL): AVL
    requires t.Node? && t.right.Node?
    ensures Inorder(RotateLeft(t)) == Inorder(t)
  {
    var Node(a, x, _, Node(b, y, _, c)) := t;
    MakeNode(MakeNode(a, x, b), y, c)
  }

  function RotateLeftRight(t: AVL): AVL
    requires t.Node? && t.left.Node? && t.left.right.Node?
    ensures Inorder(RotateLeftRight(t)) == Inorder(t)
  {
    var Node(l, v, _, r) := t;
    RotateRight(MakeNode(RotateLeft(l), v, r))
  }

  function RotateRightLeft(t: AVL): AVL
    requires t.Node? && t.right.Node? && t.right.left.Node?
    ensures Inorder(RotateRightLeft(t)) == Inorder(t)
  {
    var Node(l, v, _, r) := t;
    RotateLeft(MakeNode(l, v, RotateRight(r)))
  }

  lemma RightRotationValid(t: AVL)
    requires t.Node? && t.left.Node? && Valid(t)
    requires Height(t.left.left) >= Height(t.left.right)
    requires Height(t.left) > Height(t.right)
    ensures Valid(RotateRight(t))
    ensures Height(RotateRight(t)) == Height(t)
  {
    assert Cached(t) && Cached(t.left) && Cached(t.right);
    assert Balanced(t) && Balanced(t.left) && Balanced(t.right);
    var Node(Node(a, x, _, b), y, _, c) := t;
    assert Cached(a) && Cached(b) && Cached(c);
    assert Balanced(a) && Balanced(b) && Balanced(c);
    assert Max(Height(a), Height(b)) == Height(a);
    assert Height(a) <= Height(c) <= Height(a) + 1;
    assert Max(Height(b), Height(c)) == Height(c);
    assert Inorder(RotateRight(t)) == Inorder(t);
    assert Cached(RotateRight(t));
    assert Abs(Height(a) - Height(MakeNode(b, y, c))) <= 1;
    assert Balanced(RotateRight(t));
  }

  lemma LeftRotationValid(t: AVL)
    requires t.Node? && t.right.Node? && Valid(t)
    requires Height(t.right.right) >= Height(t.right.left)
    requires Height(t.right) > Height(t.left)
    ensures Valid(RotateLeft(t))
    ensures Height(RotateLeft(t)) == Height(t)
  {
    assert Cached(t) && Cached(t.left) && Cached(t.right);
    assert Balanced(t) && Balanced(t.left) && Balanced(t.right);
    var Node(a, x, _, Node(b, y, _, c)) := t;
    assert Cached(a) && Cached(b) && Cached(c);
    assert Balanced(a) && Balanced(b) && Balanced(c);
    assert Max(Height(b), Height(c)) == Height(c);
    assert Height(c) <= Height(a) <= Height(c) + 1;
    assert Max(Height(a), Height(b)) == Height(a);
    assert Inorder(RotateLeft(t)) == Inorder(t);
    assert Cached(RotateLeft(t));
    assert Abs(Height(MakeNode(a, x, b)) - Height(c)) <= 1;
    assert Balanced(RotateLeft(t));
  }

  lemma ValidChildren(t: AVL)
    requires t.Node? && Valid(t)
    ensures Valid(t.left) && Valid(t.right)
  {
    assert Cached(t.left) && Cached(t.right);
    assert Balanced(t.left) && Balanced(t.right);
    var Node(l, v, _, r) := t;
    forall i, j | 0 <= i < j < |Inorder(l)|
      ensures Inorder(l)[i] < Inorder(l)[j]
    {
      assert Inorder(t)[i] == Inorder(l)[i] && Inorder(t)[j] == Inorder(l)[j];
    }
    forall i, j | 0 <= i < j < |Inorder(r)|
      ensures Inorder(r)[i] < Inorder(r)[j]
    {
      var offset := |Inorder(l)| + 1;
      assert Inorder(t)[offset + i] == Inorder(r)[i] && Inorder(t)[offset + j] == Inorder(r)[j];
    }
    assert Ordered(t.left) && Ordered(t.right);
  }

  lemma LeftRightRotationValid(t: AVL)
    requires t.Node? && t.left.Node? && t.left.right.Node? && Valid(t)
    requires Height(t.left) > Height(t.right)
    requires Height(t.left.right) > Height(t.left.left)
    requires Height(t.left.right.right) >= Height(t.left.right.left)
    requires Height(RotateLeft(t.left).left) >= Height(RotateLeft(t.left).right)
    ensures Valid(RotateLeftRight(t))
  {
    var Node(l, v, _, r) := t;
    ValidChildren(t);
    LeftRotationValid(l);
    assert Height(RotateLeft(l)) == Height(l);
    var middle := MakeNode(RotateLeft(l), v, r);
    assert Valid(middle);
    RightRotationValid(middle);
    assert RotateLeftRight(t) == RotateRight(middle);
  }

  lemma RightLeftRotationValid(t: AVL)
    requires t.Node? && t.right.Node? && t.right.left.Node? && Valid(t)
    requires Height(t.right) > Height(t.left)
    requires Height(t.right.left) > Height(t.right.right)
    requires Height(t.right.left.left) >= Height(t.right.left.right)
    requires Height(RotateRight(t.right).right) >= Height(RotateRight(t.right).left)
    ensures Valid(RotateRightLeft(t))
  {
    var Node(l, v, _, r) := t;
    ValidChildren(t);
    RightRotationValid(r);
    assert Height(RotateRight(r)) == Height(r);
    var middle := MakeNode(l, v, RotateRight(r));
    assert Valid(middle);
    LeftRotationValid(middle);
    assert RotateRightLeft(t) == RotateLeft(middle);
  }

  function Contents(s: seq<int>): set<int> { set x | x in s }

  lemma HeadLeast(s: seq<int>)
    requires Sorted(s) && s != []
    ensures forall x :: x in Contents(s) ==> s[0] <= x
  {
    forall x | x in Contents(s)
      ensures s[0] <= x
    {
      if x != s[0] {
        assert x in s[1..];
      }
    }
  }

  lemma Prepend(x: int, tail: seq<int>)
    requires Sorted(tail)
    requires forall y :: y in Contents(tail) ==> x < y
    ensures Sorted([x] + tail)
    ensures Contents([x] + tail) == Contents(tail) + {x}
  {
    if tail != [] {
      HeadLeast(tail);
      assert tail[0] in Contents(tail);
      assert x < tail[0];
    }
    forall i, j | 0 <= i < j < |tail| + 1
      ensures ([x] + tail)[i] < ([x] + tail)[j]
    {
      if i == 0 {
        assert ([x] + tail)[j] in Contents(tail);
      }
    }
    assert Contents([x] + tail) == Contents(tail) + {x};
  }

  function LowerBound(s: seq<int>, key: int): nat
    requires Sorted(s)
    ensures LowerBound(s, key) <= |s|
    ensures forall i :: 0 <= i < LowerBound(s, key) ==> s[i] < key
    ensures forall i :: LowerBound(s, key) <= i < |s| ==> s[i] >= key
  {
    if s == [] then 0
    else if s[0] >= key then
      HeadLeast(s);
      0
    else
      var bound := 1 + LowerBound(s[1..], key);
      forall i | bound <= i < |s|
        ensures s[i] >= key
      {
        assert s[1..][i - 1] == s[i];
      }
      bound
  }

  function Has(s: seq<int>, key: int): bool
    ensures Has(s, key) <==> key in Contents(s)
  {
    s != [] && (s[0] == key || Has(s[1..], key))
  }

  function Put(s: seq<int>, key: int): seq<int>
    requires Sorted(s)
    ensures Sorted(Put(s, key))
    ensures Contents(Put(s, key)) == Contents(s) + {key}
  {
    if s == [] || key < s[0] then [key] + s
    else if key == s[0] then s
    else
      var tail := Put(s[1..], key);
      HeadLeast(s);
      assert forall y :: y in Contents(tail) ==> s[0] < y;
      Prepend(s[0], tail);
      [s[0]] + tail
  }

  function Delete(s: seq<int>, key: int): seq<int>
    requires Sorted(s)
    ensures Sorted(Delete(s, key))
    ensures Contents(Delete(s, key)) == Contents(s) - {key}
  {
    if s == [] || key < s[0] then s
    else if key == s[0] then s[1..]
    else
      var tail := Delete(s[1..], key);
      HeadLeast(s);
      assert forall y :: y in Contents(tail) ==> s[0] < y;
      Prepend(s[0], tail);
      [s[0]] + tail
  }

  function Floor(s: seq<int>, key: int): (int, bool)
    requires Sorted(s)
    ensures Floor(s, key).1 ==> Floor(s, key).0 <= key && Floor(s, key).0 in Contents(s)
    ensures Floor(s, key).1 ==> forall x :: x in Contents(s) && x <= key ==> x <= Floor(s, key).0
    ensures !Floor(s, key).1 ==> forall x :: x in Contents(s) ==> x > key
  {
    if s == [] || s[0] > key then (0, false)
    else
      HeadLeast(s);
      var rest := Floor(s[1..], key);
      var result := if rest.1 then rest else (s[0], true);
      forall x | x in Contents(s) && x <= key
        ensures x <= result.0
      {
        if x != s[0] { assert x in Contents(s[1..]); }
      }
      result
  }

  function Ceil(s: seq<int>, key: int): (int, bool)
    requires Sorted(s)
    ensures Ceil(s, key).1 ==> Ceil(s, key).0 >= key && Ceil(s, key).0 in Contents(s)
    ensures Ceil(s, key).1 ==> forall x :: x in Contents(s) && x >= key ==> x >= Ceil(s, key).0
    ensures !Ceil(s, key).1 ==> forall x :: x in Contents(s) ==> x < key
  {
    if s == [] then (0, false)
    else if s[0] >= key then (s[0], true)
    else
      HeadLeast(s);
      var result := Ceil(s[1..], key);
      forall x | x in Contents(s)
        ensures (x >= key && result.1 ==> x >= result.0) && (!result.1 ==> x < key)
      {
        if x != s[0] { assert x in Contents(s[1..]); }
      }
      result
  }

  function Index(s: seq<int>, pos: int): (int, bool)
    requires Sorted(s)
    ensures Index(s, pos).1 <==> 0 <= pos < |s|
    ensures Index(s, pos).1 ==> Index(s, pos).0 == s[pos]
  {
    if 0 <= pos < |s| then (s[pos], true) else (0, false)
  }

  function Range(s: seq<int>, lo: int, hi: int): seq<int>
    requires Sorted(s)
    ensures Sorted(Range(s, lo, hi))
    ensures Contents(Range(s, lo, hi)) == set x | x in Contents(s) && lo <= x <= hi
  {
    if s == [] then []
    else if s[0] < lo then Range(s[1..], lo, hi)
    else if s[0] > hi then []
    else
      var tail := Range(s[1..], lo, hi);
      HeadLeast(s);
      assert forall y :: y in Contents(tail) ==> s[0] < y;
      Prepend(s[0], tail);
      [s[0]] + tail
  }

  function Union(a: seq<int>, b: seq<int>): seq<int>
    requires Sorted(a) && Sorted(b)
    ensures Sorted(Union(a, b))
    ensures Contents(Union(a, b)) == Contents(a) + Contents(b)
    ensures |Union(a, b)| <= |a| + |b|
    decreases |a| + |b|
  {
    if a == [] then b
    else if b == [] then a
    else if a[0] < b[0] then
      var tail := Union(a[1..], b);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> a[0] < y;
      Prepend(a[0], tail);
      [a[0]] + tail
    else if b[0] < a[0] then
      var tail := Union(a, b[1..]);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> b[0] < y;
      Prepend(b[0], tail);
      [b[0]] + tail
    else
      var tail := Union(a[1..], b[1..]);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> a[0] < y;
      Prepend(a[0], tail);
      [a[0]] + tail
  }

  function Intersect(a: seq<int>, b: seq<int>): seq<int>
    requires Sorted(a) && Sorted(b)
    ensures Sorted(Intersect(a, b))
    ensures Contents(Intersect(a, b)) == Contents(a) * Contents(b)
    decreases |a| + |b|
  {
    if a == [] || b == [] then []
    else if a[0] < b[0] then Intersect(a[1..], b)
    else if b[0] < a[0] then Intersect(a, b[1..])
    else
      var tail := Intersect(a[1..], b[1..]);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> a[0] < y;
      Prepend(a[0], tail);
      [a[0]] + tail
  }

  function Minus(a: seq<int>, b: seq<int>): seq<int>
    requires Sorted(a) && Sorted(b)
    ensures Sorted(Minus(a, b))
    ensures Contents(Minus(a, b)) == Contents(a) - Contents(b)
    decreases |a| + |b|
  {
    if a == [] then []
    else if b == [] then a
    else if a[0] < b[0] then
      var tail := Minus(a[1..], b);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> a[0] < y;
      Prepend(a[0], tail);
      [a[0]] + tail
    else if b[0] < a[0] then Minus(a, b[1..])
    else Minus(a[1..], b[1..])
  }

  function SymmetricDifference(a: seq<int>, b: seq<int>): seq<int>
    requires Sorted(a) && Sorted(b)
    ensures Sorted(SymmetricDifference(a, b))
    ensures Contents(SymmetricDifference(a, b)) == (Contents(a) - Contents(b)) + (Contents(b) - Contents(a))
    decreases |a| + |b|
  {
    if a == [] then b
    else if b == [] then a
    else if a[0] < b[0] then
      var tail := SymmetricDifference(a[1..], b);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> a[0] < y;
      Prepend(a[0], tail);
      [a[0]] + tail
    else if b[0] < a[0] then
      var tail := SymmetricDifference(a, b[1..]);
      HeadLeast(a); HeadLeast(b);
      assert forall y :: y in Contents(tail) ==> b[0] < y;
      Prepend(b[0], tail);
      [b[0]] + tail
    else SymmetricDifference(a[1..], b[1..])
  }

  function TreeHeight(n: nat): nat
    decreases n
  {
    if n == 0 then 0 else 1 + TreeHeight(n / 2)
  }

  lemma TreeHeightMonotone(a: nat, b: nat)
    requires a <= b
    ensures TreeHeight(a) <= TreeHeight(b)
    decreases b
  {
    if a == 0 {
    } else if a == b {
    } else {
      TreeHeightMonotone(a / 2, b / 2);
    }
  }

  lemma TreeHeightStep(n: nat)
    ensures TreeHeight(n + 1) <= TreeHeight(n) + 1
    decreases n
  {
    if n > 0 {
      TreeHeightMonotone(n / 2, (n + 1) / 2);
      TreeHeightStep(n / 2);
    }
  }

  function Build(s: seq<int>): AVL
    ensures Inorder(Build(s)) == s
    ensures Height(Build(s)) == TreeHeight(|s|)
    ensures Cached(Build(s))
    decreases |s|
  {
    if s == [] then Empty
    else
      var mid := |s| / 2;
      var l := Build(s[..mid]);
      var r := Build(s[mid + 1..]);
      assert TreeHeight(|s|) == 1 + TreeHeight(mid);
      TreeHeightMonotone(|s| - mid - 1, mid);
      MakeNode(l, s[mid], r)
  }

  lemma BuildValid(s: seq<int>)
    requires Sorted(s)
    ensures Valid(Build(s))
    decreases |s|
  {
    if s != [] {
      var mid := |s| / 2;
      BuildValid(s[..mid]);
      BuildValid(s[mid + 1..]);
      var l := Build(s[..mid]);
      var r := Build(s[mid + 1..]);
      TreeHeightMonotone(|s| - mid - 1, mid);
      if |s| % 2 == 0 {
        assert |s| - mid - 1 + 1 == mid;
        TreeHeightStep(|s| - mid - 1);
      }
      assert Abs(Height(l) - Height(r)) <= 1;
      assert Ordered(Build(s));
    }
  }
}
