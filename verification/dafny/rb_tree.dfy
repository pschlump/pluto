module RBTree {
  datatype Color = Red | Black
  datatype Tree = E | T(color: Color, left: Tree, key: int, right: Tree)

  function Inorder(t: Tree): seq<int> {
    match t
    case E => []
    case T(_, l, k, r) => Inorder(l) + [k] + Inorder(r)
  }

  function Contents(t: Tree): set<int> {
    match t
    case E => {}
    case T(_, l, k, r) => Contents(l) + {k} + Contents(r)
  }

  predicate Increasing(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] < xs[j]
  }

  predicate Sorted(t: Tree) {
    Increasing(Inorder(t))
  }

  function BlackIncrement(c: Color): nat {
    if c.Black? then 1 else 0
  }

  function BlackHeight(t: Tree): nat {
    match t
    case E => 1
    case T(c, l, _, _) => BlackIncrement(c) + BlackHeight(l)
  }

  predicate EqualBlackHeight(t: Tree) {
    match t
    case E => true
    case T(_, l, _, r) =>
      BlackHeight(l) == BlackHeight(r) &&
      EqualBlackHeight(l) && EqualBlackHeight(r)
  }

  predicate RootBlack(t: Tree) {
    t.E? || t.color.Black?
  }

  predicate NoRedRed(t: Tree) {
    match t
    case E => true
    case T(c, l, _, r) =>
      (c.Red? ==> RootBlack(l) && RootBlack(r)) &&
      NoRedRed(l) && NoRedRed(r)
  }

  predicate RB(t: Tree) {
    EqualBlackHeight(t) && NoRedRed(t)
  }

  predicate Valid(t: Tree) {
    Sorted(t) && RB(t) && RootBlack(t)
  }

  function RotateLeft(t: Tree): Tree
    requires t.T? && t.right.T?
  {
    T(t.right.color,
      T(t.color, t.left, t.key, t.right.left),
      t.right.key,
      t.right.right)
  }

  function RotateRight(t: Tree): Tree
    requires t.T? && t.left.T?
  {
    T(t.left.color,
      t.left.left,
      t.left.key,
      T(t.color, t.left.right, t.key, t.right))
  }

  lemma RotateLeftShape(t: Tree)
    requires t.T? && t.right.T?
    ensures Inorder(RotateLeft(t)) == Inorder(t)
    ensures Contents(RotateLeft(t)) == Contents(t)
  {}

  lemma RotateRightShape(t: Tree)
    requires t.T? && t.left.T?
    ensures Inorder(RotateRight(t)) == Inorder(t)
    ensures Contents(RotateRight(t)) == Contents(t)
  {}

  function RotateLeftRecolor(t: Tree): Tree
    requires t.T? && t.right.T?
  {
    T(Black,
      T(Red, t.left, t.key, t.right.left),
      t.right.key,
      t.right.right)
  }

  function RotateRightRecolor(t: Tree): Tree
    requires t.T? && t.left.T?
  {
    T(Black,
      t.left.left,
      t.left.key,
      T(Red, t.left.right, t.key, t.right))
  }

  lemma RotateLeftRecolorValid(t: Tree)
    requires t.T? && t.right.T?
    requires t.color.Black? && t.right.color.Red?
    requires Valid(t) && RootBlack(t.left)
    ensures Inorder(RotateLeftRecolor(t)) == Inorder(t)
    ensures Valid(RotateLeftRecolor(t))
  {
    RotateLeftShape(t);
    assert Inorder(RotateLeftRecolor(t)) == Inorder(RotateLeft(t));
    assert EqualBlackHeight(t);
    assert EqualBlackHeight(t.right);
    assert NoRedRed(t.right);
    assert BlackHeight(t.left) == BlackHeight(t.right.left);
    assert BlackHeight(t.right.left) == BlackHeight(t.right.right);
    assert EqualBlackHeight(t.left);
    assert EqualBlackHeight(t.right.left);
    assert EqualBlackHeight(t.right.right);
    assert NoRedRed(t.left);
    assert NoRedRed(t.right.left);
    assert NoRedRed(t.right.right);
    assert RootBlack(t.right.left);
    assert RootBlack(t.right.right);
    assert EqualBlackHeight(RotateLeftRecolor(t).left);
    assert NoRedRed(RotateLeftRecolor(t).left);
    assert Valid(RotateLeftRecolor(t));
  }

  lemma RotateRightRecolorValid(t: Tree)
    requires t.T? && t.left.T?
    requires t.color.Black? && t.left.color.Red?
    requires Valid(t) && RootBlack(t.right)
    ensures Inorder(RotateRightRecolor(t)) == Inorder(t)
    ensures Valid(RotateRightRecolor(t))
  {
    RotateRightShape(t);
    assert Inorder(RotateRightRecolor(t)) == Inorder(RotateRight(t));
    assert EqualBlackHeight(t);
    assert EqualBlackHeight(t.left);
    assert NoRedRed(t.left);
    assert BlackHeight(t.left) == BlackHeight(t.left.left);
    assert BlackHeight(t.right) == BlackHeight(t.left.right);
    assert BlackHeight(t.left.left) == BlackHeight(t.left.right);
    assert EqualBlackHeight(t.right);
    assert EqualBlackHeight(t.left.left);
    assert EqualBlackHeight(t.left.right);
    assert NoRedRed(t.right);
    assert NoRedRed(t.left.left);
    assert NoRedRed(t.left.right);
    assert RootBlack(t.left.left);
    assert RootBlack(t.left.right);
    assert EqualBlackHeight(RotateRightRecolor(t).right);
    assert NoRedRed(RotateRightRecolor(t).right);
    assert Valid(RotateRightRecolor(t));
  }

  lemma BlackenRoot(t: Tree)
    requires t.T? && Sorted(t) && RB(t)
    ensures Valid(T(Black, t.left, t.key, t.right))
  {}

  function Elements(xs: seq<int>): set<int> { set x | x in xs }

  lemma HeadLeast(xs: seq<int>)
    requires Increasing(xs) && xs != []
    ensures forall x :: x in Elements(xs) ==> xs[0] <= x
  {
    forall x | x in Elements(xs)
      ensures xs[0] <= x
    {
      if x != xs[0] { assert x in xs[1..]; }
    }
  }

  lemma Prepend(x: int, tail: seq<int>)
    requires Increasing(tail)
    requires forall y :: y in Elements(tail) ==> x < y
    ensures Increasing([x] + tail)
    ensures Elements([x] + tail) == Elements(tail) + {x}
  {
    if tail != [] {
      HeadLeast(tail);
      assert tail[0] in Elements(tail);
      assert x < tail[0];
    }
    forall i, j | 0 <= i < j < |tail| + 1
      ensures ([x] + tail)[i] < ([x] + tail)[j]
    {
      if i == 0 { assert ([x] + tail)[j] in Elements(tail); }
    }
  }

  function SeqDelete(xs: seq<int>, key: int): seq<int>
    requires Increasing(xs)
    ensures Increasing(SeqDelete(xs, key))
    ensures Elements(SeqDelete(xs, key)) == Elements(xs) - {key}
  {
    if xs == [] || key < xs[0] then xs
    else if key == xs[0] then xs[1..]
    else
      var tail := SeqDelete(xs[1..], key);
      HeadLeast(xs);
      assert forall y :: y in Elements(tail) ==> xs[0] < y;
      Prepend(xs[0], tail);
      [xs[0]] + tail
  }

  function SeqPut(xs: seq<int>, key: int): seq<int>
    requires Increasing(xs)
    ensures Increasing(SeqPut(xs, key))
    ensures Elements(SeqPut(xs, key)) == Elements(xs) + {key}
  {
    if xs == [] || key < xs[0] then [key] + xs
    else if key == xs[0] then xs
    else
      var tail := SeqPut(xs[1..], key);
      HeadLeast(xs);
      assert forall y :: y in Elements(tail) ==> xs[0] < y;
      Prepend(xs[0], tail);
      [xs[0]] + tail
  }

  function Min(xs: seq<int>): (int, bool) {
    if xs == [] then (0, false) else (xs[0], true)
  }

  function Max(xs: seq<int>): (int, bool) {
    if xs == [] then (0, false) else (xs[|xs|-1], true)
  }
}
