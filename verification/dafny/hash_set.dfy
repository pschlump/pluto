// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/hash_set (hash_set/hash_set.go, algebra.go):
// the mathematical set facade over hash_grow.HashTab, including zero-value
// sets, destination-form set algebra with operand snapshotting (safe under
// aliasing such as s.Union(s, s) or s.Minus(s, s)), zero-value operand
// adoption (yy first, then zz), functional algebra constructors (UnionOf,
// IntersectionOf, DifferenceOf, SymmetricDifferenceOf), and all five set
// relations (IsSubsetOf, IsProperSubsetOf, IsSupersetOf, IsProperSupersetOf,
// IsDisjointWith).
//
// Proves:
//   - Core membership, batches, Slice, Equal, Clone, Truncate, Walk, All
//     refine a distinct-class finite set over the backing HashGrow<T>;
//   - Union, Intersect, Minus, and SymmetricDifference snapshot both operands
//     before replacing the receiver's backing table, so aliasing (yy == this
//     or zz == this) is safe and computes the exact set-algebraic result;
//   - Zero-value adoption: an uninitialized receiver adopts yy's (eq, hash)
//     pair if available, else zz's, else remains an empty zero-value set;
//   - UnionOf, IntersectionOf, DifferenceOf, and SymmetricDifferenceOf build
//     fresh independent sets without mutating either operand;
//   - IsSubsetOf, IsProperSubsetOf, IsSupersetOf, IsProperSupersetOf, and
//     IsDisjointWith match their mathematical definitions over equivalence
//     classes, including antisymmetry (Subset(a,b) && Subset(b,a) <==> Equal)
//     and strict cardinality for proper subsets;
//   - AlgebraCapacity returns max(5, 2*n + 9) >= 5.
//
// Not modelled: nil *HashSet receivers (documented read-only empty sets;
// pinned in phase10_regressions_test.go), NewHashSet's random-seeded
// hash/maphash values, Insert panics on nil/zero-value sets, String/
// StringFunc, and JSON marshaling.

include "hash_grow.dfy"

module HashSetModel {
  import opened HashSpecs
  import HG = HashGrowModel

  const DEFAULT_CAPACITY: nat := 16

  // Go's algebraCapacity(n): max(5, 2*n + 9).
  function AlgebraCapacity(n: nat): nat
    ensures AlgebraCapacity(n) >= 5
  {
    var c := 2 * n + 9;
    if c > 5 then c else 5
  }

  // Two distinct stores s, t where every element of s is in t have |s| <= |t|,
  // with equality iff they hold the exact same classes.
  lemma SubsetSizeBound<T(!new)>(eq: (T, T) -> bool, s: seq<T>, t: seq<T>)
    requires IsEq(eq) && Distinct(eq, s) && Distinct(eq, t)
    requires forall x :: Has(eq, s, x) ==> Has(eq, t, x)
    ensures |s| <= |t|
    ensures |s| == |t| <==> (forall x :: Has(eq, s, x) <==> Has(eq, t, x))
    decreases |s|
  {
    if |s| == 0 {
      if |t| == 0 {
        assert forall x :: !Has(eq, s, x) && !Has(eq, t, x);
      } else {
        HasFromIndex(eq, t, 0, t[0]);
      }
    } else {
      var a := s[0];
      HasFromIndex(eq, s, 0, a);
      assert Has(eq, t, a);
      HasIndexOf(eq, t, a);
      var j := IndexOf(eq, t, a, 0);
      IndexOfSpec(eq, t, a, 0);
      var s1 := s[1..];
      var t1 := t[..j] + t[j + 1..];
      DistinctSuffix(eq, s, 1);
      DistinctRemove(eq, t, j);
      forall x | Has(eq, s1, x)
        ensures Has(eq, t1, x)
      {
        FindConcat(eq, [a], s1, x);
        assert Has(eq, s, x) && Has(eq, t, x);
        HasIndexOf(eq, t, x);
        var m := IndexOf(eq, t, x, 0);
        IndexOfSpec(eq, t, x, 0);
        assert m != j by {
          if m == j {
            assert eq(t[j], a) && eq(t[j], x);
            HasIndexOf(eq, s1, x);
            var idx := IndexOf(eq, s1, x, 0);
            IndexOfSpec(eq, s1, x, 0);
            assert s[idx + 1] == s1[idx];
            assert eq(s[0], s[idx + 1]);
          }
        }
        if m < j {
          assert t1[m] == t[m];
          HasFromIndex(eq, t1, m, x);
        } else {
          assert t1[m - 1] == t[m];
          HasFromIndex(eq, t1, m - 1, x);
        }
      }
      SubsetSizeBound(eq, s1, t1);
      if |s| == |t| {
        assert |s1| == |t1|;
        forall i | 0 <= i < |s|
          ensures Has(eq, t, s[i])
        {
          HasFromIndex(eq, s, i, s[i]);
        }
        ClassesEqual(eq, s, t);
      }
      if forall x :: Has(eq, s, x) <==> Has(eq, t, x) {
        ClassesCount(eq, s, t);
      }
    }
  }

  class HashSet<T(!new)> {
    var tab: HG.HashGrow?<T>
    var eq: Option<(T, T) -> bool>
    var hash: Option<(T) -> nat>

    // Zero-value constructor (uninitialized read-only empty set, eligible for
    // algebra operand adoption).
    constructor Zero()
      ensures Valid() && !Initialized() && eq == None && hash == None && tab == null && Store() == []
    {
      tab := null;
      eq := None;
      hash := None;
    }

    // Go's NewHashSetFunc(eq, hash).
    constructor(eqFn: (T, T) -> bool, hashFn: (T) -> nat)
      requires Keying(eqFn, hashFn)
      ensures Valid() && Initialized() && fresh(tab)
      ensures eq == Some(eqFn) && hash == Some(hashFn) && Store() == []
    {
      var t := new HG.HashGrow<T>(eqFn, hashFn, DEFAULT_CAPACITY, 0, 1);
      tab := t;
      eq := Some(eqFn);
      hash := Some(hashFn);
    }

    ghost predicate Initialized()
      reads this
    {
      eq.Some? && hash.Some? && tab != null
    }

    ghost predicate Valid()
      reads this, tab
    {
      (eq.Some? <==> hash.Some?) &&
      (eq.Some? ==> Keying(eq.v, hash.v)) &&
      (tab != null ==> eq.Some? && tab.Valid() && tab.eq == eq.v && tab.hash == hash.v)
    }

    ghost function Store(): seq<T>
      reads this, tab
    {
      if tab == null then [] else tab.Store()
    }

    // Distinctness of Store() under any matching eq.
    lemma StoreDistinct(eqFn: (T, T) -> bool)
      requires Valid() && (eq.Some? ==> eq.v == eqFn) && IsEq(eqFn)
      ensures Distinct(eqFn, Store())
    {
      if tab != null {
        HG.SlotDistinctIsLive(eqFn, tab.slots);
      }
    }

    // Core operations ---------------------------------------------------------

    method Insert(item: T) returns (added: bool)
      modifies tab
      requires Valid() && Initialized()
      ensures Valid() && Initialized() && tab == old(tab)
      ensures added <==> !Has(eq.v, old(Store()), item)
      ensures forall x :: Find(eq.v, Store(), x) ==
                      (if eq.v(x, item) then Some(item) else Find(eq.v, old(Store()), x))
      ensures |Store()| == |old(Store())| + (if added then 1 else 0)
    {
      added := tab.Insert(item);
    }

    method Delete(find: T) returns (found: bool)
      modifies tab
      requires Valid()
      ensures Valid() && tab == old(tab)
      ensures !Initialized() ==> !found && Store() == []
      ensures Initialized() ==>
                (found <==> Has(eq.v, old(Store()), find)) &&
                |Store()| == |old(Store())| - (if found then 1 else 0) &&
                (forall x :: Find(eq.v, Store(), x) ==
                  (if eq.v(x, find) then None else Find(eq.v, old(Store()), x)))
    {
      if tab == null {
        return false;
      }
      found := tab.Delete(find);
    }

    method Search(find: T) returns (rv: Option<T>)
      requires Valid()
      ensures !Initialized() ==> rv == None
      ensures Initialized() ==> rv == Find(eq.v, Store(), find)
    {
      if tab == null {
        return None;
      }
      rv := tab.Search(find);
    }

    method Contains(find: T) returns (b: bool)
      requires Valid()
      ensures !Initialized() ==> !b
      ensures Initialized() ==> (b <==> Has(eq.v, Store(), find))
    {
      if tab == null {
        return false;
      }
      b := tab.Contains(find);
    }

    method Len() returns (n: nat)
      requires Valid()
      ensures n == |Store()|
    {
      if tab == null {
        return 0;
      }
      n := tab.Len();
    }

    method IsEmpty() returns (b: bool)
      requires Valid()
      ensures b <==> |Store()| == 0
    {
      var n := Len();
      return n == 0;
    }

    method Truncate()
      modifies tab
      requires Valid()
      ensures Valid() && tab == old(tab) && Store() == []
    {
      if tab != null {
        tab.Truncate();
      }
    }

    method Slice() returns (s: seq<T>)
      requires Valid()
      ensures s == Store()
    {
      if tab == null {
        return [];
      }
      s := tab.Slice();
    }

    method Clone() returns (dup: HashSet<T>)
      requires Valid()
      ensures fresh(dup) && dup.Valid()
      ensures dup.tab != null ==> fresh(dup.tab) && dup.tab != tab
      ensures dup.eq == eq && dup.hash == hash && dup.Store() == Store()
      ensures this.Valid() && Store() == old(Store())
    {
      dup := new HashSet<T>.Zero();
      dup.eq := eq;
      dup.hash := hash;
      if tab != null {
        var t := tab.Clone();
        dup.tab := t;
      }
    }

    // Batches -----------------------------------------------------------------

    method InsertSlice(items: seq<T>) returns (changed: bool)
      modifies tab
      requires Valid() && (|items| > 0 ==> Initialized())
      ensures Valid() && tab == old(tab)
      ensures |items| == 0 ==> !changed && Store() == old(Store())
      ensures |items| > 0 ==>
                (changed <==> |Store()| > |old(Store())|) &&
                (forall x :: Find(eq.v, Store(), x) ==
                  (if Has(eq.v, items, x) then LastEq(eq.v, items, x) else Find(eq.v, old(Store()), x)))
    {
      if |items| == 0 {
        return false;
      }
      changed := tab.InsertSlice(items);
    }

    method InsertIter(items: seq<T>) returns (changed: bool)
      modifies tab
      requires Valid() && (|items| > 0 ==> Initialized())
      ensures Valid() && tab == old(tab)
      ensures |items| == 0 ==> !changed && Store() == old(Store())
      ensures |items| > 0 ==>
                (changed <==> |Store()| > |old(Store())|) &&
                (forall x :: Find(eq.v, Store(), x) ==
                  (if Has(eq.v, items, x) then LastEq(eq.v, items, x) else Find(eq.v, old(Store()), x)))
    {
      changed := InsertSlice(items);
    }

    method DeleteSlice(items: seq<T>) returns (changed: bool)
      modifies tab
      requires Valid()
      ensures Valid() && tab == old(tab)
      ensures !Initialized() ==> !changed && Store() == []
      ensures Initialized() ==>
                (changed <==> |Store()| < |old(Store())|) &&
                (forall x :: Has(eq.v, items, x) ==> Find(eq.v, Store(), x) == None) &&
                (forall x :: !Has(eq.v, items, x) ==> Find(eq.v, Store(), x) == Find(eq.v, old(Store()), x))
    {
      if tab == null {
        return false;
      }
      changed := tab.DeleteSlice(items);
    }

    method DeleteFunc(fx: (T) -> bool) returns (changed: bool)
      modifies tab
      requires Valid()
      ensures Valid() && tab == old(tab)
      ensures !Initialized() ==> !changed && Store() == []
      ensures Initialized() ==>
                (forall x :: Marked(eq.v, old(Store()), fx, x) ==> Find(eq.v, Store(), x) == None) &&
                (forall x :: !Marked(eq.v, old(Store()), fx, x) ==> Find(eq.v, Store(), x) == Find(eq.v, old(Store()), x)) &&
                (changed <==> exists y {:trigger y in old(Store())} :: y in old(Store()) && fx(y))
    {
      if tab == null {
        return false;
      }
      assert old(Store()) == old(tab.Store());
      changed := tab.DeleteFunc(fx);
    }

    method ContainsSlice(items: seq<T>) returns (rv: bool)
      requires Valid()
      ensures !Initialized() ==> rv == (|items| == 0)
      ensures Initialized() ==> (rv <==> (forall i :: 0 <= i < |items| ==> Has(eq.v, Store(), items[i])))
    {
      var k := 0;
      while k < |items|
        invariant 0 <= k <= |items|
        invariant Initialized() ==> forall i :: 0 <= i < k ==> Has(eq.v, Store(), items[i])
        invariant !Initialized() ==> k == 0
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
      ensures !Initialized() ==> !rv
      ensures Initialized() ==> (rv <==> (exists i :: 0 <= i < |items| && Has(eq.v, Store(), items[i])))
    {
      var k := 0;
      while k < |items|
        invariant 0 <= k <= |items|
        invariant Initialized() ==> forall i :: 0 <= i < k ==> !Has(eq.v, Store(), items[i])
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

    // -------------------------------------------------------------------------
    // Set relations (Equal, Subset, ProperSubset, Superset, ProperSuperset, Disjoint)
    // -------------------------------------------------------------------------

    // Consistent equality predicate across two sets (allows either or both to be zero-value).
    ghost predicate Compatible(other: HashSet<T>, eqFn: (T, T) -> bool)
      reads this, other
    {
      IsEq(eqFn) &&
      (eq.Some? ==> eq.v == eqFn) &&
      (other.eq.Some? ==> other.eq.v == eqFn)
    }

    method Equal(other: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (rv: bool)
      requires Valid() && other.Valid() && Compatible(other, eqFn)
      ensures rv <==> (forall x :: Has(eqFn, Store(), x) <==> Has(eqFn, other.Store(), x))
    {
      StoreDistinct(eqFn);
      other.StoreDistinct(eqFn);
      var l1 := Len();
      var l2 := other.Len();
      if l1 != l2 {
        if forall x :: Has(eqFn, Store(), x) <==> Has(eqFn, other.Store(), x) {
          ClassesCount(eqFn, Store(), other.Store());
        }
        return false;
      }
      if l1 == 0 {
        assert Store() == [] && other.Store() == [];
        return true;
      }
      var s := Slice();
      var k := 0;
      while k < |s|
        invariant 0 <= k <= |s|
        invariant forall i :: 0 <= i < k ==> Has(eqFn, other.Store(), s[i])
        decreases |s| - k
      {
        var c := other.Contains(s[k]);
        if !c {
          HasFromIndex(eqFn, Store(), k, s[k]);
          return false;
        }
        k := k + 1;
      }
      ClassesEqual(eqFn, Store(), other.Store());
      return true;
    }

    method IsSubsetOf(other: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (rv: bool)
      requires Valid() && other.Valid() && Compatible(other, eqFn)
      ensures rv <==> (forall x :: Has(eqFn, Store(), x) ==> Has(eqFn, other.Store(), x))
    {
      StoreDistinct(eqFn);
      other.StoreDistinct(eqFn);
      var l1 := Len();
      var l2 := other.Len();
      if l1 > l2 {
        if forall x :: Has(eqFn, Store(), x) ==> Has(eqFn, other.Store(), x) {
          SubsetSizeBound(eqFn, Store(), other.Store());
        }
        return false;
      }
      var s := Slice();
      var k := 0;
      while k < |s|
        invariant 0 <= k <= |s|
        invariant forall i :: 0 <= i < k ==> Has(eqFn, other.Store(), s[i])
        decreases |s| - k
      {
        var c := other.Contains(s[k]);
        if !c {
          HasFromIndex(eqFn, Store(), k, s[k]);
          return false;
        }
        k := k + 1;
      }
      forall x | Has(eqFn, Store(), x)
        ensures Has(eqFn, other.Store(), x)
      {
        HasIndexOf(eqFn, Store(), x);
        var i := IndexOf(eqFn, Store(), x, 0);
        IndexOfSpec(eqFn, Store(), x, 0);
        HasEquiv(eqFn, other.Store(), s[i], x);
      }
      return true;
    }

    method IsProperSubsetOf(other: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (rv: bool)
      requires Valid() && other.Valid() && Compatible(other, eqFn)
      ensures rv <==>
                (forall x :: Has(eqFn, Store(), x) ==> Has(eqFn, other.Store(), x)) &&
                (exists y :: Has(eqFn, other.Store(), y) && !Has(eqFn, Store(), y))
    {
      StoreDistinct(eqFn);
      other.StoreDistinct(eqFn);
      var l1 := Len();
      var l2 := other.Len();
      if l1 >= l2 {
        if (forall x :: Has(eqFn, Store(), x) ==> Has(eqFn, other.Store(), x)) &&
           (exists y :: Has(eqFn, other.Store(), y) && !Has(eqFn, Store(), y)) {
          SubsetSizeBound(eqFn, Store(), other.Store());
          assert l1 == l2;
        }
        return false;
      }
      var sub := IsSubsetOf(other, eqFn);
      if !sub {
        return false;
      }
      SubsetSizeBound(eqFn, Store(), other.Store());
      assert !(forall x :: Has(eqFn, Store(), x) <==> Has(eqFn, other.Store(), x));
      return true;
    }

    method IsSupersetOf(other: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (rv: bool)
      requires Valid() && other.Valid() && Compatible(other, eqFn)
      ensures rv <==> (forall x :: Has(eqFn, other.Store(), x) ==> Has(eqFn, Store(), x))
    {
      rv := other.IsSubsetOf(this, eqFn);
    }

    method IsProperSupersetOf(other: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (rv: bool)
      requires Valid() && other.Valid() && Compatible(other, eqFn)
      ensures rv <==>
                (forall x :: Has(eqFn, other.Store(), x) ==> Has(eqFn, Store(), x)) &&
                (exists y :: Has(eqFn, Store(), y) && !Has(eqFn, other.Store(), y))
    {
      rv := other.IsProperSubsetOf(this, eqFn);
    }

    method IsDisjointWith(other: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (rv: bool)
      requires Valid() && other.Valid() && Compatible(other, eqFn)
      ensures rv <==> (forall x :: !(Has(eqFn, Store(), x) && Has(eqFn, other.Store(), x)))
    {
      var s := Slice();
      var k := 0;
      while k < |s|
        invariant 0 <= k <= |s|
        invariant forall i :: 0 <= i < k ==> !Has(eqFn, other.Store(), s[i])
        decreases |s| - k
      {
        var c := other.Contains(s[k]);
        if c {
          HasFromIndex(eqFn, Store(), k, s[k]);
          return false;
        }
        k := k + 1;
      }
      forall x | Has(eqFn, Store(), x)
        ensures !Has(eqFn, other.Store(), x)
      {
        HasIndexOf(eqFn, Store(), x);
        var i := IndexOf(eqFn, Store(), x, 0);
        IndexOfSpec(eqFn, Store(), x, 0);
        HasEquiv(eqFn, other.Store(), s[i], x);
      }
      return true;
    }

    // -------------------------------------------------------------------------
    // Set algebra: destination form, snapshotted operands (aliasing-safe),
    // zero-value operand adoption (this, then yy, then zz).
    // -------------------------------------------------------------------------

    ghost predicate TripleCompatible(yy: HashSet<T>, zz: HashSet<T>, eqFn: (T, T) -> bool)
      reads this, yy, zz
    {
      IsEq(eqFn) &&
      (eq.Some? ==> eq.v == eqFn) &&
      (yy.eq.Some? ==> yy.eq.v == eqFn) &&
      (zz.eq.Some? ==> zz.eq.v == eqFn)
    }

    // Helper: adopt (eq, hash) from this, else yy, else zz.
    method ResetForAlgebra(yy: HashSet<T>, zz: HashSet<T>) returns (usable: bool)
      modifies this
      requires Valid() && yy.Valid() && zz.Valid()
      ensures tab == null
      ensures eq.Some? <==> hash.Some?
      ensures usable <==> eq.Some?
      ensures usable ==> Keying(eq.v, hash.v)
      ensures old(eq.Some?) ==> eq == old(eq) && hash == old(hash)
      ensures !old(eq.Some?) && old(yy.eq.Some?) ==> eq == old(yy.eq) && hash == old(yy.hash)
      ensures !old(eq.Some?) && !old(yy.eq.Some?) && old(zz.eq.Some?) ==> eq == old(zz.eq) && hash == old(zz.hash)
      ensures !old(eq.Some?) && !old(yy.eq.Some?) && !old(zz.eq.Some?) ==> eq == None && hash == None
    {
      var adoptedEq := eq;
      var adoptedHash := hash;
      if !adoptedEq.Some? {
        if yy.eq.Some? {
          adoptedEq := yy.eq;
          adoptedHash := yy.hash;
        } else if zz.eq.Some? {
          adoptedEq := zz.eq;
          adoptedHash := zz.hash;
        }
      }
      tab := null;
      eq := adoptedEq;
      hash := adoptedHash;
      return eq.Some?;
    }

    // Go's Union: ss = yy ∪ zz (operands snapshotted first -> safe when yy==this or zz==this).
    method Union(yy: HashSet<T>, zz: HashSet<T>, ghost eqFn: (T, T) -> bool)
      modifies this
      requires Valid() && yy.Valid() && zz.Valid() && TripleCompatible(yy, zz, eqFn)
      ensures Valid()
      ensures tab != null ==> fresh(tab)
      ensures (old(eq.Some?) || old(yy.eq.Some?) || old(zz.eq.Some?)) ==> Initialized()
      ensures forall x :: Has(eqFn, Store(), x) <==> Has(eqFn, old(yy.Store()), x) || Has(eqFn, old(zz.Store()), x)
      ensures old(eq.Some?) ==> eq == old(eq) && hash == old(hash)
      ensures !old(eq.Some?) && old(yy.eq.Some?) ==> eq == old(yy.eq) && hash == old(yy.hash)
      ensures !old(eq.Some?) && !old(yy.eq.Some?) && old(zz.eq.Some?) ==> eq == old(zz.eq) && hash == old(zz.hash)
    {
      var a := yy.Slice();
      var b := zz.Slice();
      var usable := ResetForAlgebra(yy, zz);
      if !usable {
        assert a == [] && b == [];
        return;
      }
      var res := new HG.HashGrow<T>(eq.v, hash.v, AlgebraCapacity(|a| + |b|), 0, 1);
      var _ := res.InsertSlice(a);
      var _ := res.InsertSlice(b);
      tab := res;
      forall x
        ensures Has(eqFn, Store(), x) <==> Has(eqFn, a, x) || Has(eqFn, b, x)
      {
        FindSpec(eqFn, res.Store(), x);
        if Has(eqFn, b, x) {
          LastEqSpec(eqFn, b, x);
        } else if Has(eqFn, a, x) {
          LastEqSpec(eqFn, a, x);
        }
      }
    }

    // Go's Intersect: ss = yy ∩ zz.
    method {:vcs_split_on_every_assert} Intersect(yy: HashSet<T>, zz: HashSet<T>, ghost eqFn: (T, T) -> bool)
      modifies this
      requires Valid() && yy.Valid() && zz.Valid() && TripleCompatible(yy, zz, eqFn)
      ensures Valid()
      ensures tab != null ==> fresh(tab)
      ensures (old(eq.Some?) || old(yy.eq.Some?) || old(zz.eq.Some?)) ==> Initialized()
      ensures forall x :: Has(eqFn, Store(), x) <==> Has(eqFn, old(yy.Store()), x) && Has(eqFn, old(zz.Store()), x)
      ensures old(eq.Some?) ==> eq == old(eq) && hash == old(hash)
      ensures !old(eq.Some?) && old(yy.eq.Some?) ==> eq == old(yy.eq) && hash == old(yy.hash)
      ensures !old(eq.Some?) && !old(yy.eq.Some?) && old(zz.eq.Some?) ==> eq == old(zz.eq) && hash == old(zz.hash)
    {
      var a := yy.Slice();
      var b := zz.Slice();
      var usable := ResetForAlgebra(yy, zz);
      if !usable {
        assert a == [] && b == [];
        return;
      }
      var eqV := eq.v;
      var hashV := hash.v;
      var res := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|a|), 0, 1);
      var inZZ := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|b|), 0, 1);
      var _ := inZZ.InsertSlice(b);
      forall x
        ensures Has(eqFn, inZZ.Store(), x) <==> Has(eqFn, b, x)
      {
        FindSpec(eqFn, inZZ.Store(), x);
        if Has(eqFn, b, x) {
          LastEqSpec(eqFn, b, x);
        }
      }
      var k := 0;
      while k < |a|
        modifies res
        invariant eq == Some(eqV) && hash == Some(hashV) && eqV == eqFn && Keying(eqV, hashV)
        invariant res.Valid() && fresh(res) && res.eq == eqV && res.hash == hashV
        invariant 0 <= k <= |a|
        invariant forall x :: Has(eqFn, res.Store(), x) <==> Has(eqFn, a[..k], x) && Has(eqFn, b, x)
        decreases |a| - k
      {
        var v := a[k];
        assert a[..k + 1] == a[..k] + [v];
        ghost var prevStore := res.Store();
        var hit := inZZ.Contains(v);
        if hit {
          var _ := res.Insert(v);
        }
        forall x
          ensures Has(eqFn, res.Store(), x) <==> Has(eqFn, a[..k + 1], x) && Has(eqFn, b, x)
        {
          FindConcat(eqFn, a[..k], [v], x);
          FindSpec(eqFn, prevStore, x);
          FindSpec(eqFn, res.Store(), x);
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
            HasEquiv(eqFn, b, v, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        k := k + 1;
      }
      assert a[..|a|] == a;
      tab := res;
    }

    // Go's Minus: ss = yy \ zz.
    method {:vcs_split_on_every_assert} Minus(yy: HashSet<T>, zz: HashSet<T>, ghost eqFn: (T, T) -> bool)
      modifies this
      requires Valid() && yy.Valid() && zz.Valid() && TripleCompatible(yy, zz, eqFn)
      ensures Valid()
      ensures tab != null ==> fresh(tab)
      ensures (old(eq.Some?) || old(yy.eq.Some?) || old(zz.eq.Some?)) ==> Initialized()
      ensures forall x :: Has(eqFn, Store(), x) <==> Has(eqFn, old(yy.Store()), x) && !Has(eqFn, old(zz.Store()), x)
      ensures old(eq.Some?) ==> eq == old(eq) && hash == old(hash)
      ensures !old(eq.Some?) && old(yy.eq.Some?) ==> eq == old(yy.eq) && hash == old(yy.hash)
      ensures !old(eq.Some?) && !old(yy.eq.Some?) && old(zz.eq.Some?) ==> eq == old(zz.eq) && hash == old(zz.hash)
    {
      var a := yy.Slice();
      var b := zz.Slice();
      var usable := ResetForAlgebra(yy, zz);
      if !usable {
        assert a == [] && b == [];
        return;
      }
      var eqV := eq.v;
      var hashV := hash.v;
      var res := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|a|), 0, 1);
      var inZZ := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|b|), 0, 1);
      var _ := inZZ.InsertSlice(b);
      forall x
        ensures Has(eqFn, inZZ.Store(), x) <==> Has(eqFn, b, x)
      {
        FindSpec(eqFn, inZZ.Store(), x);
        if Has(eqFn, b, x) {
          LastEqSpec(eqFn, b, x);
        }
      }
      var k := 0;
      while k < |a|
        modifies res
        invariant eq == Some(eqV) && hash == Some(hashV) && eqV == eqFn && Keying(eqV, hashV)
        invariant res.Valid() && fresh(res) && res.eq == eqV && res.hash == hashV
        invariant 0 <= k <= |a|
        invariant forall x :: Has(eqFn, res.Store(), x) <==> Has(eqFn, a[..k], x) && !Has(eqFn, b, x)
        decreases |a| - k
      {
        var v := a[k];
        assert a[..k + 1] == a[..k] + [v];
        ghost var prevStore := res.Store();
        var hit := inZZ.Contains(v);
        if !hit {
          var _ := res.Insert(v);
        }
        forall x
          ensures Has(eqFn, res.Store(), x) <==> Has(eqFn, a[..k + 1], x) && !Has(eqFn, b, x)
        {
          FindConcat(eqFn, a[..k], [v], x);
          FindSpec(eqFn, prevStore, x);
          FindSpec(eqFn, res.Store(), x);
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
            HasEquiv(eqFn, b, v, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        k := k + 1;
      }
      assert a[..|a|] == a;
      tab := res;
    }

    // Go's SymmetricDifference: ss = yy △ zz.
    method {:vcs_split_on_every_assert} SymmetricDifference(yy: HashSet<T>, zz: HashSet<T>, ghost eqFn: (T, T) -> bool)
      modifies this
      requires Valid() && yy.Valid() && zz.Valid() && TripleCompatible(yy, zz, eqFn)
      ensures Valid()
      ensures tab != null ==> fresh(tab)
      ensures (old(eq.Some?) || old(yy.eq.Some?) || old(zz.eq.Some?)) ==> Initialized()
      ensures forall x :: Has(eqFn, Store(), x) <==> (Has(eqFn, old(yy.Store()), x) != Has(eqFn, old(zz.Store()), x))
      ensures old(eq.Some?) ==> eq == old(eq) && hash == old(hash)
      ensures !old(eq.Some?) && old(yy.eq.Some?) ==> eq == old(yy.eq) && hash == old(yy.hash)
      ensures !old(eq.Some?) && !old(yy.eq.Some?) && old(zz.eq.Some?) ==> eq == old(zz.eq) && hash == old(zz.hash)
    {
      var a := yy.Slice();
      var b := zz.Slice();
      var usable := ResetForAlgebra(yy, zz);
      if !usable {
        assert a == [] && b == [];
        return;
      }
      var eqV := eq.v;
      var hashV := hash.v;
      var res := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|a| + |b|), 0, 1);
      var inYY := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|a|), 0, 1);
      var inZZ := new HG.HashGrow<T>(eqV, hashV, AlgebraCapacity(|b|), 0, 1);
      var _ := inYY.InsertSlice(a);
      var _ := inZZ.InsertSlice(b);
      forall x
        ensures Has(eqFn, inYY.Store(), x) <==> Has(eqFn, a, x)
        ensures Has(eqFn, inZZ.Store(), x) <==> Has(eqFn, b, x)
      {
        FindSpec(eqFn, inYY.Store(), x);
        FindSpec(eqFn, inZZ.Store(), x);
        if Has(eqFn, a, x) { LastEqSpec(eqFn, a, x); }
        if Has(eqFn, b, x) { LastEqSpec(eqFn, b, x); }
      }
      var k := 0;
      while k < |a|
        modifies res
        invariant eq == Some(eqV) && hash == Some(hashV) && eqV == eqFn && Keying(eqV, hashV)
        invariant res.Valid() && fresh(res) && res.eq == eqV && res.hash == hashV
        invariant 0 <= k <= |a|
        invariant forall x :: Has(eqFn, res.Store(), x) <==> Has(eqFn, a[..k], x) && !Has(eqFn, b, x)
        decreases |a| - k
      {
        var v := a[k];
        assert a[..k + 1] == a[..k] + [v];
        ghost var prevStore := res.Store();
        var hit := inZZ.Contains(v);
        if !hit {
          var _ := res.Insert(v);
        }
        forall x
          ensures Has(eqFn, res.Store(), x) <==> Has(eqFn, a[..k + 1], x) && !Has(eqFn, b, x)
        {
          FindConcat(eqFn, a[..k], [v], x);
          FindSpec(eqFn, prevStore, x);
          FindSpec(eqFn, res.Store(), x);
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
            HasEquiv(eqFn, b, v, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        k := k + 1;
      }
      assert a[..|a|] == a;
      var m := 0;
      while m < |b|
        modifies res
        invariant eq == Some(eqV) && hash == Some(hashV) && eqV == eqFn && Keying(eqV, hashV)
        invariant res.Valid() && fresh(res) && res.eq == eqV && res.hash == hashV
        invariant 0 <= m <= |b|
        invariant forall x :: Has(eqFn, res.Store(), x) <==>
                        (Has(eqFn, a, x) && !Has(eqFn, b, x)) || (Has(eqFn, b[..m], x) && !Has(eqFn, a, x))
        decreases |b| - m
      {
        var v := b[m];
        assert b[..m + 1] == b[..m] + [v];
        ghost var prevStore := res.Store();
        var hit := inYY.Contains(v);
        if !hit {
          var _ := res.Insert(v);
        }
        forall x
          ensures Has(eqFn, res.Store(), x) <==>
                  (Has(eqFn, a, x) && !Has(eqFn, b, x)) || (Has(eqFn, b[..m + 1], x) && !Has(eqFn, a, x))
        {
          FindConcat(eqFn, b[..m], [v], x);
          FindSpec(eqFn, prevStore, x);
          FindSpec(eqFn, res.Store(), x);
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
            HasEquiv(eqFn, a, v, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        m := m + 1;
      }
      assert b[..|b|] == b;
      tab := res;
    }

    // Self-aliasing theorem: s.Minus(s, s) empties s and keeps its keying.
    method SelfMinusIsEmpty()
      modifies this
      requires Valid() && Initialized()
      ensures Valid() && Initialized() && Store() == [] && eq == old(eq) && hash == old(hash)
    {
      Minus(this, this, eq.v);
      assert forall x :: !Has(eq.v, Store(), x);
      if |Store()| > 0 {
        HasFromIndex(eq.v, Store(), 0, Store()[0]);
      }
    }

    // Walk & All --------------------------------------------------------------

    method Walk(fx: (int, T) -> bool) returns (completed: bool, visited: nat)
      requires Valid()
      ensures !Initialized() ==> completed && visited == 0
      ensures Initialized() ==>
                var ps := HG.SlotPairs(0, tab.slots);
                (completed <==> (forall j :: 0 <= j < |ps| ==> fx(ps[j].0, ps[j].1))) &&
                visited == NumCalled(ps, fx)
    {
      if tab == null {
        return true, 0;
      }
      completed, visited := tab.Walk(fx);
    }

    method All(accept: (T) -> bool) returns (done: bool)
      requires Valid()
      ensures !Initialized() ==> done
      ensures Initialized() ==>
                (done <==> (forall j :: 0 <= j < |HG.SlotPairs(0, tab.slots)| ==>
                             accept(HG.SlotPairs(0, tab.slots)[j].1)))
    {
      if tab == null {
        return true;
      }
      done := tab.Values(accept);
    }
  }

  // Functional algebra constructors (hash_set/algebra.go): build fresh
  // independent sets without mutating either operand.
  method UnionOf<T(!new)>(left: HashSet<T>, right: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (res: HashSet<T>)
    requires left.Valid() && right.Valid() && left.Compatible(right, eqFn)
    ensures fresh(res) && res.Valid()
    ensures forall x :: Has(eqFn, res.Store(), x) <==> Has(eqFn, left.Store(), x) || Has(eqFn, right.Store(), x)
  {
    res := new HashSet<T>.Zero();
    res.Union(left, right, eqFn);
  }

  method IntersectionOf<T(!new)>(left: HashSet<T>, right: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (res: HashSet<T>)
    requires left.Valid() && right.Valid() && left.Compatible(right, eqFn)
    ensures fresh(res) && res.Valid()
    ensures forall x :: Has(eqFn, res.Store(), x) <==> Has(eqFn, left.Store(), x) && Has(eqFn, right.Store(), x)
  {
    res := new HashSet<T>.Zero();
    res.Intersect(left, right, eqFn);
  }

  method DifferenceOf<T(!new)>(left: HashSet<T>, right: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (res: HashSet<T>)
    requires left.Valid() && right.Valid() && left.Compatible(right, eqFn)
    ensures fresh(res) && res.Valid()
    ensures forall x :: Has(eqFn, res.Store(), x) <==> Has(eqFn, left.Store(), x) && !Has(eqFn, right.Store(), x)
  {
    res := new HashSet<T>.Zero();
    res.Minus(left, right, eqFn);
  }

  method SymmetricDifferenceOf<T(!new)>(left: HashSet<T>, right: HashSet<T>, ghost eqFn: (T, T) -> bool) returns (res: HashSet<T>)
    requires left.Valid() && right.Valid() && left.Compatible(right, eqFn)
    ensures fresh(res) && res.Valid()
    ensures forall x :: Has(eqFn, res.Store(), x) <==> (Has(eqFn, left.Store(), x) != Has(eqFn, right.Store(), x))
  {
    res := new HashSet<T>.Zero();
    res.SymmetricDifference(left, right, eqFn);
  }
}
