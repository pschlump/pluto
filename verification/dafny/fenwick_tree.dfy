// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/fenwick_tree (fenwick_tree/fenwick_tree.go):
// a binary indexed tree over the slots 0..n-1 on a 1-based internal array,
// where tree[k] is the sum of the Lowbit(k) logical values that end at slot
// k-1.  The Go element type is any g_lib.Numeric; this is the int
// specialization.  Every operation keeps Go's loop structure.
//
// Proves:
//   - the representation invariant
//         tree[k] == SumSeq(data, k - Lowbit(k), k)   for 1 <= k <= n
//     is established by both constructors — including the O(n) build loop
//     of NewFenwickTreeFrom (j := i + i&-i) — and preserved by Add and Set;
//   - Add's ascent (k += k&-k) visits exactly the nodes whose range covers
//     the slot, and nothing else needs to change;
//   - Sum's descent (k -= k&-k) is the inclusive prefix sum of slots 0..i,
//     and 0 for any out-of-range i (including -1, the empty prefix);
//   - RangeSum is the exact inclusive range sum and Value the exact slot
//     value; Set leaves exactly slot i changed;
//   - out-of-range arguments report false / 0 and change nothing;
//   - total termination.
//
// Lowbit is defined by recursion (odd -> 1, even -> 2 * Lowbit(k / 2)) so
// that its laws are provable by halving inductions.  (K is never taken mod
// Lowbit(K): those nonlinear facts are neither needed nor cheap.)

include "../specs/common.dfy"

module FenwickModel {
  import opened PlutoSpecs

  // -------------------------------------------------------------------------
  // 1. Lowbit: Go's k & -k, the largest power of two dividing k.
  // -------------------------------------------------------------------------

  // {:opaque}: the proofs below use Lowbit only through its postcondition
  // and the lemmas that reveal its definition, so the solver never
  // unfolds the recursion inside a larger proof.
  function {:opaque} Lowbit(k: int): int
    requires k > 0
    ensures 1 <= Lowbit(k) <= k
    ensures Lowbit(k) == 1 || Lowbit(k) % 2 == 0
  {
    if k % 2 == 1 then 1 else 2 * Lowbit(k / 2)
  }

  lemma LowbitEven(t: int)
    requires t > 0
    ensures Lowbit(2 * t) == 2 * Lowbit(t)
  {
    reveal Lowbit();
  }

  lemma LowbitOdd(t: int)
    requires t >= 0
    ensures Lowbit(2 * t + 1) == 1
  {
    reveal Lowbit();
  }

  // The converse: only an odd value has low bit 1.
  lemma LowbitNotOneIsEven(j: int)
    requires j >= 1 && Lowbit(j) != 1
    ensures j % 2 == 0
  {
    if j % 2 == 1 {
      LowbitOdd((j - 1) / 2);
      assert j == 2 * ((j - 1) / 2) + 1;
    }
  }

  // Lowbit(k) is itself a power of two.
  lemma LowbitIsPow2(k: int)
    requires k > 0
    ensures Lowbit(Lowbit(k)) == Lowbit(k)
    decreases k
  {
    reveal Lowbit();
    if k % 2 == 1 {
      assert Lowbit(k) == 1;
    } else {
      var t := k / 2;
      assert t > 0;
      LowbitIsPow2(t);
      var p := Lowbit(t);
      assert Lowbit(p) == p;
      if p == 1 {
        LowbitEven(1);
      }
    }
  }

  // The ascent of Add: the parent k + Lowbit(k) carries a low bit at least
  // twice k's — so the parent's range starts no later than k's does.
  lemma LowbitParent(k: int)
    requires k > 0
    ensures Lowbit(k + Lowbit(k)) >= 2 * Lowbit(k)
    decreases k
  {
    reveal Lowbit();
    if k % 2 == 1 {
      assert Lowbit(k) == 1;
      assert (k + 1) % 2 == 0;
    } else {
      var t := k / 2;
      assert k == 2 * t && t > 0;
      LowbitEven(t);
      LowbitParent(t);
      assert k + Lowbit(k) == 2 * (t + Lowbit(t));
      assert (t + Lowbit(t)) > 0;
    }
  }

  // Moving up by a power of two x lands on a node with a strictly larger
  // low bit only when x was i's own low bit and the landing node is i's
  // parent.  (This is what keeps the build loop's bookkeeping stable for
  // every node but the one being pushed into.)
  lemma PowOffset(k: int, i: int, x: int)
    requires k > 0 && i > 0 && x > 0 && Lowbit(x) == x
    requires k == i + x && Lowbit(k) > x
    ensures Lowbit(i) == x && k == i + Lowbit(i)
    decreases x
  {
    reveal Lowbit();
    assert Lowbit(k) != 1;
    assert k % 2 == 0;
    if x == 1 {
      assert i == k - 1 && i % 2 == 1;
    } else {
      assert x % 2 == 0;
      var x2 := x / 2;
      var k2 := k / 2;
      var i2 := i / 2;
      assert x == 2 * x2 && k == 2 * k2 && i == 2 * i2;
      LowbitEven(k2);
      assert Lowbit(k) == 2 * Lowbit(k2);
      assert Lowbit(k2) > x2;
      LowbitEven(x2);
      assert Lowbit(x) == 2 * Lowbit(x2);
      PowOffset(k2, i2, x2);
      LowbitEven(i2);
    }
  }

  // -------------------------------------------------------------------------
  // 2. CeilPow2: the smallest power of two >= max(d, 1).
  // -------------------------------------------------------------------------

  function {:opaque} CeilPow2(d: int): int
    ensures 1 <= CeilPow2(d)
    ensures Lowbit(CeilPow2(d)) == CeilPow2(d)
    ensures d <= 1 ==> CeilPow2(d) == 1
  {
    if d <= 1 then
      1
    else
      var half := CeilPow2((d + 1) / 2);
      LowbitEven(half);
      2 * half
  }

  lemma CeilPow2AtLeast(d: int)
    requires d >= 1
    ensures d <= CeilPow2(d)
    decreases d
  {
    reveal CeilPow2();
    if d == 1 {
    } else {
      CeilPow2AtLeast((d + 1) / 2);
      assert (d + 1) / 2 >= 1;
      assert 2 * ((d + 1) / 2) >= d;
    }
  }

  // On a power of two x the ceiling is x itself, and 2 * x just above it.
  lemma CeilPow2Pow2(x: int)
    requires x >= 1 && Lowbit(x) == x
    ensures CeilPow2(x) == x
    ensures CeilPow2(x + 1) == 2 * x
    decreases x
  {
    reveal CeilPow2();
    if x == 1 {
      assert CeilPow2(2) == 2 * CeilPow2(3 / 2);
    } else {
      assert x % 2 == 0;
      var x2 := x / 2;
      assert x == 2 * x2 && x2 >= 1;
      LowbitEven(x2);
      assert Lowbit(x2) == x2;
      CeilPow2Pow2(x2);
      assert (x + 1) / 2 == x2;
      assert (x + 2) / 2 == x2 + 1;
    }
  }

  // Strictly between two powers of two the ceiling does not move.
  lemma CeilPow2Stable(x: int)
    requires x >= 1 && Lowbit(x) != x
    ensures CeilPow2(x) == CeilPow2(x + 1)
    decreases x
  {
    reveal CeilPow2();
    if x == 1 {
      assert Lowbit(1) == 1;
    } else if x % 2 == 1 {
      assert (x + 1) / 2 == (x + 2) / 2;
    } else {
      var x2 := x / 2;
      assert x == 2 * x2 && x2 >= 1;
      LowbitEven(x2);
      assert Lowbit(x2) != x2;
      CeilPow2Stable(x2);
      assert (x + 1) / 2 == x2;
      assert (x + 2) / 2 == x2 + 1;
    }
  }

  // -------------------------------------------------------------------------
  // 3. Range sums over sequences.
  // -------------------------------------------------------------------------

  // Sum of s[lo..hi) (0 when lo == hi).
  function {:opaque} SumSeq(s: seq<int>, lo: int, hi: int): int
    requires 0 <= lo <= hi <= |s|
    decreases hi - lo
  {
    if lo == hi then 0 else s[lo] + SumSeq(s, lo + 1, hi)
  }

  lemma SumSeqSplit(s: seq<int>, lo: int, mid: int, hi: int)
    requires 0 <= lo <= mid <= hi <= |s|
    ensures SumSeq(s, lo, hi) == SumSeq(s, lo, mid) + SumSeq(s, mid, hi)
    decreases hi - lo
  {
    reveal SumSeq();
    if lo == mid {
    } else {
      SumSeqSplit(s, lo + 1, mid, hi);
    }
  }

  lemma SumSeqUpdateInside(s: seq<int>, i: int, x: int, lo: int, hi: int)
    requires 0 <= lo <= i < hi <= |s|
    ensures SumSeq(s[i := x], lo, hi) == SumSeq(s, lo, hi) + x - s[i]
    decreases hi - lo
  {
    reveal SumSeq();
    if lo == i {
      SumSeqUpdateOutside(s, i, x, lo + 1, hi);
      assert s[i := x][i] == x;
    } else {
      SumSeqUpdateInside(s, i, x, lo + 1, hi);
      assert s[i := x][lo] == s[lo];
    }
  }

  lemma SumSeqUpdateOutside(s: seq<int>, i: int, x: int, lo: int, hi: int)
    requires 0 <= i < |s|
    requires 0 <= lo <= hi <= |s|
    requires i < lo || i >= hi
    ensures SumSeq(s[i := x], lo, hi) == SumSeq(s, lo, hi)
    decreases hi - lo
  {
    reveal SumSeq();
    if lo == hi {
    } else {
      SumSeqUpdateOutside(s, i, x, lo + 1, hi);
      assert s[i := x][lo] == s[lo];
    }
  }

  // The two base shapes of a range sum.
  lemma SumSeqEmpty(s: seq<int>, lo: int)
    requires 0 <= lo <= |s|
    ensures SumSeq(s, lo, lo) == 0
  {
    reveal SumSeq();
  }

  lemma SumSeqOne(s: seq<int>, lo: int)
    requires 0 <= lo < |s|
    ensures SumSeq(s, lo, lo + 1) == s[lo]
  {
    reveal SumSeq();
  }

  lemma SumSeqAllZero(s: seq<int>, lo: int, hi: int)
    requires 0 <= lo <= hi <= |s|
    requires forall p :: 0 <= p < |s| ==> s[p] == 0
    ensures SumSeq(s, lo, hi) == 0
    decreases hi - lo
  {
    reveal SumSeq();
    if lo == hi {
    } else {
      SumSeqAllZero(s, lo + 1, hi);
    }
  }

  // -------------------------------------------------------------------------
  // 4. Coverage and the ascent chain.
  // -------------------------------------------------------------------------

  // Node j covers the 1-based position m iff its range [j - Lowbit(j), j)
  // contains m.
  ghost predicate Covers(j: int, m: int)
    requires j >= 1
  {
    j - Lowbit(j) < m <= j
  }

  // The nodes from k up Add's ascent (k += Lowbit(k)), capped at n.
  ghost function ChainSet(k: int, n: int): set<int>
    requires k >= 1
    ensures forall m :: m in ChainSet(k, n) ==> k <= m <= n
    decreases n - k
  {
    if k > n then {} else {k} + ChainSet(k + Lowbit(k), n)
  }

  lemma ChainSetUnfold(k: int, n: int)
    requires k >= 1
    ensures k <= n ==> ChainSet(k, n) == {k} + ChainSet(k + Lowbit(k), n)
    ensures k > n ==> ChainSet(k, n) == {}
  {
  }

  // Doubling a chain from a yields (a subset of) the chain from 2 * a.
  lemma ChainSetDoubling(a: int, m: int, n: int, b: int)
    requires 1 <= a <= m <= n && 2 * m <= n
    requires b in ChainSet(a, m)
    ensures 2 * b in ChainSet(2 * a, n)
    decreases m - a
  {
    ChainSetUnfold(a, m);
    if b == a {
      ChainSetUnfold(2 * a, n);
    } else {
      assert b in ChainSet(a + Lowbit(a), m);
      assert a + Lowbit(a) <= b;
      ChainSetDoubling(a + Lowbit(a), m, n, b);
      ChainSetUnfold(2 * a, n);
      LowbitEven(a);
      assert 2 * a + Lowbit(2 * a) == 2 * (a + Lowbit(a));
    }
  }

  // Every node whose range covers position p is on p's ascent chain.
  lemma CoversInChain(j: int, p: int, n: int)
    requires 1 <= p <= j <= n
    requires Covers(j, p)
    ensures j in ChainSet(p, n)
    decreases j
  {
    ChainSetUnfold(p, n);
    if j == p {
    } else {
      // An odd node covers only itself.
      assert Lowbit(j) == 1 ==> j - 1 < p <= j;
      assert Lowbit(j) != 1;
      LowbitNotOneIsEven(j);
      assert j % 2 == 0;
      var m := j / 2;
      assert j == 2 * m;
      LowbitEven(m);
      if p % 2 == 0 {
        var q := p / 2;
        assert p == 2 * q && q >= 1;
        assert Covers(m, q);
        CoversInChain(m, q, m);
        ChainSetDoubling(q, m, n, m);
      } else {
        var q := (p - 1) / 2;
        assert p == 2 * q + 1;
        LowbitOdd(q);
        assert Covers(m, q + 1);
        if m == q + 1 {
          assert 2 * m == 2 * q + 2;
          assert 2 * q + 2 in ChainSet(2 * q + 2, n);
        } else {
          CoversInChain(m, q + 1, m);
          ChainSetDoubling(q + 1, m, n, m);
          assert 2 * m in ChainSet(2 * q + 2, n);
        }
      }
    }
  }

  // Every node on p's chain is at or above p, covers p, and — past p
  // itself — its range starts no later than p's own range does.
  lemma ChainCovers(k: int, p: int, n: int)
    requires 1 <= p <= n
    requires k in ChainSet(p, n)
    ensures p <= k <= n && Covers(k, p)
    ensures k == p || k - Lowbit(k) <= p - Lowbit(p)
    decreases k - p
  {
    ChainSetUnfold(p, n);
    if k != p {
      var p1 := p + Lowbit(p);
      assert k in ChainSet(p1, n);
      assert p1 <= k;
      LowbitParent(p);
      assert p1 - Lowbit(p1) <= p - Lowbit(p);
      ChainCovers(k, p1, n);
    }
  }

  // Taking one step up from a chain node stays on the chain.
  lemma ChainSetNext(k: int, p: int, n: int)
    requires 1 <= p <= n
    requires k in ChainSet(p, n) && k + Lowbit(k) <= n
    ensures k + Lowbit(k) in ChainSet(p, n)
    decreases k - p
  {
    ChainSetUnfold(p, n);
    if k == p {
    } else {
      var p1 := p + Lowbit(p);
      assert k in ChainSet(p1, n);
      assert p1 <= k;
      ChainSetNext(k, p1, n);
    }
  }

  // -------------------------------------------------------------------------
  // 5. The O(n) build loop's bookkeeping.
  // -------------------------------------------------------------------------

  // At the top of iteration i of NewFenwickTreeFrom's loop (iterations
  // 1..i-1 done), node k holds its own slot plus everything its children
  // c <= i-1 have pushed into it; the children that have not pushed yet
  // (those with c > i-1) cover exactly the low BuildW(k, i) slots of k's
  // range [k - Lowbit(k), k).
  function {:opaque} BuildW(k: int, i: int): int
    requires k >= 1
    ensures 1 <= BuildW(k, i) <= Lowbit(k)
  {
    var c := CeilPow2(if k - i + 1 <= 1 then 1 else k - i + 1);
    if c <= Lowbit(k) then c else Lowbit(k)
  }

  // One iteration of the O(n) build: node i is complete, so pushing its
  // sum into its parent moves the pushed part of the parent's range up to
  // i; every other pending node keeps its bookkeeping, and the next node
  // is complete at the top of its own iteration.
  lemma {:vcs_split_on_every_assert} BuildStep(d: seq<int>, t0: seq<int>, t1: seq<int>, i: int)
    requires |d| >= 1 && 1 <= i <= |d|
    requires |t0| == |d| + 1
    requires forall k :: 1 <= k <= |d| && k <= i ==> t0[k] == SumSeq(d, k - Lowbit(k), k)
    requires forall k :: i < k <= |d| ==>
            t0[k] == d[k - 1] + SumSeq(d, k - Lowbit(k), k - BuildW(k, i))
    requires i + Lowbit(i) <= |d| ==> t1 == t0[i + Lowbit(i) := t0[i + Lowbit(i)] + t0[i]]
    requires i + Lowbit(i) > |d| ==> t1 == t0
    ensures forall k :: 1 <= k <= |d| && k <= i + 1 ==> t1[k] == SumSeq(d, k - Lowbit(k), k)
    ensures forall k :: i + 1 < k <= |d| ==>
            t1[k] == d[k - 1] + SumSeq(d, k - Lowbit(k), k - BuildW(k, i + 1))
  {
    var n := |d|;
    var li := Lowbit(i);
    var j := i + li;
    forall k | i + 1 < k <= n && k != j
      ensures t1[k] == d[k - 1] + SumSeq(d, k - Lowbit(k), k - BuildW(k, i + 1))
    {
      BuildWStable(k, i);
    }
    if j <= n {
      BuildWParent(i);
      SumSeqSplit(d, j - Lowbit(j), i - li, i);
      assert t1[j] == d[j - 1] + SumSeq(d, j - Lowbit(j), j - BuildW(j, i + 1));
      if j == i + 1 {
        // The push target is the next node itself: it is then complete.
        assert li == 1;
        SumSeqSplit(d, j - Lowbit(j), j - 2, j - 1);
        SumSeqSplit(d, j - Lowbit(j), j - 1, j);
        SumSeqOne(d, j - 1);
        assert t1[j] == SumSeq(d, j - Lowbit(j), j);
      }
    }
    if i + 1 <= n && i + 1 != j {
      // Nothing was pushed into the next node.  Then i's low bit is not 1,
      // so i is even and the next node is odd: its low bit is 1 and
      // nothing at all has been pushed into it — it holds just its own
      // slot, which is its complete sum.
      LowbitNotOneIsEven(i);
      LowbitOdd(i / 2);
      BuildWNext(i);
      SumSeqEmpty(d, i);
      SumSeqOne(d, i);
      SumSeqSplit(d, i, i, i + 1);
      assert t1[i + 1] == SumSeq(d, i + 1 - Lowbit(i + 1), i + 1);
    }
  }

  // The build loop's bookkeeping, one fact per lemma.
  lemma BuildWStart(k: int)
    requires k >= 1
    ensures BuildW(k, 1) == Lowbit(k)
  {
    reveal BuildW();
    CeilPow2AtLeast(k);
    LowbitIsPow2(k);
  }

  lemma BuildWDone(k: int, i: int)
    requires k >= 1 && k <= i
    ensures BuildW(k, i) == 1
  {
    reveal BuildW();
  }

  // A node whose own low bit is 1 has nothing left to push when its
  // predecessor's iteration runs.
  lemma BuildWNext(i: int)
    requires i >= 1 && Lowbit(i + 1) == 1
    ensures BuildW(i + 1, i) == 1
  {
    reveal BuildW();
  }

  lemma BuildWEnd(k: int, n: int)
    requires k >= 1 && k <= n
    ensures BuildW(k, n + 1) == 1
  {
    reveal BuildW();
  }

  // At the parent of i (i + Lowbit(i)) the unpushed width is 2 * Lowbit(i)
  // before i's push and Lowbit(i) after it; i's push therefore completes
  // the parent's range from its start up to i.
  lemma BuildWParent(i: int)
    requires i >= 1
    ensures BuildW(i + Lowbit(i), i) == 2 * Lowbit(i)
    ensures BuildW(i + Lowbit(i), i + 1) == Lowbit(i)
    ensures i + Lowbit(i) - 2 * Lowbit(i) == i - Lowbit(i) && i + Lowbit(i) - Lowbit(i) == i
    ensures i + Lowbit(i) - Lowbit(i + Lowbit(i)) <= i - Lowbit(i)
  {
    reveal BuildW();
    LowbitIsPow2(i);
    LowbitParent(i);
    CeilPow2Pow2(Lowbit(i));
  }

  // For every other node the unpushed width is the same at i + 1 as at i.
  // (The width only changes when k - i is a power of two; if it is at
  // most Lowbit(k) then k covers i, and a covering node off i's ascent is
  // impossible.)
  lemma BuildWStable(k: int, i: int)
    requires k >= 1 && i >= 1
    requires k <= i || k != i + Lowbit(i)
    ensures BuildW(k, i) == BuildW(k, i + 1)
  {
    reveal BuildW();
    if k <= i {
    } else {
      var x := k - i;
      assert x >= 1;
      if Lowbit(x) != x {
        CeilPow2Stable(x);
      } else if Lowbit(k) == x || Lowbit(k) < x {
        CeilPow2Pow2(x);
      } else {
        PowOffset(k, i, x);
        assert false;
      }
    }
  }

  // The binary indexed tree.  tree is the real 1-based array (tree[0] is
  // unused, as in Go); data is the logical slot array the operations are
  // specified against — the reference state, which Go does not store.
  class Fenwick {
    var tree: seq<int>
    ghost var data: seq<int>

    // Every node holds the sum of its range.
    ghost predicate Valid() reads this {
      |data| >= 1 && |tree| == |data| + 1 && tree[0] == 0 &&
      (forall k :: 1 <= k <= |data| ==> tree[k] == SumSeq(data, k - Lowbit(k), k))
    }

    function Len(): int reads this {
      |tree| - 1
    }

    function IsEmpty(): bool reads this {
      |tree| <= 1
    }

    // NewFenwickTree: size slots, all zero.  (Go panics when size < 1.)
    constructor (size: int)
      requires size >= 1
      ensures Valid() && Len() == size
      ensures forall i :: 0 <= i < size ==> data[i] == 0
    {
      data := seq(size, i => 0);
      tree := seq(size + 1, i => 0);
      new;
      forall k | 1 <= k <= size
        ensures tree[k] == SumSeq(data, k - Lowbit(k), k)
      {
        SumSeqAllZero(data, k - Lowbit(k), k);
      }
    }

    // NewFenwickTreeFrom: the O(n) build.  (Go panics on an empty slice.)
    //
    // At the top of iteration i every node up to i is complete and each
    // later node k holds its own slot plus what its children below i have
    // pushed into it — the children that have not pushed yet cover the
    // low BuildW(k, i) slots of k's range.  Iteration i pushes node i's
    // complete sum into its parent, which moves exactly the pushed part of
    // the parent's range up to i.
    constructor {:vcs_split_on_every_assert} From(d: seq<int>)
      requires |d| >= 1
      ensures Valid() && data == d
      ensures |tree| == |d| + 1 && tree[0] == 0
    {
      data := d;
      var n := |d|;
      var t := seq(n + 1, i => if 1 <= i <= n then d[i - 1] else 0);
      var i := 1;
      // Initially every node holds just its own slot, which already makes
      // the first node complete.
      forall k | 1 <= k <= n
        ensures t[k] == d[k - 1] + SumSeq(d, k - Lowbit(k), k - BuildW(k, 1))
        ensures k == 1 ==> t[k] == SumSeq(d, k - Lowbit(k), k)
      {
        BuildWStart(k);
        SumSeqEmpty(d, k - Lowbit(k));
        LowbitOdd(0);
        SumSeqOne(d, 0);
        SumSeqEmpty(d, 1);
      }
      while i <= n
        invariant 1 <= i <= n + 1
        invariant |t| == n + 1 && t[0] == 0
        invariant forall k :: 1 <= k <= n && k <= i ==> t[k] == SumSeq(d, k - Lowbit(k), k)
        invariant forall k :: i < k <= n ==>
                t[k] == d[k - 1] + SumSeq(d, k - Lowbit(k), k - BuildW(k, i))
        decreases n + 1 - i
      {
        var j := i + Lowbit(i);
        if j <= n {
          var t1 := t[j := t[j] + t[i]];
          BuildStep(d, t, t1, i);
          t := t1;
        } else {
          BuildStep(d, t, t, i);
        }
        i := i + 1;
      }
      tree := t;
      new;
    }

    // Add adds delta to slot i; out of range it reports false and changes
    // nothing.
    //
    // The ascent visits exactly the nodes whose range covers position
    // i + 1 (CoversInChain), so before the loop every node off the chain
    // is already correct for the new data, and the loop converts the
    // chain's nodes one at a time, from the bottom up.
    method {:vcs_split_on_every_assert} Add(i: int, delta: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures ok <==> 0 <= i < |old(data)|
      ensures !ok ==> data == old(data) && tree == old(tree)
      ensures ok ==>
              |data| == |old(data)| && tree[0] == old(tree[0]) &&
              data[i] == old(data[i]) + delta &&
              (forall j :: 0 <= j < |data| && j != i ==> data[j] == old(data[j]))
    {
      ok := 0 <= i < |tree| - 1;
      if ok {
        var d0 := data;
        data := data[i := data[i] + delta];
        var n := |tree| - 1;
        var p := i + 1;
        var k := p;
        // The nodes off p's ascent chain do not cover position p, so their
        // range sums did not move with the data: they are already correct.
        forall j | 1 <= j <= n && j !in ChainSet(k, n)
          ensures tree[j] == SumSeq(data, j - Lowbit(j), j)
        {
          assert !Covers(j, p) by {
            if Covers(j, p) {
              CoversInChain(j, p, n);
            }
          }
          SumSeqUpdateOutside(d0, i, d0[i] + delta, j - Lowbit(j), j);
        }
        while k <= n
          invariant p <= k
          invariant |d0| == n && |tree| == n + 1 && tree[0] == 0
          invariant data == d0[i := d0[i] + delta]
          invariant k <= n ==> k in ChainSet(p, n)
          invariant forall j :: 1 <= j <= n && j !in ChainSet(k, n) ==>
                  tree[j] == SumSeq(data, j - Lowbit(j), j)
          invariant forall j :: j in ChainSet(k, n) ==> tree[j] == SumSeq(d0, j - Lowbit(j), j)
          decreases n + 1 - k
        {
          // k covers p and is untouched so far, so its range sum is the old
          // one; adding delta makes it the new one.
          ChainSetUnfold(k, n);
          ChainCovers(k, p, n);
          SumSeqUpdateInside(d0, i, d0[i] + delta, k - Lowbit(k), k);
          tree := tree[k := tree[k] + delta];
          assert tree[k] == SumSeq(data, k - Lowbit(k), k);
          forall j | 1 <= j <= n && j !in ChainSet(k + Lowbit(k), n)
            ensures tree[j] == SumSeq(data, j - Lowbit(j), j)
          {
            if j == k {
              assert tree[k] == SumSeq(data, k - Lowbit(k), k);
            } else {
              assert j !in ChainSet(k, n) by {
                ChainSetUnfold(k, n);
              }
            }
          }
          forall j | j in ChainSet(k + Lowbit(k), n)
            ensures tree[j] == SumSeq(d0, j - Lowbit(j), j)
          {
            assert j in ChainSet(k, n) by {
              ChainSetUnfold(k, n);
            }
          }
          if k + Lowbit(k) <= n {
            ChainSetNext(k, p, n);
          }
          k := k + Lowbit(k);
        }
        ChainSetUnfold(k, n);
      }
    }

    // Sum: the inclusive prefix sum of slots 0..i; 0 for any out-of-range
    // i, including -1 (the empty prefix).
    method Sum(i: int) returns (rv: int)
      requires Valid()
      ensures 0 <= i < |data| ==> rv == SumSeq(data, 0, i + 1)
      ensures !(0 <= i < |data|) ==> rv == 0
    {
      rv := 0;
      if 0 <= i < |tree| - 1 {
        SumSeqEmpty(data, i + 1);
        var k := i + 1;
        while k > 0
          invariant 0 <= k <= i + 1
          invariant rv == SumSeq(data, k, i + 1)
          decreases k
        {
          SumSeqSplit(data, k - Lowbit(k), k, i + 1);
          rv := rv + tree[k];
          k := k - Lowbit(k);
        }
      }
    }

    // RangeSum: the inclusive sum over lo..hi; ok is false — and the sum
    // 0 — for an invalid range.
    method RangeSum(lo: int, hi: int) returns (rv: int, ok: bool)
      requires Valid()
      ensures ok <==> 0 <= lo <= hi < |data|
      ensures ok ==> rv == SumSeq(data, lo, hi + 1)
      ensures !ok ==> rv == 0
    {
      ok := 0 <= lo && lo <= hi && hi < |tree| - 1;
      if ok {
        var sh := Sum(hi);
        var sl := Sum(lo - 1);
        rv := sh - sl;
        if lo == 0 {
          SumSeqEmpty(data, 0);
        }
        SumSeqSplit(data, 0, lo, hi + 1);
      } else {
        rv := 0;
      }
    }

    // Value: the value at slot i, as the difference of two prefix sums.
    method Value(i: int) returns (rv: int, ok: bool)
      requires Valid()
      ensures ok <==> 0 <= i < |data|
      ensures ok ==> rv == data[i]
      ensures !ok ==> rv == 0
    {
      ok := 0 <= i < |tree| - 1;
      if ok {
        var a := Sum(i);
        var b := Sum(i - 1);
        rv := a - b;
        if i == 0 {
          SumSeqEmpty(data, 0);
        }
        SumSeqOne(data, i);
        SumSeqSplit(data, 0, i, i + 1);
      } else {
        rv := 0;
      }
    }

    // Set assigns v to slot i by adding the difference from its current
    // value; out of range it reports false and changes nothing.
    method Set(i: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures ok <==> 0 <= i < |old(data)|
      ensures !ok ==> data == old(data) && tree == old(tree)
      ensures ok ==>
              |data| == |old(data)| && data[i] == v &&
              (forall j :: 0 <= j < |data| && j != i ==> data[j] == old(data[j]))
    {
      ok := false;
      var cur, ok0 := Value(i);
      if ok0 {
        var ok1 := Add(i, v - cur);
        ok := ok1;
      }
    }
  }
}
