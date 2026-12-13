module GenericGraphs {
  import BasicGraphs

  datatype Maybe<T> = None | Some(value: T)

  predicate UniqueActive(entries: seq<Maybe<string>>) {
    forall i, j :: (0 <= i < |entries| && 0 <= j < |entries| &&
      entries[i].Some? && entries[j].Some? && entries[i].value == entries[j].value) ==> i == j
  }

  function Lookup(entries: seq<Maybe<string>>, value: string): nat
    requires UniqueActive(entries)
    ensures Lookup(entries, value) <= |entries|
    ensures Lookup(entries, value) < |entries| ==> entries[Lookup(entries, value)] == Some(value)
    ensures Lookup(entries, value) == |entries| ==> forall i :: 0 <= i < |entries| ==> entries[i] != Some(value)
  {
    if entries == [] then 0
    else if entries[0] == Some(value) then 0
    else
      var at := Lookup(entries[1..], value);
      if at == |entries| - 1 then |entries| else at + 1
  }

  function AddNode(entries: seq<Maybe<string>>, value: string): (seq<Maybe<string>>, nat, bool)
    requires UniqueActive(entries)
    ensures UniqueActive(AddNode(entries, value).0)
    ensures AddNode(entries, value).2 ==> AddNode(entries, value).1 == |entries| && |AddNode(entries, value).0| == |entries| + 1
    ensures !AddNode(entries, value).2 ==> AddNode(entries, value).0 == entries && AddNode(entries, value).1 < |entries|
    ensures Lookup(entries, value) < |entries| ==> !AddNode(entries, value).2 && AddNode(entries, value).1 == Lookup(entries, value)
  {
    var at := Lookup(entries, value);
    if at < |entries| then (entries, at, false)
    else (entries + [Some(value)], |entries|, true)
  }

  function RemoveNode(entries: seq<Maybe<string>>, at: nat): seq<Maybe<string>>
    requires at < |entries|
    ensures |RemoveNode(entries, at)| == |entries|
    ensures RemoveNode(entries, at)[at] == None
    ensures forall i :: 0 <= i < |entries| && i != at ==> RemoveNode(entries, at)[i] == entries[i]
  {
    entries[..at] + [None] + entries[at+1..]
  }

  lemma RemovedValueDoesNotReuseID(entries: seq<Maybe<string>>, at: nat, value: string, newValue: string)
    requires UniqueActive(entries) && at < |entries|
    requires entries[at] == Some(value)
    requires Lookup(entries, newValue) == |entries|
    ensures var removed := RemoveNode(entries, at);
      var added := AddNode(removed, newValue);
      added.2 && added.1 == |entries| && |added.0| == |entries| + 1 && removed[at] == None
  {
    var removed := RemoveNode(entries, at);
    assert |removed| == |entries|;
    assert removed[at] == None;
    assert Lookup(removed, newValue) == |removed|;
  }

  predicate NoDuplicateEdges(edges: seq<(nat, nat)>) {
    forall i, j :: 0 <= i < j < |edges| ==> edges[i] != edges[j]
  }

  predicate UniqueEndpointPairGraph(n: nat, edges: seq<(nat,nat)>) {
    NoDuplicateEdges(edges) && forall i :: 0 <= i < |edges| ==> edges[i].0 < n && edges[i].1 < n
  }

  datatype NetworkEdge = NetworkEdge(id: nat, source: nat, target: nat, active: bool)

  predicate UniqueNetwork(n: nat, links: seq<NetworkEdge>) {
    (forall i :: 0 <= i < |links| ==> links[i].id == i && links[i].source < n && links[i].target < n)
  }

  function ActiveCount(links: seq<NetworkEdge>): nat {
    if links == [] then 0 else (if links[0].active then 1 else 0) + ActiveCount(links[1..])
  }

  lemma ActiveCountSplit(links: seq<NetworkEdge>, id: nat)
    requires id < |links|
    ensures ActiveCount(links) == ActiveCount(links[..id]) + (if links[id].active then 1 else 0) + ActiveCount(links[id+1..])
  {
    if id > 0 {
      ActiveCountSplit(links[1..], id-1);
      assert links[..id] == [links[0]] + links[1..][..id-1];
      assert links[id+1..] == links[1..][id..];
      assert ActiveCount(links[..id]) == (if links[0].active then 1 else 0) + ActiveCount(links[1..][..id-1]);
    }
  }

  lemma RemoveNetworkEdgePreservesIdentities(n: nat, links: seq<NetworkEdge>, id: nat)
    requires UniqueNetwork(n, links) && id < |links| && links[id].active
    ensures var changed := links[id := links[id].(active := false)];
      UniqueNetwork(n, changed) && ActiveCount(changed) + 1 == ActiveCount(links) &&
      changed[id].source == links[id].source && changed[id].target == links[id].target
  {
    ActiveCountSplit(links, id);
    var changed := links[id := links[id].(active := false)];
    ActiveCountSplit(changed, id);
    assert changed[..id] == links[..id] && changed[id+1..] == links[id+1..];
  }

  datatype Window = Window(start: nat, length: nat, capacity: nat)

  predicate LiveWindow(w: Window) { w.length <= w.capacity }
  predicate Disjoint(a: Window, b: Window) {
    a.start + a.capacity <= b.start || b.start + b.capacity <= a.start
  }

  lemma ArenaWindowsCannotOverwrite(a: Window, b: Window, i: nat, j: nat)
    requires LiveWindow(a) && LiveWindow(b) && Disjoint(a, b)
    requires i < a.length && j < b.length
    ensures a.start + i != b.start + j
  {
    assert a.start + i < a.start + a.capacity;
    assert b.start + j < b.start + b.capacity;
  }

  predicate IndexSound(out: seq<nat>, index: seq<nat>) {
    (|out| <= 16 ==> index == []) &&
    (|out| > 16 ==> (|index| >= 2 * |out| &&
      forall h :: (0 <= h < |index| && index[h] > 0) ==> index[h] <= |out| && out[index[h]-1] < |out|))
  }

  function LinearFind(out: seq<nat>, target: nat): Maybe<nat>
    ensures LinearFind(out, target).Some? ==> LinearFind(out, target).value < |out| && out[LinearFind(out, target).value] == target
    ensures LinearFind(out, target).None? ==> forall i :: 0 <= i < |out| ==> out[i] != target
  {
    if out == [] then None
    else if out[0] == target then Some(0)
    else match LinearFind(out[1..], target) {
      case None => None
      case Some(i) => Some(i+1)
    }
  }

  ghost predicate CycleAt(adj: seq<seq<nat>>, s: nat)
    requires BasicGraphs.Valid(adj) && s < |adj|
  {
    exists p :: BasicGraphs.Walk(adj, p) && |p| > 1 && p[0] == s && p[|p|-1] == s
  }

  function BoundedCycleAt(adj: seq<seq<nat>>, s: nat): bool
    requires BasicGraphs.Valid(adj) && s < |adj|
  {
    exists w :: w in adj[s] && BasicGraphs.BoundedReach(adj, w, |adj|, s)
  }

  lemma BoundedCycleSound(adj: seq<seq<nat>>, s: nat)
    requires BasicGraphs.Valid(adj) && s < |adj|
    ensures BoundedCycleAt(adj, s) ==> CycleAt(adj, s)
  {
    if BoundedCycleAt(adj, s) {
      var w :| w in adj[s] && BasicGraphs.BoundedReach(adj, w, |adj|, s);
      BasicGraphs.BoundedReachSound(adj, w, |adj|, s);
      var p :| BasicGraphs.Walk(adj, p) && p[0] == w && p[|p|-1] == s;
      var cycle := [s] + p;
      assert BasicGraphs.Walk(adj, cycle);
      assert cycle[0] == s && cycle[|cycle|-1] == s && |cycle| > 1;
    }
  }

  ghost predicate ClosurePair(adj: seq<seq<nat>>, s: nat, t: nat, alwaysLoops: bool)
    requires BasicGraphs.Valid(adj) && s < |adj| && t < |adj|
  {
    if s == t && !alwaysLoops then CycleAt(adj, s) else BasicGraphs.Reach(adj, s, t)
  }

  lemma ClosureTransitive(adj: seq<seq<nat>>, s: nat, t: nat, u: nat, alwaysLoops: bool)
    requires BasicGraphs.Valid(adj) && s < |adj| && t < |adj| && u < |adj|
    requires ClosurePair(adj, s, t, alwaysLoops) && ClosurePair(adj, t, u, alwaysLoops)
    ensures ClosurePair(adj, s, u, alwaysLoops)
  {
    if s == u && !alwaysLoops {
      if s == t {
        assert CycleAt(adj, s);
      } else {
        assert BasicGraphs.Reach(adj, s, t) && BasicGraphs.Reach(adj, t, u);
        var q :| BasicGraphs.Walk(adj, q) && q[0] == s && q[|q|-1] == t;
        var p :| BasicGraphs.Walk(adj, p) && p[0] == t && p[|p|-1] == u;
        assert |q| > 1 || |p| > 1;
        assert BasicGraphs.Walk(adj, q + p[1..]);
        assert |q + p[1..]| > 1;
      }
    } else {
      if s == t && !alwaysLoops {
        var p :| BasicGraphs.Walk(adj, p) && |p| > 1 && p[0] == s && p[|p|-1] == s;
        assert BasicGraphs.Reach(adj, s, t);
      }
      if t == u && !alwaysLoops {
        var p :| BasicGraphs.Walk(adj, p) && |p| > 1 && p[0] == t && p[|p|-1] == t;
        assert BasicGraphs.Reach(adj, t, u);
      }
      BasicGraphs.ReachTrans(adj, s, t, u);
    }
  }
}
