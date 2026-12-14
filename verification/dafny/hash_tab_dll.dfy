// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 9 Dafny model for pluto/hash_tab_dll (hash_tab_dll/hash_tab_dll.go,
// capabilities.go, iter.go): the fixed-bucket hash table whose buckets are
// doubly linked lists (pluto/dll), giving O(1) removal of a previously
// located element via a live element handle.
//
// Proves, for a table whose buckets hold distinct elements with unique live
// handle identities, each element in the bucket its hash picks:
//   - Insert replaces an equal element in place, keeping its handle live and
//     updating the handle's observed value (Go's el.SetData(item)), or pushes
//     a new element with a fresh handle at the head of its bucket list;
//   - Search returns the live handle (id, data) of the stored element equal
//     to the probe, or None;
//   - Delete removes the element equal to the probe and retires its handle,
//     leaving every other handle live with unchanged data;
//   - DeleteFound removes a live handle directly from the bucket chosen by
//     hashing its own data (no other bucket touched), retires that handle,
//     leaves every other handle live with unchanged data, and satisfies the
//     same store removal law as Delete;
//   - HandleSurvivesReplace demonstrates end-to-end that a handle from Search
//     stays valid across an Insert replacement, observes the new value, and
//     can then be removed by DeleteFound;
//   - Len, Length, IsEmpty, Contains, ContainsSlice, ContainsAny, Slice and
//     Equal are the store's size, emptiness, membership, contents and set
//     equality;
//   - Truncate empties every bucket and retires all handles; Clone produces
//     a fresh independent table with the same newest-first bucket layout;
//   - InsertSlice, InsertIter, DeleteSlice and DeleteFunc satisfy their
//     sequential-application laws;
//   - Walk, All and Values visit every element in bucket order, newest first
//     within a bucket, stopping at the first refusal.
//
// Not modelled: a nil table and the zero value (Go's read-only empty
// tables), the constructors' and Insert's panics, calling DeleteFound on a
// retired or foreign handle (explicitly undefined in Go), String/StringFunc,
// Dump, and JSON marshaling.  Each bucket list is modelled as a pair of
// parallel sequences (values and node identities) rather than prev/next
// pointers; pluto/dll itself is verified in verification/dafny/dll.dfy.

include "hash_specs.dfy"

module HashTabDllModel {
  import opened HashSpecs

  // A live element handle returned by Search, modelling *dll.DllElement[T].
  datatype Handle<T(!new)> = Handle(id: nat, data: T)

  // Position of id within a single bucket's identity list.
  function FindIdInBucket(ids: seq<nat>, id: nat): Option<nat>
    decreases |ids|
  {
    if |ids| == 0 then None
    else if ids[0] == id then Some(0)
    else
      match FindIdInBucket(ids[1..], id)
      case None => None
      case Some(j) => Some(j + 1)
  }

  lemma FindIdInBucketSpec(ids: seq<nat>, id: nat)
    ensures FindIdInBucket(ids, id).Some? <==> id in ids
    ensures FindIdInBucket(ids, id).Some? ==>
              var j := FindIdInBucket(ids, id).v;
              j < |ids| && ids[j] == id && (forall k :: 0 <= k < j ==> ids[k] != id)
    decreases |ids|
  {
    if |ids| > 0 && ids[0] != id {
      FindIdInBucketSpec(ids[1..], id);
    }
  }

  // Position (bucket, index) of id across all buckets from `base` on.
  function FindIdFrom(ids: seq<seq<nat>>, id: nat, base: nat): Option<(nat, nat)>
    requires base <= |ids|
    decreases |ids| - base
  {
    if base == |ids| then None
    else
      match FindIdInBucket(ids[base], id)
      case Some(j) => Some((base, j))
      case None => FindIdFrom(ids, id, base + 1)
  }

  lemma FindIdFromSpec(ids: seq<seq<nat>>, id: nat, base: nat)
    requires base <= |ids|
    ensures FindIdFrom(ids, id, base).Some? ==>
              var pos := FindIdFrom(ids, id, base).v;
              base <= pos.0 < |ids| && pos.1 < |ids[pos.0]| && ids[pos.0][pos.1] == id
    ensures FindIdFrom(ids, id, base).None? ==>
              forall b, j :: base <= b < |ids| && 0 <= j < |ids[b]| ==> ids[b][j] != id
    decreases |ids| - base
  {
    if base < |ids| {
      FindIdInBucketSpec(ids[base], id);
      if FindIdInBucket(ids[base], id).None? {
        FindIdFromSpec(ids, id, base + 1);
      }
    }
  }

  // No handle identity occurs twice anywhere in the table.
  ghost predicate UniqueIds(ids: seq<seq<nat>>) {
    forall b1, j1, b2, j2 ::
      (0 <= b1 < |ids| && 0 <= j1 < |ids[b1]| &&
       0 <= b2 < |ids| && 0 <= j2 < |ids[b2]| &&
       ids[b1][j1] == ids[b2][j2]) ==> b1 == b2 && j1 == j2
  }

  // Every handle identity in the table is strictly below bound.
  ghost predicate IdsBelow(ids: seq<seq<nat>>, bound: nat) {
    forall b, j :: 0 <= b < |ids| && 0 <= j < |ids[b]| ==> ids[b][j] < bound
  }

  // If ids are unique and id sits at (b, j), FindIdFrom finds (b, j).
  lemma FindIdAt(ids: seq<seq<nat>>, id: nat, b: nat, j: nat)
    requires UniqueIds(ids) && b < |ids| && j < |ids[b]| && ids[b][j] == id
    ensures FindIdFrom(ids, id, 0) == Some((b, j))
  {
    FindIdFromSpec(ids, id, 0);
    if FindIdFrom(ids, id, 0).None? {
      assert ids[b][j] != id;
    } else {
      var pos := FindIdFrom(ids, id, 0).v;
      assert ids[pos.0][pos.1] == id;
    }
  }

  // Prepending a fresh id to bucket b preserves uniqueness, bounds all ids by
  // newId + 1, and shifts only bucket b's indices by 1.
  lemma IdsPrependLaw(oldIds: seq<seq<nat>>, b: nat, newId: nat)
    requires b < |oldIds| && UniqueIds(oldIds) && IdsBelow(oldIds, newId)
    ensures var newIds := oldIds[b := [newId] + oldIds[b]];
            UniqueIds(newIds) && IdsBelow(newIds, newId + 1) &&
            FindIdFrom(newIds, newId, 0) == Some((b, 0)) &&
            (forall id: nat :: FindIdFrom(newIds, id, 0).Some? <==> FindIdFrom(oldIds, id, 0).Some? || id == newId) &&
            (forall id: nat :: FindIdFrom(oldIds, id, 0).Some? ==>
              var op := FindIdFrom(oldIds, id, 0).v;
              FindIdFrom(newIds, id, 0) == Some((op.0, if op.0 == b then op.1 + 1 else op.1)))
  {
    var newIds := oldIds[b := [newId] + oldIds[b]];
    assert UniqueIds(newIds) by {
      forall b1, j1, b2, j2 |
        0 <= b1 < |newIds| && 0 <= j1 < |newIds[b1]| &&
        0 <= b2 < |newIds| && 0 <= j2 < |newIds[b2]| &&
        newIds[b1][j1] == newIds[b2][j2]
        ensures b1 == b2 && j1 == j2
      {
        if b1 == b && j1 == 0 {
          assert newIds[b1][j1] == newId;
          if b2 == b && j2 > 0 {
            assert newIds[b2][j2] == oldIds[b][j2 - 1] < newId;
          } else if b2 != b {
            assert newIds[b2][j2] == oldIds[b2][j2] < newId;
          }
        } else if b2 == b && j2 == 0 {
          assert newIds[b2][j2] == newId;
          if b1 == b && j1 > 0 {
            assert newIds[b1][j1] == oldIds[b][j1 - 1] < newId;
          } else if b1 != b {
            assert newIds[b1][j1] == oldIds[b1][j1] < newId;
          }
        } else {
          var oj1 := if b1 == b then j1 - 1 else j1;
          var oj2 := if b2 == b then j2 - 1 else j2;
          assert oldIds[b1][oj1] == newIds[b1][j1];
          assert oldIds[b2][oj2] == newIds[b2][j2];
        }
      }
    }
    assert IdsBelow(newIds, newId + 1) by {
      forall bk, jk | 0 <= bk < |newIds| && 0 <= jk < |newIds[bk]|
        ensures newIds[bk][jk] < newId + 1
      {
        if bk == b && jk == 0 {
          assert newIds[bk][jk] == newId;
        } else {
          var ojk := if bk == b then jk - 1 else jk;
          assert oldIds[bk][ojk] == newIds[bk][jk] < newId;
        }
      }
    }
    FindIdAt(newIds, newId, b, 0);
    forall id: nat | FindIdFrom(oldIds, id, 0).Some?
      ensures var op := FindIdFrom(oldIds, id, 0).v;
              FindIdFrom(newIds, id, 0) == Some((op.0, if op.0 == b then op.1 + 1 else op.1))
    {
      FindIdFromSpec(oldIds, id, 0);
      var op := FindIdFrom(oldIds, id, 0).v;
      if op.0 == b {
        FindIdAt(newIds, id, b, op.1 + 1);
      } else {
        FindIdAt(newIds, id, op.0, op.1);
      }
    }
    forall id: nat | FindIdFrom(newIds, id, 0).Some?
      ensures FindIdFrom(oldIds, id, 0).Some? || id == newId
    {
      FindIdFromSpec(newIds, id, 0);
      var pos := FindIdFrom(newIds, id, 0).v;
      if pos.0 == b && pos.1 == 0 {
        assert id == newId;
      } else if pos.0 == b {
        FindIdAt(oldIds, id, b, pos.1 - 1);
      } else {
        FindIdAt(oldIds, id, pos.0, pos.1);
      }
    }
  }

  // A table whose buckets are doubly linked lists modelled by parallel
  // value and node-identity sequences (head = index 0 = newest).
  class HashTabDll<T(!new)> {
    const eq: (T, T) -> bool
    const hash: (T) -> nat
    var buckets: seq<seq<T>>
    var ids: seq<seq<nat>>
    var length: nat
    var nextId: nat

    constructor(eq: (T, T) -> bool, hash: (T) -> nat, n: nat)
      requires Keying(eq, hash) && n >= 5
      ensures |buckets| == n && length == 0 && this.eq == eq && this.hash == hash
      ensures Valid() && Store() == []
      ensures forall id: nat :: !Live(id)
    {
      this.eq := eq;
      this.hash := hash;
      var e: seq<T> := [];
      var ei: seq<nat> := [];
      buckets := seq(n, i => e);
      ids := seq(n, i => ei);
      length := 0;
      nextId := 0;
      new;
      FlattenEmpties(n, e);
      forall id: nat
        ensures !Live(id)
      {
        FindIdFromSpec(ids, id, 0);
      }
    }

    ghost predicate Valid()
      reads this
    {
      Keying(eq, hash) && |buckets| >= 5 &&
      length == |Flatten(buckets)| &&
      Distinct(eq, Flatten(buckets)) &&
      Placed(buckets, hash) &&
      |ids| == |buckets| &&
      (forall b :: 0 <= b < |buckets| ==> |ids[b]| == |buckets[b]|) &&
      UniqueIds(ids) &&
      IdsBelow(ids, nextId)
    }

    ghost function Store(): seq<T>
      reads this
    {
      Flatten(buckets)
    }

    // Whether handle identity `id` refers to a live node in this table.
    predicate Live(id: nat)
      reads this
    {
      FindIdFrom(ids, id, 0).Some?
    }

    // The data currently stored in live handle `id` (Go's el.GetData()).
    function GetData(id: nat): T
      requires Valid() && Live(id)
      reads this
    {
      FindIdFromSpec(ids, id, 0);
      var pos := FindIdFrom(ids, id, 0).v;
      buckets[pos.0][pos.1]
    }

    // -------------------------------------------------------------------------
    // One bucket list
    // -------------------------------------------------------------------------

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
        forall x | !eq(x, item)
          ensures Find(eq, c1, x) == Find(eq, c, x)
        {
          if Has(eq, c, x) {
            HasIndexOf(eq, c, x);
            var j := IndexOf(eq, c, x, 0);
            IndexOfSpec(eq, c, x, 0);
            assert j != i by {
              if j == i {
                assert eq(c[i], x) && eq(c[i], item);
              }
            }
            assert c1[j] == c[j];
            forall k | 0 <= k < j
              ensures !eq(c1[k], x)
            {
              if k == i {
                assert c1[k] == item;
              } else {
                assert c1[k] == c[k];
              }
            }
            IndexOfIs(eq, c1, x, j);
            FindSpec(eq, c1, x);
            FindSpec(eq, c, x);
          } else {
            forall k | 0 <= k < |c1|
              ensures !eq(c1[k], x)
            {
              if k == i {
                assert c1[k] == item;
              } else {
                assert c1[k] == c[k];
                if eq(c[k], x) {
                  HasFromIndex(eq, c, k, x);
                }
              }
            }
            IndexOfIs(eq, c1, x, |c1|);
            FindSpec(eq, c1, x);
            FindSpec(eq, c, x);
          }
        }
        forall x | eq(x, item)
          ensures Find(eq, c1, x) == Some(item)
        {
          forall k | 0 <= k < i
            ensures !eq(c1[k], x)
          {
            assert c1[k] == c[k];
            if eq(c[k], x) {
              assert eq(c[k], item);
            }
          }
          assert eq(c1[i], x);
          IndexOfIs(eq, c1, x, i);
          FindSpec(eq, c1, x);
        }
        if Distinct(eq, c) {
          DistinctReplace(eq, c, i, item);
        }
      } else {
        c1 := [item] + c;
        added := true;
        forall x | !eq(x, item)
          ensures Find(eq, c1, x) == Find(eq, c, x)
        {
          FindConcat(eq, [item], c, x);
          if Has(eq, [item], x) {
            assert eq(item, x);
          }
        }
        forall x | eq(x, item)
          ensures Find(eq, c1, x) == Some(item)
        {
          IndexOfIs(eq, c1, x, 0);
          FindSpec(eq, c1, x);
        }
        if Distinct(eq, c) {
          assert forall y :: y in c ==> !Has(eq, [item], y) by {
            forall y | y in c
              ensures !Has(eq, [item], y)
            {
              InHasIndex(c, y);
              var j: nat :| j < |c| && c[j] == y;
              if Has(eq, [item], y) {
                assert eq(item, c[j]);
                assert eq(c[j], item);
              }
            }
          }
          DistinctConcat(eq, [item], c);
        }
      }
    }

    // Remove the element at index i from a distinct bucket chain.
    lemma ChainRemoveAt(c: seq<T>, i: nat)
      requires Keying(eq, hash) && Distinct(eq, c) && i < |c|
      ensures var c1 := c[..i] + c[i + 1..];
              SubLaw(eq, c, c1, c[i]) && Distinct(eq, c1) && |c1| == |c| - 1
    {
      var x0 := c[i];
      var c1 := c[..i] + c[i + 1..];
      DistinctRemove(eq, c, i);
      forall x | eq(x, x0)
        ensures Find(eq, c1, x) == None
      {
        if Has(eq, c1, x) {
          HasIndexOf(eq, c1, x);
          var j := IndexOf(eq, c1, x, 0);
          IndexOfSpec(eq, c1, x, 0);
          if j < i {
            assert c1[j] == c[j] && eq(c[j], x) && eq(c[j], c[i]);
          } else {
            assert c1[j] == c[j + 1] && eq(c[j + 1], x) && eq(c[i], c[j + 1]);
          }
        }
        FindSpec(eq, c1, x);
      }
      forall x | !eq(x, x0)
        ensures Find(eq, c1, x) == Find(eq, c, x)
      {
        assert c == c[..i] + ([c[i]] + c[i + 1..]);
        FindConcat(eq, c[..i], [c[i]] + c[i + 1..], x);
        FindConcat(eq, [c[i]], c[i + 1..], x);
        FindConcat(eq, c[..i], c[i + 1..], x);
        if Has(eq, [c[i]], x) {
          assert eq(c[i], x);
        }
      }
    }

    // -------------------------------------------------------------------------
    // Core table operations
    // -------------------------------------------------------------------------

    // Go's Insert: replace in place (keeping the node handle live with the
    // new data) or push a fresh node at the head of its bucket list.
    method {:vcs_split_on_every_assert} Insert(item: T) returns (added: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, old(Store()), x))
      ensures added <==> !Has(eq, old(Store()), item)
      ensures length == old(length) + (if added then 1 else 0)
      ensures forall k :: 0 <= k < |buckets| && k != BucketOf(hash, |buckets|, item) ==>
                      buckets[k] == old(buckets[k]) && ids[k] == old(ids[k])
      // Handle stability: every previously live handle stays live.
      ensures forall id: nat :: old(Live(id)) ==> Live(id)
      // On replacement: no handle is created, the hit handle now holds item,
      // and every other live handle keeps its previous data.
      ensures !added ==> (ids == old(ids) && nextId == old(nextId) &&
                forall id: nat :: old(Live(id)) ==>
                  GetData(id) == (if eq(old(GetData(id)), item) then item else old(GetData(id))))
      // On addition: one fresh handle is created at old(nextId) holding item,
      // and every previously live handle keeps its previous data.
      ensures added ==> (nextId == old(nextId) + 1 &&
                Live(old(nextId)) && GetData(old(nextId)) == item &&
                (forall id: nat :: Live(id) <==> old(Live(id)) || id == old(nextId)) &&
                (forall id: nat :: old(Live(id)) ==> GetData(id) == old(GetData(id))))
    {
      var b := BucketOf(hash, |buckets|, item);
      DistinctBucket(eq, buckets, b);
      var c1, a := ChainInsert(buckets[b], item);
      ghost var oldBuckets := buckets;
      ghost var oldIds := ids;
      ghost var oldNext := nextId;
      assert forall y {:trigger y in c1} :: y in c1 ==> eq(y, item) || Has(eq, buckets[b], y) by {
        forall y | y in c1
          ensures eq(y, item) || Has(eq, buckets[b], y)
        {
          if !eq(y, item) {
            assert y in buckets[b];
            InHasIndex(buckets[b], y);
            ghost var j: nat :| j < |buckets[b]| && buckets[b][j] == y;
            HasFromIndex(eq, buckets[b], j, y);
          }
        }
      }
      assert forall y {:trigger y in c1} :: y in c1 ==> hash(y) % |buckets| == b by {
        forall y | y in c1
          ensures hash(y) % |buckets| == b
        {
          if eq(y, item) {
            SameBucket(eq, hash, y, item, |buckets|);
          } else {
            assert y in buckets[b];
          }
        }
      }
      assert old(Store()) == Flatten(old(buckets));
      InsertLaw(eq, hash, buckets, b, c1, item, a);
      buckets := buckets[b := c1];
      added := a;
      IndexOfSpec(eq, oldBuckets[b], item, 0);
      if added {
        assert c1 == [item] + oldBuckets[b];
        var newId := nextId;
        IdsPrependLaw(ids, b, newId);
        ids := ids[b := [newId] + ids[b]];
        nextId := nextId + 1;
        length := length + 1;
        assert buckets[b][0] == item;
        forall id: nat | old(Live(id))
          ensures Live(id) && GetData(id) == old(GetData(id))
        {
          FindIdFromSpec(oldIds, id, 0);
          var op := FindIdFrom(oldIds, id, 0).v;
          if op.0 == b {
            assert buckets[b][op.1 + 1] == oldBuckets[b][op.1];
          }
        }
      } else {
        ghost var idx := IndexOf(eq, oldBuckets[b], item, 0);
        forall id: nat | old(Live(id))
          ensures Live(id) &&
                  GetData(id) == (if eq(old(GetData(id)), item) then item else old(GetData(id)))
        {
          FindIdFromSpec(oldIds, id, 0);
          var pos := FindIdFrom(oldIds, id, 0).v;
          if pos.0 == b && pos.1 == idx {
            assert eq(oldBuckets[b][idx], item);
            assert buckets[b][idx] == item;
          } else {
            assert buckets[pos.0][pos.1] == oldBuckets[pos.0][pos.1];
            if eq(oldBuckets[pos.0][pos.1], item) {
              SameBucket(eq, hash, oldBuckets[pos.0][pos.1], item, |oldBuckets|);
              assert pos.0 == b;
              assert pos.1 != idx;
              assert eq(oldBuckets[b][pos.1], oldBuckets[b][idx]);
              assert !Distinct(eq, oldBuckets[b]);
            }
          }
        }
      }
    }

    // Go's Search: returns a live handle to the stored element equal to find.
    method Search(find: T) returns (rv: Option<Handle<T>>)
      requires Valid()
      ensures rv.Some? <==> Has(eq, Store(), find)
      ensures rv.Some? ==>
                Live(rv.v.id) &&
                GetData(rv.v.id) == rv.v.data &&
                Find(eq, Store(), find) == Some(rv.v.data)
      ensures rv.None? ==> Find(eq, Store(), find) == None
    {
      var b := BucketOf(hash, |buckets|, find);
      FindBucket(eq, hash, buckets, find);
      HasBucket(eq, hash, buckets, find);
      var i := ChainIndex(buckets[b], find);
      IndexOfSpec(eq, buckets[b], find, 0);
      FindSpec(eq, buckets[b], find);
      if i < |buckets[b]| {
        var id := ids[b][i];
        FindIdAt(ids, id, b, i);
        rv := Some(Handle(id, buckets[b][i]));
      } else {
        rv := None;
      }
    }

    // Internal splice-out at known bucket b and index i.
    method RemoveAt(b: nat, i: nat)
      modifies this
      requires Valid() && b < |buckets| && i < |buckets[b]|
      ensures Valid() && |buckets| == old(|buckets|)
      ensures length == old(length) - 1
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, old(buckets[b][i])) then None else Find(eq, old(Store()), x))
      ensures !Live(old(ids[b][i]))
      ensures forall id: nat :: Live(id) <==> old(Live(id)) && id != old(ids[b][i])
      ensures forall id: nat :: Live(id) ==> GetData(id) == old(GetData(id))
      ensures forall k :: 0 <= k < |buckets| && k != b ==>
                      buckets[k] == old(buckets[k]) && ids[k] == old(ids[k])
    {
      ghost var oldBuckets := buckets;
      ghost var oldIds := ids;
      var x0 := buckets[b][i];
      var goneId := ids[b][i];
      DistinctBucket(eq, buckets, b);
      ChainRemoveAt(buckets[b], i);
      var c1 := buckets[b][..i] + buckets[b][i + 1..];
      var i1 := ids[b][..i] + ids[b][i + 1..];
      assert b == BucketOf(hash, |buckets|, x0);
      assert forall y {:trigger y in c1} :: y in c1 ==> hash(y) % |buckets| == b by {
        forall y | y in c1
          ensures hash(y) % |buckets| == b
        {
          InHasIndex(c1, y);
          ghost var j: nat :| j < |c1| && c1[j] == y;
          if j < i {
            assert oldBuckets[b][j] == y && y in oldBuckets[b];
          } else {
            assert oldBuckets[b][j + 1] == y && y in oldBuckets[b];
          }
        }
      }
      LengthUpdate(buckets, b, c1);
      RemoveBucketLaw(eq, hash, buckets, b, c1, x0);
      buckets := buckets[b := c1];
      ids := ids[b := i1];
      length := length - 1;

      assert UniqueIds(ids) by {
        forall b1, j1, b2, j2 |
          0 <= b1 < |ids| && 0 <= j1 < |ids[b1]| &&
          0 <= b2 < |ids| && 0 <= j2 < |ids[b2]| &&
          ids[b1][j1] == ids[b2][j2]
          ensures b1 == b2 && j1 == j2
        {
          var oj1 := if b1 == b && j1 >= i then j1 + 1 else j1;
          var oj2 := if b2 == b && j2 >= i then j2 + 1 else j2;
          assert oldIds[b1][oj1] == ids[b1][j1];
          assert oldIds[b2][oj2] == ids[b2][j2];
        }
      }
      assert IdsBelow(ids, nextId) by {
        forall bk, jk | 0 <= bk < |ids| && 0 <= jk < |ids[bk]|
          ensures ids[bk][jk] < nextId
        {
          var ojk := if bk == b && jk >= i then jk + 1 else jk;
          assert oldIds[bk][ojk] == ids[bk][jk];
        }
      }
      assert !Live(goneId) by {
        FindIdFromSpec(ids, goneId, 0);
        if FindIdFrom(ids, goneId, 0).Some? {
          var pos := FindIdFrom(ids, goneId, 0).v;
          var oj := if pos.0 == b && pos.1 >= i then pos.1 + 1 else pos.1;
          assert oldIds[pos.0][oj] == goneId == oldIds[b][i];
          assert pos.0 == b && oj == i;
        }
      }
      forall id: nat | old(Live(id)) && id != goneId
        ensures Live(id) && GetData(id) == old(GetData(id))
      {
        FindIdFromSpec(oldIds, id, 0);
        var pos := FindIdFrom(oldIds, id, 0).v;
        if pos.0 == b {
          assert pos.1 != i;
          if pos.1 < i {
            FindIdAt(ids, id, b, pos.1);
            assert buckets[b][pos.1] == oldBuckets[b][pos.1];
          } else {
            FindIdAt(ids, id, b, pos.1 - 1);
            assert buckets[b][pos.1 - 1] == oldBuckets[b][pos.1];
          }
        } else {
          FindIdAt(ids, id, pos.0, pos.1);
        }
      }
      forall id: nat | Live(id)
        ensures old(Live(id)) && id != goneId
      {
        FindIdFromSpec(ids, id, 0);
        var pos := FindIdFrom(ids, id, 0).v;
        var oj := if pos.0 == b && pos.1 >= i then pos.1 + 1 else pos.1;
        assert oldIds[pos.0][oj] == id;
        FindIdAt(oldIds, id, pos.0, oj);
      }
    }

    // Go's Delete: locate the element equal to find and unlink it.
    method Delete(find: T) returns (found: bool)
      modifies this
      requires Valid()
      ensures Valid() && |buckets| == old(|buckets|)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, find) then None else Find(eq, old(Store()), x))
      ensures found <==> Has(eq, old(Store()), find)
      ensures length == old(length) - (if found then 1 else 0)
      ensures forall k :: 0 <= k < |buckets| && k != BucketOf(hash, |buckets|, find) ==>
                      buckets[k] == old(buckets[k]) && ids[k] == old(ids[k])
    {
      var b := BucketOf(hash, |buckets|, find);
      HasBucket(eq, hash, buckets, find);
      FindBucket(eq, hash, buckets, find);
      var i := ChainIndex(buckets[b], find);
      IndexOfSpec(eq, buckets[b], find, 0);
      if i < |buckets[b]| {
        ghost var target := buckets[b][i];
        assert eq(target, find);
        RemoveAt(b, i);
        forall x
          ensures Find(eq, Store(), x) == (if eq(x, find) then None else Find(eq, old(Store()), x))
        {
          assert eq(x, target) <==> eq(x, find);
        }
        return true;
      } else {
        FindSpec(eq, Store(), find);
        forall x | eq(x, find)
          ensures Find(eq, Store(), x) == None
        {
          HasEquiv(eq, Store(), find, x);
          FindSpec(eq, Store(), x);
        }
        return false;
      }
    }

    // Go's DeleteFound: unlink a live element directly from the bucket chosen
    // by hashing its own data — no other bucket is touched.
    method DeleteFound(id: nat) returns (found: bool)
      modifies this
      requires Valid() && Live(id)
      ensures found
      ensures Valid() && |buckets| == old(|buckets|)
      ensures length == old(length) - 1
      ensures !Live(id)
      ensures forall h: nat :: Live(h) <==> old(Live(h)) && h != id
      ensures forall h: nat :: Live(h) ==> GetData(h) == old(GetData(h))
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, old(GetData(id))) then None else Find(eq, old(Store()), x))
      ensures forall k :: 0 <= k < |buckets| && k != BucketOf(hash, |buckets|, old(GetData(id))) ==>
                      buckets[k] == old(buckets[k]) && ids[k] == old(ids[k])
    {
      var data := GetData(id);
      var b := BucketOf(hash, |buckets|, data);
      FindIdFromSpec(ids, id, 0);
      var pos := FindIdFrom(ids, id, 0).v;
      assert buckets[pos.0][pos.1] == data;
      assert hash(data) % |buckets| == pos.0;
      assert b == pos.0;
      var jOpt := FindIdInBucket(ids[b], id);
      FindIdInBucketSpec(ids[b], id);
      assert id in ids[b] by {
        assert ids[b][pos.1] == id;
      }
      var j := jOpt.v;
      assert ids[b][j] == id == ids[b][pos.1];
      assert j == pos.1;
      RemoveAt(b, j);
      return true;
    }

    // Handle stability across replacement followed by O(1) DeleteFound.
    method HandleSurvivesReplace(a: T, b: T)
      modifies this
      requires Valid() && eq(a, b)
      ensures Valid()
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, a) then None else Find(eq, old(Store()), x))
    {
      var _ := Insert(a);
      var h := Search(a);
      assert h.Some? && Live(h.v.id) && GetData(h.v.id) == a;
      var added2 := Insert(b);
      assert !added2;
      assert Live(h.v.id) && GetData(h.v.id) == b;
      var removed := DeleteFound(h.v.id);
      assert removed && !Live(h.v.id);
      forall x
        ensures Find(eq, Store(), x) == (if eq(x, a) then None else Find(eq, old(Store()), x))
      {
        assert eq(x, b) <==> eq(x, a);
      }
    }

    // -------------------------------------------------------------------------
    // Queries, Truncate, Equal, Clone
    // -------------------------------------------------------------------------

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
      ensures forall id: nat :: !Live(id)
    {
      var e: seq<T> := [];
      var ei: seq<nat> := [];
      buckets := seq(|buckets|, i => e);
      ids := seq(|buckets|, i => ei);
      length := 0;
      FlattenEmpties(|buckets|, e);
      forall id: nat
        ensures !Live(id)
      {
        FindIdFromSpec(ids, id, 0);
      }
    }

    method Contains(find: T) returns (b: bool)
      requires Valid()
      ensures b <==> Has(eq, Store(), find)
    {
      var r := Search(find);
      return r.Some?;
    }

    method Slice() returns (s: seq<T>)
      requires Valid()
      ensures s == Store()
    {
      s := Elements(buckets);
      ElementsIsFlatten(buckets);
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

    method Equal(other: HashTabDll<T>) returns (rv: bool)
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

    // Go's Clone: a fresh table with identical newest-first bucket layout
    // (rebuilt by AppendAtTail in Go, so each bucket sequence is identical).
    method Clone() returns (dup: HashTabDll<T>)
      requires Valid()
      ensures fresh(dup) && dup.Valid()
      ensures dup.eq == eq && dup.hash == hash
      ensures dup.buckets == buckets && dup.length == length && dup.Store() == Store()
      ensures this.Valid() && Store() == old(Store())
    {
      dup := new HashTabDll<T>(eq, hash, |buckets|);
      dup.buckets := buckets;
      dup.ids := ids;
      dup.length := length;
      dup.nextId := nextId;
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
        ii := ii + 1;
      }
      assert |ps| == visited by {
        PairsOfLength(0, buckets);
        FlattenSplitAll(buckets);
      }
      NumCalledAll(ps, fx);
    }

    method All(accept: (int, T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |PairsOf(0, buckets)| ==>
                         accept(PairsOf(0, buckets)[j].0, PairsOf(0, buckets)[j].1))
      ensures buckets == old(buckets) && length == old(length)
    {
      var completed, visited := Walk(accept);
      done := completed;
    }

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
