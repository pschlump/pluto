// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 4 Dafny model for pluto/multiway_merge (multiway_merge/multiway_merge.go):
// stable k-way merge of already-sorted streams using lexicographic (key, streamID)
// tie-breaking.
//
// Verifies:
//   - sortedness of output (SortedByKey);
//   - exact multiset preservation against ConcatStreams(streams);
//   - exact stability (FilterByKey(out, k) == FilterByKey(ConcatStreams(streams), k)
//     for every key k: earlier streams win on ties AND within-stream order holds);
//   - total termination and input purity.

module MultiwayMergeModel {

  datatype Item = Item(key: int, tag: int)

  ghost predicate SortedByKey(s: seq<Item>) {
    forall i, j :: 0 <= i < j < |s| ==> s[i].key <= s[j].key
  }

  ghost function FilterByKey(s: seq<Item>, k: int): seq<Item>
    decreases |s|
  {
    if |s| == 0 then []
    else
      var rest := FilterByKey(s[..|s| - 1], k);
      if s[|s| - 1].key == k then rest + [s[|s| - 1]] else rest
  }

  ghost predicate {:opaque} Stable(before: seq<Item>, after: seq<Item>) {
    forall k: int {:trigger FilterByKey(after, k)} {:trigger FilterByKey(before, k)} ::
      FilterByKey(after, k) == FilterByKey(before, k)
  }

  lemma FilterByKeyConcat(a: seq<Item>, b: seq<Item>, k: int)
    ensures FilterByKey(a + b, k) == FilterByKey(a, k) + FilterByKey(b, k)
    decreases |b|
  {
    if |b| == 0 {
      assert a + b == a;
    } else {
      assert (a + b)[..|a + b| - 1] == a + b[..|b| - 1];
      FilterByKeyConcat(a, b[..|b| - 1], k);
    }
  }

  lemma FilterByKeyEmpty(s: seq<Item>, k: int)
    requires forall i :: 0 <= i < |s| ==> s[i].key != k
    ensures FilterByKey(s, k) == []
    decreases |s|
  {
    if |s| > 0 {
      FilterByKeyEmpty(s[..|s| - 1], k);
    }
  }

  lemma StableRefl(s: seq<Item>)
    ensures Stable(s, s)
  {
    reveal Stable();
  }

  lemma StableTrans(a: seq<Item>, b: seq<Item>, c: seq<Item>)
    requires Stable(a, b) && Stable(b, c)
    ensures Stable(a, c)
  {
    reveal Stable();
  }

  // Concatenation of remaining suffixes streams[i][cursors[i]..] for i in 0..|streams|.
  ghost function ConcatRemaining(streams: seq<seq<Item>>, cursors: seq<int>): seq<Item>
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> 0 <= cursors[i] <= |streams[i]|
    decreases |streams|
  {
    if |streams| == 0 then []
    else streams[0][cursors[0]..] + ConcatRemaining(streams[1..], cursors[1..])
  }

  ghost function TotalRemaining(streams: seq<seq<Item>>, cursors: seq<int>): int
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> 0 <= cursors[i] <= |streams[i]|
    ensures TotalRemaining(streams, cursors) == |ConcatRemaining(streams, cursors)|
    decreases |streams|
  {
    if |streams| == 0 then 0
    else (|streams[0]| - cursors[0]) + TotalRemaining(streams[1..], cursors[1..])
  }

  ghost function ConcatAll(streams: seq<seq<Item>>): seq<Item>
    decreases |streams|
  {
    if |streams| == 0 then []
    else streams[0] + ConcatAll(streams[1..])
  }

  lemma ConcatRemainingZero(streams: seq<seq<Item>>, cursors: seq<int>)
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> cursors[i] == 0
    ensures ConcatRemaining(streams, cursors) == ConcatAll(streams)
    decreases |streams|
  {
    if |streams| > 0 {
      ConcatRemainingZero(streams[1..], cursors[1..]);
    }
  }

  lemma ConcatRemainingSplit(streams: seq<seq<Item>>, cursors: seq<int>, id: int)
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> 0 <= cursors[i] <= |streams[i]|
    requires 0 <= id < |streams|
    ensures ConcatRemaining(streams, cursors) ==
      ConcatRemaining(streams[..id], cursors[..id]) +
      streams[id][cursors[id]..] +
      ConcatRemaining(streams[id + 1..], cursors[id + 1..])
    decreases id
  {
    if id == 0 {
      assert streams[..0] == [] && cursors[..0] == [];
    } else {
      ConcatRemainingSplit(streams[1..], cursors[1..], id - 1);
      assert streams[..id][1..] == streams[1..][..id - 1];
      assert cursors[..id][1..] == cursors[1..][..id - 1];
    }
  }

  lemma StableMovePastGreater(out: seq<Item>, pre: seq<Item>, elem: Item, rest: seq<Item>)
    requires forall m :: 0 <= m < |pre| ==> pre[m].key > elem.key
    ensures Stable(out + (pre + [elem] + rest), (out + [elem]) + (pre + rest))
  {
    reveal Stable();
    forall k: int
      ensures FilterByKey((out + [elem]) + (pre + rest), k) ==
              FilterByKey(out + (pre + [elem] + rest), k)
    {
      FilterByKeyConcat(out, [elem], k);
      FilterByKeyConcat(out + [elem], pre + rest, k);
      FilterByKeyConcat(pre, rest, k);
      FilterByKeyConcat(out, pre + [elem] + rest, k);
      FilterByKeyConcat(pre, [elem], k);
      FilterByKeyConcat(pre + [elem], rest, k);
      if elem.key == k {
        FilterByKeyEmpty(pre, k);
      } else {
        assert FilterByKey([elem], k) == [];
      }
    }
  }

  lemma TotalRemainingZero(streams: seq<seq<Item>>, cursors: seq<int>)
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> cursors[i] == |streams[i]|
    ensures TotalRemaining(streams, cursors) == 0
    ensures ConcatRemaining(streams, cursors) == []
    decreases |streams|
  {
    if |streams| > 0 {
      TotalRemainingZero(streams[1..], cursors[1..]);
    }
  }

  lemma MultisetMoveElem(out: seq<Item>, pre: seq<Item>, elem: Item, rest: seq<Item>)
    ensures multiset(out + [elem]) + multiset(pre + rest) ==
            multiset(out) + multiset(pre + [elem] + rest)
  {
    assert multiset(out + [elem]) == multiset(out) + multiset{elem};
    assert multiset(pre + [elem] + rest) == multiset(pre) + multiset{elem} + multiset(rest);
    assert multiset(pre + rest) == multiset(pre) + multiset(rest);
  }

  // Stability + multiset lemma for advancing cursor `best` by 1 when every
  // earlier stream `j < best` has all remaining keys STRICTLY > `elem.key`.
  lemma {:isolate_assertions} StableAdvanceCursor(
    out: seq<Item>,
    streams: seq<seq<Item>>,
    cursors: seq<int>,
    best: int
  )
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> 0 <= cursors[i] <= |streams[i]| && SortedByKey(streams[i])
    requires 0 <= best < |streams| && cursors[best] < |streams[best]|
    requires forall j :: 0 <= j < best && cursors[j] < |streams[j]| ==>
      streams[best][cursors[best]].key < streams[j][cursors[j]].key
    ensures var elem := streams[best][cursors[best]];
            var cursors' := cursors[best := cursors[best] + 1];
            multiset(out + [elem]) + multiset(ConcatRemaining(streams, cursors')) ==
              multiset(out) + multiset(ConcatRemaining(streams, cursors)) &&
            Stable(out + ConcatRemaining(streams, cursors), (out + [elem]) + ConcatRemaining(streams, cursors'))
  {
    var elem := streams[best][cursors[best]];
    var cursors' := cursors[best := cursors[best] + 1];
    ConcatRemainingSplit(streams, cursors, best);
    ConcatRemainingSplit(streams, cursors', best);

    var pre := ConcatRemaining(streams[..best], cursors[..best]);
    var midTail := streams[best][cursors[best] + 1..];
    var post := ConcatRemaining(streams[best + 1..], cursors[best + 1..]);
    assert cursors'[..best] == cursors[..best];
    assert cursors'[best + 1..] == cursors[best + 1..];
    assert streams[best][cursors[best]..] == [elem] + midTail;

    var rest := midTail + post;
    calc == {
      ConcatRemaining(streams, cursors);
      pre + ([elem] + midTail) + post;
      pre + [elem] + rest;
    }
    calc == {
      ConcatRemaining(streams, cursors');
      pre + midTail + post;
      pre + rest;
    }
    MultisetMoveElem(out, pre, elem, rest);
    PreStrictlyGreater(streams[..best], cursors[..best], elem.key);
    StableMovePastGreater(out, pre, elem, rest);
  }

  lemma PreStrictlyGreater(streams: seq<seq<Item>>, cursors: seq<int>, key: int)
    requires |streams| == |cursors|
    requires forall i :: 0 <= i < |streams| ==> 0 <= cursors[i] <= |streams[i]| && SortedByKey(streams[i])
    requires forall i :: 0 <= i < |streams| && cursors[i] < |streams[i]| ==> key < streams[i][cursors[i]].key
    ensures forall m :: 0 <= m < |ConcatRemaining(streams, cursors)| ==> ConcatRemaining(streams, cursors)[m].key > key
    decreases |streams|
  {
    if |streams| > 0 {
      PreStrictlyGreater(streams[1..], cursors[1..], key);
    }
  }

  // Mirrors multiway_merge.go:MergeKFunc: at each step picks the smallest
  // (head.key, streamID) across all non-empty streams, emits it, and advances
  // that stream's cursor.
  method MergeK(streams: seq<seq<Item>>) returns (out: seq<Item>)
    requires forall i :: 0 <= i < |streams| ==> SortedByKey(streams[i])
    ensures SortedByKey(out)
    ensures multiset(out) == multiset(ConcatAll(streams))
    ensures Stable(ConcatAll(streams), out)
  {
    var k := |streams|;
    var cursors := seq(k, _ => 0);
    ConcatRemainingZero(streams, cursors);
    out := [];
    assert out + ConcatRemaining(streams, cursors) == ConcatAll(streams);
    StableRefl(ConcatAll(streams));

    while true
      invariant |cursors| == k
      invariant forall i :: 0 <= i < k ==> 0 <= cursors[i] <= |streams[i]|
      invariant SortedByKey(out)
      invariant forall a, i :: 0 <= a < |out| && 0 <= i < k && cursors[i] < |streams[i]| ==>
        out[a].key <= streams[i][cursors[i]].key
      invariant multiset(out) + multiset(ConcatRemaining(streams, cursors)) == multiset(ConcatAll(streams))
      invariant Stable(ConcatAll(streams), out + ConcatRemaining(streams, cursors))
      decreases TotalRemaining(streams, cursors)
    {
      // Find minimum (streams[i][cursors[i]].key, i) — exact same selection
      // rule as multiway_merge's IndexPQ over head{v, id}.
      var best := -1;
      var i := 0;
      while i < k
        invariant 0 <= i <= k
        invariant best == -1 ==> (forall j :: 0 <= j < i ==> cursors[j] == |streams[j]|)
        invariant best != -1 ==>
          0 <= best < i && cursors[best] < |streams[best]| &&
          (forall j :: 0 <= j < best && cursors[j] < |streams[j]| ==>
            streams[best][cursors[best]].key < streams[j][cursors[j]].key) &&
          (forall j :: best < j < i && cursors[j] < |streams[j]| ==>
            streams[best][cursors[best]].key <= streams[j][cursors[j]].key)
        decreases k - i
      {
        if cursors[i] < |streams[i]| {
          if best == -1 || streams[i][cursors[i]].key < streams[best][cursors[best]].key {
            best := i;
          }
        }
        i := i + 1;
      }

      if best == -1 {
        TotalRemainingZero(streams, cursors);
        assert out + [] == out;
        return out;
      }

      var elem := streams[best][cursors[best]];
      ghost var prevRem := ConcatRemaining(streams, cursors);
      StableAdvanceCursor(out, streams, cursors, best);
      var nextCursors := cursors[best := cursors[best] + 1];
      StableTrans(ConcatAll(streams), out + prevRem, (out + [elem]) + ConcatRemaining(streams, nextCursors));
      assert TotalRemaining(streams, nextCursors) == TotalRemaining(streams, cursors) - 1 by {
        ConcatRemainingSplit(streams, cursors, best);
        ConcatRemainingSplit(streams, nextCursors, best);
        assert nextCursors[..best] == cursors[..best];
        assert nextCursors[best + 1..] == cursors[best + 1..];
      }
      out := out + [elem];
      cursors := nextCursors;
    }
  }
}
