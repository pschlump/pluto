include "lz4_bzip2.dfy"

module Phase31Driver {
  import L = LZ4BZip2

  function ParseNat(s: string): nat {
    if s == "" then 0
    else if s[|s|-1] < '0' || s[|s|-1] > '9' then 0
    else ParseNat(s[..|s|-1]) * 10 + (s[|s|-1] as int - '0' as int) as nat
  }

  function SplitCommaAcc(s: string, current: string): seq<string>
    decreases |s|
  {
    if s == "" then [current]
    else if s[0] == ',' then [current] + SplitCommaAcc(s[1..], "")
    else SplitCommaAcc(s[1..], current + [s[0]])
  }

  function ParseBytes(s: string): seq<nat> {
    var fields := SplitCommaAcc(s, "");
    if fields == [""] then [] else ParseByteFields(fields)
  }

  function ParseByteFields(fields: seq<string>): seq<nat> {
    if fields == [] then [] else [ParseNat(fields[0]) % 256] + ParseByteFields(fields[1..])
  }

  method Main(args: seq<string>) {
    if |args| < 2 { return; }
    if args[1] == "zeros" {
      if |args| < 3 { return; }
      var n := ParseNat(args[2]);
      var digits := L.ZeroDigits(n);
      print "R=", L.ZeroValue(digits), ";";
      var i := 0;
      while i < |digits| {
        print digits[i];
        if i + 1 < |digits| { print ","; }
        i := i + 1;
      }
      print "\n";
    } else if args[1] == "next" {
      if |args| < 4 { return; }
      var last := ParseBytes(args[2]);
      var i := ParseNat(args[3]);
      if i >= |last| { return; }
      print L.BWTNext(last, i), "\n";
    } else if args[1] == "copy" {
      if |args| < 5 { return; }
      var initial := ParseBytes(args[2]);
      var offset := ParseNat(args[3]);
      var length := ParseNat(args[4]);
      if !L.ValidOffset(initial, offset) { return; }
      L.LZ4CopySafe(initial, offset, length);
      var result := L.LZ4Copy(initial, offset, length);
      var i := 0;
      while i < |result| {
        print result[i];
        if i + 1 < |result| { print ","; }
        i := i + 1;
      }
      print "\n";
    }
  }
}
