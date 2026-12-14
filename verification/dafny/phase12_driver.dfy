include "multimap.dfy"

module Phase12DiffDriver {
  import M = PlutoMultiMap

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

  function SplitChar(s: string, sep: char): seq<string>
    ensures |SplitChar(s, sep)| >= 1
    decreases |s|
  {
    SplitCharAcc(s, sep, 0, "")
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

  function NatToString(n: nat): string
    decreases n
  {
    if n < 10 then [((n + 48) as char)]
    else NatToString(n / 10) + [(((n % 10) + 48) as char)]
  }

  function IntToString(x: int): string {
    if x < 0 then "-" + NatToString((-x) as nat) else NatToString(x as nat)
  }

  function InsertSorted(x: M.Association, xs: seq<M.Association>): seq<M.Association>
    decreases |xs|
  {
    if xs == [] || x.key < xs[0].key || (x.key == xs[0].key && x.value <= xs[0].value) then [x] + xs
    else [xs[0]] + InsertSorted(x, xs[1..])
  }

  function SortAssociations(xs: seq<M.Association>): seq<M.Association>
    decreases |xs|
  {
    if xs == [] then [] else InsertSorted(xs[0], SortAssociations(xs[1..]))
  }

  function FormatEntries(xs: seq<M.Association>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0].key) + ":" + IntToString(xs[0].value)
    else IntToString(xs[0].key) + ":" + IntToString(xs[0].value) + "," + FormatEntries(xs[1..])
  }

  function FormatValues(xs: seq<int>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0])
    else IntToString(xs[0]) + "," + FormatValues(xs[1..])
  }

  function InsertInt(x: int, xs: seq<int>): seq<int>
    decreases |xs|
  {
    if xs == [] || x <= xs[0] then [x] + xs else [xs[0]] + InsertInt(x, xs[1..])
  }

  function SortInts(xs: seq<int>): seq<int>
    decreases |xs|
  {
    if xs == [] then [] else InsertInt(xs[0], SortInts(xs[1..]))
  }

  function Snapshot(s: M.State, linked: bool): string {
    var entries := if linked then s.entries else SortAssociations(s.entries);
    var v0 := M.ValuesFor(s.entries, 0);
    var v1 := M.ValuesFor(s.entries, 1);
    var v2 := M.ValuesFor(s.entries, 2);
    var sortValues := s.unique && !linked;
    FormatEntries(entries) + "|" + FormatValues(if sortValues then SortInts(v0) else v0) +
      "|" + FormatValues(if sortValues then SortInts(v1) else v1) +
      "|" + FormatValues(if sortValues then SortInts(v2) else v2)
  }

  function JoinLines(lines: seq<string>): string
    decreases |lines|
  {
    if lines == [] then ""
    else if |lines| == 1 then lines[0] + "\n"
    else lines[0] + "\n" + JoinLines(lines[1..])
  }

  method Run(unique: bool, linked: bool, ops: seq<string>) {
    var s := M.Clear(unique);
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant M.Valid(s)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if p[0] == "P" && |p| >= 3 {
        var r := M.Put(s, ParseInt(p[1]), ParseInt(p[2]));
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + Snapshot(s, linked)];
      } else if p[0] == "U" && |p| >= 4 {
        var r := M.PutAll(s, ParseInt(p[1]), [ParseInt(p[2]), ParseInt(p[3])]);
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + Snapshot(s, linked)];
      } else if p[0] == "R" && |p| >= 3 {
        s := M.Remove(s, ParseInt(p[1]), ParseInt(p[2]));
        out := out + [Snapshot(s, linked)];
      } else if p[0] == "X" && |p| >= 2 {
        s := M.RemoveKey(s, ParseInt(p[1]));
        out := out + [Snapshot(s, linked)];
      } else if p[0] == "V" && |p| >= 4 {
        var r := M.Replace(s, ParseInt(p[1]), [ParseInt(p[2]), ParseInt(p[3])]);
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + Snapshot(s, linked)];
      } else if p[0] == "C" {
        s := M.Clear(unique);
        out := out + [Snapshot(s, linked)];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method Main(args: seq<string>) {
    if |args| >= 4 && args[1] == "multimap" {
      Run(ParseInt(args[2]) != 0, ParseInt(args[3]) != 0, args[4..]);
    }
  }
}
