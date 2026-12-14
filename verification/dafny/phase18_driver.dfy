include "trie.dfy"
include "tst.dfy"
include "patricia_trie.dfy"

module Phase18DiffDriver {
  import T = StringTrie
  import S = TernarySearchTrie
  import P = PatriciaTrie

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

  function KeyOf(s: string): T.Key
    ensures T.ValidKey(KeyOf(s))
  {
    if s == "" then [] else [(s[0] as int) % 256] + KeyOf(s[1..])
  }

  function ByteChar(b: int): char {
    (((b % 256) + 256) % 256) as char
  }

  function StringOf(key: T.Key): string {
    if key == [] then "" else [ByteChar(key[0])] + StringOf(key[1..])
  }

  function JoinStrings(xs: seq<string>): string {
    if xs == [] then "-"
    else if |xs| == 1 then xs[0]
    else xs[0] + "," + JoinStrings(xs[1..])
  }

  function KeyStrings(keys: seq<T.Key>): seq<string> {
    if keys == [] then [] else [StringOf(keys[0])] + KeyStrings(keys[1..])
  }

  function FormatGet(result: (int, bool)): string {
    if result.1 then IntToString(result.0) else "!"
  }

  function FormatEntries(xs: seq<T.Entry>): string {
    if xs == [] then "-"
    else (StringOf(xs[0].key) + "=" + IntToString(xs[0].value) +
      (if |xs| == 1 then "" else ";" + FormatEntries(xs[1..])))
  }

  function Snapshot(xs: seq<T.Entry>): string {
    IntToString(|xs|) + "|" + FormatEntries(T.SortEntries(xs))
  }

  method RunTrie(ops: seq<string>) {
    var entries: seq<T.Entry> := [];
    var tree := T.EmptyNode();
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      var result := "-";
      if |p| >= 2 {
        var key := KeyOf(p[1]);
        if p[0] == "P" && |p| >= 3 {
          var value := ParseInt(p[2]);
          entries := T.Put(entries, key, value);
          T.RInsertLookup(tree, key, value);
          tree := T.RInsert(tree, key, value);
        } else if p[0] == "D" {
          entries := T.Delete(entries, key);
          T.RDeleteLookup(tree, key);
          tree := T.RDelete(tree, key);
        } else if p[0] == "G" {
          result := FormatGet(T.RGet(tree, key));
        } else if p[0] == "S" {
          result := StringOf(T.LongestPrefix(entries, key).0.key);
        } else if p[0] == "F" {
          result := JoinStrings(KeyStrings(T.KeysWithPrefix(entries, key)));
        } else if p[0] == "W" {
          result := JoinStrings(KeyStrings(T.Keys(T.SortEntries(T.FilterDot(entries, key)))));
        }
      }
      out := out + [Snapshot(entries) + "|" + result];
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunTST(ops: seq<string>) {
    var entries: seq<T.Entry> := [];
    var tree := S.Nil;
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      var result := "-";
      if |p| >= 2 && p[1] != "" {
        var key := KeyOf(p[1]);
        if p[0] == "P" && |p| >= 3 {
          var value := ParseInt(p[2]);
          entries := T.Put(entries, key, value);
          S.InsertLookup(tree, key, value);
          tree := S.Insert(tree, key, value);
        } else if p[0] == "D" {
          entries := T.Delete(entries, key);
          S.DeleteLookup(tree, key);
          tree := S.Delete(tree, key);
        } else if p[0] == "G" {
          result := FormatGet(S.Lookup(tree, key));
        } else if p[0] == "S" {
          result := StringOf(T.LongestPrefix(entries, key).0.key);
        } else if p[0] == "F" {
          result := JoinStrings(KeyStrings(T.KeysWithPrefix(entries, key)));
        } else if p[0] == "W" {
          result := JoinStrings(KeyStrings(T.Keys(T.SortEntries(T.FilterDot(entries, key)))));
        }
      }
      out := out + [Snapshot(entries) + "|" + result];
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunPatricia(ops: seq<string>) {
    var entries: seq<T.Entry> := [];
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      var result := "-";
      if |p| >= 2 {
        var key := KeyOf(p[1]);
        if p[0] == "P" && |p| >= 3 {
          entries := T.Put(entries, key, ParseInt(p[2]));
        } else if p[0] == "D" {
          entries := T.Delete(entries, key);
        } else if p[0] == "G" {
          result := FormatGet(T.Lookup(entries, key));
        } else if p[0] == "S" {
          result := StringOf(T.LongestPrefix(entries, key).0.key);
        } else if p[0] == "F" {
          result := JoinStrings(KeyStrings(T.KeysWithPrefix(entries, key)));
        } else if p[0] == "W" {
          result := JoinStrings(KeyStrings(T.Keys(T.SortEntries(P.FilterGlob(entries, key)))));
        } else if p[0] == "M" && |p| >= 3 {
          result := if P.Match(key, KeyOf(p[2])) then "1" else "0";
        } else if p[0] == "L" {
          result := StringOf(P.LiteralPrefix(key));
        } else if p[0] == "B" && |p| >= 3 {
          var other := KeyOf(p[2]);
          var limit := 9 * (if |key| >= |other| then |key| else |other|) + 1;
          var difference := P.FindDifference(key, other, 0, limit);
          result := if difference.1 then IntToString(difference.0) else "!";
        }
      }
      out := out + [Snapshot(entries) + "|" + result];
      i := i + 1;
    }
    print JoinLines(out);
  }

  method Main(args: seq<string>) {
    if |args| >= 2 && args[1] == "trie" {
      RunTrie(args[2..]);
    } else if |args| >= 2 && args[1] == "tst" {
      RunTST(args[2..]);
    } else if |args| >= 2 && args[1] == "patricia" {
      RunPatricia(args[2..]);
    }
  }
}
