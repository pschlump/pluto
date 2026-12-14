include "numerical_geometry.dfy"

module Phase26DiffDriver {
  import opened NumericalGeometry

  function ParseNat(s: string): nat {
    if |s| == 0 then 0 else
      var c := s[|s|-1] as int;
      10*ParseNat(s[..|s|-1])+if 48 <= c <= 57 then (c-48) as nat else 0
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
    if |args| < 2 { return; }
    if args[1] == "conv" {
      if |args| < 4 { return; }
      var n := ParseNat(args[2]);
      var m := ParseNat(args[3]);
      if n == 0 || m == 0 || n > 8 || m > 8 || |args| != n+m+4 { return; }
      var a: seq<int> := [];
      var b: seq<int> := [];
      var i := 0;
      while i < n+m
        invariant 0 <= i <= n+m
        invariant |a| == if i < n then i else n
        invariant |b| == if i < n then 0 else i-n
      {
        if i < n { a := a+[ParseInt(args[i+4])]; }
        else { b := b+[ParseInt(args[i+4])]; }
        i := i+1;
      }
      var c := Convolution(a,b);
      i := 0;
      while i < |c|
        invariant 0 <= i <= |c|
      {
        print IntToString(c[i]), if i+1 < |c| then "," else "\n";
        i := i+1;
      }
    } else if args[1] == "pairs" {
      if |args| < 3 { return; }
      var n := ParseNat(args[2]);
      if n < 2 || n > 10 || |args| != 2*n+3 { return; }
      var points: seq<Point> := [];
      var i := 0;
      while i < n
        invariant 0 <= i <= n
        invariant |points| == i
      {
        points := points+[Point(ParseInt(args[2*i+3]),ParseInt(args[2*i+4]))];
        i := i+1;
      }
      var bestMin := Dist2(points[0],points[1]);
      var bestMax := bestMin;
      i := 0;
      while i < n
        invariant 0 <= i <= n
      {
        var j := i+1;
        while j < n
          invariant i+1 <= j <= n
        {
          var d := Dist2(points[i],points[j]);
          if d < bestMin { bestMin := d; }
          if d > bestMax { bestMax := d; }
          j := j+1;
        }
        i := i+1;
      }
      print NatToString(bestMin), ",", NatToString(bestMax), "\n";
    } else if args[1] == "interleave" {
      if |args| != 5 { return; }
      var x := ParseNat(args[2]);
      var y := ParseNat(args[3]);
      var bits := ParseNat(args[4]);
      if bits == 0 || bits > 12 || x >= Pow2(bits) || y >= Pow2(bits) { return; }
      print NatToString(Interleave(x,y,bits)), ",", NatToString(Gather(Interleave(x,y,bits),bits)), "\n";
    }
  }
}
