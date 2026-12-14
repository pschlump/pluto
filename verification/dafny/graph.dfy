module BasicGraphs {
  predicate Valid(adj: seq<seq<nat>>) {
    forall v :: 0 <= v < |adj| ==>
      forall w :: w in adj[v] ==> w < |adj|
  }

  predicate Walk(adj: seq<seq<nat>>, p: seq<nat>) {
    |p| > 0 &&
    (forall v :: v in p ==> v < |adj|) &&
    (forall i {:trigger p[i]} :: 0 <= i < |p| - 1 ==>
      p[i] < |adj| && p[i + 1] < |adj| && p[i + 1] in adj[p[i]])
  }

  lemma WalkTail(adj: seq<seq<nat>>, p: seq<nat>)
    requires Walk(adj, p) && |p| > 1
    ensures Walk(adj, p[1..])
  {
    var q := p[1..];
    assert forall v :: v in q ==> v in p;
    assert forall i {:trigger q[i]} :: 0 <= i < |q| - 1 ==> q[i] == p[i + 1] && q[i + 1] == p[i + 2];
  }

  ghost predicate Reach(adj: seq<seq<nat>>, s: nat, t: nat) {
    exists p :: Walk(adj, p) && p[0] == s && p[|p| - 1] == t
  }

  lemma ReachRefl(adj: seq<seq<nat>>, v: nat)
    requires v < |adj|
    ensures Reach(adj, v, v)
  {
    assert Walk(adj, [v]);
  }

  lemma ReachStep(adj: seq<seq<nat>>, v: nat, w: nat)
    requires Valid(adj) && v < |adj| && w in adj[v]
    ensures Reach(adj, v, w)
  {
    assert Walk(adj, [v, w]);
  }

  lemma ReachTrans(adj: seq<seq<nat>>, a: nat, b: nat, c: nat)
    requires Reach(adj, a, b) && Reach(adj, b, c)
    ensures Reach(adj, a, c)
  {
    var p :| Walk(adj, p) && p[0] == a && p[|p| - 1] == b;
    var q :| Walk(adj, q) && q[0] == b && q[|q| - 1] == c;
    var r := p + q[1..];
    assert forall v :: v in r ==> v in p || v in q[1..];
    assert forall v :: v in q[1..] ==> v in q;
    assert forall v :: v in r ==> v < |adj|;
    assert forall i {:trigger r[i]} :: 0 <= i < |r| - 1 ==>
      r[i] < |adj| && r[i + 1] < |adj| && r[i + 1] in adj[r[i]];
    assert Walk(adj, r);
    assert r[0] == a && r[|r| - 1] == c;
  }

  predicate Undirected(adj: seq<seq<nat>>) {
    forall v, w :: 0 <= v < |adj| && w < |adj| && w in adj[v] ==> v in adj[w]
  }

  lemma UndirectedReachSymmetric(adj: seq<seq<nat>>, s: nat, t: nat)
    requires Valid(adj) && Undirected(adj) && Reach(adj, s, t)
    ensures Reach(adj, t, s)
  {
    var p: seq<nat> :| Walk(adj, p) && p[0] == s && p[|p| - 1] == t;
    var r := Reverse(p);
    ReverseWalk(adj, p, r);
    ReverseEnds(p);
    assert Walk(adj, r);
    assert r[0] == t && r[|r| - 1] == s;
  }

  function Reverse<T>(s: seq<T>): seq<T> {
    if s == [] then [] else Reverse(s[1..]) + [s[0]]
  }

  lemma ReverseEnds<T>(p: seq<T>)
    requires |p| > 0
    ensures |Reverse(p)| == |p|
    ensures Reverse(p)[0] == p[|p| - 1] && Reverse(p)[|p| - 1] == p[0]
    decreases p
  {
    if |p| > 1 {
      ReverseEnds(p[1..]);
    }
  }

  lemma ReverseMembership<T>(p: seq<T>, x: T)
    ensures x in Reverse(p) <==> x in p
    decreases p
  {
    if |p| > 0 {
      ReverseMembership(p[1..], x);
    }
  }

  lemma ReverseWalk(adj: seq<seq<nat>>, p: seq<nat>, r: seq<nat>)
    requires Valid(adj) && Undirected(adj) && Walk(adj, p) && r == Reverse(p)
    ensures Walk(adj, r)
    decreases p
  {
    if |p| == 1 {
      assert r == p;
    } else {
      var tail := p[1..];
      var rr := Reverse(tail);
      WalkTail(adj, p);
      ReverseWalk(adj, tail, rr);
      ReverseEnds(tail);
      assert r == rr + [p[0]];
      assert p[0] < |adj| && p[1] < |adj|;
      assert p[1] in adj[p[0]];
      assert p[0] in adj[p[1]];
      forall v | v in rr
        ensures v in tail
      {
        ReverseMembership(tail, v);
      }
      assert forall v :: v in rr ==> v in tail;
      assert forall v :: v in r ==> v < |adj|;
      assert forall i :: 0 <= i < |rr| - 1 ==> rr[i + 1] in adj[rr[i]];
      assert Walk(adj, r);
    }
  }

  function BoundedReach(adj: seq<seq<nat>>, s: nat, fuel: nat, t: nat): bool
    requires Valid(adj) && s < |adj|
    decreases fuel
  {
    s == t || (fuel > 0 && exists w :: w in adj[s] && BoundedReach(adj, w, fuel - 1, t))
  }

  lemma BoundedReachSound(adj: seq<seq<nat>>, s: nat, fuel: nat, t: nat)
    requires Valid(adj) && s < |adj| && t < |adj|
    requires BoundedReach(adj, s, fuel, t)
    ensures exists p :: Walk(adj, p) && p[0] == s && p[|p| - 1] == t && |p| - 1 <= fuel
    decreases fuel
  {
    if s == t {
      assert Walk(adj, [s]);
    } else {
      assert fuel > 0;
      var w :| w in adj[s] && BoundedReach(adj, w, fuel - 1, t);
      BoundedReachSound(adj, w, fuel - 1, t);
      var p :| Walk(adj, p) && p[0] == w && p[|p| - 1] == t && |p| - 1 <= fuel - 1;
      var q := [s] + p;
      assert Walk(adj, q);
      assert q[0] == s && q[|q| - 1] == t && |q| - 1 <= fuel;
    }
  }

  lemma WalkBounded(adj: seq<seq<nat>>, p: seq<nat>, fuel: nat)
    requires Valid(adj) && Walk(adj, p) && |p| - 1 <= fuel
    requires p[0] < |adj| && p[|p| - 1] < |adj|
    ensures BoundedReach(adj, p[0], fuel, p[|p| - 1])
    decreases fuel
  {
    assert p[0] in p && p[|p| - 1] in p;
    if p[0] == p[|p| - 1] {
    } else if |p| == 1 {
      assert false;
    } else {
      assert fuel > 0;
      var q := p[1..];
      WalkTail(adj, p);
      WalkBounded(adj, q, fuel - 1);
      assert p[0] < |adj| && q[0] < |adj|;
      assert q[0] in adj[p[0]];
    }
  }

  predicate LeastDistance(adj: seq<seq<nat>>, s: nat, d: nat, t: nat)
    requires Valid(adj) && s < |adj| && t < |adj|
  {
    BoundedReach(adj, s, d, t) &&
    forall k :: 0 <= k < d ==> !BoundedReach(adj, s, k, t)
  }

  lemma LeastDistanceUnique(adj: seq<seq<nat>>, s: nat, a: nat, b: nat, t: nat)
    requires Valid(adj) && s < |adj| && t < |adj|
    requires LeastDistance(adj, s, a, t) && LeastDistance(adj, s, b, t)
    ensures a == b
  {
    if a < b {
      assert !BoundedReach(adj, s, a, t);
      assert false;
    }
    if b < a {
      assert !BoundedReach(adj, s, b, t);
      assert false;
    }
  }

  lemma LeastDistanceOptimal(adj: seq<seq<nat>>, s: nat, d: nat, t: nat, p: seq<nat>)
    requires Valid(adj) && s < |adj| && t < |adj| && LeastDistance(adj, s, d, t)
    requires Walk(adj, p) && p[0] == s && p[|p| - 1] == t
    ensures d <= |p| - 1
  {
    if |p| - 1 < d {
      assert p[0] in p && p[|p| - 1] in p;
      WalkBounded(adj, p, |p| - 1);
      assert false;
    }
  }

  ghost predicate Strong(adj: seq<seq<nat>>, v: nat, w: nat) {
    Reach(adj, v, w) && Reach(adj, w, v)
  }

  lemma StrongRefl(adj: seq<seq<nat>>, v: nat)
    requires v < |adj|
    ensures Strong(adj, v, v)
  { ReachRefl(adj, v); }

  lemma StrongTrans(adj: seq<seq<nat>>, a: nat, b: nat, c: nat)
    requires Strong(adj, a, b) && Strong(adj, b, c)
    ensures Strong(adj, a, c)
  {
    ReachTrans(adj, a, b, c);
    ReachTrans(adj, c, b, a);
  }

  predicate Topological(adj: seq<seq<nat>>, order: seq<nat>, pos: seq<int>) {
    |order| == |adj| && |pos| == |adj| &&
    (forall i :: 0 <= i < |order| ==> order[i] < |adj| && pos[order[i]] == i) &&
    (forall v :: 0 <= v < |adj| ==> 0 <= pos[v] < |adj| && order[pos[v]] == v) &&
    (forall v, w :: 0 <= v < |adj| && w < |adj| && w in adj[v] ==> pos[v] < pos[w])
  }

  lemma TopologicalWalkIncreases(adj: seq<seq<nat>>, order: seq<nat>, pos: seq<int>, p: seq<nat>)
    requires Valid(adj) && Topological(adj, order, pos) && Walk(adj, p)
    requires |p| > 1 && p[0] < |adj| && p[|p| - 1] < |adj|
    ensures pos[p[0]] < pos[p[|p| - 1]]
    decreases p
  {
    assert p[0] in p && p[|p| - 1] in p;
    if |p| == 2 {
      assert p[0] < |adj| && p[1] < |adj|;
    } else {
      WalkTail(adj, p);
      TopologicalWalkIncreases(adj, order, pos, p[1..]);
      assert p[0] < |adj| && p[1] < |adj|;
      assert pos[p[0]] < pos[p[1]];
    }
  }

  lemma TopologicalExcludesCycle(adj: seq<seq<nat>>, order: seq<nat>, pos: seq<int>, p: seq<nat>)
    requires Valid(adj) && Topological(adj, order, pos) && Walk(adj, p)
    requires |p| > 1 && p[0] == p[|p| - 1]
    ensures false
  {
    assert p[0] in p && p[|p| - 1] in p;
    TopologicalWalkIncreases(adj, order, pos, p);
  }

  predicate ProperColoring(adj: seq<seq<nat>>, color: seq<bool>) {
    |color| == |adj| &&
    forall v, w :: 0 <= v < |adj| && w < |adj| && w in adj[v] ==> color[v] != color[w]
  }

  lemma WalkColor(adj: seq<seq<nat>>, color: seq<bool>, p: seq<nat>)
    requires Valid(adj) && ProperColoring(adj, color) && Walk(adj, p)
    requires p[0] < |adj| && p[|p| - 1] < |adj|
    ensures (|p| % 2 == 1 ==> color[p[0]] == color[p[|p| - 1]]) &&
            (|p| % 2 == 0 ==> color[p[0]] != color[p[|p| - 1]])
    decreases p
  {
    assert p[0] in p && p[|p| - 1] in p;
    if |p| == 1 {
    } else {
      var q := p[1..];
      WalkTail(adj, p);
      WalkColor(adj, color, q);
      assert p[0] < |adj| && p[1] < |adj|;
      assert color[p[0]] != color[p[1]];
    }
  }

  lemma OddCycleNotTwoColorable(adj: seq<seq<nat>>, color: seq<bool>, p: seq<nat>)
    requires Valid(adj) && ProperColoring(adj, color) && Walk(adj, p)
    requires |p| > 1 && p[0] == p[|p| - 1] && (|p| - 1) % 2 == 1
    ensures false
  {
    assert p[0] in p && p[|p| - 1] in p;
    WalkColor(adj, color, p);
  }
}
