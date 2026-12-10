// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/segment_tree (segment_tree/segment_tree.go):
// the array-backed iterative segment tree of Sedgwick & Wayne's "Beyond"
// section — a `tree` of length 2*size over the SMALLEST power of two `size`
// that is >= n, identity-padded leaves, an inclusive two-accumulator
// Query, and a leaf-set-then-climb point Update.  The combine operation and
// its identity are ABSTRACT (`combine` / `identity`): the numeric constructor
// instantiates them with `+` / 0 and `From` (Go `NewSegmentTreeFunc`) takes
// any associative operation with a two-sided identity (min/max/gcd/...).
//
// Proves:
//   - Valid(): the representation invariant `tree[k] == combine(tree[2k],
//     tree[2k+1])` for every internal node, data leaves `tree[size+i] == a[i]`,
//     identity padding leaves, and `size` the smallest power of two >= n;
//   - both constructors build the Go bottom-up loop and ensure Valid() with
//     `n == |data|` and `a == data`;
//   - the key "node = right fold of its covered leaf range" theorem
//     `tree[k] == RF(leaf, Lo(k), Hi(k))` for every node 1 <= k < 2*size;
//   - Query (Go's ITERATIVE `for l, r := lo+size, hi+size; l <= r; l, r = l/2, r/2`
//     loop with the `l%2 == 1` / `r%2 == 0` steps) returns exactly the right
//     fold `RF(a, lo, hi+1)` for every valid inclusive range, and reports
//     ok == false without touching the state otherwise;
//   - Update (Go's leaf-set-then-climb loop) yields exactly
//     `a == old(a)[i := v]` and restores the representation invariant;
//     out of range it changes nothing;
//   - Value reads the leaf `tree[size+i]` and returns `a[i]`;
//   - bounds safety and total termination of every loop.

include "../specs/common.dfy"

module SegmentTreeModel {
  import opened PlutoSpecs

  // -------------------------------------------------------------------------
  // 0. Folds over an abstract associative operation
  // -------------------------------------------------------------------------

  // The combine operation under verification: associative with `id` as a
  // two-sided identity.  This is the documented contract of Go
  // NewSegmentTreeFunc ("combine must be associative and must have identity
  // as its identity element") and the only assumption of this model.
  ghost predicate IsMonoid(f: (int, int) -> int, id: int) {
    (forall x, y, z :: f(f(x, y), z) == f(x, f(y, z))) &&
    (forall x :: f(id, x) == x && f(x, id) == x)
  }

  // Right fold of x[lo..hi): RF(x, k, k) == id, RF(x, lo, hi) == f(x[lo], RF(x, lo+1, hi)).
  // Total: an empty or out-of-bounds range folds to id (all lemmas still
  // require a genuine range 0 <= lo <= hi <= |x|).
  // The folds are {:opaque}: the tree's proofs use them only through the
  // lemmas below, and each lemma reveals just the definition it needs.
  ghost function {:opaque} RF(f: (int, int) -> int, id: int, x: seq<int>, lo: int, hi: int): int
    decreases (if 0 <= lo < hi <= |x| then hi - lo else 0)
  {
    if lo < 0 || lo >= hi || hi > |x| then id else f(x[lo], RF(f, id, x, lo + 1, hi))
  }

  // Left fold of x[lo..hi): LF(x, lo, lo) == id, LF(x, lo, hi) == f(LF(x, lo, hi-1), x[hi-1]).
  ghost function {:opaque} LF(f: (int, int) -> int, id: int, x: seq<int>, lo: int, hi: int): int
    decreases (if 0 <= lo < hi <= |x| then hi - lo else 0)
  {
    if lo < 0 || lo >= hi || hi > |x| then id else f(LF(f, id, x, lo, hi - 1), x[hi - 1])
  }

  // A left fold absorbs one more element appended on the right.
  lemma LFAppend(f: (int, int) -> int, id: int, x: seq<int>, lo: int, hi: int)
    requires 0 <= lo <= hi < |x|
    ensures LF(f, id, x, lo, hi + 1) == f(LF(f, id, x, lo, hi), x[hi])
  {
    reveal LF();
    assert LF(f, id, x, lo, hi + 1) == f(LF(f, id, x, lo, hi), x[hi]);
  }

  // A right fold absorbs one more element prepended on the left.
  lemma RFUnshift(f: (int, int) -> int, id: int, x: seq<int>, lo: int, hi: int)
    requires 0 < lo <= hi <= |x|
    ensures RF(f, id, x, lo - 1, hi) == f(x[lo - 1], RF(f, id, x, lo, hi))
  {
    reveal RF();
    assert RF(f, id, x, lo - 1, hi) == f(x[lo - 1], RF(f, id, x, lo, hi));
  }

  // The split lemma: a right fold over [lo, hi) factors at any mid.
  lemma RFSplit(f: (int, int) -> int, id: int, x: seq<int>, lo: int, mid: int, hi: int)
    requires IsMonoid(f, id)
    requires 0 <= lo <= mid <= hi <= |x|
    ensures RF(f, id, x, lo, hi) == f(RF(f, id, x, lo, mid), RF(f, id, x, mid, hi))
    decreases hi - lo
  {
    reveal RF();
    if hi == lo {
      assert RF(f, id, x, lo, hi) == id;
      assert RF(f, id, x, lo, mid) == id && RF(f, id, x, mid, hi) == id;
    } else if mid == lo {
      assert RF(f, id, x, lo, lo) == id;
      assert RF(f, id, x, lo, hi) == f(x[lo], RF(f, id, x, lo + 1, hi));
      assert RF(f, id, x, mid, hi) == RF(f, id, x, lo, hi);
      assert f(id, RF(f, id, x, lo, hi)) == RF(f, id, x, lo, hi);
    } else {
      var r := RF(f, id, x, lo, hi);
      var t := RF(f, id, x, lo + 1, hi);
      var u := RF(f, id, x, lo + 1, mid);
      var v := RF(f, id, x, mid, hi);
      assert r == f(x[lo], t);
      RFSplit(f, id, x, lo + 1, mid, hi);
      assert t == f(u, v);
      assert RF(f, id, x, lo, mid) == f(x[lo], u);
      calc {
        r;
        f(x[lo], t);
        f(x[lo], f(u, v));
        f(f(x[lo], u), v);
        f(RF(f, id, x, lo, mid), v);
      }
    }
  }

  // Right fold equals left fold for an associative operation with identity.
  lemma {:vcs_split_on_every_assert} RFEqualsLF(f: (int, int) -> int, id: int, x: seq<int>, lo: int, hi: int)
    requires IsMonoid(f, id)
    requires 0 <= lo <= hi <= |x|
    ensures RF(f, id, x, lo, hi) == LF(f, id, x, lo, hi)
    decreases hi - lo
  {
    reveal RF();
    reveal LF();
    if hi > lo {
      RFEqualsLF(f, id, x, lo, hi - 1);
      RFSplit(f, id, x, lo, hi - 1, hi);
      RFSingle(f, id, x, hi - 1);
      assert RF(f, id, x, lo, hi) == f(RF(f, id, x, lo, hi - 1), x[hi - 1]);
      assert LF(f, id, x, lo, hi) == f(LF(f, id, x, lo, hi - 1), x[hi - 1]);
    }
  }

  // RF of a single-element range is that element (identity on the right).
  lemma RFSingle(f: (int, int) -> int, id: int, x: seq<int>, i: int)
    requires IsMonoid(f, id)
    requires 0 <= i < |x|
    ensures RF(f, id, x, i, i + 1) == x[i]
  {
    reveal RF();
    assert RF(f, id, x, i + 1, i + 1) == id;
    assert RF(f, id, x, i, i + 1) == x[i];
  }

  // RF over an all-identity range is the identity.
  lemma RFAllIdentity(f: (int, int) -> int, id: int, x: seq<int>, lo: int, hi: int)
    requires IsMonoid(f, id)
    requires 0 <= lo <= hi <= |x|
    requires forall i :: lo <= i < hi ==> x[i] == id
    ensures RF(f, id, x, lo, hi) == id
    decreases hi - lo
  {
    reveal RF();
    if hi > lo {
      RFAllIdentity(f, id, x, lo + 1, hi);
    }
  }

  // RF is insensitive to a value change outside its range.
  lemma RFUpdateOutside(f: (int, int) -> int, id: int, x: seq<int>, j: int, v: int, lo: int, hi: int)
    requires 0 <= j < |x|
    requires 0 <= lo <= hi <= |x|
    requires !(lo <= j < hi)
    ensures RF(f, id, x, lo, hi) == RF(f, id, x[j := v], lo, hi)
    decreases hi - lo
  {
    reveal RF();
    if hi > lo {
      var y := x[j := v];
      assert y[lo] == x[lo];
      assert RF(f, id, y, lo, hi) == f(y[lo], RF(f, id, y, lo + 1, hi));
      assert RF(f, id, x, lo, hi) == f(x[lo], RF(f, id, x, lo + 1, hi));
      RFUpdateOutside(f, id, x, j, v, lo + 1, hi);
    }
  }

  // RF depends only on the elements inside the folded range (the two arrays
  // may have different lengths).
  lemma RFCongruence(f: (int, int) -> int, id: int, x: seq<int>, y: seq<int>, lo: int, hi: int)
    requires 0 <= lo <= hi <= |x| && hi <= |y|
    requires forall i :: lo <= i < hi ==> x[i] == y[i]
    ensures RF(f, id, x, lo, hi) == RF(f, id, y, lo, hi)
    decreases hi - lo
  {
    reveal RF();
    if hi > lo {
      assert x[lo] == y[lo];
      RFCongruence(f, id, x, y, lo + 1, hi);
    }
  }

  // -------------------------------------------------------------------------
  // 1. Powers of two
  // -------------------------------------------------------------------------

  ghost predicate {:opaque} IsPow2(s: int)
    decreases s
  {
    s >= 1 && (s == 1 || (s % 2 == 0 && IsPow2(s / 2)))
  }

  // w divides s: s == q * w for some q >= 0.
  ghost predicate Divides(w: int, s: int) {
    exists q :: 0 <= q && s == q * w
  }

  // Halving a power of two above 1.
  lemma IsPow2Half(s: int)
    requires IsPow2(s) && s > 1
    ensures s % 2 == 0 && IsPow2(s / 2) && s == 2 * (s / 2)
  {
    reveal IsPow2();
  }

  // A power of two not larger than another power of two divides it.
  lemma {:vcs_split_on_every_assert} Pow2Divides(w: int, s: int)
    requires IsPow2(w) && IsPow2(s) && w <= s
    ensures Divides(w, s)
    decreases s
  {
    reveal IsPow2();
    if w == 1 {
      assert s == s * w;
      assert Divides(w, s);
    } else if w == s {
      assert s == 1 * w;
      assert Divides(w, s);
    } else {
      IsPow2Half(w);
      IsPow2Half(s);
      Pow2Divides(w / 2, s / 2);
      assert w / 2 >= 1;
      var q: int :| 0 <= q && s / 2 == q * (w / 2);
      assert s == q * w;
      assert Divides(w, s);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Covered leaf range of a node in the perfect tree with `s` leaves
  // -------------------------------------------------------------------------

  // First leaf covered by node k (1 <= k < 2*s); leaf k >= s covers [k-s, k-s+1).
  ghost function {:opaque} Lo(s: int, k: int): int
    requires s >= 1 && 1 <= k < 2 * s
    decreases s - k
  {
    if k >= s then k - s else Lo(s, 2 * k)
  }

  // One past the last leaf covered by node k.
  ghost function {:opaque} Hi(s: int, k: int): int
    requires s >= 1 && 1 <= k < 2 * s
    decreases s - k
  {
    if k >= s then k + 1 - s else Hi(s, 2 * k + 1)
  }

  // The range of an internal node starts where its left child's range starts.
  lemma LoLeft(s: int, m: int)
    requires s >= 1 && 1 <= m < s
    ensures Lo(s, 2 * m) == Lo(s, m)
  {
    reveal Lo();
    assert Lo(s, m) == Lo(s, 2 * m);
  }

  // The range of an internal node ends where its right child's range ends.
  lemma HiRight(s: int, m: int)
    requires s >= 1 && 1 <= m < s
    ensures Hi(s, 2 * m + 1) == Hi(s, m)
  {
    reveal Hi();
    assert Hi(s, m) == Hi(s, 2 * m + 1);
  }

  // A left child `a` (even) that is not the first node of its level — the
  // first node of every level is a power of two — starts exactly where its
  // left sibling `a - 1` ends.  Self-inducting: the statement for `a`
  // reduces to the statement for its own left child `2a`.
  lemma Adj(s: int, a: int)
    requires IsPow2(s) && a % 2 == 0 && 2 <= a && a < 2 * s && !IsPow2(a)
    ensures Lo(s, a) == Hi(s, a - 1)
    decreases s - a
  {
    reveal Lo();
    reveal Hi();
    if a >= s {
      // a == s would be a power of two, so a > s and a-1 is a leaf too.
      assert a > s;
      assert Lo(s, a) == a - s;
      assert Hi(s, a - 1) == a - s;
    } else {
      assert 1 <= a - 1 < s;
      assert Lo(s, a) == Lo(s, 2 * a);
      assert Hi(s, a - 1) == Hi(s, 2 * a - 1);
      IsPow2Double(a);
      Adj(s, 2 * a);
      assert Lo(s, 2 * a) == Hi(s, 2 * a - 1);
    }
  }

  // Siblings are adjacent: the right child starts where the left child ends.
  lemma SiblingAdj(s: int, m: int)
    requires IsPow2(s) && 1 <= m < s
    ensures Lo(s, 2 * m + 1) == Hi(s, 2 * m)
  {
    reveal Lo();
    reveal Hi();
    IsPow2EvenOrOne(s);
    if 2 * m + 1 >= s {
      // 2*m >= s as well (2*m == s-1 would make s odd, so s == 1, m == 0).
      assert 2 * m >= s;
      assert Lo(s, 2 * m + 1) == 2 * m + 1 - s;
      assert Hi(s, 2 * m) == 2 * m + 1 - s;
    } else {
      // s is even and s > 1, so 4*m + 2 < 2*s: both grandchildren exist.
      assert s >= 2;
      assert 2 * m + 1 < s;
      assert Lo(s, 2 * m + 1) == Lo(s, 4 * m + 2);
      assert Hi(s, 2 * m) == Hi(s, 4 * m + 1);
      assert !IsPow2(4 * m + 2) by {
        if IsPow2(4 * m + 2) {
          IsPow2Half(4 * m + 2);
          IsPow2Odd(2 * m + 1);
          assert false;
        }
      }
      Adj(s, 4 * m + 2);
      assert Lo(s, 4 * m + 2) == Hi(s, 4 * m + 1);
    }
  }

  // Every node covers a sub-range [Lo, Hi) of the leaf row [0, s).
  lemma LoHiBounds(s: int, k: int)
    requires IsPow2(s) && 1 <= k < 2 * s
    ensures 0 <= Lo(s, k) && Lo(s, k) <= Hi(s, k) && Hi(s, k) <= s
    decreases s - k
  {
    reveal Lo();
    reveal Hi();
    if k >= s {
      assert Lo(s, k) == k - s && Hi(s, k) == k + 1 - s;
    } else {
      LoHiBounds(s, 2 * k);
      LoHiBounds(s, 2 * k + 1);
      SiblingAdj(s, k);
      LoLeft(s, k);
      HiRight(s, k);
    }
  }

  // Arithmetic characterization: a node k with s <= k*w < 2*s (w a power of
  // two dividing s, the common width of the nodes on k's level) covers
  // exactly [k*w - s, (k+1)*w - s).
  lemma {:vcs_split_on_every_assert} NodeAtLevel(s: int, k: int, w: int)
    requires IsPow2(s) && IsPow2(w) && w <= s && Divides(w, s)
    requires 1 <= k && k < 2 * s
    requires s <= k * w && k * w < 2 * s
    ensures Lo(s, k) == k * w - s
    ensures Hi(s, k) == (k + 1) * w - s
    decreases s - k
  {
    reveal Lo();
    reveal Hi();
    IsPow2EvenOrOne(w);
    if k >= s {
      // k*w >= s > k forces w >= 2, and then k*w >= 2*k >= 2*s: impossible.
      assert w == 1;
      assert Lo(s, k) == k - s && Hi(s, k) == k + 1 - s;
    } else {
      assert w >= 2;
      var h := w / 2;
      assert w == 2 * h;
      IsPow2Double(h);
      Pow2Divides(h, s);
      // s and k*w are multiples of w and k*w < 2*s, so (k+1)*w <= 2*s.
      var q: int :| 0 <= q && s == q * w;
      assert 2 * s == (2 * q) * w;
      assert k * w < (2 * q) * w;
      assert k < 2 * q;
      assert (k + 1) * w <= (2 * q) * w == 2 * s;
      assert k * w == 2 * k * h;
      assert (2 * k + 1) * h == k * w + h;
      assert (2 * k + 1) * h < 2 * s;
      assert s <= 2 * k * h;
      NodeAtLevel(s, 2 * k, h);
      NodeAtLevel(s, 2 * k + 1, h);
      LoLeft(s, k);
      HiRight(s, k);
      assert Lo(s, k) == Lo(s, 2 * k) == 2 * k * h - s == k * w - s;
      assert Hi(s, k) == Hi(s, 2 * k + 1) == (2 * k + 2) * h - s == (k + 1) * w - s;
    }
  }

  // -------------------------------------------------------------------------
  // 3. Representation: internal-node law and the node = fold theorem
  // -------------------------------------------------------------------------

  // Every internal node is the combine of its two children.
  ghost predicate InternalOK(s: int, f: (int, int) -> int, t: seq<int>)
    requires s >= 1 && |t| == 2 * s
  {
    forall k :: 1 <= k < s ==> t[k] == f(t[2 * k], t[2 * k + 1])
  }

  // Every node holds the right fold of its covered leaf range, the leaf row
  // being the upper half t[s..] of the tree array.
  ghost predicate FoldsOK(s: int, f: (int, int) -> int, id: int, t: seq<int>)
    requires s >= 1 && |t| == 2 * s
  {
    forall k :: 1 <= k < 2 * s ==> t[k] == RF(f, id, t[s..], Lo(s, k), Hi(s, k))
  }

  // Nodes strictly above index k hold the fold of their covered range.
  ghost predicate FoldsAbove(s: int, f: (int, int) -> int, id: int, t: seq<int>, leaf: seq<int>, k: int)
    requires s >= 1 && |t| == 2 * s && |leaf| == s && 0 <= k < 2 * s
  {
    forall j :: k < j < 2 * s ==> t[j] == RF(f, id, leaf, Lo(s, j), Hi(s, j))
  }

  // The main theorem for one node: internal-node law (+ the monoid law) gives
  // tree[k] == RF(leaf, Lo(k), Hi(k)), by induction up the tree.
  lemma {:vcs_split_on_every_assert} NodeFoldAt(s: int, f: (int, int) -> int, id: int, t: seq<int>, k: int)
    requires s >= 1 && IsPow2(s) && |t| == 2 * s && IsMonoid(f, id)
    requires InternalOK(s, f, t)
    requires 1 <= k < 2 * s
    ensures t[k] == RF(f, id, t[s..], Lo(s, k), Hi(s, k))
    decreases s - k
  {
    reveal Lo();
    reveal Hi();
    var L := t[s..];
    assert |L| == s;
    LoHiBounds(s, k);
    if k >= s {
      LeafRange(s, k);
      RFSingle(f, id, L, k - s);
      assert L[k - s] == t[k];
    } else {
      NodeFoldAt(s, f, id, t, 2 * k);
      NodeFoldAt(s, f, id, t, 2 * k + 1);
      SiblingAdj(s, k);
      LoLeft(s, k);
      HiRight(s, k);
      LoHiBounds(s, 2 * k);
      LoHiBounds(s, 2 * k + 1);
      var m := Hi(s, 2 * k);
      assert Lo(s, 2 * k + 1) == m;
      RFSplit(f, id, L, Lo(s, k), m, Hi(s, k));
      assert RF(f, id, L, Lo(s, 2 * k), Hi(s, 2 * k)) == RF(f, id, L, Lo(s, k), m);
      assert RF(f, id, L, Lo(s, 2 * k + 1), Hi(s, 2 * k + 1)) == RF(f, id, L, m, Hi(s, k));
      assert t[k] == f(t[2 * k], t[2 * k + 1]);
    }
  }

  // ... and hence for every node at once.
  lemma ValidGivesFolds(s: int, f: (int, int) -> int, id: int, t: seq<int>)
    requires s >= 1 && IsPow2(s) && |t| == 2 * s && IsMonoid(f, id)
    requires InternalOK(s, f, t)
    ensures FoldsOK(s, f, id, t)
  {
    forall k | 1 <= k < 2 * s
      ensures t[k] == RF(f, id, t[s..], Lo(s, k), Hi(s, k))
    {
      NodeFoldAt(s, f, id, t, k);
    }
  }

  // Conversely the fold property gives the internal-node law.
  lemma {:vcs_split_on_every_assert} FoldsGiveInternal(s: int, f: (int, int) -> int, id: int, t: seq<int>)
    requires s >= 1 && IsPow2(s) && |t| == 2 * s && IsMonoid(f, id)
    requires FoldsOK(s, f, id, t)
    ensures InternalOK(s, f, t)
  {
    forall k | 1 <= k < s
      ensures t[k] == f(t[2 * k], t[2 * k + 1])
    {
      NodeRanges(s, k);
      RFSplit(f, id, t[s..], Lo(s, k), Hi(s, 2 * k), Hi(s, k));
    }
  }

  // -------------------------------------------------------------------------
  // 4. Which nodes cover a given leaf: the root path of that leaf
  // -------------------------------------------------------------------------

  // j is node k0 itself or one of its proper ancestors.
  ghost predicate {:opaque} OnPath(k0: int, j: int)
    requires k0 >= 1 && j >= 1
    decreases k0
  {
    k0 == j || (k0 > 1 && OnPath(k0 / 2, j))
  }

  lemma OnPathLe(k0: int, j: int)
    requires k0 >= 1 && j >= 1 && OnPath(k0, j)
    ensures j <= k0
    decreases k0
  {
    reveal OnPath();
    if k0 != j {
      OnPathLe(k0 / 2, j);
    }
  }

  // A proper ancestor of k0 is at most k0 / 2.
  lemma OnPathProper(k0: int, j: int)
    requires k0 >= 1 && j >= 1 && OnPath(k0, j) && k0 != j
    ensures j <= k0 / 2
  {
    reveal OnPath();
    OnPathLe(k0 / 2, j);
  }

  // The parent of a node on the path is on the path.
  lemma PathParent(k0: int, c: int, j: int)
    requires k0 >= 1 && j >= 1 && c >= 1
    requires c == 2 * j || c == 2 * j + 1
    requires OnPath(k0, c)
    ensures OnPath(k0, j)
    decreases k0
  {
    reveal OnPath();
    if k0 == c {
      assert k0 / 2 == j;
    } else {
      PathParent(k0 / 2, c, j);
    }
  }

  // The only nodes whose covered range contains leaf i are the leaf k0 = i+s
  // and its ancestors.
  lemma {:vcs_split_on_every_assert} CoversImpliesOnPath(s: int, i: int, j: int)
    requires IsPow2(s) && 0 <= i < s
    requires 1 <= j < 2 * s
    requires Lo(s, j) <= i < Hi(s, j)
    ensures OnPath(i + s, j)
    decreases s - j
  {
    var k0 := i + s;
    assert k0 >= 1;
    if j >= s {
      LeafRange(s, j);
      assert j == k0;
      OnPathRefl(k0);
    } else {
      assert k0 > 1;
      SiblingAdj(s, j);
      LoLeft(s, j);
      HiRight(s, j);
      assert Lo(s, j) == Lo(s, 2 * j);
      assert Hi(s, j) == Hi(s, 2 * j + 1);
      assert Hi(s, 2 * j) == Lo(s, 2 * j + 1);
      if i < Hi(s, 2 * j) {
        CoversImpliesOnPath(s, i, 2 * j);
        PathParent(k0, 2 * j, j);
      } else {
        assert Lo(s, 2 * j + 1) <= i < Hi(s, 2 * j + 1);
        CoversImpliesOnPath(s, i, 2 * j + 1);
        PathParent(k0, 2 * j + 1, j);
      }
    }
  }

  // -------------------------------------------------------------------------
  // 6. Powers of two as 2^m, and the step facts the tree's proofs need
  // -------------------------------------------------------------------------

  function {:opaque} Pow2(m: nat): nat {
    if m == 0 then 1 else 2 * Pow2(m - 1)
  }

  lemma Pow2Zero()
    ensures Pow2(0) == 1
  {
    reveal Pow2();
  }

  lemma Pow2Step(m: nat)
    ensures Pow2(m + 1) == 2 * Pow2(m)
  {
    reveal Pow2();
  }

  lemma Pow2Pos(m: nat)
    ensures Pow2(m) >= 1
  {
    reveal Pow2();
  }

  lemma Pow2Mono(i: nat, j: nat)
    requires i <= j
    ensures Pow2(i) <= Pow2(j)
    decreases j - i
  {
    if i < j {
      Pow2Mono(i, j - 1);
      Pow2Step(j - 1);
      Pow2Pos(j - 1);
    }
  }

  // IsPow2 is exactly "2^m for some m".
  lemma IsPow2IffPow2(s: int)
    requires s >= 1
    ensures IsPow2(s) <==> exists m: nat :: s == Pow2(m)
    decreases s
  {
    reveal IsPow2();
    Pow2Zero();
    if s > 1 {
      IsPow2IffPow2(s / 2);
      if IsPow2(s) {
        var m1: nat :| s / 2 == Pow2(m1);
        Pow2Step(m1);
        assert s == Pow2(m1 + 1);
        assert exists m: nat :: s == Pow2(m);
      }
      if exists m: nat :: s == Pow2(m) {
        var m2: nat :| s == Pow2(m2);
        if m2 > 0 {
          Pow2Step(m2 - 1);
          assert s / 2 == Pow2(m2 - 1);
          assert exists m: nat :: s / 2 == Pow2(m);
        }
      }
    }
  }

  // Nothing strictly between 2^m and 2^(m+1) is a power of two.
  lemma NoPow2Between(m: nat, t: int)
    requires Pow2(m) < t && t < Pow2(m + 1)
    ensures !IsPow2(t)
  {
    if IsPow2(t) {
      IsPow2IffPow2(t);
      var j: nat :| t == Pow2(j);
      if j <= m {
        Pow2Mono(j, m);
        assert false;
      }
      Pow2Mono(m + 1, j);
      assert false;
    }
  }

  lemma IsPow2EvenOrOne(s: int)
    requires IsPow2(s)
    ensures s == 1 || s % 2 == 0
  {
    reveal IsPow2();
  }

  lemma IsPow2Double(s: int)
    requires s >= 1
    ensures IsPow2(2 * s) <==> IsPow2(s)
  {
    reveal IsPow2();
  }

  // A leaf's covered range is its own slot.
  lemma LeafRange(s: int, k: int)
    requires s >= 1 && s <= k && k < 2 * s
    ensures Lo(s, k) == k - s && Hi(s, k) == k + 1 - s
  {
    reveal Lo();
    reveal Hi();
  }

  // After the query takes an odd left boundary l (a right child), the
  // boundary of the level above starts where l ended.
  lemma StepLo(s: int, l: int)
    requires IsPow2(s) && l >= 1 && l % 2 == 1 && l + 1 < 2 * s && !IsPow2(l + 1)
    ensures Lo(s, (l + 1) / 2) == Hi(s, l)
  {
    IsPow2Pos(s);
    IsPow2One();
    IsPow2Double(1);
    // l + 1 is even: its parent is one past l's.
    assert l >= 3 && 2 * ((l + 1) / 2) == l + 1 && (l + 1) / 2 >= 2;
    LoLeft(s, (l + 1) / 2);
    Adj(s, l + 1);
  }

  // After it takes an even right boundary r (a left child), the boundary
  // of the level above ends where r started.
  lemma StepHi(s: int, r: int)
    requires IsPow2(s) && r >= 4 && r < 2 * s && r % 2 == 0 && !IsPow2(r)
    ensures Hi(s, (r - 1) / 2) == Lo(s, r)
  {
    IsPow2Pos(s);
    IsPow2One();
    IsPow2Double(1);
    // r - 1 is odd: its parent is one below r's.
    assert r >= 4 && r == 2 * ((r - 1) / 2) + 2 && (r - 1) / 2 >= 1;
    HiRight(s, (r - 1) / 2);
    Adj(s, r);
  }

  lemma OnPathRefl(k: int)
    requires k >= 1
    ensures OnPath(k, k)
  {
    reveal OnPath();
  }

  lemma OnPathUnfold(k: int, j: int)
    requires k >= 1 && j >= 1
    ensures OnPath(k, j) <==> (k == j || (k > 1 && OnPath(k / 2, j)))
  {
    reveal OnPath();
  }

  // A child is never on its parent's root path.
  lemma OnPathChild(k: int, c: int)
    requires k >= 1 && (c == 2 * k || c == 2 * k + 1)
    ensures !OnPath(k, c)
  {
    if OnPath(k, c) {
      OnPathLe(k, c);
    }
  }

  // The empty fold.
  lemma RFEmpty(f: (int, int) -> int, id: int, x: seq<int>, lo: int)
    requires 0 <= lo <= |x|
    ensures RF(f, id, x, lo, lo) == id
  {
    reveal RF();
  }

  // The left fold splits at any mid, like the right fold.
  lemma LFSplitAt(f: (int, int) -> int, id: int, x: seq<int>, lo: int, m: int, hi: int)
    requires IsMonoid(f, id) && 0 <= lo <= m <= hi <= |x|
    ensures LF(f, id, x, lo, hi) == f(LF(f, id, x, lo, m), LF(f, id, x, m, hi))
  {
    RFEqualsLF(f, id, x, lo, hi);
    RFEqualsLF(f, id, x, lo, m);
    RFEqualsLF(f, id, x, m, hi);
    RFSplit(f, id, x, lo, m, hi);
  }

  lemma IsPow2Pos(s: int)
    requires IsPow2(s)
    ensures s >= 1
  {
    reveal IsPow2();
  }

  lemma IsPow2One()
    ensures IsPow2(1)
  {
    reveal IsPow2();
  }

  // The only odd power of two is 1.
  lemma IsPow2Odd(s: int)
    requires IsPow2(s) && s % 2 == 1
    ensures s == 1
  {
    reveal IsPow2();
  }

  lemma IsPow2Pow2(j: nat)
    ensures IsPow2(Pow2(j))
    decreases j
  {
    reveal IsPow2();
    Pow2Zero();
    IsPow2One();
    if j > 0 {
      Pow2Pos(j - 1);
      IsPow2Pow2(j - 1);
      Pow2Step(j - 1);
    }
  }

  // 2^L == 2^m * 2^(L-m)
  lemma Pow2Add(m: nat, L: nat)
    requires m <= L
    ensures Pow2(L) == Pow2(m) * Pow2(L - m)
    decreases L - m
  {
    Pow2Zero();
    if m < L {
      Pow2Add(m + 1, L);
      Pow2Step(m);
      Pow2Step(L - m - 1);
    }
  }

  // An internal node's range is its left child's range followed by its
  // right child's range.
  lemma {:vcs_split_on_every_assert} NodeRanges(s: int, k: int)
    requires IsPow2(s) && 1 <= k < s
    ensures 0 <= Lo(s, k) && Lo(s, k) == Lo(s, 2 * k)
    ensures Lo(s, k) <= Hi(s, 2 * k) && Hi(s, 2 * k) == Lo(s, 2 * k + 1)
    ensures Hi(s, 2 * k) <= Hi(s, 2 * k + 1) && Hi(s, 2 * k + 1) == Hi(s, k) && Hi(s, k) <= s
  {
    SiblingAdj(s, k);
    LoLeft(s, k);
    HiRight(s, k);
    LoHiBounds(s, k);
    LoHiBounds(s, 2 * k);
    LoHiBounds(s, 2 * k + 1);
  }

  // The nodes of one level, in index order, cover leaf ranges in order
  // and without gaps: each node of level m spans the 2^(L-m) leaves that
  // start at a multiple of that width.
  lemma {:vcs_split_on_every_assert} LevelOrder(L: nat, m: nat, l: int, r: int)
    requires m <= L
    requires 1 <= l && Pow2(m) <= l && l <= r && r < Pow2(m + 1) && r < 2 * Pow2(L)
    ensures Lo(Pow2(L), l) <= Lo(Pow2(L), r)
    ensures Hi(Pow2(L), l) <= Hi(Pow2(L), r)
    ensures l < r ==> Hi(Pow2(L), l) <= Lo(Pow2(L), r)
  {
    var s := Pow2(L);
    var w := Pow2(L - m);
    IsPow2Pow2(L);
    IsPow2Pow2(L - m);
    Pow2Mono(L - m, L);
    Pow2Add(m, L);
    Pow2Step(m);
    Pow2Pos(m);
    Pow2Pos(L - m);
    assert s == Pow2(m) * w && Pow2(m + 1) == 2 * Pow2(m);
    assert Divides(w, s);
    assert l * w <= r * w;
    if l < r {
      assert (l + 1) * w <= r * w;
    }
    assert s <= l * w && l * w < 2 * s;
    assert s <= r * w && r * w < 2 * s;
    NodeAtLevel(s, l, w);
    NodeAtLevel(s, r, w);
  }

  // A node's fold is the combine of its children's folds.
  lemma {:vcs_split_on_every_assert} NodeSplit(s: int, f: (int, int) -> int, id: int, leaf: seq<int>, k: int)
    requires IsPow2(s) && IsMonoid(f, id) && |leaf| == s && 1 <= k < s
    ensures RF(f, id, leaf, Lo(s, k), Hi(s, k)) ==
            f(RF(f, id, leaf, Lo(s, 2 * k), Hi(s, 2 * k)),
              RF(f, id, leaf, Lo(s, 2 * k + 1), Hi(s, 2 * k + 1)))
  {
    NodeRanges(s, k);
    RFSplit(f, id, leaf, Lo(s, k), Hi(s, 2 * k), Hi(s, k));
  }

  // One round of the query walk, as arithmetic about the boundaries.  The
  // left boundary l0 (right one r0) was taken if odd (if even), and both
  // halved; a and b are the uncovered range's new ends.
  lemma {:vcs_split_on_every_assert} QueryStep(s: int, depth: nat, lvl0: nat, l0: int, r0: int, a0: int, b0: int, lo: int, hi: int, l: int, r: int, a: int, b: int)
    requires IsPow2(s) && s == Pow2(depth)
    requires lo <= a0 <= b0 <= hi + 1
    requires 1 <= l0 <= r0 && r0 < 2 * s
    requires a0 == Lo(s, l0) && b0 == Hi(s, r0)
    requires lvl0 <= depth && Pow2(lvl0) <= l0 && r0 < Pow2(lvl0 + 1)
    requires l == (if l0 % 2 == 1 then (l0 + 1) / 2 else l0 / 2)
    requires r == (if r0 % 2 == 0 then (r0 - 1) / 2 else r0 / 2)
    requires a == (if l0 % 2 == 1 then Hi(s, l0) else a0)
    requires b == (if r0 % 2 == 0 then Lo(s, r0) else b0)
    ensures 1 <= l && r < s
    ensures lo <= a <= b <= hi + 1
    ensures l <= r ==>
            (1 <= lvl0 && a == Lo(s, l) && b == Hi(s, r) && Pow2(lvl0 - 1) <= l && r < Pow2(lvl0))
    ensures l > r ==> a == b
  {
    IsPow2Pos(s);
    LoHiBounds(s, l0);
    LoHiBounds(s, r0);
    Pow2Mono(lvl0, depth);
    LevelOrder(depth, lvl0, l0, r0);
    Pow2Step(lvl0);
    assert r0 < 2 * Pow2(lvl0) && r < Pow2(lvl0);
    if l <= r {
      // Still going: both boundaries are nodes of the level above.
      if lvl0 == 0 {
        Pow2Zero();
        assert l0 == 1 && r0 == 1;
        assert false;
      }
      Pow2Pos(lvl0 - 1);
      Pow2Step(lvl0 - 1);
      assert Pow2(lvl0 - 1) <= l;
      if l0 % 2 == 1 {
        // The taken right child was not the last node of its level, so
        // l0 + 1 is even and no power of two.
        assert l0 + 1 == 2 * l;
        assert l0 + 1 < Pow2(lvl0 + 1);
        NoPow2Between(lvl0, l0 + 1);
        StepLo(s, l0);
      } else {
        LoLeft(s, l);
      }
      if r0 % 2 == 0 {
        // A taken left child that was the first node of its level would
        // have stepped past l: here it was not.
        assert Pow2(lvl0) < r0 by {
          if r0 == Pow2(lvl0) {
            assert r == Pow2(lvl0 - 1) - 1;
            assert false;
          }
        }
        NoPow2Between(lvl0, r0);
        StepHi(s, r0);
      } else {
        HiRight(s, r);
      }
    } else {
      // Done: the fringes meet at one cut.
      if l0 % 2 == 1 && r0 % 2 == 1 {
        assert r0 == l0;
      }
      if l0 % 2 == 1 && r0 % 2 == 0 {
        assert r0 == l0 + 1;
        NoPow2Between(lvl0, r0);
        Adj(s, r0);
      }
      if l0 % 2 == 0 && r0 % 2 == 0 {
        assert r0 == l0;
      }
    }
  }

  // -------------------------------------------------------------------------
  // 7. The tree
  // -------------------------------------------------------------------------

  // Go's combine / identity pair as an object: its calls are named
  // functions, usable as quantifier triggers and callable from compiled
  // code.
  trait Monoid {
    function Combine(a: int, b: int): int
    function Identity(): int
  }

  // NewSegmentTree's operation: + with identity 0.
  class SumMonoid extends Monoid {
    constructor () { }

    function Combine(a: int, b: int): int {
      a + b
    }

    function Identity(): int {
      0
    }
  }

  lemma SumMonoidIsMonoid(o: SumMonoid)
    ensures IsMonoid(o.Combine, o.Identity())
  {
  }

  class SegmentTree {
    const m: Monoid
    var tree: seq<int>
    var n: int
    var size: int
    ghost var data: seq<int>

    // The representation invariant: size is the smallest power of two >= n,
    // the leaf row holds the slots then identity padding, and every
    // internal node combines its children.
    ghost predicate Valid() reads this {
      IsMonoid(m.Combine, m.Identity()) && n == |data| && n >= 1 &&
      IsPow2(size) && n <= size && (size == 1 || n > size / 2) &&
      |tree| == 2 * size &&
      (forall i :: 0 <= i < n ==> LeafAt(i) == data[i]) &&
      (forall i :: n <= i < size ==> LeafAt(i) == m.Identity()) &&
      InternalOK(size, m.Combine, tree)
    }

    // The leaf of slot i.
    function LeafAt(i: int): int
      requires |tree| == 2 * size && 0 <= i < size
      reads this
    {
      tree[size + i]
    }

    function Len(): int reads this {
      n
    }

    function IsEmpty(): bool reads this {
      n == 0
    }

    // NewSegmentTreeFunc: round the size up to a power of two, fill the
    // array with the identity, copy the data into the leaf row, then
    // combine bottom-up.  (Go panics on an empty slice or a nil combine.)
    constructor {:vcs_split_on_every_assert} From(d: seq<int>, mon: Monoid)
      requires |d| >= 1 && IsMonoid(mon.Combine, mon.Identity())
      ensures m == mon && data == d && n == |d| && Valid()
    {
      var count := |d|;
      var sz := 1;
      IsPow2One();
      while sz < count
        invariant sz >= 1 && IsPow2(sz) && (sz == 1 || sz / 2 < count)
        decreases count - sz
      {
        IsPow2Double(sz);
        sz := sz * 2;
      }
      // Go fills the array with the identity, then copies the data into
      // the leaf row: the identity half followed by the row.
      var row := seq(sz, i => if 0 <= i && i < count then d[i] else mon.Identity());
      var t := seq(sz, i => mon.Identity()) + row;
      var k := sz - 1;
      while k >= 1
        invariant 0 <= k < sz
        invariant |t| == 2 * sz
        invariant t[sz..] == row
        invariant forall j :: k < j < sz ==> t[j] == mon.Combine(t[2 * j], t[2 * j + 1])
        decreases k
      {
        t := t[k := mon.Combine(t[2 * k], t[2 * k + 1])];
        k := k - 1;
      }
      m := mon;
      tree := t;
      n := count;
      size := sz;
      data := d;
      new;
      forall i | 0 <= i < sz
        ensures LeafAt(i) == row[i]
      {
      }
    }

    // Value reads the leaf of slot i.
    method Value(i: int) returns (rv: int, ok: bool)
      requires Valid()
      ensures ok <==> 0 <= i < n
      ensures ok ==> rv == data[i]
      ensures !ok ==> rv == 0
    {
      ok := 0 <= i < n;
      if ok {
        rv := tree[size + i];
      } else {
        rv := 0;
      }
    }

    // Update assigns v to slot i and recomputes the nodes on the leaf's
    // root path, bottom-up; out of range it reports false and changes
    // nothing.  Nodes off the path cover ranges without slot i, so their
    // folds do not move; each step makes the current node the combine of
    // its (already correct) children's folds.
    method {:vcs_split_on_every_assert} Update(i: int, v: int) returns (ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures ok <==> 0 <= i < old(n)
      ensures !ok ==> data == old(data) && tree == old(tree)
      ensures ok ==> data == old(data)[i := v]
    {
      ok := 0 <= i < n;
      if ok {
        var leaf0 := tree[size..];
        var leaf1 := leaf0[i := v];
        ValidGivesFolds(size, m.Combine, m.Identity(), tree);
        data := data[i := v];
        var k := i + size;
        tree := tree[k := v];
        RFSingle(m.Combine, m.Identity(), leaf1, i);
        LeafRange(size, k);
        forall j | 1 <= j < 2 * size && !OnPath(i + size, j)
          ensures tree[j] == RF(m.Combine, m.Identity(), leaf1, Lo(size, j), Hi(size, j))
        {
          LoHiBounds(size, j);
          if Lo(size, j) <= i && i < Hi(size, j) {
            CoversImpliesOnPath(size, i, j);
          }
          RFUpdateOutside(m.Combine, m.Identity(), leaf0, i, v, Lo(size, j), Hi(size, j));
        }
        k := k / 2;
        if k >= 1 {
          forall j | 1 <= j < 2 * size && !OnPath(k, j)
            ensures tree[j] == RF(m.Combine, m.Identity(), leaf1, Lo(size, j), Hi(size, j))
          {
            if j != i + size {
              OnPathUnfold(i + size, j);
            }
          }
        }
        while k >= 1
          invariant 0 <= k < size
          invariant data == old(data)[i := v] && n == old(n) && size == old(size)
          invariant |tree| == 2 * size && tree[size..] == leaf1
          invariant forall j :: 1 <= j < 2 * size && !(k >= 1 && OnPath(k, j)) ==>
                  tree[j] == RF(m.Combine, m.Identity(), leaf1, Lo(size, j), Hi(size, j))
          decreases k
        {
          NodeSplit(size, m.Combine, m.Identity(), leaf1, k);
          OnPathChild(k, 2 * k);
          OnPathChild(k, 2 * k + 1);
          tree := tree[k := m.Combine(tree[2 * k], tree[2 * k + 1])];
          var k0 := k;
          k := k / 2;
          forall j | 1 <= j < 2 * size && !(k >= 1 && OnPath(k, j))
            ensures tree[j] == RF(m.Combine, m.Identity(), leaf1, Lo(size, j), Hi(size, j))
          {
            if j != k0 {
              assert !(k0 >= 1 && OnPath(k0, j)) by {
                OnPathUnfold(k0, j);
              }
            }
          }
        }
        assert FoldsOK(size, m.Combine, m.Identity(), tree);
        FoldsGiveInternal(size, m.Combine, m.Identity(), tree);
        forall idx | 0 <= idx < size
          ensures LeafAt(idx) == leaf1[idx]
        {
        }
        forall idx | 0 <= idx < n
          ensures LeafAt(idx) == data[idx]
        {
          if idx != i {
            assert leaf1[idx] == leaf0[idx];
          }
        }
        forall idx | n <= idx < size
          ensures LeafAt(idx) == m.Identity()
        {
          assert leaf1[idx] == leaf0[idx];
        }
        assert Valid();
      }
    }

    // Query: the combine of slots lo..hi inclusive, by Go's iterative
    // walk.  The left accumulator folds [lo, a) from the left and the
    // right one [b, hi + 1) from the right, where [a, b) is the part of
    // the range still to cover — exactly the leaves under nodes l..r of
    // the current level (lvl counts the levels from the leaves).  An odd
    // l is a right child: fold it in and move past it.  An even r is a
    // left child: fold it in and step back.  Then both move to the level
    // above.  When l passes r the fringes meet (a == b) and the two
    // accumulators combine to the whole range.
    method {:vcs_split_on_every_assert} Query(lo: int, hi: int) returns (rv: int, ok: bool)
      requires Valid()
      ensures ok <==> 0 <= lo <= hi < n
      ensures ok ==> rv == RF(m.Combine, m.Identity(), tree[size..], lo, hi + 1)
      ensures !ok ==> rv == 0
    {
      ok := 0 <= lo && lo <= hi && hi < n;
      if ok {
        ValidGivesFolds(size, m.Combine, m.Identity(), tree);
        IsPow2IffPow2(size);
        IsPow2Pos(size);
        ghost var depth: nat :| size == Pow2(depth);
        var left := m.Identity();
        var right := m.Identity();
        var l := lo + size;
        var r := hi + size;
        ghost var a := lo;
        ghost var b := hi + 1;
        ghost var lvl := 0;
        lvl := depth;
        Pow2Step(depth);
        LeafRange(size, l);
        LeafRange(size, r);
        RFEmpty(m.Combine, m.Identity(), tree[size..], lo);
        RFEmpty(m.Combine, m.Identity(), tree[size..], hi + 1);
        RFEqualsLF(m.Combine, m.Identity(), tree[size..], lo, lo);
        while l <= r
          invariant lo <= a <= b <= hi + 1
          invariant 1 <= l && r < 2 * size
          invariant left == LF(m.Combine, m.Identity(), tree[size..], lo, a) &&
                  right == RF(m.Combine, m.Identity(), tree[size..], b, hi + 1)
          invariant l <= r ==>
                  (0 <= lvl && lvl <= depth && a == Lo(size, l) && b == Hi(size, r) &&
                   Pow2(lvl) <= l && l <= r && r < Pow2(lvl + 1))
          invariant l > r ==> a == b
          decreases r
        {
          ghost var l0 := l;
          ghost var r0 := r;
          ghost var a0 := a;
          ghost var b0 := b;
          ghost var lvl0 := lvl;
          if l % 2 == 1 {
            LoHiBounds(size, l);
            LFSplitAt(m.Combine, m.Identity(), tree[size..], lo, Lo(size, l), Hi(size, l));
            RFEqualsLF(m.Combine, m.Identity(), tree[size..], Lo(size, l), Hi(size, l));
            left := m.Combine(left, tree[l]);
            a := Hi(size, l);
            l := l + 1;
          }
          if r % 2 == 0 {
            LoHiBounds(size, r);
            RFSplit(m.Combine, m.Identity(), tree[size..], Lo(size, r), Hi(size, r), hi + 1);
            right := m.Combine(tree[r], right);
            b := Lo(size, r);
            r := r - 1;
          }
          l := l / 2;
          r := r / 2;
          lvl := lvl0 - 1;
          // Where the round left the boundaries and the uncovered range.
          QueryStep(size, depth, lvl0, l0, r0, a0, b0, lo, hi, l, r, a, b);
        }
        rv := m.Combine(left, right);
        RFSplit(m.Combine, m.Identity(), tree[size..], lo, a, hi + 1);
        RFEqualsLF(m.Combine, m.Identity(), tree[size..], lo, a);
      } else {
        rv := 0;
      }
    }
  }
}
