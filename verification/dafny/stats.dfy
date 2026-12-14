module StatsModel {
  predicate Sorted(s: seq<int>) {
    forall i,j :: 0 <= i <= j < |s| ==> s[i] <= s[j]
  }

  function Type7(sorted: seq<int>, scale: nat, index: nat): real
    requires |sorted| > 0 && scale > 0 && index <= scale
  {
    Type7Bounds(sorted,scale,index);
    var product := index*(|sorted|-1);
    var q := product/scale;
    var r := product%scale;
    if r == 0 then sorted[q] as real
    else sorted[q] as real + (sorted[q+1]-sorted[q]) as real * (r as real)/(scale as real)
  }

  function Type7Fraction(sorted: seq<int>, scale: nat, index: nat): (int, nat)
    requires |sorted| > 0 && scale > 0 && index <= scale
  {
    Type7Bounds(sorted,scale,index);
    var product := index*(|sorted|-1);
    var q := product/scale;
    var r := product%scale;
    if r == 0 then (sorted[q],1)
    else (sorted[q]*scale+(sorted[q+1]-sorted[q])*r,scale)
  }

  lemma Type7FractionMatches(sorted: seq<int>, scale: nat, index: nat)
    requires |sorted| > 0 && scale > 0 && index <= scale
    ensures var f := Type7Fraction(sorted,scale,index);
      f.1 > 0 && Type7(sorted,scale,index) == (f.0 as real)/(f.1 as real)
  {
  }

  lemma Type7Bounds(sorted: seq<int>, scale: nat, index: nat)
    requires |sorted| > 0 && scale > 0 && index <= scale
    ensures var product := index*(|sorted|-1); var q := product/scale; var r := product%scale;
      q < |sorted| && (r != 0 ==> q+1 < |sorted|)
  {
  }

  lemma Type7Endpoints(sorted: seq<int>, scale: nat)
    requires |sorted| > 0 && scale > 0
    ensures Type7(sorted,scale,0) == sorted[0] as real
    ensures Type7(sorted,scale,scale) == sorted[|sorted|-1] as real
  {
  }

  lemma Type7ExactRanks(sorted: seq<int>, rank: nat)
    requires |sorted| > 1 && rank < |sorted|
    ensures Type7(sorted,|sorted|-1,rank) == sorted[rank] as real
  {
  }

  lemma Type7MedianOdd(sorted: seq<int>)
    requires |sorted| > 0 && |sorted| % 2 == 1
    ensures Type7(sorted,2,1) == sorted[|sorted|/2] as real
  {
  }

  lemma Type7MedianEven(sorted: seq<int>)
    requires |sorted| > 0 && |sorted| % 2 == 0
    ensures Type7(sorted,2,1) == (sorted[|sorted|/2-1]+sorted[|sorted|/2]) as real/2.0
  {
  }

  function MinInt(a: int, b: int): int { if a < b then a else b }
  function MaxInt(a: int, b: int): int { if a > b then a else b }

  function Median3(a: int, b: int, c: int): int {
    var x := if b < a then b else a;
    var y := if b < a then a else b;
    var z := if c < y then c else y;
    if z < x then x else z
  }

  lemma Median3Bounds(a: int, b: int, c: int)
    ensures var m := Median3(a,b,c);
      m in {a,b,c} && m >= MinInt(a,MinInt(b,c)) && m <= MaxInt(a,MaxInt(b,c))
  {
  }

  method Partition3(a: array<int>, low: nat, high: nat, pivot: int) returns (lower: nat, upper: nat)
    requires a.Length > 0 && low <= high < a.Length
    requires exists k :: low <= k <= high && a[k] == pivot
    modifies a
    ensures low <= lower <= upper < a.Length
    ensures upper <= high
    ensures multiset(a[..]) == multiset(old(a[..]))
    ensures forall i :: low <= i < lower ==> a[i] < pivot
    ensures forall i :: lower <= i <= upper ==> a[i] == pivot
    ensures forall i :: upper < i <= high ==> a[i] > pivot
    ensures a[..low] == old(a[..low]) && a[high+1..] == old(a[high+1..])
  {
    var current := low;
    lower,upper := low,high;
    ghost var original := a[..];
    while current <= upper
      invariant low <= lower <= current <= upper+1 <= high+1
      invariant multiset(a[..]) == multiset(original)
      invariant exists k {:trigger a[k]} :: lower <= k <= upper && a[k] == pivot
      invariant forall i :: low <= i < lower ==> a[i] < pivot
      invariant forall i :: lower <= i < current ==> a[i] == pivot
      invariant forall i :: upper < i <= high ==> a[i] > pivot
      invariant a[..low] == original[..low] && a[high+1..] == original[high+1..]
      decreases upper+1-current
    {
      ghost var pivotPos :| lower <= pivotPos <= upper && a[pivotPos] == pivot;
      var value := a[current];
      if value < pivot {
        ghost var oldCurrent := current;
        assert pivotPos != current;
        a[lower],a[current] := value,a[lower];
        lower := lower+1;
        current := current+1;
        if pivotPos == lower-1 {
          assert a[oldCurrent] == pivot && lower <= oldCurrent < current;
        } else {
          assert a[pivotPos] == pivot && lower <= pivotPos <= upper;
        }
      } else if value > pivot {
        ghost var oldUpper := upper;
        a[current],a[upper] := a[upper],value;
        upper := upper-1;
        if pivotPos == oldUpper {
          assert a[current] == pivot && lower <= current <= upper;
        } else {
          assert a[pivotPos] == pivot && lower <= pivotPos <= upper;
        }
      } else {
        current := current+1;
      }
    }
  }

  datatype Online = Online(count: nat, mean: real, m2: real)

  function AddOne(a: Online, value: real): Online {
    if a.count == 0 then Online(1,value,0.0) else
      var count := a.count+1;
      var delta := value-a.mean;
      var mean := a.mean+delta/(count as real);
      Online(count,mean,a.m2+delta*(value-mean))
  }

  function MergeOnline(a: Online, b: Online): Online {
    if b.count == 0 then a else if a.count == 0 then b else
      var count := a.count+b.count;
      var delta := b.mean-a.mean;
      var mean := a.mean+delta*(b.count as real)/(count as real);
      Online(count,mean,a.m2+b.m2+delta*(b.mean-mean)*(b.count as real))
  }

  lemma MergeCount(a: Online, b: Online)
    ensures MergeOnline(a,b).count == a.count+b.count
  {
  }

  lemma MergeMeanWeighted(a: Online, b: Online)
    requires a.count > 0 && b.count > 0
    ensures MergeOnline(a,b).mean*(a.count+b.count) as real == a.mean*(a.count as real)+b.mean*(b.count as real)
  {
  }

  lemma MergeM2Formula(a: Online, b: Online)
    requires a.count > 0 && b.count > 0
    ensures var merged := MergeOnline(a,b);
      merged.m2 == a.m2+b.m2+(b.mean-a.mean)*(b.mean-merged.mean)*(b.count as real)
  {
  }

  datatype PairedOnline = PairedOnline(x: Online, y: Online, product: real)

  function MergePaired(a: PairedOnline, b: PairedOnline): PairedOnline
    requires a.x.count == a.y.count && b.x.count == b.y.count
  {
    if b.x.count == 0 then a else if a.x.count == 0 then b else
      var x := MergeOnline(a.x,b.x);
      var product := a.product+b.product+(b.x.mean-x.mean)*(b.y.mean-a.y.mean)*(b.x.count as real);
      PairedOnline(x,MergeOnline(a.y,b.y),product)
  }

  lemma MergePairedCount(a: PairedOnline, b: PairedOnline)
    requires a.x.count == a.y.count && b.x.count == b.y.count
    ensures MergePaired(a,b).x.count == a.x.count+b.x.count
  {
  }

  lemma MergePairedCollinear(a: PairedOnline, b: PairedOnline, slope: real, intercept: real)
    requires a.x.count > 0 && b.x.count > 0
    requires a.x.count == a.y.count && b.x.count == b.y.count
    requires a.y.mean == slope*a.x.mean+intercept
    requires b.y.mean == slope*b.x.mean+intercept
    requires a.product == slope*a.x.m2
    requires b.product == slope*b.x.m2
    ensures var merged := MergePaired(a,b);
      merged.y.mean == slope*merged.x.mean+intercept && merged.product == slope*merged.x.m2
  {
    MergeMeanWeighted(a.x,b.x);
    MergeMeanWeighted(a.y,b.y);
  }

  lemma AddSingleton(value: real)
    ensures AddOne(Online(0,0.0,0.0),value) == Online(1,value,0.0)
  {
  }

  lemma MergeEmptyLeft(b: Online)
    requires b.count > 0
    ensures MergeOnline(Online(0,0.0,0.0),b) == b
  {
  }

  lemma MergeEmptyRight(a: Online)
    ensures MergeOnline(a,Online(0,0.0,0.0)) == a
  {
  }
}
