include "srcpos.dfy"
include "regex_ast.dfy"
include "regex_parser.dfy"

module Phase20DiffDriver {
  import P = SourcePos
  import R = RegexAST
  import G = RegexParser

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
    ensures forall b :: b in DecodeHex(s) ==> R.Byte(b)
    decreases |s|
  {
    if |s| < 2 then []
    else [16 * HexNib(s[0]) + HexNib(s[1])] + DecodeHex(s[2..])
  }

  function ParseNat(s: string): nat {
    if |s| == 0 then 0 else
      var c := s[|s|-1] as int;
      10 * ParseNat(s[..|s|-1]) + if 48 <= c <= 57 then (c - 48) as nat else 0
  }

  function Render(r: R.Regex): string
    decreases r
  {
    match r
    case RLit(b) => "L" + IntToString(b)
    case RClass(rs, negated) => "C" + (if negated then "!" else "") + RenderRanges(rs)
    case RAny => "."
    case RCat(a, b) => "(" + Render(a) + Render(b) + ")"
    case RAlt(a, b) => "(" + Render(a) + "|" + Render(b) + ")"
    case RStar(a) => "*" + Render(a)
    case RPlus(a) => "+" + Render(a)
    case RQuest(a) => "?" + Render(a)
    case REmpty => "E"
    case RBol => "^"
    case REol => "$"
    case RVoid => "0"
  }

  function RenderRanges(rs: seq<(int, int)>): string {
    if |rs| == 0 then ""
    else IntToString(rs[0].0) + "-" + IntToString(rs[0].1) + RenderRanges(rs[1..])
  }

  function ASTByID(id: nat): R.Regex {
    if id == 0 then R.RLit(97)
    else if id == 1 then R.RCat(R.RBol, R.RLit(97))
    else if id == 2 then R.RCat(R.RLit(97), R.REol)
    else if id == 3 then R.RStar(R.RLit(97))
    else if id == 4 then R.RAlt(R.RLit(97), R.RLit(98))
    else if id == 5 then R.RAny
    else if id == 6 then R.RClass([(97, 99)], false)
    else if id == 7 then R.RClass([(97, 99)], true)
    else if id == 8 then R.RCat(R.RStar(R.RClass([(0, 255)], false)), R.RLit(97))
    else if id == 9 then R.RPlus(R.RAlt(R.RLit(97), R.RLit(98)))
    else if id == 10 then R.RQuest(R.RLit(97))
    else if id == 11 then R.RCat(R.RLit(97), R.RCat(R.RLit(98), R.REol))
    else if id == 12 then R.RCat(R.RBol, R.RCat(R.RLit(97), R.REol))
    else if id == 13 then R.RCat(R.RStar(R.RAny), R.RCat(R.RLit(97), R.REol))
    else if id == 14 then R.REmpty
    else R.RCat(R.REmpty, R.RLit(97))
  }

  method RunParse(ops: seq<string>) {
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var parsed := G.Parse(DecodeHex(ops[i]));
      if parsed.PErr? {
        out := out + ["ERR " + IntToString(parsed.at)];
      } else {
        out := out + ["OK " + Render(parsed.node)];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunMatch(ops: seq<string>) {
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var fields := SplitChar(ops[i], ':');
      if |fields| >= 4 {
        var data := DecodeHex(fields[1]);
        var result := R.Longest(ASTByID(ParseNat(fields[0])), data,
          fields[2] == "1", fields[3] == "1");
        out := out + [IntToString(result)];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method RunPos(ops: seq<string>) {
    var out: seq<string> := [];
    var i := 0;
    while i < |ops|
      invariant 0 <= i <= |ops|
      decreases |ops| - i
    {
      var fields := SplitChar(ops[i], ':');
      if |fields| >= 5 {
        var p := P.Pos(ParseNat(fields[0]) as int, ParseNat(fields[1]) as int,
          ParseNat(fields[2]) as int);
        var text := DecodeHex(fields[4]);
        var advanced := P.Advance(p, text);
        var within := P.Within(p, text, ParseNat(fields[3]) as int);
        out := out + [IntToString(advanced.line) + "," + IntToString(advanced.col) + "," +
          IntToString(advanced.offset) + "|" + IntToString(within.line) + "," +
          IntToString(within.col) + "," + IntToString(within.offset)];
      }
      i := i + 1;
    }
    print JoinLines(out);
  }

  method Main(args: seq<string>) {
    if |args| >= 2 {
      if args[1] == "parse" {
        RunParse(args[2..]);
      } else if args[1] == "match" {
        RunMatch(args[2..]);
      } else if args[1] == "pos" {
        RunPos(args[2..]);
      }
    }
  }
}
