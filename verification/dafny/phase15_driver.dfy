include "tree_set.dfy"

module Phase15DiffDriver {
  import A = PlutoAVLTree
  import S = PlutoTreeSet

  function ParseNatAcc(s: string, acc: int): int
    decreases |s|
  {
    if |s| == 0 then acc
    else
      var d := (s[0] as int) - 48;
      if 0 <= d <= 9 then ParseNatAcc(s[1..], acc * 10 + d) else acc
  }

  function ParseInt(s: string): int {
    if |s| >= 2 && s[0] == '-' then -ParseNatAcc(s[1..], 0) else ParseNatAcc(s, 0)
  }

  function SplitCharAcc(s: string, sep: char, idx: nat, cur: string): seq<string>
    requires idx <= |s|
    ensures |SplitCharAcc(s, sep, idx, cur)| >= 1
    decreases |s| - idx
  {
    if idx == |s| then [cur]
    else if s[idx] == sep then [cur] + SplitCharAcc(s, sep, idx + 1, "")
    else SplitCharAcc(s, sep, idx + 1, cur + [s[idx]])
  }

  function SplitChar(s: string, sep: char): seq<string>
    ensures |SplitChar(s, sep)| >= 1
  {
    SplitCharAcc(s, sep, 0, "")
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

  function JoinInts(xs: seq<int>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0])
    else IntToString(xs[0]) + "," + JoinInts(xs[1..])
  }

  function JoinLines(lines: seq<string>): string
    decreases |lines|
  {
    if lines == [] then ""
    else if |lines| == 1 then lines[0] + "\n"
    else lines[0] + "\n" + JoinLines(lines[1..])
  }

  function FormatGet(result: (int, bool)): string {
    if result.1 then IntToString(result.0) else "!"
  }

  function ParseValues(parts: seq<string>): seq<int>
    requires A.Sorted([])
    ensures A.Sorted(ParseValues(parts))
  {
    if parts == [] then []
    else if parts[0] == "" then ParseValues(parts[1..])
    else A.Put(ParseValues(parts[1..]), ParseInt(parts[0]))
  }

  function Snapshot(s: seq<int>, key: int): string
    requires A.Sorted(s)
  {
    IntToString(|s|) + "|" + JoinInts(s) + "|" +
      FormatGet(A.Floor(s, key)) + "," + FormatGet(A.Ceil(s, key)) + "," + FormatGet(A.Index(s, key)) +
      "|" + JoinInts(A.Range(s, key - 2, key + 2))
  }

  method RunMap(ops: seq<string>) {
    var values: seq<int> := [];
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant A.Sorted(values)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if |p| >= 2 {
        var key := ParseInt(p[1]);
        if p[0] == "P" {
          values := A.Put(values, key);
        } else if p[0] == "D" {
          values := A.Delete(values, key);
        }
        out := out + [Snapshot(values, key)];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunSets(left: seq<string>, right: seq<string>) {
    var a := ParseValues(left);
    var b := ParseValues(right);
    S.UnionAlgebra(a, b);
    S.IntersectionAlgebra(a, b);
    S.DifferenceAlgebra(a, b);
    var out := JoinInts(A.Union(a, b)) + "|" + JoinInts(A.Intersect(a, b)) + "|" +
      JoinInts(A.Minus(a, b)) + "|" + JoinInts(A.SymmetricDifference(a, b));
    print out + "\n";
  }

  method Main(args: seq<string>) {
    if |args| >= 2 && args[1] == "map" {
      RunMap(args[2..]);
    } else if |args| >= 4 && args[1] == "sets" {
      RunSets(SplitChar(args[2], ','), SplitChar(args[3], ','));
    }
  }
}
