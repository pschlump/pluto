module SuffixArray {
  predicate LexLess(a: seq<int>, b: seq<int>)
    decreases |a|
  {
    if a == [] then b != []
    else if b == [] then false
    else if a[0] < b[0] then true
    else if a[0] > b[0] then false
    else LexLess(a[1..], b[1..])
  }

  lemma LexTransitive(a: seq<int>, b: seq<int>, c: seq<int>)
    requires LexLess(a, b) && LexLess(b, c)
    ensures LexLess(a, c)
    decreases |a|
  {
    if a != [] && b != [] && c != [] {
      if a[0] == b[0] && b[0] == c[0] {
        LexTransitive(a[1..], b[1..], c[1..]);
      }
    }
  }

  lemma LexTotal(a: seq<int>, b: seq<int>)
    requires a != b
    ensures LexLess(a, b) || LexLess(b, a)
    decreases |a| + |b|
  {
    if a != [] && b != [] && a[0] == b[0] {
      LexTotal(a[1..], b[1..]);
    }
  }

  predicate BoundedOrder(order: seq<int>, n: nat) {
    forall i :: 0 <= i < |order| ==> 0 <= order[i] < n
  }

  predicate NoDuplicates(order: seq<int>) {
    forall i, j :: 0 <= i < j < |order| ==> order[i] != order[j]
  }

  predicate ValidOrder(order: seq<int>, n: nat) {
    |order| == n && BoundedOrder(order, n) && NoDuplicates(order) &&
    forall k :: 0 <= k < n ==> k in order
  }

  predicate SortedIndices(text: seq<int>, order: seq<int>)
    requires BoundedOrder(order, |text| + 1)
  {
    forall i, j :: 0 <= i < j < |order| ==>
      LexLess(text[order[i]..], text[order[j]..])
  }

  function InsertSorted(text: seq<int>, order: seq<int>, start: nat): seq<int>
    requires BoundedOrder(order, |text| + 1) && start <= |text|
    ensures BoundedOrder(InsertSorted(text, order, start), |text| + 1)
  {
    if order == [] then [start]
    else if LexLess(text[start..], text[order[0]..]) then [start] + order
    else [order[0]] + InsertSorted(text, order[1..], start)
  }

  lemma InsertSortedValid(text: seq<int>, order: seq<int>, start: nat)
    requires BoundedOrder(order, |text| + 1) && NoDuplicates(order)
    requires start <= |text| && start !in order
    ensures |InsertSorted(text, order, start)| == |order| + 1
    ensures BoundedOrder(InsertSorted(text, order, start), |text| + 1)
    ensures NoDuplicates(InsertSorted(text, order, start))
    ensures start in InsertSorted(text, order, start)
    ensures forall k :: k in order ==> k in InsertSorted(text, order, start)
    ensures forall k :: k in InsertSorted(text, order, start) ==> k == start || k in order
    decreases |order|
  {
    if order != [] && !LexLess(text[start..], text[order[0]..]) {
      InsertSortedValid(text, order[1..], start);
      assert order[0] !in InsertSorted(text, order[1..], start);
    }
  }

  lemma InsertSortedBounded(text: seq<int>, order: seq<int>, start: nat, n: nat)
    requires BoundedOrder(order, n) && BoundedOrder(order, |text| + 1) && start < n && start <= |text|
    ensures BoundedOrder(InsertSorted(text, order, start), n)
    decreases |order|
  {
    if order != [] && !LexLess(text[start..], text[order[0]..]) {
      InsertSortedBounded(text, order[1..], start, n);
    }
  }

  lemma MemberAfterHead(xs: seq<int>, value: int)
    requires |xs| > 0 && value in xs[1..]
    ensures exists k :: 1 <= k < |xs| && xs[k] == value
  {}

  lemma InsertSortedOrder(text: seq<int>, order: seq<int>, start: nat)
    requires BoundedOrder(order, |text| + 1) && NoDuplicates(order)
    requires start <= |text| && start !in order
    requires SortedIndices(text, order)
    ensures SortedIndices(text, InsertSorted(text, order, start))
    decreases |order|
  {
    if order != [] {
      if LexLess(text[start..], text[order[0]..]) {
        forall i, j | 0 <= i < j < |InsertSorted(text, order, start)|
          ensures LexLess(text[InsertSorted(text, order, start)[i]..], text[InsertSorted(text, order, start)[j]..])
        {
          if i == 0 && j > 1 {
            LexTransitive(text[start..], text[order[0]..], text[order[j-1]..]);
          }
        }
      } else {
        InsertSortedValid(text, order[1..], start);
        InsertSortedOrder(text, order[1..], start);
        var inserted := InsertSorted(text, order[1..], start);
        assert order[0] !in inserted;
        forall j | 1 <= j < |inserted| + 1
          ensures LexLess(text[order[0]..], text[([order[0]] + inserted)[j]..])
        {
          var value := ([order[0]] + inserted)[j];
          if value == start {
            assert text[start..] != text[order[0]..];
            LexTotal(text[order[0]..], text[start..]);
          } else {
            assert value in order[1..];
            MemberAfterHead(order, value);
            var k :| 1 <= k < |order| && order[k] == value;
            assert LexLess(text[order[0]..], text[order[k]..]);
          }
        }
      }
    }
  }

  function SortedSuffixesUpTo(text: seq<int>, n: nat): seq<int>
    requires n <= |text|
    ensures BoundedOrder(SortedSuffixesUpTo(text, n), |text| + 1)
    decreases n
  {
    if n == 0 then []
    else InsertSorted(text, SortedSuffixesUpTo(text, n - 1), n - 1)
  }

  lemma SortedSuffixesUpToValid(text: seq<int>, n: nat)
    requires n <= |text|
    ensures BoundedOrder(SortedSuffixesUpTo(text, n), n)
    ensures |SortedSuffixesUpTo(text, n)| == n
    ensures NoDuplicates(SortedSuffixesUpTo(text, n))
    ensures forall k :: 0 <= k < n ==> k in SortedSuffixesUpTo(text, n)
    ensures SortedIndices(text, SortedSuffixesUpTo(text, n))
    decreases n
  {
    if n > 0 {
      SortedSuffixesUpToValid(text, n - 1);
      var previous := SortedSuffixesUpTo(text, n - 1);
      assert n - 1 !in previous;
      InsertSortedValid(text, previous, n - 1);
      InsertSortedBounded(text, previous, n - 1, n);
      InsertSortedOrder(text, previous, n - 1);
    }
  }

  function SortedSuffixes(text: seq<int>): seq<int> {
    SortedSuffixesUpTo(text, |text|)
  }

  lemma SortedSuffixesValid(text: seq<int>)
    ensures ValidOrder(SortedSuffixes(text), |text|)
    ensures SortedIndices(text, SortedSuffixes(text))
  {
    SortedSuffixesUpToValid(text, |text|);
  }

  function CommonPrefix(a: seq<int>, b: seq<int>, fuel: nat): nat
    ensures CommonPrefix(a, b, fuel) <= fuel
    ensures CommonPrefix(a, b, fuel) <= |a| && CommonPrefix(a, b, fuel) <= |b|
    ensures a[..CommonPrefix(a, b, fuel)] == b[..CommonPrefix(a, b, fuel)]
    ensures fuel <= |a| && fuel <= |b| && CommonPrefix(a, b, fuel) < fuel ==>
      a[CommonPrefix(a, b, fuel)] != b[CommonPrefix(a, b, fuel)]
    decreases fuel
  {
    if fuel == 0 || a == [] || b == [] || a[0] != b[0] then 0
    else 1 + CommonPrefix(a[1..], b[1..], fuel - 1)
  }

  function LCP(text: seq<int>, order: seq<int>, at: nat): nat
    requires BoundedOrder(order, |text| + 1) && at < |order|
  {
    if at == 0 then 0
    else CommonPrefix(text[order[at-1]..], text[order[at]..], |text|)
  }

  function LCPTableFrom(text: seq<int>, order: seq<int>, at: nat): seq<int>
    requires BoundedOrder(order, |text| + 1) && at <= |order|
    ensures |LCPTableFrom(text, order, at)| == |order| - at
    ensures forall i :: 0 <= i < |LCPTableFrom(text, order, at)| ==>
      LCPTableFrom(text, order, at)[i] == LCP(text, order, at + i)
    decreases |order| - at
  {
    if at == |order| then [] else [LCP(text, order, at)] + LCPTableFrom(text, order, at + 1)
  }

  function LCPTable(text: seq<int>, order: seq<int>): seq<int>
    requires BoundedOrder(order, |text| + 1)
  {
    LCPTableFrom(text, order, 0)
  }

  function RankFrom(order: seq<int>, start: nat, at: nat): int
    requires at <= |order|
    ensures RankFrom(order, start, at) == -1 ||
      (at <= RankFrom(order, start, at) < |order| && order[RankFrom(order, start, at)] == start)
    ensures start !in order[at..] ==> RankFrom(order, start, at) == -1
    ensures start in order[at..] ==>
      at <= RankFrom(order, start, at) < |order| && order[RankFrom(order, start, at)] == start
    decreases |order| - at
  {
    if at == |order| then -1
    else if order[at] == start then at
    else RankFrom(order, start, at + 1)
  }

  function Rank(order: seq<int>, start: nat): int {
    RankFrom(order, start, 0)
  }

  lemma RankValid(order: seq<int>, start: nat)
    requires ValidOrder(order, |order|) && start < |order|
    ensures 0 <= Rank(order, start) < |order|
    ensures order[Rank(order, start)] == start
  {
    assert start in order[0..];
  }

  function BestRepeatedFrom(text: seq<int>, order: seq<int>, at: nat): (nat, nat)
    requires BoundedOrder(order, |text| + 1) && 1 <= at <= |order|
    ensures BestRepeatedFrom(text, order, at).0 <= |text|
    ensures BestRepeatedFrom(text, order, at).1 <= |text| - BestRepeatedFrom(text, order, at).0
    ensures forall k :: at <= k < |order| ==> LCP(text, order, k) <= BestRepeatedFrom(text, order, at).1
    ensures BestRepeatedFrom(text, order, at).1 == 0 ||
      exists k :: at <= k < |order| && BestRepeatedFrom(text, order, at).0 == order[k] &&
        BestRepeatedFrom(text, order, at).1 == LCP(text, order, k)
    decreases |order| - at
  {
    if at == |order| then (0, 0)
    else
      var rest := BestRepeatedFrom(text, order, at + 1);
      var here := LCP(text, order, at);
      if here >= rest.1 then (order[at], here) else rest
  }

  function LongestRepeated(text: seq<int>, order: seq<int>): (nat, nat)
    requires BoundedOrder(order, |text| + 1)
  {
    if |order| < 2 then (0, 0) else BestRepeatedFrom(text, order, 1)
  }

  function LongestRepeatedSubstring(text: seq<int>): seq<int>
  {
    var order := SortedSuffixes(text);
    SortedSuffixesValid(text);
    var best := LongestRepeated(text, order);
    text[best.0..best.0+best.1]
  }

  function Used(s: seq<int>, t: seq<int>, b: int): bool {
    b in s || b in t
  }

  function PickSeparatorFrom(s: seq<int>, t: seq<int>, b: nat): int
    requires b <= 256
    ensures PickSeparatorFrom(s, t, b) == -1 ||
      (b <= PickSeparatorFrom(s, t, b) < 256 && !Used(s, t, PickSeparatorFrom(s, t, b)))
    ensures PickSeparatorFrom(s, t, b) == -1 ==>
      forall k :: b <= k < 256 ==> Used(s, t, k)
    decreases 256 - b
  {
    if b == 256 then -1
    else if !Used(s, t, b) then b
    else PickSeparatorFrom(s, t, b + 1)
  }

  function PickSeparator(s: seq<int>, t: seq<int>): int {
    PickSeparatorFrom(s, t, 0)
  }

  predicate CrossHalf(ns: nat, a: int, b: int) {
    (0 <= a < ns && b > ns) || (0 <= b < ns && a > ns)
  }

  function BestCrossFrom(text: seq<int>, order: seq<int>, ns: nat, at: nat): (int, nat)
    requires BoundedOrder(order, |text| + 1) && 1 <= at <= |order| && ns < |text|
    ensures 0 <= BestCrossFrom(text, order, ns, at).0 <= |text|
    ensures BestCrossFrom(text, order, ns, at).1 <= |text| - BestCrossFrom(text, order, ns, at).0
    ensures forall k :: at <= k < |order| && CrossHalf(ns, order[k-1], order[k]) ==>
      LCP(text, order, k) <= BestCrossFrom(text, order, ns, at).1
    ensures BestCrossFrom(text, order, ns, at).1 == 0 ||
      exists k :: at <= k < |order| && CrossHalf(ns, order[k-1], order[k]) &&
        BestCrossFrom(text, order, ns, at).0 == order[k] && BestCrossFrom(text, order, ns, at).1 == LCP(text, order, k)
    decreases |order| - at
  {
    if at == |order| then (0, 0)
    else
      var rest := BestCrossFrom(text, order, ns, at + 1);
      var here := LCP(text, order, at);
      if CrossHalf(ns, order[at-1], order[at]) && here >= rest.1 then (order[at], here)
      else rest
  }

  function LCS(s: seq<int>, t: seq<int>): (seq<int>, bool) {
    var sep := PickSeparator(s, t);
    if sep < 0 then ([], false)
    else
      var cat := s + [sep] + t;
      var order := SortedSuffixes(cat);
      SortedSuffixesValid(cat);
      var best := BestCrossFrom(cat, order, |s|, 1);
      (cat[best.0..best.0+best.1], true)
  }
}
