module BTree {
  datatype Tree = Leaf(keys: seq<int>) | Node(keys: seq<int>, children: seq<Tree>)

  function Depth(t: Tree): nat {
    match t
    case Leaf(_) => 1
    case Node(_, children) => if children == [] then 1 else 1 + Depth(children[0])
  }

  function InorderMany(keys: seq<int>, children: seq<Tree>): seq<int>
    requires |children| == |keys| + 1
    decreases children
  {
    if keys == [] then Inorder(children[0])
    else Inorder(children[0]) + [keys[0]] + InorderMany(keys[1..], children[1..])
  }

  function Inorder(t: Tree): seq<int> {
    match t
    case Leaf(keys) => keys
    case Node(keys, children) => if |children| == |keys| + 1 then InorderMany(keys, children) else keys
  }

  predicate Increasing(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] < xs[j]
  }

  predicate ChildDepths(children: seq<Tree>) {
    |children| > 0 && forall i :: 0 <= i < |children| ==> Depth(children[i]) == Depth(children[0])
  }

  predicate Shape(t: Tree, minimum: nat, maximum: nat) {
    match t
    case Leaf(keys) => minimum <= |keys| <= maximum
    case Node(keys, children) =>
      minimum <= |keys| <= maximum && |children| == |keys| + 1 && ChildDepths(children) &&
      forall i :: 0 <= i < |children| ==> Shape(children[i], minimum, maximum)
  }

  predicate Valid(t: Tree, minimum: nat, maximum: nat) {
    Shape(t, minimum, maximum) && Increasing(Inorder(t))
  }

  predicate RootValid(t: Tree, minimum: nat, maximum: nat) {
    Increasing(Inorder(t)) &&
    match t
    case Leaf(keys) => 1 <= |keys| <= maximum
    case Node(keys, children) =>
      1 <= |keys| <= maximum && |children| == |keys| + 1 && ChildDepths(children) &&
      forall i :: 0 <= i < |children| ==> Valid(children[i], minimum, maximum)
  }

  datatype Split = Split(left: Tree, median: int, right: Tree)

  function SplitAt(t: Tree, mid: nat): Split
    requires t.Node? ==> |t.children| == |t.keys| + 1
    requires mid < |t.keys|
  {
    if t.Leaf? then Split(Leaf(t.keys[..mid]), t.keys[mid], Leaf(t.keys[mid+1..]))
    else Split(Node(t.keys[..mid], t.children[..mid+1]), t.keys[mid],
      Node(t.keys[mid+1..], t.children[mid+1..]))
  }

  lemma SplitLeafInorder(keys: seq<int>, mid: nat)
    requires mid < |keys|
    ensures SplitAt(Leaf(keys), mid).left == Leaf(keys[..mid])
    ensures SplitAt(Leaf(keys), mid).median == keys[mid]
    ensures SplitAt(Leaf(keys), mid).right == Leaf(keys[mid+1..])
    ensures Inorder(SplitAt(Leaf(keys), mid).left) + [keys[mid]] +
      Inorder(SplitAt(Leaf(keys), mid).right) == keys
  {}

  lemma InorderManySplit(keys: seq<int>, children: seq<Tree>, mid: nat)
    requires |children| == |keys| + 1
    requires mid < |keys|
    ensures InorderMany(keys[..mid], children[..mid+1]) + [keys[mid]] +
      InorderMany(keys[mid+1..], children[mid+1..]) == InorderMany(keys, children)
    decreases keys
  {
    if mid == 0 {
      assert keys == [keys[0]] + keys[1..];
      assert children == [children[0]] + children[1..];
    } else {
      InorderManySplit(keys[1..], children[1..], mid - 1);
      assert keys[..mid] == [keys[0]] + keys[1..][..mid-1];
      assert children[..mid+1] == [children[0]] + children[1..][..mid];
      assert keys[mid+1..] == keys[1..][mid..];
      assert children[mid+1..] == children[1..][mid..];
    }
  }

  lemma SplitAtInorder(t: Tree, mid: nat)
    requires t.Node? ==> |t.children| == |t.keys| + 1
    requires mid < |t.keys|
    ensures Inorder(SplitAt(t, mid).left) + [t.keys[mid]] +
      Inorder(SplitAt(t, mid).right) == Inorder(t)
  {
    if t.Node? {
      InorderManySplit(t.keys, t.children, mid);
    }
  }

  lemma SplitAtSorted(t: Tree, mid: nat)
    requires t.Node? ==> |t.children| == |t.keys| + 1
    requires mid < |t.keys|
    requires Increasing(Inorder(t))
    ensures Increasing(Inorder(SplitAt(t, mid).left))
    ensures Increasing(Inorder(SplitAt(t, mid).right))
    ensures forall x :: x in Inorder(SplitAt(t, mid).left) ==> x < SplitAt(t, mid).median
    ensures forall x :: x in Inorder(SplitAt(t, mid).right) ==> SplitAt(t, mid).median < x
  {
    SplitAtInorder(t, mid);
    var s := SplitAt(t, mid);
    var all := Inorder(s.left) + [s.median] + Inorder(s.right);
    assert all == Inorder(t);
    assert forall i :: 0 <= i < |Inorder(s.left)| ==> Inorder(s.left)[i] == all[i];
    assert forall i :: 0 <= i < |Inorder(s.right)| ==> Inorder(s.right)[i] == all[|Inorder(s.left)|+1+i];
    assert all[|Inorder(s.left)|] == s.median;
    forall x | x in Inorder(s.left)
      ensures x < s.median
    {
      var i :| 0 <= i < |Inorder(s.left)| && Inorder(s.left)[i] == x;
      assert all[i] < all[|Inorder(s.left)|];
    }
    forall x | x in Inorder(s.right)
      ensures s.median < x
    {
      var i :| 0 <= i < |Inorder(s.right)| && Inorder(s.right)[i] == x;
      assert all[|Inorder(s.left)|] < all[|Inorder(s.left)|+1+i];
    }
  }

  lemma SplitAtShape(t: Tree, mid: nat, minimum: nat, maximum: nat)
    requires Shape(t, minimum, maximum + 1)
    requires t.Node? ==> forall i :: 0 <= i < |t.children| ==> Shape(t.children[i], minimum, maximum)
    requires minimum <= mid && minimum <= |t.keys| - mid - 1
    ensures Shape(SplitAt(t, mid).left, minimum, maximum)
    ensures Shape(SplitAt(t, mid).right, minimum, maximum)
    ensures Depth(SplitAt(t, mid).left) == Depth(t)
    ensures Depth(SplitAt(t, mid).right) == Depth(t)
  {
    if t.Node? {
      assert ChildDepths(t.children[..mid+1]);
      assert ChildDepths(t.children[mid+1..]);
      assert Depth(SplitAt(t, mid).left) == 1 + Depth(t.children[0]);
      assert Depth(SplitAt(t, mid).right) == 1 + Depth(t.children[mid+1]);
    }
  }

  function Promote(split: Split): Tree {
    Node([split.median], [split.left, split.right])
  }

  lemma IncreasingJoin(left: seq<int>, median: int, right: seq<int>)
    requires Increasing(left) && Increasing(right)
    requires forall x :: x in left ==> x < median
    requires forall x :: x in right ==> median < x
    ensures Increasing(left + [median] + right)
  {
    var all := left + [median] + right;
    forall i, j | 0 <= i < j < |all|
      ensures all[i] < all[j]
    {
      if j < |left| {
        assert all[i] == left[i] && all[j] == left[j];
      } else if i < |left| {
        assert all[i] == left[i];
        assert left[i] in left;
        if j == |left| {
          assert all[j] == median;
        } else {
          assert all[j] == right[j-|left|-1];
          assert right[j-|left|-1] in right;
        }
      } else if i == |left| {
        assert all[i] == median && all[j] == right[j-|left|-1];
        assert right[j-|left|-1] in right;
      } else {
        assert all[i] == right[i-|left|-1] && all[j] == right[j-|left|-1];
      }
    }
  }

  lemma PromoteValid(t: Tree, mid: nat, minimum: nat, maximum: nat)
    requires maximum >= 1
    requires Valid(t, minimum, maximum + 1)
    requires t.Node? ==> forall i :: 0 <= i < |t.children| ==> Valid(t.children[i], minimum, maximum)
    requires minimum <= mid && minimum <= |t.keys| - mid - 1
    ensures RootValid(Promote(SplitAt(t, mid)), minimum, maximum)
    ensures Inorder(Promote(SplitAt(t, mid))) == Inorder(t)
  {
    SplitAtInorder(t, mid);
    SplitAtSorted(t, mid);
    SplitAtShape(t, mid, minimum, maximum);
    IncreasingJoin(Inorder(SplitAt(t, mid).left), t.keys[mid], Inorder(SplitAt(t, mid).right));
    var s := SplitAt(t, mid);
    var p := Promote(s);
    assert ChildDepths(p.children);
    assert Valid(p.children[0], minimum, maximum) && Valid(p.children[1], minimum, maximum);
    assert p == Node([s.median], [s.left, s.right]);
    assert |p.keys| == 1 && |p.children| == 2;
    assert Inorder(p) == InorderMany([s.median], [s.left, s.right]);
    assert InorderMany([s.median], [s.left, s.right]) == Inorder(s.left) + [s.median] + Inorder(s.right);
    assert RootValid(p, minimum, maximum);
    assert Inorder(p) == Inorder(s.left) + [s.median] + Inorder(s.right);
  }

  function Merge(left: Tree, median: int, right: Tree): Tree {
    if left.Leaf? && right.Leaf? then Leaf(left.keys + [median] + right.keys)
    else if left.Node? && right.Node? then
      Node(left.keys + [median] + right.keys, left.children + right.children)
    else Leaf([])
  }

  lemma MergeInorderMany(leftKeys: seq<int>, leftChildren: seq<Tree>, median: int,
      rightKeys: seq<int>, rightChildren: seq<Tree>)
    requires |leftChildren| == |leftKeys| + 1
    requires |rightChildren| == |rightKeys| + 1
    ensures InorderMany(leftKeys + [median] + rightKeys, leftChildren + rightChildren) ==
      InorderMany(leftKeys, leftChildren) + [median] + InorderMany(rightKeys, rightChildren)
  {
    var keys := leftKeys + [median] + rightKeys;
    var children := leftChildren + rightChildren;
    InorderManySplit(keys, children, |leftKeys|);
    assert keys[..|leftKeys|] == leftKeys;
    assert children[..|leftKeys|+1] == leftChildren;
    assert keys[|leftKeys|] == median;
    assert keys[|leftKeys|+1..] == rightKeys;
    assert children[|leftKeys|+1..] == rightChildren;
  }

  lemma MergeValid(left: Tree, median: int, right: Tree, minimum: nat, maximum: nat)
    requires 2 * minimum + 1 <= maximum
    requires Valid(left, minimum, maximum) && Valid(right, minimum, maximum)
    requires |left.keys| == minimum && |right.keys| == minimum
    requires Depth(left) == Depth(right)
    requires (left.Leaf? && right.Leaf?) || (left.Node? && right.Node?)
    requires forall x :: x in Inorder(left) ==> x < median
    requires forall x :: x in Inorder(right) ==> median < x
    ensures Valid(Merge(left, median, right), minimum, maximum)
    ensures Inorder(Merge(left, median, right)) == Inorder(left) + [median] + Inorder(right)
  {
    IncreasingJoin(Inorder(left), median, Inorder(right));
    if left.Leaf? {
      assert Inorder(Merge(left, median, right)) == left.keys + [median] + right.keys;
    } else {
      MergeInorderMany(left.keys, left.children, median, right.keys, right.children);
      assert ChildDepths(left.children + right.children);
      assert |Merge(left, median, right).children| == |Merge(left, median, right).keys| + 1;
      assert Shape(Merge(left, median, right), minimum, maximum);
      assert Inorder(Merge(left, median, right)) == Inorder(left) + [median] + Inorder(right);
    }
  }

  function InsertAt(xs: seq<int>, i: nat, key: int): seq<int>
    requires i <= |xs|
  {
    xs[..i] + [key] + xs[i..]
  }

  function RemoveAt(xs: seq<int>, i: nat): seq<int>
    requires i < |xs|
  {
    xs[..i] + xs[i+1..]
  }

  lemma RedistributeSorted(xs: seq<int>, i: nat, key: int)
    requires i <= |xs| && Increasing(xs)
    requires (i == 0 || xs[i-1] < key) && (i == |xs| || key < xs[i])
    ensures Increasing(InsertAt(xs, i, key))
  {}

  function SeqPut(xs: seq<int>, key: int): seq<int>
    requires Increasing(xs)
    ensures Increasing(SeqPut(xs, key))
    ensures xs != [] && xs[0] <= key ==> SeqPut(xs, key) != [] && SeqPut(xs, key)[0] == xs[0]
    ensures forall x :: x in SeqPut(xs, key) <==> x == key || x in xs
  {
    if xs == [] then [key]
    else if key < xs[0] then [key] + xs
    else if key == xs[0] then xs
    else [xs[0]] + SeqPut(xs[1..], key)
  }

  function SeqDelete(xs: seq<int>, key: int): seq<int>
    requires Increasing(xs)
    ensures Increasing(SeqDelete(xs, key))
    ensures forall x :: x in SeqDelete(xs, key) <==> x in xs && x != key
  {
    if xs == [] then []
    else if key < xs[0] then xs
    else if key == xs[0] then xs[1..]
    else [xs[0]] + SeqDelete(xs[1..], key)
  }

  function Min(xs: seq<int>): (int, bool) {
    if xs == [] then (0, false) else (xs[0], true)
  }

  function Max(xs: seq<int>): (int, bool) {
    if xs == [] then (0, false) else (xs[|xs|-1], true)
  }
}
