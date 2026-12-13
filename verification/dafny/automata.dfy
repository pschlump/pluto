module Automata {
  datatype NState = NState(trans: seq<(seq<int>, nat)>, accept: int)
  datatype DState = DState(trans: seq<int>, accept: int)

  predicate ValidNFA(states: seq<NState>) {
    forall s :: s in states ==>
      (forall t :: t in s.trans ==> (t.1 < |states| &&
        (forall b :: b in t.0 ==> 0 <= b <= 256)))
  }

  predicate EquivalentSymbols(a: int, b: int, sets: seq<seq<int>>) {
    forall s :: s in sets ==> ((a in s) <==> (b in s))
  }

  function Move(states: seq<NState>, current: set<nat>, sym: int): set<nat>
    requires ValidNFA(states)
    requires forall id :: id in current ==> id < |states|
  {
    set nid, t | nid in current && t in states[nid].trans && sym in t.0 :: t.1
  }

  lemma ClassMoveEquivalent(states: seq<NState>, current: set<nat>, a: int, b: int)
    requires ValidNFA(states)
    requires forall id :: id in current ==> id < |states|
    requires forall id :: id in current ==> forall t :: t in states[id].trans ==>
      EquivalentSymbols(a, b, [t.0])
    ensures Move(states, current, a) == Move(states, current, b)
  {
    forall nid, t | nid in current && t in states[nid].trans
      ensures (a in t.0) <==> (b in t.0)
    {
      assert EquivalentSymbols(a, b, [t.0]);
      assert t.0 in [t.0];
    }
  }

  predicate LeastAccept(states: seq<NState>, current: set<nat>, a: int)
    requires forall id :: id in current ==> id < |states|
  {
    a >= 0 && (exists id :: id in current && states[id].accept == a) &&
    (forall id :: id in current && states[id].accept >= 0 ==> a <= states[id].accept)
  }

  lemma LeastAcceptUnique(states: seq<NState>, current: set<nat>, a: int, b: int)
    requires forall id :: id in current ==> id < |states|
    requires LeastAccept(states, current, a)
    requires LeastAccept(states, current, b)
    ensures a == b
  {
    var aid :| aid in current && states[aid].accept == a;
    var bid :| bid in current && states[bid].accept == b;
    assert a <= b && b <= a;
  }

  predicate ValidDFA(states: seq<DState>, classes: nat) {
    forall i :: 0 <= i < |states| ==> (|states[i].trans| == classes &&
      (forall c :: 0 <= c < classes ==> -1 <= states[i].trans[c] < |states|))
  }

  function Step(states: seq<DState>, state: int, c: nat): int
    requires 0 <= state < |states|
    requires c < |states[state].trans|
  {
    states[state].trans[c]
  }

  function Run(states: seq<DState>, state: int, input: seq<nat>, classes: nat): int
    requires ValidDFA(states, classes)
    requires -1 <= state < |states|
    requires forall c :: c in input ==> c < classes
    decreases input
    ensures -1 <= Run(states, state, input, classes) < |states|
  {
    if state < 0 then -1
    else if |input| == 0 then state
    else
      assert |states[state].trans| == classes;
      assert input[0] in input;
      assert forall c :: c in input[1..] ==> c in input;
      assert input[0] < classes;
      assert forall c :: c in input[1..] ==> c < classes;
      var next := Step(states, state, input[0]);
      assert -1 <= next < |states|;
      Run(states, next, input[1..], classes)
  }

  function RunAccept(states: seq<DState>, state: int, input: seq<nat>, classes: nat): int
    requires ValidDFA(states, classes)
    requires -1 <= state < |states|
    requires forall c :: c in input ==> c < classes
  {
    var end := Run(states, state, input, classes);
    if end < 0 then -1 else states[end].accept
  }

  function BlockTarget(blocks: seq<nat>, target: int): int
    requires -1 <= target < |blocks|
  {
    if target < 0 then -1 else blocks[target]
  }

  ghost predicate QuotientCompatible(states: seq<DState>, blocks: seq<nat>, classes: nat)
    requires ValidDFA(states, classes)
    requires |blocks| == |states|
  {
    forall i, j :: 0 <= i < |states| && 0 <= j < |states| && blocks[i] == blocks[j] ==>
      states[i].accept == states[j].accept &&
      (forall c :: 0 <= c < classes ==>
        BlockTarget(blocks, states[i].trans[c]) == BlockTarget(blocks, states[j].trans[c]))
  }

  lemma QuotientRun(states: seq<DState>, blocks: seq<nat>, a: int, b: int,
                    input: seq<nat>, classes: nat)
    requires ValidDFA(states, classes)
    requires |blocks| == |states|
    requires QuotientCompatible(states, blocks, classes)
    requires 0 <= a < |states| && 0 <= b < |states| && blocks[a] == blocks[b]
    requires forall c :: c in input ==> c < classes
    decreases input
    ensures Run(states, a, input, classes) < 0 <==> Run(states, b, input, classes) < 0
    ensures Run(states, a, input, classes) >= 0 ==>
      blocks[Run(states, a, input, classes)] == blocks[Run(states, b, input, classes)]
  {
    if |input| > 0 {
      if a >= 0 && b >= 0 {
        assert |states[a].trans| == classes && |states[b].trans| == classes;
        assert input[0] in input;
        assert forall c :: c in input[1..] ==> c in input;
        assert forall c :: c in input[1..] ==> c < classes;
        var an := Step(states, a, input[0]);
        var bn := Step(states, b, input[0]);
        assert BlockTarget(blocks, an) == BlockTarget(blocks, bn);
        if an >= 0 {
          assert bn >= 0 && blocks[an] == blocks[bn];
          QuotientRun(states, blocks, an, bn, input[1..], classes);
        } else {
          assert bn < 0;
          assert Run(states, a, input, classes) == -1;
          assert Run(states, b, input, classes) == -1;
        }
      }
    }
  }

  lemma QuotientAccept(states: seq<DState>, blocks: seq<nat>, a: int, b: int,
                       input: seq<nat>, classes: nat)
    requires ValidDFA(states, classes)
    requires |blocks| == |states|
    requires QuotientCompatible(states, blocks, classes)
    requires 0 <= a < |states| && 0 <= b < |states| && blocks[a] == blocks[b]
    requires forall c :: c in input ==> c < classes
    ensures RunAccept(states, a, input, classes) == RunAccept(states, b, input, classes)
  {
    QuotientRun(states, blocks, a, b, input, classes);
    var ar := Run(states, a, input, classes);
    var br := Run(states, b, input, classes);
    if ar >= 0 {
      assert blocks[ar] == blocks[br];
      assert states[ar].accept == states[br].accept;
    }
  }
}
