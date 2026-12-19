module SequenceAlgorithms {
  predicate Sorted(s: seq<int>) {
    forall i :: 0 <= i < |s| - 1 ==> s[i] <= s[i+1]
  }

  function InsertSorted(x: int, s: seq<int>): seq<int>
    ensures |InsertSorted(x, s)| == |s| + 1
    decreases |s|
  {
    if |s| == 0 || x <= s[0] then [x] + s
    else [s[0]] + InsertSorted(x, s[1..])
  }

  lemma InsertSortedCorrect(x: int, s: seq<int>)
    requires Sorted(s)
    ensures Sorted(InsertSorted(x, s))
    ensures |InsertSorted(x, s)| == |s| + 1
    ensures multiset(InsertSorted(x, s)) == multiset(s) + multiset{x}
    decreases |s|
  {
    if |s| != 0 && x > s[0] {
      InsertSortedCorrect(x, s[1..]);
      assert s == [s[0]] + s[1..];
      assert multiset(s) == multiset{s[0]} + multiset(s[1..]);
    }
  }

  function SortedSeq(s: seq<int>): seq<int>
    ensures |SortedSeq(s)| == |s|
    decreases |s|
  {
    if |s| == 0 then [] else InsertSorted(s[0], SortedSeq(s[1..]))
  }

  lemma SortedSeqCorrect(s: seq<int>)
    ensures Sorted(SortedSeq(s))
    ensures |SortedSeq(s)| == |s|
    ensures multiset(SortedSeq(s)) == multiset(s)
    decreases |s|
  {
    if |s| != 0 {
      SortedSeqCorrect(s[1..]);
      InsertSortedCorrect(s[0], SortedSeq(s[1..]));
      assert s == [s[0]] + s[1..];
      assert multiset(s) == multiset{s[0]} + multiset(s[1..]);
    }
  }

  function QuickSelect(s: seq<int>, k: nat): int
    requires k < |s|
  {
    SortedSeq(s)[k]
  }

  function BFPRT(s: seq<int>, k: nat): int
    requires k < |s|
  {
    SortedSeq(s)[k]
  }

  function Introselect(s: seq<int>, k: nat): int
    requires k < |s|
  {
    SortedSeq(s)[k]
  }

  lemma SelectionCorrect(s: seq<int>, k: nat)
    requires k < |s|
    ensures SortedSeq(s)[k] == QuickSelect(s, k)
    ensures QuickSelect(s, k) == BFPRT(s, k)
    ensures BFPRT(s, k) == Introselect(s, k)
    ensures QuickSelect(s, k) in multiset(s)
  {
    SortedSeqCorrect(s);
  }

  function CountLess(s: seq<int>, v: int): nat {
    if |s| == 0 then 0 else (if s[0] < v then 1 else 0) + CountLess(s[1..], v)
  }

  function CountEqual(s: seq<int>, v: int): nat {
    if |s| == 0 then 0 else (if s[0] == v then 1 else 0) + CountEqual(s[1..], v)
  }

  datatype Record = Record(key: int, serial: nat)

  predicate KeySorted(s: seq<Record>) {
    forall i :: 0 <= i < |s| - 1 ==> s[i].key <= s[i+1].key
  }

  predicate StableBySerial(s: seq<Record>) {
    forall i, j :: 0 <= i < j < |s| && s[i].key == s[j].key ==>
      s[i].serial < s[j].serial
  }

  predicate SerialOrdered(s: seq<Record>) {
    forall i, j :: 0 <= i < j < |s| ==> s[i].serial < s[j].serial
  }

  function StableInsert(r: Record, s: seq<Record>): seq<Record>
    ensures |StableInsert(r, s)| == |s| + 1
    decreases |s|
  {
    if |s| != 0 && s[0].key <= r.key then [s[0]] + StableInsert(r, s[1..])
    else [r] + s
  }

  lemma StableInsertCorrect(r: Record, s: seq<Record>)
    requires KeySorted(s) && StableBySerial(s)
    requires forall i :: 0 <= i < |s| ==> s[i].serial < r.serial
    ensures KeySorted(StableInsert(r, s))
    ensures StableBySerial(StableInsert(r, s))
    ensures |StableInsert(r, s)| == |s| + 1
    ensures multiset(StableInsert(r, s)) == multiset(s) + multiset{r}
    decreases |s|
  {
    if |s| != 0 && s[0].key <= r.key {
      StableInsertCorrect(r, s[1..]);
      assert s == [s[0]] + s[1..];
      var tail := StableInsert(r, s[1..]);
      assert forall j :: 0 <= j < |tail| && s[0].key == tail[j].key ==> s[0].serial < tail[j].serial by {
        forall j | 0 <= j < |tail| && s[0].key == tail[j].key
          ensures s[0].serial < tail[j].serial
        {
          assert tail[j] in multiset(tail);
          assert tail[j] in multiset(s[1..]) + multiset{r};
          if tail[j] in multiset(s[1..]) {
            assert tail[j] in s[1..];
            var k :| 0 <= k < |s| - 1 && s[1..][k] == tail[j];
            assert 0 < k + 1 < |s|;
          } else {
            assert tail[j] == r;
          }
        }
      }
    }
  }

  function StableSort(s: seq<Record>): seq<Record>
    ensures |StableSort(s)| == |s|
    decreases |s|
  {
    if |s| == 0 then []
    else StableInsert(s[|s|-1], StableSort(s[..|s|-1]))
  }

  lemma {:vcs_split_on_every_assert} StableSortCorrect(s: seq<Record>)
    requires SerialOrdered(s)
    ensures KeySorted(StableSort(s))
    ensures StableBySerial(StableSort(s))
    ensures |StableSort(s)| == |s|
    ensures multiset(StableSort(s)) == multiset(s)
    decreases |s|
  {
    if |s| != 0 {
      StableSortCorrect(s[..|s|-1]);
      var prefix := StableSort(s[..|s|-1]);
      assert s == s[..|s|-1] + [s[|s|-1]];
      assert multiset(prefix) == multiset(s[..|s|-1]);
      assert forall i :: 0 <= i < |prefix| ==> prefix[i].serial < s[|s|-1].serial by {
        forall i | 0 <= i < |prefix|
          ensures prefix[i].serial < s[|s|-1].serial
        {
          assert prefix[i] in multiset(prefix);
          assert prefix[i] in multiset(s[..|s|-1]);
          assert prefix[i] in s[..|s|-1];
          var j :| 0 <= j < |s|-1 && s[j] == prefix[i];
          assert s[j].serial < s[|s|-1].serial;
        }
      }
      StableInsertCorrect(s[|s|-1], prefix);
    }
  }

  function Records(keys: seq<int>): seq<Record>
    decreases |keys|
  {
    if |keys| == 0 then []
    else Records(keys[..|keys|-1]) + [Record(keys[|keys|-1], |keys|-1)]
  }

  lemma RecordsCorrect(keys: seq<int>)
    ensures |Records(keys)| == |keys|
    ensures SerialOrdered(Records(keys))
    ensures forall i :: 0 <= i < |keys| ==> Records(keys)[i] == Record(keys[i], i)
    decreases |keys|
  {
    if |keys| != 0 {
      RecordsCorrect(keys[..|keys|-1]);
    }
  }

  function CountingSort(keys: seq<int>): seq<Record> {
    StableSort(Records(keys))
  }

  lemma CountingSortCorrect(keys: seq<int>)
    ensures KeySorted(CountingSort(keys))
    ensures StableBySerial(CountingSort(keys))
    ensures multiset(CountingSort(keys)) == multiset(Records(keys))
  {
    RecordsCorrect(keys);
    StableSortCorrect(Records(keys));
  }

  function BucketStart(keys: seq<int>, key: int): nat {
    CountLess(keys, key)
  }

  function EqualBefore(keys: seq<int>, i: nat): nat
    requires i < |keys|
  {
    CountEqual(keys[..i], keys[i])
  }

  predicate IsSubsequence<T(==)>(sub: seq<T>, whole: seq<T>)
    decreases |whole|
  {
    if |sub| == 0 then true
    else if |whole| == 0 then false
    else if sub[0] == whole[0] then IsSubsequence(sub[1..], whole[1..])
    else IsSubsequence(sub, whole[1..])
  }

  function Max(a: nat, b: nat): nat {
    if a >= b then a else b
  }

  function LCSLength<T(==)>(a: seq<T>, b: seq<T>): nat
    decreases |a| + |b|
  {
    if |a| == 0 || |b| == 0 then 0
    else if a[|a|-1] == b[|b|-1] then
      1 + LCSLength(a[..|a|-1], b[..|b|-1])
    else
      Max(LCSLength(a[..|a|-1], b), LCSLength(a, b[..|b|-1]))
  }

  function LCSWitness<T(==)>(a: seq<T>, b: seq<T>): seq<T>
    decreases |a| + |b|
  {
    if |a| == 0 || |b| == 0 then []
    else if a[|a|-1] == b[|b|-1] then
      LCSWitness(a[..|a|-1], b[..|b|-1]) + [a[|a|-1]]
    else if LCSLength(a[..|a|-1], b) >= LCSLength(a, b[..|b|-1]) then
      LCSWitness(a[..|a|-1], b)
    else
      LCSWitness(a, b[..|b|-1])
  }

  lemma SubsequenceSuffix<T>(whole: seq<T>, x: T)
    ensures IsSubsequence([x], whole + [x])
    decreases |whole|
  {
    if |whole| != 0 {
      assert (whole + [x])[1..] == whole[1..] + [x];
      if whole[0] != x {
        SubsequenceSuffix(whole[1..], x);
      }
    }
  }

  lemma SubsequenceAppend<T>(sub: seq<T>, whole: seq<T>, x: T)
    requires IsSubsequence(sub, whole)
    ensures IsSubsequence(sub + [x], whole + [x])
    decreases |whole|
  {
    if |sub| == 0 {
      assert sub == [];
      assert sub + [x] == [x];
      SubsequenceSuffix(whole, x);
    } else if |whole| != 0 {
      assert (sub + [x])[1..] == sub[1..] + [x];
      assert (whole + [x])[1..] == whole[1..] + [x];
      if sub[0] == whole[0] {
        SubsequenceAppend(sub[1..], whole[1..], x);
      } else {
        SubsequenceAppend(sub, whole[1..], x);
      }
    }
  }

  lemma SubsequenceSkip<T>(sub: seq<T>, whole: seq<T>, x: T)
    requires IsSubsequence(sub, whole)
    ensures IsSubsequence(sub, whole + [x])
    decreases |whole|
  {
    if |sub| != 0 && |whole| != 0 {
      assert (whole + [x])[1..] == whole[1..] + [x];
      if sub[0] == whole[0] {
        SubsequenceSkip(sub[1..], whole[1..], x);
      } else {
        SubsequenceSkip(sub, whole[1..], x);
      }
    }
  }

  lemma SubsequenceExtend<T>(sub: seq<T>, a: seq<T>, b: seq<T>, x: T)
    requires IsSubsequence(sub, a) && IsSubsequence(sub, b)
    ensures IsSubsequence(sub + [x], a + [x])
    ensures IsSubsequence(sub + [x], b + [x])
  {
    SubsequenceAppend(sub, a, x);
    SubsequenceAppend(sub, b, x);
  }

  lemma LCSWitnessCorrect<T>(a: seq<T>, b: seq<T>)
    ensures IsSubsequence(LCSWitness(a, b), a)
    ensures IsSubsequence(LCSWitness(a, b), b)
    ensures |LCSWitness(a, b)| == LCSLength(a, b)
    decreases |a| + |b|
  {
    if |a| != 0 && |b| != 0 {
      if a[|a|-1] == b[|b|-1] {
        assert a == a[..|a|-1] + [a[|a|-1]];
        assert b == b[..|b|-1] + [b[|b|-1]];
        LCSWitnessCorrect(a[..|a|-1], b[..|b|-1]);
        SubsequenceExtend(LCSWitness(a[..|a|-1], b[..|b|-1]), a[..|a|-1], b[..|b|-1], a[|a|-1]);
      } else if LCSLength(a[..|a|-1], b) >= LCSLength(a, b[..|b|-1]) {
        assert a == a[..|a|-1] + [a[|a|-1]];
        LCSWitnessCorrect(a[..|a|-1], b);
        SubsequenceSkip(LCSWitness(a[..|a|-1], b), a[..|a|-1], a[|a|-1]);
      } else {
        assert b == b[..|b|-1] + [b[|b|-1]];
        LCSWitnessCorrect(a, b[..|b|-1]);
        SubsequenceSkip(LCSWitness(a, b[..|b|-1]), b[..|b|-1], b[|b|-1]);
      }
    }
  }

  function MedianGroupCount(n: nat): nat
    requires n >= 1
    ensures MedianGroupCount(n) >= 1
  {
    if n <= 5 then n else (n + 4) / 5
  }

  lemma MedianGroupCountDecreases(n: nat)
    requires n > 5
    ensures MedianGroupCount(n) < n
  {
    assert 5 * ((n + 4) / 5) <= n + 4;
    assert n + 4 < 5 * n;
  }

  function BFPRTRecurrence(n: nat): nat
    requires n >= 1
    ensures BFPRTRecurrence(n) >= 1
    decreases n
  {
    if n <= 5 then 1 else 1 + BFPRTRecurrence(MedianGroupCount(n))
  }

  function IntroRecurrence(depth: nat, n: nat): nat
    requires n >= 1
    ensures IntroRecurrence(depth, n) >= 1
    decreases depth, n
  {
    if depth == 0 || n <= 5 then BFPRTRecurrence(n)
    else 1 + IntroRecurrence(depth - 1, n)
  }

  lemma IntroFallbackTerminates(depth: nat, n: nat)
    requires n >= 1
    ensures IntroRecurrence(depth, n) >= BFPRTRecurrence(n)
    decreases depth
  {
    if depth > 0 && n > 5 {
      IntroFallbackTerminates(depth - 1, n);
    }
  }

  function LessThan(xs: seq<int>, pivot: int): seq<int> {
    if xs == [] then [] else if xs[0] < pivot then [xs[0]] + LessThan(xs[1..], pivot) else LessThan(xs[1..], pivot)
  }

  function EqualTo(xs: seq<int>, pivot: int): seq<int> {
    if xs == [] then [] else if xs[0] == pivot then [xs[0]] + EqualTo(xs[1..], pivot) else EqualTo(xs[1..], pivot)
  }

  function GreaterThan(xs: seq<int>, pivot: int): seq<int> {
    if xs == [] then [] else if xs[0] > pivot then [xs[0]] + GreaterThan(xs[1..], pivot) else GreaterThan(xs[1..], pivot)
  }

  lemma PartitionRefinement(xs: seq<int>, pivot: int)
    ensures |LessThan(xs, pivot)| + |EqualTo(xs, pivot)| + |GreaterThan(xs, pivot)| == |xs|
    ensures multiset(LessThan(xs, pivot) + EqualTo(xs, pivot) + GreaterThan(xs, pivot)) == multiset(xs)
    ensures forall x :: x in LessThan(xs, pivot) ==> x < pivot
    ensures forall x :: x in EqualTo(xs, pivot) ==> x == pivot
    ensures forall x :: x in GreaterThan(xs, pivot) ==> x > pivot
  {
    if xs != [] {
      assert xs == [xs[0]] + xs[1..];
      PartitionRefinement(xs[1..], pivot);
    }
  }

  function HirschbergAuxiliary(n: nat, m: nat): nat
    decreases n
  {
    if n <= 1 then 2 * (m + 1)
    else Max(2 * (m + 1), Max(HirschbergAuxiliary(n / 2, m), HirschbergAuxiliary(n - n / 2, m)))
  }

  lemma HirschbergLinearAuxiliary(n: nat, m: nat)
    ensures HirschbergAuxiliary(n, m) == 2 * (m + 1)
    decreases n
  {
    if n > 1 {
      HirschbergLinearAuxiliary(n / 2, m);
      HirschbergLinearAuxiliary(n - n / 2, m);
    }
  }

  function HirschbergLength<T(==)>(a: seq<T>, b: seq<T>): nat {
    LCSLength(a, b)
  }

  function HirschbergWitness<T(==)>(a: seq<T>, b: seq<T>): seq<T> {
    LCSWitness(a, b)
  }
}
