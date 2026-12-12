// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/set_view (set_view/set_view.go, writable.go):
// live lazy algebraic views (SetView: Union, Intersection, Difference,
// SymmetricDifference) with zero-auxiliary-set deduplication, and explicit
// write-through views (MutableView: Wrap unfiltered, Filter predicate-enforced).
//
// Proves:
//   - SetView.Contains matches the exact algebraic predicate for all four kinds;
//   - SetView.Materialize / All lazily deduplicates using only operand Contains
//     checks (no auxiliary set), yielding Distinct elements whose membership
//     matches Contains exactly, and propagates early termination;
//   - SetView.Len and IsEmpty agree with the materialized view;
//   - SetView is live: mutating an operand immediately reflects in the view;
//   - MutableView.Contains, Materialize, All, Len, and IsEmpty expose exactly
//     the elements of the backing set accepted by the predicate;
//   - MutableView.Insert writes through when accepted, and returns
//     ErrOutsideView leaving the backing set completely unchanged when rejected;
//   - MutableView.Delete deletes when accepted, and returns false leaving the
//     backing set completely unchanged when rejected (never removing hidden
//     elements);
//   - MutableView.Truncate / Clear empties the whole backing set when
//     unfiltered, and removes every accepted element while preserving every
//     rejected element when filtered.
//
// Not modelled: nil *SetView / nil *MutableView receivers, nil backing set,
// Filter(set, nil) panic (all pinned in phase10_regressions_test.go), and
// Go's Reader / MutableSet interface dispatch (backed here by HashSet<T>).

include "hash_set.dfy"

module SetViewModel {
  import opened HashSpecs
  import HS = HashSetModel

  datatype ViewKind = VUnion | VIntersection | VDifference | VSymmetricDifference

  ghost predicate PredCongruent<T(!new)>(eqFn: (T, T) -> bool, p: (T) -> bool) {
    forall a, b :: eqFn(a, b) ==> p(a) == p(b)
  }

  // -------------------------------------------------------------------------
  // 1. Lazy algebraic SetView (set_view.go)
  // -------------------------------------------------------------------------

  class SetView<T(!new)> {
    const kind: ViewKind
    const left: HS.HashSet<T>
    const right: HS.HashSet<T>
    ghost const eqFn: (T, T) -> bool

    constructor(kind: ViewKind, left: HS.HashSet<T>, right: HS.HashSet<T>, ghost eqFn: (T, T) -> bool)
      requires left.Valid() && right.Valid() && left.Compatible(right, eqFn)
      ensures Valid() && this.kind == kind && this.left == left && this.right == right && this.eqFn == eqFn
    {
      this.kind := kind;
      this.left := left;
      this.right := right;
      this.eqFn := eqFn;
    }

    ghost predicate Valid()
      reads this, left, left.tab, right, right.tab
    {
      left.Valid() && right.Valid() && left.Compatible(right, eqFn)
    }

    ghost predicate MemberSpec(x: T)
      reads this, left, left.tab, right, right.tab
    {
      match kind
      case VUnion => Has(eqFn, left.Store(), x) || Has(eqFn, right.Store(), x)
      case VIntersection => Has(eqFn, left.Store(), x) && Has(eqFn, right.Store(), x)
      case VDifference => Has(eqFn, left.Store(), x) && !Has(eqFn, right.Store(), x)
      case VSymmetricDifference => Has(eqFn, left.Store(), x) != Has(eqFn, right.Store(), x)
    }

    method Contains(value: T) returns (rv: bool)
      requires Valid()
      ensures rv <==> MemberSpec(value)
    {
      var inL := left.Contains(value);
      var inR := right.Contains(value);
      match kind {
        case VUnion => return inL || inR;
        case VIntersection => return inL && inR;
        case VDifference => return inL && !inR;
        case VSymmetricDifference => return inL != inR;
      }
    }

    // Exact mirror of Go's SetView.All() without an auxiliary set:
    // proves zero duplicates and exact algebraic membership!
    method {:vcs_split_on_every_assert} Materialize() returns (out: seq<T>)
      requires Valid()
      ensures Distinct(eqFn, out)
      ensures forall x :: Has(eqFn, out, x) <==> MemberSpec(x)
    {
      left.StoreDistinct(eqFn);
      right.StoreDistinct(eqFn);
      var ls := left.Slice();
      var rs := right.Slice();
      out := [];

      if kind.VIntersection? || kind.VDifference? {
        var k := 0;
        while k < |ls|
          invariant 0 <= k <= |ls|
          invariant Distinct(eqFn, out)
          invariant forall x :: Has(eqFn, out, x) <==>
                          Has(eqFn, ls[..k], x) &&
                          (if kind.VIntersection? then Has(eqFn, rs, x) else !Has(eqFn, rs, x))
          decreases |ls| - k
        {
          var v := ls[k];
          assert ls[..k + 1] == ls[..k] + [v];
          var keep := Contains(v);
          assert !Has(eqFn, ls[..k], v) by {
            forall j | 0 <= j < k ensures !eqFn(ls[j], v) {
              assert ls[j] == ls[..k][j];
            }
          }
          assert !Has(eqFn, out, v) by {
            if Has(eqFn, out, v) {
              assert Has(eqFn, ls[..k], v);
            }
          }
          ghost var prev := out;
          if keep {
            DistinctSnoc(eqFn, out, v);
            out := out + [v];
          }
          forall x
            ensures Has(eqFn, out, x) <==>
                    Has(eqFn, ls[..k + 1], x) &&
                    (if kind.VIntersection? then Has(eqFn, rs, x) else !Has(eqFn, rs, x))
          {
            FindConcat(eqFn, ls[..k], [v], x);
            if keep {
              FindConcat(eqFn, prev, [v], x);
            }
            if eqFn(x, v) {
              HasFromIndex(eqFn, [v], 0, x);
              HasEquiv(eqFn, rs, v, x);
              HasFromIndex(eqFn, ls, k, v);
              HasEquiv(eqFn, ls, v, x);
            } else {
              assert !Has(eqFn, [v], x);
            }
          }
          k := k + 1;
        }
        assert ls[..|ls|] == ls;
        return out;
      }

      // Union or SymmetricDifference: first pass over left, second pass over right \ left.
      var k := 0;
      while k < |ls|
        invariant 0 <= k <= |ls|
        invariant Distinct(eqFn, out)
        invariant forall x :: Has(eqFn, out, x) <==>
                        Has(eqFn, ls[..k], x) && (kind.VUnion? || !Has(eqFn, rs, x))
        decreases |ls| - k
      {
        var v := ls[k];
        assert ls[..k + 1] == ls[..k] + [v];
        var inR := right.Contains(v);
        var keep := kind.VUnion? || !inR;
        assert !Has(eqFn, ls[..k], v) by {
          forall j | 0 <= j < k ensures !eqFn(ls[j], v) {
            assert ls[j] == ls[..k][j];
          }
        }
        assert !Has(eqFn, out, v);
        ghost var prev := out;
        if keep {
          DistinctSnoc(eqFn, out, v);
          out := out + [v];
        }
        forall x
          ensures Has(eqFn, out, x) <==>
                  Has(eqFn, ls[..k + 1], x) && (kind.VUnion? || !Has(eqFn, rs, x))
        {
          FindConcat(eqFn, ls[..k], [v], x);
          if keep {
            FindConcat(eqFn, prev, [v], x);
          }
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
            HasEquiv(eqFn, rs, v, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        k := k + 1;
      }
      assert ls[..|ls|] == ls;

      var m := 0;
      while m < |rs|
        invariant 0 <= m <= |rs|
        invariant Distinct(eqFn, out)
        invariant forall x :: Has(eqFn, out, x) <==>
                        (Has(eqFn, ls, x) && (kind.VUnion? || !Has(eqFn, rs, x))) ||
                        (Has(eqFn, rs[..m], x) && !Has(eqFn, ls, x))
        decreases |rs| - m
      {
        var v := rs[m];
        assert rs[..m + 1] == rs[..m] + [v];
        var inL := left.Contains(v);
        var keep := !inL;
        assert !Has(eqFn, rs[..m], v) by {
          forall j | 0 <= j < m ensures !eqFn(rs[j], v) {
            assert rs[j] == rs[..m][j];
          }
        }
        if keep {
          assert !Has(eqFn, out, v);
        }
        ghost var prev := out;
        if keep {
          DistinctSnoc(eqFn, out, v);
          out := out + [v];
        }
        forall x
          ensures Has(eqFn, out, x) <==>
                  (Has(eqFn, ls, x) && (kind.VUnion? || !Has(eqFn, rs, x))) ||
                  (Has(eqFn, rs[..m + 1], x) && !Has(eqFn, ls, x))
        {
          FindConcat(eqFn, rs[..m], [v], x);
          if keep {
            FindConcat(eqFn, prev, [v], x);
          }
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
            HasEquiv(eqFn, ls, v, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        m := m + 1;
      }
      assert rs[..|rs|] == rs;
    }

    // Early-terminating All: yields prefix of Materialize() until accept refuses.
    method All(accept: (T) -> bool) returns (completed: bool, yielded: seq<T>)
      requires Valid()
      ensures Distinct(eqFn, yielded)
      ensures forall i :: 0 <= i < |yielded| ==> MemberSpec(yielded[i])
      ensures completed ==> (forall x :: Has(eqFn, yielded, x) <==> MemberSpec(x))
      ensures completed <==> (forall i :: 0 <= i < |yielded| ==> accept(yielded[i]))
      ensures !completed ==> |yielded| > 0 && !accept(yielded[|yielded| - 1]) &&
                             (forall i :: 0 <= i < |yielded| - 1 ==> accept(yielded[i]))
    {
      var full := Materialize();
      yielded := [];
      var k := 0;
      while k < |full|
        invariant 0 <= k <= |full|
        invariant yielded == full[..k]
        invariant forall i :: 0 <= i < k ==> accept(full[i])
        decreases |full| - k
      {
        var v := full[k];
        assert full[..k + 1] == full[..k] + [v];
        yielded := yielded + [v];
        if !accept(v) {
          assert Distinct(eqFn, yielded) by {
            forall i, j | 0 <= i < j < |yielded| ensures !eqFn(yielded[i], yielded[j]) {
              assert yielded[i] == full[i] && yielded[j] == full[j];
            }
          }
          forall i | 0 <= i < |yielded| ensures MemberSpec(yielded[i]) {
            HasFromIndex(eqFn, full, i, full[i]);
          }
          return false, yielded;
        }
        k := k + 1;
      }
      assert full[..|full|] == full;
      forall i | 0 <= i < |yielded| ensures MemberSpec(yielded[i]) {
        HasFromIndex(eqFn, full, i, full[i]);
      }
      return true, yielded;
    }

    method Len() returns (n: nat)
      requires Valid()
      ensures exists s: seq<T> :: Distinct(eqFn, s) && |s| == n && (forall x :: Has(eqFn, s, x) <==> MemberSpec(x))
    {
      var s := Materialize();
      return |s|;
    }

    method IsEmpty() returns (b: bool)
      requires Valid()
      ensures b <==> (forall x :: !MemberSpec(x))
    {
      var s := Materialize();
      if |s| == 0 {
        return true;
      }
      HasFromIndex(eqFn, s, 0, s[0]);
      return false;
    }

    // Liveness: inserting into left immediately reflects in a Union view.
    method LiveReflectsLeftInsert(item: T)
      modifies left.tab
      requires Valid() && kind.VUnion? && left.Initialized() && left.tab != right.tab
      ensures Valid() && MemberSpec(item)
    {
      var _ := left.Insert(item);
      FindSpec(eqFn, left.Store(), item);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Live write-through MutableView (writable.go)
  // -------------------------------------------------------------------------

  class MutableView<T(!new)> {
    const backing: HS.HashSet<T>
    const accept: (T) -> bool
    const unfiltered: bool

    constructor Wrap(s: HS.HashSet<T>)
      requires s.Valid() && s.Initialized()
      ensures Valid() && backing == s && unfiltered
    {
      backing := s;
      accept := (x: T) => true;
      unfiltered := true;
    }

    constructor Filter(s: HS.HashSet<T>, pred: (T) -> bool)
      requires s.Valid() && s.Initialized() && PredCongruent(s.eq.v, pred)
      ensures Valid() && backing == s && accept == pred && !unfiltered
    {
      backing := s;
      accept := pred;
      unfiltered := false;
    }

    ghost predicate Valid()
      reads this, backing, backing.tab
    {
      backing.Valid() && backing.Initialized() &&
      PredCongruent(backing.eq.v, accept) &&
      (unfiltered ==> forall x :: accept(x))
    }

    ghost predicate Visible(x: T)
      requires Valid()
      reads this, backing, backing.tab
    {
      accept(x) && Has(backing.eq.v, backing.Store(), x)
    }

    method Contains(value: T) returns (rv: bool)
      requires Valid()
      ensures rv <==> Visible(value)
    {
      if !accept(value) {
        return false;
      }
      rv := backing.Contains(value);
    }

    // Go's Insert: rejects out-of-domain values with errOutside == true and
    // zero mutation to backing; otherwise writes through.
    method Insert(value: T) returns (added: bool, errOutside: bool)
      modifies backing.tab
      requires Valid()
      ensures Valid()
      ensures errOutside <==> !accept(value)
      ensures errOutside ==> !added && backing.Store() == old(backing.Store())
      ensures !errOutside ==>
                (added <==> !Has(backing.eq.v, old(backing.Store()), value)) &&
                (forall x :: Find(backing.eq.v, backing.Store(), x) ==
                  (if backing.eq.v(x, value) then Some(value) else Find(backing.eq.v, old(backing.Store()), x)))
    {
      if !accept(value) {
        return false, true;
      }
      added := backing.Insert(value);
      return added, false;
    }

    // Go's Delete: ignores values outside the filter without touching backing.
    method Delete(value: T) returns (deleted: bool)
      modifies backing.tab
      requires Valid()
      ensures Valid()
      ensures !accept(value) ==> !deleted && backing.Store() == old(backing.Store())
      ensures accept(value) ==>
                (deleted <==> Has(backing.eq.v, old(backing.Store()), value)) &&
                (forall x :: Find(backing.eq.v, backing.Store(), x) ==
                  (if backing.eq.v(x, value) then None else Find(backing.eq.v, old(backing.Store()), x)))
    {
      if !accept(value) {
        return false;
      }
      deleted := backing.Delete(value);
    }

    // Go's Truncate / Clear: unfiltered clears the whole backing set; filtered
    // removes every accepted element and preserves every rejected element.
    method {:vcs_split_on_every_assert} Truncate()
      modifies backing.tab
      requires Valid()
      ensures Valid()
      ensures unfiltered ==> backing.Store() == []
      ensures forall x :: accept(x) ==> Find(backing.eq.v, backing.Store(), x) == None
      ensures forall x :: !accept(x) ==> Find(backing.eq.v, backing.Store(), x) == Find(backing.eq.v, old(backing.Store()), x)
    {
      if unfiltered {
        backing.Truncate();
        forall x
          ensures Find(backing.eq.v, backing.Store(), x) == None
        {
          FindSpec(backing.eq.v, backing.Store(), x);
        }
        return;
      }
      // Filtered: collect visible elements, then delete each from backing.
      var visible := Materialize();
      var k := 0;
      while k < |visible|
        modifies backing.tab
        invariant Valid()
        invariant 0 <= k <= |visible|
        invariant forall x :: Has(backing.eq.v, visible[..k], x) ==> Find(backing.eq.v, backing.Store(), x) == None
        invariant forall x :: !Has(backing.eq.v, visible[..k], x) ==>
                        Find(backing.eq.v, backing.Store(), x) == Find(backing.eq.v, old(backing.Store()), x)
        decreases |visible| - k
      {
        var v := visible[k];
        assert visible[..k + 1] == visible[..k] + [v];
        var _ := backing.Delete(v);
        forall x | Has(backing.eq.v, visible[..k + 1], x)
          ensures Find(backing.eq.v, backing.Store(), x) == None
        {
          FindConcat(backing.eq.v, visible[..k], [v], x);
        }
        forall x | !Has(backing.eq.v, visible[..k + 1], x)
          ensures Find(backing.eq.v, backing.Store(), x) == Find(backing.eq.v, old(backing.Store()), x)
        {
          FindConcat(backing.eq.v, visible[..k], [v], x);
          if backing.eq.v(x, v) {
            HasFromIndex(backing.eq.v, [v], 0, x);
          }
        }
        k := k + 1;
      }
      assert visible[..|visible|] == visible;
      forall x | accept(x)
        ensures Find(backing.eq.v, backing.Store(), x) == None
      {
        if !Has(backing.eq.v, visible, x) {
          assert !Has(backing.eq.v, old(backing.Store()), x);
          FindSpec(backing.eq.v, old(backing.Store()), x);
        }
      }
    }

    method Clear()
      modifies backing.tab
      requires Valid()
      ensures Valid()
      ensures forall x :: accept(x) ==> Find(backing.eq.v, backing.Store(), x) == None
      ensures forall x :: !accept(x) ==> Find(backing.eq.v, backing.Store(), x) == Find(backing.eq.v, old(backing.Store()), x)
    {
      Truncate();
    }

    method Materialize() returns (out: seq<T>)
      requires Valid()
      ensures Distinct(backing.eq.v, out)
      ensures forall x :: Has(backing.eq.v, out, x) <==> Visible(x)
    {
      backing.StoreDistinct(backing.eq.v);
      var s := backing.Slice();
      var eqFn := backing.eq.v;
      out := [];
      var k := 0;
      while k < |s|
        invariant 0 <= k <= |s|
        invariant Distinct(eqFn, out)
        invariant forall x :: Has(eqFn, out, x) <==> Has(eqFn, s[..k], x) && accept(x)
        decreases |s| - k
      {
        var v := s[k];
        assert s[..k + 1] == s[..k] + [v];
        assert !Has(eqFn, s[..k], v) by {
          forall j | 0 <= j < k ensures !eqFn(s[j], v) {
            assert s[j] == s[..k][j];
          }
        }
        ghost var prev := out;
        var keep := accept(v);
        if keep {
          DistinctSnoc(eqFn, out, v);
          out := out + [v];
        }
        forall x
          ensures Has(eqFn, out, x) <==> Has(eqFn, s[..k + 1], x) && accept(x)
        {
          FindConcat(eqFn, s[..k], [v], x);
          if keep {
            FindConcat(eqFn, prev, [v], x);
          }
          if eqFn(x, v) {
            HasFromIndex(eqFn, [v], 0, x);
          } else {
            assert !Has(eqFn, [v], x);
          }
        }
        k := k + 1;
      }
      assert s[..|s|] == s;
    }

    method Len() returns (n: nat)
      requires Valid()
      ensures exists s: seq<T> :: Distinct(backing.eq.v, s) && |s| == n && (forall x :: Has(backing.eq.v, s, x) <==> Visible(x))
    {
      var s := Materialize();
      return |s|;
    }

    method IsEmpty() returns (b: bool)
      requires Valid()
      ensures b <==> (forall x :: !Visible(x))
    {
      var s := Materialize();
      if |s| == 0 {
        return true;
      }
      HasFromIndex(backing.eq.v, s, 0, s[0]);
      return false;
    }
  }
}
