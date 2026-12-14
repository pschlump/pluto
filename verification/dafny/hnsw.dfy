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
