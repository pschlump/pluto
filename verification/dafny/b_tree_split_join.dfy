include "b_tree.dfy"

module BTreeSplitJoin {
  import BTree

  function LowerBound(xs: seq<int>, pivot: int): nat
    requires BTree.Increasing(xs)
    ensures LowerBound(xs, pivot) <= |xs|
    decreases xs
  {
    if xs == [] || pivot <= xs[0] then 0
    else 1 + LowerBound(xs[1..], pivot)
  }

  lemma LowerBoundCorrect(xs: seq<int>, pivot: int)
    requires BTree.Increasing(xs)
    ensures forall x :: x in xs[..LowerBound(xs, pivot)] ==> x < pivot
    ensures forall x :: x in xs[LowerBound(xs, pivot)..] ==> x >= pivot
    decreases xs
  {
    if xs == [] || pivot <= xs[0] {
    } else {
      LowerBoundCorrect(xs[1..], pivot);
      assert xs[..LowerBound(xs, pivot)] == [xs[0]] + xs[1..][..LowerBound(xs[1..], pivot)];
      assert xs[LowerBound(xs, pivot)..] == xs[1..][LowerBound(xs[1..], pivot)..];
      forall x | x in xs[..LowerBound(xs, pivot)]
        ensures x < pivot
      {
        if x == xs[0] {
          assert x < pivot;
        } else {
          assert x in xs[1..][..LowerBound(xs[1..], pivot)];
        }
      }
    }
  }

  datatype KeySplit = KeySplit(left: seq<int>, right: seq<int>)

  function SplitKeys(xs: seq<int>, pivot: int): KeySplit
    requires BTree.Increasing(xs)
  {
    KeySplit(xs[..LowerBound(xs, pivot)], xs[LowerBound(xs, pivot)..])
  }

  lemma SplitKeysCorrect(xs: seq<int>, pivot: int)
    requires BTree.Increasing(xs)
    ensures SplitKeys(xs, pivot).left + SplitKeys(xs, pivot).right == xs
    ensures BTree.Increasing(SplitKeys(xs, pivot).left)
    ensures BTree.Increasing(SplitKeys(xs, pivot).right)
    ensures forall x :: x in SplitKeys(xs, pivot).left ==> x < pivot
    ensures forall x :: x in SplitKeys(xs, pivot).right ==> x >= pivot
  {
    LowerBoundCorrect(xs, pivot);
  }

  lemma IncreasingConcat(a: seq<int>, b: seq<int>)
    requires BTree.Increasing(a) && BTree.Increasing(b)
    requires forall x, y :: x in a && y in b ==> x < y
    ensures BTree.Increasing(a + b)
  {
    forall i, j | 0 <= i < j < |a + b|
      ensures (a + b)[i] < (a + b)[j]
    {
      if j < |a| {
      } else if i < |a| {
        assert (a + b)[i] in a;
        assert (a + b)[j] in b;
      } else {
        assert (a + b)[i] == b[i-|a|];
        assert (a + b)[j] == b[j-|a|];
      }
    }
  }

  function JoinKeys(left: seq<int>, right: seq<int>): seq<int>
  {
    left + right
  }

  lemma JoinKeysCorrect(left: seq<int>, right: seq<int>)
    requires BTree.Increasing(left) && BTree.Increasing(right)
    requires forall x, y :: x in left && y in right ==> x < y
    ensures JoinKeys(left, right) == left + right
    ensures BTree.Increasing(JoinKeys(left, right))
    ensures forall x :: x in JoinKeys(left, right) <==> x in left || x in right
  {
    IncreasingConcat(left, right);
  }

  function JoinEqualHeight(left: BTree.Tree, median: int, right: BTree.Tree): BTree.Tree
  {
    BTree.Node([median], [left, right])
  }

  lemma JoinEqualHeightCorrect(left: BTree.Tree, median: int, right: BTree.Tree, minimum: nat, maximum: nat)
    requires maximum >= 1
    requires BTree.Valid(left, minimum, maximum) && BTree.Valid(right, minimum, maximum)
    requires BTree.Depth(left) == BTree.Depth(right)
    requires BTree.Increasing(BTree.Inorder(left) + [median] + BTree.Inorder(right))
    ensures BTree.Inorder(JoinEqualHeight(left, median, right)) ==
      BTree.Inorder(left) + [median] + BTree.Inorder(right)
    ensures BTree.Depth(JoinEqualHeight(left, median, right)) == BTree.Depth(left) + 1
    ensures BTree.RootValid(JoinEqualHeight(left, median, right), minimum, maximum)
  {
    assert BTree.InorderMany([median], [left, right]) ==
      BTree.Inorder(left) + [median] + BTree.Inorder(right);
    assert BTree.ChildDepths([left, right]);
  }

  lemma SplitJoinRoundTrip(xs: seq<int>, pivot: int)
    requires BTree.Increasing(xs)
    ensures JoinKeys(SplitKeys(xs, pivot).left, SplitKeys(xs, pivot).right) == xs
  {
    SplitKeysCorrect(xs, pivot);
  }
}
