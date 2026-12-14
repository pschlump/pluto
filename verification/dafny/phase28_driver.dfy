include "probabilistic.dfy"

module Phase28DiffDriver {
  import opened ProbabilisticStructures

  function ParseNat(s: string): nat {
    if |s| == 0 then 0 else
      var c := s[|s|-1] as int;
      10*ParseNat(s[..|s|-1])+if 48 <= c <= 57 then (c-48) as nat else 0
  }

  function NatToString(n: nat): string
    decreases n
  {
    if n < 10 then [(n+48) as char]
    else NatToString(n/10)+[((n%10)+48) as char]
  }

  method Main(args: seq<string>) {
    if |args| < 2 { return; }
    if args[1] == "km" || args[1] == "guava" {
      if |args| != 6 { return; }
      var h1 := ParseNat(args[2]);
      var h2 := ParseNat(args[3]);
      var m := ParseNat(args[4]);
      var k := ParseNat(args[5]);
      if h1 > 0xffffffffffffffff || h2 > 0xffffffffffffffff || m == 0 || m > 1000000 || k == 0 || k > 255 { return; }
      var i := 0;
      while i < k
        invariant 0 <= i <= k
      {
        var p := if args[1] == "km" then KMPosition(h1, KMStep(h2, m), m, i) else GuavaPosition(h1 as bv64, h2 as bv64, m, i);
        print NatToString(p), if i+1 < k then "," else "\n";
        i := i+1;
      }
    } else if args[1] == "rank" {
      if |args| != 3 { return; }
      var hash := ParseNat(args[2]);
      if hash >= Pow2(64) { return; }
      print NatToString(HLLIndex(hash)), ",", NatToString(HLLRank(hash)), "\n";
    }
  }
}
