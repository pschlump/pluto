// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.

include "avl_tree.dfy"

module PlutoTreeSet {
  import A = PlutoAVLTree

  predicate Subset(a: set<int>, b: set<int>) { forall x :: x in a ==> x in b }
  predicate ProperSubset(a: set<int>, b: set<int>) { Subset(a, b) && exists x :: x in b && x !in a }
  predicate Disjoint(a: set<int>, b: set<int>) { forall x :: x !in a || x !in b }

  lemma UnionAlgebra(a: seq<int>, b: seq<int>)
    requires A.Sorted(a) && A.Sorted(b)
    ensures Subset(A.Contents(a), A.Contents(A.Union(a, b)))
    ensures Subset(A.Contents(b), A.Contents(A.Union(a, b)))
    ensures Disjoint(A.Contents(a), A.Contents(b)) ==> |A.Union(a, b)| == |a| + |b|
  {
    if Disjoint(A.Contents(a), A.Contents(b)) {
      if a != [] && b != [] {
        if a[0] < b[0] {
          UnionAlgebra(a[1..], b);
        } else if b[0] < a[0] {
          UnionAlgebra(a, b[1..]);
        } else {
          assert a[0] in A.Contents(a) && a[0] in A.Contents(b);
          assert false;
        }
      }
    }
  }

  lemma IntersectionAlgebra(a: seq<int>, b: seq<int>)
    requires A.Sorted(a) && A.Sorted(b)
    ensures A.Contents(A.Intersect(a, b)) == A.Contents(A.Minus(a, A.Minus(a, b)))
    ensures Disjoint(A.Contents(A.Minus(a, b)), A.Contents(A.Intersect(a, b)))
  {}

  lemma DifferenceAlgebra(a: seq<int>, b: seq<int>)
    requires A.Sorted(a) && A.Sorted(b)
    ensures A.Contents(A.SymmetricDifference(a, b)) == A.Contents(A.Union(A.Minus(a, b), A.Minus(b, a)))
  {}
}
