include "bimap.dfy"
include "linked_hash_map.dfy"
include "multiset.dfy"

module Phase11DiffDriver {
  import B = PlutoBiMap
  import L = PlutoLinkedHashMap
  import M = PlutoMultiset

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

  function InsertSortedInt(x: int, s: seq<int>): seq<int>
    ensures forall v :: v in InsertSortedInt(x, s) <==> v == x || v in s
    decreases |s|
  {
    if |s| == 0 then [x]
    else if x <= s[0] then [x] + s
    else [s[0]] + InsertSortedInt(x, s[1..])
  }

  function SortInts(s: seq<int>): seq<int>
    ensures forall v :: v in SortInts(s) <==> v in s
    decreases |s|
  {
    if |s| == 0 then [] else InsertSortedInt(s[0], SortInts(s[1..]))
  }

  function DedupSorted(xs: seq<int>): seq<int>
    decreases |xs|
  {
    if xs == [] then []
    else if |xs| > 1 && xs[0] == xs[1] then DedupSorted(xs[1..])
    else [xs[0]] + DedupSorted(xs[1..])
  }

  function JoinInts(xs: seq<int>): string
    decreases |xs|
  {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0])
    else IntToString(xs[0]) + "," + JoinInts(xs[1..])
  }

  function LinkedSnap(s: L.State): string
    requires forall k :: k in s.keys ==> k in s.values
    decreases |s.keys|
  {
    if s.keys == [] then "-"
    else if |s.keys| == 1 then IntToString(s.keys[0]) + "=" + IntToString(s.values[s.keys[0]])
    else IntToString(s.keys[0]) + "=" + IntToString(s.values[s.keys[0]]) + "," + LinkedSnap(L.State(s.keys[1..], s.values))
  }

  function MultiSnap(s: M.State): string
    requires forall v :: v in s.order ==> v in s.counts
    decreases |s.order|
  {
    if s.order == [] then "-"
    else if |s.order| == 1 then IntToString(s.order[0]) + "=" + IntToString(s.counts[s.order[0]])
    else IntToString(s.order[0]) + "=" + IntToString(s.counts[s.order[0]]) + "," + MultiSnap(M.State(s.counts, s.order[1..]))
  }

  function BiForwardSnap(keys: seq<int>, f: map<int, int>): string
    decreases |keys|
  {
    if keys == [] then "-"
    else
      var rest := BiForwardSnap(keys[1..], f);
      if keys[0] !in f then rest
      else
        var item := IntToString(keys[0]) + "=" + IntToString(f[keys[0]]);
        if rest == "-" then item else item + "," + rest
  }

  function BiInverseSnap(values: seq<int>, inv: map<int, int>): string
    decreases |values|
  {
    if values == [] then "-"
    else
      var rest := BiInverseSnap(values[1..], inv);
      if values[0] !in inv then rest
      else
        var item := IntToString(values[0]) + "=" + IntToString(inv[values[0]]);
        if rest == "-" then item else item + "," + rest
  }

  function OpField(ops: seq<string>, field: nat): seq<int>
    decreases |ops|
  {
    if ops == [] then [] else
      var parts := SplitChar(ops[0], ':');
      (if |parts| > field then [ParseInt(parts[field])] else []) + OpField(ops[1..], field)
  }

  method RunBiMap(ops: seq<string>) {
    var s := B.Clear();
    B.ClearValid();
    var keys := DedupSorted(SortInts(OpField(ops, 1)));
    var values := DedupSorted(SortInts(OpField(ops, 2)));
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant B.Valid(s)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if p[0] == "P" && |p| >= 3 {
        var r := B.Put(s, ParseInt(p[1]), ParseInt(p[2]));
        s := r.state;
        out := out + [(if r.conflict then "C" else if r.added then "A" else "N") + "|" + BiForwardSnap(keys, s.forward) + "|" + BiInverseSnap(values, s.inverse)];
      } else if p[0] == "F" && |p| >= 3 {
        s := B.ForcePut(s, ParseInt(p[1]), ParseInt(p[2]));
        out := out + [BiForwardSnap(keys, s.forward) + "|" + BiInverseSnap(values, s.inverse)];
      } else if p[0] == "D" && |p| >= 2 {
        s := B.RemoveKey(s, ParseInt(p[1]));
        out := out + [BiForwardSnap(keys, s.forward) + "|" + BiInverseSnap(values, s.inverse)];
      } else if p[0] == "E" && |p| >= 2 {
        s := B.RemoveValue(s, ParseInt(p[1]));
        out := out + [BiForwardSnap(keys, s.forward) + "|" + BiInverseSnap(values, s.inverse)];
      } else if p[0] == "C" {
        s := B.Clear();
        out := out + ["-"]; 
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunLinked(ops: seq<string>) {
    var s := L.Clear();
    L.ClearValid();
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant L.Valid(s)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if p[0] == "P" && |p| >= 3 {
        s := L.Put(s, ParseInt(p[1]), ParseInt(p[2]));
        out := out + [LinkedSnap(s)];
      } else if p[0] == "D" && |p| >= 2 {
        L.DeleteValid(s, ParseInt(p[1]));
        s := L.Delete(s, ParseInt(p[1]));
        out := out + [LinkedSnap(s)];
      } else if p[0] == "C" {
        s := L.Clear();
        out := out + ["-"]; 
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunMulti(ops: seq<string>, sortOutput: bool) {
    var s := M.Clear();
    M.ClearValid();
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant M.Valid(s)
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if p[0] == "A" && |p| >= 3 {
        var r := M.Add(s, ParseInt(p[1]), ParseInt(p[2]));
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + MultiSnap(if sortOutput then M.State(s.counts, SortInts(s.order)) else s)];
      } else if p[0] == "R" && |p| >= 3 {
        M.RemoveValid(s, ParseInt(p[1]), ParseInt(p[2]));
        var r := M.Remove(s, ParseInt(p[1]), ParseInt(p[2]));
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + MultiSnap(if sortOutput then M.State(s.counts, SortInts(s.order)) else s)];
      } else if p[0] == "S" && |p| >= 3 {
        M.SetCountValid(s, ParseInt(p[1]), ParseInt(p[2]));
        var r := M.SetCount(s, ParseInt(p[1]), ParseInt(p[2]));
        if r.ok { s := r.state; }
        out := out + [(if r.ok then "+" else "!") + "|" + MultiSnap(if sortOutput then M.State(s.counts, SortInts(s.order)) else s)];
      } else if p[0] == "D" && |p| >= 2 {
        M.SetCountValid(s, ParseInt(p[1]), 0);
        var r := M.SetCount(s, ParseInt(p[1]), 0);
        s := r.state;
        out := out + [MultiSnap(if sortOutput then M.State(s.counts, SortInts(s.order)) else s)];
      } else if p[0] == "C" {
        s := M.Clear();
        out := out + ["-"]; 
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunRange(lo: int, hi: int) {
    var s := M.State(map[-4 := 2, -1 := 1, 0 := 3, 3 := 2, 7 := 4], [-4, -1, 0, 3, 7]);
    assert M.TreeValid(s);
    M.RangeValid(s, lo, true, hi, true);
    var r := M.Range(s, lo, true, hi, true);
    print MultiSnap(r);
  }

  function JoinLines(lines: seq<string>): string
    decreases |lines|
  {
    if lines == [] then ""
    else if |lines| == 1 then lines[0] + "\n"
    else lines[0] + "\n" + JoinLines(lines[1..])
  }

  method Main(args: seq<string>) {
    if |args| >= 2 && args[1] == "bimap" {
      RunBiMap(args[2..]);
    } else if |args| >= 2 && args[1] == "linked" {
      RunLinked(args[2..]);
    } else if |args| >= 2 && args[1] == "hash" {
      RunMulti(args[2..], true);
    } else if |args| >= 2 && args[1] == "linked_multi" {
      RunMulti(args[2..], false);
    } else if |args| >= 2 && args[1] == "tree" {
      RunMulti(args[2..], true);
    } else if |args| >= 4 && args[1] == "range" {
      RunRange(ParseInt(args[2]), ParseInt(args[3]));
    }
  }
}
