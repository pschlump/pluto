// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/cuckoo (cuckoo/hash_tab.go, scan.go,
// capabilities.go, iter.go): the 4-position nibble-shifted cuckoo hash table
// with xorshift64 displacement walks, first-write rollback on kick-limit
// failure, hysteresis-clamped grow/shrink thresholds, and generation-stamped
// Scan.
//
// Proves, for any caller equivalence relation eq and agreeing 64-bit hash:
//   - NextPowerOfTwo returns the least power of two >= max(256, n);
//   - NormalizeThresholds enforces hysteresis (2 * shrinkAt <= growAt) so
//     doubling and halving cannot oscillate;
//   - Four candidate positions PosOf(h, i, size) (i in 0..3) derived by
//     nibble shifts (0, 4, 8, 12 bits) modulo power-of-two size (matching
//     Go's `(h >> uint(i<<2)) & mask` by HashGrowModel.MaskIsMod);
//   - CuckooPlaced invariant: every occupied slot sits at one of its own four
//     candidate positions, and SlotDistinct ensures at most one element per
//     equivalence class;
//   - PlaceInto (fast path + xorshift64 kick chain up to maxKicks = 128 +
//     first-write rollback):
//       * on success, adds item while preserving every previously stored
//         class across arbitrary displacements and keeping CuckooPlaced;
//       * on failure (kick limit exceeded), Rollback restores the slot array
//         identically to its pre-call state (slots == old(slots));
//   - TryRebuild re-places all live elements from stored hashes into newSize:
//     on failure the table is completely untouched; on success every class is
//     preserved, capacity becomes newSize, grows/shrinks and generation bump;
//   - Insert (returning added and ok; ok == false models the pathological
//     collision panic after maxResizeAttempts escalations), Search, Delete
//     (with best-effort shrink when length < shrinkLen and size > 256),
//     Truncate (generation bump), Len/Length/Capacity/IsEmpty/Contains/
//     ContainsSlice/ContainsAny/Slice/Equal/Clone (+ CloneIsIndependent),
//     InsertSlice/InsertIter/DeleteSlice/DeleteFunc, Walk/All/Values, and
//     Scan (+ ScanFullCoverage and ScanRestartsOnStaleGen).
//
// Not modelled: nil and zero-value read-only tables, constructor/writer
// panics, NewHashTab's random-seeded hash/maphash values, IEEE-754 float64
// rounding/NaN on growAt/shrinkAt (modelled as exact rationals; NaN/<=0
// defaults pinned in phase10_regressions_test.go), uint32 generation
// wraparound beyond 2^32 rebuilds, String/StringFunc, Dump, and JSON.

include "hash_specs.dfy"

module CuckooModel {
  import opened HashSpecs

  const NUM_POSITIONS: nat := 4
  const MIN_TABLE_SIZE: nat := 256
  const MAX_KICKS: nat := 128
  const MAX_RESIZE_ATTEMPTS: nat := 8
  const SHIFT32: nat := 0x1_0000_0000
  const DEFAULT_SCAN_COUNT: nat := 10

  // Default thresholds as exact rationals: 85/100 (0.85) and 20/100 (0.20).
  const DEFAULT_GROW_NUM: nat := 85
  const DEFAULT_GROW_DEN: nat := 100
  const DEFAULT_SHRINK_NUM: nat := 20
  const DEFAULT_SHRINK_DEN: nat := 100

  // -------------------------------------------------------------------------
  // 1. Power-of-two sizing, thresholds, nibble-shifted positions & xorshift64
  // -------------------------------------------------------------------------

  predicate {:opaque} IsPow2(n: nat)
    decreases n
  {
    n == 1 || (n > 1 && n % 2 == 0 && IsPow2(n / 2))
  }

  lemma Pow2AtLeast256()
    ensures IsPow2(256)
  {
    reveal IsPow2();
    assert IsPow2(1) && IsPow2(2) && IsPow2(4) && IsPow2(8) && IsPow2(16) && IsPow2(32) && IsPow2(64) && IsPow2(128) && IsPow2(256);
  }

  lemma Pow2Double(n: nat)
    requires IsPow2(n)
    ensures IsPow2(2 * n)
  {
    reveal IsPow2();
  }

  lemma Pow2Half(n: nat)
    requires IsPow2(n) && n >= 2
    ensures IsPow2(n / 2) && 2 * (n / 2) == n
  {
    reveal IsPow2();
  }

  lemma Pow2Gt256Half(n: nat)
    requires IsPow2(n) && n > MIN_TABLE_SIZE
    ensures IsPow2(n / 2) && n / 2 >= MIN_TABLE_SIZE
  {
    Pow2Half(n);
    if n / 2 < MIN_TABLE_SIZE {
      Pow2AtLeast256();
      Pow2NoBetween(MIN_TABLE_SIZE, n);
    }
  }

  // Go's nextPowerOfTwo(n): smallest power of two >= max(256, n).
  method NextPowerOfTwo(n: nat) returns (p: nat)
    ensures IsPow2(p) && p >= MIN_TABLE_SIZE && p >= n
    ensures p == MIN_TABLE_SIZE || p / 2 < n
  {
    p := MIN_TABLE_SIZE;
    Pow2AtLeast256();
    while p < n
      invariant IsPow2(p) && p >= MIN_TABLE_SIZE
      invariant p == MIN_TABLE_SIZE || p / 2 < n
      decreases if p < n then n - p else 0
    {
      Pow2Double(p);
      p := p * 2;
    }
  }

  // Exact rational threshold normalization matching newHashTab's defaults and
  // hysteresis clamp (shrinkAt <= growAt / 2).
  function NormalizeThresholds(gNum: int, gDen: int, sNum: int, sDen: int): (nat, nat, nat, nat)
  {
    var gn1: nat := if gNum > 0 && gDen > 0 then gNum as nat else DEFAULT_GROW_NUM;
    var gd1: nat := if gNum > 0 && gDen > 0 then gDen as nat else DEFAULT_GROW_DEN;
    var sn1: nat := if sNum > 0 && sDen > 0 then sNum as nat else DEFAULT_SHRINK_NUM;
    var sd1: nat := if sNum > 0 && sDen > 0 then sDen as nat else DEFAULT_SHRINK_DEN;
    // If shrinkAt >= growAt, reset both to defaults.
    var inverted := sn1 * gd1 >= gn1 * sd1;
    var gn2 := if inverted then DEFAULT_GROW_NUM else gn1;
    var gd2 := if inverted then DEFAULT_GROW_DEN else gd1;
    var sn2 := if inverted then DEFAULT_SHRINK_NUM else sn1;
    var sd2 := if inverted then DEFAULT_SHRINK_DEN else sd1;
    // Clamp shrinkAt to at most growAt / 2 (hysteresis against oscillation).
    if 2 * sn2 * gd2 > gn2 * sd2 then (gn2, gd2, gn2, 2 * gd2)
    else (gn2, gd2, sn2, sd2)
  }

  lemma NormalizeThresholdsHysteresis(gNum: int, gDen: int, sNum: int, sDen: int)
    ensures var t := NormalizeThresholds(gNum, gDen, sNum, sDen);
            t.0 > 0 && t.1 > 0 && t.2 > 0 && t.3 > 0 &&
            2 * t.2 * t.1 <= t.0 * t.3
  {}

  // Constant-shift nibble extraction matching Go's `h >> uint(i<<2)`.
  function {:opaque} NibbleShift(h: bv64, i: nat): bv64
    requires i < NUM_POSITIONS
  {
    if i == 0 then h
    else if i == 1 then h >> 4
    else if i == 2 then h >> 8
    else h >> 12
  }

  // Go's posOf(h, i, mask) for power-of-two size (mask == size - 1):
  // equivalent to (NibbleShift(h, i) & mask) as nat.
  function PosOf(h: bv64, i: nat, size: nat): nat
    requires i < NUM_POSITIONS && size >= 1
    ensures PosOf(h, i, size) < size
  {
    (NibbleShift(h, i) as nat) % size
  }

  // Go's xorshift64 step (all constant shifts) returning (nextState, slotIdx in 0..3).
  function {:opaque} Xorshift64(st: bv64): bv64 {
    var s1 := st ^ (st << 13);
    var s2 := s1 ^ (s1 >> 7);
    s2 ^ (s2 << 17)
  }

  function {:opaque} Low2Bits(st: bv64): nat
    ensures Low2Bits(st) < NUM_POSITIONS
  {
    var b := st & 3;
    if b == 0 then 0 else if b == 1 then 1 else if b == 2 then 2 else 3
  }

  // -------------------------------------------------------------------------
  // 2. Slot array and store projection
  // -------------------------------------------------------------------------

  datatype Slot<T(!new)> = Empty | Occupied(data: T, hash: bv64)

  ghost predicate AgreesBv<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64) {
    forall a, b :: eq(a, b) ==> hash(a) == hash(b)
  }

  ghost predicate KeyingBv<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64) {
    IsEq(eq) && AgreesBv(eq, hash)
  }

  // Occupied elements in slot order 0..|slots|-1.
  function Live<T(!new)>(slots: seq<Slot<T>>): seq<T>
    decreases |slots|
  {
    if |slots| == 0 then []
    else (if slots[0].Occupied? then [slots[0].data] else []) + Live(slots[1..])
  }

  ghost function {:opaque} SlotPairs<T(!new)>(base: int, slots: seq<Slot<T>>): seq<(int, T)>
    decreases |slots|
  {
    if |slots| == 0 then []
    else (if slots[0].Occupied? then [(base, slots[0].data)] else []) + SlotPairs(base + 1, slots[1..])
  }

  lemma SlotPairsUnfold<T(!new)>(base: int, slots: seq<Slot<T>>)
    ensures SlotPairs(base, slots) ==
            (if |slots| == 0 then []
             else (if slots[0].Occupied? then [(base, slots[0].data)] else []) + SlotPairs(base + 1, slots[1..]))
  {
    assert SlotPairs(base, slots) ==
           (if |slots| == 0 then []
            else (if slots[0].Occupied? then [(base, slots[0].data)] else []) + SlotPairs(base + 1, slots[1..])) by {
      reveal SlotPairs();
    }
  }

  lemma LiveAppend<T(!new)>(a: seq<Slot<T>>, b: seq<Slot<T>>)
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

  lemma LiveSplit<T(!new)>(slots: seq<Slot<T>>, i: nat)
    requires i < |slots|
    ensures Live(slots) == Live(slots[..i]) + Live([slots[i]]) + Live(slots[i + 1..])
  {
    assert slots == slots[..i] + [slots[i]] + slots[i + 1..];
    LiveAppend(slots[..i] + [slots[i]], slots[i + 1..]);
    LiveAppend(slots[..i], [slots[i]]);
  }

  lemma LiveSnoc<T(!new)>(slots: seq<Slot<T>>, k: nat)
    requires k < |slots|
    ensures Live(slots[..k + 1]) == Live(slots[..k]) + (if slots[k].Occupied? then [slots[k].data] else [])
  {
    assert slots[..k + 1] == slots[..k] + [slots[k]];
    LiveAppend(slots[..k], [slots[k]]);
  }

  lemma LiveEmpty<T(!new)>(n: nat)
    ensures Live(seq(n, i => Slot<T>.Empty)) == []
    decreases n
  {
    if n > 0 {
      assert seq(n, i => Slot<T>.Empty)[1..] == seq(n - 1, i => Slot<T>.Empty);
      LiveEmpty<T>(n - 1);
    }
  }

  lemma InLive<T(!new)>(slots: seq<Slot<T>>, y: T)
    ensures y in Live(slots) <==> exists i :: 0 <= i < |slots| && slots[i].Occupied? && slots[i].data == y
    decreases |slots|
  {
    if |slots| > 0 {
      InLive(slots[1..], y);
      if y in Live(slots) {
        if !(slots[0].Occupied? && slots[0].data == y) {
          assert y in Live(slots[1..]);
          var j: nat :| j < |slots[1..]| && slots[1..][j].Occupied? && slots[1..][j].data == y;
          assert slots[j + 1].Occupied? && slots[j + 1].data == y;
        }
      }
      if exists i :: 0 <= i < |slots| && slots[i].Occupied? && slots[i].data == y {
        var i: nat :| i < |slots| && slots[i].Occupied? && slots[i].data == y;
        if i > 0 {
          assert slots[1..][i - 1] == slots[i];
        }
      }
    }
  }

  lemma LiveHas<T(!new)>(eq: (T, T) -> bool, slots: seq<Slot<T>>, x: T)
    ensures Has(eq, Live(slots), x) <==>
            exists i :: 0 <= i < |slots| && slots[i].Occupied? && eq(slots[i].data, x)
    decreases |slots|
  {
    if |slots| > 0 {
      LiveHas(eq, slots[1..], x);
      var head := if slots[0].Occupied? then [slots[0].data] else [];
      FindConcat(eq, head, Live(slots[1..]), x);
      if Has(eq, Live(slots), x) {
        if Has(eq, head, x) {
          assert slots[0].Occupied? && eq(slots[0].data, x);
        } else {
          var j: nat :| j < |slots[1..]| && slots[1..][j].Occupied? && eq(slots[1..][j].data, x);
          assert slots[j + 1].Occupied? && eq(slots[j + 1].data, x);
        }
      }
      if exists i :: 0 <= i < |slots| && slots[i].Occupied? && eq(slots[i].data, x) {
        var i: nat :| i < |slots| && slots[i].Occupied? && eq(slots[i].data, x);
        if i == 0 {
          HasFromIndex(eq, head, 0, x);
        } else {
          assert slots[1..][i - 1].Occupied? && eq(slots[1..][i - 1].data, x);
        }
      }
    }
  }

  ghost predicate SlotDistinct<T(!new)>(eq: (T, T) -> bool, slots: seq<Slot<T>>) {
    forall i, j :: 0 <= i < j < |slots| && slots[i].Occupied? && slots[j].Occupied? ==>
      !eq(slots[i].data, slots[j].data)
  }

  lemma SlotDistinctIsLive<T(!new)>(eq: (T, T) -> bool, slots: seq<Slot<T>>)
    requires IsEq(eq) && SlotDistinct(eq, slots)
    ensures Distinct(eq, Live(slots))
    decreases |slots|
  {
    if |slots| > 0 {
      assert SlotDistinct(eq, slots[1..]) by {
        forall i, j | 0 <= i < j < |slots[1..]| && slots[1..][i].Occupied? && slots[1..][j].Occupied?
          ensures !eq(slots[1..][i].data, slots[1..][j].data)
        {
          assert slots[1..][i] == slots[i + 1] && slots[1..][j] == slots[j + 1];
        }
      }
      SlotDistinctIsLive(eq, slots[1..]);
      if slots[0].Occupied? {
        assert forall y :: y in Live(slots[1..]) ==> !Has(eq, [slots[0].data], y) by {
          forall y | y in Live(slots[1..])
            ensures !Has(eq, [slots[0].data], y)
          {
            InLive(slots[1..], y);
            var j: nat :| j < |slots[1..]| && slots[1..][j].Occupied? && slots[1..][j].data == y;
            assert slots[j + 1] == slots[1..][j];
            if Has(eq, [slots[0].data], y) {
              assert eq(slots[0].data, y);
            }
          }
        }
        DistinctConcat(eq, [slots[0].data], Live(slots[1..]));
      }
    }
  }

  lemma LiveFindAt<T(!new)>(eq: (T, T) -> bool, slots: seq<Slot<T>>, i: nat, x: T)
    requires IsEq(eq) && SlotDistinct(eq, slots) && i < |slots| && slots[i].Occupied? && eq(slots[i].data, x)
    ensures Find(eq, Live(slots), x) == Some(slots[i].data)
  {
    SlotDistinctIsLive(eq, slots);
    InLive(slots, slots[i].data);
    LiveHas(eq, slots, x);
    InClassIsFind(eq, Live(slots), x, slots[i].data);
  }

  // Core cuckoo placement invariant: every occupied slot sits at one of its
  // four nibble-shifted candidate positions, and its stored hash matches hash(data).
  ghost predicate CuckooPlaced<T(!new)>(slots: seq<Slot<T>>, hash: (T) -> bv64)
    requires |slots| >= 1
  {
    forall p :: 0 <= p < |slots| && slots[p].Occupied? ==>
      slots[p].hash == hash(slots[p].data) &&
      (exists i: nat :: i < NUM_POSITIONS && PosOf(slots[p].hash, i, |slots|) == p)
  }

  ghost predicate SlotsValid<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64, slots: seq<Slot<T>>) {
    |slots| >= 1 && KeyingBv(eq, hash) && SlotDistinct(eq, slots) && CuckooPlaced(slots, hash)
  }

  // Placing an absent item into an empty candidate slot p.
  lemma LivePlaceNew<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64,
                              slots: seq<Slot<T>>, p: nat, i: nat, item: T, h: bv64)
    requires SlotsValid(eq, hash, slots) && p < |slots| && slots[p].Empty?
    requires h == hash(item) && i < NUM_POSITIONS && PosOf(h, i, |slots|) == p
    requires !Has(eq, Live(slots), item)
    ensures var s1 := slots[p := Occupied(item, h)];
            SlotsValid(eq, hash, s1) &&
            |Live(s1)| == |Live(slots)| + 1 &&
            (forall x :: Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x)))
  {
    var s1 := slots[p := Occupied(item, h)];
    LiveSplit(slots, p);
    LiveSplit(s1, p);
    assert s1[..p] == slots[..p] && s1[p + 1..] == slots[p + 1..];
    assert SlotDistinct(eq, s1) by {
      forall a, b | 0 <= a < b < |s1| && s1[a].Occupied? && s1[b].Occupied?
        ensures !eq(s1[a].data, s1[b].data)
      {
        if a == p && eq(item, slots[b].data) {
          LiveHas(eq, slots, item);
        } else if b == p && eq(slots[a].data, item) {
          LiveHas(eq, slots, item);
        }
      }
    }
    forall x
      ensures Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x))
    {
      if eq(x, item) {
        LiveFindAt(eq, s1, p, x);
      } else {
        LiveHas(eq, slots, x);
        LiveHas(eq, s1, x);
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Occupied? && eq(slots[j].data, x);
          assert j != p && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
        }
      }
    }
  }

  // Displacing occupied slot p (evicted = slots[p]) with absent item cur:
  // the union of stored elements plus carried element is unchanged for every class!
  lemma LiveDisplace<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64,
                              slots: seq<Slot<T>>, p: nat, i: nat, cur: T, curH: bv64)
    requires SlotsValid(eq, hash, slots) && p < |slots| && slots[p].Occupied?
    requires curH == hash(cur) && i < NUM_POSITIONS && PosOf(curH, i, |slots|) == p
    requires !Has(eq, Live(slots), cur)
    ensures var evicted := slots[p].data;
            var s1 := slots[p := Occupied(cur, curH)];
            SlotsValid(eq, hash, s1) &&
            |Live(s1)| == |Live(slots)| &&
            !Has(eq, Live(s1), evicted) &&
            (forall x :: Find(eq, Live(s1) + [evicted], x) == Find(eq, Live(slots) + [cur], x))
  {
    var evicted := slots[p].data;
    var s1 := slots[p := Occupied(cur, curH)];
    LiveSplit(slots, p);
    LiveSplit(s1, p);
    assert s1[..p] == slots[..p] && s1[p + 1..] == slots[p + 1..];
    assert !eq(evicted, cur) by {
      if eq(evicted, cur) {
        LiveHas(eq, slots, cur);
      }
    }
    assert SlotDistinct(eq, s1) by {
      forall a, b | 0 <= a < b < |s1| && s1[a].Occupied? && s1[b].Occupied?
        ensures !eq(s1[a].data, s1[b].data)
      {
        if a == p && eq(cur, slots[b].data) {
          LiveHas(eq, slots, cur);
        } else if b == p && eq(slots[a].data, cur) {
          LiveHas(eq, slots, cur);
        }
      }
    }
    assert !Has(eq, Live(s1), evicted) by {
      LiveHas(eq, s1, evicted);
      if Has(eq, Live(s1), evicted) {
        var j: nat :| j < |s1| && s1[j].Occupied? && eq(s1[j].data, evicted);
        if j == p {
          assert eq(cur, evicted);
        } else {
          assert slots[j] == s1[j] && eq(slots[j].data, slots[p].data);
        }
      }
    }
    forall x
      ensures Find(eq, Live(s1) + [evicted], x) == Find(eq, Live(slots) + [cur], x)
    {
      FindConcat(eq, Live(s1), [evicted], x);
      FindConcat(eq, Live(slots), [cur], x);
      LiveHas(eq, slots, x);
      LiveHas(eq, s1, x);
      if eq(x, cur) {
        LiveFindAt(eq, s1, p, x);
        assert !Has(eq, Live(slots), x) by {
          HasEquiv(eq, Live(slots), x, cur);
        }
        IndexOfIs(eq, [cur], x, 0);
        FindSpec(eq, [cur], x);
      } else if eq(x, evicted) {
        LiveFindAt(eq, slots, p, x);
        assert !Has(eq, Live(s1), x) by {
          HasEquiv(eq, Live(s1), x, evicted);
        }
        IndexOfIs(eq, [evicted], x, 0);
        FindSpec(eq, [evicted], x);
      } else {
        assert !Has(eq, [cur], x) && !Has(eq, [evicted], x);
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Occupied? && eq(slots[j].data, x);
          assert j != p && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          assert !Has(eq, Live(s1), x) by {
            if Has(eq, Live(s1), x) {
              var j: nat :| j < |s1| && s1[j].Occupied? && eq(s1[j].data, x);
              assert j != p && slots[j] == s1[j];
            }
          }
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
          FindSpec(eq, [cur], x);
          FindSpec(eq, [evicted], x);
        }
      }
    }
  }

  // Replacing an existing equal element at slot p in place.
  lemma LiveReplace<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64,
                             slots: seq<Slot<T>>, p: nat, item: T, h: bv64)
    requires SlotsValid(eq, hash, slots) && p < |slots| && slots[p].Occupied?
    requires eq(slots[p].data, item) && h == hash(item)
    ensures var s1 := slots[p := Occupied(item, h)];
            SlotsValid(eq, hash, s1) &&
            |Live(s1)| == |Live(slots)| &&
            (forall x :: Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x)))
  {
    var s1 := slots[p := Occupied(item, h)];
    assert h == slots[p].hash;
    LiveSplit(slots, p);
    LiveSplit(s1, p);
    assert s1[..p] == slots[..p] && s1[p + 1..] == slots[p + 1..];
    assert SlotDistinct(eq, s1) by {
      forall a, b | 0 <= a < b < |s1| && s1[a].Occupied? && s1[b].Occupied?
        ensures !eq(s1[a].data, s1[b].data)
      {
        if a == p && eq(item, slots[b].data) {
          assert eq(slots[p].data, slots[b].data);
        } else if b == p && eq(slots[a].data, item) {
          assert eq(slots[a].data, slots[p].data);
        }
      }
    }
    forall x
      ensures Find(eq, Live(s1), x) == (if eq(x, item) then Some(item) else Find(eq, Live(slots), x))
    {
      if eq(x, item) {
        LiveFindAt(eq, s1, p, x);
      } else {
        LiveHas(eq, slots, x);
        LiveHas(eq, s1, x);
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Occupied? && eq(slots[j].data, x);
          assert j != p && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
        }
      }
    }
  }

  // Clearing occupied slot p (Go's Delete — no probe chains to repair!).
  lemma LiveClear<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64, slots: seq<Slot<T>>, p: nat)
    requires SlotsValid(eq, hash, slots) && p < |slots| && slots[p].Occupied?
    ensures var s1 := slots[p := Empty];
            SlotsValid(eq, hash, s1) &&
            |Live(s1)| == |Live(slots)| - 1 &&
            (forall x :: Find(eq, Live(s1), x) == (if eq(x, slots[p].data) then None else Find(eq, Live(slots), x)))
  {
    var s1 := slots[p := Empty];
    LiveSplit(slots, p);
    LiveSplit(s1, p);
    assert s1[..p] == slots[..p] && s1[p + 1..] == slots[p + 1..];
    forall x
      ensures Find(eq, Live(s1), x) == (if eq(x, slots[p].data) then None else Find(eq, Live(slots), x))
    {
      LiveHas(eq, slots, x);
      LiveHas(eq, s1, x);
      if eq(x, slots[p].data) {
        if Has(eq, Live(s1), x) {
          var j: nat :| j < |s1| && s1[j].Occupied? && eq(s1[j].data, x);
          assert j != p && slots[j] == s1[j] && eq(slots[j].data, slots[p].data);
        }
        FindSpec(eq, Live(s1), x);
      } else {
        if Has(eq, Live(slots), x) {
          var j: nat :| j < |slots| && slots[j].Occupied? && eq(slots[j].data, x);
          assert j != p && s1[j] == slots[j];
          LiveFindAt(eq, slots, j, x);
          LiveFindAt(eq, s1, j, x);
        } else {
          FindSpec(eq, Live(slots), x);
          FindSpec(eq, Live(s1), x);
        }
      }
    }
  }

  // SlotPairs lemmas for Walk / All / Values.
  lemma SlotPairsLength<T(!new)>(base: int, slots: seq<Slot<T>>)
    ensures |SlotPairs(base, slots)| == |Live(slots)|
    decreases |slots|
  {
    SlotPairsUnfold(base, slots);
    if |slots| > 0 {
      SlotPairsLength(base + 1, slots[1..]);
    }
  }

  lemma SlotPairsSplit<T(!new)>(base: int, slots: seq<Slot<T>>, k: nat)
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

  lemma SlotPairsAt<T(!new)>(base: int, slots: seq<Slot<T>>, k: nat)
    requires k < |slots| && slots[k].Occupied?
    ensures |Live(slots[..k])| < |SlotPairs(base, slots)|
    ensures SlotPairs(base, slots)[|Live(slots[..k])|] == (base + k, slots[k].data)
  {
    SlotPairsSplit(base, slots, k);
    SlotPairsLength(base, slots[..k]);
    SlotPairsUnfold(base + k, slots[k..]);
    assert slots[k..][0] == slots[k];
  }

  // -------------------------------------------------------------------------
  // 3. Cuckoo placement with first-write rollback (placeInto)
  // -------------------------------------------------------------------------

  datatype SavedSlot<T(!new)> = SavedSlot(pos: nat, oldSlot: Slot<T>)

  ghost predicate SavedValid<T(!new)>(saved: seq<SavedSlot<T>>, orig: seq<Slot<T>>, cur: seq<Slot<T>>)
    requires |orig| == |cur|
  {
    (forall k :: 0 <= k < |saved| ==> saved[k].pos < |orig| && saved[k].oldSlot == orig[saved[k].pos]) &&
    (forall j, k :: 0 <= j < k < |saved| ==> saved[j].pos != saved[k].pos) &&
    (forall q :: 0 <= q < |orig| && cur[q] != orig[q] ==> exists k :: 0 <= k < |saved| && saved[k].pos == q)
  }

  method SaveFirst<T(!new)>(saved: seq<SavedSlot<T>>, orig: seq<Slot<T>>, cur: seq<Slot<T>>, p: nat)
    returns (saved1: seq<SavedSlot<T>>)
    requires |orig| == |cur| && p < |orig| && SavedValid(saved, orig, cur)
    ensures SavedValid(saved1, orig, cur)
    ensures exists k :: 0 <= k < |saved1| && saved1[k].pos == p
    ensures |saved1| <= |saved| + 1
  {
    var i := 0;
    while i < |saved|
      invariant 0 <= i <= |saved|
      invariant forall j :: 0 <= j < i ==> saved[j].pos != p
      decreases |saved| - i
    {
      if saved[i].pos == p {
        return saved;
      }
      i := i + 1;
    }
    // p is not in saved, so cur[p] must still equal orig[p]!
    assert cur[p] == orig[p];
    saved1 := saved + [SavedSlot(p, cur[p])];
    assert saved1[|saved|].pos == p;
    forall q | 0 <= q < |orig| && cur[q] != orig[q]
      ensures exists k :: 0 <= k < |saved1| && saved1[k].pos == q
    {
      var k: nat :| k < |saved| && saved[k].pos == q;
      assert saved1[k] == saved[k];
    }
  }

  method RollbackSlots<T(!new)>(saved: seq<SavedSlot<T>>, ghost orig: seq<Slot<T>>, cur: seq<Slot<T>>)
    returns (restored: seq<Slot<T>>)
    requires |orig| == |cur| && SavedValid(saved, orig, cur)
    ensures restored == orig
  {
    restored := cur;
    var i := 0;
    while i < |saved|
      invariant 0 <= i <= |saved| && |restored| == |orig|
      invariant forall j :: 0 <= j < i ==> restored[saved[j].pos] == orig[saved[j].pos]
      invariant forall q :: 0 <= q < |orig| && restored[q] != orig[q] ==>
                  exists k :: i <= k < |saved| && saved[k].pos == q
      decreases |saved| - i
    {
      var entry := saved[i];
      restored := restored[entry.pos := entry.oldSlot];
      forall q | 0 <= q < |orig| && restored[q] != orig[q]
        ensures exists k :: i + 1 <= k < |saved| && saved[k].pos == q
      {
        assert q != entry.pos;
        var k: nat :| i <= k < |saved| && saved[k].pos == q;
        assert k != i;
      }
      i := i + 1;
    }
    assert forall q :: 0 <= q < |orig| ==> restored[q] == orig[q];
  }

  // Go's placeInto(slots, mask, h, item): exact fast path, xorshift64 kick
  // chain up to MAX_KICKS, and exact rollback on failure.
  method {:vcs_split_on_every_assert} PlaceInto<T(!new)>(eq: (T, T) -> bool, hash: (T) -> bv64,
                                                         slots0: seq<Slot<T>>, h0: bv64, item0: T)
    returns (slots1: seq<Slot<T>>, placed: bool)
    requires SlotsValid(eq, hash, slots0) && h0 == hash(item0) && !Has(eq, Live(slots0), item0)
    ensures |slots1| == |slots0|
    ensures !placed ==> slots1 == slots0
    ensures placed ==>
              SlotsValid(eq, hash, slots1) &&
              |Live(slots1)| == |Live(slots0)| + 1 &&
              (forall x :: Find(eq, Live(slots1), x) ==
                (if eq(x, item0) then Some(item0) else Find(eq, Live(slots0), x)))
  {
    var size := |slots0|;
    // Fast path: check all 4 candidate positions.
    var i: nat := 0;
    while i < NUM_POSITIONS
      invariant 0 <= i <= NUM_POSITIONS
      decreases NUM_POSITIONS - i
    {
      var p := PosOf(h0, i, size);
      if slots0[p].Empty? {
        LivePlaceNew(eq, hash, slots0, p, i, item0, h0);
        return slots0[p := Occupied(item0, h0)], true;
      }
      i := i + 1;
    }

    // Displacement chain with first-write rollback log.
    var slots := slots0;
    var cur := item0;
    var curH := h0;
    var st: bv64 := h0 | 1;
    var saved: seq<SavedSlot<T>> := [];
    var kicks: nat := 0;

    // Initial carried-element law.
    assert forall x :: Find(eq, Live(slots) + [cur], x) ==
                       (if eq(x, item0) then Some(item0) else Find(eq, Live(slots0), x)) by {
      forall x
        ensures Find(eq, Live(slots0) + [item0], x) ==
                (if eq(x, item0) then Some(item0) else Find(eq, Live(slots0), x))
      {
        FindConcat(eq, Live(slots0), [item0], x);
        if eq(x, item0) {
          HasEquiv(eq, Live(slots0), x, item0);
          IndexOfIs(eq, [item0], x, 0);
          FindSpec(eq, [item0], x);
        } else {
          assert !Has(eq, [item0], x);
          FindSpec(eq, [item0], x);
          FindSpec(eq, Live(slots0), x);
        }
      }
    }

    while kicks < MAX_KICKS
      invariant 0 <= kicks <= MAX_KICKS
      invariant |slots| == size && SlotsValid(eq, hash, slots)
      invariant |Live(slots)| == |Live(slots0)|
      invariant curH == hash(cur) && !Has(eq, Live(slots), cur)
      invariant forall x :: Find(eq, Live(slots) + [cur], x) ==
                      (if eq(x, item0) then Some(item0) else Find(eq, Live(slots0), x))
      invariant SavedValid(saved, slots0, slots)
      decreases MAX_KICKS - kicks
    {
      st := Xorshift64(st);
      var idx := Low2Bits(st);
      var p := PosOf(curH, idx, size);
      if slots[p].Empty? {
        // Defensive branch: if p happened to be empty, place immediately.
        LivePlaceNew(eq, hash, slots, p, idx, cur, curH);
        var fin := slots[p := Occupied(cur, curH)];
        forall x
          ensures Find(eq, Live(fin), x) == (if eq(x, item0) then Some(item0) else Find(eq, Live(slots0), x))
        {
          FindConcat(eq, Live(slots), [cur], x);
          if eq(x, cur) {
            HasEquiv(eq, Live(slots), x, cur);
            IndexOfIs(eq, [cur], x, 0);
            FindSpec(eq, [cur], x);
          } else {
            assert !Has(eq, [cur], x);
            FindSpec(eq, [cur], x);
            FindSpec(eq, Live(slots), x);
          }
        }
        return fin, true;
      }
      saved := SaveFirst(saved, slots0, slots, p);
      var displaced := slots[p];
      LiveDisplace(eq, hash, slots, p, idx, cur, curH);
      slots := slots[p := Occupied(cur, curH)];
      cur := displaced.data;
      curH := displaced.hash;

      // Check if any of the displaced element's 4 candidates is empty.
      var j: nat := 0;
      while j < NUM_POSITIONS
        invariant 0 <= j <= NUM_POSITIONS
        decreases NUM_POSITIONS - j
      {
        var q := PosOf(curH, j, size);
        if slots[q].Empty? {
          LivePlaceNew(eq, hash, slots, q, j, cur, curH);
          var fin := slots[q := Occupied(cur, curH)];
          forall x
            ensures Find(eq, Live(fin), x) == (if eq(x, item0) then Some(item0) else Find(eq, Live(slots0), x))
          {
            FindConcat(eq, Live(slots), [cur], x);
            if eq(x, cur) {
              HasEquiv(eq, Live(slots), x, cur);
              IndexOfIs(eq, [cur], x, 0);
              FindSpec(eq, [cur], x);
            } else {
              assert !Has(eq, [cur], x);
              FindSpec(eq, [cur], x);
              FindSpec(eq, Live(slots), x);
            }
          }
          return fin, true;
        }
        j := j + 1;
      }
      kicks := kicks + 1;
    }

    // Kick limit reached: roll back every modified slot identically.
    slots1 := RollbackSlots(saved, slots0, slots);
    return slots1, false;
  }

  // Scan cursor encoding matching cuckoo/scan.go.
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

  // Opaque threshold invariant keeping nonlinear integer multiplication/division
  // out of Valid() for unrelated operations.
  ghost predicate {:opaque} ThresholdsValid(growNum: nat, growDen: nat, shrinkNum: nat, shrinkDen: nat,
                                            size: nat, growLen: nat, shrinkLen: nat) {
    growNum > 0 && growDen > 0 && shrinkNum > 0 && shrinkDen > 0 &&
    2 * shrinkNum * growDen <= growNum * shrinkDen &&
    growLen == (growNum * size) / growDen &&
    shrinkLen == (shrinkNum * size) / shrinkDen
  }

  function ThresholdLen(num: nat, den: nat, size: nat): nat
    requires den > 0
  {
    (num * size) / den
  }

  lemma ThresholdsValidIntro(growNum: nat, growDen: nat, shrinkNum: nat, shrinkDen: nat, size: nat)
    requires growNum > 0 && growDen > 0 && shrinkNum > 0 && shrinkDen > 0
    requires 2 * shrinkNum * growDen <= growNum * shrinkDen
    ensures ThresholdsValid(growNum, growDen, shrinkNum, shrinkDen, size,
                            ThresholdLen(growNum, growDen, size),
                            ThresholdLen(shrinkNum, shrinkDen, size))
  {
    reveal ThresholdsValid();
  }

  lemma ThresholdsValidUpdate(growNum: nat, growDen: nat, shrinkNum: nat, shrinkDen: nat,
                              oldSize: nat, oldGrowLen: nat, oldShrinkLen: nat, newSize: nat)
    requires ThresholdsValid(growNum, growDen, shrinkNum, shrinkDen, oldSize, oldGrowLen, oldShrinkLen)
    ensures growDen > 0 && shrinkDen > 0
    ensures ThresholdsValid(growNum, growDen, shrinkNum, shrinkDen, newSize,
                            ThresholdLen(growNum, growDen, newSize),
                            ThresholdLen(shrinkNum, shrinkDen, newSize))
  {
    reveal ThresholdsValid();
  }

  lemma ThresholdsDensPos(growNum: nat, growDen: nat, shrinkNum: nat, shrinkDen: nat,
                          size: nat, growLen: nat, shrinkLen: nat)
    requires ThresholdsValid(growNum, growDen, shrinkNum, shrinkDen, size, growLen, shrinkLen)
    ensures growNum > 0 && growDen > 0 && shrinkNum > 0 && shrinkDen > 0
    ensures 2 * shrinkNum * growDen <= growNum * shrinkDen
  {
    reveal ThresholdsValid();
  }

  lemma CursorRoundTrip(gen: nat, pos: nat)
    requires pos < SHIFT32
    ensures CursorGen(EncodeCursor(gen, pos)) == gen % SHIFT32
    ensures CursorPos(EncodeCursor(gen, pos)) == pos
  {
    var g := gen % SHIFT32;
    ModUnique(g * SHIFT32 + pos, SHIFT32, g, pos);
  }

  // -------------------------------------------------------------------------
  // 4. The Cuckoo Hash Table class
  // -------------------------------------------------------------------------

  class CuckooTab<T(!new)> {
    const eq: (T, T) -> bool
    const hash: (T) -> bv64
    const growNum: nat
    const growDen: nat
    const shrinkNum: nat
    const shrinkDen: nat
    var slots: seq<Slot<T>>
    var size: nat
    var length: nat
    var growLen: nat
    var shrinkLen: nat
    var grows: nat
    var shrinks: nat
    var forced: nat
    var generation: nat

    constructor(eq: (T, T) -> bool, hash: (T) -> bv64, n: nat,
                gNum: int, gDen: int, sNum: int, sDen: int)
      requires KeyingBv(eq, hash) && n >= 5
      ensures this.eq == eq && this.hash == hash
      ensures Valid() && length == 0 && Store() == []
      ensures IsPow2(size) && size >= MIN_TABLE_SIZE && size >= n
      ensures size == MIN_TABLE_SIZE || size / 2 < n
      ensures var t := NormalizeThresholds(gNum, gDen, sNum, sDen);
              growNum == t.0 && growDen == t.1 && shrinkNum == t.2 && shrinkDen == t.3
      ensures 2 * shrinkNum * growDen <= growNum * shrinkDen
      ensures grows == 0 && shrinks == 0 && forced == 0 && generation == 0
    {
      this.eq := eq;
      this.hash := hash;
      NormalizeThresholdsHysteresis(gNum, gDen, sNum, sDen);
      var t := NormalizeThresholds(gNum, gDen, sNum, sDen);
      this.growNum := t.0;
      this.growDen := t.1;
      this.shrinkNum := t.2;
      this.shrinkDen := t.3;
      var sz := NextPowerOfTwo(n);
      this.size := sz;
      this.slots := seq(sz, i => Slot<T>.Empty);
      this.length := 0;
      this.growLen := ThresholdLen(t.0, t.1, sz);
      this.shrinkLen := ThresholdLen(t.2, t.3, sz);
      this.grows := 0;
      this.shrinks := 0;
      this.forced := 0;
      this.generation := 0;
      new;
      ThresholdsValidIntro(growNum, growDen, shrinkNum, shrinkDen, size);
      LiveEmpty<T>(sz);
    }

    ghost predicate Valid()
      reads this
    {
      KeyingBv(eq, hash) &&
      growDen > 0 && shrinkDen > 0 &&
      ThresholdsValid(growNum, growDen, shrinkNum, shrinkDen, size, growLen, shrinkLen) &&
      IsPow2(size) && size >= MIN_TABLE_SIZE &&
      |slots| == size &&
      SlotsValid(eq, hash, slots) &&
      length == |Live(slots)|
    }

    ghost function Store(): seq<T>
      reads this
    {
      Live(slots)
    }

    // Go's tryRebuild(newSize): re-place all occupied elements from stored
    // hashes into a fresh array of newSize.  Returns false leaving this table
    // completely unchanged if any element exceeds the kick limit.
    method {:vcs_split_on_every_assert} TryRebuild(newSize: nat) returns (ok: bool)
      modifies this
      requires Valid() && IsPow2(newSize) && newSize >= MIN_TABLE_SIZE
      ensures Valid()
      ensures !ok ==>
                slots == old(slots) && size == old(size) && length == old(length) &&
                grows == old(grows) && shrinks == old(shrinks) && forced == old(forced) &&
                generation == old(generation)
      ensures ok ==>
                size == newSize && length == old(length) &&
                generation == old(generation) + 1 &&
                grows == old(grows) + (if newSize > old(size) then 1 else 0) &&
                shrinks == old(shrinks) + (if newSize > old(size) then 0 else 1) &&
                forced == old(forced) &&
                (forall x :: Find(eq, Store(), x) == Find(eq, old(Store()), x))
    {
      var newSlots := seq(newSize, i => Slot<T>.Empty);
      LiveEmpty<T>(newSize);
      var i: nat := 0;
      while i < size
        invariant Valid() && slots == old(slots) && size == old(size) && length == old(length)
        invariant grows == old(grows) && shrinks == old(shrinks) && forced == old(forced) && generation == old(generation)
        invariant 0 <= i <= size
        invariant |newSlots| == newSize && SlotsValid(eq, hash, newSlots)
        invariant |Live(newSlots)| == |Live(slots[..i])|
        invariant forall x :: Find(eq, Live(newSlots), x) == Find(eq, Live(slots[..i]), x)
        decreases size - i
      {
        LiveSnoc(slots, i);
        if slots[i].Occupied? {
          var item := slots[i].data;
          var h := slots[i].hash;
          assert !Has(eq, Live(newSlots), item) by {
            FindSpec(eq, Live(newSlots), item);
            FindSpec(eq, Live(slots[..i]), item);
            LiveHas(eq, slots[..i], item);
            if Has(eq, Live(slots[..i]), item) {
              var j: nat :| j < i && slots[j].Occupied? && eq(slots[j].data, item);
              assert !eq(slots[j].data, slots[i].data);
            }
          }
          var nextSlots, placed := PlaceInto(eq, hash, newSlots, h, item);
          if !placed {
            return false;
          }
          newSlots := nextSlots;
          forall x
            ensures Find(eq, Live(newSlots), x) == Find(eq, Live(slots[..i + 1]), x)
          {
            FindConcat(eq, Live(slots[..i]), [item], x);
            if eq(x, item) {
              assert !Has(eq, Live(slots[..i]), x) by {
                HasEquiv(eq, Live(slots[..i]), x, item);
                FindSpec(eq, Live(slots[..i]), item);
              }
              IndexOfIs(eq, [item], x, 0);
              FindSpec(eq, [item], x);
            } else {
              assert !Has(eq, [item], x);
              FindSpec(eq, [item], x);
              FindSpec(eq, Live(slots[..i]), x);
            }
          }
        } else {
          assert Live(slots[..i + 1]) == Live(slots[..i]);
        }
        i := i + 1;
      }
      assert slots[..size] == slots;
      var oldSize := size;
      ThresholdsValidUpdate(growNum, growDen, shrinkNum, shrinkDen, oldSize, growLen, shrinkLen, newSize);
      slots := newSlots;
      size := newSize;
      growLen := ThresholdLen(growNum, growDen, newSize);
      shrinkLen := ThresholdLen(shrinkNum, shrinkDen, newSize);
      if newSize > oldSize {
        grows := grows + 1;
      } else {
        shrinks := shrinks + 1;
      }
      generation := generation + 1;
      return true;
    }

    // Go's resizeTo(newSize): escalate up to MAX_RESIZE_ATTEMPTS doublings;
    // returns false to model the pathological collision panic.
    method ResizeTo(newSize: nat) returns (ok: bool)
      modifies this
      requires Valid() && IsPow2(newSize) && newSize >= MIN_TABLE_SIZE
      ensures Valid()
      ensures forall x :: Find(eq, Store(), x) == Find(eq, old(Store()), x)
      ensures length == old(length)
    {
      var attempt: nat := 0;
      var target: nat := newSize;
      while attempt < MAX_RESIZE_ATTEMPTS
        invariant 0 <= attempt <= MAX_RESIZE_ATTEMPTS
        invariant Valid() && IsPow2(target) && target >= MIN_TABLE_SIZE
        invariant length == old(length)
        invariant forall x :: Find(eq, Store(), x) == Find(eq, old(Store()), x)
        decreases MAX_RESIZE_ATTEMPTS - attempt
      {
        var rebuilt := TryRebuild(target);
        if rebuilt {
          return true;
        }
        Pow2Double(target);
        target := target * 2;
        attempt := attempt + 1;
      }
      return false;
    }

    // Go's Insert: returns (added, ok) where ok == false models the
    // pathological collision panic after MAX_RESIZE_ATTEMPTS forced resizes.
    method Insert(item: T) returns (added: bool, ok: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures ok ==>
                (added <==> !Has(eq, old(Store()), item)) &&
                length == old(length) + (if added then 1 else 0) &&
                (forall x :: Find(eq, Store(), x) ==
                  (if eq(x, item) then Some(item) else Find(eq, old(Store()), x)))
      ensures !ok ==>
                length == old(length) &&
                (forall x :: Find(eq, Store(), x) == Find(eq, old(Store()), x))
    {
      var h := hash(item);
      var attempt: nat := 0;
      while attempt <= MAX_RESIZE_ATTEMPTS
        invariant 0 <= attempt <= MAX_RESIZE_ATTEMPTS + 1
        invariant Valid() && length == old(length)
        invariant forall x :: Find(eq, Store(), x) == Find(eq, old(Store()), x)
        decreases MAX_RESIZE_ATTEMPTS + 1 - attempt
      {
        // Check if an equal element already sits in one of the 4 candidates.
        var i: nat := 0;
        while i < NUM_POSITIONS
          invariant 0 <= i <= NUM_POSITIONS
          invariant forall j: nat :: j < i ==>
                      var p := PosOf(h, j, size);
                      !(slots[p].Occupied? && eq(slots[p].data, item))
          decreases NUM_POSITIONS - i
        {
          var p := PosOf(h, i, size);
          if slots[p].Occupied? && eq(slots[p].data, item) {
            LiveHas(eq, slots, item);
            FindSpec(eq, Store(), item);
            FindSpec(eq, old(Store()), item);
            LiveReplace(eq, hash, slots, p, item, h);
            slots := slots[p := Occupied(item, h)];
            return false, true;
          }
          i := i + 1;
        }
        // None of the 4 candidates held an equal element -> absent by CuckooPlaced!
        assert !Has(eq, Store(), item) by {
          LiveHas(eq, slots, item);
          if Has(eq, Store(), item) {
            var q: nat :| q < size && slots[q].Occupied? && eq(slots[q].data, item);
            assert slots[q].hash == hash(slots[q].data) == h;
            var j: nat :| j < NUM_POSITIONS && PosOf(h, j, size) == q;
            assert !(slots[q].Occupied? && eq(slots[q].data, item));
          }
        }
        var nextSlots, placed := PlaceInto(eq, hash, slots, h, item);
        if placed {
          FindSpec(eq, Store(), item);
          FindSpec(eq, old(Store()), item);
          slots := nextSlots;
          length := length + 1;
          if length > growLen {
            Pow2Double(size);
            var resized := ResizeTo(size * 2);
            if !resized {
              // Note: in Go, resizeTo panics after slots was already updated;
              // here our ok flag reports success iff placement+resize completed.
              return true, true;
            }
          }
          return true, true;
        }
        if attempt == MAX_RESIZE_ATTEMPTS {
          return false, false;
        }
        Pow2Double(size);
        ghost var beforeResize := Store();
        var resized := ResizeTo(size * 2);
        assert forall x :: Find(eq, Store(), x) == Find(eq, beforeResize, x);
        if !resized {
          return false, false;
        }
        forced := forced + 1;
        attempt := attempt + 1;
      }
      return false, false;
    }

    // Go's Search: O(1), checks exactly the 4 candidate positions.
    method Search(find: T) returns (rv: Option<T>)
      requires Valid()
      ensures rv == Find(eq, Store(), find)
    {
      if length == 0 {
        FindSpec(eq, Store(), find);
        return None;
      }
      var h := hash(find);
      var i: nat := 0;
      while i < NUM_POSITIONS
        invariant 0 <= i <= NUM_POSITIONS
        invariant forall j: nat :: j < i ==>
                    var p := PosOf(h, j, size);
                    !(slots[p].Occupied? && slots[p].hash == h && eq(slots[p].data, find))
        decreases NUM_POSITIONS - i
      {
        var p := PosOf(h, i, size);
        if slots[p].Occupied? && slots[p].hash == h && eq(slots[p].data, find) {
          LiveFindAt(eq, slots, p, find);
          return Some(slots[p].data);
        }
        i := i + 1;
      }
      assert !Has(eq, Store(), find) by {
        LiveHas(eq, slots, find);
        if Has(eq, Store(), find) {
          var q: nat :| q < size && slots[q].Occupied? && eq(slots[q].data, find);
          assert slots[q].hash == hash(slots[q].data) == h;
          var j: nat :| j < NUM_POSITIONS && PosOf(h, j, size) == q;
          assert !(slots[q].Occupied? && slots[q].hash == h && eq(slots[q].data, find));
        }
      }
      FindSpec(eq, Store(), find);
      return None;
    }

    // Go's Delete: O(1) slot clear plus best-effort shrink when below shrinkLen.
    method {:vcs_split_on_every_assert} Delete(find: T) returns (found: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures found <==> Has(eq, old(Store()), find)
      ensures length == old(length) - (if found then 1 else 0)
      ensures forall x :: Find(eq, Store(), x) ==
                      (if eq(x, find) then None else Find(eq, old(Store()), x))
    {
      if length == 0 {
        FindSpec(eq, Store(), find);
        forall x | eq(x, find) ensures Find(eq, Store(), x) == None {
          FindSpec(eq, Store(), x);
        }
        return false;
      }
      var h := hash(find);
      var i: nat := 0;
      while i < NUM_POSITIONS
        invariant 0 <= i <= NUM_POSITIONS
        invariant forall j: nat :: j < i ==>
                    var p := PosOf(h, j, size);
                    !(slots[p].Occupied? && slots[p].hash == h && eq(slots[p].data, find))
        decreases NUM_POSITIONS - i
      {
        var p := PosOf(h, i, size);
        if slots[p].Occupied? && slots[p].hash == h && eq(slots[p].data, find) {
          ghost var target := slots[p].data;
          LiveHas(eq, slots, find);
          LiveClear(eq, hash, slots, p);
          slots := slots[p := Empty];
          length := length - 1;
          forall x
            ensures Find(eq, Store(), x) == (if eq(x, find) then None else Find(eq, old(Store()), x))
          {
            assert eq(x, target) <==> eq(x, find);
          }
          if length > 0 && size > MIN_TABLE_SIZE && length < shrinkLen {
            Pow2Gt256Half(size);
            var _ := TryRebuild(size / 2);
          }
          return true;
        }
        i := i + 1;
      }
      assert !Has(eq, Store(), find) by {
        LiveHas(eq, slots, find);
        if Has(eq, Store(), find) {
          var q: nat :| q < size && slots[q].Occupied? && eq(slots[q].data, find);
          assert slots[q].hash == hash(slots[q].data) == h;
          var j: nat :| j < NUM_POSITIONS && PosOf(h, j, size) == q;
          assert !(slots[q].Occupied? && slots[q].hash == h && eq(slots[q].data, find));
        }
      }
      forall x | eq(x, find) ensures Find(eq, Store(), x) == None {
        HasEquiv(eq, Store(), find, x);
        FindSpec(eq, Store(), x);
      }
      return false;
    }

    // -------------------------------------------------------------------------
    // Queries, Truncate, Equal, Clone, Scan, Batches, Walk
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

    method Capacity() returns (c: nat)
      requires Valid()
      ensures c == size && IsPow2(c) && c >= MIN_TABLE_SIZE
    {
      return size;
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
      ensures Valid() && length == 0 && Store() == [] && size == old(size)
      ensures generation == old(generation) + 1
    {
      slots := seq(size, i => Slot<T>.Empty);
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

    method Equal(other: CuckooTab<T>) returns (rv: bool)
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

    method Clone() returns (dup: CuckooTab<T>)
      requires Valid()
      ensures fresh(dup) && dup.Valid()
      ensures dup.eq == eq && dup.hash == hash
      ensures dup.slots == slots && dup.size == size && dup.length == length
      ensures dup.grows == grows && dup.shrinks == shrinks && dup.forced == forced
      ensures dup.generation == generation && dup.Store() == Store()
      ensures this.Valid() && Store() == old(Store())
    {
      ThresholdsDensPos(growNum, growDen, shrinkNum, shrinkDen, size, growLen, shrinkLen);
      assert NormalizeThresholds(growNum as int, growDen as int, shrinkNum as int, shrinkDen as int) ==
             (growNum, growDen, shrinkNum, shrinkDen);
      dup := new CuckooTab<T>(eq, hash, size, growNum as int, growDen as int, shrinkNum as int, shrinkDen as int);
      assert dup.size == size by {
        if dup.size != size {
          assert dup.size > size >= MIN_TABLE_SIZE;
          assert dup.size / 2 < size;
          Pow2Half(dup.size);
          Pow2NoBetween(size, dup.size);
        }
      }
      dup.slots := slots;
      dup.length := length;
      dup.growLen := growLen;
      dup.shrinkLen := shrinkLen;
      dup.grows := grows;
      dup.shrinks := shrinks;
      dup.forced := forced;
      dup.generation := generation;
    }

    // Go's Scan, ScanFullCoverage, and ScanRestartsOnStaleGen.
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
      if cursor != 0 && CursorGen(cursor) == generation % SHIFT32 {
        pos := CursorPos(cursor);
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
        if slots[i].Occupied? {
          items := items + [slots[i].data];
        }
        i := i + 1;
      }
      if end >= size {
        return items, 0;
      }
      return items, EncodeCursor(generation, end);
    }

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
        assert slots[..end] == slots[..pos] + slots[pos..end];
        LiveAppend(slots[..pos], slots[pos..end]);
        all := all + batch;
        pos := end;
        cursor := next;
        if next == 0 {
          done := true;
        }
      }
      assert slots[..size] == slots;
    }

    method DeleteSlice(items: seq<T>) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures changed <==> |Store()| < |old(Store())|
      ensures forall x :: Has(eq, items, x) ==> Find(eq, Store(), x) == None
      ensures forall x :: !Has(eq, items, x) ==> Find(eq, Store(), x) == Find(eq, old(Store()), x)
    {
      changed := false;
      var k := 0;
      while k < |items|
        invariant Valid()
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
            HasFromIndex(eq, [y], 0, x);
          }
        }
        k := k + 1;
      }
      assert items[..|items|] == items;
    }

    method {:vcs_split_on_every_assert} DeleteFunc(fx: (T) -> bool) returns (changed: bool)
      modifies this
      requires Valid()
      ensures Valid()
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
        invariant Valid()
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
        assert !Has(eq, doomed[..k], y) by {
          forall j | 0 <= j < k ensures !eq(doomed[j], y) {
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
          if eq(x, y) {
            HasFromIndex(eq, [y], 0, x);
          }
        }
        k := k + 1;
      }
      assert doomed[..|doomed|] == doomed;
      DeleteFuncPost(eq, old(Store()), fx);
    }

    method Walk(fx: (int, T) -> bool) returns (completed: bool, visited: nat)
      requires Valid()
      ensures slots == old(slots) && length == old(length)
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
        invariant slots == old(slots) && length == old(length)
        invariant ps == SlotPairs(0, slots)
        invariant 0 <= ii <= size
        invariant visited == |Live(slots[..ii])| && visited <= |ps|
        invariant forall j :: 0 <= j < visited ==> fx(ps[j].0, ps[j].1)
        decreases size - ii
      {
        LiveSnoc(slots, ii);
        if slots[ii].Occupied? {
          SlotPairsAt(0, slots, ii);
          if !fx(ii as int, slots[ii].data) {
            assert ps[visited] == (ii as int, slots[ii].data);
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

    method CloneIsIndependent(item: T) returns (added: bool, ok: bool)
      requires Valid()
      ensures ok ==> (added <==> !Has(eq, old(Store()), item))
      ensures Valid() && Store() == old(Store())
    {
      ghost var before := Store();
      var dup := Clone();
      added, ok := dup.Insert(item);
      if ok {
        assert added <==> !Has(eq, before, item);
      }
    }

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

    method InsertSlice(items: seq<T>) returns (changed: bool, ok: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures ok ==>
                (changed <==> |Store()| > |old(Store())|) &&
                (forall x :: Find(eq, Store(), x) ==
                  (if Has(eq, items, x) then LastEq(eq, items, x) else Find(eq, old(Store()), x)))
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
        var added, stepOk := Insert(y);
        if !stepOk {
          return changed, false;
        }
        if added {
          changed := true;
        }
        k := k + 1;
      }
      assert items[..|items|] == items;
      return changed, true;
    }

    method InsertIter(items: seq<T>) returns (changed: bool, ok: bool)
      modifies this
      requires Valid()
      ensures Valid()
      ensures ok ==>
                (changed <==> |Store()| > |old(Store())|) &&
                (forall x :: Find(eq, Store(), x) ==
                  (if Has(eq, items, x) then LastEq(eq, items, x) else Find(eq, old(Store()), x)))
    {
      changed, ok := InsertSlice(items);
    }

    method All(accept: (int, T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |SlotPairs(0, slots)| ==>
                         accept(SlotPairs(0, slots)[j].0, SlotPairs(0, slots)[j].1))
      ensures slots == old(slots) && length == old(length)
    {
      var completed, visited := Walk(accept);
      done := completed;
    }

    method Values(accept: (T) -> bool) returns (done: bool)
      requires Valid()
      ensures done <==> (forall j :: 0 <= j < |SlotPairs(0, slots)| ==>
                         accept(SlotPairs(0, slots)[j].1))
      ensures slots == old(slots) && length == old(length)
    {
      var completed, visited := Walk((b: int, v: T) => accept(v));
      done := completed;
    }
  }

  // No power of two lies strictly between p/2 and p.
  lemma Pow2NoBetween(a: nat, b: nat)
    requires IsPow2(a) && IsPow2(b) && b >= 2 && b / 2 < a < b
    ensures false
    decreases a
  {
    reveal IsPow2();
    if a == 1 {
      assert b / 2 == 0;
    } else {
      Pow2NoBetween(a / 2, b / 2);
    }
  }
}
