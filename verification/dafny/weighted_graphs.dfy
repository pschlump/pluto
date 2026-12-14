module WeightedGraphs {
  datatype WEdge = WEdge(from: nat, to: nat, weight: int)
  datatype MaybeInt = None | Some(value: int)

  predicate ValidEdges(n: nat, edges: seq<WEdge>) {
    forall e :: e in edges ==> e.from < n && e.to < n
  }

  function Min(a: MaybeInt, b: MaybeInt): MaybeInt {
    match a
    case None => b
    case Some(x) => match b
      case None => a
      case Some(y) => if x <= y then a else b
  }

  function RelaxVertex(edges: seq<WEdge>, v: nat, d: seq<MaybeInt>, best: MaybeInt): MaybeInt
    decreases |edges|
  {
    if |edges| == 0 then best else
      var e := edges[0];
      var next := best;
      var next := if e.to == v && e.from < |d| && d[e.from].Some? then Min(best, Some(d[e.from].value + e.weight)) else best;
      RelaxVertex(edges[1..], v, d, next)
  }

  function RelaxFrom(edges: seq<WEdge>, n: nat, d: seq<MaybeInt>, v: nat): seq<MaybeInt>
    requires |d| == n && v <= n
    ensures |RelaxFrom(edges,n,d,v)| == n-v
    decreases n-v
  {
    if v == n then [] else [RelaxVertex(edges,v,d,d[v])] + RelaxFrom(edges,n,d,v+1)
  }

  function Relax(edges: seq<WEdge>, n: nat, d: seq<MaybeInt>): seq<MaybeInt>
    requires |d| == n
    ensures |Relax(edges, n, d)| == n
  {
    RelaxFrom(edges,n,d,0)
  }

  function IterateRelax(edges: seq<WEdge>, n: nat, d: seq<MaybeInt>, fuel: nat): seq<MaybeInt>
    requires |d| == n
    ensures |IterateRelax(edges, n, d, fuel)| == n
    decreases fuel
  {
    if fuel == 0 then d else IterateRelax(edges, n, Relax(edges, n, d), fuel-1)
  }

  function InitialDistance(n: nat, s: nat): seq<MaybeInt>
    requires s < n
    ensures |InitialDistance(n, s)| == n
  {
    seq(n, i requires 0 <= i < n => if i == s then Some(0) else None)
  }

  function AllPairsDistances(n: nat, edges: seq<WEdge>): seq<seq<MaybeInt>>
    requires ValidEdges(n, edges)
    ensures |AllPairsDistances(n, edges)| == n
    ensures forall s :: 0 <= s < n ==> |AllPairsDistances(n, edges)[s]| == n
  {
    seq(n, s requires 0 <= s < n => IterateRelax(edges, n, InitialDistance(n, s), n))
  }

  lemma MinLower(a: MaybeInt, b: MaybeInt, bound: MaybeInt)
    requires bound.Some?
    requires a.Some? ==> bound.value <= a.value
    requires b.Some? ==> bound.value <= b.value
    ensures Min(a,b).Some? ==> bound.value <= Min(a,b).value
  {}

  lemma MinSome(a: MaybeInt, b: MaybeInt)
    ensures Min(a,b).Some? <==> a.Some? || b.Some?
    ensures Min(a,b) == a || Min(a,b) == b
  {}

  lemma RelaxVertexAtMostBest(edges: seq<WEdge>, v: nat, d: seq<MaybeInt>, best: MaybeInt)
    requires best.Some?
    ensures RelaxVertex(edges,v,d,best).Some?
    ensures RelaxVertex(edges,v,d,best).value <= best.value
    decreases |edges|
  {
    if |edges| > 0 {
      var e := edges[0];
      var next := if e.to == v && e.from < |d| && d[e.from].Some? then Min(best, Some(d[e.from].value + e.weight)) else best;
      if e.to == v && e.from < |d| && d[e.from].Some? {
        MinSome(best, Some(d[e.from].value + e.weight));
      }
      RelaxVertexAtMostBest(edges[1..],v,d,next);
    }
  }

  lemma RelaxVertexLower(edges: seq<WEdge>, v: nat, d: seq<MaybeInt>, best: MaybeInt, bound: MaybeInt)
    requires bound.Some?
    requires best.Some? ==> bound.value <= best.value
    requires forall e :: e in edges && e.to == v && e.from < |d| && d[e.from].Some? ==> bound.value <= d[e.from].value + e.weight
    ensures RelaxVertex(edges,v,d,best).Some? ==> bound.value <= RelaxVertex(edges,v,d,best).value
    decreases |edges|
  {
    if |edges| > 0 {
      var e := edges[0];
      var next := best;
      if e.to == v && e.from < |d| {
        match d[e.from]
        case Some(x) => {
          MinLower(best, Some(x+e.weight), bound);
          next := Min(best, Some(x+e.weight));
        }
        case None => {}
      }
      assert next.Some? ==> bound.value <= next.value;
      RelaxVertexLower(edges[1..], v, d, next, bound);
    }
  }

  lemma RelaxVertexSelects(edges: seq<WEdge>, v: nat, d: seq<MaybeInt>, best: MaybeInt, e: WEdge)
    requires e in edges
    requires e.to == v && e.from < |d|
    requires d[e.from].Some?
    ensures RelaxVertex(edges,v,d,best).Some?
    ensures RelaxVertex(edges,v,d,best).value <= d[e.from].value + e.weight
    decreases |edges|
  {
    if edges[0] == e {
      var next := Min(best, Some(d[e.from].value + e.weight));
      MinSome(best, Some(d[e.from].value + e.weight));
      assert next.Some? && next.value <= d[e.from].value + e.weight;
      RelaxVertexAtMostBest(edges[1..], v, d, next);
    } else {
      RelaxVertexSelects(edges[1..], v, d, best, e);
    }
  }

  lemma RelaxFromSelects(n: nat, edges: seq<WEdge>, d: seq<MaybeInt>, v: nat, e: WEdge)
    requires |d| == n && v <= e.to && e.to < n
    requires e in edges && e.from < n && d[e.from].Some?
    ensures RelaxFrom(edges,n,d,v)[e.to-v].Some?
    ensures RelaxFrom(edges,n,d,v)[e.to-v].value <= d[e.from].value + e.weight
    decreases n-v
  {
    if v == e.to {
      RelaxVertexSelects(edges,v,d,d[v],e);
      assert RelaxFrom(edges,n,d,v)[0] == RelaxVertex(edges,v,d,d[v]);
    } else {
      RelaxFromSelects(n,edges,d,v+1,e);
      assert RelaxFrom(edges,n,d,v)[e.to-v] == RelaxFrom(edges,n,d,v+1)[e.to-v-1];
    }
  }

  lemma RelaxSelects(n: nat, edges: seq<WEdge>, d: seq<MaybeInt>, e: WEdge)
    requires |d| == n
    requires e in edges && e.from < n && e.to < n && d[e.from].Some?
    ensures Relax(edges,n,d)[e.to].Some?
    ensures Relax(edges,n,d)[e.to].value <= d[e.from].value + e.weight
  {
    RelaxFromSelects(n,edges,d,0,e);
  }

  predicate UndirectedStep(edges: seq<WEdge>, a: nat, b: nat) {
    exists e :: e in edges && ((e.from == a && e.to == b) || (e.from == b && e.to == a))
  }

  function BoundedUReach(n: nat, edges: seq<WEdge>, s: nat, fuel: nat, t: nat): bool
    decreases fuel
  {
    s == t || (fuel > 0 && exists next :: 0 <= next < n && UndirectedStep(edges,s,next) && BoundedUReach(n,edges,next,fuel-1,t))
  }

  function Pow2(n: nat): nat
    ensures Pow2(n) >= 1
  {
    if n == 0 then 1 else 2 * Pow2(n-1)
  }

  function MaskEdges(edges: seq<WEdge>, mask: nat, bit: nat): seq<WEdge>
    requires bit <= |edges|
    decreases |edges|-bit
  {
    if bit == |edges| then [] else
      if (mask / Pow2(bit)) % 2 == 1 then [edges[bit]] + MaskEdges(edges,mask,bit+1)
      else MaskEdges(edges,mask,bit+1)
  }

  predicate ConnectedMask(n: nat, edges: seq<WEdge>, mask: nat) {
    |MaskEdges(edges,mask,0)| == n-1 &&
    forall s,t :: 0 <= s < n && 0 <= t < n ==> BoundedUReach(n,MaskEdges(edges,mask,0),s,n,t)
  }

  function MaskWeight(edges: seq<WEdge>, mask: nat, bit: nat): int
    requires bit <= |edges|
    decreases |edges|-bit
  {
    if bit == |edges| then 0 else
      (if (mask / Pow2(bit)) % 2 == 1 then edges[bit].weight else 0) + MaskWeight(edges,mask,bit+1)
  }

  function BestConnected(n: nat, edges: seq<WEdge>, remaining: nat, bestMask: nat, bestWeight: MaybeInt): MaybeInt
    decreases remaining
  {
    if remaining == 0 then bestWeight else
      var mask := remaining-1;
      if ConnectedMask(n,edges,mask) then
        var w := MaskWeight(edges,mask,0);
        var next := if bestWeight.None? || w < bestWeight.value then Some(w) else bestWeight;
        var chosen := if bestWeight.None? || w < bestWeight.value then mask else bestMask;
        BestConnected(n,edges,mask,chosen,next)
      else BestConnected(n,edges,mask,bestMask,bestWeight)
  }

  function MinimumSpanningWeight(n: nat, edges: seq<WEdge>): MaybeInt
  {
    BestConnected(n,edges,Pow2(|edges|),0,None)
  }

  lemma BestConnectedUpper(n: nat, edges: seq<WEdge>, remaining: nat, bestMask: nat, bestWeight: MaybeInt)
    requires bestWeight.Some?
    ensures BestConnected(n,edges,remaining,bestMask,bestWeight).Some?
    ensures BestConnected(n,edges,remaining,bestMask,bestWeight).value <= bestWeight.value
    decreases remaining
  {
    if remaining > 0 {
      var mask := remaining-1;
      if ConnectedMask(n,edges,mask) {
        var w := MaskWeight(edges,mask,0);
        var next := if w < bestWeight.value then Some(w) else bestWeight;
        var chosen := if w < bestWeight.value then mask else bestMask;
        BestConnectedUpper(n,edges,mask,chosen,next);
      } else {
        BestConnectedUpper(n,edges,mask,bestMask,bestWeight);
      }
    }
  }

  lemma BestConnectedOptimal(n: nat, edges: seq<WEdge>, remaining: nat, bestMask: nat, bestWeight: MaybeInt, mask: nat)
    requires mask < remaining
    requires ConnectedMask(n,edges,mask)
    ensures BestConnected(n,edges,remaining,bestMask,bestWeight).Some?
    ensures BestConnected(n,edges,remaining,bestMask,bestWeight).value <= MaskWeight(edges,mask,0)
    decreases remaining
  {
    if remaining > 0 {
      var current := remaining-1;
      if ConnectedMask(n,edges,current) {
        var w := MaskWeight(edges,current,0);
        var next := if bestWeight.None? || w < bestWeight.value then Some(w) else bestWeight;
        var chosen := if bestWeight.None? || w < bestWeight.value then current else bestMask;
        if mask == current {
          BestConnectedUpper(n,edges,current,chosen,next);
        } else {
          BestConnectedOptimal(n,edges,current,chosen,next,mask);
        }
      } else {
        BestConnectedOptimal(n,edges,current,bestMask,bestWeight,mask);
      }
    }
  }
}
