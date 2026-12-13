include "rb_tree.dfy"
include "interval_tree.dfy"

module Phase16DiffDriver {
  import R = RBTree
  import I = IntervalTree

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

  function ParseNat(s: string): nat {
    var n := ParseInt(s);
    if n < 0 then 0 else n as nat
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

  function JoinLines(lines: seq<string>): string
    decreases |lines|
  {
    if lines == [] then ""
    else if |lines| == 1 then lines[0] + "\n"
    else lines[0] + "\n" + JoinLines(lines[1..])
  }

  function JoinInts(xs: seq<int>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0])
    else IntToString(xs[0]) + "," + JoinInts(xs[1..])
  }

  function ReverseInts(xs: seq<int>): seq<int> {
    if xs == [] then [] else ReverseInts(xs[1..]) + [xs[0]]
  }

  function FormatGet(result: (int, bool)): string {
    if result.1 then IntToString(result.0) else "!"
  }

  method RunRB(ops: seq<string>) {
    var values: seq<int> := [];
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant R.Increasing(values)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if |p| >= 2 {
        var key := ParseInt(p[1]);
        if p[0] == "P" {
          values := R.SeqPut(values, key);
        } else if p[0] == "D" {
          values := R.SeqDelete(values, key);
        }
        out := out + [IntToString(|values|) + "|" + JoinInts(values) + "|" +
          JoinInts(ReverseInts(values)) + "|" + FormatGet(R.Min(values)) + "," + FormatGet(R.Max(values))];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  function FormatEntry(e: I.Entry): string {
    NatToString(e.lo) + "-" + NatToString(e.hi) + "=" + IntToString(e.value)
  }

  function JoinEntries(xs: seq<I.Entry>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then FormatEntry(xs[0])
    else FormatEntry(xs[0]) + "," + JoinEntries(xs[1..])
  }

  function ReverseEntries(xs: seq<I.Entry>): seq<I.Entry> {
    if xs == [] then [] else ReverseEntries(xs[1..]) + [xs[0]]
  }

  method RunIntervals(ops: seq<string>) {
    var values: seq<I.Entry> := [];
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant I.Increasing(values) && I.WellFormedSeq(values)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      var result := "-";
      if |p| >= 3 && p[0] == "D" {
        values := I.Delete(values, ParseNat(p[1]), ParseNat(p[2]));
      } else if |p| >= 4 && p[0] == "P" && ParseNat(p[1]) <= ParseNat(p[2]) {
        values := I.Put(values, I.Entry(ParseNat(p[1]), ParseNat(p[2]), ParseInt(p[3])));
      } else if |p| >= 3 && p[0] == "Q" {
        result := JoinEntries(I.AllOverlaps(values, I.Entry(ParseNat(p[1]), ParseNat(p[2]), 0)));
      } else if |p| >= 2 && p[0] == "S" {
        result := JoinEntries(I.Stab(values, ParseNat(p[1])));
      }
      out := out + [IntToString(|values|) + "|" + JoinEntries(values) + "|" + JoinEntries(ReverseEntries(values)) + "|" + result];
      i := i + 1;
    }
    print JoinLines(out);
  }

  method Main(args: seq<string>) {
    if |args| >= 2 && args[1] == "rb" {
      RunRB(args[2..]);
    } else if |args| >= 2 && args[1] == "intervals" {
      RunIntervals(args[2..]);
    }
  }
}
