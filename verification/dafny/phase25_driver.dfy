include "stats.dfy"

module Phase25DiffDriver {
  import opened StatsModel

  function ParseNat(s: string): nat {
    if |s| == 0 then 0 else
      var c := s[|s|-1] as int;
      10*ParseNat(s[..|s|-1]) + if 48 <= c <= 57 then (c-48) as nat else 0
  }

  function ParseInt(s: string): int {
    if |s| > 0 && s[0] == '-' then -(ParseNat(s[1..]) as int) else ParseNat(s) as int
  }

  function NatToString(n: nat): string
    decreases n
  {
    if n < 10 then [(n+48) as char]
    else NatToString(n/10)+[((n%10)+48) as char]
  }

  function IntToString(x: int): string {
    if x < 0 then "-"+NatToString((-x) as nat) else NatToString(x as nat)
  }

  method Main(args: seq<string>) {
    if |args| < 4 { return; }
    var n := ParseNat(args[2]);
    var scale := ParseNat(args[3]);
    if n == 0 || n > 9 || scale == 0 || scale > 4 || |args| < n+4 { return; }
    var values: seq<int> := [];
    var i := 0;
    while i < n
      invariant 0 <= i <= n
      invariant |values| == i
      invariant Sorted(values)
    {
      var value := ParseInt(args[i+4]);
      if i > 0 && value < values[i-1] { return; }
      values := values+[value];
      i := i+1;
    }
    var index := 0;
    while index <= scale
      invariant 0 <= index <= scale+1
      invariant |values| == n
      invariant Sorted(values)
    {
      var fraction := Type7Fraction(values,scale,index);
      print IntToString(fraction.0), "/", NatToString(fraction.1), "\n";
      index := index+1;
    }
  }
}
