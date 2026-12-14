include "b_tree.dfy"
include "skip_list.dfy"

module Phase17DiffDriver {
  import B = BTree
  import S = SkipList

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

  method RunBTree(ops: seq<string>) {
    var values: seq<int> := [];
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant B.Increasing(values)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if |p| >= 2 {
        var key := ParseInt(p[1]);
        if p[0] == "P" {
          values := B.SeqPut(values, key);
        } else if p[0] == "D" {
          values := B.SeqDelete(values, key);
        }
        out := out + [IntToString(|values|) + "|" + JoinInts(values) + "|" +
          JoinInts(ReverseInts(values)) + "|" + FormatGet(B.Min(values)) + "," + FormatGet(B.Max(values))];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunSkipList(ops: seq<string>) {
    var values: seq<int> := [];
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      invariant S.Increasing(values)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      var result := "-";
      if |p| >= 2 {
        var key := ParseInt(p[1]);
        if p[0] == "P" {
          values := S.Put(values, key);
        } else if p[0] == "D" {
          values := S.Delete(values, key);
        } else if p[0] == "K" {
          result := FormatGet(S.RankResult(values, key));
        } else if p[0] == "A" {
          result := FormatGet(S.AtIndex(values, key));
        } else if p[0] == "F" {
          result := FormatGet(S.Floor(values, key));
        } else if p[0] == "C" {
          result := FormatGet(S.Ceil(values, key));
        } else if p[0] == "L" {
          result := FormatGet(S.Lower(values, key));
        } else if p[0] == "H" {
          result := FormatGet(S.Higher(values, key));
        }
      }
      if |p| >= 3 && p[0] == "G" {
        var lo := ParseInt(p[1]);
        var hi := ParseInt(p[2]);
        if lo <= hi {
          result := JoinInts(S.Range(values, lo, hi));
        }
      } else if |p| >= 3 && p[0] == "X" {
        var lo := ParseInt(p[1]);
        var hi := ParseInt(p[2]);
        if lo <= hi {
          S.DeleteRangeExact(values, lo, hi);
          values := S.DeleteRange(values, lo, hi);
        }
      } else if |p| >= 2 && p[0] == "B" {
        var index := ParseInt(p[1]);
        if 0 <= index < |values| {
          S.DeleteByRankExact(values, index as nat);
          values := S.RemoveAt(values, index as nat);
        }
      }
      out := out + [IntToString(|values|) + "|" + JoinInts(values) + "|" +
        JoinInts(ReverseInts(values)) + "|" + FormatGet(B.Min(values)) + "," + FormatGet(B.Max(values)) + "|" + result];
      i := i + 1;
    }
    print JoinLines(out);
  }

  method Main(args: seq<string>) {
    if |args| >= 2 && args[1] == "btree" {
      RunBTree(args[2..]);
    } else if |args| >= 2 && args[1] == "skip" {
      RunSkipList(args[2..]);
    }
  }
}
