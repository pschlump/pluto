include "framing.dfy"

module Phase30Driver {
  import opened FramedCompression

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
    if args[1] == "fixed" {
      print FixedKraft(0,288), " ", FixedDistanceKraft(0), " ", FLG(0x78,0x80), "\n";
    } else if args[1] == "reverse" && |args| >= 4 {
      var v := ParseNat(args[2]);
      var width := ParseNat(args[3]);
      if width <= 16 {
        print BitValue(Reverse(BitsOf(v,width))), "\n";
      }
    } else if args[1] == "adler" && |args| >= 3 {
      var a := AdlerBytes(Adler(1,0), SplitComma(args[2]));
      print a.s1, " ", a.s2, "\n";
    } else if args[1] == "copy" && |args| >= 4 {
      var distance := ParseNat(args[2]);
      var length := ParseNat(args[3]);
      if 0 < distance <= 1 && length <= 1000 {
        var out := OverlapCopy([65], distance, length);
        OverlapCopySpec([65], distance, length);
        print |out|, " ", out[|out|-1], "\n";
      }
    }
  }
}
