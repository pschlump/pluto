include "weighted_graphs.dfy"

module Phase23DiffDriver {
  import WG = WeightedGraphs

  function ParseNat(s: string): nat {
    if |s| == 0 then 0 else
      var c := s[|s| - 1] as int;
      10 * ParseNat(s[..|s| - 1]) + if 48 <= c <= 57 then (c - 48) as nat else 0
  }

  function ParseInt(s: string): int {
    if |s| > 0 && s[0] == '-' then -(ParseNat(s[1..]) as int) else ParseNat(s) as int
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

  function NatToString(n: nat): string
    decreases n
  {
    if n < 10 then [((n + 48) as char)]
    else NatToString(n / 10) + [(((n % 10) + 48) as char)]
  }

  function IntToString(x: int): string {
    if x < 0 then "-" + NatToString((-x) as nat) else NatToString(x as nat)
  }

  method Main(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var n := ParseNat(args[2]);
    if n == 0 || n > 6 {
      return;
    }
    var edges: seq<WG.WEdge> := [];
    var k := 3;
    while k < |args|
      invariant 3 <= k <= |args|
      invariant WG.ValidEdges(n, edges)
    {
      var fields := SplitComma(args[k]);
      if |fields| == 3 {
        var v := ParseNat(fields[0]);
        var w := ParseNat(fields[1]);
        var weight := ParseInt(fields[2]);
        if v < n && w < n {
          edges := edges + [WG.WEdge(v,w,weight)];
        }
      }
      k := k + 1;
    }
    if args[1] == "mst" {
      var best := WG.MinimumSpanningWeight(n, edges);
      match best {
        case None => print "X\n";
        case Some(w) => print IntToString(w), "\n";
      }
      return;
    }
    var distances := WG.AllPairsDistances(n, edges);
    var s := 0;
    while s < n
      invariant 0 <= s <= n
      invariant |distances| == n
      invariant forall i :: 0 <= i < n ==> |distances[i]| == n
    {
      var line := "";
      var t := 0;
      while t < n
        invariant 0 <= t <= n
        invariant s < n
        invariant |distances[s]| == n
      {
        match distances[s][t] {
          case None => line := line + "X";
          case Some(w) => line := line + IntToString(w);
        }
        if t+1 < n {
          line := line + ",";
        }
        t := t + 1;
      }
      print line, "\n";
      s := s + 1;
    }
  }
}
