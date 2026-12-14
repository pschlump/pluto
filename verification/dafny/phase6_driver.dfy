// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for Phase 6 Dafny models
// (BinomialQueueModel and FibHeapModel).
//
// Usage:
//   phase6_driver bq <op>...       binomial queue: i v | w v | m | d | f | s | t
//                                    (i insert into Q, w insert into scratch W,
//                                     m merge W into Q, d DeleteMin, f FindMin,
//                                     s Slice order, t Truncate)
//   phase6_driver fh <n> <op>...   Fibonacci queue over 0..n-1:
//                                    i k v | c k v | r k v | x k | p | k | v k | t | a
//                                    (Insert, Change, DecreaseKey, Delete, Pop,
//                                     Peek, Value, Truncate, All)

include "binomial_queue.dfy"
include "fib_heap.dfy"

module Phase6DiffDriver {
  import BQ = BinomialQueueModel
  import FH = FibHeapModel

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

  method PrintInts(s: seq<int>) {
    var i := 0;
    while i < |s| {
      if i > 0 {
        print ",";
      }
      print s[i];
      i := i + 1;
    }
  }

  // Sort (value, index) pairs ascending by value, then index.  Indices are
  // pairwise distinct, so the order is total.
  method SortPairs(ks: seq<int>, vs: seq<int>) returns (out: seq<(int, int)>)
    requires |ks| == |vs|
  {
    out := [];
    var i := 0;
    while i < |ks|
      invariant 0 <= i <= |ks|
      invariant |out| == i
      decreases |ks| - i
    {
      var p := (vs[i], ks[i]);
      var j := 0;
      while j < |out| && (out[j].0 < p.0 || (out[j].0 == p.0 && out[j].1 < p.1))
        invariant 0 <= j <= |out|
        decreases |out| - j
      {
        j := j + 1;
      }
      out := out[..j] + [p] + out[j..];
      i := i + 1;
    }
  }

  method PrintPairs(ps: seq<(int, int)>) {
    var i := 0;
    while i < |ps| {
      if i > 0 {
        print ",";
      }
      print ps[i].0, ":", ps[i].1;
      i := i + 1;
    }
  }

  method RunBQ(args: seq<string>) {
    var q := new BQ.BinomialQueue();
    var w := new BQ.BinomialQueue();
    var idx := 2;
    var first := true;
    while idx < |args|
      invariant q.Valid() && w.Valid()
      invariant q != w
      invariant fresh(q) && fresh(w)
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx < |args| {
        q.Insert(ParseInt(args[idx]));
        idx := idx + 1;
      } else if op == "w" && idx < |args| {
        w.Insert(ParseInt(args[idx]));
        idx := idx + 1;
      } else if op == "m" {
        q.Merge(w);
        if !first {
          print ";";
        }
        first := false;
        print q.Len(), "/", w.Len();
      } else if op == "d" {
        var v, ok := q.DeleteMin();
        if !first {
          print ";";
        }
        first := false;
        if ok {
          print v;
        } else {
          print "_";
        }
      } else if op == "f" {
        var v, ok := q.FindMin();
        if !first {
          print ";";
        }
        first := false;
        if ok {
          print v;
        } else {
          print "_";
        }
      } else if op == "s" {
        if !first {
          print ";";
        }
        first := false;
        print "[";
        PrintInts(BQ.PreOrder(q.trees));
        print "]";
      } else if op == "t" {
        q.Truncate();
      }
    }
    print "\n";
  }

  method RunFH(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var cap := ParseInt(args[2]);
    if cap < 1 {
      return;
    }
    var q := new FH.FibPQ(cap);
    var idx := 3;
    var first := true;
    while idx < |args|
      invariant q.Valid()
      invariant fresh(q)
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx + 1 < |args| {
        var ok := q.Insert(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        if ok {
          print 1;
        } else {
          print 0;
        }
      } else if op == "c" && idx + 1 < |args| {
        var ok := q.Change(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        if ok {
          print 1;
        } else {
          print 0;
        }
      } else if op == "r" && idx + 1 < |args| {
        var ok := q.DecreaseKey(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        Sep(first);
        first := false;
        if ok {
          print 1;
        } else {
          print 0;
        }
      } else if op == "x" && idx < |args| {
        var ok := q.Delete(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        if ok {
          print 1;
        } else {
          print 0;
        }
      } else if op == "p" {
        var k, v, ok := q.Pop();
        Sep(first);
        first := false;
        if ok {
          print k, ":", v;
        } else {
          print "_";
        }
      } else if op == "k" {
        var k, v, ok := q.Peek();
        Sep(first);
        first := false;
        if ok {
          print k, ":", v;
        } else {
          print "_";
        }
      } else if op == "v" && idx < |args| {
        var (v, ok) := q.Value(ParseInt(args[idx]));
        idx := idx + 1;
        Sep(first);
        first := false;
        if ok {
          print v;
        } else {
          print "_";
        }
      } else if op == "t" {
        q.Truncate();
      } else if op == "a" {
        var ks, vs := q.All();
        var ps := SortPairs(ks, vs);
        Sep(first);
        first := false;
        print "[";
        PrintPairs(ps);
        print "]";
      }
    }
    print "\n";
  }

  // Prints the ";" separator between results.
  method Sep(first: bool) {
    if !first {
      print ";";
    }
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var mode := args[1];
    if mode == "bq" {
      RunBQ(args);
    } else if mode == "fh" {
      RunFH(args);
    }
  }
}
