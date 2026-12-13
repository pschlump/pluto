include "table.dfy"
include "immutable.dfy"

module Phase13DiffDriver {
  import T = PlutoTable
  import I = PlutoImmutable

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

  function JoinInts(xs: seq<int>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0])
    else IntToString(xs[0]) + "," + JoinInts(xs[1..])
  }

  function InsertCell(x: T.Cell, xs: seq<T.Cell>): seq<T.Cell>
    decreases |xs|
  {
    if xs == [] || x.row < xs[0].row || (x.row == xs[0].row && x.column < xs[0].column) ||
      (x.row == xs[0].row && x.column == xs[0].column && x.value <= xs[0].value) then [x] + xs
    else [xs[0]] + InsertCell(x, xs[1..])
  }

  function SortCells(xs: seq<T.Cell>): seq<T.Cell>
    decreases |xs|
  {
    if xs == [] then [] else InsertCell(xs[0], SortCells(xs[1..]))
  }

  function FormatCells(xs: seq<T.Cell>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0].row) + ":" + IntToString(xs[0].column) + ":" + IntToString(xs[0].value)
    else IntToString(xs[0].row) + ":" + IntToString(xs[0].column) + ":" + IntToString(xs[0].value) + "," + FormatCells(xs[1..])
  }

  function JoinLines(lines: seq<string>): string
    decreases |lines|
  {
    if lines == [] then ""
    else if |lines| == 1 then lines[0] + "\n"
    else lines[0] + "\n" + JoinLines(lines[1..])
  }

  method RunTable(fixed: bool, ops: seq<string>) {
    var s := T.State(if fixed then [0, 1] else [], if fixed then [0, 1] else [], [], fixed);
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant T.Valid(s)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if p[0] == "P" && |p| >= 4 {
        var r := T.Put(s, ParseInt(p[1]), ParseInt(p[2]), ParseInt(p[3]));
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + FormatCells(SortCells(s.cells))];
      } else if p[0] == "D" && |p| >= 3 {
        var r := T.Delete(s, ParseInt(p[1]), ParseInt(p[2]));
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + FormatCells(SortCells(s.cells))];
      } else if p[0] == "T" {
        s := T.Transpose(s);
        out := out + [FormatCells(SortCells(s.cells))];
      } else if p[0] == "C" {
        s := T.Clear(s);
        out := out + [FormatCells(s.cells)];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunList(start: nat, end: nat, values: seq<int>) {
    var list := I.NewList(values);
    if start <= end <= |values| {
      var sub := I.SubList(list, start, end);
      print JoinInts(I.Slice(list)) + "|" + JoinInts(I.Slice(sub)) + "\n";
    } else {
      print "ERR\n";
    }
  }

  function FormatGet(result: (int, bool)): string {
    if result.1 then IntToString(result.0) else "!"
  }

  method RunMap(bijection: bool, ops: seq<string>) {
    var entries: seq<I.Entry> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if |p| >= 2 {
        entries := entries + [I.Entry(ParseInt(p[0]), ParseInt(p[1]))];
      }
      i := i + 1;
    }
    var result := if bijection then I.NewBiMap(entries) else I.NewMap(entries);
    if !result.ok {
      print "ERR\n";
    } else {
      var output := FormatGet(I.Get(entries, 0)) + "," + FormatGet(I.Get(entries, 1)) + "," + FormatGet(I.Get(entries, 2));
      if bijection {
        output := output + "|" + FormatGet(I.InverseGet(entries, 0)) + "," + FormatGet(I.InverseGet(entries, 1)) + "," + FormatGet(I.InverseGet(entries, 2));
      }
      print output + "\n";
    }
  }

  method Main(args: seq<string>) {
    if |args| >= 3 && args[1] == "table" {
      RunTable(ParseInt(args[2]) != 0, args[3..]);
    } else if |args| >= 5 && args[1] == "list" {
      var values: seq<int> := [];
      var i := 4;
      while i < |args|
        invariant 4 <= i <= |args|
        decreases |args| - i
      {
        values := values + [ParseInt(args[i])];
        i := i + 1;
      }
      var start, end := ParseInt(args[2]), ParseInt(args[3]);
      if start >= 0 && end >= 0 {
        RunList(start as nat, end as nat, values);
      } else {
        print "ERR\n";
      }
    } else if |args| >= 3 && (args[1] == "map" || args[1] == "bimap") {
      RunMap(args[1] == "bimap", args[2..]);
    }
  }
}
