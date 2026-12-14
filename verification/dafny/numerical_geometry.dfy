module NumericalGeometry {
  datatype Point = Point(x: int, y: int)

  function Cross(a: Point, b: Point, c: Point): int {
    (b.x-a.x)*(c.y-a.y)-(b.y-a.y)*(c.x-a.x)
  }

  predicate CCW(a: Point, b: Point, c: Point) {
    Cross(a,b,c) > 0
  }

  lemma CrossAntisymmetry(a: Point, b: Point, c: Point)
    ensures Cross(a,c,b) == -Cross(a,b,c)
  {
  }

  function Dist2(a: Point, b: Point): nat {
    var dx := a.x-b.x;
    var dy := a.y-b.y;
    (dx*dx+dy*dy) as nat
  }

  predicate Pair(n: nat, i: nat, j: nat) {
    i < j < n
  }

  ghost predicate ClosestPair(points: seq<Point>, i: nat, j: nat) {
    Pair(|points|,i,j) &&
    forall a: nat,b: nat :: Pair(|points|,a,b) ==> Dist2(points[i],points[j]) <= Dist2(points[a],points[b])
  }

  ghost predicate FarthestPair(points: seq<Point>, i: nat, j: nat) {
    Pair(|points|,i,j) &&
    forall a: nat,b: nat :: Pair(|points|,a,b) ==> Dist2(points[a],points[b]) <= Dist2(points[i],points[j])
  }

  lemma ClosestPairUniqueDistance(points: seq<Point>, i: nat, j: nat, a: nat, b: nat)
    requires ClosestPair(points,i,j)
    requires ClosestPair(points,a,b)
    ensures Dist2(points[i],points[j]) == Dist2(points[a],points[b])
  {
  }

  lemma FarthestPairUniqueDistance(points: seq<Point>, i: nat, j: nat, a: nat, b: nat)
    requires FarthestPair(points,i,j)
    requires FarthestPair(points,a,b)
    ensures Dist2(points[i],points[j]) == Dist2(points[a],points[b])
  {
  }

  function ConvAt(a: seq<int>, b: seq<int>, k: nat): int
    requires k < |a|+|b|-1
  {
    SumConv(a,b,k,0)
  }

  function SumConv(a: seq<int>, b: seq<int>, k: nat, i: nat): int
    requires k < |a|+|b|-1
    requires i <= k+1
    decreases k+1-i
  {
    if i == k+1 then 0 else
      var term := if i < |a| && k >= i && k-i < |b| then a[i]*b[k-i] else 0;
      term+SumConv(a,b,k,i+1)
  }

  function ConvolutionFrom(a: seq<int>, b: seq<int>, k: nat): seq<int>
    requires |a| > 0 && |b| > 0 && k <= |a|+|b|-1
    decreases |a|+|b|-1-k
  {
    if k == |a|+|b|-1 then [] else [ConvAt(a,b,k)]+ConvolutionFrom(a,b,k+1)
  }

  function Convolution(a: seq<int>, b: seq<int>): seq<int>
    requires |a| > 0 && |b| > 0
  {
    ConvolutionFrom(a,b,0)
  }

  lemma ConvolutionLength(a: seq<int>, b: seq<int>)
    requires |a| > 0 && |b| > 0
    ensures |Convolution(a,b)| == |a|+|b|-1
  {
    ConvolutionFromLength(a,b,0);
  }

  lemma ConvolutionFromLength(a: seq<int>, b: seq<int>, k: nat)
    requires |a| > 0 && |b| > 0 && k <= |a|+|b|-1
    ensures |ConvolutionFrom(a,b,k)| == |a|+|b|-1-k
    decreases |a|+|b|-1-k
  {
    if k < |a|+|b|-1 {
      ConvolutionFromLength(a,b,k+1);
    }
  }

  lemma ConvolutionFirst(a: seq<int>, b: seq<int>)
    requires |a| > 0 && |b| > 0
    ensures Convolution(a,b)[0] == a[0]*b[0]
  {
    assert SumConv(a,b,0,1) == 0;
  }

  function Dot(row: seq<int>, x: seq<int>): int
    requires |row| == |x|
  {
    if |x| == 0 then 0 else Dot(row[..|row|-1],x[..|x|-1])+row[|row|-1]*x[|x|-1]
  }

  predicate Solution(a: seq<seq<int>>, x: seq<int>, b: seq<int>) {
    |a| == |b| &&
    forall i :: 0 <= i < |a| ==> |a[i]| == |x| && Dot(a[i],x) == b[i]
  }

  lemma DotZero(row: seq<int>, n: nat)
    requires |row| == n
    ensures Dot(row,seq(n,_ => 0)) == 0
  {
    if n > 0 {
      assert seq(n,_ => 0)[..n-1] == seq(n-1,_ => 0);
      DotZero(row[..n-1],n-1);
    }
  }

  lemma ZeroSolution(a: seq<seq<int>>, n: nat)
    requires forall i :: 0 <= i < |a| ==> |a[i]| == n
    ensures Solution(a,seq(n,_ => 0),seq(|a|,_ => 0))
  {
    var x := seq(n,_ => 0);
    forall i | 0 <= i < |a|
      ensures Dot(a[i],x) == 0
    {
      DotZero(a[i],n);
    }
  }

  datatype Rect = Rect(loX: int, hiX: int, loY: int, hiY: int)

  predicate Inside(p: Point, r: Rect) {
    r.loX <= p.x <= r.hiX && r.loY <= p.y <= r.hiY
  }

  function Left(r: Rect, mid: int): Rect {
    Rect(r.loX,if r.hiX < mid then r.hiX else mid,r.loY,r.hiY)
  }

  function Right(r: Rect, mid: int): Rect {
    Rect(if r.loX > mid+1 then r.loX else mid+1,r.hiX,r.loY,r.hiY)
  }

  lemma VerticalSplitCovers(p: Point, r: Rect, mid: int)
    requires r.loX <= mid < r.hiX
    requires Inside(p,r)
    ensures Inside(p,Left(r,mid)) || Inside(p,Right(r,mid))
  {
  }

  lemma VerticalSplitContained(r: Rect, mid: int)
    requires r.loX <= mid < r.hiX
    ensures forall p :: Inside(p,Left(r,mid)) ==> Inside(p,r)
    ensures forall p :: Inside(p,Right(r,mid)) ==> Inside(p,r)
  {
  }

  function Pow2(n: nat): nat
    ensures Pow2(n) > 0
  {
    if n == 0 then 1 else 2*Pow2(n-1)
  }

  function Spread(x: nat, bits: nat): nat
    decreases bits
  {
    if bits == 0 then 0 else 4*Spread(x/2,bits-1)+(x%2)
  }

  function Gather(z: nat, bits: nat): nat
    decreases bits
  {
    if bits == 0 then 0 else 2*Gather(z/4,bits-1)+(z%2)
  }

  lemma DivMod4(x: nat)
    ensures (4*x)%4 == 0
    ensures (4*x)/4 == x
    ensures (4*x+1)%4 == 1
    ensures (4*x+1)/4 == x
    ensures (4*x+2)%4 == 2
    ensures (4*x+2)/4 == x
    ensures (4*x+3)%4 == 3
    ensures (4*x+3)/4 == x
  {
  }

  lemma GatherSpread(x: nat, bits: nat)
    requires x < Pow2(bits)
    ensures Gather(Spread(x,bits),bits) == x
  {
    if bits > 0 {
      GatherSpread(x/2,bits-1);
      assert x == 2*(x/2)+x%2;
      DivMod4(Spread(x/2,bits-1));
      if x%2 == 0 {
        assert Spread(x,bits) == 4*Spread(x/2,bits-1);
      } else {
        assert Spread(x,bits) == 4*Spread(x/2,bits-1)+1;
      }
    }
  }

  function Interleave(x: nat, y: nat, bits: nat): nat
    decreases bits
  {
    if bits == 0 then 0 else 4*Interleave(x/2,y/2,bits-1)+2*(y%2)+(x%2)
  }

  lemma GatherInterleaveX(x: nat, y: nat, bits: nat)
    requires x < Pow2(bits) && y < Pow2(bits)
    ensures Gather(Interleave(x,y,bits),bits) == x
  {
    if bits > 0 {
      GatherInterleaveX(x/2,y/2,bits-1);
      DivMod4(Interleave(x/2,y/2,bits-1));
      assert x == 2*(x/2)+x%2;
      assert Interleave(x,y,bits)/4 == Interleave(x/2,y/2,bits-1);
      assert Interleave(x,y,bits)%2 == x%2;
    }
  }

  predicate InRange(score: nat, lo: nat, hi: nat) {
    lo <= score < hi
  }

  predicate Covered(score: nat, ranges: seq<(nat,nat)>) {
    exists i :: 0 <= i < |ranges| && InRange(score,ranges[i].0,ranges[i].1)
  }

  lemma TouchingRangesPreserveCoverage(lo: nat, mid: nat, hi: nat, score: nat)
    requires lo <= mid <= hi
    requires InRange(score,lo,mid) || InRange(score,mid,hi)
    ensures Covered(score,[(lo,hi)])
  {
    assert lo <= score < hi;
    assert [(lo,hi)][0] == (lo,hi);
  }
}
