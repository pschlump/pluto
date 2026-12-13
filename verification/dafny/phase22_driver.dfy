include "graph.dfy"
include "generic_graph.dfy"

module Phase22DiffDriver {
  import G = BasicGraphs
  import GG = GenericGraphs

  function ParseNat(s: string): nat {
    if |s| == 0 then 0 else
      var c := s[|s| - 1] as int;
      10 * ParseNat(s[..|s| - 1]) + if 48 <= c <= 57 then (c - 48) as nat else 0
  }

  function SplitCommaAcc(s: string, i: nat, cur: string): seq<string>
    requires i <= |s|
    ensures |SplitCommaAcc(s, i, cur)| >= 1
    decreases |s| - i
  {
    if i == |s| then [cur]
    else if s[i] == ',' then [cur] + SplitCommaAcc(s, i + 1, "")
    else SplitCommaAcc(s, i + 1, cur + [s[i]])
  }

  function SplitComma(s: string): seq<string>
    ensures |SplitComma(s)| >= 1
  {
    SplitCommaAcc(s, 0, "")
  }

  method Main(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var n := ParseNat(args[1]);
    var alwaysLoops := ParseNat(args[2]) == 0;
    if n == 0 || n > 7 {
      return;
    }
    var adj := seq(n, _ => []);
    assert G.Valid(adj);
    var k := 3;
    while k < |args|
      invariant 3 <= k <= |args|
      invariant |adj| == n && G.Valid(adj)
    {
      var edge := SplitComma(args[k]);
      if |edge| == 2 {
        var v := ParseNat(edge[0]);
        var w := ParseNat(edge[1]);
        if v < n && w < n {
          adj := adj[v := adj[v] + [w]];
        }
      }
      k := k + 1;
    }
    var s := 0;
    while s < n
      invariant 0 <= s <= n
      invariant |adj| == n && G.Valid(adj)
    {
      var line := "";
      var t := 0;
      var cycle := GG.BoundedCycleAt(adj, s);
      while t < n
        invariant 0 <= t <= n
        invariant s < n
        invariant |adj| == n && G.Valid(adj)
      {
        var reachable := G.BoundedReach(adj, s, n - 1, t);
        var present := if s == t && !alwaysLoops then cycle else reachable;
        line := line + (if present then "1" else "0");
        t := t + 1;
      }
      print line, "\n";
      s := s + 1;
    }
  }
}
