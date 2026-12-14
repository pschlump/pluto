// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/map_util (map_util/map_util.go, hash.go):
// atomic UniqueIndex construction and 4-way map partition Difference /
// DifferenceFunc.
//
// Proves:
//   - UniqueIndex / UniqueIndexFunc succeeds iff all extracted keys are
//     pairwise distinct under the caller equivalence relation eq:
//       * on any duplicate key, returns (None, false) with no partial result;
//       * on distinct keys, returns an immutable entry table of exact length
//         |values| mapping each key(values[i]) to values[i];
//   - Difference / DifferenceFunc partitions the union of left.Keys and
//     right.Keys into four pairwise-disjoint maps (Common, Differing,
//     LeftOnly, RightOnly) with exact key membership, exact values, and
//     cardinality identities:
//       |Common| + |Differing| + |LeftOnly| == |left|
//       |Common| + |Differing| + |RightOnly| == |right|.
//
// Not modelled: UniqueIndex's natural hash/maphash seed, nil-key / nil-equal
// panics (pinned in phase10_regressions_test.go), and immutable.Map's internal
// hash-index representation (verified in Phase 13).

include "hash_specs.dfy"

module MapUtilModel {
  import opened HashSpecs

  datatype Entry<K(!new), V(!new)> = Entry(key: K, val: V)
  datatype ValueDiff<V(!new)> = ValueDiff(left: V, right: V)
  datatype MapDiff<K(==), V(!new)> = MapDiff(
    common: map<K, V>,
    differing: map<K, ValueDiff<V>>,
    leftOnly: map<K, V>,
    rightOnly: map<K, V>
  )

  // Go's UniqueIndex / UniqueIndexFunc: builds an immutable entry table iff
  // all derived keys are pairwise distinct under eq; fails atomically on any
  // duplicate key.
  method UniqueIndex<K(!new), V(!new)>(eq: (K, K) -> bool, values: seq<V>, keyFn: (V) -> K)
    returns (entries: Option<seq<Entry<K, V>>>, ok: bool)
    requires IsEq(eq)
    ensures ok <==> (forall i, j :: 0 <= i < j < |values| ==> !eq(keyFn(values[i]), keyFn(values[j])))
    ensures !ok ==> entries == None
    ensures ok ==>
              entries.Some? &&
              |entries.v| == |values| &&
              (forall i :: 0 <= i < |values| ==> entries.v[i] == Entry(keyFn(values[i]), values[i]))
  {
    var built: seq<Entry<K, V>> := [];
    var i := 0;
    while i < |values|
      invariant 0 <= i <= |values|
      invariant |built| == i
      invariant forall a :: 0 <= a < i ==> built[a] == Entry(keyFn(values[a]), values[a])
      invariant forall a, b :: 0 <= a < b < i ==> !eq(keyFn(values[a]), keyFn(values[b]))
      decreases |values| - i
    {
      var k := keyFn(values[i]);
      var j := 0;
      while j < i
        invariant 0 <= j <= i
        invariant forall a :: 0 <= a < j ==> !eq(keyFn(values[a]), k)
        decreases i - j
      {
        if eq(built[j].key, k) {
          return None, false;
        }
        j := j + 1;
      }
      built := built + [Entry(k, values[i])];
      i := i + 1;
    }
    return Some(built), true;
  }

  // Lookup in a successfully built UniqueIndex table.
  method LookupEntry<K(!new), V(!new)>(eq: (K, K) -> bool, entries: seq<Entry<K, V>>, k: K)
    returns (rv: Option<V>)
    requires IsEq(eq)
    requires forall a, b :: 0 <= a < b < |entries| ==> !eq(entries[a].key, entries[b].key)
    ensures rv.Some? <==> exists i :: 0 <= i < |entries| && eq(entries[i].key, k)
    ensures rv.Some? ==> exists i :: 0 <= i < |entries| && eq(entries[i].key, k) && rv.v == entries[i].val
    ensures forall i :: 0 <= i < |entries| && eq(entries[i].key, k) ==> rv == Some(entries[i].val)
  {
    var i := 0;
    while i < |entries|
      invariant 0 <= i <= |entries|
      invariant forall j :: 0 <= j < i ==> !eq(entries[j].key, k)
      decreases |entries| - i
    {
      if eq(entries[i].key, k) {
        return Some(entries[i].val);
      }
      i := i + 1;
    }
    return None;
  }

  // Go's Difference / DifferenceFunc: exact 4-way partition of two maps.
  method {:vcs_split_on_every_assert} DifferenceFunc<K(==), V(!new)>(left: map<K, V>, right: map<K, V>, equal: (V, V) -> bool)
    returns (diff: MapDiff<K, V>)
    ensures diff.common.Keys !! diff.differing.Keys
    ensures diff.common.Keys !! diff.leftOnly.Keys
    ensures diff.common.Keys !! diff.rightOnly.Keys
    ensures diff.differing.Keys !! diff.leftOnly.Keys
    ensures diff.differing.Keys !! diff.rightOnly.Keys
    ensures diff.leftOnly.Keys !! diff.rightOnly.Keys
    ensures diff.common.Keys + diff.differing.Keys + diff.leftOnly.Keys == left.Keys
    ensures diff.common.Keys + diff.differing.Keys + diff.rightOnly.Keys == right.Keys
    ensures diff.common.Keys + diff.differing.Keys + diff.leftOnly.Keys + diff.rightOnly.Keys == left.Keys + right.Keys
    ensures forall k :: k in diff.common <==> k in left && k in right && equal(left[k], right[k])
    ensures forall k :: k in diff.common ==> diff.common[k] == left[k]
    ensures forall k :: k in diff.differing <==> k in left && k in right && !equal(left[k], right[k])
    ensures forall k :: k in diff.differing ==> diff.differing[k] == ValueDiff(left[k], right[k])
    ensures forall k :: k in diff.leftOnly <==> k in left && !(k in right)
    ensures forall k :: k in diff.leftOnly ==> diff.leftOnly[k] == left[k]
    ensures forall k :: k in diff.rightOnly <==> !(k in left) && k in right
    ensures forall k :: k in diff.rightOnly ==> diff.rightOnly[k] == right[k]
    ensures |diff.common| + |diff.differing| + |diff.leftOnly| == |left|
    ensures |diff.common| + |diff.differing| + |diff.rightOnly| == |right|
  {
    var common: map<K, V> := map[];
    var differing: map<K, ValueDiff<V>> := map[];
    var leftOnly: map<K, V> := map[];
    var rightOnly: map<K, V> := map[];

    // Pass 1: iterate left.Keys (matching Go's first range loop).
    var remL := left.Keys;
    while remL != {}
      invariant remL <= left.Keys
      invariant common.Keys !! differing.Keys && common.Keys !! leftOnly.Keys && differing.Keys !! leftOnly.Keys
      invariant common.Keys + differing.Keys + leftOnly.Keys == left.Keys - remL
      invariant forall k :: k in common <==> k in left.Keys - remL && k in right && equal(left[k], right[k])
      invariant forall k :: k in common ==> common[k] == left[k]
      invariant forall k :: k in differing <==> k in left.Keys - remL && k in right && !equal(left[k], right[k])
      invariant forall k :: k in differing ==> differing[k] == ValueDiff(left[k], right[k])
      invariant forall k :: k in leftOnly <==> k in left.Keys - remL && !(k in right)
      invariant forall k :: k in leftOnly ==> leftOnly[k] == left[k]
      decreases |remL|
    {
      var k :| k in remL;
      remL := remL - {k};
      if !(k in right) {
        leftOnly := leftOnly[k := left[k]];
      } else if equal(left[k], right[k]) {
        common := common[k := left[k]];
      } else {
        differing := differing[k := ValueDiff(left[k], right[k])];
      }
    }

    // Pass 2: iterate right.Keys (matching Go's second range loop).
    var remR := right.Keys;
    while remR != {}
      invariant remR <= right.Keys
      invariant forall k :: k in rightOnly <==> k in right.Keys - remR && !(k in left)
      invariant forall k :: k in rightOnly ==> rightOnly[k] == right[k]
      decreases |remR|
    {
      var k :| k in remR;
      remR := remR - {k};
      if !(k in left) {
        rightOnly := rightOnly[k := right[k]];
      }
    }

    diff := MapDiff(common, differing, leftOnly, rightOnly);
    assert diff.common.Keys + diff.differing.Keys + diff.leftOnly.Keys == left.Keys;
    assert diff.common.Keys + diff.differing.Keys + diff.rightOnly.Keys == right.Keys by {
      forall k
        ensures k in diff.common.Keys + diff.differing.Keys + diff.rightOnly.Keys <==> k in right.Keys
      {
        if k in right.Keys {
          if k in left.Keys {
            if equal(left[k], right[k]) {
              assert k in diff.common.Keys;
            } else {
              assert k in diff.differing.Keys;
            }
          } else {
            assert k in diff.rightOnly.Keys;
          }
        }
      }
    }
    assert |diff.common.Keys + diff.differing.Keys + diff.leftOnly.Keys| == |left.Keys|;
    assert |diff.common.Keys + diff.differing.Keys + diff.rightOnly.Keys| == |right.Keys|;
  }
}
