module HNSW {
  datatype Candidate = Candidate(node: nat, distance: nat, order: nat)

  predicate Before(a: Candidate, b: Candidate) {
    a.distance < b.distance || (a.distance == b.distance && a.order < b.order)
  }

  lemma BeforeTransitive(a: Candidate, b: Candidate, c: Candidate)
    requires Before(a, b) && Before(b, c)
    ensures Before(a, c)
  {}

  lemma BeforeIrreflexive(a: Candidate)
    ensures !Before(a, a)
  {}

  function DegreeCap(m: nat, level: nat): nat {
    if level == 0 then 2 * m else m
  }

  lemma DegreeCaps(m: nat, level: nat)
    requires m >= 2
    ensures DegreeCap(m, level) >= m
    ensures level > 0 ==> DegreeCap(m, level) == m
    ensures level == 0 ==> DegreeCap(m, level) == 2 * m
  {}

  function Take(candidates: seq<Candidate>, maximum: nat): seq<Candidate>
  {
    if |candidates| <= maximum then candidates else candidates[..maximum]
  }

  lemma BoundedTake(candidates: seq<Candidate>, maximum: nat)
    ensures |Take(candidates, maximum)| <= maximum
    ensures forall candidate :: candidate in Take(candidates, maximum) ==> candidate in candidates
  {
    if |candidates| > maximum {
      assert Take(candidates, maximum) == candidates[..maximum];
    }
  }

  predicate Diversified(selected: seq<Candidate>, between: (nat, nat) -> nat)
    requires forall a, b :: between(a, b) == between(b, a)
  {
    forall i, j :: 0 <= i < j < |selected| ==>
      between(selected[i].node, selected[j].node) >= selected[j].distance
  }

  lemma AcceptPreservesDiversified(selected: seq<Candidate>, candidate: Candidate, between: (nat, nat) -> nat)
    requires forall a, b :: between(a, b) == between(b, a)
    requires Diversified(selected, between)
    requires forall existing :: existing in selected ==> between(existing.node, candidate.node) >= candidate.distance
    ensures Diversified(selected + [candidate], between)
  {
    forall i, j | 0 <= i < j < |selected + [candidate]|
      ensures between((selected + [candidate])[i].node, (selected + [candidate])[j].node) >= (selected + [candidate])[j].distance
    {
      if j == |selected| {
        assert (selected + [candidate])[i] in selected;
      }
    }
  }

  predicate GreedyProgress(current: Candidate, next: Candidate) {
    next.distance < current.distance ||
    (next.distance == current.distance && next.node < current.node)
  }

  lemma GreedyStrictlyDecreases(current: Candidate, next: Candidate)
    requires GreedyProgress(current, next)
    requires next.node != current.node
    ensures next.distance < current.distance || (next.distance == current.distance && next.node < current.node)
    ensures next.node != current.node
  {}

  function ContainsNode(visited: seq<nat>, node: nat): bool {
    node in visited
  }

  lemma MarkVisited(visited: seq<nat>, node: nat)
    ensures ContainsNode(visited + [node], node)
    ensures forall previous :: previous in visited ==> previous in visited + [node]
  {}

  datatype GraphNode = GraphNode(id: nat, deleted: bool, level: nat, links: seq<seq<nat>>)

  function LiveCount(nodes: seq<GraphNode>): nat {
    if |nodes| == 0 then 0 else (if nodes[0].deleted then 0 else 1) + LiveCount(nodes[1..])
  }

  function DeleteNode(nodes: seq<GraphNode>, position: nat): seq<GraphNode>
    requires position < |nodes|
  {
    nodes[position := nodes[position].(deleted := true)]
  }

  lemma DeletePreservesOtherLiveness(nodes: seq<GraphNode>, position: nat)
    requires position < |nodes|
    ensures !nodes[position].deleted ==> LiveCount(DeleteNode(nodes, position)) + 1 == LiveCount(nodes)
    ensures nodes[position].deleted ==> LiveCount(DeleteNode(nodes, position)) == LiveCount(nodes)
  {
    if position == 0 {
      assert DeleteNode(nodes, position)[1..] == nodes[1..];
    } else {
      DeletePreservesOtherLiveness(nodes[1..], position - 1);
      assert DeleteNode(nodes, position)[1..] == DeleteNode(nodes[1..], position - 1);
    }
  }

  predicate ValidLiveLinks(nodes: seq<GraphNode>, position: nat, m: nat)
    requires position < |nodes|
  {
    !nodes[position].deleted && |nodes[position].links| == nodes[position].level + 1 &&
    forall level, target :: 0 <= level < |nodes[position].links| && target in nodes[position].links[level] ==>
      target < |nodes| && target != position && !nodes[target].deleted &&
      nodes[target].level >= level && |nodes[position].links[level]| <= DegreeCap(m, level)
  }

  predicate WellFormedLevels(nodes: seq<GraphNode>) {
    forall position :: 0 <= position < |nodes| && !nodes[position].deleted ==>
      |nodes[position].links| == nodes[position].level + 1
  }

  lemma RestoredLinkIsSearchable(nodes: seq<GraphNode>, position: nat, level: nat, target: nat, m: nat)
    requires position < |nodes|
    requires ValidLiveLinks(nodes, position, m)
    requires WellFormedLevels(nodes)
    requires level < |nodes[position].links| && target in nodes[position].links[level]
    ensures target < |nodes| && !nodes[target].deleted && level < |nodes[target].links|
  {}

  function EntryAfterAdd(liveBefore: nat, previous: int, position: nat): int {
    if liveBefore == 0 then position else previous
  }

  lemma RestartUsesNewEntry(liveBefore: nat, previous: int, position: nat)
    ensures liveBefore == 0 ==> EntryAfterAdd(liveBefore, previous, position) == position
    ensures liveBefore > 0 ==> EntryAfterAdd(liveBefore, previous, position) == previous
  {}

  function NextGeneration(generation: bv32): bv32 {
    if generation == 0xffff_ffff then 1 else generation + 1
  }

  lemma GenerationIsNonzero(generation: bv32)
    ensures NextGeneration(generation) != 0
  {}

  function AddedTotal(used: nat, cost: nat, limit: nat): nat
    requires limit == 0 || used <= limit
  {
    if limit > 0 && cost > limit - used then used else used + cost
  }

  lemma MemoryRejectionIsAtomic(used: nat, cost: nat, limit: nat)
    requires limit == 0 || used <= limit
    ensures limit > 0 && cost > limit - used ==> AddedTotal(used, cost, limit) == used
    ensures limit == 0 || cost <= limit - used ==> AddedTotal(used, cost, limit) == used + cost
  {}

  predicate ValidProductCode(code: seq<nat>, clusters: seq<nat>) {
    |code| == |clusters| && forall part :: 0 <= part < |code| ==> code[part] < clusters[part]
  }

  lemma ProductCodeDecodes(code: seq<nat>, clusters: seq<nat>, part: nat)
    requires ValidProductCode(code, clusters)
    requires part < |code|
    ensures code[part] < clusters[part]
  {}

  method CheckModel() {
    var a := Candidate(2, 1, 2);
    var b := Candidate(1, 1, 1);
    var c := Candidate(0, 0, 0);
    BeforeTransitive(c, b, a);
    BeforeIrreflexive(a);
    DegreeCaps(16, 0);
    BoundedTake([a, b, c], 2);
    assert DegreeCap(16, 0) == 32;
    assert DegreeCap(16, 3) == 16;
    GreedyStrictlyDecreases(b, c);
    MarkVisited([2], 1);
  }
}
