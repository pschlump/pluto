include "weighted_graphs.dfy"

module Optimization {
  import WG = WeightedGraphs

  function MaskBit(mask: nat, i: nat): bool {
    mask / WG.Pow2(i) % 2 == 1
  }

  function GlobalCutWeight(edges: seq<WG.WEdge>, mask: nat, i: nat := 0): int
    requires i <= |edges|
    decreases |edges|-i
  {
    if i == |edges| then 0
    else (if MaskBit(mask,edges[i].from) != MaskBit(mask,edges[i].to) then edges[i].weight else 0) + GlobalCutWeight(edges,mask,i+1)
  }

  predicate ProperMask(n: nat, mask: nat) {
    0 < mask < WG.Pow2(n)-1
  }

  function MinGlobalCutRec(n: nat, edges: seq<WG.WEdge>, mask: nat, limit: nat): WG.MaybeInt
    requires mask <= limit
    decreases limit-mask
  {
    if mask == limit then WG.None else
      var rest := MinGlobalCutRec(n,edges,mask+1,limit);
      if ProperMask(n,mask) && (rest.None? || GlobalCutWeight(edges,mask) < rest.value)
      then WG.Some(GlobalCutWeight(edges,mask)) else rest
  }

  function GlobalMincut(n: nat, edges: seq<WG.WEdge>): WG.MaybeInt {
    MinGlobalCutRec(n,edges,0,WG.Pow2(n))
  }

  lemma MinGlobalCutUpper(n: nat, edges: seq<WG.WEdge>, mask: nat, limit: nat, candidate: nat)
    requires mask <= candidate < limit
    requires ProperMask(n,candidate)
    ensures var best := MinGlobalCutRec(n,edges,mask,limit);
      best.Some? && best.value <= GlobalCutWeight(edges,candidate)
    decreases limit-mask
  {
    if mask != candidate {
      MinGlobalCutUpper(n,edges,mask+1,limit,candidate);
    }
  }

  lemma MinGlobalCutOptimal(n: nat, edges: seq<WG.WEdge>, mask: nat, limit: nat, candidate: nat)
    requires mask <= limit && mask <= candidate < limit && ProperMask(n,candidate)
    ensures var best := MinGlobalCutRec(n,edges,mask,limit); best.Some? && best.value <= GlobalCutWeight(edges,candidate)
  {
    MinGlobalCutUpper(n,edges,mask,limit,candidate);
  }

  predicate SourceSinkMask(s: nat, t: nat, mask: nat) {
    MaskBit(mask,s) && !MaskBit(mask,t)
  }

  function STCutWeight(edges: seq<WG.WEdge>, mask: nat, i: nat := 0): int
    requires i <= |edges|
    decreases |edges|-i
  {
    if i == |edges| then 0
    else (if MaskBit(mask,edges[i].from) && !MaskBit(mask,edges[i].to) then edges[i].weight else 0) + STCutWeight(edges,mask,i+1)
  }

  function MinSTCutRec(edges: seq<WG.WEdge>, s: nat, t: nat, mask: nat, limit: nat): WG.MaybeInt
    requires mask <= limit
    decreases limit-mask
  {
    if mask == limit then WG.None else
      var rest := MinSTCutRec(edges,s,t,mask+1,limit);
      if SourceSinkMask(s,t,mask) && (rest.None? || STCutWeight(edges,mask) < rest.value)
      then WG.Some(STCutWeight(edges,mask)) else rest
  }

  function MaxFlowValue(n: nat, edges: seq<WG.WEdge>, s: nat, t: nat): WG.MaybeInt {
    MinSTCutRec(edges,s,t,0,WG.Pow2(n))
  }

  lemma MinSTCutUpper(edges: seq<WG.WEdge>, s: nat, t: nat, mask: nat, limit: nat, candidate: nat)
    requires mask <= candidate < limit
    requires SourceSinkMask(s,t,candidate)
    ensures var best := MinSTCutRec(edges,s,t,mask,limit);
      best.Some? && best.value <= STCutWeight(edges,candidate)
    decreases limit-mask
  {
    if mask != candidate {
      MinSTCutUpper(edges,s,t,mask+1,limit,candidate);
    }
  }

  predicate MatchingMask(edges: seq<WG.WEdge>, mask: nat) {
    forall i,j :: 0 <= i < j < |edges| && MaskBit(mask,i) && MaskBit(mask,j) ==>
      edges[i].from != edges[j].from && edges[i].from != edges[j].to &&
      edges[i].to != edges[j].from && edges[i].to != edges[j].to
  }

  function MaxMatchingRec(edges: seq<WG.WEdge>, mask: nat, limit: nat): nat
    requires mask <= limit
    decreases limit-mask
  {
    if mask == limit then 0 else
      var rest := MaxMatchingRec(edges,mask+1,limit);
      var selected := |WG.MaskEdges(edges,mask,0)|;
      if MatchingMask(edges,mask) && selected > rest then selected else rest
  }

  function MaximumMatching(edges: seq<WG.WEdge>): nat {
    MaxMatchingRec(edges,0,WG.Pow2(|edges|))
  }

  lemma MaxMatchingUpper(edges: seq<WG.WEdge>, mask: nat, limit: nat, candidate: nat)
    requires mask <= candidate < limit && MatchingMask(edges,candidate)
    ensures MaxMatchingRec(edges,mask,limit) >= |WG.MaskEdges(edges,candidate,0)|
    decreases limit-mask
  {
    if mask != candidate {
      MaxMatchingUpper(edges,mask+1,limit,candidate);
    }
  }

  function RemoveAt(s: seq<nat>, i: nat): seq<nat>
    requires i < |s|
  {
    s[..i]+s[i+1..]
  }

  function InsertAt(p: seq<nat>, i: nat, x: nat): seq<nat>
    requires i <= |p|
  {
    p[..i]+[x]+p[i..]
  }

  function InsertEverywhere(p: seq<nat>, x: nat, i: nat := 0): seq<seq<nat>>
    decreases |p|+1-i
  {
    if i > |p| then [] else [InsertAt(p,i,x)]+InsertEverywhere(p,x,i+1)
  }

  function ExtendPermutations(ps: seq<seq<nat>>, x: nat): seq<seq<nat>> {
    if |ps| == 0 then [] else InsertEverywhere(ps[0],x)+ExtendPermutations(ps[1..],x)
  }

  function Permutations(xs: seq<nat>): seq<seq<nat>> {
    if |xs| == 0 then [[]] else ExtendPermutations(Permutations(xs[1..]),xs[0])
  }

  function AssignmentWeight(matrix: seq<seq<int>>, p: seq<nat>, i: nat := 0): int
    requires i <= |p|
    decreases |p|-i
  {
    if i == |p| then 0 else
      if i < |matrix| && p[i] < |matrix[i]|
      then matrix[i][p[i]] + AssignmentWeight(matrix,p,i+1)
      else AssignmentWeight(matrix,p,i+1)
  }

  function MinAssignmentRec(matrix: seq<seq<int>>, ps: seq<seq<nat>>): WG.MaybeInt
    decreases |ps|
  {
    if |ps| == 0 then WG.None else
      var rest := MinAssignmentRec(matrix,ps[1..]);
      if rest.None? || AssignmentWeight(matrix,ps[0]) < rest.value
      then WG.Some(AssignmentWeight(matrix,ps[0])) else rest
  }

  function MinimumAssignment(matrix: seq<seq<int>>): WG.MaybeInt {
    MinAssignmentRec(matrix,Permutations(seq(|matrix|,i => i)))
  }

  lemma MinAssignmentUpper(matrix: seq<seq<int>>, ps: seq<seq<nat>>, candidate: nat)
    requires 0 <= candidate < |ps|
    ensures var best := MinAssignmentRec(matrix,ps); best.Some? && best.value <= AssignmentWeight(matrix,ps[candidate])
    decreases |ps|
  {
    if candidate > 0 {
      MinAssignmentUpper(matrix,ps[1..],candidate-1);
    }
  }
}
