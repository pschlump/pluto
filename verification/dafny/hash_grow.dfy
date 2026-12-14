// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 9 Dafny model for pluto/hash_grow (hash_grow/hash_tab.go, upsert.go,
// scan.go, capabilities.go, iter.go): the auto-growing open-addressed hash
// table with linear probing, backward-shift deletion, single-probe compound
// operations (Upsert, GetOrInsert, Remove, UpsertFunc), and generation-stamped
// incremental Scan.
//
// Proves, for a table whose occupied slots hold distinct classes, store the
// remapped raw hash (0 -> 1) of their element, and satisfy the contiguous
// linear-probe invariant NoHole (every slot strictly between an element's
// home bucket and its actual slot is occupied):
//   - Hash-0 remap (HashOf) preserves key agreement and is always >= 1, so
//     hashes[i] == 0 unambiguously marks an empty slot;
//   - Power-of-two home mask equivalence (MaskIsMod): when size is a power
//     of two, rh & (size - 1) == rh % size;
//   - probe finds either the unique slot holding an element equal to item,
//     the first empty slot on item's probe chain, or -1 iff the table is
//     completely full and item is absent;
//   - grow doubles the bucket array, re-inserts every live element without
//     losing or altering any class, bumps generation, and leaves length < size
//     so a full-table retry in Insert/placeNew always succeeds on the next step;
//   - Insert, Search and Delete satisfy their store laws;
//   - deleteAt (backward-shift deletion) terminates even on a 100%-full table
//     (lexicographic measure (TotalDist, Rem)), preserves every other class,
//     and restores NoHole;
//   - Upsert, GetOrInsert, Remove and UpsertFunc satisfy their single-probe
//     specifications; UpsertFuncMayAbort models a panicking callback and proves
//     panic-atomicity (the table is completely unchanged if fn aborts);
//   - Scan matches Go's cursor encoding, default count (10), stale-generation
//     restart, out-of-range safety, and ScanFullCoverage proves that a full
//     scan of a quiescent table terminates and yields Store() exactly;
//   - Len, Length, IsEmpty, Truncate (which bumps generation), Contains,
//     ContainsSlice, ContainsAny, Slice, Equal, Clone (with independence),
//     InsertSlice, InsertIter, DeleteSlice, DeleteFunc, Walk, All and Values
//     satisfy their contracts.
//
// Not modelled: a nil table and the zero value (Go's read-only empty tables),
// constructor/writer panics, IEEE-754 float64 rounding/NaN for saturation
// (modelled as positive rational satNum/satDen, with satNum == 0 defaulting
// to 1/2), uint32 generation wraparound beyond 2^32 resizes (Scan's cursor
// encodes generation mod 2^32 to match Go), String/StringFunc, Dump, and JSON
// marshaling.

include "hash_specs.dfy"

module HashGrowModel {
  import opened HashSpecs

  // -------------------------------------------------------------------------
  // 1. Hash-0 remap, power-of-two mask law, and ring geometry
  // -------------------------------------------------------------------------

  // Go's hashOf: raw hash 0 is remapped to 1 because 0 marks an empty slot.
  function HashOf<T(!new)>(hash: (T) -> nat, x: T): nat {
    var h := hash(x);
    if h == 0 then 1 else h
  }

  lemma HashOfAgrees<T(!new)>(eq: (T, T) -> bool, hash: (T) -> nat, a: T, b: T)
    requires Agrees(eq, hash) && eq(a, b)
    ensures HashOf(hash, a) == HashOf(hash, b)
    ensures HashOf(hash, a) >= 1
  {}

  // Power-of-two test on bv64 using constant shift >> 1 (zero variable shifts).
  predicate IsPow2Bv(sz: bv64)
    decreases sz
  {
    sz == 1 || (sz > 1 && (sz & 1) == 0 && IsPow2Bv(sz >> 1))
  }

  // Go's home() guard `sz > 0 && (sz & (sz - 1)) == 0` implies IsPow2Bv(sz).
  lemma IsPow2BitTrick(sz: bv64)
    requires sz > 0 && (sz & (sz - 1)) == 0
    ensures IsPow2Bv(sz)
    decreases sz
  {
    if sz > 1 {
      IsPow2BitTrick(sz >> 1);
    }
  }

  function {:opaque} BitAnd(a: nat, b: nat): nat
    decreases a, b
  {
    if a == 0 || b == 0 then 0
    else 2 * BitAnd(a / 2, b / 2) + (if a % 2 == 1 && b % 2 == 1 then 1 else 0)
  }

  function Pow2(k: nat): nat
    ensures Pow2(k) >= 1
    decreases k
  {
    if k == 0 then 1 else 2 * Pow2(k - 1)
  }

  lemma {:induction false} ModUnique(a: nat, m: nat, q: nat, r: nat)
    requires m > 0 && a == q * m + r && r < m
    ensures a % m == r && a / m == q
  {
    var q0 := a / m;
    var r0 := a % m;
    assert q0 * m + r0 == q * m + r;
    if q0 < q {
      assert q - q0 >= 1;
      assert (q - q0) * m >= m;
      assert q * m == q0 * m + (q - q0) * m;
    } else if q0 > q {
      assert q0 - q >= 1;
      assert (q0 - q) * m >= m;
      assert q0 * m == q * m + (q0 - q) * m;
    }
  }

  // Go's home() optimization: masking rh with (2^k - 1) equals rh % 2^k.
  lemma {:induction false} {:vcs_split_on_every_assert} MaskIsMod(rh: nat, k: nat)
    ensures BitAnd(rh, Pow2(k) - 1) == rh % Pow2(k)
    decreases k
  {
    reveal BitAnd();
    if k > 0 {
      var p := Pow2(k - 1);
      assert Pow2(k) == 2 * p && p >= 1;
      assert (2 * p - 1) / 2 == p - 1;
      assert (2 * p - 1) % 2 == 1;
      MaskIsMod(rh / 2, k - 1);
      var q := (rh / 2) / p;
      var r := (rh / 2) % p;
      assert rh / 2 == q * p + r && r < p;
      assert 2 * (q * p) == q * (2 * p);
      assert rh == q * (2 * p) + (2 * r + rh % 2);
      assert 2 * r + rh % 2 < 2 * p;
      ModUnique(rh, 2 * p, q, 2 * r + rh % 2);
    }
  }

  // Go's nextIndex: advance one slot on the ring of size n.
  function NextIdx(x: nat, n: nat): nat
    requires n >= 1 && x < n
  {
    if x + 1 >= n then 0 else x + 1
  }

  // Forward cyclic distance from a to b on the ring [0, n).
  function Dist(a: nat, b: nat, n: nat): nat
    requires n >= 1 && a < n && b < n
    ensures Dist(a, b, n) < n
  {
    if a <= b then b - a else n - a + b
  }

  // Remaining steps around the ring from hf to gap (n when hf == gap).
  function Rem(hf: nat, gap: nat, n: nat): nat
    requires n >= 1 && hf < n && gap < n
  {
    if hf == gap then n else Dist(hf, gap, n)
  }

  // Go's inProbeRange(gap, hf, home): home is in cyclic (gap, hf].
  predicate InProbeRange(gap: nat, hf: nat, home: nat) {
    if gap < hf then home > gap && home <= hf
    else home > gap || home <= hf
  }

  lemma NextIdxMod(a: nat, d: nat, n: nat)
    requires n >= 1 && a < n
    ensures NextIdx((a + d) % n, n) == (a + d + 1) % n
  {
    var x := (a + d) % n;
    var q := (a + d) / n;
    assert a + d == q * n + x && x < n;
    if x + 1 < n {
      ModUnique(a + d + 1, n, q, x + 1);
    } else {
      assert a + d + 1 == (q + 1) * n + 0;
      ModUnique(a + d + 1, n, q + 1, 0);
    }
  }

  lemma DistAdd(a: nat, d: nat, n: nat)
    requires n >= 1 && a < n && d < n
    ensures Dist(a, (a + d) % n, n) == d
  {
    if a + d < n {
      ModUnique(a + d, n, 0, a + d);
    } else {
      ModUnique(a + d, n, 1, a + d - n);
    }
  }

  lemma DistWrap(a: nat, b: nat, n: nat)
    requires n >= 1 && a < n && b < n
    ensures (a + Dist(a, b, n)) % n == b
  {
    if a <= b {
      ModUnique(a + (b - a), n, 0, b);
    } else {
      ModUnique(a + (n - a + b), n, 1, b);
    }
  }

  lemma DistNextRem(hf: nat, gap: nat, n: nat)
    requires n >= 1 && hf < n && gap < n
    requires NextIdx(hf, n) != gap
    ensures Rem(NextIdx(hf, n), gap, n) == Rem(hf, gap, n) - 1
  {}

  // Core geometric equivalence for backward-shift deletion:
  // !InProbeRange(gap, hf, home) holds iff gap lies strictly between home and hf.
  lemma InProbeRangeEquiv(gap: nat, hf: nat, home: nat, n: nat)
    requires n >= 1 && gap < n && hf < n && home < n && gap != hf
    ensures !InProbeRange(gap, hf, home) <==> Dist(home, gap, n) < Dist(home, hf, n)
  {}

  // If b lies strictly on the cyclic path from a to c, then Dist(a, c) splits at b.
  lemma DistSplit(a: nat, b: nat, c: nat, n: nat)
    requires n >= 1 && a < n && b < n && c < n
    requires Dist(a, b, n) < Dist(a, c, n)
    ensures Dist(a, c, n) == Dist(a, b, n) + Dist(b, c, n)
  {}

  // Walking strictly from a to b stays strictly before c when b is before c.
  lemma ArcPrefix(a: nat, b: nat, c: nat, d: nat, n: nat)
    requires n >= 1 && a < n && b < n && c < n
    requires Dist(a, b, n) < Dist(a, c, n) && d < Dist(a, b, n)
    ensures d < Dist(a, c, n) && (a + d) % n != b && (a + d) % n != c
  {
    DistAdd(a, d, n);
  }

  // Loop-exit geometry for deleteAt: if i has a hole at gap (Dist(home, gap) < Dist(home, i))
  // and i was not yet visited in (gap, hf], then hf1 = NextIdx(hf, n) cannot be gap,
  // and if i != hf1 then hf1 also lies strictly on the path from home to i.
  lemma DeleteExitGeometry(gap: nat, hf: nat, i: nat, home: nat, n: nat)
    requires n >= 1 && gap < n && hf < n && i < n && home < n
    requires Dist(home, gap, n) < Dist(home, i, n)
    requires Dist(gap, i, n) > Dist(gap, hf, n)
    ensures NextIdx(hf, n) != gap
    ensures var hf1 := NextIdx(hf, n);
            i != hf1 ==> Dist(home, hf1, n) < Dist(home, i, n) && hf1 != gap
  {
    var hf1 := NextIdx(hf, n);
    DistSplit(home, gap, i, n);
    assert Dist(gap, hf, n) + 1 <= Dist(gap, i, n) < n;
    DistWrap(gap, hf, n);
    NextIdxMod(gap, Dist(gap, hf, n), n);
    DistAdd(gap, Dist(gap, hf, n) + 1, n);
    assert Dist(gap, hf1, n) == Dist(gap, hf, n) + 1;
    assert hf1 != gap;
    if i != hf1 {
      assert Dist(gap, hf1, n) < Dist(gap, i, n);
      var d := Dist(home, gap, n) + Dist(gap, hf1, n);
      assert d < Dist(home, i, n) < n;
      DistWrap(home, gap, n);
      DistWrap(gap, hf1, n);
      assert (home + d) % n == hf1 by {
        var q1 := (home + Dist(home, gap, n)) / n;
        assert home + Dist(home, gap, n) == q1 * n + gap;
        var q2 := (gap + Dist(gap, hf1, n)) / n;
        assert gap + Dist(gap, hf1, n) == q2 * n + hf1;
        assert home + d == (q1 + q2) * n + hf1;
        ModUnique(home + d, n, q1 + q2, hf1);
      }
      DistAdd(home, d, n);
    }
  }

  // -------------------------------------------------------------------------
  // 2. Slot array projection to a store sequence
  // -------------------------------------------------------------------------

  // Occupied elements in slot order 0..|slots|-1.
  function Live<T(!new)>(slots: seq<Option<T>>): seq<T>
    decreases |slots|
  {
    if |slots| == 0 then []
    else (if slots[0].Some? then [slots[0].v] else []) + Live(slots[1..])
  }

  // Occupied (slotIndex, element) pairs from `base` on.
  ghost function {:opaque} SlotPairs<T(!new)>(base: int, slots: seq<Option<T>>): seq<(int, T)>
    decreases |slots|
  {
    if |slots| == 0 then []
    else (if slots[0].Some? then [(base, slots[0].v)] else []) + SlotPairs(base + 1, slots[1..])
  }

  lemma SlotPairsUnfold<T(!new)>(base: int, slots: seq<Option<T>>)
    ensures SlotPairs(base, slots) ==
            (if |slots| == 0 then []
             else (if slots[0].Some? then [(base, slots[0].v)] else []) + SlotPairs(base + 1, slots[1..]))
  {
    assert SlotPairs(base, slots) ==
           (if |slots| == 0 then []
            else (if slots[0].Some? then [(base, slots[0].v)] else []) + SlotPairs(base + 1, slots[1..])) by {
      reveal SlotPairs();
    }
  }

  lemma LiveAppend<T(!new)>(a: seq<Option<T>>, b: seq<Option<T>>)
    ensures Live(a + b) == Live(a) + Live(b)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0] && (a + b)[1..] == a[1..] + b;
      LiveAppend(a[1..], b);
    }
  }

  lemma LiveSplit<T(!new)>(slots: seq<Option<T>>, i: nat)
    requires i < |slots|
    ensures Live(slots) == Live(slots[..i]) + Live([slots[i]]) + Live(slots[i + 1..])
  {
    assert slots == slots[..i] + [slots[i]] + slots[i + 1..];
    LiveAppend(slots[..i] + [slots[i]], slots[i + 1..]);
    LiveAppend(slots[..i], [slots[i]]);
  }

  lemma LiveSnoc<T(!new)>(slots: seq<Option<T>>, k: nat)
    requires k < |slots|
    ensures Live(slots[..k + 1]) == Live(slots[..k]) + (if slots[k].Some? then [slots[k].v] else [])
  {
    assert slots[..k + 1] == slots[..k] + [slots[k]];
    LiveAppend(slots[..k], [slots[k]]);
  }

  lemma LiveLengthBound<T(!new)>(slots: seq<Option<T>>)
    ensures |Live(slots)| <= |slots|
    ensures |Live(slots)| == |slots| <==> (forall i :: 0 <= i < |slots| ==> slots[i].Some?)
    decreases |slots|
  {
    if |slots| > 0 {
      LiveLengthBound(slots[1..]);
      if forall i :: 0 <= i < |slots| ==> slots[i].Some? {
        forall j | 0 <= j < |slots[1..]| ensures slots[1..][j].Some? {
          assert slots[1..][j] == slots[j + 1];
        }
      }
      if |Live(slots)| == |slots| {
        assert slots[0].Some?;
        assert |Live(slots[1..])| == |slots[1..]|;
        forall i | 0 <= i < |slots| ensures slots[i].Some? {
          if i > 0 {
            assert slots[i] == slots[1..][i - 1];
          }
        }
      }
    }
  }

  lemma LiveEmpty<T(!new)>(n: nat)
    ensures Live(seq(n, i => Option<T>.None)) == []
    decreases n
  {
    if n > 0 {
      assert seq(n, i => Option<T>.None)[1..] == seq(n - 1, i => Option<T>.None);
      LiveEmpty<T>(n - 1);
    }
  }

  lemma InLive<T(!new)>(slots: seq<Option<T>>, y: T)
    ensures y in Live(slots) <==> exists i :: 0 <= i < |slots| && slots[i] == Some(y)
    decreases |slots|
  {
    if |slots| > 0 {
      InLive(slots[1..], y);
      if y in Live(slots) {
        if slots[0] == Some(y) {
          assert slots[0] == Some(y);
        } else {
          assert y in Live(slots[1..]);
          var j: nat :| j < |slots[1..]| && slots[1..][j] == Some(y);
          assert slots[j + 1] == Some(y);
        }
      }
      if exists i :: 0 <= i < |slots| && slots[i] == Some(y) {
        var i: nat :| i < |slots| && slots[i] == Some(y);
        if i > 0 {
          assert slots[1..][i - 1] == Some(y);
        }
      }
    }
  }

  lemma LiveHas<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>, x: T)
    ensures Has(eq, Live(slots), x) <==>
            exists i :: 0 <= i < |slots| && slots[i].Some? && eq(slots[i].v, x)
    decreases |slots|
  {
    if |slots| > 0 {
      LiveHas(eq, slots[1..], x);
      var head := if slots[0].Some? then [slots[0].v] else [];
      FindConcat(eq, head, Live(slots[1..]), x);
      if Has(eq, Live(slots), x) {
        if Has(eq, head, x) {
          assert slots[0].Some? && eq(slots[0].v, x);
        } else {
          var j: nat :| j < |slots[1..]| && slots[1..][j].Some? && eq(slots[1..][j].v, x);
          assert slots[j + 1].Some? && eq(slots[j + 1].v, x);
        }
      }
      if exists i :: 0 <= i < |slots| && slots[i].Some? && eq(slots[i].v, x) {
        var i: nat :| i < |slots| && slots[i].Some? && eq(slots[i].v, x);
        if i == 0 {
          HasFromIndex(eq, head, 0, x);
        } else {
          assert slots[1..][i - 1].Some? && eq(slots[1..][i - 1].v, x);
        }
      }
    }
  }

  ghost predicate SlotDistinct<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>) {
    forall i, j :: 0 <= i < j < |slots| && slots[i].Some? && slots[j].Some? ==> !eq(slots[i].v, slots[j].v)
  }

  lemma SlotDistinctIsLive<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>)
    requires IsEq(eq) && SlotDistinct(eq, slots)
    ensures Distinct(eq, Live(slots))
    decreases |slots|
  {
    if |slots| > 0 {
      assert SlotDistinct(eq, slots[1..]) by {
        forall i, j | 0 <= i < j < |slots[1..]| && slots[1..][i].Some? && slots[1..][j].Some?
          ensures !eq(slots[1..][i].v, slots[1..][j].v)
        {
          assert slots[1..][i] == slots[i + 1] && slots[1..][j] == slots[j + 1];
        }
      }
      SlotDistinctIsLive(eq, slots[1..]);
      if slots[0].Some? {
        assert forall y :: y in Live(slots[1..]) ==> !Has(eq, [slots[0].v], y) by {
          forall y | y in Live(slots[1..])
            ensures !Has(eq, [slots[0].v], y)
          {
            InLive(slots[1..], y);
            var j: nat :| j < |slots[1..]| && slots[1..][j] == Some(y);
            assert slots[j + 1] == Some(y);
            if Has(eq, [slots[0].v], y) {
              assert eq(slots[0].v, y);
            }
          }
        }
        DistinctConcat(eq, [slots[0].v], Live(slots[1..]));
      }
    }
  }

  lemma LiveFindAt<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>, i: nat, x: T)
    requires IsEq(eq) && SlotDistinct(eq, slots) && i < |slots| && slots[i].Some? && eq(slots[i].v, x)
    ensures Find(eq, Live(slots), x) == Some(slots[i].v)
  {
    SlotDistinctIsLive(eq, slots);
    InLive(slots, slots[i].v);
    LiveHas(eq, slots, x);
    InClassIsFind(eq, Live(slots), x, slots[i].v);
  }

  lemma LiveUpdateNew<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>, i: nat, item: T)
    requires IsEq(eq) && SlotDistinct(eq, slots) && i < |slots| && slots[i].None?
    requires !Has(eq, Live(slots), item)
    ensures var s1 := slots[i := Some(item)];
            SlotDistinct(eq, s1) &&
            |Live(s1)| == |Live(slots)| + 1 &&
            (forall x :: Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x)))
  {
    var s1 := slots[i := Some(item)];
    LiveSplit(slots, i);
    LiveSplit(s1, i);
    assert s1[..i] == slots[..i] && s1[i + 1..] == slots[i + 1..];
    assert SlotDistinct(eq, s1) by {
      forall p, q | 0 <= p < q < |s1| && s1[p].Some? && s1[q].Some?
        ensures !eq(s1[p].v, s1[q].v)
      {
        if p == i {
          assert s1[p].v == item && s1[q] == slots[q];
          if eq(item, slots[q].v) {
            LiveHas(eq, slots, item);
          }
        } else if q == i {
          assert s1[p] == slots[p] && s1[q].v == item;
          if eq(slots[p].v, item) {
            LiveHas(eq, slots, item);
          }
        }
      }
    }
    forall x
      ensures Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x))
    {
      if eq(x, item) {
        LiveFindAt(eq, s1, i, x);
      } else {
        LiveHas(eq, slots, x);
        LiveHas(eq, s1, x);
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Some? && eq(slots[j].v, x);
          assert j != i && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
        }
      }
    }
  }

  lemma LiveUpdateReplace<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>, i: nat, item: T)
    requires IsEq(eq) && SlotDistinct(eq, slots) && i < |slots| && slots[i].Some? && eq(slots[i].v, item)
    ensures var s1 := slots[i := Some(item)];
            SlotDistinct(eq, s1) &&
            |Live(s1)| == |Live(slots)| &&
            (forall x :: Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x)))
  {
    var s1 := slots[i := Some(item)];
    LiveSplit(slots, i);
    LiveSplit(s1, i);
    assert s1[..i] == slots[..i] && s1[i + 1..] == slots[i + 1..];
    assert SlotDistinct(eq, s1) by {
      forall p, q | 0 <= p < q < |s1| && s1[p].Some? && s1[q].Some?
        ensures !eq(s1[p].v, s1[q].v)
      {
        if p == i && eq(item, slots[q].v) {
          assert eq(slots[i].v, slots[q].v);
        } else if q == i && eq(slots[p].v, item) {
          assert eq(slots[p].v, slots[i].v);
        }
      }
    }
    forall x
      ensures Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x))
    {
      if eq(x, item) {
        LiveFindAt(eq, s1, i, x);
      } else {
        LiveHas(eq, slots, x);
        LiveHas(eq, s1, x);
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Some? && eq(slots[j].v, x);
          assert j != i && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
        }
      }
    }
  }

  lemma LiveUpdateClear<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>, h: nat)
    requires IsEq(eq) && SlotDistinct(eq, slots) && h < |slots| && slots[h].Some?
    ensures var s1 := slots[h := None];
            SlotDistinct(eq, s1) &&
            |Live(s1)| == |Live(slots)| - 1 &&
            (forall x :: Find(eq, Live(s1), x) == (if eq(x, slots[h].v) then None else Find(eq, Live(slots), x)))
  {
    var s1 := slots[h := None];
    LiveSplit(slots, h);
    LiveSplit(s1, h);
    assert s1[..h] == slots[..h] && s1[h + 1..] == slots[h + 1..];
    forall x
      ensures Find(eq, Live(s1), x) == (if eq(x, slots[h].v) then None else Find(eq, Live(slots), x))
    {
      LiveHas(eq, slots, x);
      LiveHas(eq, s1, x);
      if eq(x, slots[h].v) {
        if Has(eq, Live(s1), x) {
          var j: nat :| j < |s1| && s1[j].Some? && eq(s1[j].v, x);
          assert j != h && slots[j] == s1[j] && eq(slots[j].v, slots[h].v);
        }
        FindSpec(eq, Live(s1), x);
      } else {
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Some? && eq(slots[j].v, x);
          assert j != h && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
        }
      }
    }
  }

  lemma LiveUpdateMove<T(!new)>(eq: (T, T) -> bool, slots: seq<Option<T>>, gap: nat, hf: nat)
    requires IsEq(eq) && SlotDistinct(eq, slots)
    requires gap < |slots| && hf < |slots| && gap != hf && slots[gap].None? && slots[hf].Some?
    ensures var s1 := slots[gap := slots[hf]][hf := None];
            SlotDistinct(eq, s1) &&
            |Live(s1)| == |Live(slots)| &&
            (forall x :: Find(eq, Live(s1), x) == Find(eq, Live(slots), x))
  {
    var sMid := slots[gap := slots[hf]];
    var s1 := sMid[hf := None];
    LiveSplit(slots, gap);
    LiveSplit(sMid, gap);
    assert sMid[..gap] == slots[..gap] && sMid[gap + 1..] == slots[gap + 1..];
    assert |Live(sMid)| == |Live(slots)| + 1;
    LiveSplit(sMid, hf);
    LiveSplit(s1, hf);
    assert s1[..hf] == sMid[..hf] && s1[hf + 1..] == sMid[hf + 1..];
    assert |Live(s1)| == |Live(sMid)| - 1 == |Live(slots)|;
    assert SlotDistinct(eq, s1) by {
      forall p, q | 0 <= p < q < |s1| && s1[p].Some? && s1[q].Some?
        ensures !eq(s1[p].v, s1[q].v)
      {
        var op := if p == gap then hf else p;
        var oq := if q == gap then hf else q;
        assert op != oq && slots[op] == s1[p] && slots[oq] == s1[q];
      }
    }
    forall x
      ensures Find(eq, Live(s1), x) == Find(eq, Live(slots), x)
    {
      LiveHas(eq, slots, x);
      LiveHas(eq, s1, x);
      if Has(eq, Live(slots), x) {
        var j: nat :| j < |slots| && slots[j].Some? && eq(slots[j].v, x);
        var j1 := if j == hf then gap else j;
        assert s1[j1] == slots[j];
        LiveFindAt(eq, slots, j, x);
        LiveFindAt(eq, s1, j1, x);
      } else {
        assert !Has(eq, Live(s1), x) by {
          if Has(eq, Live(s1), x) {
            var j1: nat :| j1 < |s1| && s1[j1].Some? && eq(s1[j1].v, x);
            var j := if j1 == gap then hf else j1;
            assert slots[j] == s1[j1];
          }
        }
        FindSpec(eq, Live(slots), x);
        FindSpec(eq, Live(s1), x);
      }
    }
  }

  // SlotPairs lemmas for Walk / All / Values.
  lemma SlotPairsLength<T(!new)>(base: int, slots: seq<Option<T>>)
    ensures |SlotPairs(base, slots)| == |Live(slots)|
    decreases |slots|
  {
    SlotPairsUnfold(base, slots);
    if |slots| > 0 {
      SlotPairsLength(base + 1, slots[1..]);
    }
  }

  lemma SlotPairsSplit<T(!new)>(base: int, slots: seq<Option<T>>, k: nat)
    requires k <= |slots|
    ensures SlotPairs(base, slots) == SlotPairs(base, slots[..k]) + SlotPairs(base + k, slots[k..])
    decreases k
  {
    SlotPairsUnfold(base, slots[..0]);
    if k > 0 {
      SlotPairsUnfold(base, slots);
      SlotPairsUnfold(base, slots[..k]);
      SlotPairsSplit(base + 1, slots[1..], k - 1);
      assert slots[..k][0] == slots[0];
      assert slots[1..][..k - 1] == slots[..k][1..];
      assert base + 1 + (k - 1) == base + k;
      assert slots[1..][k - 1..] == slots[k..];
      var L := SlotPairs(base + 1, slots[1..]);
      var M := SlotPairs(base + 1, slots[..k][1..]);
      var R := SlotPairs(base + k, slots[k..]);
      assert L == M + R;
    }
  }

  lemma SlotPairsAt<T(!new)>(base: int, slots: seq<Option<T>>, k: nat)
    requires k < |slots| && slots[k].Some?
    ensures |Live(slots[..k])| < |SlotPairs(base, slots)|
    ensures SlotPairs(base, slots)[|Live(slots[..k])|] == (base + k, slots[k].v)
  {
    SlotPairsSplit(base, slots, k);
    SlotPairsLength(base, slots[..k]);
    SlotPairsUnfold(base + k, slots[k..]);
    assert slots[k..][0] == slots[k];
  }

  // -------------------------------------------------------------------------
  // 3. Total probe distance (termination measure for backward-shift deletion)
  // -------------------------------------------------------------------------

  ghost function SlotDist<T(!new)>(slot: Option<T>, h: nat, i: nat, n: nat): nat
    requires n >= 1 && i < n
  {
    if slot.Some? then Dist(h % n, i, n) else 0
  }

  ghost function TotalDistPrefix<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>, k: nat): nat
    requires |slots| >= 1 && |hashes| == |slots| && k <= |slots|
    decreases k
  {
    if k == 0 then 0
    else TotalDistPrefix(slots, hashes, k - 1) + SlotDist(slots[k - 1], hashes[k - 1], k - 1, |slots|)
  }

  ghost function TotalDist<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>): nat
    requires |slots| >= 1 && |hashes| == |slots|
  {
    TotalDistPrefix(slots, hashes, |slots|)
  }

  lemma TotalDistUpdateOne<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>, idx: nat,
                                    newSlot: Option<T>, newHash: nat, k: nat)
    requires |slots| >= 1 && |hashes| == |slots| && idx < |slots| && k <= |slots|
    ensures var s1 := slots[idx := newSlot];
            var h1 := hashes[idx := newHash];
            TotalDistPrefix(s1, h1, k) + (if idx < k then SlotDist(slots[idx], hashes[idx], idx, |slots|) else 0) ==
            TotalDistPrefix(slots, hashes, k) + (if idx < k then SlotDist(newSlot, newHash, idx, |slots|) else 0)
    decreases k
  {
    if k > 0 {
      TotalDistUpdateOne(slots, hashes, idx, newSlot, newHash, k - 1);
    }
  }

  lemma TotalDistMoveDecreases<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>, gap: nat, hf: nat)
    requires |slots| >= 1 && |hashes| == |slots|
    requires gap < |slots| && hf < |slots| && gap != hf
    requires slots[gap].None? && slots[hf].Some?
    requires Dist(hashes[hf] % |slots|, gap, |slots|) < Dist(hashes[hf] % |slots|, hf, |slots|)
    ensures var s1 := slots[gap := slots[hf]][hf := None];
            var h1 := hashes[gap := hashes[hf]][hf := 0];
            TotalDist(s1, h1) < TotalDist(slots, hashes)
  {
    var n := |slots|;
    var sMid := slots[gap := slots[hf]];
    var hMid := hashes[gap := hashes[hf]];
    var s1 := sMid[hf := None];
    var h1 := hMid[hf := 0];
    TotalDistUpdateOne(slots, hashes, gap, slots[hf], hashes[hf], n);
    assert TotalDist(sMid, hMid) == TotalDist(slots, hashes) + Dist(hashes[hf] % n, gap, n);
    TotalDistUpdateOne(sMid, hMid, hf, None, 0, n);
    assert sMid[hf] == slots[hf] && hMid[hf] == hashes[hf];
    assert TotalDist(s1, h1) + Dist(hashes[hf] % n, hf, n) == TotalDist(sMid, hMid);
  }

  // -------------------------------------------------------------------------
  // 4. Open-addressing invariants & Scan cursor encoding
  // -------------------------------------------------------------------------

  ghost predicate HashesConsistent<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>, hash: (T) -> nat) {
    |hashes| == |slots| &&
    forall i :: 0 <= i < |slots| ==>
      (hashes[i] == 0 <==> slots[i].None?) &&
      (slots[i].Some? ==> hashes[i] == HashOf(hash, slots[i].v))
  }

  // Every slot strictly between an occupied slot's home and itself is occupied.
  ghost predicate NoHole<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>)
    requires |slots| >= 1 && |hashes| == |slots|
  {
    var n := |slots|;
    forall i, k {:trigger slots[i], slots[k]} ::
      0 <= i < n && 0 <= k < n && slots[i].Some? &&
      Dist(hashes[i] % n, k, n) < Dist(hashes[i] % n, i, n) ==>
        slots[k].Some?
  }

  // Single-hole invariant maintained across backward-shift deletion.
  ghost predicate NoHoleExcept<T(!new)>(slots: seq<Option<T>>, hashes: seq<nat>, gap: nat, hf: nat)
    requires |slots| >= 1 && |hashes| == |slots| && gap < |slots| && hf < |slots|
  {
    var n := |slots|;
    slots[gap].None? &&
    (forall k {:trigger slots[k]} :: 0 <= k < n && 0 < Dist(gap, k, n) <= Dist(gap, hf, n) ==> slots[k].Some?) &&
    (forall i, k {:trigger slots[i], slots[k]} ::
      0 <= i < n && 0 <= k < n && slots[i].Some? &&
      Dist(hashes[i] % n, k, n) < Dist(hashes[i] % n, i, n) ==>
        slots[k].Some? || (k == gap && Dist(gap, i, n) > Dist(gap, hf, n)))
  }

  // Scan cursor packing matching Go's scan.go: (uint64(gen) << 32) | uint64(uint32(pos)).
  const SHIFT32: nat := 0x1_0000_0000
  const DEFAULT_SCAN_COUNT: nat := 10

  function EncodeCursor(gen: nat, pos: nat): nat
    requires pos < SHIFT32
  {
    (gen % SHIFT32) * SHIFT32 + pos
  }

  function CursorGen(cursor: nat): nat {
    (cursor / SHIFT32) % SHIFT32
  }

  function CursorPos(cursor: nat): nat {
    cursor % SHIFT32
  }

  lemma CursorRoundTrip(gen: nat, pos: nat)
    requires pos < SHIFT32
    ensures CursorGen(EncodeCursor(gen, pos)) == gen % SHIFT32
    ensures CursorPos(EncodeCursor(gen, pos)) == pos
  {
    var g := gen % SHIFT32;
    assert EncodeCursor(gen, pos) == g * SHIFT32 + pos;
    ModUnique(g * SHIFT32 + pos, SHIFT32, g, pos);
    assert (g * SHIFT32 + pos) / SHIFT32 == g;
  }

  // -------------------------------------------------------------------------
  // 5. The auto-growing open-addressed hash table
  // -------------------------------------------------------------------------

  class HashGrow<T(!new)> {
    const eq: (T, T) -> bool
    const hash: (T) -> nat
    const satNum: nat
    const satDen: nat
    var slots: seq<Option<T>>
    var hashes: seq<nat>
    var size: nat
    var length: nat
    var generation: nat

    constructor(eq: (T, T) -> bool, hash: (T) -> nat, n: nat, satNum: nat, satDen: nat)
      requires Keying(eq, hash) && n >= 5 && satDen > 0
      ensures this.eq == eq && this.hash == hash
      ensures size == n && length == 0 && generation == 0
      ensures this.satNum == (if satNum == 0 then 1 else satNum)
      ensures this.satDen == (if satNum == 0 then 2 else satDen)
      ensures Valid() && Store() == []
    {
      this.eq := eq;
      this.hash := hash;
      if satNum == 0 {
        this.satNum := 1;
        this.satDen := 2;
      } else {
        this.satNum := satNum;
        this.satDen := satDen;
      }
      this.size := n;
      this.length := 0;
      this.generation := 0;
      this.slots := seq(n, i => Option<T>.None);
      this.hashes := seq(n, i => 0);
      new;
      LiveEmpty<T>(n);
    }

    ghost predicate Valid()
      reads this
    {
      Keying(eq, hash) &&
      satNum > 0 && satDen > 0 &&
      size >= 5 &&
      |slots| == size &&
      HashesConsistent(slots, hashes, hash) &&
      length == |Live(slots)| &&
      SlotDistinct(eq, slots) &&
      NoHole(slots, hashes)
    }

    ghost function Store(): seq<T>
      reads this
    {
      Live(slots)
    }

    // Helper: check whether load factor strictly exceeds saturationThreshold.
    predicate OverThreshold()
      reads this
    {
      length * satDen > size * satNum
    }

    // Go's probe(rh, item): single linear-probe walk.
    method Probe(rh: nat, item: T) returns (slot: int, found: bool)
      requires Valid() && rh == HashOf(hash, item)
      ensures found <==> Has(eq, Store(), item)
      ensures found ==>
                0 <= slot < size &&
                slots[slot].Some? &&
                hashes[slot] == rh &&
                eq(slots[slot].v, item) &&
                Find(eq, Store(), item) == Some(slots[slot].v)
      ensures !found && slot >= 0 ==>
                slot < size &&
                slots[slot].None? &&
                (forall k {:trigger slots[k]} :: 0 <= k < size && Dist(rh % size, k, size) < Dist(rh % size, slot, size) ==> slots[k].Some?)
      ensures slot < 0 ==> !found && length == size
    {
      var h0 := rh % size;
      var h := h0;
      var probes: nat := 0;
      while probes < size
        invariant 0 <= probes <= size
        invariant h == (h0 + probes) % size
        invariant forall k {:trigger slots[k]} :: 0 <= k < size && Dist(h0, k, size) < probes ==> slots[k].Some? && !eq(slots[k].v, item)
        decreases size - probes
      {
        DistAdd(h0, probes, size);
        assert Dist(h0, h, size) == probes;
        var stored := hashes[h];
        if stored == 0 {
          assert slots[h].None?;
          assert !Has(eq, Store(), item) by {
            LiveHas(eq, slots, item);
            if Has(eq, Store(), item) {
              var i: nat :| i < size && slots[i].Some? && eq(slots[i].v, item);
              HashOfAgrees(eq, hash, slots[i].v, item);
              assert hashes[i] % size == h0;
              if Dist(h0, i, size) < probes {
                assert !eq(slots[i].v, item);
              } else if Dist(h0, i, size) == probes {
                DistWrap(h0, i, size);
                assert i == h;
              } else {
                assert Dist(hashes[i] % size, h, size) < Dist(hashes[i] % size, i, size);
                assert slots[h].Some?;
              }
            }
          }
          return h as int, false;
        }
        if stored == rh && eq(slots[h].v, item) {
          LiveHas(eq, slots, item);
          LiveFindAt(eq, slots, h, item);
          return h as int, true;
        }
        assert !eq(slots[h].v, item) by {
          if eq(slots[h].v, item) {
            HashOfAgrees(eq, hash, slots[h].v, item);
            assert stored == rh;
          }
        }
        forall k | 0 <= k < size && Dist(h0, k, size) < probes + 1
          ensures slots[k].Some? && !eq(slots[k].v, item)
        {
          if Dist(h0, k, size) == probes {
            DistWrap(h0, k, size);
            assert k == h;
          }
        }
        NextIdxMod(h0, probes, size);
        h := NextIdx(h, size);
        probes := probes + 1;
      }
      assert forall i :: 0 <= i < size ==> slots[i].Some? && !eq(slots[i].v, item);
      LiveLengthBound(slots);
      LiveHas(eq, slots, item);
      return -1, false;
    }

    // Go's insertNewItem(rh, item): place into an empty slot or replace an equal
    // element; returns (false, false) iff the table is completely full and item is absent.
    method InsertNewItem(rh: nat, item: T) returns (placed: bool, added: bool)
      modifies this
      requires Valid() && rh == HashOf(hash, item)
      ensures Valid() && size == old(size) && generation == old(generation)
      ensures placed <==> Has(eq, old(Store()), item) || old(length) < old(size)
      ensures !placed ==> slots == old(slots) && hashes == old(hashes) && length == old(length) && !added
      ensures placed ==>
                (added <==> !Has(eq, old(Store()), item)) &&
                length == old(length) + (if added then 1 else 0) &&
                (forall x :: Find(eq, Store(), x) ==
                  (if eq(x, item) then Some(item) else Find(eq, old(Store()), x)))
    {
      var h0 := rh % size;
      var hh := h0;
      var probes: nat := 0;
      while probes < size
        invariant Valid() && size == old(size) && slots == old(slots) && hashes == old(hashes) && length == old(length) && generation == old(generation)
        invariant 0 <= probes <= size
        invariant hh == (h0 + probes) % size
        invariant forall k {:trigger slots[k]} :: 0 <= k < size && Dist(h0, k, size) < probes ==> slots[k].Some? && !eq(slots[k].v, item)
        decreases size - probes
      {
        DistAdd(h0, probes, size);
        assert Dist(h0, hh, size) == probes;
        if hashes[hh] == 0 {
          assert !Has(eq, Store(), item) by {
            LiveHas(eq, slots, item);
            if Has(eq, Store(), item) {
              var i: nat :| i < size && slots[i].Some? && eq(slots[i].v, item);
              HashOfAgrees(eq, hash, slots[i].v, item);
              assert hashes[i] % size == h0;
              if Dist(h0, i, size) < probes {
                assert !eq(slots[i].v, item);
              } else if Dist(h0, i, size) == probes {
                DistWrap(h0, i, size);
                assert i == hh;
              } else {
                assert Dist(hashes[i] % size, hh, size) < Dist(hashes[i] % size, i, size);
                assert slots[hh].Some?;
              }
            }
          }
          LiveLengthBound(slots);
          LiveUpdateNew(eq, slots, hh, item);
          slots := slots[hh := Some(item)];
          hashes := hashes[hh := rh];
          length := length + 1;
          return true, true;
        }
        if hashes[hh] == rh && eq(slots[hh].v, item) {
          LiveHas(eq, slots, item);
          LiveUpdateReplace(eq, slots, hh, item);
          slots := slots[hh := Some(item)];
          hashes := hashes[hh := rh];
          return true, false;
        }
        assert !eq(slots[hh].v, item) by {
          if eq(slots[hh].v, item) {
            HashOfAgrees(eq, hash, slots[hh].v, item);
          }
        }
        forall k | 0 <= k < size && Dist(h0, k, size) < probes + 1
          ensures slots[k].Some? && !eq(slots[k].v, item)
        {
          if Dist(h0, k, size) == probes {
            DistWrap(h0, k, size);
            assert k == hh;
          }
        }
        NextIdxMod(h0, probes, size);
        hh := NextIdx(hh, size);
        probes := probes + 1;
      }
      assert forall i :: 0 <= i < size ==> slots[i].Some? && !eq(slots[i].v, item);
      LiveLengthBound(slots);
      LiveHas(eq, slots, item);
      return false, false;
    }

    // Go's grow(): double size, re-insert every live element in old index order,
    // and bump generation.
    method {:vcs_split_on_every_assert} Grow()
      modifies this
      requires Valid()
      ensures Valid()
      ensures size == 2 * old(size)
      ensures length == old(length) && length < size
      ensures generation == old(generation) + 1
      ensures forall x :: Find(eq, Store(), x) == Find(eq, old(Store()), x)
    {
      var oldSlots := slots;
      var oldHashes := hashes;
      var oldSize := size;
      ghost var oldLen := length;
      LiveLengthBound(oldSlots);
      assert oldLen <= oldSize;
      size := oldSize * 2;
      length := 0;
      slots := seq(size, i => Option<T>.None);
      hashes := seq(size, i => 0);
      LiveEmpty<T>(size);

      var i: nat := 0;
      while i < oldSize
        invariant Valid()
        invariant size == 2 * oldSize && generation == old(generation)
        invariant 0 <= i <= oldSize
        invariant length == |Live(oldSlots[..i])| && length <= i && length < size
        invariant forall x :: Find(eq, Store(), x) == Find(eq, Live(oldSlots[..i]), x)
        decreases oldSize - i
      {
        LiveSnoc(oldSlots, i);
        if oldHashes[i] != 0 {
          assert oldSlots[i].Some?;
          var item := oldSlots[i].v;
          var rh := oldHashes[i];
          assert !Has(eq, Store(), item) by {
            FindSpec(eq, Store(), item);
            FindSpec(eq, Live(oldSlots[..i]), item);
            LiveHas(eq, oldSlots[..i], item);
            if Has(eq, Live(oldSlots[..i]), item) {
              var j: nat :| j < i && oldSlots[j].Some? && eq(oldSlots[j].v, item);
              assert !eq(oldSlots[j].v, oldSlots[i].v);
            }
          }
          var placed, added := InsertNewItem(rh, item);
          assert placed && added;
          forall x
            ensures Find(eq, Store(), x) == Find(eq, Live(oldSlots[..i + 1]), x)
          {
            FindConcat(eq, Live(oldSlots[..i]), [item], x);
            if eq(x, item) {
              assert !Has(eq, Live(oldSlots[..i]), x) by {
                HasEquiv(eq, Live(oldSlots[..i]), x, item);
                FindSpec(eq, Live(oldSlots[..i]), item);
              }
              IndexOfIs(eq, [item], x, 0);
              FindSpec(eq, [item], x);
            } else {
              assert !Has(eq, [item], x);
              FindSpec(eq, [item], x);
              FindSpec(eq, Live(oldSlots[..i]), x);
            }
          }
        } else {
          assert oldSlots[i].None?;
          assert Live(oldSlots[..i + 1]) == Live(oldSlots[..i]);
        }
        i := i + 1;
      }
      assert oldSlots[..oldSize] == oldSlots;
      generation := generation + 1;
    }

    // Go's Insert: retry once after Grow if completely full, then Grow if
    // load factor strictly exceeds saturationThreshold.
    method Insert(item: T) returns (added: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, old(Store()), x))
      ensures added <==> !Has(eq, old(Store()), item)
      ensures length == old(length) + (if added then 1 else 0)
    {
      var rh := HashOf(hash, item);
      var placed: bool;
      placed, added := InsertNewItem(rh, item);
      if !placed {
        Grow();
        FindSpec(eq, Store(), item);
        FindSpec(eq, old(Store()), item);
        placed, added := InsertNewItem(rh, item);
        assert placed;
      }
      if OverThreshold() {
        Grow();
      }
    }

    // Go's Search.
    method Search(find: T) returns (rv: Option<T>)
      requires Valid()
      ensures rv == Find(eq, Store(), find)
    {
      if length == 0 {
        FindSpec(eq, Store(), find);
        return None;
      }
      var rh := HashOf(hash, find);
      var slot, found := Probe(rh, find);
      if found {
        return Some(slots[slot].v);
      }
      FindSpec(eq, Store(), find);
      return None;
    }

    // Go's deleteAt(h): clear slot h and repair the probe cluster via
    // backward-shift deletion.
    method {:vcs_split_on_every_assert} DeleteAt(h: nat)
      modifies this
      requires Valid() && h < size && slots[h].Some?
      ensures Valid() && size == old(size) && generation == old(generation)
      ensures length == old(length) - 1
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, old(slots[h].v)) then None else Find(eq, old(Store()), x))
    {
      ghost var oldVal := slots[h].v;
      LiveUpdateClear(eq, slots, h);
      hashes := hashes[h := 0];
      slots := slots[h := None];
      length := length - 1;

      var gap: nat := h;
      var hf: nat := h;
      assert NoHoleExcept(slots, hashes, gap, hf) by {
        forall i, k | 0 <= i < size && 0 <= k < size && slots[i].Some? &&
                      Dist(hashes[i] % size, k, size) < Dist(hashes[i] % size, i, size)
          ensures slots[k].Some? || (k == gap && Dist(gap, i, size) > Dist(gap, hf, size))
        {
          if k != h {
            assert slots[k] == old(slots[k]);
          } else {
            assert i != h && Dist(gap, i, size) > 0;
          }
        }
      }

      while true
        invariant size == old(size) && generation == old(generation)
        invariant |slots| == size && HashesConsistent(slots, hashes, hash)
        invariant length == |Live(slots)| && length == old(length) - 1
        invariant SlotDistinct(eq, slots)
        invariant gap < size && hf < size
        invariant NoHoleExcept(slots, hashes, gap, hf)
        invariant forall x :: Find(eq, Store(), x) ==
                        (if eq(x, oldVal) then None else Find(eq, old(Store()), x))
        decreases TotalDist(slots, hashes), Rem(hf, gap, size)
      {
        var hf1 := NextIdx(hf, size);
        if hashes[hf1] == 0 {
          assert slots[hf1].None?;
          // Prove full NoHole upon exit.
          assert NoHole(slots, hashes) by {
            forall i, k | 0 <= i < size && 0 <= k < size && slots[i].Some? &&
                          Dist(hashes[i] % size, k, size) < Dist(hashes[i] % size, i, size)
              ensures slots[k].Some?
            {
              if !slots[k].Some? {
                var home := hashes[i] % size;
                assert k == gap && Dist(gap, i, size) > Dist(gap, hf, size);
                assert i != hf1;
                DeleteExitGeometry(gap, hf, i, home, size);
                assert Dist(home, hf1, size) < Dist(home, i, size) && hf1 != gap;
                assert slots[hf1].Some? || hf1 == gap;
              }
            }
          }
          break;
        }
        assert slots[hf1].Some?;
        assert hf1 != gap;
        var home := hashes[hf1] % size;
        InProbeRangeEquiv(gap, hf1, home, size);
        if !InProbeRange(gap, hf1, home) {
          // Move element at hf1 into gap; TotalDist strictly decreases.
          assert Dist(home, gap, size) < Dist(home, hf1, size);
          ghost var oldSlotsLoop := slots;
          ghost var oldHashesLoop := hashes;
          TotalDistMoveDecreases(slots, hashes, gap, hf1);
          LiveUpdateMove(eq, slots, gap, hf1);
          slots := slots[gap := slots[hf1]][hf1 := None];
          hashes := hashes[gap := hashes[hf1]][hf1 := 0];
          ghost var oldGap := gap;
          gap := hf1;
          hf := hf1;
          assert NoHoleExcept(slots, hashes, gap, hf) by {
            forall i, k | 0 <= i < size && 0 <= k < size && slots[i].Some? &&
                          Dist(hashes[i] % size, k, size) < Dist(hashes[i] % size, i, size)
              ensures slots[k].Some? || (k == gap && Dist(gap, i, size) > Dist(gap, hf, size))
            {
              if i == oldGap {
                assert hashes[i] % size == home;
                assert Dist(home, k, size) < Dist(home, oldGap, size) < Dist(home, hf1, size);
                assert k != oldGap && k != hf1;
                assert oldSlotsLoop[k].Some?;
                assert slots[k] == oldSlotsLoop[k];
              } else {
                assert i != hf1 && oldSlotsLoop[i] == slots[i] && oldHashesLoop[i] == hashes[i];
                if k == oldGap {
                  assert slots[oldGap].Some?;
                } else if k == hf1 {
                  assert k == gap && Dist(gap, i, size) > 0;
                } else {
                  assert oldSlotsLoop[k].Some?;
                  assert slots[k] == oldSlotsLoop[k];
                }
              }
            }
          }
        } else {
          // Do not move hf1: Rem strictly decreases and (gap, hf1] is all occupied.
          assert Dist(home, hf1, size) <= Dist(home, gap, size);
          DistNextRem(hf, gap, size);
          DistWrap(gap, hf, size);
          NextIdxMod(gap, Dist(gap, hf, size), size);
          assert Dist(gap, hf, size) + 1 < size by {
            if Dist(gap, hf, size) + 1 >= size {
              assert Dist(gap, hf, size) == size - 1;
              assert (gap + size) % size == gap by {
                ModUnique(gap + size, size, 1, gap);
              }
              assert hf1 == gap;
            }
          }
          DistAdd(gap, Dist(gap, hf, size) + 1, size);
          assert Dist(gap, hf1, size) == Dist(gap, hf, size) + 1;
          hf := hf1;
          assert NoHoleExcept(slots, hashes, gap, hf) by {
            forall k | 0 <= k < size && 0 < Dist(gap, k, size) <= Dist(gap, hf, size)
              ensures slots[k].Some?
            {
              if Dist(gap, k, size) == Dist(gap, hf, size) {
                DistWrap(gap, k, size);
                DistWrap(gap, hf, size);
                assert k == hf;
              }
            }
            forall i, k | 0 <= i < size && 0 <= k < size && slots[i].Some? &&
                          Dist(hashes[i] % size, k, size) < Dist(hashes[i] % size, i, size)
              ensures slots[k].Some? || (k == gap && Dist(gap, i, size) > Dist(gap, hf, size))
            {
              if !slots[k].Some? {
                assert k == gap;
                if i == hf1 {
                  assert Dist(home, gap, size) < Dist(home, hf1, size);
                } else {
                  assert Dist(gap, i, size) != Dist(gap, hf1, size) by {
                    if Dist(gap, i, size) == Dist(gap, hf1, size) {
                      DistWrap(gap, i, size);
                      DistWrap(gap, hf1, size);
                    }
                  }
                }
              }
            }
          }
        }
      }
    }

    // Go's Delete.
    method Delete(find: T) returns (found: bool)
      modifies this
      requires Valid()
      ensures Valid() && size == old(size) && generation == old(generation)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, find) then None else Find(eq, old(Store()), x))
      ensures found <==> Has(eq, old(Store()), find)
      ensures length == old(length) - (if found then 1 else 0)
    {
      if length == 0 {
        FindSpec(eq, Store(), find);
        forall x | eq(x, find) ensures Find(eq, Store(), x) == None {
          FindSpec(eq, Store(), x);
        }
        return false;
      }
      var rh := HashOf(hash, find);
      var slot, ok := Probe(rh, find);
      if ok {
        ghost var target := slots[slot].v;
        assert eq(target, find);
        DeleteAt(slot as nat);
        forall x
          ensures Find(eq, Store(), x) == (if eq(x, find) then None else Find(eq, old(Store()), x))
        {
          assert eq(x, target) <==> eq(x, find);
        }
        return true;
      }
      forall x | eq(x, find)
        ensures Find(eq, Store(), x) == None
      {
        HasEquiv(eq, Store(), find, x);
        FindSpec(eq, Store(), x);
      }
      return false;
    }

    // -------------------------------------------------------------------------
    // Single-probe compound operations (upsert.go)
    // -------------------------------------------------------------------------

    // Go's placeNew(slot, rh, item): insert a known-absent item at probed empty
    // slot (or grow and re-probe if slot < 0), then grow if over threshold.
    method PlaceNew(slot0: int, rh: nat, item: T)
      modifies this
      requires Valid() && rh == HashOf(hash, item) && !Has(eq, Store(), item)
      requires slot0 < 0 ==> length == size
      requires slot0 >= 0 ==>
                 slot0 < size && slots[slot0].None? &&
                 (forall k {:trigger slots[k]} :: 0 <= k < size && Dist(rh % size, k, size) < Dist(rh % size, slot0, size) ==> slots[k].Some?)
      ensures Valid()
      ensures length == old(length) + 1
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, old(Store()), x))
    {
      var slot := slot0;
      if slot < 0 {
        Grow();
        var s, found := Probe(rh, item);
        assert !found && s >= 0 by {
          FindSpec(eq, Store(), item);
          FindSpec(eq, old(Store()), item);
        }
        slot := s;
      }
      LiveUpdateNew(eq, slots, slot as nat, item);
      slots := slots[slot as nat := Some(item)];
      hashes := hashes[slot as nat := rh];
      length := length + 1;
      if OverThreshold() {
        Grow();
      }
    }

    // Go's Upsert: single-probe insert-or-replace returning previous element.
    method Upsert(item: T) returns (oldVal: Option<T>, replaced: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures replaced <==> Has(eq, old(Store()), item)
      ensures oldVal == Find(eq, old(Store()), item)
      ensures length == old(length) + (if replaced then 0 else 1)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(item) else Find(eq, old(Store()), x))
    {
      var rh := HashOf(hash, item);
      var slot, found := Probe(rh, item);
      if found {
        oldVal := Some(slots[slot].v);
        LiveUpdateReplace(eq, slots, slot as nat, item);
        slots := slots[slot as nat := Some(item)];
        return oldVal, true;
      }
      FindSpec(eq, Store(), item);
      PlaceNew(slot, rh, item);
      return None, false;
    }

    // Go's GetOrInsert: return existing element without mutation, or insert on miss.
    method GetOrInsert(item: T) returns (existing: T, found: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures found <==> Has(eq, old(Store()), item)
      ensures found ==>
                slots == old(slots) && hashes == old(hashes) &&
                size == old(size) && length == old(length) && generation == old(generation) &&
                Some(existing) == Find(eq, old(Store()), item)
      ensures !found ==>
                existing == item &&
                length == old(length) + 1 &&
                (forall x :: Find(eq, Store(), x) ==
                  (if eq(x, item) then Some(item) else Find(eq, old(Store()), x)))
    {
      var rh := HashOf(hash, item);
      var slot, ok := Probe(rh, item);
      if ok {
        return slots[slot].v, true;
      }
      PlaceNew(slot, rh, item);
      return item, false;
    }

    // Go's Remove: single-probe delete returning removed element.
    method Remove(find: T) returns (removed: Option<T>, found: bool)
      modifies this
      requires Valid()
      ensures Valid() && size == old(size) && generation == old(generation)
      ensures found <==> Has(eq, old(Store()), find)
      ensures removed == Find(eq, old(Store()), find)
      ensures length == old(length) - (if found then 1 else 0)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, find) then None else Find(eq, old(Store()), x))
    {
      if length == 0 {
        FindSpec(eq, Store(), find);
        forall x | eq(x, find) ensures Find(eq, Store(), x) == None {
          FindSpec(eq, Store(), x);
        }
        return None, false;
      }
      var rh := HashOf(hash, find);
      var slot, ok := Probe(rh, find);
      if ok {
        var r := slots[slot].v;
        DeleteAt(slot as nat);
        forall x
          ensures Find(eq, Store(), x) == (if eq(x, find) then None else Find(eq, old(Store()), x))
        {
          assert eq(x, r) <==> eq(x, find);
        }
        return Some(r), true;
      }
      FindSpec(eq, Store(), find);
      forall x | eq(x, find) ensures Find(eq, Store(), x) == None {
        HasEquiv(eq, Store(), find, x);
        FindSpec(eq, Store(), x);
      }
      return None, false;
    }

    // Go's UpsertFunc: single-probe read-modify-write under Go's contract that
    // fn's result belongs to item's equivalence class (and therefore hashes identically).
    method UpsertFunc(item: T, fn: (T, bool) -> T) returns (res: T)
      modifies this
      requires Valid()
      requires forall e, f :: eq(fn(e, f), item)
      ensures Valid()
      ensures Has(eq, old(Store()), item) ==>
                Find(eq, old(Store()), item).Some? &&
                res == fn(Find(eq, old(Store()), item).v, true) &&
                length == old(length)
      ensures !Has(eq, old(Store()), item) ==>
                res == fn(item, false) &&
                length == old(length) + 1
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, item) then Some(res) else Find(eq, old(Store()), x))
    {
      var rh := HashOf(hash, item);
      var slot, found := Probe(rh, item);
      if found {
        var v := fn(slots[slot].v, true);
        assert eq(v, item) && eq(slots[slot].v, v);
        HashOfAgrees(eq, hash, v, item);
        LiveUpdateReplace(eq, slots, slot as nat, v);
        slots := slots[slot as nat := Some(v)];
        forall x
          ensures Find(eq, Store(), x) == (if eq(x, item) then Some(v) else Find(eq, old(Store()), x))
        {
          assert eq(x, v) <==> eq(x, item);
        }
        return v;
      }
      var v := fn(item, false);
      assert eq(v, item);
      HashOfAgrees(eq, hash, v, item);
      HasEquiv(eq, Store(), item, v);
      PlaceNew(slot, rh, v);
      forall x
        ensures Find(eq, Store(), x) == (if eq(x, item) then Some(v) else Find(eq, old(Store()), x))
      {
        assert eq(x, v) <==> eq(x, item);
      }
      return v;
    }

    // Panic-atomicity of UpsertFunc: when fn aborts (returns None), nothing has
    // been written and no growth has occurred.
    method UpsertFuncMayAbort(item: T, fn: (T, bool) -> Option<T>) returns (res: Option<T>)
      modifies this
      requires Valid()
      requires forall e, f :: fn(e, f).Some? ==> eq(fn(e, f).v, item)
      ensures Valid()
      ensures res.None? ==>
                slots == old(slots) && hashes == old(hashes) &&
                size == old(size) && length == old(length) && generation == old(generation)
      ensures res.Some? ==>
                (forall x :: Find(eq, Store(), x) ==
                  (if eq(x, item) then Some(res.v) else Find(eq, old(Store()), x)))
    {
      var rh := HashOf(hash, item);
      var slot, found := Probe(rh, item);
      if found {
        var ov := fn(slots[slot].v, true);
        if ov.None? {
          return None;
        }
        var v := ov.v;
        HashOfAgrees(eq, hash, v, item);
        LiveUpdateReplace(eq, slots, slot as nat, v);
        slots := slots[slot as nat := Some(v)];
        forall x
          ensures Find(eq, Store(), x) == (if eq(x, item) then Some(v) else Find(eq, old(Store()), x))
        {
          assert eq(x, v) <==> eq(x, item);
        }
        return Some(v);
      }
      var ov := fn(item, false);
      if ov.None? {
        return None;
      }
      var v := ov.v;
      HashOfAgrees(eq, hash, v, item);
      HasEquiv(eq, Store(), item, v);
      PlaceNew(slot, rh, v);
      forall x
        ensures Find(eq, Store(), x) == (if eq(x, item) then Some(v) else Find(eq, old(Store()), x))
      {
        assert eq(x, v) <==> eq(x, item);
      }
      return Some(v);
    }

    // -------------------------------------------------------------------------
    // Cursor-based Scan (scan.go)
    // -------------------------------------------------------------------------

    method Scan(cursor: nat, count: int) returns (items: seq<T>, next: nat)
      requires Valid() && size < SHIFT32
      ensures var c: nat := if count <= 0 then DEFAULT_SCAN_COUNT else count as nat;
              var pos: nat := if cursor != 0 && CursorGen(cursor) == generation % SHIFT32 then CursorPos(cursor) else 0;
              if length == 0 || pos >= size then
                items == [] && next == 0
              else
                var end := if pos + c > size then size else pos + c;
                items == Live(slots[pos..end]) &&
                next == (if end >= size then 0 else EncodeCursor(generation, end))
    {
      if length == 0 {
        return [], 0;
      }
      var c: nat := if count <= 0 then DEFAULT_SCAN_COUNT else count as nat;
      var pos: nat := 0;
      if cursor != 0 {
        if CursorGen(cursor) == generation % SHIFT32 {
          pos := CursorPos(cursor);
        }
      }
      if pos >= size {
        return [], 0;
      }
      var end: nat := if pos + c > size then size else pos + c;
      items := [];
      var i := pos;
      while i < end
        invariant pos <= i <= end
        invariant items == Live(slots[pos..i])
        decreases end - i
      {
        assert slots[pos..i + 1] == slots[pos..i] + [slots[i]];
        LiveAppend(slots[pos..i], [slots[i]]);
        if hashes[i] != 0 {
          items := items + [slots[i].v];
        }
        i := i + 1;
      }
      if end >= size {
        return items, 0;
      }
      return items, EncodeCursor(generation, end);
    }

    // Full Scan of a quiescent table terminates and yields Store() exactly.
    method ScanFullCoverage(count: int) returns (all: seq<T>)
      requires Valid() && size < SHIFT32
      ensures all == Store()
    {
      if length == 0 {
        var batch, next := Scan(0, count);
        assert batch == [] && next == 0;
        return [];
      }
      var c: nat := if count <= 0 then DEFAULT_SCAN_COUNT else count as nat;
      all := [];
      var cursor: nat := 0;
      var pos: nat := 0;
      var done := false;
      while !done
        invariant 0 <= pos <= size
        invariant done ==> pos == size
        invariant !done ==> pos < size && cursor == (if pos == 0 then 0 else EncodeCursor(generation, pos))
        invariant all == Live(slots[..pos])
        decreases (if done then 0 else size - pos)
      {
        if pos > 0 {
          CursorRoundTrip(generation, pos);
          assert cursor >= pos > 0;
        }
        var batch, next := Scan(cursor, count);
        var end := if pos + c > size then size else pos + c;
        assert batch == Live(slots[pos..end]);
        assert slots[..end] == slots[..pos] + slots[pos..end];
        LiveAppend(slots[..pos], slots[pos..end]);
        all := all + batch;
        pos := end;
        cursor := next;
        if next == 0 {
          done := true;
        } else {
          assert end < size && end > 0;
        }
      }
      assert slots[..size] == slots;
    }

    // Stale-generation restart: a cursor from an earlier generation restarts at 0.
    method ScanRestartsOnStaleGen(staleGen: nat, oldPos: nat, count: int) returns (items: seq<T>, next: nat)
      requires Valid() && size < SHIFT32 && oldPos < SHIFT32
      requires staleGen % SHIFT32 != generation % SHIFT32
      ensures var c: nat := if count <= 0 then DEFAULT_SCAN_COUNT else count as nat;
              if length == 0 then items == [] && next == 0
              else
                var end := if c > size then size else c;
                items == Live(slots[0..end]) &&
                next == (if end >= size then 0 else EncodeCursor(generation, end))
    {
      var cur := EncodeCursor(staleGen, oldPos);
      CursorRoundTrip(staleGen, oldPos);
      items, next := Scan(cur, count);
    }

    // -------------------------------------------------------------------------
    // Queries, Truncate, Equal, Clone, Batches, Walk / Iterators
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

    // Go's Truncate: clears slots and bumps generation so in-flight Scan cursors restart.
    method Truncate()
      modifies this
      requires Valid()
      ensures Valid() && length == 0 && Store() == [] && size == old(size)
      ensures generation == old(generation) + 1
    {
      slots := seq(size, i => Option<T>.None);
      hashes := seq(size, i => 0);
      length := 0;
      generation := generation + 1;
      LiveEmpty<T>(size);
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
      return Live(slots);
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

    method Equal(other: HashGrow<T>) returns (rv: bool)
      requires Valid() && other.Valid() && other.eq == eq
      ensures rv <==> (forall x :: Has(eq, Store(), x) <==> Has(eq, other.Store(), x))
    {
      SlotDistinctIsLive(eq, slots);
      SlotDistinctIsLive(eq, other.slots);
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

    method Clone() returns (dup: HashGrow<T>)
      requires Valid()
      ensures fresh(dup) && dup.Valid()
      ensures dup.eq == eq && dup.hash == hash && dup.satNum == satNum && dup.satDen == satDen
      ensures dup.slots == slots && dup.hashes == hashes && dup.size == size
      ensures dup.length == length && dup.generation == generation && dup.Store() == Store()
      ensures this.Valid() && Store() == old(Store())
    {
      dup := new HashGrow<T>(eq, hash, size, satNum, satDen);
      dup.slots := slots;
      dup.hashes := hashes;
      dup.length := length;
      dup.generation := generation;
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

    method InsertSlice(items: seq<T>) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures changed <==> |Store()| > |old(Store())|
      ensures forall x :: Find(eq, Store(), x) ==
                      (if Has(eq, items, x) then LastEq(eq, items, x) else Find(eq, old(Store()), x))
    {
      changed := false;
      var k := 0;
      while k < |items|
        invariant Valid()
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
      ensures Valid()
      ensures changed <==> |Store()| > |old(Store())|
      ensures forall x :: Find(eq, Store(), x) ==
                      (if Has(eq, items, x) then LastEq(eq, items, x) else Find(eq, old(Store()), x))
    {
      changed := InsertSlice(items);
    }

    method DeleteSlice(items: seq<T>) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid() && size == old(size) && generation == old(generation)
      ensures changed <==> |Store()| < |old(Store())|
      ensures forall x :: Has(eq, items, x) ==> Find(eq, Store(), x) == None
      ensures forall x :: !Has(eq, items, x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
    {
      changed := false;
      var k := 0;
      while k < |items|
        invariant Valid() && size == old(size) && generation == old(generation)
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
      ensures Valid() && size == old(size) && generation == old(generation)
      ensures forall x :: Marked(eq, old(Store()), fx, x) ==> Find(eq, Store(), x) == None
      ensures forall x :: !Marked(eq, old(Store()), fx, x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
      ensures changed <==> exists y {:trigger y in old(Store())} :: y in old(Store()) && fx(y)
    {
      SlotDistinctIsLive(eq, slots);
      var doomed := Select(Live(slots), fx);
      SelectDistinct(eq, old(Store()), fx);
      changed := false;
      var k := 0;
      while k < |doomed|
        invariant Valid() && size == old(size) && generation == old(generation)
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

    method Walk(fx: (int, T) -> bool) returns (completed: bool, visited: nat)
      requires Valid()
      ensures slots == old(slots) && hashes == old(hashes) && length == old(length)
      ensures var ps := SlotPairs(0, slots);
              completed <==> (forall j :: 0 <= j < |ps| ==> fx(ps[j].0, ps[j].1))
      ensures visited == NumCalled(SlotPairs(0, slots), fx)
    {
      completed := true;
      visited := 0;
      ghost var ps := SlotPairs(0, slots);
      SlotPairsLength(0, slots);
      var ii: nat := 0;
      while ii < size
        invariant slots == old(slots) && hashes == old(hashes) && length == old(length)
        invariant ps == SlotPairs(0, slots)
        invariant 0 <= ii <= size
        invariant visited == |Live(slots[..ii])| && visited <= |ps|
        invariant forall j :: 0 <= j < visited ==> fx(ps[j].0, ps[j].1)
        decreases size - ii
      {
        LiveSnoc(slots, ii);
        if hashes[ii] != 0 {
          SlotPairsAt(0, slots, ii);
          if !fx(ii as int, slots[ii].v) {
            assert ps[visited] == (ii as int, slots[ii].v);
            NumCalledAt(ps, fx, visited);
            return false, visited + 1;
          }
          visited := visited + 1;
        }
        ii := ii + 1;
      }
      assert slots[..size] == slots;
      NumCalledAll(ps, fx);
    }

    method All(accept: (int, T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |SlotPairs(0, slots)| ==>
                         accept(SlotPairs(0, slots)[j].0, SlotPairs(0, slots)[j].1))
      ensures slots == old(slots) && hashes == old(hashes) && length == old(length)
    {
      var completed, visited := Walk(accept);
      done := completed;
    }

    method Values(accept: (T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |SlotPairs(0, slots)| ==>
                         accept(SlotPairs(0, slots)[j].1))
      ensures slots == old(slots) && hashes == old(hashes) && length == old(length)
    {
      var completed, visited := Walk((b: int, v: T) => accept(v));
      done := completed;
    }
  }
}
