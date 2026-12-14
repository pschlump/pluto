// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 9 Dafny model for pluto/hash_tab_bt (hash_tab_bt/hash_tab_bt.go,
// capabilities.go, iter.go): the fixed-bucket hash table whose buckets are
// binary search trees (pluto/binary_tree) ordered by a caller-supplied
// comparison function cmp whose equality relation (cmp(a, b) == 0) agrees
// with hash.
//
// Proves, for a table whose buckets are valid BSTs ordered by a strict weak
// order cmp agreeing with hash, with each element in the bucket its hash picks:
//   - Every bucket tree stays strictly sorted in-order under cmp (and
//     therefore distinct under cmp == 0);
//   - TreeSearch, TreeInsert (in-place replacement preserving shape on cmp == 0)
//     and TreeDelete (including two-children in-order successor promotion via
//     TreeDeleteMin) match the bucket's sorted sequence specification;
//   - Insert replaces an equal element in place or inserts into its bucket
//     BST: afterwards the store answers the item for its class and preserves
//     every other class; `added` says which happened;
//   - Search answers the store's element equal to the probe, or None;
//   - Delete removes the element equal to the probe from its bucket BST,
//     leaving every other class unchanged; `found` says whether there was one;
//   - Len, Length, IsEmpty, Contains, ContainsSlice, ContainsAny, Slice and
//     Equal are the store's size, emptiness, membership, contents and set
//     equality;
//   - Truncate empties every bucket tree; Clone rebuilds each bucket tree
//     from its in-order sequence into a fresh independent table holding the
//     same per-bucket sorted sequences;
//   - InsertSlice, InsertIter, DeleteSlice and DeleteFunc satisfy their
//     sequential-application laws;
//   - Walk, All and Values visit every element in bucket order, ascending
//     per cmp within each bucket, stopping at the first refusal.
//
// Not modelled: a nil table and the zero value (Go's read-only empty
// tables), the constructors' and Insert's panics, String/StringFunc, Dump,
// and JSON marshaling.  Trees are modelled as algebraic values rather than
// heap-allocated pointers; pluto/binary_tree itself is verified in
// verification/dafny/binary_tree.dfy.

include "hash_specs.dfy"

module HashTabBtModel {
  import opened HashSpecs

  // -------------------------------------------------------------------------
  // 1. Strict weak ordering and its induced equivalence relation
  // -------------------------------------------------------------------------

  ghost predicate {:opaque} StrictWeakOrder<T(!new)>(cmp: (T, T) -> int) {
    (forall x :: cmp(x, x) == 0) &&
    (forall x, y :: cmp(x, y) < 0 <==> cmp(y, x) > 0) &&
    (forall x, y, z :: cmp(x, y) <= 0 && cmp(y, z) <= 0 ==> cmp(x, z) <= 0)
  }

  function EqOf<T(!new)>(cmp: (T, T) -> int): (T, T) -> bool {
    (a: T, b: T) => cmp(a, b) == 0
  }

  lemma CmpRefl<T(!new)>(cmp: (T, T) -> int, x: T)
    requires StrictWeakOrder(cmp)
    ensures cmp(x, x) == 0
  {
    reveal StrictWeakOrder();
  }

  lemma CmpSym<T(!new)>(cmp: (T, T) -> int, x: T, y: T)
    requires StrictWeakOrder(cmp)
    ensures cmp(x, y) < 0 <==> cmp(y, x) > 0
    ensures cmp(x, y) == 0 <==> cmp(y, x) == 0
  {
    reveal StrictWeakOrder();
    if cmp(x, y) == 0 {
      assert !(cmp(x, y) < 0) && !(cmp(x, y) > 0);
      assert !(cmp(y, x) > 0) && !(cmp(y, x) < 0);
    }
    if cmp(y, x) == 0 {
      assert !(cmp(y, x) < 0) && !(cmp(y, x) > 0);
      assert !(cmp(x, y) > 0) && !(cmp(x, y) < 0);
    }
  }

  lemma CmpLtLe<T(!new)>(cmp: (T, T) -> int, x: T, y: T, z: T)
    requires StrictWeakOrder(cmp) && cmp(x, y) < 0 && cmp(y, z) <= 0
    ensures cmp(x, z) < 0
  {
    reveal StrictWeakOrder();
    assert cmp(x, z) <= 0;
    if cmp(x, z) == 0 {
      CmpSym(cmp, x, z);
      assert cmp(y, x) <= 0;
      assert cmp(y, x) > 0;
    }
  }

  lemma CmpLeLt<T(!new)>(cmp: (T, T) -> int, x: T, y: T, z: T)
    requires StrictWeakOrder(cmp) && cmp(x, y) <= 0 && cmp(y, z) < 0
    ensures cmp(x, z) < 0
  {
    reveal StrictWeakOrder();
    assert cmp(x, z) <= 0;
    if cmp(x, z) == 0 {
      CmpSym(cmp, x, z);
      assert cmp(z, y) <= 0;
      assert cmp(z, y) > 0;
    }
  }

  lemma CmpEqTrans<T(!new)>(cmp: (T, T) -> int, x: T, y: T, z: T)
    requires StrictWeakOrder(cmp) && cmp(x, y) == 0 && cmp(y, z) == 0
    ensures cmp(x, z) == 0
  {
    reveal StrictWeakOrder();
    assert cmp(x, z) <= 0;
    CmpSym(cmp, x, y);
    CmpSym(cmp, y, z);
    assert cmp(z, x) <= 0;
    assert !(cmp(x, z) < 0);
  }

  lemma OrderIsEq<T(!new)>(cmp: (T, T) -> int)
    requires StrictWeakOrder(cmp)
    ensures IsEq(EqOf(cmp))
  {
    reveal StrictWeakOrder();
    var eq := EqOf(cmp);
    forall x, y
      ensures eq(x, y) ==> eq(y, x)
    {
      CmpSym(cmp, x, y);
    }
    forall x, y, z | eq(x, y) && eq(y, z)
      ensures eq(x, z)
    {
      assert cmp(x, z) <= 0;
      CmpSym(cmp, x, y);
      CmpSym(cmp, y, z);
      assert cmp(z, x) <= 0;
      assert !(cmp(x, z) < 0);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Strictly sorted sequences and BST buckets
  // -------------------------------------------------------------------------

  ghost predicate Sorted<T(!new)>(cmp: (T, T) -> int, s: seq<T>) {
    forall i, j :: 0 <= i < j < |s| ==> cmp(s[i], s[j]) < 0
  }

  lemma SortedIsDistinct<T(!new)>(cmp: (T, T) -> int, s: seq<T>)
    requires Sorted(cmp, s)
    ensures Distinct(EqOf(cmp), s)
  {}

  lemma SortedSplit<T(!new)>(cmp: (T, T) -> int, l: seq<T>, d: T, r: seq<T>)
    requires Sorted(cmp, l + [d] + r)
    ensures Sorted(cmp, l) && Sorted(cmp, r)
    ensures forall x {:trigger x in l} :: x in l ==> cmp(x, d) < 0
    ensures forall y {:trigger y in r} :: y in r ==> cmp(d, y) < 0
  {
    var s := l + [d] + r;
    forall i, j | 0 <= i < j < |l|
      ensures cmp(l[i], l[j]) < 0
    {
      assert s[i] == l[i] && s[j] == l[j];
    }
    forall i, j | 0 <= i < j < |r|
      ensures cmp(r[i], r[j]) < 0
    {
      assert s[|l| + 1 + i] == r[i] && s[|l| + 1 + j] == r[j];
    }
    forall x | x in l
      ensures cmp(x, d) < 0
    {
      InHasIndex(l, x);
      var i: nat :| i < |l| && l[i] == x;
      assert s[i] == x && s[|l|] == d;
    }
    forall y | y in r
      ensures cmp(d, y) < 0
    {
      InHasIndex(r, y);
      var j: nat :| j < |r| && r[j] == y;
      assert s[|l|] == d && s[|l| + 1 + j] == y;
    }
  }

  lemma SortedJoin<T(!new)>(cmp: (T, T) -> int, l: seq<T>, d: T, r: seq<T>)
    requires StrictWeakOrder(cmp)
    requires Sorted(cmp, l) && Sorted(cmp, r)
    requires forall x {:trigger x in l} :: x in l ==> cmp(x, d) < 0
    requires forall y {:trigger y in r} :: y in r ==> cmp(d, y) < 0
    ensures Sorted(cmp, l + [d] + r)
  {
    var s := l + [d] + r;
    forall i, j | 0 <= i < j < |s|
      ensures cmp(s[i], s[j]) < 0
    {
      if j < |l| {
        assert s[i] == l[i] && s[j] == l[j];
      } else if j == |l| {
        assert s[i] in l && s[j] == d;
      } else if i < |l| {
        assert s[i] in l && s[j] in r;
        CmpLtLe(cmp, s[i], d, s[j]);
      } else if i == |l| {
        assert s[i] == d && s[j] in r;
      } else {
        assert s[i] == r[i - |l| - 1] && s[j] == r[j - |l| - 1];
      }
    }
  }

  lemma SortedConcatDrop<T(!new)>(cmp: (T, T) -> int, l: seq<T>, d: T, r: seq<T>)
    requires Sorted(cmp, l + [d] + r)
    ensures Sorted(cmp, l + r)
  {
    var s := l + [d] + r;
    var t := l + r;
    forall i, j | 0 <= i < j < |t|
      ensures cmp(t[i], t[j]) < 0
    {
      var si := if i < |l| then i else i + 1;
      var sj := if j < |l| then j else j + 1;
      assert s[si] == t[i] && s[sj] == t[j] && si < sj;
    }
  }

  // If every element of s compares strictly less (or strictly greater) than x,
  // x's class is absent from s.
  lemma NotHasAllLt<T(!new)>(cmp: (T, T) -> int, s: seq<T>, x: T)
    requires forall y {:trigger y in s} :: y in s ==> cmp(y, x) < 0
    ensures !Has(EqOf(cmp), s, x)
  {
    var eq := EqOf(cmp);
    if Has(eq, s, x) {
      HasIndexOf(eq, s, x);
      var i := IndexOf(eq, s, x, 0);
      IndexOfSpec(eq, s, x, 0);
      assert s[i] in s;
    }
  }

  lemma NotHasAllGt<T(!new)>(cmp: (T, T) -> int, s: seq<T>, x: T)
    requires StrictWeakOrder(cmp)
    requires forall y {:trigger y in s} :: y in s ==> cmp(x, y) < 0
    ensures !Has(EqOf(cmp), s, x)
  {
    var eq := EqOf(cmp);
    if Has(eq, s, x) {
      HasIndexOf(eq, s, x);
      var i := IndexOf(eq, s, x, 0);
      IndexOfSpec(eq, s, x, 0);
      assert s[i] in s;
      CmpSym(cmp, x, s[i]);
    }
  }

  // Algebraic BST mirroring pluto/binary_tree.
  datatype Tree<T(!new)> = Leaf | Node(data: T, left: Tree<T>, right: Tree<T>)

  function InOrder<T(!new)>(t: Tree<T>): seq<T>
    decreases t
  {
    match t
    case Leaf => []
    case Node(d, l, r) => InOrder(l) + [d] + InOrder(r)
  }

  // Go's binary_tree.Search.
  function TreeSearch<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, find: T): Option<T>
    decreases t
  {
    match t
    case Leaf => None
    case Node(d, l, r) =>
      var c := cmp(find, d);
      if c == 0 then Some(d)
      else if c < 0 then TreeSearch(cmp, l, find)
      else TreeSearch(cmp, r, find)
  }

  lemma {:vcs_split_on_every_assert} TreeSearchSpec<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, find: T)
    requires StrictWeakOrder(cmp) && Sorted(cmp, InOrder(t))
    ensures TreeSearch(cmp, t, find) == Find(EqOf(cmp), InOrder(t), find)
    decreases t
  {
    var eq := EqOf(cmp);
    match t
    case Leaf =>
      FindSpec(eq, [], find);
    case Node(d, l, r) =>
      SortedSplit(cmp, InOrder(l), d, InOrder(r));
      assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
      FindConcat(eq, InOrder(l), [d] + InOrder(r), find);
      FindConcat(eq, [d], InOrder(r), find);
      var c := cmp(find, d);
      if c == 0 {
        CmpSym(cmp, find, d);
        assert forall y :: y in InOrder(l) ==> cmp(y, find) < 0 by {
          forall y | y in InOrder(l)
            ensures cmp(y, find) < 0
          {
            CmpLtLe(cmp, y, d, find);
          }
        }
        NotHasAllLt(cmp, InOrder(l), find);
        assert eq(d, find);
        IndexOfIs(eq, [d], find, 0);
        FindSpec(eq, [d], find);
      } else if c < 0 {
        TreeSearchSpec(cmp, l, find);
        CmpSym(cmp, find, d);
        assert !Has(eq, [d], find);
        assert forall y :: y in InOrder(r) ==> cmp(find, y) < 0 by {
          forall y | y in InOrder(r)
            ensures cmp(find, y) < 0
          {
            CmpLtLe(cmp, find, d, y);
          }
        }
        NotHasAllGt(cmp, InOrder(r), find);
        FindSpec(eq, InOrder(l), find);
        FindSpec(eq, [d], find);
        FindSpec(eq, InOrder(r), find);
      } else {
        TreeSearchSpec(cmp, r, find);
        CmpSym(cmp, find, d);
        assert cmp(d, find) < 0;
        assert forall y :: y in InOrder(l) ==> cmp(y, find) < 0 by {
          forall y | y in InOrder(l)
            ensures cmp(y, find) < 0
          {
            CmpLtLe(cmp, y, d, find);
          }
        }
        NotHasAllLt(cmp, InOrder(l), find);
        assert !Has(eq, [d], find);
      }
  }

  // Go's binary_tree.Insert: replace in place keeping shape on cmp == 0,
  // or descend left/right to a leaf.
  function TreeInsert<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, item: T): (Tree<T>, bool)
    decreases t
  {
    match t
    case Leaf => (Node(item, Leaf, Leaf), true)
    case Node(d, l, r) =>
      var c := cmp(item, d);
      if c == 0 then (Node(item, l, r), false)
      else if c < 0 then
        var res := TreeInsert(cmp, l, item);
        (Node(d, res.0, r), res.1)
      else
        var res := TreeInsert(cmp, r, item);
        (Node(d, l, res.0), res.1)
  }

  lemma {:vcs_split_on_every_assert} TreeInsertSpec<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, item: T)
    requires StrictWeakOrder(cmp) && Sorted(cmp, InOrder(t))
    ensures var res := TreeInsert(cmp, t, item);
            var t1 := res.0; var added := res.1;
            Sorted(cmp, InOrder(t1)) &&
            AddLaw(EqOf(cmp), InOrder(t), InOrder(t1), item, added) &&
            (forall y {:trigger y in InOrder(t1)} :: y in InOrder(t1) ==> cmp(y, item) == 0 || y in InOrder(t)) &&
            |InOrder(t1)| == |InOrder(t)| + (if added then 1 else 0)
    decreases t
  {
    var eq := EqOf(cmp);
    match t
    case Leaf =>
      CmpRefl(cmp, item);
      var t1 := Node(item, Leaf, Leaf);
      assert InOrder(t1) == [item];
      forall x | !eq(x, item)
        ensures Find(eq, [item], x) == Find(eq, [], x)
      {
        CmpSym(cmp, x, item);
        FindSpec(eq, [item], x);
        FindSpec(eq, [], x);
      }
      forall x | eq(x, item)
        ensures Find(eq, [item], x) == Some(item)
      {
        CmpSym(cmp, x, item);
        IndexOfIs(eq, [item], x, 0);
        FindSpec(eq, [item], x);
      }
    case Node(d, l, r) =>
      SortedSplit(cmp, InOrder(l), d, InOrder(r));
      var c := cmp(item, d);
      if c == 0 {
        var t1 := Node(item, l, r);
        CmpRefl(cmp, item);
        CmpSym(cmp, item, d);
        assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
        assert InOrder(t1) == InOrder(l) + ([item] + InOrder(r));
        assert forall x :: x in InOrder(l) ==> cmp(x, item) < 0 by {
          forall x | x in InOrder(l) ensures cmp(x, item) < 0 {
            CmpLtLe(cmp, x, d, item);
          }
        }
        assert forall y :: y in InOrder(r) ==> cmp(item, y) < 0 by {
          forall y | y in InOrder(r) ensures cmp(item, y) < 0 {
            CmpLeLt(cmp, item, d, y);
          }
        }
        SortedJoin(cmp, InOrder(l), item, InOrder(r));
        assert Has(eq, InOrder(t), item) by {
          HasFromIndex(eq, InOrder(t), |InOrder(l)|, item);
        }
        forall x
          ensures eq(x, item) ==> Find(eq, InOrder(t1), x) == Some(item)
          ensures !eq(x, item) ==> Find(eq, InOrder(t1), x) == Find(eq, InOrder(t), x)
        {
          FindConcat(eq, InOrder(l), [item] + InOrder(r), x);
          FindConcat(eq, [item], InOrder(r), x);
          FindConcat(eq, InOrder(l), [d] + InOrder(r), x);
          FindConcat(eq, [d], InOrder(r), x);
          CmpSym(cmp, x, item);
          if eq(x, item) {
            assert forall y :: y in InOrder(l) ==> cmp(y, x) < 0 by {
              forall y | y in InOrder(l) ensures cmp(y, x) < 0 {
                CmpLtLe(cmp, y, item, x);
              }
            }
            NotHasAllLt(cmp, InOrder(l), x);
            IndexOfIs(eq, [item], x, 0);
            FindSpec(eq, [item], x);
          } else {
            if eq(d, x) {
              CmpEqTrans(cmp, item, d, x);
              CmpSym(cmp, item, x);
            }
            assert !Has(eq, [item], x) && !Has(eq, [d], x);
          }
        }
      } else if c < 0 {
        TreeInsertSpec(cmp, l, item);
        var res := TreeInsert(cmp, l, item);
        var l1 := res.0;
        var added := res.1;
        var t1 := Node(d, l1, r);
        assert forall x :: x in InOrder(l1) ==> cmp(x, d) < 0 by {
          forall x | x in InOrder(l1) ensures cmp(x, d) < 0 {
            if cmp(x, item) == 0 {
              CmpLeLt(cmp, x, item, d);
            } else {
              assert x in InOrder(l);
            }
          }
        }
        SortedJoin(cmp, InOrder(l1), d, InOrder(r));
        assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
        assert InOrder(t1) == InOrder(l1) + ([d] + InOrder(r));
        CmpSym(cmp, item, d);
        assert !Has(eq, [d], item);
        assert forall y :: y in InOrder(r) ==> cmp(item, y) < 0 by {
          forall y | y in InOrder(r) ensures cmp(item, y) < 0 {
            CmpLtLe(cmp, item, d, y);
          }
        }
        NotHasAllGt(cmp, InOrder(r), item);
        FindConcat(eq, InOrder(l), [d] + InOrder(r), item);
        FindConcat(eq, [d], InOrder(r), item);
        forall x
          ensures eq(x, item) ==> Find(eq, InOrder(t1), x) == Some(item)
          ensures !eq(x, item) ==> Find(eq, InOrder(t1), x) == Find(eq, InOrder(t), x)
        {
          FindConcat(eq, InOrder(l1), [d] + InOrder(r), x);
          FindConcat(eq, InOrder(l), [d] + InOrder(r), x);
          FindSpec(eq, InOrder(l1), x);
          FindSpec(eq, InOrder(l), x);
        }
      } else {
        TreeInsertSpec(cmp, r, item);
        var res := TreeInsert(cmp, r, item);
        var r1 := res.0;
        var added := res.1;
        var t1 := Node(d, l, r1);
        CmpSym(cmp, item, d);
        assert cmp(d, item) < 0;
        assert forall y :: y in InOrder(r1) ==> cmp(d, y) < 0 by {
          forall y | y in InOrder(r1) ensures cmp(d, y) < 0 {
            if cmp(y, item) == 0 {
              CmpSym(cmp, y, item);
              CmpLtLe(cmp, d, item, y);
            } else {
              assert y in InOrder(r);
            }
          }
        }
        SortedJoin(cmp, InOrder(l), d, InOrder(r1));
        assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
        assert InOrder(t1) == InOrder(l) + ([d] + InOrder(r1));
        assert forall y :: y in InOrder(l) ==> cmp(y, item) < 0 by {
          forall y | y in InOrder(l) ensures cmp(y, item) < 0 {
            CmpLtLe(cmp, y, d, item);
          }
        }
        NotHasAllLt(cmp, InOrder(l), item);
        assert !Has(eq, [d], item);
        FindConcat(eq, InOrder(l), [d] + InOrder(r), item);
        FindConcat(eq, [d], InOrder(r), item);
        forall x
          ensures eq(x, item) ==> Find(eq, InOrder(t1), x) == Some(item)
          ensures !eq(x, item) ==> Find(eq, InOrder(t1), x) == Find(eq, InOrder(t), x)
        {
          FindConcat(eq, InOrder(l), [d] + InOrder(r1), x);
          FindConcat(eq, [d], InOrder(r1), x);
          FindConcat(eq, InOrder(l), [d] + InOrder(r), x);
          FindConcat(eq, [d], InOrder(r), x);
          if eq(x, item) {
            CmpSym(cmp, x, item);
            assert forall y :: y in InOrder(l) ==> cmp(y, x) < 0 by {
              forall y | y in InOrder(l) ensures cmp(y, x) < 0 {
                CmpLtLe(cmp, y, item, x);
              }
            }
            NotHasAllLt(cmp, InOrder(l), x);
            CmpLtLe(cmp, d, item, x);
            assert !Has(eq, [d], x);
          }
          FindSpec(eq, InOrder(r1), x);
          FindSpec(eq, InOrder(r), x);
        }
      }
  }

  // Extract the leftmost (minimum) node of a non-empty tree (the in-order
  // successor in Go's binary_tree.deleteBy).
  function TreeDeleteMin<T(!new)>(t: Tree<T>): (T, Tree<T>)
    requires t.Node?
    decreases t
  {
    match t
    case Node(d, Leaf, r) => (d, r)
    case Node(d, l, r) =>
      var res := TreeDeleteMin(l);
      (res.0, Node(d, res.1, r))
  }

  lemma TreeDeleteMinSpec<T(!new)>(t: Tree<T>)
    requires t.Node?
    ensures var res := TreeDeleteMin(t);
            InOrder(t) == [res.0] + InOrder(res.1)
    decreases t
  {
    match t
    case Node(d, Leaf, r) =>
    case Node(d, l, r) =>
      TreeDeleteMinSpec(l);
  }

  // Go's binary_tree.Delete: splice out the matching node, promoting the
  // right subtree's in-order successor in the two-children case.
  function TreeDelete<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, find: T): (Tree<T>, bool)
    decreases t
  {
    match t
    case Leaf => (Leaf, false)
    case Node(d, l, r) =>
      var c := cmp(find, d);
      if c == 0 then
        match (l, r)
        case (Leaf, _) => (r, true)
        case (_, Leaf) => (l, true)
        case (_, _) =>
          var succ := TreeDeleteMin(r);
          (Node(succ.0, l, succ.1), true)
      else if c < 0 then
        var res := TreeDelete(cmp, l, find);
        (Node(d, res.0, r), res.1)
      else
        var res := TreeDelete(cmp, r, find);
        (Node(d, l, res.0), res.1)
  }

  lemma {:vcs_split_on_every_assert} TreeDeleteSpec<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, find: T)
    requires StrictWeakOrder(cmp) && Sorted(cmp, InOrder(t))
    ensures var res := TreeDelete(cmp, t, find);
            var t1 := res.0; var found := res.1;
            Sorted(cmp, InOrder(t1)) &&
            (found <==> Has(EqOf(cmp), InOrder(t), find)) &&
            SubLaw(EqOf(cmp), InOrder(t), InOrder(t1), find) &&
            (forall y {:trigger y in InOrder(t1)} :: y in InOrder(t1) ==> y in InOrder(t)) &&
            |InOrder(t1)| == |InOrder(t)| - (if found then 1 else 0)
    decreases t
  {
    var eq := EqOf(cmp);
    match t
    case Leaf =>
      forall x
        ensures eq(x, find) ==> Find(eq, [], x) == None
        ensures !eq(x, find) ==> Find(eq, [], x) == Find(eq, [], x)
      {
        FindSpec(eq, [], x);
      }
    case Node(d, l, r) =>
      SortedSplit(cmp, InOrder(l), d, InOrder(r));
      var c := cmp(find, d);
      if c == 0 {
        var res := TreeDelete(cmp, t, find);
        var t1 := res.0;
        if l.Node? && r.Node? {
          TreeDeleteMinSpec(r);
        }
        assert InOrder(t1) == InOrder(l) + InOrder(r);
        SortedConcatDrop(cmp, InOrder(l), d, InOrder(r));
        CmpSym(cmp, find, d);
        assert Has(eq, InOrder(t), find) by {
          HasFromIndex(eq, InOrder(t), |InOrder(l)|, find);
        }
        assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
        forall x
          ensures eq(x, find) ==> Find(eq, InOrder(t1), x) == None
          ensures !eq(x, find) ==> Find(eq, InOrder(t1), x) == Find(eq, InOrder(t), x)
        {
          FindConcat(eq, InOrder(l), InOrder(r), x);
          FindConcat(eq, InOrder(l), [d] + InOrder(r), x);
          FindConcat(eq, [d], InOrder(r), x);
          if eq(x, find) {
            CmpEqTrans(cmp, x, find, d);
            CmpSym(cmp, x, d);
            assert forall y :: y in InOrder(l) ==> cmp(y, x) < 0 by {
              forall y | y in InOrder(l) ensures cmp(y, x) < 0 {
                CmpLtLe(cmp, y, d, x);
              }
            }
            assert forall y :: y in InOrder(r) ==> cmp(x, y) < 0 by {
              forall y | y in InOrder(r) ensures cmp(x, y) < 0 {
                CmpLeLt(cmp, x, d, y);
              }
            }
            NotHasAllLt(cmp, InOrder(l), x);
            NotHasAllGt(cmp, InOrder(r), x);
            FindSpec(eq, InOrder(r), x);
          } else {
            if eq(d, x) {
              CmpEqTrans(cmp, find, d, x);
              CmpSym(cmp, find, x);
            }
            assert !Has(eq, [d], x);
          }
        }
      } else if c < 0 {
        TreeDeleteSpec(cmp, l, find);
        var res := TreeDelete(cmp, l, find);
        var l1 := res.0;
        var t1 := Node(d, l1, r);
        assert forall y :: y in InOrder(l1) ==> cmp(y, d) < 0;
        SortedJoin(cmp, InOrder(l1), d, InOrder(r));
        assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
        assert InOrder(t1) == InOrder(l1) + ([d] + InOrder(r));
        CmpSym(cmp, find, d);
        assert !Has(eq, [d], find);
        assert forall y :: y in InOrder(r) ==> cmp(find, y) < 0 by {
          forall y | y in InOrder(r) ensures cmp(find, y) < 0 {
            CmpLtLe(cmp, find, d, y);
          }
        }
        NotHasAllGt(cmp, InOrder(r), find);
        FindConcat(eq, InOrder(l), [d] + InOrder(r), find);
        FindConcat(eq, [d], InOrder(r), find);
        forall x
          ensures eq(x, find) ==> Find(eq, InOrder(t1), x) == None
          ensures !eq(x, find) ==> Find(eq, InOrder(t1), x) == Find(eq, InOrder(t), x)
        {
          FindConcat(eq, InOrder(l1), [d] + InOrder(r), x);
          FindConcat(eq, InOrder(l), [d] + InOrder(r), x);
          FindSpec(eq, InOrder(l1), x);
          FindSpec(eq, InOrder(l), x);
          if eq(x, find) {
            CmpLeLt(cmp, x, find, d);
            CmpSym(cmp, x, d);
            assert !Has(eq, [d], x);
            assert forall y :: y in InOrder(r) ==> cmp(x, y) < 0 by {
              forall y | y in InOrder(r) ensures cmp(x, y) < 0 {
                CmpLtLe(cmp, x, d, y);
              }
            }
            NotHasAllGt(cmp, InOrder(r), x);
            FindConcat(eq, [d], InOrder(r), x);
            FindSpec(eq, InOrder(r), x);
          }
        }
      } else {
        TreeDeleteSpec(cmp, r, find);
        var res := TreeDelete(cmp, r, find);
        var r1 := res.0;
        var t1 := Node(d, l, r1);
        CmpSym(cmp, find, d);
        assert cmp(d, find) < 0;
        assert forall y :: y in InOrder(r1) ==> cmp(d, y) < 0;
        SortedJoin(cmp, InOrder(l), d, InOrder(r1));
        assert InOrder(t) == InOrder(l) + ([d] + InOrder(r));
        assert InOrder(t1) == InOrder(l) + ([d] + InOrder(r1));
        assert forall y :: y in InOrder(l) ==> cmp(y, find) < 0 by {
          forall y | y in InOrder(l) ensures cmp(y, find) < 0 {
            CmpLtLe(cmp, y, d, find);
          }
        }
        NotHasAllLt(cmp, InOrder(l), find);
        assert !Has(eq, [d], find);
        FindConcat(eq, InOrder(l), [d] + InOrder(r), find);
        FindConcat(eq, [d], InOrder(r), find);
        forall x
          ensures eq(x, find) ==> Find(eq, InOrder(t1), x) == None
          ensures !eq(x, find) ==> Find(eq, InOrder(t1), x) == Find(eq, InOrder(t), x)
        {
          FindConcat(eq, InOrder(l), [d] + InOrder(r1), x);
          FindConcat(eq, [d], InOrder(r1), x);
          FindConcat(eq, InOrder(l), [d] + InOrder(r), x);
          FindConcat(eq, [d], InOrder(r), x);
          FindSpec(eq, InOrder(r1), x);
          FindSpec(eq, InOrder(r), x);
          if eq(x, find) {
            CmpSym(cmp, x, find);
            CmpLtLe(cmp, d, find, x);
            assert forall y :: y in InOrder(l) ==> cmp(y, x) < 0 by {
              forall y | y in InOrder(l) ensures cmp(y, x) < 0 {
                CmpLtLe(cmp, y, d, x);
              }
            }
            NotHasAllLt(cmp, InOrder(l), x);
            assert !Has(eq, [d], x);
          }
        }
      }
  }

  // Re-inserting every element of a strictly sorted sequence into an empty
  // BST reproduces the exact same in-order sequence (used by Clone).
  function TreeFromSeq<T(!new)>(cmp: (T, T) -> int, s: seq<T>): Tree<T>
    decreases |s|
  {
    if |s| == 0 then Leaf
    else TreeInsert(cmp, TreeFromSeq(cmp, s[..|s| - 1]), s[|s| - 1]).0
  }

  lemma TreeInsertAppendMax<T(!new)>(cmp: (T, T) -> int, t: Tree<T>, x: T)
    requires StrictWeakOrder(cmp) && Sorted(cmp, InOrder(t))
    requires forall y {:trigger y in InOrder(t)} :: y in InOrder(t) ==> cmp(y, x) < 0
    ensures InOrder(TreeInsert(cmp, t, x).0) == InOrder(t) + [x]
    decreases t
  {
    match t
    case Leaf =>
    case Node(d, l, r) =>
      SortedSplit(cmp, InOrder(l), d, InOrder(r));
      assert d in InOrder(t) by {
        assert InOrder(t)[|InOrder(l)|] == d;
      }
      assert cmp(d, x) < 0;
      CmpSym(cmp, d, x);
      assert cmp(x, d) > 0;
      assert forall y :: y in InOrder(r) ==> cmp(y, x) < 0 by {
        forall y | y in InOrder(r) ensures cmp(y, x) < 0 {
          assert y in InOrder(t);
        }
      }
      TreeInsertAppendMax(cmp, r, x);
  }

  lemma TreeFromSeqSorted<T(!new)>(cmp: (T, T) -> int, s: seq<T>)
    requires StrictWeakOrder(cmp) && Sorted(cmp, s)
    ensures InOrder(TreeFromSeq(cmp, s)) == s
    decreases |s|
  {
    if |s| > 0 {
      var pre := s[..|s| - 1];
      var last := s[|s| - 1];
      assert Sorted(cmp, pre) by {
        forall i, j | 0 <= i < j < |pre| ensures cmp(pre[i], pre[j]) < 0 {
          assert pre[i] == s[i] && pre[j] == s[j];
        }
      }
      TreeFromSeqSorted(cmp, pre);
      assert forall y :: y in pre ==> cmp(y, last) < 0 by {
        forall y | y in pre ensures cmp(y, last) < 0 {
          InHasIndex(pre, y);
          var i: nat :| i < |pre| && pre[i] == y;
          assert s[i] == y && s[|s| - 1] == last;
        }
      }
      TreeInsertAppendMax(cmp, TreeFromSeq(cmp, pre), last);
      assert pre + [last] == s;
    }
  }

  // Projection from bucket trees to their in-order sequences.
  function BucketsSeq<T(!new)>(ts: seq<Tree<T>>): seq<seq<T>> {
    seq(|ts|, i requires 0 <= i < |ts| => InOrder(ts[i]))
  }

  lemma BucketsSeqUpdate<T(!new)>(ts: seq<Tree<T>>, b: nat, t1: Tree<T>)
    requires b < |ts|
    ensures BucketsSeq(ts[b := t1]) == BucketsSeq(ts)[b := InOrder(t1)]
  {}

  lemma BucketsSeqLeaves<T(!new)>(n: nat)
    ensures var e: seq<T> := [];
            BucketsSeq(seq(n, i => Leaf)) == seq(n, i => e)
  {}

  // -------------------------------------------------------------------------
  // 3. The BST-bucketed hash table
  // -------------------------------------------------------------------------

  class HashTabBt<T(!new)> {
    const cmp: (T, T) -> int
    const eq: (T, T) -> bool
    const hash: (T) -> nat
    var buckets: seq<Tree<T>>
    var length: nat

    constructor(cmp: (T, T) -> int, hash: (T) -> nat, n: nat)
      requires StrictWeakOrder(cmp) && Agrees(EqOf(cmp), hash) && n >= 5
      ensures |buckets| == n && length == 0 && this.cmp == cmp && this.hash == hash
      ensures this.eq == EqOf(cmp)
      ensures Valid() && Store() == []
    {
      this.cmp := cmp;
      this.eq := EqOf(cmp);
      this.hash := hash;
      buckets := seq(n, i => Leaf);
      length := 0;
      new;
      OrderIsEq(cmp);
      var e: seq<T> := [];
      BucketsSeqLeaves<T>(n);
      FlattenEmpties(n, e);
    }

    ghost predicate Valid()
      reads this
    {
      StrictWeakOrder(cmp) &&
      eq == EqOf(cmp) &&
      Keying(eq, hash) &&
      |buckets| >= 5 &&
      (forall b :: 0 <= b < |buckets| ==> Sorted(cmp, InOrder(buckets[b]))) &&
      length == |Flatten(BucketsSeq(buckets))| &&
      Distinct(eq, Flatten(BucketsSeq(buckets))) &&
      Placed(BucketsSeq(buckets), hash)
    }

    ghost function Store(): seq<T>
      reads this
    {
      Flatten(BucketsSeq(buckets))
    }

    // Go's Insert.
    method Insert(item: T) returns (added: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, old(Store()), x))
      ensures added <==> !Has(eq, old(Store()), item)
      ensures length == old(length) + (if added then 1 else 0)
      ensures forall k :: 0 <= k < |buckets| && k != BucketOf(hash, |buckets|, item) ==>
                      buckets[k] == old(buckets[k])
    {
      var b := BucketOf(hash, |buckets|, item);
      ghost var bs := BucketsSeq(buckets);
      TreeInsertSpec(cmp, buckets[b], item);
      var res := TreeInsert(cmp, buckets[b], item);
      var t1 := res.0;
      added := res.1;
      var c1 := InOrder(t1);
      SortedIsDistinct(cmp, c1);
      assert forall y {:trigger y in c1} :: y in c1 ==> eq(y, item) || Has(eq, bs[b], y) by {
        forall y | y in c1
          ensures eq(y, item) || Has(eq, bs[b], y)
        {
          if !eq(y, item) {
            assert y in bs[b];
            InHasIndex(bs[b], y);
            ghost var j: nat :| j < |bs[b]| && bs[b][j] == y;
            HasFromIndex(eq, bs[b], j, y);
          }
        }
      }
      assert forall y {:trigger y in c1} :: y in c1 ==> hash(y) % |bs| == b by {
        forall y | y in c1
          ensures hash(y) % |bs| == b
        {
          if eq(y, item) {
            SameBucket(eq, hash, y, item, |bs|);
          } else {
            assert y in bs[b];
          }
        }
      }
      InsertLaw(eq, hash, bs, b, c1, item, added);
      BucketsSeqUpdate(buckets, b, t1);
      buckets := buckets[b := t1];
      if added {
        length := length + 1;
      }
    }

    // Go's Search.
    method Search(find: T) returns (rv: Option<T>)
      requires Valid()
      ensures rv == Find(eq, Store(), find)
    {
      var b := BucketOf(hash, |buckets|, find);
      FindBucket(eq, hash, BucketsSeq(buckets), find);
      TreeSearchSpec(cmp, buckets[b], find);
      rv := TreeSearch(cmp, buckets[b], find);
    }

    // Go's Delete.
    method Delete(find: T) returns (found: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, find) then None else Find(eq, old(Store()), x))
      ensures found <==> Has(eq, old(Store()), find)
      ensures length == old(length) - (if found then 1 else 0)
      ensures forall k :: 0 <= k < |buckets| && k != BucketOf(hash, |buckets|, find) ==>
                      buckets[k] == old(buckets[k])
    {
      var b := BucketOf(hash, |buckets|, find);
      ghost var bs := BucketsSeq(buckets);
      HasBucket(eq, hash, bs, find);
      TreeDeleteSpec(cmp, buckets[b], find);
      var res := TreeDelete(cmp, buckets[b], find);
      var t1 := res.0;
      found := res.1;
      var c1 := InOrder(t1);
      SortedIsDistinct(cmp, c1);
      assert forall y {:trigger y in c1} :: y in c1 ==> hash(y) % |bs| == b by {
        forall y | y in c1
          ensures hash(y) % |bs| == b
        {
          assert y in bs[b];
        }
      }
      LengthUpdate(bs, b, c1);
      RemoveBucketLaw(eq, hash, bs, b, c1, find);
      BucketsSeqUpdate(buckets, b, t1);
      buckets := buckets[b := t1];
      if found {
        length := length - 1;
      }
    }

    method Len() returns (n: nat)
      requires Valid()
      ensures n == length && n == |Store()|
    {
      return length;
    }

    method Length() returns (n: nat)
      requires Valid()
      ensures n == length && n == |Store()|
    {
      return length;
    }

    method IsEmpty() returns (b: bool)
      requires Valid()
      ensures b <==> length == 0
    {
      return length == 0;
    }

    method Truncate()
      modifies this
      requires Valid()
      ensures Valid() && length == 0 && Store() == [] && |buckets| == old(|buckets|)
    {
      var n := |buckets|;
      buckets := seq(n, i => Leaf);
      length := 0;
      var e: seq<T> := [];
      BucketsSeqLeaves<T>(n);
      FlattenEmpties(n, e);
    }

    method Contains(find: T) returns (b: bool)
      requires Valid()
      ensures b <==> Has(eq, Store(), find)
    {
      var r := Search(find);
      FindSpec(eq, Store(), find);
      return r.Some?;
    }

    method Slice() returns (s: seq<T>)
      requires Valid()
      ensures s == Store()
    {
      s := Elements(BucketsSeq(buckets));
      ElementsIsFlatten(BucketsSeq(buckets));
    }

    method ContainsSlice(items: seq<T>) returns (rv: bool)
      requires Valid()
      ensures rv <==> (forall i :: 0 <= i < |items| ==> Has(eq, Store(), items[i]))
    {
      var k := 0;
      while k < |items|
        invariant 0 <= k <= |items|
        invariant forall i :: 0 <= i < k ==> Has(eq, Store(), items[i])
        decreases |items| - k
      {
        var c := Contains(items[k]);
        if !c {
          return false;
        }
        k := k + 1;
      }
      return true;
    }

    method ContainsAny(items: seq<T>) returns (rv: bool)
      requires Valid()
      ensures rv <==> (exists i :: 0 <= i < |items| && Has(eq, Store(), items[i]))
    {
      var k := 0;
      while k < |items|
        invariant 0 <= k <= |items|
        invariant forall i :: 0 <= i < k ==> !Has(eq, Store(), items[i])
        decreases |items| - k
      {
        var c := Contains(items[k]);
        if c {
          return true;
        }
        k := k + 1;
      }
      return false;
    }

    method Equal(other: HashTabBt<T>) returns (rv: bool)
      requires Valid() && other.Valid() && other.eq == eq
      ensures rv <==> (forall x :: Has(eq, Store(), x) <==> Has(eq, other.Store(), x))
    {
      if length != other.length {
        if forall x :: Has(eq, Store(), x) <==> Has(eq, other.Store(), x) {
          ClassesCount(eq, Store(), other.Store());
        }
        return false;
      }
      if length == 0 {
        assert Store() == [] && other.Store() == [];
        return true;
      }
      var s := Slice();
      var k := 0;
      while k < |s|
        invariant 0 <= k <= |s|
        invariant forall i :: 0 <= i < k ==> Has(eq, other.Store(), s[i])
        decreases |s| - k
      {
        var c := other.Contains(s[k]);
        if !c {
          HasFromIndex(eq, Store(), k, s[k]);
          return false;
        }
        k := k + 1;
      }
      ClassesEqual(eq, Store(), other.Store());
      return true;
    }

    // Go's Clone: rebuilds each bucket tree by inserting its elements in
    // ascending in-order, yielding the exact same per-bucket sorted sequence.
    method Clone() returns (dup: HashTabBt<T>)
      requires Valid()
      ensures fresh(dup) && dup.Valid()
      ensures dup.cmp == cmp && dup.eq == eq && dup.hash == hash
      ensures BucketsSeq(dup.buckets) == BucketsSeq(buckets)
      ensures dup.length == length && dup.Store() == Store()
      ensures this.Valid() && Store() == old(Store())
    {
      dup := new HashTabBt<T>(cmp, hash, |buckets|);
      var cur := buckets;
      var newBuckets := seq(|cur|, i requires 0 <= i < |cur| => TreeFromSeq(cmp, InOrder(cur[i])));
      forall i | 0 <= i < |cur|
        ensures InOrder(newBuckets[i]) == InOrder(cur[i])
      {
        TreeFromSeqSorted(cmp, InOrder(cur[i]));
      }
      assert BucketsSeq(newBuckets) == BucketsSeq(buckets);
      dup.buckets := newBuckets;
      dup.length := length;
    }

    method CloneIsIndependent(item: T) returns (added: bool)
      requires Valid()
      ensures added <==> !Has(eq, old(Store()), item)
      ensures Valid() && Store() == old(Store())
    {
      ghost var before := Store();
      var dup := Clone();
      added := dup.Insert(item);
      assert added <==> !Has(eq, before, item) by {
        FindSpec(eq, dup.Store(), item);
      }
    }

    // -------------------------------------------------------------------------
    // Batches
    // -------------------------------------------------------------------------

    method InsertSlice(items: seq<T>) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures changed <==> |Store()| > |old(Store())|
      ensures forall x :: Find(eq, Store(), x) ==
                      (if Has(eq, items, x) then LastEq(eq, items, x) else Find(eq, old(Store()), x))
    {
      changed := false;
      var k := 0;
      while k < |items|
        invariant Valid() && |buckets| == old(|buckets|)
        invariant 0 <= k <= |items|
        invariant old(|Store()|) <= |Store()|
        invariant changed <==> |Store()| > |old(Store())|
        invariant forall x :: Find(eq, Store(), x) ==
                        (if Has(eq, items[..k], x) then LastEq(eq, items[..k], x)
                         else Find(eq, old(Store()), x))
        decreases |items| - k
      {
        var y := items[k];
        assert items[..k + 1] == items[..k] + [y];
        forall x | !eq(x, y)
          ensures Has(eq, items[..k + 1], x) <==> Has(eq, items[..k], x)
          ensures LastEq(eq, items[..k + 1], x) == LastEq(eq, items[..k], x)
        {
          FindConcat(eq, items[..k], [y], x);
          LastEqUnfold(eq, items[..k + 1], x);
        }
        forall x | eq(x, y)
          ensures Has(eq, items[..k + 1], x) && LastEq(eq, items[..k + 1], x) == Some(y)
        {
          HasFromIndex(eq, items[..k + 1], k, x);
          LastEqUnfold(eq, items[..k + 1], x);
        }
        var added := Insert(y);
        if added {
          changed := true;
        }
        k := k + 1;
      }
      assert items[..|items|] == items;
    }

    method InsertIter(items: seq<T>) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures changed <==> |Store()| > |old(Store())|
      ensures forall x :: Find(eq, Store(), x) ==
                      (if Has(eq, items, x) then LastEq(eq, items, x) else Find(eq, old(Store()), x))
    {
      changed := InsertSlice(items);
    }

    method DeleteSlice(items: seq<T>) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures changed <==> |Store()| < |old(Store())|
      ensures forall x :: Has(eq, items, x) ==> Find(eq, Store(), x) == None
      ensures forall x :: !Has(eq, items, x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
    {
      changed := false;
      var k := 0;
      while k < |items|
        invariant Valid() && |buckets| == old(|buckets|)
        invariant 0 <= k <= |items|
        invariant |Store()| <= old(|Store()|)
        invariant changed <==> |Store()| < |old(Store())|
        invariant forall x :: Has(eq, items[..k], x) ==> Find(eq, Store(), x) == None
        invariant forall x :: !Has(eq, items[..k], x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
        decreases |items| - k
      {
        var y := items[k];
        assert items[..k + 1] == items[..k] + [y];
        var found := Delete(y);
        if found {
          changed := true;
        }
        forall x | Has(eq, items[..k + 1], x)
          ensures Find(eq, Store(), x) == None
        {
          FindConcat(eq, items[..k], [y], x);
        }
        forall x | !Has(eq, items[..k + 1], x)
          ensures Find(eq, Store(), x) == Find(eq, old(Store()), x)
        {
          FindConcat(eq, items[..k], [y], x);
          if eq(x, y) {
            assert Has(eq, [y], x) by {
              HasFromIndex(eq, [y], 0, x);
            }
          }
        }
        k := k + 1;
      }
      assert items[..|items|] == items;
    }

    method {:vcs_split_on_every_assert} DeleteFunc(fx: (T) -> bool) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Marked(eq, old(Store()), fx, x) ==> Find(eq, Store(), x) == None
      ensures forall x :: !Marked(eq, old(Store()), fx, x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
      ensures changed <==> exists y {:trigger y in old(Store())} :: y in old(Store()) && fx(y)
    {
      var bs := BucketsSeq(buckets);
      var doomed := Select(Elements(bs), fx);
      ElementsIsFlatten(bs);
      assert doomed == Select(old(Store()), fx);
      SelectDistinct(eq, old(Store()), fx);
      changed := false;
      var k := 0;
      while k < |doomed|
        invariant Valid() && |buckets| == old(|buckets|)
        invariant 0 <= k <= |doomed|
        invariant doomed == Select(old(Store()), fx) && Distinct(eq, doomed)
        invariant |Store()| == |old(Store())| - k
        invariant changed <==> 0 < k
        invariant forall x :: Has(eq, doomed[..k], x) ==> Find(eq, Store(), x) == None
        invariant forall x :: !Has(eq, doomed[..k], x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
        decreases |doomed| - k
      {
        var y := doomed[k];
        assert doomed[..k + 1] == doomed[..k] + [y];
        SelectSpec(old(Store()), fx, y);
        assert y in doomed;
        assert !Has(eq, doomed[..k], y) by {
          forall j | 0 <= j < k
            ensures !eq(doomed[j], y)
          {
            assert doomed[j] == doomed[..k][j];
          }
        }
        assert Has(eq, Store(), y) by {
          InHasIndex(old(Store()), y);
          ghost var j: nat :| j < |old(Store())| && old(Store())[j] == y;
          HasFromIndex(eq, old(Store()), j, y);
          FindUnique(eq, old(Store()), y, j);
          FindSpec(eq, old(Store()), y);
        }
        var found := Delete(y);
        assert found;
        changed := true;
        forall x | Has(eq, doomed[..k + 1], x)
          ensures Find(eq, Store(), x) == None
        {
          FindConcat(eq, doomed[..k], [y], x);
        }
        forall x | !Has(eq, doomed[..k + 1], x)
          ensures Find(eq, Store(), x) == Find(eq, old(Store()), x)
        {
          FindConcat(eq, doomed[..k], [y], x);
          assert !eq(x, y) by {
            if eq(x, y) {
              HasFromIndex(eq, [y], 0, x);
            }
          }
        }
        k := k + 1;
      }
      assert doomed[..|doomed|] == doomed;
      DeleteFuncPost(eq, old(Store()), fx);
    }

    // -------------------------------------------------------------------------
    // Walk and the iterators (in-order ascending within each bucket)
    // -------------------------------------------------------------------------

    method Walk(fx: (int, T) -> bool) returns (completed: bool, visited: nat)
      requires Valid()
      ensures buckets == old(buckets) && length == old(length)
      ensures var ps := PairsOf(0, BucketsSeq(buckets));
              completed <==> (forall j :: 0 <= j < |ps| ==> fx(ps[j].0, ps[j].1))
      ensures visited == NumCalled(PairsOf(0, BucketsSeq(buckets)), fx)
    {
      var bs := BucketsSeq(buckets);
      completed := true;
      visited := 0;
      var ii := 0;
      ghost var ps := PairsOf(0, bs);
      PairsOfLength(0, bs);
      PairsOfSplit(0, bs, 0);
      FlattenUnfold(bs[..0]);
      while ii < |bs|
        invariant buckets == old(buckets) && length == old(length)
        invariant bs == BucketsSeq(buckets)
        invariant ps == PairsOf(0, bs)
        invariant 0 <= ii <= |bs|
        invariant visited == |Flatten(bs[..ii])|
        invariant completed && visited <= |ps|
        invariant forall j :: 0 <= j < visited ==> fx(ps[j].0, ps[j].1)
        decreases |bs| - ii
      {
        PairsOfSplit(0, bs, ii);
        PairsOfLength(0, bs[..ii]);
        var t := 0;
        while t < |bs[ii]|
          invariant buckets == old(buckets) && length == old(length)
          invariant bs == BucketsSeq(buckets)
          invariant ps == PairsOf(0, bs)
          invariant 0 <= t <= |bs[ii]|
          invariant visited == |Flatten(bs[..ii])| + t
          invariant completed && visited <= |ps|
          invariant forall j :: 0 <= j < visited ==> fx(ps[j].0, ps[j].1)
          decreases |bs[ii]| - t
        {
          assert visited < |ps| by {
            PairsOfLength(0, bs[..ii]);
            PairsOfLength(0, bs);
            WithIdxLength(ii, bs[ii]);
            PairsOfUnfold(ii, bs[ii..]);
            assert PairsOf(ii, bs[ii..]) == WithIdx(ii, bs[ii]) + PairsOf(ii + 1, bs[ii + 1..]);
            assert PairsOf(0, bs) == PairsOf(0, bs[..ii]) + PairsOf(ii, bs[ii..]);
          }
          PairsOfAt(0, bs, ii, t);
          if !fx(ii, bs[ii][t]) {
            assert ps[visited] == (ii, bs[ii][t]);
            NumCalledAt(ps, fx, visited);
            return false, visited + 1;
          }
          visited := visited + 1;
          t := t + 1;
        }
        FlattenSnoc(bs, ii);
        PairsOfLength(0, bs);
        ii := ii + 1;
      }
      assert |ps| == visited by {
        PairsOfLength(0, bs);
        FlattenSplitAll(bs);
      }
      NumCalledAll(ps, fx);
    }

    method All(accept: (int, T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |PairsOf(0, BucketsSeq(buckets))| ==>
                         accept(PairsOf(0, BucketsSeq(buckets))[j].0, PairsOf(0, BucketsSeq(buckets))[j].1))
      ensures buckets == old(buckets) && length == old(length)
    {
      var completed, visited := Walk(accept);
      done := completed;
    }

    method Values(accept: (T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |PairsOf(0, BucketsSeq(buckets))| ==>
                         accept(PairsOf(0, BucketsSeq(buckets))[j].1))
      ensures buckets == old(buckets) && length == old(length)
    {
      var completed, visited := Walk((b: int, v: T) => accept(v));
      done := completed;
    }
  }
}
