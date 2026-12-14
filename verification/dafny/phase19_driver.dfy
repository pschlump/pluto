include "substring.dfy"
include "suffix_array.dfy"

module Phase19DiffDriver {
  import S = Substring
  import A = SuffixArray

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

  function JoinInts(xs: seq<int>): string {
    if xs == [] then "-"
    else if |xs| == 1 then IntToString(xs[0])
    else IntToString(xs[0]) + "," + JoinInts(xs[1..])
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

  function HexNib(c: char): int {
    var n := c as int;
    if 48 <= n <= 57 then n - 48
    else if 65 <= n <= 70 then n - 55
    else if 97 <= n <= 102 then n - 87
    else 0
  }

  function DecodeHex(s: string): seq<int>
    ensures forall b :: b in DecodeHex(s) ==> 0 <= b < 256
    decreases |s|
  {
    if |s| < 2 then []
    else [16 * HexNib(s[0]) + HexNib(s[1])] + DecodeHex(s[2..])
  }

  const HexDigits: string := "0123456789abcdef"

  function EncodeHex(xs: seq<int>): string {
    if xs == [] then "-"
    else if |xs| == 1 then EncodeBytes(xs)
    else EncodeBytes(xs)
  }

  function EncodeBytes(xs: seq<int>): string {
    if xs == [] then ""
    else
      var b := ((xs[0] % 256) + 256) % 256;
      [HexDigits[b / 16], HexDigits[b % 16]] + EncodeBytes(xs[1..])
  }

  function Ranks(order: seq<int>, at: nat): seq<int>
    requires at <= |order|
    decreases |order| - at
  {
    if at == |order| then [] else [A.Rank(order, at)] + Ranks(order, at + 1)
  }

  method RunSearch(ops: seq<string>) {
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if |p| >= 2 {
        var pattern := DecodeHex(p[0]);
        var text := DecodeHex(p[1]);
        out := out + [IntToString(S.Search(text, pattern))];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunSuffix(ops: seq<string>) {
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var text := DecodeHex(ops[i]);
      var order := A.SortedSuffixes(text);
      A.SortedSuffixesValid(text);
      var best := A.LongestRepeated(text, order);
      out := out + [JoinInts(order) + "|" + JoinInts(A.LCPTable(text, order)) +
        "|" + JoinInts(Ranks(order, 0)) + "|" + EncodeHex(text[best.0..best.0+best.1])];
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunLCS(ops: seq<string>) {
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var p := SplitChar(ops[i], ':');
      if |p| >= 2 {
        var result := A.LCS(DecodeHex(p[0]), DecodeHex(p[1]));
        out := out + [if result.1 then EncodeHex(result.0) else "!"];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method Main(args: seq<string>) {
    if |args| >= 2 {
      if args[1] == "search" {
        RunSearch(args[2..]);
      } else if args[1] == "suffix" {
        RunSuffix(args[2..]);
      } else if args[1] == "lcs" {
        RunLCS(args[2..]);
      }
    }
  }
}
