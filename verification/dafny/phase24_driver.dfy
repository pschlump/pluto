include "optimization.dfy"

import opened Optimization
import opened WG = WeightedGraphs

method Main(args: seq<string>) {
  if |args| < 3 { return; }
  var mode := args[1];
  var n := ParseNat(args[2]);
  if mode == "assignment" {
    var matrix := [];
    var pos := 3;
    if pos+n*n > |args| { return; }
    var i := 0;
    while i < n
      invariant 0 <= i <= n
      invariant pos <= |args|
      invariant |matrix| == i
      invariant forall row :: row in matrix ==> |row| == n
    {
      var row := [];
      var j := 0;
      while j < n
        invariant 0 <= j <= n
        invariant pos <= |args|
        invariant |row| == j
      {
        if pos >= |args| { return; }
        var value := ParseInt(args[pos]);
        row := row+[value];
        pos := pos+1;
        j := j+1;
      }
      matrix := matrix+[row];
      i := i+1;
    }
    if i < n { return; }
    var best := MinimumAssignment(matrix);
    if best.Some? { print best.value, "\n"; }
    return;
  }
  if |args| < 4 { return; }
  var pos := 3;
  var s,t := 0,0;
  if mode == "maxflow" {
    if pos+2 > |args| { return; }
    s := ParseNat(args[pos]);
    t := ParseNat(args[pos+1]);
    pos := pos+2;
  }
  if pos >= |args| { return; }
  var fields := SplitComma(args[pos]);
  var edges := [];
  var i := 0;
  while i+3 <= |fields| {
    var v := ParseNat(fields[i]);
    var w := ParseNat(fields[i+1]);
    var weight := ParseInt(fields[i+2]);
    edges := edges+[WEdge(v,w,weight)];
    i := i+3;
  }
  if mode == "global" {
    var best := GlobalMincut(n,edges);
    if best.Some? { print best.value, "\n"; } else { print 0, "\n"; }
  } else if mode == "maxflow" {
    var best := MaxFlowValue(n,edges,s,t);
    if best.Some? { print best.value, "\n"; }
  } else if mode == "matching" {
    print MaximumMatching(edges), "\n";
  }
}

function ParseNat(s: string): nat {
  if |s| == 0 then 0 else
    var c := s[|s|-1] as int;
    10*ParseNat(s[..|s|-1]) + if 48 <= c <= 57 then (c-48) as nat else 0
}

function ParseInt(s: string): int {
  if |s| > 0 && s[0] == '-' then -(ParseNat(s[1..]) as int) else ParseNat(s) as int
}

function SplitCommaAcc(s: string, i: nat, cur: string): seq<string>
  requires i <= |s|
  ensures |SplitCommaAcc(s,i,cur)| >= 1
  decreases |s|-i
{
  if i == |s| then [cur]
  else if s[i] == ',' then [cur]+SplitCommaAcc(s,i+1,"")
  else SplitCommaAcc(s,i+1,cur+[s[i]])
}

function SplitComma(s: string): seq<string>
  ensures |SplitComma(s)| >= 1
{
  SplitCommaAcc(s,0,"")
}
