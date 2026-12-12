// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 9 shared specifications for the hash tables (hash_tab, hash_tab_bt,
// hash_tab_dll, hash_grow): elements with a caller-supplied equality and
// hash, the store abstraction the tables refine, and the laws of a table
// laid out as buckets that the models' proofs use.  The table models
// include this file; the driver includes it through them.
//
// A keying is a pair (eq, hash) under the packages' own contract: eq is an
// equivalence relation, and equal elements hash equal (Agrees).  A store is
// a sequence holding at most one element of each class; a table is
// described class by class:
//
//   Has(eq, s, x)      — s holds an element equal to x
//   Find(eq, s, x)     — that element, if any
//   Distinct(eq, s)    — no two elements of s are equal
//
// and, for a table that keeps its elements in buckets chosen by the hash,
//
//   Flatten(bs)        — the elements of all the buckets, in bucket order
//   Placed(bs, hash)   — every element sits in the bucket its hash picks
//
// with the laws the table proofs need: a change to one bucket changes the
// store's answers only for that bucket's classes; an element's class lives
// in its own bucket alone; a bucket replaced by elements of its own classes
// leaves the store distinct and placed; and two distinct stores of equal
// size, one contained in the other, hold the same classes.
//
// Solving note (as crc.dfy): the recursive functions are {:opaque}; their
// behaviour is stated once, in IndexOfSpec and IndexOfIs, and every other
// law is derived from those two without unfolding.

module HashSpecs {
  // -------------------------------------------------------------------------
  // 1. Keyed elements
  // -------------------------------------------------------------------------

  // Equality is an equivalence relation.
  ghost predicate IsEq<T(!new)>(eq: (T, T) -> bool) {
    (forall a :: eq(a, a)) &&
    (forall a, b :: eq(a, b) ==> eq(b, a)) &&
    (forall a, b, c :: eq(a, b) && eq(b, c) ==> eq(a, c))
  }

  // Equal elements hash equal.
  ghost predicate Agrees<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat) {
    forall a, b :: eq(a, b) ==> hash(a) == hash(b)
  }

  // The contract the constructors state for the two functions.
  ghost predicate Keying<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat) {
    IsEq(eq) && Agrees(eq, hash)
  }

  // Equal elements sit in the same bucket: the hash picks the bucket.
  lemma SameBucket<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat, a: T, b: T, size: nat)
    requires Agrees(eq, hash) && eq(a, b) && size >= 1
    ensures hash(a) % size == hash(b) % size
  {
  }

  // -------------------------------------------------------------------------
  // 2. A store
  // -------------------------------------------------------------------------

  // The first index at or after `from` whose element equals x; |s| if none.
  ghost function {:opaque} IndexOf<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, from: nat): nat
    requires from <= |s|
    decreases |s| - from
  {
    if from == |s| then from
    else if eq(s[from], x) then from
    else IndexOf(eq, s, x, from + 1)
  }

  lemma IndexOfUnfold<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, from: nat)
    requires from <= |s|
    ensures IndexOf(eq, s, x, from) ==
            (if from == |s| then from
             else if eq(s[from], x) then from
             else IndexOf(eq, s, x, from + 1))
  {
    assert IndexOf(eq, s, x, from) ==
           (if from == |s| then from
            else if eq(s[from], x) then from
            else IndexOf(eq, s, x, from + 1)) by {
      reveal IndexOf();
    }
  }

  // What IndexOf answers: a position in range, nothing equal to x before
  // it, and an element equal to x unless it is |s|.
  lemma IndexOfSpec<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, from: nat)
    requires from <= |s|
    ensures var i := IndexOf(eq, s, x, from);
            from <= i <= |s| &&
            (forall j :: from <= j < i ==> !eq(s[j], x)) &&
            (i < |s| ==> eq(s[i], x))
    decreases |s| - from
  {
    IndexOfUnfold(eq, s, x, from);
    var i := IndexOf(eq, s, x, from);
    if i > from {
      assert from < |s| && !eq(s[from], x);
      IndexOfSpec(eq, s, x, from + 1);
      var rest := IndexOf(eq, s, x, from + 1);
      assert i == rest;
      assert forall j :: from + 1 <= j < rest ==> !eq(s[j], x);
    }
  }

  // And nothing else does: any position with those three properties is the
  // one IndexOf answers.
  lemma IndexOfIs<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, i: nat)
    requires i <= |s|
    requires forall j :: 0 <= j < i ==> !eq(s[j], x)
    requires i < |s| ==> eq(s[i], x)
    ensures IndexOf(eq, s, x, 0) == i
  {
    IndexOfSpec(eq, s, x, 0);
    var k := IndexOf(eq, s, x, 0);
    if k < i {
      assert k < |s|;
    } else if k > i {
      assert i < |s|;
    }
  }

  // The store holds an element equal to x.
  ghost predicate Has<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T) {
    exists i {:trigger eq(s[i], x)} :: 0 <= i < |s| && eq(s[i], x)
  }

  // No two elements of the store are equal.
  ghost predicate Distinct<T(!new)>(eq: (T, T) -> bool, s: seq<T>) {
    forall i, j {:trigger s[i], s[j]} :: 0 <= i < j < |s| ==> !eq(s[i], s[j])
  }

  datatype Option<T(!new)> = None | Some(v: T)

  // The element of s equal to x, if s holds one.
  ghost function Find<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T): Option<T> {
    var i := IndexOf(eq, s, x, 0);
    if i < |s| then Some(s[i]) else None
  }

  // Find is membership: it answers exactly when s holds an element equal
  // to x, and then that is what it answers.
  lemma FindSpec<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T)
    ensures Find(eq, s, x).Some? <==> Has(eq, s, x)
    ensures Find(eq, s, x).Some? ==> (eq(Find(eq, s, x).v, x) &&
                                      Find(eq, s, x).v == s[IndexOf(eq, s, x, 0)])
  {
    IndexOfSpec(eq, s, x, 0);
    var i := IndexOf(eq, s, x, 0);
    if i < |s| {
      HasFromIndex(eq, s, i, x);
    }
  }

  // An element at an index in range makes the class present.
  lemma HasFromIndex<T(!new)>(eq: (T, T) -> bool, s: seq<T>, i: nat, x: T)
    requires i < |s| && eq(s[i], x)
    ensures Has(eq, s, x)
  {
  }

  // A class present gives an index.
  lemma HasIndexOf<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T)
    requires Has(eq, s, x)
    ensures IndexOf(eq, s, x, 0) < |s| && eq(s[IndexOf(eq, s, x, 0)], x)
  {
    IndexOfSpec(eq, s, x, 0);
  }

  // A class is a class: Has and Find do not see the representative.
  lemma HasEquiv<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, y: T)
    requires IsEq(eq) && eq(x, y)
    ensures Has(eq, s, x) <==> Has(eq, s, y)
    ensures Find(eq, s, x) == Find(eq, s, y)
  {
    IndexOfSpec(eq, s, x, 0);
    var i := IndexOf(eq, s, x, 0);
    IndexOfIs(eq, s, y, i);
  }

  // In a distinct store the element equal to x is unique.
  lemma FindUnique<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, i: nat)
    requires IsEq(eq) && Distinct(eq, s)
    requires i < |s| && eq(s[i], x)
    ensures Find(eq, s, x) == Some(s[i])
  {
    IndexOfSpec(eq, s, x, 0);
    var at := IndexOf(eq, s, x, 0);
    if at < i {
      assert eq(s[at], s[i]) by {
        assert eq(s[at], x) && eq(x, s[i]);
      }
      assert !Distinct(eq, s);
    } else if at > i {
      assert !eq(s[i], x);
    }
    assert at == i;
  }

  // A concatenation holds x's class iff one of its parts does, and finds
  // it in the first part that does.
  lemma FindConcat<T(!new)>(eq: (T, T) -> bool, a: seq<T>, b: seq<T>, x: T)
    ensures Has(eq, a + b, x) <==> Has(eq, a, x) || Has(eq, b, x)
    ensures Find(eq, a + b, x) == (if Has(eq, a, x) then Find(eq, a, x) else Find(eq, b, x))
    ensures IndexOf(eq, a + b, x, 0) ==
            (if Has(eq, a, x) then IndexOf(eq, a, x, 0) else |a| + IndexOf(eq, b, x, 0))
  {
    IndexOfSpec(eq, a, x, 0);
    IndexOfSpec(eq, b, x, 0);
    var ia := IndexOf(eq, a, x, 0);
    var ib := IndexOf(eq, b, x, 0);
    if ia < |a| {
      HasFromIndex(eq, a, ia, x);
      IndexOfIs(eq, a + b, x, ia);
      assert (a + b)[ia] == a[ia];
    } else {
      if ib < |b| {
        HasFromIndex(eq, b, ib, x);
        assert (a + b)[|a| + ib] == b[ib];
        HasFromIndex(eq, a + b, |a| + ib, x);
      }
      IndexOfIs(eq, a + b, x, |a| + ib);
      assert !Has(eq, a, x);
      assert forall j :: 0 <= j < |a| ==> (a + b)[j] == a[j];
    }
  }

  // Membership of a concatenation, element by element.
  lemma InConcat<T(!new)>(a: seq<T>, b: seq<T>, y: T)
    ensures y in a + b <==> y in a || y in b
  {
  }

  // Removing the element at i: a class other than that element's is then
  // found where it was, or one place earlier.
  lemma RemoveLaw<T(!new)>(eq: (T, T) -> bool, s: seq<T>, i: nat, x: T)
    requires i < |s| && !eq(s[i], x)
    ensures var p := IndexOf(eq, s, x, 0);
            var r := s[..i] + s[i + 1..];
            (p < i ==> IndexOf(eq, r, x, 0) == p) &&
            (i < p < |s| ==> IndexOf(eq, r, x, 0) == p - 1) &&
            (p == |s| ==> IndexOf(eq, r, x, 0) == |s| - 1)
  {
    IndexOfSpec(eq, s, x, 0);
    var p := IndexOf(eq, s, x, 0);
    var r := s[..i] + s[i + 1..];
    assert |r| == |s| - 1;
    assert forall j :: 0 <= j < |r| ==> r[j] == (if j < i then s[j] else s[j + 1]);
    assert forall j :: 0 <= j < p ==> !eq(s[j], x);
    if p == i {
      assert p < |s| && eq(s[p], x);
    }
    if p < i {
      IndexOfIs(eq, r, x, p);
    } else if i < p && p < |s| {
      IndexOfIs(eq, r, x, p - 1);
    } else {
      assert p == |s|;
      assert IndexOf(eq, r, x, 0) == |r| by {
        IndexOfIs(eq, r, x, |r|);
      }
    }
  }

  // The element of s equal to x that comes last, if any.
  ghost function {:opaque} LastEq<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T): Option<T>
    decreases |s|
  {
    if |s| == 0 then None
    else if eq(s[|s| - 1], x) then Some(s[|s| - 1])
    else LastEq(eq, s[..|s| - 1], x)
  }

  lemma LastEqUnfold<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T)
    ensures LastEq(eq, s, x) ==
            (if |s| == 0 then None
             else if eq(s[|s| - 1], x) then Some(s[|s| - 1])
             else LastEq(eq, s[..|s| - 1], x))
  {
    assert LastEq(eq, s, x) ==
           (if |s| == 0 then None
            else if eq(s[|s| - 1], x) then Some(s[|s| - 1])
            else LastEq(eq, s[..|s| - 1], x)) by {
      reveal LastEq();
    }
  }

  // LastEq answers exactly when s holds an element equal to x, and then
  // answers one equal to x.
  lemma LastEqSpec<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T)
    ensures LastEq(eq, s, x).Some? <==> Has(eq, s, x)
    ensures LastEq(eq, s, x).Some? ==> eq(LastEq(eq, s, x).v, x)
    decreases |s|
  {
    LastEqUnfold(eq, s, x);
    if |s| > 0 && !eq(s[|s| - 1], x) {
      LastEqSpec(eq, s[..|s| - 1], x);
      FindConcat(eq, s[..|s| - 1], [s[|s| - 1]], x);
    }
  }

  // A suffix of a distinct store is distinct.
  lemma DistinctSuffix<T(!new)>(eq: (T, T) -> bool, s: seq<T>, i: nat)
    requires Distinct(eq, s) && i <= |s|
    ensures Distinct(eq, s[i..])
  {
  }

  // A store stays distinct when an element is removed.
  lemma DistinctRemove<T(!new)>(eq: (T, T) -> bool, s: seq<T>, i: nat)
    requires Distinct(eq, s) && i < |s|
    ensures Distinct(eq, s[..i] + s[i + 1..])
  {
    var r := s[..i] + s[i + 1..];
    forall p, q | 0 <= p < q < |r|
      ensures !eq(r[p], r[q])
    {
      if q < i {
        assert r[p] == s[p] && r[q] == s[q];
      } else if p >= i {
        assert r[p] == s[p + 1] && r[q] == s[q + 1];
      } else {
        assert r[p] == s[p] && r[q] == s[q + 1];
      }
    }
  }

  // A store stays distinct when an element whose class it does not hold
  // is added at the end.
  lemma DistinctSnoc<T(!new)>(eq: (T, T) -> bool, s: seq<T>, y: T)
    requires IsEq(eq) && Distinct(eq, s) && !Has(eq, s, y)
    ensures Distinct(eq, s + [y])
  {
    forall p, q | 0 <= p < q < |s + [y]|
      ensures !eq((s + [y])[p], (s + [y])[q])
    {
      if q < |s| {
        assert (s + [y])[p] == s[p] && (s + [y])[q] == s[q];
      } else {
        assert p < |s| && (s + [y])[p] == s[p] && (s + [y])[q] == y;
        assert !eq(s[p], y) by {
          if eq(s[p], y) {
            HasFromIndex(eq, s, p, y);
          }
        }
      }
    }
  }

  // Two distinct stores of equal size, one contained in the other, hold
  // the same classes.
  lemma ClassesEqual<T(!new)>(eq: (T, T) -> bool, s: seq<T>, t: seq<T>)
    requires IsEq(eq) && Distinct(eq, s) && Distinct(eq, t)
    requires |s| == |t|
    requires forall i :: 0 <= i < |s| ==> Has(eq, t, s[i])
    ensures forall x :: Has(eq, s, x) <==> Has(eq, t, x)
    decreases |s|
  {
    if |s| > 0 {
      var a := s[0];
      HasIndexOf(eq, t, a);
      var j := IndexOf(eq, t, a, 0);
      var s1 := s[1..];
      var t1 := t[..j] + t[j + 1..];
      DistinctSuffix(eq, s, 1);
      DistinctRemove(eq, t, j);
      assert |t1| == |t| - 1;
      forall i | 0 <= i < |s1|
        ensures Has(eq, t1, s1[i])
      {
        assert s1[i] == s[i + 1];
        HasIndexOf(eq, t, s[i + 1]);
        var m := IndexOf(eq, t, s[i + 1], 0);
        assert m != j by {
          if m == j {
            assert eq(t[j], a) && eq(t[m], s[i + 1]);
            assert eq(a, s[i + 1]) by {
              assert eq(t[j], s[i + 1]) && eq(t[j], a) && eq(a, t[j]);
            }
            assert !Distinct(eq, s);
          }
        }
        if m < j {
          HasFromIndex(eq, t1, m, s[i + 1]);
        } else {
          HasFromIndex(eq, t1, m - 1, s[i + 1]);
        }
      }
      ClassesEqual(eq, s1, t1);
      assert s == [a] + s1;
      assert t == t[..j] + [t[j]] + t[j + 1..];
      assert t1 == t[..j] + t[j + 1..];
      forall x
        ensures Has(eq, s, x) <==> Has(eq, t, x)
      {
        FindConcat(eq, [a], s1, x);
        FindConcat(eq, t[..j], [t[j]] + t[j + 1..], x);
        FindConcat(eq, [t[j]], t[j + 1..], x);
        FindConcat(eq, t[..j], t[j + 1..], x);
        HasEquiv(eq, t1, a, t[j]);
        assert eq(t[j], a) by {
          HasIndexOf(eq, t, a);
          IndexOfSpec(eq, t, a, 0);
        }
      }
    }
  }

  // -------------------------------------------------------------------------
  // 3. Buckets
  // -------------------------------------------------------------------------

  // The elements of all the buckets, in bucket order and — within a bucket
  // — in the bucket's own order.
  ghost function {:opaque} Flatten<T(!new)>(bs: seq<seq<T>>): seq<T>
    decreases |bs|
  {
    if |bs| == 0 then [] else bs[0] + Flatten(bs[1..])
  }

  lemma FlattenUnfold<T(!new)>(bs: seq<seq<T>>)
    ensures Flatten(bs) == (if |bs| == 0 then [] else bs[0] + Flatten(bs[1..]))
  {
    assert Flatten(bs) == (if |bs| == 0 then [] else bs[0] + Flatten(bs[1..])) by {
      reveal Flatten();
    }
  }

  // The buckets split at b: before b, b itself, after b.
  lemma FlattenSplit<T(!new)>(bs: seq<seq<T>>, b: nat)
    requires b < |bs|
    ensures Flatten(bs) == Flatten(bs[..b]) + bs[b] + Flatten(bs[b + 1..])
    decreases b
  {
    FlattenUnfold(bs);
    FlattenUnfold(bs[..0]);
    if b > 0 {
      FlattenUnfold(bs[..b]);
      assert bs[..b][0] == bs[0];
      assert bs[..b][1..] == bs[1..b];
      FlattenSplit(bs[1..], b - 1);
      assert bs[1..][..b - 1] == bs[1..b];
      assert bs[1..][b - 1] == bs[b];
      assert bs[1..][b..] == bs[b + 1..];
      assert Flatten(bs[..b]) == bs[0] + Flatten(bs[1..b]);
      assert Flatten(bs) == bs[0] + (Flatten(bs[1..b]) + bs[b] + Flatten(bs[b + 1..]));
      assert Flatten(bs) == Flatten(bs[..b]) + bs[b] + Flatten(bs[b + 1..]);
    }
  }

  // Flatten of two bucket lists in a row.
  lemma FlattenAppend<T(!new)>(p: seq<seq<T>>, q: seq<seq<T>>)
    ensures Flatten(p + q) == Flatten(p) + Flatten(q)
    decreases |p|
  {
    FlattenUnfold(p);
    FlattenUnfold(p + q);
    if |p| > 0 {
      assert (p + q)[0] == p[0];
      assert (p + q)[1..] == p[1..] + q;
      FlattenAppend(p[1..], q);
    } else {
      assert p == [];
      assert p + q == q;
      FlattenUnfold(q);
    }
  }

  // The buckets other than b, in order.
  function Others<T(!new)>(bs: seq<seq<T>>, b: nat): seq<seq<T>>
    requires b < |bs|
  {
    bs[..b] + bs[b + 1..]
  }

  // Their elements are the store without bucket b's own.
  lemma FlattenOthers<T(!new)>(bs: seq<seq<T>>, b: nat)
    requires b < |bs|
    ensures Flatten(Others(bs, b)) == Flatten(bs[..b]) + Flatten(bs[b + 1..])
  {
    FlattenAppend(bs[..b], bs[b + 1..]);
  }

  // A change to one bucket is a change to its elements only: the store is
  // the prefix, the new bucket, the suffix.
  lemma FlattenUpdate<T(!new)>(bs: seq<seq<T>>, b: nat, c: seq<T>)
    requires b < |bs|
    ensures Flatten(bs[b := c]) == Flatten(bs[..b]) + (c + Flatten(bs[b + 1..]))
  {
    FlattenSplit(bs[b := c], b);
    assert bs[b := c][..b] == bs[..b];
    assert bs[b := c][b + 1..] == bs[b + 1..];
    assert bs[b := c][b] == c;
    assert Flatten(bs[b := c]) == Flatten(bs[..b]) + bs[b := c][b] + Flatten(bs[b + 1..]);
  }

  // An element of the flattened store is in some bucket, and conversely.
  lemma InFlatten<T(!new)>(bs: seq<seq<T>>, y: T)
    ensures y in Flatten(bs) <==> exists b {:trigger y in bs[b]} :: 0 <= b < |bs| && y in bs[b]
    decreases |bs|
  {
    FlattenUnfold(bs);
    if |bs| > 0 {
      InFlatten(bs[1..], y);
      InConcat(bs[0], Flatten(bs[1..]), y);
    }
  }

  // An element of a sequence is at an index of it.
  lemma InHasIndex<T(!new)>(s: seq<T>, y: T)
    requires y in s
    ensures exists i {:trigger s[i]} :: 0 <= i < |s| && s[i] == y
  {
  }

  // A class present in the flattened store is present in some bucket.
  lemma HasInBuckets<T(!new)>(eq: (T, T) -> bool, bs: seq<seq<T>>, x: T)
    requires Has(eq, Flatten(bs), x)
    ensures exists b {:trigger Has(eq, bs[b], x)} :: 0 <= b < |bs| && Has(eq, bs[b], x)
  {
    HasIndexOf(eq, Flatten(bs), x);
    var i := IndexOf(eq, Flatten(bs), x, 0);
    InFlatten(bs, Flatten(bs)[i]);
    var b: nat :| 0 <= b < |bs| && Flatten(bs)[i] in bs[b];
    assert Has(eq, bs[b], x) by {
      InHasIndex(bs[b], Flatten(bs)[i]);
      var k: nat :| k < |bs[b]| && bs[b][k] == Flatten(bs)[i];
      HasFromIndex(eq, bs[b], k, x);
    }
  }

  // Every element sits in the bucket its hash picks.
  ghost predicate Placed<T(!new)>(bs: seq<seq<T>>, hash: (T) -> nat) {
    forall b, i {:trigger bs[b][i]} ::
      0 <= b < |bs| && 0 <= i < |bs[b]| ==> hash(bs[b][i]) % |bs| == b
  }

  // An element's own bucket.
  function BucketOf<T(!new)>(hash: (T) -> nat, size: nat, x: T): nat
    requires size >= 1
  {
    hash(x) % size
  }

  // A class present in bucket b hashes to b, and no other bucket holds it.
  lemma {:vcs_split_on_every_assert} ClassOnlyInBucket<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat,
                                                              bs: seq<seq<T>>, b: nat, x: T)
    requires Keying(eq, hash) && Placed(bs, hash) && b < |bs|
    requires Has(eq, bs[b], x)
    ensures hash(x) % |bs| == b
    ensures !Has(eq, Flatten(Others(bs, b)), x)
  {
    HasIndexOf(eq, bs[b], x);
    var i := IndexOf(eq, bs[b], x, 0);
    SameBucket(eq, hash, bs[b][i], x, |bs|);
    assert hash(x) % |bs| == b;
    if Has(eq, Flatten(Others(bs, b)), x) {
      HasInBuckets(eq, Others(bs, b), x);
      var b1: nat :| 0 <= b1 < |Others(bs, b)| && Has(eq, Others(bs, b)[b1], x);
      HasIndexOf(eq, Others(bs, b)[b1], x);
      var i1 := IndexOf(eq, Others(bs, b)[b1], x, 0);
      var y := Others(bs, b)[b1][i1];
      SameBucket(eq, hash, y, x, |bs|);
      assert hash(y) % |bs| == b;
      assert Others(bs, b)[..b] == bs[..b];
      assert Others(bs, b)[b..] == bs[b + 1..];
      assert |Others(bs, b)| == |bs| - 1;
      if b1 < b {
        assert Others(bs, b)[b1] == bs[b1];
        assert hash(y) % |bs| == b1;
      } else {
        assert Others(bs, b)[b1] == bs[b1 + 1];
        assert hash(y) % |bs| == b1 + 1;
      }
      assert false;
    }
  }

  // A class absent from its own bucket is absent from the store.
  lemma ClassInOwnBucket<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat, bs: seq<seq<T>>, x: T)
    requires Keying(eq, hash) && Placed(bs, hash) && |bs| >= 1
    requires !Has(eq, bs[BucketOf(hash, |bs|, x)], x)
    ensures !Has(eq, Flatten(bs), x)
  {
    if Has(eq, Flatten(bs), x) {
      HasInBuckets(eq, bs, x);
      var b: nat :| 0 <= b < |bs| && Has(eq, bs[b], x);
      ClassOnlyInBucket(eq, hash, bs, b, x);
    }
  }

  // No other bucket holds a class that lives in bucket b: an element's
  // class is looked up in its own bucket alone.
  // No bucket but x's own holds x's class: neither the buckets before it
  // nor the ones after it do.
  lemma {:vcs_split_on_every_assert} NotInParts<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat,
                                                       bs: seq<seq<T>>, x: T)
    requires Keying(eq, hash) && Placed(bs, hash) && |bs| >= 1
    ensures var b := BucketOf(hash, |bs|, x);
            !Has(eq, Flatten(bs[..b]), x) && !Has(eq, Flatten(bs[b + 1..]), x)
  {
    var b := BucketOf(hash, |bs|, x);
    FlattenSplit(bs, b);
    FindConcat(eq, Flatten(bs[..b]) + bs[b], Flatten(bs[b + 1..]), x);
    FindConcat(eq, Flatten(bs[..b]), bs[b], x);
    if Has(eq, bs[b], x) {
      ClassOnlyInBucket(eq, hash, bs, b, x);
      FlattenOthers(bs, b);
      FindConcat(eq, Flatten(bs[..b]), Flatten(bs[b + 1..]), x);
    } else {
      ClassInOwnBucket(eq, hash, bs, x);
    }
  }

  // The buckets other than x's own never hold its class.
  lemma NotInOthers<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat, bs: seq<seq<T>>, x: T)
    requires Keying(eq, hash) && Placed(bs, hash) && |bs| >= 1
    ensures !Has(eq, Flatten(Others(bs, BucketOf(hash, |bs|, x))), x)
  {
    var b := BucketOf(hash, |bs|, x);
    NotInParts(eq, hash, bs, x);
    FlattenOthers(bs, b);
    FindConcat(eq, Flatten(bs[..b]), Flatten(bs[b + 1..]), x);
  }

  // In a placed store x's class is looked up in its own bucket.
  // In a placed store, x's class is present in the whole store exactly
  // when it is present in x's own bucket.
  lemma {:vcs_split_on_every_assert} HasBucket<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat,
                                                     bs: seq<seq<T>>, x: T)
    requires Keying(eq, hash) && Placed(bs, hash) && |bs| >= 1
    ensures Has(eq, Flatten(bs), x) <==> Has(eq, bs[BucketOf(hash, |bs|, x)], x)
  {
    var b := BucketOf(hash, |bs|, x);
    NotInParts(eq, hash, bs, x);
    FlattenSplit(bs, b);
    FindConcat(eq, Flatten(bs[..b]) + bs[b], Flatten(bs[b + 1..]), x);
    FindConcat(eq, Flatten(bs[..b]), bs[b], x);
  }

  // In a placed store x's class is looked up in its own bucket.
  lemma {:vcs_split_on_every_assert} FindBucket<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat,
                                                       bs: seq<seq<T>>, x: T)
    requires Keying(eq, hash) && Placed(bs, hash) && |bs| >= 1
    ensures Find(eq, Flatten(bs), x) == Find(eq, bs[BucketOf(hash, |bs|, x)], x)
  {
    var b := BucketOf(hash, |bs|, x);
    NotInParts(eq, hash, bs, x);
    FlattenSplit(bs, b);
    assert Flatten(bs) == Flatten(bs[..b]) + (bs[b] + Flatten(bs[b + 1..]));
    FindConcat(eq, Flatten(bs[..b]), bs[b] + Flatten(bs[b + 1..]), x);
    FindConcat(eq, bs[b], Flatten(bs[b + 1..]), x);
    FindSpec(eq, Flatten(bs[..b]), x);
    FindSpec(eq, Flatten(bs[b + 1..]), x);
    FindSpec(eq, bs[b], x);
  }

  // An element of the buckets other than b does not hash to b.
  lemma OthersPlaced<T(!new)>(bs: seq<seq<T>>, hash: (T) -> nat, b: nat, z: T)
    requires Placed(bs, hash) && b < |bs|
    requires z in Flatten(bs[..b]) + Flatten(bs[b + 1..])
    ensures hash(z) % |bs| != b
  {
    FlattenOthers(bs, b);
    InFlatten(Others(bs, b), z);
    var b1: nat :| 0 <= b1 < |Others(bs, b)| && z in Others(bs, b)[b1];
    InHasIndex(Others(bs, b)[b1], z);
    var i1: nat :| i1 < |Others(bs, b)[b1]| && Others(bs, b)[b1][i1] == z;
    if b1 < b {
      assert Others(bs, b)[b1] == bs[b1];
      assert b1 != b;
    } else {
      assert Others(bs, b)[b1] == bs[b1 + 1];
      assert b1 + 1 != b;
    }
  }

  // The union of two stores of disjoint classes is distinct.
  lemma DistinctConcat<T(!new)>(eq: (T, T) -> bool, a: seq<T>, b: seq<T>)
    requires IsEq(eq)
    requires Distinct(eq, a) && Distinct(eq, b)
    requires forall y {:trigger y in b} :: y in b ==> !Has(eq, a, y)
    ensures Distinct(eq, a + b)
  {
    forall i, j | 0 <= i < j < |a + b|
      ensures !eq((a + b)[i], (a + b)[j])
    {
      if j < |a| {
        assert (a + b)[i] == a[i] && (a + b)[j] == a[j];
      } else if i >= |a| {
        assert (a + b)[i] == b[i - |a|] && (a + b)[j] == b[j - |a|];
      } else {
        assert (a + b)[i] == a[i] && (a + b)[j] == b[j - |a|];
        assert b[j - |a|] in b;
        assert !eq(a[i], b[j - |a|]) by {
          if eq(a[i], b[j - |a|]) {
            HasFromIndex(eq, a, i, b[j - |a|]);
          }
        }
      }
    }
  }

  // The element at index i of three sequences in a row.
  function At<T(!new)>(a: seq<T>, m: seq<T>, c: seq<T>, i: nat): T
    requires i < |a| + |m| + |c|
  {
    if i < |a| then a[i] else if i < |a| + |m| then m[i - |a|] else c[i - |a| - |m|]
  }

  lemma AtIs<T(!new)>(a: seq<T>, m: seq<T>, c: seq<T>, i: nat)
    requires i < |a| + |m| + |c|
    ensures (a + m + c)[i] == At(a, m, c, i)
  {
  }

  // A distinct sequence spliced between two others is distinct.
  lemma DistinctMiddle<T(!new)>(eq: (T, T) -> bool, a: seq<T>, m: seq<T>, c: seq<T>)
    requires IsEq(eq)
    requires Distinct(eq, a + c) && Distinct(eq, m)
    requires forall y {:trigger y in m} :: y in m ==> !Has(eq, a + c, y)
    ensures Distinct(eq, a + m + c)
  {
    forall i, j | 0 <= i < j < |a + m + c|
      ensures !eq((a + m + c)[i], (a + m + c)[j])
    {
      AtIs(a, m, c, i);
      AtIs(a, m, c, j);
      if i < |a| && j < |a| {
        assert (a + c)[i] == a[i] && (a + c)[j] == a[j];
      } else if i >= |a| + |m| {
        assert (a + c)[|a| + i - |a| - |m|] == c[i - |a| - |m|];
        assert (a + c)[j - |m|] == c[j - |a| - |m|];
      } else if i < |a| && j >= |a| + |m| {
        assert (a + c)[i] == a[i] && (a + c)[j - |m|] == c[j - |a| - |m|];
      } else {
        // One of the two is in the middle.
        var y := if |a| <= i < |a| + |m| then m[i - |a|] else m[j - |a|];
        assert y in m;
        if i < |a| {
          assert !eq(a[i], y) by {
            if eq(a[i], y) {
              HasFromIndex(eq, a, i, y);
              FindConcat(eq, a, c, y);
            }
          }
        } else if j >= |a| + |m| {
          assert !eq(y, c[j - |a| - |m|]) by {
            if eq(y, c[j - |a| - |m|]) {
              HasFromIndex(eq, c, j - |a| - |m|, y);
              FindConcat(eq, a, c, y);
            }
          }
        }
      }
    }
  }

  // A placed table without one bucket is still distinct.
  lemma DistinctOthersLaw<T(!new)>(eq: (T, T) -> bool, bs: seq<seq<T>>, b: nat)
    requires IsEq(eq) && b < |bs| && Distinct(eq, Flatten(bs))
    ensures Distinct(eq, Flatten(bs[..b]) + Flatten(bs[b + 1..]))
  {
    FlattenSplit(bs, b);
    var a := Flatten(bs[..b]);
    var bb := bs[b];
    var c := Flatten(bs[b + 1..]);
    assert Flatten(bs) == a + (bb + c);
    forall i, j | 0 <= i < j < |a|
      ensures !eq(a[i], a[j])
    {
      assert a[i] == (a + (bb + c))[i] && a[j] == (a + (bb + c))[j];
    }
    forall i, j | 0 <= i < j < |c|
      ensures !eq(c[i], c[j])
    {
      assert c[i] == (a + (bb + c))[|a| + |bb| + i];
      assert c[j] == (a + (bb + c))[|a| + |bb| + j];
    }
    forall y | y in c
      ensures !Has(eq, a, y)
    {
      if Has(eq, a, y) {
        HasIndexOf(eq, a, y);
        var i := IndexOf(eq, a, y, 0);
        InHasIndex(c, y);
        var j: nat :| j < |c| && c[j] == y;
        assert (a + (bb + c))[i] == a[i] && (a + (bb + c))[|a| + |bb| + j] == y;
        assert eq(a[i], y);
      }
    }
    DistinctConcat(eq, a, c);
  }

  // A bucket replaced by a distinct sequence of its own classes leaves the
  // store distinct.
  lemma DistinctUpdate<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat, bs: seq<seq<T>>, b: nat,
                               c: seq<T>, item: T)
    requires Keying(eq, hash) && Placed(bs, hash) && b < |bs|
    requires Distinct(eq, Flatten(bs))
    requires Distinct(eq, c)
    requires forall y {:trigger y in c} :: y in c ==> eq(y, item) || Has(eq, bs[b], y)
    requires b == BucketOf(hash, |bs|, item)
    ensures Distinct(eq, Flatten(bs[b := c]))
  {
    FlattenUpdate(bs, b, c);
    DistinctOthersLaw(eq, bs, b);
    FlattenOthers(bs, b);
    var a := Flatten(bs[..b]);
    var cc := Flatten(bs[b + 1..]);
    forall y | y in c
      ensures !Has(eq, a + cc, y)
    {
      assert hash(y) % |bs| == b;
      if Has(eq, a + cc, y) {
        HasIndexOf(eq, a + cc, y);
        var k := IndexOf(eq, a + cc, y, 0);
        assert (a + cc)[k] in a + cc;
        OthersPlaced(bs, hash, b, (a + cc)[k]);
        SameBucket(eq, hash, (a + cc)[k], y, |bs|);
        assert hash((a + cc)[k]) % |bs| == b;
      }
    }
    DistinctMiddle(eq, a, c, cc);
    assert Flatten(bs[b := c]) == a + c + cc;
  }

  // The updated table is placed.
  lemma PlacedUpdate<T(!new)>(bs: seq<seq<T>>, hash: (T) -> nat, b: nat, c: seq<T>)
    requires Placed(bs, hash) && b < |bs|
    requires forall y {:trigger y in c} :: y in c ==> hash(y) % |bs| == b
    ensures Placed(bs[b := c], hash)
  {
    var bs1 := bs[b := c];
    forall b1, i | 0 <= b1 < |bs1| && 0 <= i < |bs1[b1]|
      ensures hash(bs1[b1][i]) % |bs1| == b1
    {
      if b1 == b {
        assert bs1[b1] == c;
        assert c[i] in c;
      } else {
        assert bs1[b1] == bs[b1];
      }
    }
  }

  // How long the store of the updated table is.
  lemma LengthUpdate<T(!new)>(bs: seq<seq<T>>, b: nat, c: seq<T>)
    requires b < |bs|
    ensures |Flatten(bs[b := c])| == |Flatten(bs)| - |bs[b]| + |c|
  {
    FlattenUpdate(bs, b, c);
    FlattenSplit(bs, b);
  }

  // An element of the new bucket is an element of the new store.
  lemma InFlattenUpdate<T(!new)>(bs: seq<seq<T>>, b: nat, c: seq<T>, y: T)
    requires b < |bs| && y in c
    ensures y in Flatten(bs[b := c])
  {
    FlattenUpdate(bs, b, c);
    InConcat(Flatten(bs[..b]), c + Flatten(bs[b + 1..]), y);
  }

  // -------------------------------------------------------------------------
  // 4. A bucket replaced
  // -------------------------------------------------------------------------

  // What a bucket does when it takes an element in: `added` says whether
  // the element was added rather than replacing an equal one; every class
  // but the element's keeps its answer; the element's class now answers
  // the element.
  ghost predicate AddLaw<T(!new)>(eq: (T, T) -> bool, c: seq<T>, c1: seq<T>, item: T, added: bool) {
    added == !Has(eq, c, item) &&
    (forall x {:trigger Find(eq, c1, x)} :: eq(x, item) || Find(eq, c1, x) == Find(eq, c, x)) &&
    (forall x {:trigger Find(eq, c1, x)} :: eq(x, item) ==> Find(eq, c1, x) == Some(item))
  }

  // ... and when it gives the class of x0 up: that class is gone, and no
  // other class's answer changes.
  ghost predicate SubLaw<T(!new)>(eq: (T, T) -> bool, c: seq<T>, c1: seq<T>, x0: T) {
    (forall x {:trigger Find(eq, c1, x)} :: eq(x, x0) ==> Find(eq, c1, x) == None) &&
    (forall x {:trigger Find(eq, c1, x)} :: !eq(x, x0) ==> Find(eq, c1, x) == Find(eq, c, x))
  }

  // The store's answer after one bucket is replaced.
  lemma UpdateFind<T(!new)>(eq: (T, T) -> bool, bs: seq<seq<T>>, b: nat, c: seq<T>, x: T)
    requires b < |bs|
    ensures Find(eq, Flatten(bs[b := c]), x) ==
            (if Has(eq, Flatten(bs[..b]), x) then Find(eq, Flatten(bs[..b]), x)
             else if Has(eq, c, x) then Find(eq, c, x) else Find(eq, Flatten(bs[b + 1..]), x))
  {
    FlattenUpdate(bs, b, c);
    FindConcat(eq, Flatten(bs[..b]), c + Flatten(bs[b + 1..]), x);
    FindConcat(eq, c, Flatten(bs[b + 1..]), x);
  }

  // The store's answer before, bucket by bucket.
  lemma OldFind<T(!new)>(eq: (T, T) -> bool, bs: seq<seq<T>>, b: nat, x: T)
    requires b < |bs|
    ensures Find(eq, Flatten(bs), x) ==
            (if Has(eq, Flatten(bs[..b]), x) then Find(eq, Flatten(bs[..b]), x)
             else if Has(eq, bs[b], x) then Find(eq, bs[b], x) else Find(eq, Flatten(bs[b + 1..]), x))
  {
    FlattenSplit(bs, b);
    assert Flatten(bs) == Flatten(bs[..b]) + (bs[b] + Flatten(bs[b + 1..]));
    FindConcat(eq, Flatten(bs[..b]), bs[b] + Flatten(bs[b + 1..]), x);
    FindConcat(eq, bs[b], Flatten(bs[b + 1..]), x);
  }

  // The element's class now answers the element, and no other class's
  // answer changes.
  lemma {:vcs_split_on_every_assert} InsertLaw<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat,
                                                  bs: seq<seq<T>>, b: nat, c1: seq<T>, item: T, added: bool)
    requires Keying(eq, hash) && Placed(bs, hash) && b < |bs|
    requires b == BucketOf(hash, |bs|, item)
    requires AddLaw(eq, bs[b], c1, item, added)
    requires Distinct(eq, Flatten(bs)) && Distinct(eq, c1)
    requires forall y {:trigger y in c1} :: y in c1 ==> eq(y, item) || Has(eq, bs[b], y)
    requires forall y {:trigger y in c1} :: y in c1 ==> hash(y) % |bs| == b
    requires |c1| == |bs[b]| + (if added then 1 else 0)
    ensures forall x :: Find(eq, Flatten(bs[b := c1]), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, Flatten(bs), x))
    ensures Distinct(eq, Flatten(bs[b := c1])) && Placed(bs[b := c1], hash)
    ensures added <==> !Has(eq, Flatten(bs), item)
    ensures |Flatten(bs[b := c1])| == |Flatten(bs)| + (if added then 1 else 0)
  {
    FindBucket(eq, hash, bs, item);
    HasBucket(eq, hash, bs, item);
    NotInParts(eq, hash, bs, item);
    FindSpec(eq, bs[b], item);
    assert Find(eq, c1, item) == Some(item);
    FindSpec(eq, c1, item);
    forall x | eq(x, item)
      ensures Find(eq, Flatten(bs[b := c1]), x) == Some(item)
    {
      UpdateFind(eq, bs, b, c1, x);
      HasEquiv(eq, Flatten(bs[..b]), x, item);
      HasEquiv(eq, Flatten(bs[b + 1..]), x, item);
      HasEquiv(eq, c1, item, x);
      FindSpec(eq, c1, x);
    }
    forall x | !eq(x, item)
      ensures Find(eq, Flatten(bs[b := c1]), x) == Find(eq, Flatten(bs), x)
    {
      UpdateFind(eq, bs, b, c1, x);
      OldFind(eq, bs, b, x);
      FindSpec(eq, c1, x);
      FindSpec(eq, bs[b], x);
    }
    DistinctUpdate(eq, hash, bs, b, c1, item);
    PlacedUpdate(bs, hash, b, c1);
    LengthUpdate(bs, b, c1);
  }

  // The class of x0 is gone from the store, and no other class's answer
  // changes.
  lemma {:vcs_split_on_every_assert} RemoveBucketLaw<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat,
                                                        bs: seq<seq<T>>, b: nat, c1: seq<T>, x0: T)
    requires Keying(eq, hash) && Placed(bs, hash) && b < |bs|
    requires b == BucketOf(hash, |bs|, x0)
    requires SubLaw(eq, bs[b], c1, x0)
    requires Distinct(eq, Flatten(bs)) && Distinct(eq, c1)
    requires forall y {:trigger y in c1} :: y in c1 ==> hash(y) % |bs| == b
    ensures forall x :: Find(eq, Flatten(bs[b := c1]), x) ==
                      (if eq(x, x0) then None else Find(eq, Flatten(bs), x))
    ensures Distinct(eq, Flatten(bs[b := c1])) && Placed(bs[b := c1], hash)
  {
    NotInParts(eq, hash, bs, x0);
    forall x | eq(x, x0)
      ensures Find(eq, Flatten(bs[b := c1]), x) == None
    {
      UpdateFind(eq, bs, b, c1, x);
      HasEquiv(eq, Flatten(bs[..b]), x, x0);
      HasEquiv(eq, Flatten(bs[b + 1..]), x, x0);
      FindSpec(eq, c1, x);
      FindSpec(eq, Flatten(bs[b + 1..]), x);
    }
    forall x | !eq(x, x0)
      ensures Find(eq, Flatten(bs[b := c1]), x) == Find(eq, Flatten(bs), x)
    {
      UpdateFind(eq, bs, b, c1, x);
      OldFind(eq, bs, b, x);
      FindSpec(eq, c1, x);
      FindSpec(eq, bs[b], x);
    }
    // The new bucket holds only classes the old bucket held.
    forall y | y in c1
      ensures eq(y, x0) || Has(eq, bs[b], y)
    {
      InHasIndex(c1, y);
      var k: nat :| k < |c1| && c1[k] == y;
      HasFromIndex(eq, c1, k, y);
      if !eq(y, x0) {
        FindSpec(eq, c1, y);
        assert Find(eq, c1, y).Some?;
        FindSpec(eq, bs[b], y);
      }
    }
    DistinctUpdate(eq, hash, bs, b, c1, x0);
    PlacedUpdate(bs, hash, b, c1);
  }

  // -------------------------------------------------------------------------
  // 5. Three more store laws
  // -------------------------------------------------------------------------

  // A store stays distinct when an element is replaced in place by an
  // equal one.
  lemma DistinctReplace<T(!new)>(eq: (T, T) -> bool, s: seq<T>, i: nat, item: T)
    requires IsEq(eq) && Distinct(eq, s) && i < |s| && eq(s[i], item)
    ensures Distinct(eq, s[i := item])
  {
    forall p, q {:trigger s[i := item][p], s[i := item][q]} | 0 <= p < q < |s|
      ensures !eq(s[i := item][p], s[i := item][q])
    {
      if p == i {
        assert s[i := item][p] == item;
        if q != i {
          assert s[i := item][q] == s[q];
          assert !eq(item, s[q]) by {
            if eq(item, s[q]) {
              assert eq(s[i], s[q]) by {
                assert eq(s[i], item) && eq(item, s[q]);
              }
            }
          }
        }
      } else if q == i {
        assert s[i := item][p] == s[p] && s[i := item][q] == item;
        assert !eq(s[p], item) by {
          if eq(s[p], item) {
            assert eq(s[p], s[i]) by {
              assert eq(item, s[i]) by {
                assert eq(s[i], item);
              }
            }
          }
        }
      }
    }
  }

  // One bucket of a distinct store is distinct.
  lemma DistinctBucket<T(!new)>(eq: (T, T) -> bool, bs: seq<seq<T>>, b: nat)
    requires b < |bs| && Distinct(eq, Flatten(bs))
    ensures Distinct(eq, bs[b])
  {
    FlattenSplit(bs, b);
    var whole := Flatten(bs);
    forall i, j | 0 <= i < j < |bs[b]|
      ensures !eq(bs[b][i], bs[b][j])
    {
      assert whole[|Flatten(bs[..b])| + i] == bs[b][i];
      assert whole[|Flatten(bs[..b])| + j] == bs[b][j];
    }
  }

  // A class present in a bucket is present in the whole store.
  lemma HasFromBucket<T(!new)>(eq: (T, T) -> bool, bs: seq<seq<T>>, b: nat, x: T)
    requires b < |bs| && Has(eq, bs[b], x)
    ensures Has(eq, Flatten(bs), x)
  {
    FlattenSplit(bs, b);
    assert Flatten(bs) == Flatten(bs[..b]) + (bs[b] + Flatten(bs[b + 1..]));
    assert Has(eq, Flatten(bs[..b]) + (bs[b] + Flatten(bs[b + 1..])), x) by {
      FindConcat(eq, Flatten(bs[..b]), bs[b] + Flatten(bs[b + 1..]), x);
      FindConcat(eq, bs[b], Flatten(bs[b + 1..]), x);
    }
  }

  // One more bucket at the end is its elements at the end.
  lemma FlattenSnoc<T(!new)>(bs: seq<seq<T>>, k: nat)
    requires k < |bs|
    ensures Flatten(bs[..k + 1]) == Flatten(bs[..k]) + bs[k]
  {
    assert bs[..k] + [bs[k]] == bs[..k + 1];
    assert [bs[k]][1..] == [];
    FlattenAppend(bs[..k], [bs[k]]);
    FlattenUnfold([bs[k]]);
    FlattenUnfold(bs[..0]);
    assert Flatten(bs[..k + 1]) == Flatten(bs[..k]) + (bs[k] + Flatten(bs[..0]));
  }

  // A table of empty buckets holds nothing.
  lemma FlattenEmpties<T(!new)>(n: nat, e: seq<T>)
    requires |e| == 0
    ensures Flatten(seq(n, i => e)) == []
    decreases n
  {
    if n == 0 {
      FlattenUnfold(seq(0, i => e));
    } else {
      assert seq(n, i => e) == [e] + seq(n - 1, i => e);
      FlattenUnfold(seq(n, i => e));
      FlattenEmpties<T>(n - 1, e);
    }
  }

  // The element of a distinct store equal to x is the one Find answers.
  lemma InClassIsFind<T(!new)>(eq: (T, T) -> bool, s: seq<T>, x: T, y: T)
    requires IsEq(eq) && Distinct(eq, s) && y in s && Has(eq, s, x) && eq(y, x)
    ensures Find(eq, s, x) == Some(y)
  {
    InHasIndex(s, y);
    var j: nat :| j < |s| && s[j] == y;
    HasFromIndex(eq, s, j, x);
    FindUnique(eq, s, x, j);
  }

  // Two distinct stores of the same classes have the same size.
  lemma ClassesCount<T(!new)>(eq: (T, T) -> bool, s: seq<T>, t: seq<T>)
    requires IsEq(eq) && Distinct(eq, s) && Distinct(eq, t)
    requires forall x :: Has(eq, s, x) <==> Has(eq, t, x)
    ensures |s| == |t|
    decreases |s|
  {
    if |s| > 0 {
      var a := s[0];
      HasFromIndex(eq, s, 0, a);
      HasIndexOf(eq, t, a);
      var j := IndexOf(eq, t, a, 0);
      var s1 := s[1..];
      var t1 := t[..j] + t[j + 1..];
      DistinctSuffix(eq, s, 1);
      DistinctRemove(eq, t, j);
      assert eq(t[j], a);
      forall x
        ensures Has(eq, s1, x) <==> Has(eq, t1, x)
      {
        FindConcat(eq, [a], s1, x);
        FindConcat(eq, t[..j], [t[j]] + t[j + 1..], x);
        FindConcat(eq, [t[j]], t[j + 1..], x);
        FindConcat(eq, t[..j], t[j + 1..], x);
        if Has(eq, s1, x) && !Has(eq, t1, x) {
          assert Has(eq, t, x);
          HasIndexOf(eq, t, x);
          var m := IndexOf(eq, t, x, 0);
          if m < j {
            HasFromIndex(eq, t1, m, x);
          } else if m > j {
            HasFromIndex(eq, t1, m - 1, x);
          } else {
            assert eq(t[m], a) && eq(t[m], x);
          }
        }
        if Has(eq, t1, x) && !Has(eq, s1, x) {
          assert Has(eq, t, x) && Has(eq, s, x);
          assert eq(a, x);
          assert Has(eq, t1, a) by {
            HasEquiv(eq, t1, x, a);
          }
          InHasIndex(t1, a);
          HasIndexOf(eq, t, a);
          assert eq(t[j], a);
          forall i | 0 <= i < |t1|
            ensures !eq(t1[i], a)
          {
            if i < j {
              assert t1[i] == t[i] && i != j;
            } else {
              assert t1[i] == t[i + 1] && i + 1 != j;
            }
          }
        }
      }
      assert |s1| == |s| - 1 && |t1| == |t| - 1;
      ClassesCount(eq, s1, t1);
    } else if |t| > 0 {
      HasFromIndex(eq, t, 0, t[0]);
      assert Has(eq, s, t[0]);
      assert |s| > 0;
    }
  }

  // -------------------------------------------------------------------------
  // 6. Selection and Walk helpers
  // -------------------------------------------------------------------------

  // The elements of all the buckets, in bucket order: Flatten, compiled.
  function Elements<T(!new)>(bs: seq<seq<T>>): seq<T>
    decreases |bs|
  {
    if |bs| == 0 then [] else bs[0] + Elements(bs[1..])
  }

  lemma ElementsIsFlatten<T(!new)>(bs: seq<seq<T>>)
    ensures Elements(bs) == Flatten(bs)
    decreases |bs|
  {
    FlattenUnfold(bs);
    if |bs| > 0 {
      ElementsIsFlatten(bs[1..]);
    }
  }

  // The elements of s for which fx holds, in s's order.
  function Select<T(!new)>(s: seq<T>, fx: (T) -> bool): seq<T>
    decreases |s|
  {
    if |s| == 0 then [] else (if fx(s[0]) then [s[0]] else []) + Select(s[1..], fx)
  }

  lemma SelectSpec<T(!new)>(s: seq<T>, fx: (T) -> bool, y: T)
    ensures y in Select(s, fx) <==> y in s && fx(y)
    decreases |s|
  {
    if |s| > 0 {
      SelectSpec(s[1..], fx, y);
      if fx(s[0]) {
        InConcat([s[0]], Select(s[1..], fx), y);
        if y == s[0] {
          assert fx(y);
        }
      } else {
        assert Select(s, fx) == Select(s[1..], fx);
        if y == s[0] {
          assert !fx(y);
        }
      }
    }
  }

  // The class of x is selected: x is stored, and its stored element
  // satisfies fx.
  ghost function Marked<T(!new)>(eq: (T, T) -> bool, s: seq<T>, fx: (T) -> bool, x: T): bool {
    Has(eq, s, x) && Find(eq, s, x).Some? && fx(Find(eq, s, x).v)
  }

  // What Select keeps is distinct when the store is.
  lemma SelectDistinct<T(!new)>(eq: (T, T) -> bool, s: seq<T>, fx: (T) -> bool)
    requires IsEq(eq) && Distinct(eq, s)
    ensures Distinct(eq, Select(s, fx))
    decreases |s|
  {
    if |s| > 0 {
      SelectDistinct(eq, s[1..], fx);
      DistinctSuffix(eq, s, 1);
      if fx(s[0]) {
        assert Select(s, fx) == [s[0]] + Select(s[1..], fx);
        assert forall y :: y in Select(s[1..], fx) ==> !Has(eq, [s[0]], y) by {
          forall y | y in Select(s[1..], fx)
            ensures !Has(eq, [s[0]], y)
          {
            SelectSpec(s[1..], fx, y);
            assert y in s[1..];
            if Has(eq, [s[0]], y) {
              assert eq(s[0], y);
              assert !Distinct(eq, s);
            }
          }
        }
        DistinctConcat(eq, [s[0]], Select(s[1..], fx));
      }
    }
  }

  // Relates Marked(eq, s, fx, x) to Has(eq, Select(s, fx), x) and
  // non-emptiness of Select(s, fx) to existence of a matching stored element.
  lemma DeleteFuncPost<T(!new)>(eq: (T, T) -> bool, s: seq<T>, fx: (T) -> bool)
    requires IsEq(eq) && Distinct(eq, s)
    ensures var doomed := Select(s, fx);
            (forall x :: Marked(eq, s, fx, x) <==> Has(eq, doomed, x)) &&
            (0 < |doomed| <==> exists y {:trigger y in s} :: y in s && fx(y))
  {
    var doomed := Select(s, fx);
    forall x | Has(eq, s, x)
      ensures Marked(eq, s, fx, x) <==> Has(eq, doomed, x)
    {
      FindSpec(eq, s, x);
      var rep := Find(eq, s, x).v;
      assert rep in s by {
        HasIndexOf(eq, s, x);
        InHasIndex(s, rep);
      }
      if fx(rep) {
        SelectSpec(s, fx, rep);
        HasEquiv(eq, doomed, rep, x);
      } else {
        assert !Has(eq, doomed, x) by {
          if Has(eq, doomed, x) {
            HasIndexOf(eq, doomed, x);
            var y := doomed[IndexOf(eq, doomed, x, 0)];
            InHasIndex(doomed, y);
            SelectSpec(s, fx, y);
            assert fx(y);
            InClassIsFind(eq, s, x, y);
          }
        }
      }
    }
    forall x | !Has(eq, s, x)
      ensures !Has(eq, doomed, x)
    {
      if Has(eq, doomed, x) {
        HasIndexOf(eq, doomed, x);
        var y := doomed[IndexOf(eq, doomed, x, 0)];
        InHasIndex(doomed, y);
        SelectSpec(s, fx, y);
        assert Has(eq, s, x) by {
          InHasIndex(s, y);
          ghost var j: nat :| j < |s| && s[j] == y;
          HasFromIndex(eq, s, j, x);
        }
      }
    }
    if 0 < |doomed| {
      InHasIndex(doomed, doomed[0]);
      SelectSpec(s, fx, doomed[0]);
    }
    if exists y :: y in s && fx(y) {
      var y: T :| y in s && fx(y);
      SelectSpec(s, fx, y);
      assert 0 < |doomed|;
    }
  }

  // The (bucket, element) pairs of one bucket, in the bucket's order.
  ghost function {:opaque} WithIdx<T(!new)>(b: int, c: seq<T>): seq<(int, T)>
    decreases |c|
  {
    if |c| == 0 then [] else [(b, c[0])] + WithIdx(b, c[1..])
  }

  lemma WithIdxUnfold<T(!new)>(b: int, c: seq<T>)
    ensures WithIdx(b, c) == (if |c| == 0 then [] else [(b, c[0])] + WithIdx(b, c[1..]))
  {
    assert WithIdx(b, c) == (if |c| == 0 then [] else [(b, c[0])] + WithIdx(b, c[1..])) by {
      reveal WithIdx();
    }
  }

  // The (bucket, element) pairs of the buckets from `base` on, in bucket
  // order.
  ghost function {:opaque} PairsOf<T(!new)>(base: int, bs: seq<seq<T>>): seq<(int, T)>
    decreases |bs|
  {
    if |bs| == 0 then [] else WithIdx(base, bs[0]) + PairsOf(base + 1, bs[1..])
  }

  lemma PairsOfUnfold<T(!new)>(base: int, bs: seq<seq<T>>)
    ensures PairsOf(base, bs) ==
            (if |bs| == 0 then [] else WithIdx(base, bs[0]) + PairsOf(base + 1, bs[1..]))
  {
    assert PairsOf(base, bs) ==
           (if |bs| == 0 then [] else WithIdx(base, bs[0]) + PairsOf(base + 1, bs[1..])) by {
      reveal PairsOf();
    }
  }

  lemma WithIdxLength<T(!new)>(b: int, c: seq<T>)
    ensures |WithIdx(b, c)| == |c|
    decreases |c|
  {
    WithIdxUnfold(b, c);
    if |c| > 0 {
      WithIdxLength(b, c[1..]);
    }
  }

  lemma WithIdxSnoc<T(!new)>(b: int, c: seq<T>, y: T)
    ensures WithIdx(b, c + [y]) == WithIdx(b, c) + [(b, y)]
    decreases |c|
  {
    if |c| > 0 {
      WithIdxUnfold(b, c + [y]);
      WithIdxUnfold(b, c);
      assert (c + [y])[1..] == c[1..] + [y];
      WithIdxSnoc(b, c[1..], y);
    } else {
      WithIdxUnfold(b, c + [y]);
      WithIdxUnfold(b, c);
    }
  }

  lemma PairsOfLength<T(!new)>(base: int, bs: seq<seq<T>>)
    ensures |PairsOf(base, bs)| == |Flatten(bs)|
    decreases |bs|
  {
    PairsOfUnfold(base, bs);
    FlattenUnfold(bs);
    if |bs| > 0 {
      WithIdxLength(base, bs[0]);
      PairsOfLength(base + 1, bs[1..]);
    }
  }

  lemma PairsOfSplit<T(!new)>(base: int, bs: seq<seq<T>>, k: nat)
    requires k <= |bs|
    ensures PairsOf(base, bs) == PairsOf(base, bs[..k]) + PairsOf(base + k, bs[k..])
    decreases k
  {
    PairsOfUnfold(base, bs[..0]);
    if k > 0 {
      PairsOfUnfold(base, bs);
      PairsOfUnfold(base, bs[..k]);
      PairsOfSplit(base + 1, bs[1..], k - 1);
      assert bs[..k][0] == bs[0];
      assert bs[1..][..k - 1] == bs[..k][1..];
      assert base + 1 + (k - 1) == base + k;
      assert bs[1..][k - 1..] == bs[k..];
      var L := PairsOf(base + 1, bs[1..]);
      var M := PairsOf(base + 1, bs[..k][1..]);
      var R := PairsOf(base + k, bs[k..]);
      assert L == M + R;
      assert PairsOf(base, bs) == WithIdx(base, bs[0]) + L;
      assert PairsOf(base, bs[..k]) == WithIdx(base, bs[0]) + M;
    }
  }

  lemma WithIdxAt<T(!new)>(b: int, c: seq<T>, t: nat)
    requires t < |c| && t < |WithIdx(b, c)|
    ensures WithIdx(b, c)[t] == (b, c[t])
    decreases |c|
  {
    WithIdxUnfold(b, c);
    if t > 0 {
      WithIdxAt(b, c[1..], t - 1);
      assert c[1..][t - 1] == c[t];
    }
  }

  lemma PairsOfAt<T(!new)>(base: int, bs: seq<seq<T>>, k: nat, t: nat)
    requires k < |bs| && t < |bs[k]|
    requires |Flatten(bs[..k])| + t < |PairsOf(base, bs)|
    ensures PairsOf(base, bs)[|Flatten(bs[..k])| + t] == (base + k, bs[k][t])
  {
    WithIdxLength(base + k, bs[k]);
    PairsOfSplit(base, bs, k);
    PairsOfUnfold(base + k, bs[k..]);
    assert bs[k..][1..] == bs[k + 1..];
    PairsOfLength(base, bs[..k]);
    WithIdxLength(base + k, bs[k]);
    WithIdxAt(base + k, bs[k], t);
    assert PairsOf(base, bs) == PairsOf(base, bs[..k]) +
           (WithIdx(base + k, bs[k]) + PairsOf(base + k + 1, bs[k + 1..]));
  }

  // How many of the pairs are passed to fx before it refuses.
  ghost function {:opaque} NumCalled<T(!new)>(ps: seq<(int, T)>, fx: (int, T) -> bool): nat
    decreases |ps|
  {
    if |ps| == 0 then 0
    else if fx(ps[0].0, ps[0].1) then 1 + NumCalled(ps[1..], fx)
    else 1
  }

  lemma NumCalledUnfold<T(!new)>(ps: seq<(int, T)>, fx: (int, T) -> bool)
    ensures NumCalled(ps, fx) ==
            (if |ps| == 0 then 0
             else if fx(ps[0].0, ps[0].1) then 1 + NumCalled(ps[1..], fx)
             else 1)
  {
    assert NumCalled(ps, fx) ==
           (if |ps| == 0 then 0
            else if fx(ps[0].0, ps[0].1) then 1 + NumCalled(ps[1..], fx)
            else 1) by {
      reveal NumCalled();
    }
  }

  lemma NumCalledAt<T(!new)>(ps: seq<(int, T)>, fx: (int, T) -> bool, k: nat)
    requires k < |ps|
    requires forall j :: 0 <= j < k ==> fx(ps[j].0, ps[j].1)
    requires !fx(ps[k].0, ps[k].1)
    ensures NumCalled(ps, fx) == k + 1
    decreases k
  {
    NumCalledUnfold(ps, fx);
    if k > 0 {
      assert fx(ps[0].0, ps[0].1);
      assert forall j | 0 <= j < k - 1 :: fx(ps[1..][j].0, ps[1..][j].1) by {
        forall j | 0 <= j < k - 1
          ensures fx(ps[1..][j].0, ps[1..][j].1)
        {
          assert ps[1..][j] == ps[j + 1];
        }
      }
      assert ps[1..][k - 1] == ps[k];
      NumCalledAt(ps[1..], fx, k - 1);
    }
  }

  lemma NumCalledAll<T(!new)>(ps: seq<(int, T)>, fx: (int, T) -> bool)
    requires forall j :: 0 <= j < |ps| ==> fx(ps[j].0, ps[j].1)
    ensures NumCalled(ps, fx) == |ps|
    decreases |ps|
  {
    NumCalledUnfold(ps, fx);
    if |ps| > 0 {
      assert fx(ps[0].0, ps[0].1);
      assert forall j | 0 <= j < |ps[1..]| :: fx(ps[1..][j].0, ps[1..][j].1) by {
        forall j | 0 <= j < |ps[1..]|
          ensures fx(ps[1..][j].0, ps[1..][j].1)
        {
          assert ps[1..][j] == ps[j + 1];
        }
      }
      NumCalledAll(ps[1..], fx);
    }
  }

  lemma FlattenSplitAll<T(!new)>(bs: seq<seq<T>>)
    ensures Flatten(bs[..|bs|]) == Flatten(bs)
  {
    assert bs[..|bs|] == bs;
  }
}
