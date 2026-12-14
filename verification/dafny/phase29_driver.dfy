include "codecs.dfy"

module Phase29Driver {
  import opened ClassicCodecs

  function ParseNat(s: string, acc: nat := 0): nat {
    if |s| == 0 then acc
    else if '0' <= s[0] <= '9' then ParseNat(s[1..], 10*acc+(s[0]-'0') as nat)
    else acc
  }
  function SplitComma(s: string): seq<nat>
    decreases |s|
  {
    if |s| == 0 then []
    else
      var comma := FindComma(s);
      var head := if comma < 0 then s else s[..comma];
      var tail := if comma < 0 then "" else s[comma+1..];
      [ParseNat(head)]+SplitComma(tail)
  }
  function FindComma(s: string): (pos: int)
    ensures -1 <= pos < |s|
    ensures pos >= 0 ==> s[pos] == ','
    decreases |s|
  {
    if |s| == 0 then -1
    else if s[0] == ',' then 0
    else
      var rest := FindComma(s[1..]);
      if rest < 0 then -1 else rest+1
  }

  method Main(args: seq<string>) {
    if |args| < 2 { return; }
    if args[1] == "rle" && |args| >= 3 {
      var counts := SplitComma(args[2]);
      var bits := ExpandCounts(counts, false);
      var i := 0;
      while i < |bits| {
        if bits[i] { print "1"; } else { print "0"; }
        i := i+1;
      }
      print "\n";
    } else if args[1] == "width" && |args| >= 4 {
      var encoder := ParseNat(args[2]);
      var width := ParseNat(args[3]);
      if 9 <= width < 16 && encoder > 0 {
        print EncoderAfterAdd(encoder, width), " ", DecoderAfterAdd(encoder-1, width), "\n";
      }
    } else if args[1] == "tree" && |args| >= 3 {
      var leaves := ParseNat(args[2]);
      if leaves > 0 {
        print 2*leaves-1, "\n";
      }
    }
  }
}
