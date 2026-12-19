include "graph.dfy"

module GraphRelations {
  import BasicGraphs

  datatype Edge = Edge(u: nat, v: nat)

  predicate ValidEdges(n: nat, edges: seq<Edge>) {
    forall i :: 0 <= i < |edges| ==> edges[i].u < n && edges[i].v < n
  }

  predicate WalkExcept(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int,
                       path: seq<nat>, used: seq<nat>) {
    |path| > 0 && |used| == |path| - 1 &&
    (forall v :: v in path ==> v < n && v != skipVertex) &&
    (forall i :: 0 <= i < |used| ==>
      0 <= used[i] < |edges| && used[i] != skipEdge &&
      ((edges[used[i]].u == path[i] && edges[used[i]].v == path[i+1]) ||
       (edges[used[i]].v == path[i] && edges[used[i]].u == path[i+1])))
  }

  ghost predicate ReachExcept(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int,
                              s: nat, t: nat) {
    exists path, used :: WalkExcept(n, edges, skipVertex, skipEdge, path, used) &&
      path[0] == s && path[|path|-1] == t
  }

  lemma ReachExceptRefl(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int, v: nat)
    requires v < n && v != skipVertex
    ensures ReachExcept(n, edges, skipVertex, skipEdge, v, v)
  {
    assert WalkExcept(n, edges, skipVertex, skipEdge, [v], []);
  }

  lemma ReachExceptStep(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int,
                        id: nat, s: nat, t: nat)
    requires ValidEdges(n, edges) && id < |edges| && id != skipEdge
    requires s < n && t < n && s != skipVertex && t != skipVertex
    requires (edges[id].u == s && edges[id].v == t) ||
             (edges[id].v == s && edges[id].u == t)
    ensures ReachExcept(n, edges, skipVertex, skipEdge, s, t)
  {
    assert WalkExcept(n, edges, skipVertex, skipEdge, [s,t], [id]);
  }

  lemma ReachExceptTrans(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int,
                         a: nat, b: nat, c: nat)
    requires ReachExcept(n, edges, skipVertex, skipEdge, a, b)
    requires ReachExcept(n, edges, skipVertex, skipEdge, b, c)
    ensures ReachExcept(n, edges, skipVertex, skipEdge, a, c)
  {
    var p, pu :| WalkExcept(n, edges, skipVertex, skipEdge, p, pu) &&
      p[0] == a && p[|p|-1] == b;
    var q, qu :| WalkExcept(n, edges, skipVertex, skipEdge, q, qu) &&
      q[0] == b && q[|q|-1] == c;
    var r := p + q[1..];
    var ru := pu + qu;
    assert |r| > 0 && |ru| == |r|-1;
    assert forall v :: v in r ==> v in p || v in q[1..];
    assert forall v :: v in q[1..] ==> v in q;
    assert forall i {:trigger ru[i]} :: 0 <= i < |pu| ==> r[i] == p[i] && r[i+1] == p[i+1] && ru[i] == pu[i];
    assert forall i {:trigger ru[i]} :: |pu| <= i < |ru| ==> r[i] == q[i-|pu|] && r[i+1] == q[i+1-|pu|] && ru[i] == qu[i-|pu|];
    assert WalkExcept(n, edges, skipVertex, skipEdge, r, ru);
  }

  lemma ReverseIndex<T>(s: seq<T>, i: nat)
    requires i < |s|
    ensures |BasicGraphs.Reverse(s)| == |s|
    ensures BasicGraphs.Reverse(s)[i] == s[|s|-1-i]
    decreases s
  {
    if |s| == 1 {
    } else {
      var tail := s[1..];
      BasicGraphs.ReverseEnds(tail);
      assert BasicGraphs.Reverse(s) == BasicGraphs.Reverse(tail) + [s[0]];
      if i < |tail| {
        ReverseIndex(tail, i);
      } else {
        assert i == |tail|;
        assert BasicGraphs.Reverse(s) == BasicGraphs.Reverse(tail) + [s[0]];
      }
    }
  }

  lemma ReachExceptSymmetric(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int,
                             s: nat, t: nat)
    requires ReachExcept(n, edges, skipVertex, skipEdge, s, t)
    ensures ReachExcept(n, edges, skipVertex, skipEdge, t, s)
  {
    var p: seq<nat>, used: seq<nat> :| WalkExcept(n, edges, skipVertex, skipEdge, p, used) &&
      p[0] == s && p[|p|-1] == t;
    if |p| == 1 {
      assert s == t && t in p;
      assert t < n && t != skipVertex;
      ReachExceptRefl(n, edges, skipVertex, skipEdge, t);
    } else {
      var rp := BasicGraphs.Reverse(p);
      var ru := BasicGraphs.Reverse(used);
      BasicGraphs.ReverseEnds(p);
      BasicGraphs.ReverseEnds(used);
      BasicGraphs.ReverseMembership(p, s);
      assert |rp| == |p| && |ru| == |used|;
      assert forall v :: v in rp ==> v in p by {
        forall v | v in rp { BasicGraphs.ReverseMembership(p, v); }
      }
      forall i {:trigger ru[i]} | 0 <= i < |ru|
        ensures ru[i] == used[|used|-1-i] && rp[i] == p[|p|-1-i] && rp[i+1] == p[|p|-2-i]
      {
        assert |used| == |p|-1;
        assert i < |p| && i+1 < |p|;
        ReverseIndex(used, i);
        ReverseIndex(p, i);
        ReverseIndex(p, i+1);
      }
      assert WalkExcept(n, edges, skipVertex, skipEdge, rp, ru);
    }
  }

  ghost predicate ComponentRoot(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int, v: nat) {
    v < n && v != skipVertex &&
    (forall w :: 0 <= w < n && w != skipVertex && ReachExcept(n, edges, skipVertex, skipEdge, w, v) ==> v <= w)
  }

  ghost function ComponentCount(n: nat, edges: seq<Edge>, skipVertex: int, skipEdge: int): nat {
    |set v {:trigger ComponentRoot(n, edges, skipVertex, skipEdge, v)} |
      0 <= v < n && v != skipVertex && ComponentRoot(n, edges, skipVertex, skipEdge, v)|
  }

  ghost predicate NaiveArticulation(n: nat, edges: seq<Edge>, v: nat) {
    v < n && ComponentCount(n, edges, v, -1) > ComponentCount(n, edges, -1, -1)
  }

  ghost predicate NaiveBridge(n: nat, edges: seq<Edge>, id: nat) {
    id < |edges| && ComponentCount(n, edges, -1, id) > ComponentCount(n, edges, -1, -1)
  }

  lemma RemovedVertexStillConnected(n: nat, edges: seq<Edge>, v: nat, s: nat, t: nat)
    requires ReachExcept(n, edges, v, -1, s, t)
    ensures ReachExcept(n, edges, -1, -1, s, t)
  {
    var p, used :| WalkExcept(n, edges, v, -1, p, used) && p[0] == s && p[|p|-1] == t;
    assert WalkExcept(n, edges, -1, -1, p, used);
  }

  lemma RemovedEdgeStillConnected(n: nat, edges: seq<Edge>, id: nat, s: nat, t: nat)
    requires ReachExcept(n, edges, -1, id, s, t)
    ensures ReachExcept(n, edges, -1, -1, s, t)
  {
    var p, used :| WalkExcept(n, edges, -1, id, p, used) && p[0] == s && p[|p|-1] == t;
    assert WalkExcept(n, edges, -1, -1, p, used);
  }

  ghost predicate SameCycleClass(n: nat, edges: seq<Edge>, a: nat, b: nat) {
    a < |edges| && b < |edges| && edges[a].u != edges[a].v && edges[b].u != edges[b].v &&
    (a == b ||
     (exists p, used :: |p| >= 3 && |used| == |p| && p[0] == p[|p|-1] &&
       WalkExcept(n, edges, -1, -1, p, used) && a in used && b in used))
  }

  ghost predicate ComponentIsCycleClosed(n: nat, edges: seq<Edge>, component: seq<nat>)
    requires ValidEdges(n, edges)
  {
    (forall id :: id in component ==> id < |edges| && edges[id].u != edges[id].v) &&
    (forall a,b :: a in component && b in component ==> SameCycleClass(n, edges, a, b)) &&
    (forall a,b :: 0 <= a < |edges| && 0 <= b < |edges| && b in component && SameCycleClass(n, edges, a, b) ==> a in component)
  }

  predicate ValidOrder(n: nat, order: seq<nat>) {
    |order| == n &&
    (forall i :: 0 <= i < n ==> order[i] < n) &&
    (forall i,j :: 0 <= i < j < n ==> order[i] != order[j])
  }

  function NeighborColors(n: nat, edges: seq<Edge>, colored: set<nat>, color: seq<int>, v: nat): set<int>
    requires |color| == n && v < n
  {
    set i {:trigger edges[i]} | 0 <= i < |edges| &&
      ((edges[i].u == v && edges[i].v < n && edges[i].v in colored) ||
       (edges[i].v == v && edges[i].u < n && edges[i].u in colored)) ::
      if edges[i].u == v then color[edges[i].v] else color[edges[i].u]
  }

  predicate LeastAvailable(used: set<int>, c: nat) {
    c !in used && forall k :: 0 <= k < c ==> k in used
  }

  function LeastColor(used: set<int>, c: nat, bound: nat): nat
    requires c <= bound
    requires forall k :: 0 <= k < c ==> k in used
    ensures c <= LeastColor(used, c, bound) <= bound
    decreases bound-c
  {
    if c == bound || c !in used then c else LeastColor(used, c+1, bound)
  }

  lemma LeastColorCorrect(used: set<int>, c: nat, bound: nat)
    requires c <= bound && bound !in used
    requires forall k :: 0 <= k < c ==> k in used
    ensures LeastAvailable(used, LeastColor(used, c, bound))
    decreases bound-c
  {
    if c < bound && c in used { LeastColorCorrect(used, c+1, bound); }
  }

  function Greedy(n: nat, edges: seq<Edge>, order: seq<nat>, at: nat, color: seq<int>): seq<int>
    requires |color| == n && at <= |order|
    requires forall i :: 0 <= i < |order| ==> order[i] < n
    decreases |order|-at
  {
    if at == |order| then color
    else
      var v := order[at];
      var c := LeastColor(NeighborColors(n, edges, set i | 0 <= i < at :: order[i], color, v), 0, n);
      Greedy(n, edges, order, at+1, color[v := c])
  }

  predicate PartialProper(n: nat, edges: seq<Edge>, order: seq<nat>, colored: set<nat>, limit: nat, color: seq<int>) {
    |color| == n &&
    (forall v :: 0 <= v < n ==> color[v] >= 0 && (v in colored ==> color[v] < limit)) &&
    (forall i :: 0 <= i < |edges| ==>
      (edges[i].u < n && edges[i].v < n && edges[i].u != edges[i].v &&
       edges[i].u in colored && edges[i].v in colored) ==> color[edges[i].u] != color[edges[i].v])
  }

  lemma GreedyProper(n: nat, edges: seq<Edge>, order: seq<nat>, at: nat, color: seq<int>)
    requires ValidEdges(n, edges) && ValidOrder(n, order) && at <= |order|
    requires |color| == n && PartialProper(n, edges, order, set i | 0 <= i < at :: order[i], at, color)
    ensures PartialProper(n, edges, order, set i | 0 <= i < |order| :: order[i], |order|,
                          Greedy(n, edges, order, at, color))
    decreases |order|-at
  {
    if at < |order| {
      var v := order[at];
      var colored := set i | 0 <= i < at :: order[i];
      var used := NeighborColors(n, edges, colored, color, v);
      assert forall x :: x in used ==> 0 <= x < at;
      LeastColorCorrect(used, 0, n);
      var c := LeastColor(used, 0, n);
      var next := color[v := c];
      assert c <= at by {
        if c > at {
          assert at in used;
          assert false;
        }
      }
      assert c < n;
      assert (set i | 0 <= i < at+1 :: order[i]) == colored + {v};
      assert forall i :: 0 <= i < |edges| && edges[i].u == v && edges[i].v in colored ==> color[edges[i].v] != c;
      assert forall i :: 0 <= i < |edges| && edges[i].v == v && edges[i].u in colored ==> color[edges[i].u] != c;
      assert PartialProper(n, edges, order, set i | 0 <= i < at+1 :: order[i], at+1, next);
      GreedyProper(n, edges, order, at+1, next);
    }
  }

  predicate ConsecutiveColors(color: seq<int>) {
    (forall c :: c in color ==> c >= 0) &&
    (forall c :: c in color && c > 0 ==> c-1 in color)
  }

}
