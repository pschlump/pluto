// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/sparse_vector (sparse_vector/
// sparse_vector.go): a d-dimensional vector that stores only its nonzero
// entries, keyed by dimension index in a hash map.  The Go element type is
// any g_lib.Numeric; this is the int specialization.
//
// Go's range over a map visits the stored entries in an unspecified order.
// Dafny's sets cannot be walked in compiled code, so each loop here
// enumerates the slots 0..d-1 and acts on the stored ones: the same
// entries, each exactly once, in a fixed order.  The sums are therefore
// stated over the slot range.
//
// Proves:
//   - the representation invariant (the canonical form): every stored
//     entry is an in-range, nonzero value — zeros are deleted, never
//     stored — established by the constructor and preserved by Put, Scale,
//     Plus and Axpy;
//   - Put stores or removes exactly slot i (and reports false, changing
//     nothing, out of range); Get's ok is exactly "slot i is nonzero";
//   - Dot is the inner product with the dense operand; DotSparse the
//     inner product of the two vectors, whichever operand is iterated;
//   - Scale yields alpha·v pointwise (and the zero vector for alpha == 0);
//     Plus yields v + y pointwise;
//   - Axpy yields v + alpha·x pointwise, in place — including the
//     self-alias x == v, where the loop keys on the entries stored before
//     it started and only ever writes the slot it is visiting, so every
//     stored entry is read before it is overwritten;
//   - Clone copies; Dense materializes the full vector;
//   - total termination.

include "../specs/common.dfy"

module SparseVectorModel {
  import opened PlutoSpecs

  // Go's store: a zero value is deleted from the map, never stored.
  function Store(st: map<int, int>, i: int, value: int): map<int, int> {
    if value == 0 then st - {i} else st[i := value]
  }

  // The full vector: the stored entry, or zero.
  function At(st: map<int, int>, i: int): int {
    if i in st then st[i] else 0
  }

  // The canonical form: every stored entry is an in-range nonzero value.
  ghost predicate Canonical(st: map<int, int>, d: int) {
    forall i :: i in st ==> 0 <= i < d && st[i] != 0
  }

  // Store touches slot i only.
  lemma StoreAt(st: map<int, int>, i: int, w: int)
    ensures forall j :: At(Store(st, i, w), j) == (if j == i then w else At(st, j))
  {
  }

  lemma StoreOtherKeys(st: map<int, int>, i: int, w: int, x: int)
    requires x != i
    ensures x in Store(st, i, w) <==> x in st
  {
  }

  // Store keeps the canonical form, provided a nonzero value goes to an
  // in-range slot.
  lemma StoreCanonical(st: map<int, int>, d: int, i: int, w: int)
    requires Canonical(st, d)
    requires w == 0 || 0 <= i < d
    ensures Canonical(Store(st, i, w), d)
  {
    if w == 0 {
      assert Store(st, i, w) == st - {i};
      assert forall j | j in st - {i} :: j in st && j != i;
      assert forall j | j in st - {i} :: 0 <= j < d && (st - {i})[j] != 0;
    } else {
      assert Store(st, i, w) == st[i := w];
      assert forall j | j in st[i := w] :: j == i || j in st;
      assert forall j {:trigger st[i := w][j]} | j in st[i := w] :: 0 <= j < d && st[i := w][j] != 0;
    }
  }

  // -------------------------------------------------------------------------
  // Sums over a slot range
  // -------------------------------------------------------------------------

  // Slot i's contribution to the inner product with the dense operand y.
  function DotAt(st: map<int, int>, y: seq<int>, i: int): int {
    if 0 <= i < |y| then At(st, i) * y[i] else 0
  }

  // Slot i's contribution to the inner product of two stored vectors.
  function BothAt(a: map<int, int>, b: map<int, int>, i: int): int {
    At(a, i) * At(b, i)
  }

  // Slot i of alpha·st.
  function ScaledAt(st: map<int, int>, alpha: int, i: int): int {
    alpha * At(st, i)
  }

  // The inner product of st with y over the slots below k.
  ghost function {:opaque} DotSum(st: map<int, int>, y: seq<int>, k: int): int
    decreases k
  {
    if k <= 0 then 0 else DotSum(st, y, k - 1) + DotAt(st, y, k - 1)
  }

  // Extending the range by one slot adds that slot's term.
  lemma DotSumEmpty(st: map<int, int>, y: seq<int>)
    ensures DotSum(st, y, 0) == 0
  {
    reveal DotSum();
  }

  lemma DotSumStep(st: map<int, int>, y: seq<int>, k: int)
    requires 0 <= k
    ensures DotSum(st, y, k + 1) == DotSum(st, y, k) + DotAt(st, y, k)
  {
    reveal DotSum();
  }

  // The inner product of two stored vectors over the slots below k.
  ghost function {:opaque} BothSum(a: map<int, int>, b: map<int, int>, k: int): int
    decreases k
  {
    if k <= 0 then 0 else BothSum(a, b, k - 1) + BothAt(a, b, k - 1)
  }

  // Extending the range by one slot adds that slot's term.
  lemma BothSumEmpty(a: map<int, int>, b: map<int, int>)
    ensures BothSum(a, b, 0) == 0
  {
    reveal BothSum();
  }

  lemma BothSumStep(a: map<int, int>, b: map<int, int>, k: int)
    requires 0 <= k
    ensures BothSum(a, b, k + 1) == BothSum(a, b, k) + BothAt(a, b, k)
  {
    reveal BothSum();
  }

  // The inner product does not depend on the order of the operands.
  lemma BothSumSwap(a: map<int, int>, b: map<int, int>, k: int)
    ensures BothSum(a, b, k) == BothSum(b, a, k)
    decreases k
  {
    reveal BothSum();
    if k > 0 {
      BothSumSwap(a, b, k - 1);
    }
  }

  // -------------------------------------------------------------------------
  // The vector
  // -------------------------------------------------------------------------

  class Vec {
    var d: int
    var st: map<int, int>

    ghost predicate Inv() reads this {
      d >= 1 && Canonical(st, d)
    }

    // NewSparseVector: the zero vector.  (Go panics if dim < 1.)
    constructor (dim: int)
      requires dim >= 1
      ensures Inv() && d == dim && st == map[]
    {
      d := dim;
      st := map[];
    }

    // Put assigns value to slot i; zero removes the entry.  Out of range
    // it reports false and changes nothing.
    method Put(i: int, value: int) returns (ok: bool)
      requires Inv()
      modifies this
      ensures Inv() && d == old(d)
      ensures ok <==> 0 <= i < d
      ensures ok ==> st == Store(old(st), i, value)
      ensures !ok ==> st == old(st)
    {
      ok := 0 <= i < d;
      if ok {
        StoreCanonical(st, d, i, value);
        st := Store(st, i, value);
      }
    }

    // Get: the entry at slot i; ok is exactly "slot i is nonzero".
    method Get(i: int) returns (rv: int, ok: bool)
      requires Inv()
      ensures ok <==> 0 <= i < d && i in st
      ensures ok ==> rv == st[i]
      ensures !ok ==> rv == 0
    {
      ok := 0 <= i < d && i in st;
      rv := if ok then st[i] else 0;
    }

    function Dimension(): int reads this {
      d
    }

    // NNz: the number of stored entries.
    function NNz(): int reads this {
      |st|
    }

    // Dot: the inner product with the dense operand y, over the stored
    // entries.  (Go panics when len(y) != d.)
    method Dot(y: seq<int>) returns (sum: int)
      requires Inv() && |y| == d
      ensures sum == DotSum(st, y, d)
    {
      var stm := st;
      sum := 0;
      DotSumEmpty(stm, y);
      var k := 0;
      while k < d
        invariant 0 <= k <= d
        invariant stm == st
        invariant sum == DotSum(stm, y, k)
        decreases d - k
      {
        DotSumStep(stm, y, k);
        if k in stm {
          sum := sum + stm[k] * y[k];
        }
        k := k + 1;
      }
    }

    // DotSparse: the inner product with y, iterating the sparser operand
    // and probing the denser one.  (Go panics when the dimensions differ.)
    method DotSparse(y: Vec) returns (sum: int)
      requires Inv() && y.Inv() && y.d == d
      ensures sum == BothSum(st, y.st, d)
      ensures d == old(d) && st == old(st) && y.d == old(y.d) && y.st == old(y.st)
    {
      var stm := st;
      var yst := y.st;
      var small := stm;
      var big := yst;
      if |small| > |big| {
        small, big := big, small;
      }
      sum := 0;
      BothSumEmpty(small, big);
      var k := 0;
      while k < d
        invariant 0 <= k <= d
        invariant stm == st && yst == y.st
        invariant (small == stm && big == yst) || (small == yst && big == stm)
        invariant sum == BothSum(small, big, k)
        decreases d - k
      {
        BothSumStep(small, big, k);
        if k in small && k in big {
          sum := sum + small[k] * big[k];
        }
        k := k + 1;
      }
      if small != stm {
        BothSumSwap(small, big, d);
      }
    }

    // Scale: alpha·v as a new vector; zero products are not stored, so
    // scaling by zero gives the zero vector.
    method {:vcs_split_on_every_assert} Scale(alpha: int) returns (r: Vec)
      requires Inv()
      ensures r.Inv() && r.d == d
      ensures st == old(st) && d == old(d)
      ensures forall i :: At(r.st, i) == ScaledAt(old(st), alpha, i)
    {
      r := new Vec(d);
      var k := 0;
      while k < d
        invariant 0 <= k <= d
        invariant st == old(st) && d == old(d)
        invariant r.d == d && r.Inv()
        invariant forall i :: At(r.st, i) == (if i < k then ScaledAt(st, alpha, i) else 0)
        decreases d - k
      {
        if k in st {
          var p := alpha * st[k];
          if p != 0 {
            var ns := r.st[k := p];
            forall i
              ensures At(ns, i) == (if i < k + 1 then ScaledAt(st, alpha, i) else 0)
            {
              if i != k {
                assert At(ns, i) == At(r.st, i);
              }
            }
            r.st := ns;
            forall i | i in r.st
              ensures 0 <= i < d && r.st[i] != 0
            {
            }
          } else {
            forall i
              ensures At(r.st, i) == (if i < k + 1 then ScaledAt(st, alpha, i) else 0)
            {
              if i == k {
                assert At(r.st, k) == 0 && At(st, k) * alpha == 0;
              }
            }
          }
        } else {
          forall i
            ensures At(r.st, i) == (if i < k + 1 then ScaledAt(st, alpha, i) else 0)
          {
            if i == k {
              assert At(r.st, k) == 0 && At(st, k) == 0;
            }
          }
        }
        k := k + 1;
      }
      forall i
        ensures At(r.st, i) == ScaledAt(old(st), alpha, i)
      {
      }
    }

    // Plus: v + y as a new vector, neither operand changed.
    method Plus(y: Vec) returns (r: Vec)
      requires Inv() && y.Inv() && y.d == d
      ensures r.Inv() && r.d == d
      ensures forall i :: At(r.st, i) == At(old(st), i) + At(old(y.st), i)
      ensures st == old(st) && d == old(d) && y.d == old(y.d) && y.st == old(y.st)
    {
      r := new Vec(d);
      r.st := st;
      var yst := y.st;
      var k := 0;
      while k < d
        invariant 0 <= k <= d
        invariant st == old(st) && d == old(d)
        invariant r.d == d && r.Inv()
        invariant yst == y.st
        invariant forall i :: At(r.st, i) == (if i < k then At(st, i) + At(yst, i) else At(st, i))
        decreases d - k
      {
        if k in yst {
          var nw := At(r.st, k) + yst[k];
          StoreCanonical(r.st, d, k, nw);
          var nm := Store(r.st, k, nw);
          forall i
            ensures At(nm, i) == (if i < k + 1 then At(st, i) + At(yst, i) else At(st, i))
          {
            assert nm == Store(r.st, k, nw);
            StoreAt(r.st, k, nw);
            if i != k {
              assert At(nm, i) == At(r.st, i);
            }
          }
          r.st := nm;
        }
        k := k + 1;
      }
      forall i
        ensures At(r.st, i) == At(old(st), i) + At(old(y.st), i)
      {
      }
    }

    // Axpy: v <- v + alpha·x, in place.  x may be v itself.
    method Axpy(alpha: int, x: Vec)
      requires Inv() && x.Inv() && x.d == d
      modifies this
      ensures Inv() && d == old(d) && x.d == old(x.d)
      ensures x != this ==> x.st == old(x.st)
      ensures forall i :: At(st, i) == At(old(st), i) + alpha * At(old(x.st), i)
    {
      var st0 := st;
      var xst0 := x.st;
      var k := 0;
      while k < d
        invariant 0 <= k <= d
        invariant d == old(d) && x.d == old(x.d) && Inv()
        invariant st0 == old(st) && xst0 == old(x.st)
        invariant forall i :: 0 <= i < k ==> At(st, i) == At(st0, i) + alpha * At(xst0, i)
        invariant forall i :: k <= i ==> At(st, i) == At(st0, i)
        invariant x != this ==> x.st == xst0
        decreases d - k
      {
        if k in xst0 {
          var cur := At(st, k);
          var xi := At(x.st, k);
          var nw := cur + alpha * xi;
          StoreCanonical(st, d, k, nw);
          var nm := Store(st, k, nw);
          forall i
            ensures 0 <= i < k + 1 ==> At(nm, i) == At(st0, i) + alpha * At(xst0, i)
            ensures k + 1 <= i ==> At(nm, i) == At(st0, i)
          {
            assert nm == Store(st, k, nw);
            StoreAt(st, k, nw);
            if i != k {
              assert At(nm, i) == At(st, i);
            }
          }
          st := nm;
        }
        k := k + 1;
      }
      forall i
        ensures At(st, i) == At(st0, i) + alpha * At(xst0, i)
      {
        if i in xst0 {
        } else {
          assert At(xst0, i) == 0;
        }
      }
    }

    // Clone: an independent copy.
    method Clone() returns (r: Vec)
      requires Inv()
      ensures r.Inv() && r.d == d && r.st == st
      ensures st == old(st) && d == old(d)
    {
      r := new Vec(d);
      r.st := st;
    }

    // Dense: the full vector.
    method Dense() returns (y: seq<int>)
      requires Inv()
      ensures |y| == d && forall i :: 0 <= i < d ==> y[i] == At(st, i)
    {
      y := seq(d, i => 0);
      var k := 0;
      while k < d
        invariant 0 <= k <= d
        invariant |y| == d
        invariant forall i :: 0 <= i < d ==> y[i] == (if i < k then At(st, i) else 0)
        decreases d - k
      {
        y := y[k := At(st, k)];
        k := k + 1;
      }
    }
  }
}
