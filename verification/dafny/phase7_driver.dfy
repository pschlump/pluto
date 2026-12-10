// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for the Phase 7 Dafny models
// (BinarySearchSTModel, FenwickModel, SegmentTreeModel,
// SparseVectorModel, RangesModel, RangeSetModel, RangeMapModel).
//
// Usage — every result is one token, tokens are joined by ";", and a
// lookup that fails prints "_":
//   phase7_driver st <op>...      binary search symbol table:
//                                    p k v | g k | d k | c k | mn | mx | dh | dt | t |
//                                    lo k | hi k | fl k | ce k | rk k | ai i |
//                                    sp lo hi | cr lo hi | dr lo hi | df m |
//                                    va L | vb L | vr lo hi L | al | n
//                                  (Put, Get, Delete, Contains, FindMin, FindMax,
//                                   DeleteAtHead, DeleteAtTail, Truncate, Lower,
//                                   Higher, Floor, Ceil, Rank, AtIndex, Span,
//                                   CountRange, DeleteRange, DeleteFunc where the
//                                   key and value sum to a multiple of m, All while
//                                   key <= L, Backward while key >= L, Range while
//                                   key <= L, every entry, Len)
//   phase7_driver fw <n> <op>...  Fenwick tree of n zeros
//   phase7_driver fwf <c> <v1..vc> <op>...   ... built From c values
//                                    a i d | s i | r lo hi | v i | e i v | n | m
//                                  (Add, Sum, RangeSum, Value, Set, Len, IsEmpty)
//   phase7_driver sg <c> <v1..vc> <op>...    segment tree over c values (sum):
//                                    u i v | q lo hi | v i | n | m
//   phase7_driver sv <d> <op>...  two sparse vectors x, y of dimension d:
//                                    px i v | py i v | gx i | gy i | zx | zy |
//                                    dnx | dny | dt v1..vd | ds | sc a | pl | ax a |
//                                    sx a | sy a | cl
//                                  (Put, Get, NNz, Dense, Dot with a dense vector,
//                                   DotSparse, Scale, Plus, Axpy with the other vector
//                                   and with a vector as its own operand, Clone)
//   phase7_driver rg <K a b> <K a b> <v>   two ranges and a point (see below)
//   phase7_driver cs <lo> <hi> <K a b> <op>...   contiguous set over the domain
//                                    lo..hi: e | l | c v | r v | a L | g
//                                  (IsEmpty, Len, Contains, Rank, All while v <= L,
//                                   the canonical range)
//   phase7_driver rs <op>...      range set: a K a b | r K a b | c v | rc v |
//                                    e K a b | l | n | m
//                                  (Add, Remove, Contains, RangeContaining,
//                                   Encloses, every range, Len, IsEmpty)
//   phase7_driver rm <op>...      range map: p K a b v | r K a b | g v | rc v |
//                                    l | n | m
//                                  (Put, Remove, Get, RangeContaining, every
//                                   entry, Len, IsEmpty)
//
// A range is written K a b, by kind: C [a,b], H [a,b), J (a,b], O (a,b),
// G [a,+inf), g (a,+inf), L (-inf,b], l (-inf,b), A (-inf,+inf).  Its ends
// are clamped to the mode's domain (Go's SignedDomain[int], or lo..hi for
// cs); a range the validating constructors reject is not an operation (Go
// panics on it).  For a set or a map an empty range is skipped too, as Go
// returns early.  Printed ranges are [3,7), (-inf,7], [3,+inf),
// (-inf,+inf).  For rg the tokens are e<><> (each empty), c<><> (each holds
// v), n<><> (each encloses the other), k<> (connected), i (the
// intersection, or x when disconnected), s (the span), q<> (equal).

include "binary_search_st.dfy"
include "fenwick_tree.dfy"
include "segment_tree.dfy"
include "sparse_vector.dfy"
include "range_map.dfy"

module Phase7DiffDriver {
  import ST = BinarySearchSTModel
  import FW = FenwickModel
  import SG = SegmentTreeModel
  import SV = SparseVectorModel
  import RG = RangesModel
  import RS = RangeSetModel
  import RM = RangeMapModel
  import SP = PlutoSpecs

  // Go's SignedDomain[int]: the ends of a test's ranges are clamped to it.
  const INT_DOMAIN: RG.Dom := RG.Dom(-9223372036854775808, 9223372036854775807)

  lemma IntDomainOK()
    ensures RG.DomOK(INT_DOMAIN)
  {
  }

  // -------------------------------------------------------------------------
  // Arguments
  // -------------------------------------------------------------------------

  function ParseInt(s: string): int {
    if |s| == 0 then 0
    else if s[0] == '-' then -ParseNat(s[1..], 0)
    else ParseNat(s, 0)
  }

  function ParseNat(s: string, acc: int): int
    decreases |s|
  {
    if |s| == 0 then acc
    else
      var d := (s[0] as int) - ('0' as int);
      if 0 <= d <= 9 then ParseNat(s[1..], acc * 10 + d)
      else acc
  }

  // c ints from args[at..at+c).
  method ParseSeq(args: seq<string>, at: int, c: int) returns (s: seq<int>)
    requires 0 <= at <= at + c <= |args|
    ensures |s| == c
  {
    s := [];
    var i := 0;
    while i < c
      invariant 0 <= i <= c
      invariant |s| == i
      decreases c - i
    {
      s := s + [ParseInt(args[at + i])];
      i := i + 1;
    }
  }

  // The value, or the domain's end it lies beyond.
  function Clamp(v: int, dm: RG.Dom): int {
    if v < dm.min then dm.min else if v > dm.max then dm.max else v
  }

  lemma ClampInDom(v: int, dm: RG.Dom)
    requires RG.DomOK(dm)
    ensures RG.InDom(dm, Clamp(v, dm))
  {
  }

  // A range of kind K with ends clamped to dm; ok when the validating
  // constructors accept it.
  method ParseRange(kind: string, a: int, b: int, dm: RG.Dom, o: SP.NaturalOrder) returns (r: RG.R, ok: bool)
    requires RG.DomOK(dm)
    ensures ok ==> RG.BoundOK(r, SP.CmpInt) && RG.BoundOK(r, o.Compare) && RG.EndpointsInDom(r, dm)
  {
    SP.NaturalOrderIsCmpInt(o);
    SP.CmpIntIsTotalOrder();
    ClampInDom(a, dm);
    ClampInDom(b, dm);
    var lo := Clamp(a, dm);
    var hi := Clamp(b, dm);
    r := RG.All(SP.CmpInt);
    ok := true;
    var openLower := kind == "J" || kind == "O";
    var openUpper := kind == "H" || kind == "O";
    if kind == "C" || kind == "H" || kind == "J" || kind == "O" {
      if lo > hi || (lo == hi && openLower && openUpper) {
        ok := false;
      } else {
        if kind == "C" {
          r := RG.Closed(SP.CmpInt, lo, hi);
        } else if kind == "H" {
          r := RG.ClosedOpen(SP.CmpInt, lo, hi);
        } else if kind == "J" {
          r := RG.OpenClosed(SP.CmpInt, lo, hi);
        } else {
          r := RG.Open(SP.CmpInt, lo, hi);
        }
        RG.MakeRangeSpec(SP.CmpInt, lo, openLower, true, hi, openUpper, true);
      }
    } else if kind == "G" {
      r := RG.AtLeast(SP.CmpInt, lo);
      RG.MakeRangeSpec(SP.CmpInt, lo, false, true, 0, false, false);
    } else if kind == "g" {
      r := RG.GreaterThan(SP.CmpInt, lo);
      RG.MakeRangeSpec(SP.CmpInt, lo, true, true, 0, false, false);
    } else if kind == "L" {
      r := RG.AtMost(SP.CmpInt, hi);
      RG.MakeRangeSpec(SP.CmpInt, 0, false, false, hi, false, true);
    } else if kind == "l" {
      r := RG.LessThan(SP.CmpInt, hi);
      RG.MakeRangeSpec(SP.CmpInt, 0, false, false, hi, true, true);
    } else if kind == "A" {
      RG.MakeRangeSpec(SP.CmpInt, 0, false, false, 0, false, false);
    } else {
      ok := false;
    }
  }

  // -------------------------------------------------------------------------
  // Printing
  // -------------------------------------------------------------------------

  // Prints the ";" separator between results.
  method Sep(first: bool) {
    if !first {
      print ";";
    }
  }

  method PrintFlag(ok: bool) {
    if ok {
      print 1;
    } else {
      print 0;
    }
  }

  // Prints v, or "_" when not found.
  method PrintValue(v: int, found: bool) {
    if found {
      print v;
    } else {
      print "_";
    }
  }

  // Prints "k:v", or "_" when not found.
  method PrintPair(k: int, v: int, found: bool) {
    if found {
      print k, ":", v;
    } else {
      print "_";
    }
  }

  method PrintInts(xs: seq<int>) {
    print "[";
    var i := 0;
    while i < |xs|
      invariant 0 <= i <= |xs|
      decreases |xs| - i
    {
      if i > 0 {
        print ",";
      }
      print xs[i];
      i := i + 1;
    }
    print "]";
  }

  method PrintEntries(keys: seq<int>, vals: seq<int>)
    requires |keys| == |vals|
  {
    print "[";
    var i := 0;
    while i < |keys|
      invariant 0 <= i <= |keys|
      decreases |keys| - i
    {
      if i > 0 {
        print ",";
      }
      print keys[i], ":", vals[i];
      i := i + 1;
    }
    print "]";
  }

  // A range as its bounds read: [3,7), (3,7], (-inf,7], [3,+inf), (-inf,+inf).
  method PrintRange(r: RG.R) {
    if r.hasLower {
      if r.lowerOpen {
        print "(";
      } else {
        print "[";
      }
      print r.lower;
    } else {
      print "(-inf";
    }
    print ",";
    if r.hasUpper {
      print r.upper;
      if r.upperOpen {
        print ")";
      } else {
        print "]";
      }
    } else {
      print "+inf)";
    }
  }

  // A sequence of ranges, comma-separated without brackets.
  method PrintRanges(rs: seq<RG.R>) {
    var i := 0;
    while i < |rs|
      invariant 0 <= i <= |rs|
      decreases |rs| - i
    {
      if i > 0 {
        print ",";
      }
      PrintRange(rs[i]);
      i := i + 1;
    }
  }

  method PrintMapped(es: seq<RM.E>) {
    var i := 0;
    while i < |es|
      invariant 0 <= i <= |es|
      decreases |es| - i
    {
      if i > 0 {
        print ",";
      }
      PrintRange(es[i].rng);
      print ":", es[i].val;
      i := i + 1;
    }
  }

  // -------------------------------------------------------------------------
  // The modes
  // -------------------------------------------------------------------------

  // The binary search symbol table.
  method RunST(args: seq<string>, o: SP.NaturalOrder) {
    SP.NaturalOrderIsTotalOrder(o);
    ST.IsCmpIffTotalOrder(o.Compare);
    var st := new ST.ST(o);
    var idx := 2;
    var first := true;
    while idx < |args|
      invariant st.Valid()
      invariant ST.IsCmp(o.Compare)
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "p" && idx + 1 < |args| {
        st.Put(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
      } else if op == "g" && idx < |args| {
        var v, f, gi := st.Get(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "g";
        PrintValue(v, f);
      } else if op == "d" && idx < |args| {
        var f, gi := st.Delete(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "d";
        PrintFlag(f);
      } else if op == "c" && idx < |args| {
        var f, gi := st.Contains(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "c";
        PrintFlag(f);
      } else if op == "mn" {
        var k, v, f := st.FindMin();
        Sep(first);
        first := false;
        print "n";
        PrintPair(k, v, f);
      } else if op == "mx" {
        var k, v, f := st.FindMax();
        Sep(first);
        first := false;
        print "x";
        PrintPair(k, v, f);
      } else if op == "dh" {
        var f := st.DeleteAtHead();
        Sep(first);
        first := false;
        print "h";
        PrintFlag(f);
      } else if op == "dt" {
        var f := st.DeleteAtTail();
        Sep(first);
        first := false;
        print "t";
        PrintFlag(f);
      } else if op == "t" {
        st.Truncate();
      } else if (op == "lo" || op == "fl" || op == "ce") && idx < |args| {
        // The lookups all answer "key: value, or nothing".
        var k, v, f, gi := st.Lower(ParseInt(args[idx]));
        if op == "fl" {
          k, v, f, gi := st.Floor(ParseInt(args[idx]));
        } else if op == "ce" {
          k, v, f, gi := st.Ceil(ParseInt(args[idx]));
        }
        idx := idx + 1;
        Sep(first);
        first := false;
        if op == "lo" {
          print "L";
        } else if op == "fl" {
          print "F";
        } else {
          print "C";
        }
        PrintPair(k, v, f);
      } else if op == "hi" && idx < |args| {
        var k, v, f, gi, gp := st.Higher(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "H";
        PrintPair(k, v, f);
      } else if op == "rk" && idx < |args| {
        var rank, f, gi := st.Rank(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "R", rank, ":";
        PrintFlag(f);
      } else if op == "ai" && idx < |args| {
        var k, v, f := st.AtIndex(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "A";
        PrintPair(k, v, f);
      } else if op == "sp" && idx + 1 < |args| {
        var a, b, gj := st.Span(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "S", a, ":", b;
      } else if op == "cr" && idx + 1 < |args| {
        var n := st.CountRange(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "N", n;
      } else if op == "dr" && idx + 1 < |args| {
        var deleted, ga, ge := st.DeleteRange(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "D", deleted;
      } else if op == "df" && idx < |args| {
        var m := ParseInt(args[idx]);
        idx := idx + 1;
        var deleted := false;
        if m != 0 {
          deleted := st.DeleteFunc((k: int, v: int) => (k + v) % m == 0);
        }
        Sep(first);
        first := false;
        print "X";
        PrintFlag(deleted);
      } else if (op == "va" || op == "vb") && idx < |args| {
        var limit := ParseInt(args[idx]);
        idx := idx + 1;
        var takeAll := new ST.KeyAtMost(limit);
        var completed, count := st.All(takeAll);
        if op == "vb" {
          var takeHigh := new ST.KeyAtLeast(limit);
          completed, count := st.Backward(takeHigh);
        }
        Sep(first);
        first := false;
        if op == "va" {
          print "U";
        } else {
          print "W";
        }
        PrintFlag(completed);
        print ":", count;
      } else if op == "vr" && idx + 2 < |args| {
        var takeLow := new ST.KeyAtMost(ParseInt(args[idx + 2]));
        var completed, count, ga, ge := st.Range(ParseInt(args[idx]), ParseInt(args[idx + 1]), takeLow);
        idx := idx + 3;
        Sep(first);
        first := false;
        print "V";
        PrintFlag(completed);
        print ":", count;
      } else if op == "al" {
        Sep(first);
        first := false;
        assert |st.keys| == |st.vals|;
        print "T";
        PrintEntries(st.keys, st.vals);
      } else if op == "n" {
        Sep(first);
        first := false;
        print "l", st.Len();
      }
    }
    print "\n";
  }

  // The Fenwick tree: fw n (n zeros) or fwf c v1..vc (built From).
  method RunFW(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var ft: FW.Fenwick;
    var idx := 3;
    if args[1] == "fwf" {
      var c := ParseInt(args[2]);
      if c < 1 || c + 3 > |args| {
        return;
      }
      var d := ParseSeq(args, 3, c);
      ft := new FW.Fenwick.From(d);
      idx := 3 + c;
    } else {
      var n := ParseInt(args[2]);
      if n < 1 {
        return;
      }
      ft := new FW.Fenwick(n);
    }
    var first := true;
    while idx < |args|
      invariant ft.Valid()
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "a" && idx + 1 < |args| {
        var ok := ft.Add(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "a";
        PrintFlag(ok);
      } else if op == "s" && idx < |args| {
        var rv := ft.Sum(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "s", rv;
      } else if op == "r" && idx + 1 < |args| {
        var rv, ok := ft.RangeSum(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "r", rv, ":";
        PrintFlag(ok);
      } else if op == "v" && idx < |args| {
        var rv, ok := ft.Value(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "v", rv, ":";
        PrintFlag(ok);
      } else if op == "e" && idx + 1 < |args| {
        var ok := ft.Set(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "e";
        PrintFlag(ok);
      } else if op == "n" {
        Sep(first);
        first := false;
        print "n", ft.Len();
      } else if op == "m" {
        Sep(first);
        first := false;
        print "m";
        PrintFlag(ft.IsEmpty());
      }
    }
    print "\n";
  }

  // The segment tree over c values.
  method {:vcs_split_on_every_assert} RunSG(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var c := ParseInt(args[2]);
    if c < 1 || c + 3 > |args| {
      return;
    }
    var d := ParseSeq(args, 3, c);
    var mon := new SG.SumMonoid();
    SG.SumMonoidIsMonoid(mon);
    var st := new SG.SegmentTree.From(d, mon);
    var idx := 3 + c;
    var first := true;
    while idx < |args|
      invariant st.Valid()
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "u" && idx + 1 < |args| {
        var ok := st.Update(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "u";
        PrintFlag(ok);
      } else if op == "q" && idx + 1 < |args| {
        var rv, ok := st.Query(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        print "q", rv, ":";
        PrintFlag(ok);
      } else if op == "v" && idx < |args| {
        var rv, ok := st.Value(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "v", rv, ":";
        PrintFlag(ok);
      } else if op == "n" {
        Sep(first);
        first := false;
        print "n", st.Len();
      } else if op == "m" {
        Sep(first);
        first := false;
        print "m";
        PrintFlag(st.IsEmpty());
      }
    }
    print "\n";
  }

  // Two sparse vectors x, y of dimension d.
  method RunSV(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var d := ParseInt(args[2]);
    if d < 1 {
      return;
    }
    var x := new SV.Vec(d);
    var y := new SV.Vec(d);
    var idx := 3;
    var first := true;
    while idx < |args|
      invariant x.Inv() && y.Inv()
      invariant x != y
      invariant x.d == d && y.d == d
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if (op == "px" || op == "py") && idx + 1 < |args| {
        var ok := false;
        if op == "px" {
          ok := x.Put(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        } else {
          ok := y.Put(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        }
        idx := idx + 2;
        Sep(first);
        first := false;
        print op;
        PrintFlag(ok);
      } else if (op == "gx" || op == "gy") && idx < |args| {
        var rv, ok := x.Get(ParseInt(args[idx]));
        if op == "gy" {
          rv, ok := y.Get(ParseInt(args[idx]));
        }
        idx := idx + 1;
        Sep(first);
        first := false;
        print op, rv, ":";
        PrintFlag(ok);
      } else if op == "zx" {
        Sep(first);
        first := false;
        print "zx", x.NNz();
      } else if op == "zy" {
        Sep(first);
        first := false;
        print "zy", y.NNz();
      } else if op == "dnx" {
        Sep(first);
        first := false;
        var dense := x.Dense();
        print "x";
        PrintInts(dense);
      } else if op == "dny" {
        Sep(first);
        first := false;
        var dense := y.Dense();
        print "y";
        PrintInts(dense);
      } else if op == "dt" && idx + d <= |args| {
        var dense := ParseSeq(args, idx, d);
        idx := idx + d;
        var sum := x.Dot(dense);
        Sep(first);
        first := false;
        print "t", sum;
      } else if op == "ds" {
        var sum := x.DotSparse(y);
        Sep(first);
        first := false;
        print "s", sum;
      } else if op == "sc" && idx < |args| {
        var r := x.Scale(ParseInt(args[idx]));
        idx := idx + 1;
        var dense := r.Dense();
        Sep(first);
        first := false;
        print "c";
        PrintInts(dense);
      } else if op == "pl" {
        var r := x.Plus(y);
        var dense := r.Dense();
        Sep(first);
        first := false;
        print "p";
        PrintInts(dense);
      } else if op == "ax" && idx < |args| {
        x.Axpy(ParseInt(args[idx]), y);
        idx := idx + 1;
        var dense := x.Dense();
        Sep(first);
        first := false;
        print "a";
        PrintInts(dense);
      } else if (op == "sx" || op == "sy") && idx < |args| {
        // A vector as its own operand: v ← v + α·v.
        if op == "sx" {
          x.Axpy(ParseInt(args[idx]), x);
        } else {
          y.Axpy(ParseInt(args[idx]), y);
        }
        idx := idx + 1;
        var dense := x.Dense();
        if op == "sy" {
          dense := y.Dense();
        }
        Sep(first);
        first := false;
        print op;
        PrintInts(dense);
      } else if op == "cl" {
        var r := x.Clone();
        var dense := r.Dense();
        Sep(first);
        first := false;
        print "l";
        PrintInts(dense);
      }
    }
    print "\n";
  }

  // Two ranges and a point.
  method RunRG(args: seq<string>, o: SP.NaturalOrder) {
    if |args| < 9 {
      return;
    }
    IntDomainOK();
    var a, oka := ParseRange(args[2], ParseInt(args[3]), ParseInt(args[4]), INT_DOMAIN, o);
    var b, okb := ParseRange(args[5], ParseInt(args[6]), ParseInt(args[7]), INT_DOMAIN, o);
    var v := ParseInt(args[8]);
    if !oka || !okb {
      print "x\n";
      return;
    }
    SP.CmpIntIsTotalOrder();
    print "e";
    PrintFlag(RG.RangeIsEmpty(a, SP.CmpInt));
    PrintFlag(RG.RangeIsEmpty(b, SP.CmpInt));
    print ";c";
    PrintFlag(RG.RangeContains(a, SP.CmpInt, v));
    PrintFlag(RG.RangeContains(b, SP.CmpInt, v));
    print ";n";
    PrintFlag(RG.Encloses(a, b, SP.CmpInt));
    PrintFlag(RG.Encloses(b, a, SP.CmpInt));
    print ";k";
    PrintFlag(RG.IsConnected(a, b, SP.CmpInt));
    print ";i";
    if RG.IsConnected(a, b, SP.CmpInt) {
      PrintRange(RG.Intersection(a, b, SP.CmpInt));
    } else {
      print "x";
    }
    print ";s";
    PrintRange(RG.Span(a, b, SP.CmpInt));
    print ";q";
    PrintFlag(RG.Equal(a, b, SP.CmpInt));
    print "\n";
  }

  // NewContiguousSet, for the natural ordering: the one Go's
  // natural-key constructors install.
  method {:vcs_split_on_every_assert} NewSet(value: RG.R, dm: RG.Dom, o: SP.NaturalOrder) returns (cs: RG.ContiguousSet)
    requires RG.DomOK(dm)
    requires RG.BoundOK(value, o.Compare) && RG.EndpointsInDom(value, dm)
    ensures cs.Inv()
    ensures cs.dm == dm && cs.value == value
  {
    RG.NaturalOrderMatchesDom(dm, o);
    cs := new RG.ContiguousSet(value, dm, o);
  }

  // The contiguous set of a range over the domain lo..hi.
  method {:vcs_split_on_every_assert} RunCS(args: seq<string>, o: SP.NaturalOrder) {
    if |args| < 7 {
      return;
    }
    var lo := ParseInt(args[2]);
    var hi := ParseInt(args[3]);
    if lo > 0 || hi < 0 || RG.MAXU64 < hi - lo {
      return;
    }
    var dm := RG.Dom(lo, hi);
    assert RG.DomOK(dm);
    var value, ok := ParseRange(args[4], ParseInt(args[5]), ParseInt(args[6]), dm, o);
    if !ok {
      print "x\n";
      return;
    }
    var cs := NewSet(value, dm, o);
    var idx := 7;
    var first := true;
    while idx < |args|
      invariant cs.Inv()
      invariant cs.dm == dm
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "e" {
        Sep(first);
        first := false;
        print "e";
        PrintFlag(cs.IsEmpty());
      } else if op == "l" {
        var n, lok := cs.Len();
        Sep(first);
        first := false;
        print "l", n, ":";
        PrintFlag(lok);
      } else if op == "g" {
        Sep(first);
        first := false;
        print "g";
        PrintRange(cs.canonical);
      } else if op == "c" && idx < |args| {
        var rv := cs.Contains(Clamp(ParseInt(args[idx]), dm));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "c";
        PrintFlag(rv);
      } else if op == "r" && idx < |args| {
        ClampInDom(ParseInt(args[idx]), dm);
        var rank, rok := cs.Rank(Clamp(ParseInt(args[idx]), dm));
        idx := idx + 1;
        Sep(first);
        first := false;
        print "r", rank, ":";
        PrintFlag(rok);
      } else if op == "a" && idx < |args| {
        var takeLow := new RG.ValueAtMost(Clamp(ParseInt(args[idx]), dm));
        var completed, count := cs.All(takeLow);
        idx := idx + 1;
        Sep(first);
        first := false;
        print "a";
        PrintFlag(completed);
        print ":", count;
      }
    }
    print "\n";
  }

  // The range set.
  method RunRS(args: seq<string>, o: SP.NaturalOrder) {
    IntDomainOK();
    SP.CmpIntIsTotalOrder();
    var rs: seq<RG.R> := [];
    RS.StoredIntro(true, [], SP.CmpInt);
    var idx := 2;
    var first := true;
    while idx < |args|
      invariant RS.Stored(rs, SP.CmpInt)
      invariant SP.IsTotalOrder(SP.CmpInt)
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if (op == "a" || op == "r" || op == "e") && idx + 2 < |args| {
        var value, ok := ParseRange(args[idx], ParseInt(args[idx + 1]), ParseInt(args[idx + 2]), INT_DOMAIN, o);
        idx := idx + 3;
        if ok && (op == "e" || !RG.RangeIsEmpty(value, SP.CmpInt)) {
          if op == "a" {
            rs := RS.Add(rs, SP.CmpInt, value);
          } else if op == "r" {
            rs := RS.Remove(rs, SP.CmpInt, value);
          } else {
            var yes := RS.EnclosesAny(rs, SP.CmpInt, value);
            Sep(first);
            first := false;
            print "e";
            PrintFlag(yes);
          }
        }
      } else if (op == "c" || op == "rc") && idx < |args| {
        var r, found := RS.RangeContaining(rs, SP.CmpInt, ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        if op == "c" {
          print "c";
          PrintFlag(found);
        } else {
          print "r";
          if found {
            PrintRange(r);
          } else {
            print "x";
          }
        }
      } else if op == "l" {
        Sep(first);
        first := false;
        print "l[";
        PrintRanges(rs);
        print "]";
      } else if op == "n" {
        Sep(first);
        first := false;
        print "n", |rs|;
      } else if op == "m" {
        Sep(first);
        first := false;
        print "m";
        PrintFlag(|rs| == 0);
      }
    }
    print "\n";
  }

  // The range map.
  method RunRM(args: seq<string>, o: SP.NaturalOrder) {
    IntDomainOK();
    SP.CmpIntIsTotalOrder();
    var es: seq<RM.E> := [];
    RM.StoredMEmpty(SP.CmpInt);
    var idx := 2;
    var first := true;
    while idx < |args|
      invariant RM.StoredM(es, SP.CmpInt)
      invariant SP.IsTotalOrder(SP.CmpInt)
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if (op == "p" && idx + 3 < |args|) || (op == "r" && idx + 2 < |args|) {
        var value, ok := ParseRange(args[idx], ParseInt(args[idx + 1]), ParseInt(args[idx + 2]), INT_DOMAIN, o);
        idx := idx + 3;
        var mapped := 0;
        if op == "p" {
          mapped := ParseInt(args[idx]);
          idx := idx + 1;
        }
        if ok && !RG.RangeIsEmpty(value, SP.CmpInt) {
          if op == "p" {
            es := RM.PutM(es, SP.CmpInt, value, mapped);
          } else {
            es := RM.RemoveM(es, SP.CmpInt, value);
          }
        }
      } else if (op == "g" || op == "rc") && idx < |args| {
        var rng, mapped, found := RM.RangeContainingM(es, SP.CmpInt, ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        if op == "g" {
          print "g";
          PrintValue(mapped, found);
        } else {
          print "r";
          if found {
            PrintRange(rng);
            print ":", mapped;
          } else {
            print "x";
          }
        }
      } else if op == "l" {
        Sep(first);
        first := false;
        print "l[";
        PrintMapped(es);
        print "]";
      } else if op == "n" {
        Sep(first);
        first := false;
        print "n", |es|;
      } else if op == "m" {
        Sep(first);
        first := false;
        print "m";
        PrintFlag(|es| == 0);
      }
    }
    print "\n";
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var mode := args[1];
    var o := new SP.NaturalOrder();
    if mode == "st" {
      RunST(args, o);
    } else if mode == "fw" || mode == "fwf" {
      RunFW(args);
    } else if mode == "sg" {
      RunSG(args);
    } else if mode == "sv" {
      RunSV(args);
    } else if mode == "rg" {
      RunRG(args, o);
    } else if mode == "cs" {
      RunCS(args, o);
    } else if mode == "rs" {
      RunRS(args, o);
    } else if mode == "rm" {
      RunRM(args, o);
    }
  }
}
