// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 9 Dafny model for pluto/hash_tab (hash_tab/hash_tab.go,
// capabilities.go, iter.go): the hash table with a fixed number of
// separately chained buckets.  Elements are generic, compared and hashed
// by the constructor's two functions under the package's own contract
// (an equivalence relation whose equal elements hash equal).
//
// Proves, for a table whose chains hold distinct elements, one class per
// element, each in the bucket its hash picks:
//   - Insert replaces the stored element equal to the item, or pushes the
//     item at the head of its chain: afterwards the store answers the
//     item for its class and what it answered before for every other
//     class; `added` says which happened;
//   - Search answers the store's element equal to the probe, or nothing;
//   - Delete unlinks the first element equal to the probe, leaving every
//     other element where it was: the class is gone and no other class's
//     answer changes; `found` says whether there was one;
//   - Len, Length, IsEmpty, Contains, ContainsSlice, ContainsAny, Slice
//     and Equal are the store's size, emptiness, membership, contents and
//     set equality (Equal holds iff both tables hold the same classes);
//   - Truncate empties every chain; Clone is a fresh table with the same
//     chains, and what is done to the clone is not done to the original;
//   - InsertSlice, InsertIter, DeleteSlice and DeleteFunc are their
//     single-element operations applied in order (after InsertSlice, a
//     class is answered by the last of the items equal to it);
//   - Walk calls its callback on every element in bucket order, newest
//     first within a bucket, until the first refusal; All and Values
//     iterate in that order and stop at the first refusal.
//
// Not modelled: a nil table and the zero value (Go's read-only empty
// tables), the constructors' panics and Insert's, String and StringFunc,
// Dump, and the JSON code.  The chains are sequences: the linked nodes
// are not reasoned about, only what they hold and in what order.

include "hash_specs.dfy"

module HashTabModel {
  import opened HashSpecs

  // A table's chains, one per bucket; a chain runs from its head, the most
  // recently inserted element, to the oldest.
  class HashTab<T(!new)> {
    const eq: (T, T) -> bool
    const hash: (T) -> nat
    var buckets: seq<seq<T>>
    var length: nat

    constructor(eq: (T, T) -> bool, hash: (T) -> nat, n: nat)
      requires Keying(eq, hash) && n >= 5
      ensures |buckets| == n && length == 0 && this.eq == eq && this.hash == hash
      ensures Valid()
    {
      this.eq := eq;
      this.hash := hash;
      var e: seq<T> := [];
      buckets := seq(n, i => e);
      length := 0;
      FlattenEmpties(n, e);
    }

    // The contract's keying, and the layout: the length is the number of
    // elements, no class is stored twice, and every element sits in the
    // bucket its hash picks.
    ghost predicate Valid()
      reads this
    {
      Keying(eq, hash) && |buckets| >= 5 &&
      length == |Flatten(buckets)| &&
      Distinct(eq, Flatten(buckets)) &&
      Placed(buckets, hash)
    }

    // What the table holds, in bucket order.
    ghost function Store(): seq<T>
      reads this
    {
      Flatten(buckets)
    }

    // -------------------------------------------------------------------------
    // One chain
    // -------------------------------------------------------------------------

    // Go's chain walk: the first element equal to item is at index i.
    method ChainIndex(c: seq<T>, item: T) returns (i: nat)
      ensures i <= |c| && (forall j :: 0 <= j < i ==> !eq(c[j], item))
      ensures i < |c| ==> eq(c[i], item)
      ensures i == IndexOf(eq, c, item, 0)
    {
      i := 0;
      while i < |c| && !eq(c[i], item)
        invariant i <= |c| && forall j :: 0 <= j < i ==> !eq(c[j], item)
        decreases |c| - i
      {
        i := i + 1;
      }
      IndexOfIs(eq, c, item, i);
    }

    // Go's Insert on one chain: an equal element is replaced in place; a
    // new element is pushed at the head.
    method ChainInsert(c: seq<T>, item: T) returns (c1: seq<T>, added: bool)
      requires Keying(eq, hash)
      ensures var i := IndexOf(eq, c, item, 0);
              (i < |c| ==> !added && c1 == c[i := item]) &&
              (i == |c| ==> added && c1 == [item] + c)
      ensures AddLaw(eq, c, c1, item, added)
      ensures Distinct(eq, c) ==> Distinct(eq, c1)
      ensures forall y {:trigger y in c1} :: y in c1 ==> eq(y, item) || y in c
      ensures |c1| == |c| + (if added then 1 else 0)
    {
      var i := ChainIndex(c, item);
      IndexOfSpec(eq, c, item, 0);
      if i < |c| {
        c1 := c[i := item];
        added := false;
        HasFromIndex(eq, c, i, item);
        // Every other class keeps its answer.
        forall x | !eq(x, item)
          ensures Find(eq, c1, x) == Find(eq, c, x)
        {
          IndexOfSpec(eq, c, x, 0);
          var p := IndexOf(eq, c, x, 0);
          assert p != i by {
            if p == i {
              assert eq(c[i], x) && eq(c[i], item) && eq(item, x);
            }
          }
          assert forall j :: 0 <= j < p ==> !eq(c1[j], x) by {
            if i < p {
              assert c1[i] == item;
            }
          }
          IndexOfIs(eq, c1, x, p);
        }
        // The item's class answers the item.
        forall x | eq(x, item)
          ensures Find(eq, c1, x) == Some(item)
        {
          IndexOfIs(eq, c1, x, i);
          assert c1[i] == item;
        }
        if Distinct(eq, c) {
          DistinctReplace(eq, c, i, item);
        }
        // The new chain holds the item or an element of the old one.
        forall y | y in c1
          ensures eq(y, item) || y in c
        {
          InHasIndex(c1, y);
          var j: nat :| j < |c1| && c1[j] == y;
          if j == i {
            assert eq(y, item);
          } else {
            assert c[j] == y;
            assert y in c by {
              InHasIndex(c, y);
            }
          }
        }
      } else {
        c1 := [item] + c;
        added := true;
        forall x | !eq(x, item)
          ensures Find(eq, c1, x) == Find(eq, c, x)
        {
          IndexOfSpec(eq, c, x, 0);
          var p := IndexOf(eq, c, x, 0);
          if p < |c| {
            HasFromIndex(eq, c1, p + 1, x);
          }
          IndexOfIs(eq, c1, x, p + 1);
        }
        forall x | eq(x, item)
          ensures Find(eq, c1, x) == Some(item)
        {
          IndexOfIs(eq, c1, x, 0);
        }
        if Distinct(eq, c) {
          DistinctConcat(eq, [item], c);
        }
      }
    }

    // Go's Delete on one chain: the first element equal to x0 is unlinked,
    // and the others keep their order.
    method ChainDelete(c: seq<T>, x0: T) returns (c1: seq<T>, found: bool)
      requires Keying(eq, hash) && Distinct(eq, c)
      ensures found <==> Has(eq, c, x0)
      ensures var i := IndexOf(eq, c, x0, 0);
              found ==> i < |c| && c1 == c[..i] + c[i + 1..]
      ensures !found ==> c1 == c
      ensures SubLaw(eq, c, c1, x0)
      ensures Distinct(eq, c1)
      ensures forall y {:trigger y in c1} :: y in c1 ==> y in c
      ensures |c1| == (if found then |c| - 1 else |c|)
    {
      var i := ChainIndex(c, x0);
      IndexOfSpec(eq, c, x0, 0);
      if i < |c| {
        found := true;
        c1 := c[..i] + c[i + 1..];
        DistinctRemove(eq, c, i);
        assert eq(c[i], x0);
        // Nothing left in the chain is equal to x0.
        assert forall j :: 0 <= j < |c1| ==> !eq(c1[j], x0) by {
          forall j | 0 <= j < |c1|
            ensures !eq(c1[j], x0)
          {
            var m := if j < i then j else j + 1;
            assert c1[j] == c[m];
            if eq(c1[j], x0) {
              if m < i {
                assert !Distinct(eq, c);
              } else {
                assert m > i;
                assert !Distinct(eq, c);
              }
            }
          }
        }
        // The class is gone.
        forall x | eq(x, x0)
          ensures Find(eq, c1, x) == None
        {
          assert forall j :: 0 <= j < |c1| ==> !eq(c1[j], x) by {
            forall j | 0 <= j < |c1|
              ensures !eq(c1[j], x)
            {
              if eq(c1[j], x) {
                assert eq(c1[j], x0) by {
                  assert eq(c1[j], x) && eq(x, x0);
                }
              }
            }
          }
          IndexOfIs(eq, c1, x, |c1|);
        }
        // No other class's answer changes.
        forall x | !eq(x, x0)
          ensures Find(eq, c1, x) == Find(eq, c, x)
        {
          RemoveLaw(eq, c, i, x);
          FindSpec(eq, c1, x);
          FindSpec(eq, c, x);
        }
      } else {
        found := false;
        c1 := c;
        // Nothing equal to x0 was in the chain.
        FindSpec(eq, c, x0);
        forall x | eq(x, x0)
          ensures Find(eq, c1, x) == None
        {
          HasEquiv(eq, c, x0, x);
          FindSpec(eq, c1, x);
        }
      }
    }

    // -------------------------------------------------------------------------
    // The table
    // -------------------------------------------------------------------------

    // Go's Insert.
    method Insert(item: T) returns (added: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, old(Store()), x))
      ensures added <==> !Has(eq, old(Store()), item)
      ensures |Store()| == |old(Store())| + (if added then 1 else 0)
      ensures forall b :: 0 <= b < |buckets| && b != BucketOf(hash, |buckets|, item) ==>
                      buckets[b] == old(buckets)[b]
    {
      var b := BucketOf(hash, |buckets|, item);
      var c, a := ChainInsert(buckets[b], item);
      added := a;
      // The new chain holds the item or an element the chain held.
      forall y | y in c
        ensures eq(y, item) || Has(eq, old(buckets)[b], y)
      {
        if !eq(y, item) {
          assert y in old(buckets)[b];
          InHasIndex(old(buckets)[b], y);
          var j: nat :| j < |old(buckets)[b]| && old(buckets)[b][j] == y;
          HasFromIndex(eq, old(buckets)[b], j, y);
        }
      }
      // The new chain's elements sit in this bucket.
      forall y | y in c
        ensures hash(y) % |old(buckets)| == b
      {
        if eq(y, item) {
          SameBucket(eq, hash, item, y, |buckets|);
        } else {
          assert y in old(buckets)[b];
        }
      }
      buckets := buckets[b := c];
      if a {
        length := length + 1;
      }
      DistinctBucket(eq, old(buckets), b);
      assert old(Store()) == Flatten(old(buckets));
      assert Store() == Flatten(buckets);
      InsertLaw(eq, hash, old(buckets), b, c, item, a);
    }

    // Go's Search.
    method Search(find: T) returns (rv: Option<T>)
      requires Valid()
      ensures rv == Find(eq, Store(), find)
      ensures rv.Some? <==> Has(eq, Store(), find)
    {
      var b := BucketOf(hash, |buckets|, find);
      var i := ChainIndex(buckets[b], find);
      rv := if i < |buckets[b]| then Some(buckets[b][i]) else None;
      FindBucket(eq, hash, buckets, find);
      FindSpec(eq, buckets[b], find);
      FindSpec(eq, Store(), find);
    }

    // Go's Delete.
    method Delete(find: T) returns (found: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, find) then None else Find(eq, old(Store()), x))
      ensures found <==> Has(eq, old(Store()), find)
      ensures |Store()| == |old(Store())| - (if found then 1 else 0)
      ensures forall b :: 0 <= b < |buckets| && b != BucketOf(hash, |buckets|, find) ==>
                      buckets[b] == old(buckets)[b]
    {
      var b := BucketOf(hash, |buckets|, find);
      DistinctBucket(eq, buckets, b);
      var c, f := ChainDelete(buckets[b], find);
      found := f;
      // What is left of the chain was in the chain.
      forall y | y in c
        ensures hash(y) % |buckets| == b
      {
        assert y in buckets[b] by {
          assert y in c;
        }
      }
      // A found element means there was one.
      assert f ==> Has(eq, buckets[b], find);
      if f {
        assert |c| == |buckets[b]| - 1 by {
          assert c == buckets[b][..IndexOf(eq, buckets[b], find, 0)] +
                      buckets[b][IndexOf(eq, buckets[b], find, 0) + 1..];
        }
        assert 1 <= length by {
          LengthUpdate(buckets, b, c);
        }
      }
      buckets := buckets[b := c];
      if f {
        length := length - 1;
      }
      assert old(Store()) == Flatten(old(buckets));
      assert Store() == Flatten(buckets);
      LengthUpdate(old(buckets), b, c);
      RemoveBucketLaw(eq, hash, old(buckets), b, c, find);
      HasBucket(eq, hash, old(buckets), find);
      FindBucket(eq, hash, old(buckets), find);
      FindSpec(eq, old(buckets)[b], find);
    }

    // Go's Len and Length.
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

    // Go's IsEmpty.
    method IsEmpty() returns (b: bool)
      requires Valid()
      ensures b <==> length == 0
    {
      return length == 0;
    }

    // Go's Truncate.
    method Truncate()
      modifies this
      requires Valid()
      ensures Valid() && length == 0 && Store() == [] && |buckets| == old(|buckets|)
    {
      var e: seq<T> := [];
      buckets := seq(|buckets|, i => e);
      length := 0;
      FlattenEmpties(|buckets|, e);
    }

    // Go's Contains.
    method Contains(find: T) returns (b: bool)
      requires Valid()
      ensures b <==> Has(eq, Store(), find)
    {
      var r := Search(find);
      return r.Some?;
    }

    // Go's Slice.
    method Slice() returns (s: seq<T>)
      requires Valid()
      ensures s == Store()
    {
      s := Elements(buckets);
      ElementsIsFlatten(buckets);
    }

    // Go's ContainsSlice: every item is present.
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

    // Go's ContainsAny: at least one item is present.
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

    // Go's Equal: same length and every element of this table present in other.
    method Equal(other: HashTab<T>) returns (rv: bool)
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

    // Go's Clone: a fresh table with the same chains.
    method Clone() returns (dup: HashTab<T>)
      requires Valid()
      ensures fresh(dup) && dup.Valid()
      ensures dup.eq == eq && dup.hash == hash
      ensures dup.buckets == buckets && dup.length == length && dup.Store() == Store()
      ensures this.Valid() && Store() == old(Store())
    {
      var e: seq<T> := [];
      dup := new HashTab<T>(eq, hash, |buckets|);
      dup.buckets := buckets;
      dup.length := length;
    }

    // What is done to a clone is not done to the original.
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

    // Go's InsertSlice and InsertIter: each item in turn.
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

    // Go's DeleteSlice: each item in turn.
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
        ghost var before := Store();
        assert items[..k + 1] == items[..k] + [y];
        var found := Delete(y);
        if found {
          changed := true;
        }
        forall x | Has(eq, items[..k + 1], x)
          ensures Find(eq, Store(), x) == None
        {
          FindConcat(eq, items[..k], [y], x);
          if !Has(eq, items[..k], x) {
            assert eq(y, x) by {
              HasFromIndex(eq, [y], 0, x);
            }
            assert eq(x, y);
          }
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
    }
    // Go's InsertIter: the iterator's items, then InsertSlice's loop.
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

    // Go's DeleteFunc: the elements for which fx holds are collected in
    // walk order, then each is deleted.
    method {:vcs_split_on_every_assert} DeleteFunc(fx: (T) -> bool) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Marked(eq, old(Store()), fx, x) ==> Find(eq, Store(), x) == None
      ensures forall x :: !Marked(eq, old(Store()), fx, x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
      ensures changed <==> exists y {:trigger y in old(Store())} :: y in old(Store()) && fx(y)
    {
      var doomed := Select(Elements(buckets), fx);
      ElementsIsFlatten(buckets);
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
        // The next doomed element is still stored: it is in the old store,
        // and no earlier one was equal to it.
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
    // Walk and the iterators
    // -------------------------------------------------------------------------

    // Go's Walk: every element in bucket order, newest first within a
    // bucket, until the first refusal.
    method Walk(fx: (int, T) -> bool) returns (completed: bool, visited: nat)
      requires Valid()
      ensures buckets == old(buckets) && length == old(length)
      ensures var ps := PairsOf(0, buckets);
              completed <==> (forall j :: 0 <= j < |ps| ==> fx(ps[j].0, ps[j].1))
      ensures visited == NumCalled(PairsOf(0, buckets), fx)
    {
      completed := true;
      visited := 0;
      var ii := 0;
      ghost var ps := PairsOf(0, buckets);
      PairsOfLength(0, buckets);
      PairsOfSplit(0, buckets, 0);
      FlattenUnfold(buckets[..0]);
      while ii < |buckets|
        invariant buckets == old(buckets) && length == old(length)
        invariant ps == PairsOf(0, buckets)
        invariant 0 <= ii <= |buckets|
        invariant visited == |Flatten(buckets[..ii])|
        invariant completed && visited <= |ps|
        invariant forall j :: 0 <= j < visited ==> fx(ps[j].0, ps[j].1)
        decreases |buckets| - ii
      {
        PairsOfSplit(0, buckets, ii);
        PairsOfLength(0, buckets[..ii]);
        assert ps[..|Flatten(buckets[..ii])|] == PairsOf(0, buckets[..ii]);
        assert ps[|Flatten(buckets[..ii])|..] == PairsOf(ii, buckets[ii..]);
        var t := 0;
        while t < |buckets[ii]|
          invariant buckets == old(buckets) && length == old(length)
          invariant ps == PairsOf(0, buckets)
          invariant 0 <= t <= |buckets[ii]|
          invariant visited == |Flatten(buckets[..ii])| + t
          invariant completed && visited <= |ps|
          invariant forall j :: 0 <= j < visited ==> fx(ps[j].0, ps[j].1)
          decreases |buckets[ii]| - t
        {
          assert visited < |ps| by {
            PairsOfLength(0, buckets[..ii]);
            PairsOfLength(0, buckets);
            WithIdxLength(ii, buckets[ii]);
            PairsOfUnfold(ii, buckets[ii..]);
            assert PairsOf(ii, buckets[ii..]) == WithIdx(ii, buckets[ii]) + PairsOf(ii + 1, buckets[ii + 1..]);
            assert PairsOf(0, buckets) == PairsOf(0, buckets[..ii]) + PairsOf(ii, buckets[ii..]);
            assert |PairsOf(0, buckets[..ii])| == |Flatten(buckets[..ii])|;
            assert |WithIdx(ii, buckets[ii])| == |buckets[ii]|;
          }
          PairsOfAt(0, buckets, ii, t);
          if !fx(ii, buckets[ii][t]) {
            assert ps[visited] == (ii, buckets[ii][t]);
            NumCalledAt(ps, fx, visited);
            return false, visited + 1;
          }
          visited := visited + 1;
          t := t + 1;
        }
        FlattenSnoc(buckets, ii);
        PairsOfLength(0, buckets);
        assert |ps| == |Flatten(buckets)|;
        assert |Flatten(buckets[..ii + 1])| == |Flatten(buckets[..ii])| + |buckets[ii]|;
        ii := ii + 1;
      }
      assert ps[..|ps|] == ps;
      assert |ps| == visited by {
        PairsOfLength(0, buckets);
        FlattenSplitAll(buckets);
      }
      NumCalledAll(ps, fx);
    }

    // Go's All: the same walk, stopping when the callback refuses.
    method All(accept: (int, T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |PairsOf(0, buckets)| ==>
                         accept(PairsOf(0, buckets)[j].0, PairsOf(0, buckets)[j].1))
      ensures buckets == old(buckets) && length == old(length)
    {
      var completed, visited := Walk(accept);
      done := completed;
    }

    // Go's Values: the same walk without the bucket.
    method Values(accept: (T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |PairsOf(0, buckets)| ==>
                         accept(PairsOf(0, buckets)[j].1))
      ensures buckets == old(buckets) && length == old(length)
    {
      var completed, visited := Walk((b: int, v: T) => accept(v));
      done := completed;
    }
  }
}
