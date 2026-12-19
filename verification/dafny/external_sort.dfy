include "sequence_algorithms.dfy"
include "multiway_merge.dfy"

module ExternalSortModel {
  import opened S = SequenceAlgorithms
  import opened M = MultiwayMergeModel

  lemma MultisetCancelLeft<T>(x: T, a: multiset<T>, b: multiset<T>)
    requires multiset{x} + a == multiset{x} + b
    ensures a == b
  {
    forall y: T
      ensures a[y] == b[y]
    {
      assert (multiset{x} + a)[y] == (multiset{x} + b)[y];
    }
  }

  function Items(records: seq<S.Record>): seq<M.Item>
    decreases |records|
  {
    if |records| == 0 then []
    else [M.Item(records[0].key, records[0].serial)] + Items(records[1..])
  }

  lemma ItemsCorrect(records: seq<S.Record>)
    ensures |Items(records)| == |records|
    ensures forall i :: 0 <= i < |records| ==>
      Items(records)[i] == M.Item(records[i].key, records[i].serial)
    decreases |records|
  {
    if |records| != 0 {
      ItemsCorrect(records[1..]);
      assert records == [records[0]] + records[1..];
    }
  }

  lemma ItemsConcat(a: seq<S.Record>, b: seq<S.Record>)
    ensures Items(a + b) == Items(a) + Items(b)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      ItemsConcat(a[1..], b);
      assert a + b == [a[0]] + (a[1..] + b);
    }
  }

  function FilterRecords(records: seq<S.Record>, key: int): seq<S.Record>
    decreases |records|
  {
    if |records| == 0 then []
    else (if records[0].key == key then [records[0]] else []) + FilterRecords(records[1..], key)
  }

  lemma FilterRecordsItems(records: seq<S.Record>, key: int)
    ensures Items(FilterRecords(records, key)) == M.FilterByKey(Items(records), key)
    decreases |records|
  {
    if |records| != 0 {
      FilterRecordsItems(records[1..], key);
      assert records == [records[0]] + records[1..];
      ItemsConcat([records[0]], records[1..]);
      M.FilterByKeyConcat(Items([records[0]]), Items(records[1..]), key);
      ItemsConcat([records[0]], FilterRecords(records[1..], key));
      if records[0].key == key {
        assert Items([records[0]]) == [M.Item(records[0].key, records[0].serial)];
        assert M.FilterByKey(Items([records[0]]), key) == Items([records[0]]);
        assert FilterRecords(records, key) == [records[0]] + FilterRecords(records[1..], key);
      } else {
        assert M.FilterByKey(Items([records[0]]), key) == [];
        assert FilterRecords(records, key) == FilterRecords(records[1..], key);
        assert M.FilterByKey(Items(records), key) == M.FilterByKey(Items(records[1..]), key);
      }
    }
  }

  lemma FilterRecordsMembers(records: seq<S.Record>, key: int, r: S.Record)
    requires r in FilterRecords(records, key)
    ensures r in records && r.key == key
    decreases |records|
  {
    if |records| != 0 {
      if |FilterRecords(records, key)| > 0 && r != records[0] {
        FilterRecordsMembers(records[1..], key, r);
      } else if records[0].key != key {
        FilterRecordsMembers(records[1..], key, r);
      }
    }
  }

  lemma FilterRecordsOrdered(records: seq<S.Record>, key: int)
    requires S.SerialOrdered(records)
    ensures S.SerialOrdered(FilterRecords(records, key))
    decreases |records|
  {
    if |records| != 0 {
      FilterRecordsOrdered(records[1..], key);
      if records[0].key == key {
        var filtered := FilterRecords(records, key);
        var tail := FilterRecords(records[1..], key);
        assert filtered == [records[0]] + tail;
        forall i, j | 0 <= i < j < |filtered|
          ensures filtered[i].serial < filtered[j].serial
        {
          if i == 0 {
            FilterRecordsMembers(records[1..], key, filtered[j]);
            var k :| 0 <= k < |records[1..]| && records[1..][k] == filtered[j];
            assert records[0].serial < records[k+1].serial;
          } else {
            assert filtered[1..] == tail;
          }
        }
      }
    }
  }

  lemma FilterRecordsStable(records: seq<S.Record>, key: int)
    requires S.KeySorted(records) && S.StableBySerial(records)
    ensures S.SerialOrdered(FilterRecords(records, key))
    decreases |records|
  {
    if |records| != 0 {
      FilterRecordsStable(records[1..], key);
      assert S.KeySorted(records[1..]);
      assert S.StableBySerial(records[1..]);
      if records[0].key == key {
        assert forall i :: 0 <= i < |records[1..]| && records[1..][i].key == key ==>
          records[0].serial < records[1..][i].serial;
        forall r | r in FilterRecords(records[1..], key)
          ensures r in records[1..] && r.key == key
        {
          FilterRecordsMembers(records[1..], key, r);
        }
      }
    }
  }

  lemma SerialOrderedNoDuplicates(records: seq<S.Record>, i: nat, j: nat)
    requires S.SerialOrdered(records)
    requires 0 <= i < |records| && 0 <= j < |records| && i != j
    ensures records[i] != records[j]
  {
    if i < j {
      assert records[i].serial < records[j].serial;
    } else {
      assert records[j].serial < records[i].serial;
    }
  }

  lemma SerialOrderedSameHead(a: seq<S.Record>, b: seq<S.Record>)
    requires |a| > 0 && |b| > 0
    requires S.SerialOrdered(a) && S.SerialOrdered(b)
    requires multiset(a) == multiset(b)
    ensures a[0] == b[0]
  {
    assert a[0] in multiset(a);
    assert a[0] in multiset(b);
    assert a[0] in b;
    var j :| 0 <= j < |b| && b[j] == a[0];
    if j != 0 {
      assert b[0] in multiset(b);
      assert b[0] in multiset(a);
      assert b[0] in a;
      var i :| 0 <= i < |a| && a[i] == b[0];
      if i == 0 {
        SerialOrderedNoDuplicates(b, 0, j);
        assert false;
      } else {
        assert a[0].serial < a[i].serial;
        assert b[0].serial < b[j].serial;
        assert false;
      }
    }
  }

  lemma SerialOrderedMultisetEqual(a: seq<S.Record>, b: seq<S.Record>)
    requires S.SerialOrdered(a) && S.SerialOrdered(b)
    requires multiset(a) == multiset(b)
    ensures a == b
    decreases |a|
  {
    if |a| == 0 {
      assert |b| == 0;
    } else {
      assert |multiset(a)| == |a| && |multiset(b)| == |b|;
      assert |b| == |a|;
      SerialOrderedSameHead(a, b);
      assert S.SerialOrdered(a[1..]);
      assert S.SerialOrdered(b[1..]);
      assert a == [a[0]] + a[1..];
      assert b == [b[0]] + b[1..];
      assert multiset(a) == multiset{a[0]} + multiset(a[1..]);
      assert multiset(b) == multiset{b[0]} + multiset(b[1..]);
      MultisetCancelLeft(a[0], multiset(a[1..]), multiset(b[1..]));
      assert multiset(a[1..]) == multiset(b[1..]);
      SerialOrderedMultisetEqual(a[1..], b[1..]);
      assert a == [a[0]] + a[1..];
      assert b == [b[0]] + b[1..];
    }
  }

  lemma FilterRecordsMultiset(records: seq<S.Record>, sorted: seq<S.Record>, key: int)
    requires multiset(records) == multiset(sorted)
    ensures multiset(FilterRecords(records, key)) == multiset(FilterRecords(sorted, key))
    decreases |records|
  {
    if |records| != 0 {
      assert records[0] in multiset(records);
      assert records[0] in multiset(sorted);
      assert records[0] in sorted;
      var rest := RemoveOne(sorted, records[0]);
      RemoveOneMultiset(sorted, records[0]);
      assert records == [records[0]] + records[1..];
      assert multiset(records) == multiset{records[0]} + multiset(records[1..]);
      MultisetCancelLeft(records[0], multiset(records[1..]), multiset(rest));
      assert multiset(records[1..]) == multiset(rest);
      FilterRecordsMultiset(records[1..], rest, key);
      FilterRecordsRemoveOne(sorted, records[0], key);
      assert records == [records[0]] + records[1..];
    }
  }

  function RemoveOne(records: seq<S.Record>, r: S.Record): seq<S.Record>
    requires r in records
    decreases |records|
  {
    if records[0] == r then records[1..]
    else [records[0]] + RemoveOne(records[1..], r)
  }

  lemma RemoveOneMultiset(records: seq<S.Record>, r: S.Record)
    requires r in records
    ensures multiset(records) == multiset{r} + multiset(RemoveOne(records, r))
    decreases |records|
  {
    if records[0] != r {
      RemoveOneMultiset(records[1..], r);
      assert records == [records[0]] + records[1..];
      assert RemoveOne(records, r) == [records[0]] + RemoveOne(records[1..], r);
      assert multiset(records) == multiset{records[0]} + multiset(records[1..]);
    } else {
      assert records == [r] + records[1..];
    }
  }

  lemma FilterRecordsRemoveOne(records: seq<S.Record>, removed: S.Record, key: int)
    requires removed in records
    ensures multiset(FilterRecords(records, key)) ==
      (if removed.key == key then multiset{removed} else multiset{}) +
      multiset(FilterRecords(RemoveOne(records, removed), key))
    decreases |records|
  {
    if records[0] != removed {
      assert removed in records[1..];
      FilterRecordsRemoveOne(records[1..], removed, key);
    }
  }

  lemma KeySortedAllPairs(records: seq<S.Record>, i: nat, j: nat)
    requires S.KeySorted(records) && 0 <= i < j < |records|
    ensures records[i].key <= records[j].key
    decreases j
  {
    if j > i + 1 {
      KeySortedAllPairs(records, i, j - 1);
    }
  }

  lemma StableRecords(records: seq<S.Record>)
    requires S.SerialOrdered(records)
    ensures M.SortedByKey(Items(S.StableSort(records)))
    ensures M.Stable(Items(records), Items(S.StableSort(records)))
    ensures multiset(Items(S.StableSort(records))) == multiset(Items(records))
  {
    reveal M.Stable;
    S.StableSortCorrect(records);
    var sorted := S.StableSort(records);
    ItemsCorrect(sorted);
    forall i, j | 0 <= i < j < |sorted|
      ensures sorted[i].key <= sorted[j].key
    {
      KeySortedAllPairs(sorted, i, j);
    }
    assert M.SortedByKey(Items(sorted));
    forall key | true
      ensures M.FilterByKey(Items(records), key) == M.FilterByKey(Items(sorted), key)
    {
      FilterRecordsItems(records, key);
      FilterRecordsItems(sorted, key);
      FilterRecordsOrdered(records, key);
      FilterRecordsStable(sorted, key);
      FilterRecordsMultiset(records, sorted, key);
      SerialOrderedMultisetEqual(FilterRecords(records, key), FilterRecords(sorted, key));
    }
    assert multiset(Items(records)) == multiset(Items(sorted)) by {
      assert multiset(records) == multiset(sorted);
      ItemsMultiset(records, sorted);
    }
  }

  lemma {:vcs_split_on_every_assert} {:timeLimit 120} ItemsMultiset(a: seq<S.Record>, b: seq<S.Record>)
    requires multiset(a) == multiset(b)
    ensures multiset(Items(a)) == multiset(Items(b))
    decreases |a|
  {
    if |a| == 0 {
      assert |b| == 0;
    } else {
      assert a[0] in multiset(a);
      assert a[0] in multiset(b);
      assert a[0] in b;
      var j :| 0 <= j < |b| && b[j] == a[0];
      var rest := b[..j] + b[j+1..];
      assert b == b[..j] + [b[j]] + b[j+1..];
      assert a == [a[0]] + a[1..];
      assert multiset(a) == multiset{a[0]} + multiset(a[1..]);
      assert multiset(b) == multiset(b[..j]) + multiset{b[j]} + multiset(b[j+1..]);
      assert multiset(rest) == multiset(b[..j]) + multiset(b[j+1..]);
      MultisetCancelLeft(a[0], multiset(a[1..]), multiset(rest));
      assert multiset(a[1..]) == multiset(rest);
      ItemsMultiset(a[1..], rest);
      assert Items(a) == [M.Item(a[0].key, a[0].serial)] + Items(a[1..]);
      ItemsConcat(b[..j], [b[j]] + b[j+1..]);
      ItemsConcat([b[j]], b[j+1..]);
      ItemsConcat(b[..j], b[j+1..]);
      var item := M.Item(a[0].key, a[0].serial);
      assert Items([b[j]]) == [item];
      assert b == b[..j] + ([b[j]] + b[j+1..]);
      assert Items(b) == Items(b[..j] + ([b[j]] + b[j+1..]));
      assert Items(b) == Items(b[..j]) + Items([b[j]] + b[j+1..]);
      assert Items([b[j]] + b[j+1..]) == [item] + Items(b[j+1..]);
      assert Items(rest) == Items(b[..j]) + Items(b[j+1..]);
      assert multiset(Items(a)) == multiset{item} + multiset(Items(a[1..]));
      assert multiset(Items(b)) == multiset{item} + multiset(Items(rest));
    }
  }

  ghost predicate AllSorted(runs: seq<seq<M.Item>>) {
    forall i :: 0 <= i < |runs| ==> M.SortedByKey(runs[i])
  }

  function MakeRuns(records: seq<S.Record>, runSize: nat): seq<seq<M.Item>>
    requires runSize > 0
    decreases |records|
  {
    if |records| == 0 then []
    else if |records| <= runSize then [Items(S.StableSort(records))]
    else [Items(S.StableSort(records[..runSize]))] + MakeRuns(records[runSize..], runSize)
  }

  lemma SerialOrderedSlice(records: seq<S.Record>, lo: nat, hi: nat)
    requires S.SerialOrdered(records) && lo <= hi <= |records|
    ensures S.SerialOrdered(records[lo..hi])
  {
  }

  lemma MakeRunsCorrect(records: seq<S.Record>, runSize: nat)
    requires S.SerialOrdered(records) && runSize > 0
    ensures AllSorted(MakeRuns(records, runSize))
    ensures M.Stable(Items(records), M.ConcatAll(MakeRuns(records, runSize)))
    ensures multiset(M.ConcatAll(MakeRuns(records, runSize))) == multiset(Items(records))
    decreases |records|
  {
    if |records| == 0 {
      M.StableRefl(Items(records));
      assert M.ConcatAll(MakeRuns(records, runSize)) == Items(records);
    } else if |records| <= runSize {
      StableRecords(records);
      assert M.ConcatAll(MakeRuns(records, runSize)) == Items(S.StableSort(records));
    } else {
      SerialOrderedSlice(records, 0, runSize);
      SerialOrderedSlice(records, runSize, |records|);
      StableRecords(records[..runSize]);
      MakeRunsCorrect(records[runSize..], runSize);
      var first := Items(S.StableSort(records[..runSize]));
      var rest := M.ConcatAll(MakeRuns(records[runSize..], runSize));
      assert M.ConcatAll(MakeRuns(records, runSize)) == first + rest;
      ItemsConcat(records[..runSize], records[runSize..]);
      assert records == records[..runSize] + records[runSize..];
      StableConcat(Items(records[..runSize]), Items(records[runSize..]), first, rest);
      assert multiset(first + rest) == multiset(first) + multiset(rest);
    }
  }

  lemma ConcatAllAppend(prefix: seq<seq<M.Item>>, suffix: seq<seq<M.Item>>)
    ensures M.ConcatAll(prefix + suffix) == M.ConcatAll(prefix) + M.ConcatAll(suffix)
    decreases |prefix|
  {
    if |prefix| == 0 {
      assert prefix + suffix == suffix;
      assert M.ConcatAll(prefix) == [];
      assert M.ConcatAll(prefix + suffix) == M.ConcatAll(suffix);
    } else {
      ConcatAllAppend(prefix[1..], suffix);
      assert prefix + suffix == [prefix[0]] + (prefix[1..] + suffix);
      assert M.ConcatAll(prefix) == prefix[0] + M.ConcatAll(prefix[1..]);
      assert M.ConcatAll(prefix + suffix) == prefix[0] + M.ConcatAll(prefix[1..] + suffix);
    }
  }

  lemma StableConcat(a: seq<M.Item>, b: seq<M.Item>, c: seq<M.Item>, d: seq<M.Item>)
    requires M.Stable(a, c) && M.Stable(b, d)
    ensures M.Stable(a + b, c + d)
  {
    reveal M.Stable;
    forall k: int
      ensures M.FilterByKey(c + d, k) == M.FilterByKey(a + b, k)
    {
      M.FilterByKeyConcat(a, b, k);
      M.FilterByKeyConcat(c, d, k);
      assert M.FilterByKey(a, k) == M.FilterByKey(c, k);
      assert M.FilterByKey(b, k) == M.FilterByKey(d, k);
    }
  }

  method MergeRound(runs: seq<seq<M.Item>>, fanIn: nat, input: seq<M.Item>) returns (round: seq<seq<M.Item>>)
    requires fanIn > 0 && |runs| > 0 && AllSorted(runs)
    requires M.Stable(input, M.ConcatAll(runs))
    ensures AllSorted(round) && |round| > 0
    ensures multiset(M.ConcatAll(round)) == multiset(M.ConcatAll(runs))
    ensures M.Stable(input, M.ConcatAll(round))
    ensures fanIn >= 2 && |runs| > 1 ==> |round| < |runs|
  {
    if |runs| <= fanIn {
      var merged := M.MergeK(runs);
      round := [merged];
      assert M.ConcatAll(round) == merged;
      M.StableTrans(input, M.ConcatAll(runs), merged);
    } else {
      var prefix := runs[..fanIn];
      var suffix := runs[fanIn..];
      assert runs == prefix + suffix;
      var merged := M.MergeK(prefix);
      ConcatAllAppend(prefix, suffix);
      round := [merged] + suffix;
      ConcatAllAppend([merged], suffix);
      assert M.ConcatAll(round) == merged + M.ConcatAll(suffix);
      assert multiset(M.ConcatAll(round)) == multiset(merged) + multiset(M.ConcatAll(suffix));
      assert AllSorted(suffix);
      assert AllSorted(round);
      StableReplacePrefix(input, prefix, suffix, merged);
    }
  }

  lemma StableReplacePrefix(input: seq<M.Item>, prefix: seq<seq<M.Item>>, suffix: seq<seq<M.Item>>, merged: seq<M.Item>)
    requires M.Stable(input, M.ConcatAll(prefix + suffix))
    requires M.Stable(M.ConcatAll(prefix), merged)
    ensures M.Stable(input, M.ConcatAll([merged] + suffix))
  {
    ConcatAllAppend(prefix, suffix);
    ConcatAllAppend([merged], suffix);
    M.StableRefl(M.ConcatAll(suffix));
    StableConcat(M.ConcatAll(prefix), M.ConcatAll(suffix), merged, M.ConcatAll(suffix));
    M.StableTrans(input, M.ConcatAll(prefix) + M.ConcatAll(suffix), merged + M.ConcatAll(suffix));
  }

  method MergeToOne(runs: seq<seq<M.Item>>, fanIn: nat, input: seq<M.Item>) returns (out: seq<M.Item>)
    requires fanIn >= 2 && |runs| > 0 && AllSorted(runs)
    requires M.Stable(input, M.ConcatAll(runs))
    ensures M.SortedByKey(out)
    ensures M.Stable(input, out)
    ensures multiset(out) == multiset(M.ConcatAll(runs))
    decreases |runs|
  {
    if |runs| == 1 {
      out := runs[0];
      assert M.ConcatAll(runs) == out;
    } else {
      var round := MergeRound(runs, fanIn, input);
      out := MergeToOne(round, fanIn, input);
    }
  }

  method ExternalSort(records: seq<S.Record>, runSize: nat, fanIn: nat) returns (out: seq<M.Item>)
    requires S.SerialOrdered(records) && runSize > 0 && fanIn >= 2
    ensures M.SortedByKey(out)
    ensures M.Stable(Items(records), out)
    ensures multiset(out) == multiset(Items(records))
  {
    if |records| == 0 {
      out := [];
      M.StableRefl(out);
    } else {
      var runs := MakeRuns(records, runSize);
      MakeRunsCorrect(records, runSize);
      out := MergeToOne(runs, fanIn, Items(records));
    }
  }
}
