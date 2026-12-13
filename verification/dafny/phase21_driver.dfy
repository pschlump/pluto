include "graph.dfy"

module Phase21DiffDriver {
  import G = BasicGraphs

  function NatString(n: nat): string
    decreases n
  {
    if n < 10 then [((n + 48) as char)]
    else NatString(n / 10) + [(((n % 10) + 48) as char)]
  }

  function IntString(x: int): string {
    if x < 0 then "-1" else NatString(x as nat)
  }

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

  method MinDistance(adj: seq<seq<nat>>, s: nat, t: nat) returns (answer: int)
    requires G.Valid(adj) && s < |adj| && t < |adj|
  {
    var d := 0;
    while d < |adj|
      invariant 0 <= d <= |adj|
    {
      if G.BoundedReach(adj, s, d, t) {
        return d;
      }
      d := d + 1;
    }
    return -1;
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var n := ParseNat(args[1]);
    if n == 0 || n > 7 {
      return;
    }
    var adj := seq(n, _ => []);
    assert G.Valid(adj);
    var k := 2;
    while k < |args|
      invariant 2 <= k <= |args|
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
      var distances := "";
      var t := 0;
      while t < n
        invariant 0 <= t <= n
        invariant s < n
        invariant |adj| == n && G.Valid(adj)
      {
        line := line + (if G.BoundedReach(adj, s, n - 1, t) then "1" else "0");
        var d := MinDistance(adj, s, t);
        distances := distances + (if t == 0 then "" else ",") + IntString(d);
        t := t + 1;
      }
      print line, " ", distances, "\n";
      s := s + 1;
    }
  }
}
