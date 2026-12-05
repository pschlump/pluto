// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for Phase 5 Dafny models
// (PriorityQueueModel, MultiwayPQModel, StablePQModel, MinMaxPQModel,
// and IndexPQModel).

include "priority_queue.dfy"
include "multiway_pq.dfy"
include "stable_pq.dfy"
include "min_max_pq.dfy"
include "index_pq.dfy"

module Phase5DiffDriver {
  import PQ = PriorityQueueModel
  import MPQ = MultiwayPQModel
  import SPQ = StablePQModel
  import MMPQ = MinMaxPQModel
  import IPQ = IndexPQModel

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
      if i > 0 { print ","; }
      print s[i];
      i := i + 1;
    }
  }

  method RunPQ(args: seq<string>) {
    var q := new PQ.PriorityQueue();
    var idx := 2;
    var first := true;
    while idx < |args|
      invariant q.h.Valid() && fresh(q.h)
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx < |args| {
        q.Insert(ParseInt(args[idx]));
        idx := idx + 1;
      } else if op == "p" {
        var v, ok := q.Pop();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "k" {
        var (v, ok) := q.Peek();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "u" && idx + 1 < |args| {
        var ok := q.UpdatePriority(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        if !first { print ";"; }
        first := false;
        print if ok then "1" else "0";
      } else if op == "d" && idx < |args| {
        var v, ok := q.Delete(ParseInt(args[idx]));
        idx := idx + 1;
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "a" {
        var out := q.All();
        if !first { print ";"; }
        first := false;
        print "[";
        PrintInts(out);
        print "]";
      } else if op == "t" {
        q.Truncate();
      }
    }
    print "\n";
  }

  method RunMPQ(args: seq<string>) {
    if |args| < 3 { return; }
    var d := ParseInt(args[2]);
    if d < 2 { return; }
    var h := new MPQ.DHeap(d);
    var idx := 3;
    var first := true;
    while idx < |args|
      invariant h.Valid()
      decreases |args| - idx
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx < |args| {
        h.Push(ParseInt(args[idx]));
        idx := idx + 1;
      } else if op == "p" {
        var v, ok := h.Pop();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "k" {
        var (v, ok) := h.Peek();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "f" && idx + 1 < |args| {
        var ok := h.Fix(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        if !first { print ";"; }
        first := false;
        print if ok then "1" else "0";
      } else if op == "d" && idx < |args| {
        var v, ok := h.Delete(ParseInt(args[idx]));
        idx := idx + 1;
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "h" && idx < |args| {
        var cnt := ParseInt(args[idx]);
        idx := idx + 1;
        var batch: seq<int> := [];
        var j := 0;
        while j < cnt && idx < |args|
          invariant idx <= |args|
          decreases |args| - idx
        {
          batch := batch + [ParseInt(args[idx])];
          idx := idx + 1;
          j := j + 1;
        }
        h.AppendAndHeapify(batch);
      } else if op == "t" {
        h.Truncate();
      }
    }
    print "\n";
  }

  method RunSPQ(args: seq<string>) {
    var q := new SPQ.StablePQ();
    var idx := 2;
    var first := true;
    while idx < |args|
      invariant q.Valid()
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx < |args| {
        q.Insert(ParseInt(args[idx]));
        idx := idx + 1;
      } else if op == "p" {
        var it, ok := q.Pop();
        if !first { print ";"; }
        first := false;
        if ok { print it.key, ":", it.stamp; } else { print "_"; }
      } else if op == "a" {
        var out := q.All();
        if !first { print ";"; }
        first := false;
        print "[";
        var j := 0;
        while j < |out| {
          if j > 0 { print ","; }
          print out[j].key, ":", out[j].stamp;
          j := j + 1;
        }
        print "]";
      } else if op == "t" {
        q.Truncate();
      }
    }
    print "\n";
  }

  method RunMMPQ(args: seq<string>) {
    if |args| < 3 { return; }
    var limit := ParseInt(args[2]);
    var q: MMPQ.MinMaxPQ;
    if limit > 0 {
      q := new MMPQ.MinMaxPQ.Bounded(limit);
    } else {
      q := new MMPQ.MinMaxPQ.Unbounded();
    }
    var idx := 3;
    var first := true;
    while idx < |args|
      invariant q.Valid()
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx < |args| {
        q.Push(ParseInt(args[idx]));
        idx := idx + 1;
      } else if op == "pmin" {
        var v, ok := q.PopMin();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "pmax" {
        var v, ok := q.PopMax();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "kmin" {
        var (v, ok) := q.PeekMin();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "kmax" {
        var (v, ok) := q.PeekMax();
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "c" {
        q.Clear();
      }
    }
    print "\n";
  }

  method RunIPQ(args: seq<string>) {
    if |args| < 3 { return; }
    var cap := ParseInt(args[2]);
    if cap < 1 { return; }
    var q := new IPQ.IndexPQ(cap);
    var idx := 3;
    var first := true;
    while idx < |args|
      invariant q.Valid()
    {
      var op := args[idx];
      idx := idx + 1;
      if op == "i" && idx + 1 < |args| {
        var ok := q.Insert(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        if !first { print ";"; }
        first := false;
        print if ok then "1" else "0";
      } else if op == "c" && idx + 1 < |args| {
        var ok := q.Change(ParseInt(args[idx]), ParseInt(args[idx + 1]));
        idx := idx + 2;
        if !first { print ";"; }
        first := false;
        print if ok then "1" else "0";
      } else if op == "d" && idx < |args| {
        var ok := q.Delete(ParseInt(args[idx]));
        idx := idx + 1;
        if !first { print ";"; }
        first := false;
        print if ok then "1" else "0";
      } else if op == "p" {
        var k, v, ok := q.Pop();
        if !first { print ";"; }
        first := false;
        if ok { print k, ":", v; } else { print "_"; }
      } else if op == "k" {
        var (k, v, ok) := q.Peek();
        if !first { print ";"; }
        first := false;
        if ok { print k, ":", v; } else { print "_"; }
      } else if op == "v" && idx < |args| {
        var (v, ok) := q.Value(ParseInt(args[idx]));
        idx := idx + 1;
        if !first { print ";"; }
        first := false;
        if ok { print v; } else { print "_"; }
      } else if op == "a" {
        var ks, vs := q.All();
        if !first { print ";"; }
        first := false;
        print "[";
        var j := 0;
        while j < |ks| {
          if j > 0 { print ","; }
          print ks[j], ":", vs[j];
          j := j + 1;
        }
        print "]";
      } else if op == "t" {
        q.Truncate();
      }
    }
    print "\n";
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var mode := args[1];
    if mode == "pq" {
      RunPQ(args);
    } else if mode == "mpq" {
      RunMPQ(args);
    } else if mode == "spq" {
      RunSPQ(args);
    } else if mode == "mmpq" {
      RunMMPQ(args);
    } else if mode == "ipq" {
      RunIPQ(args);
    }
  }
}
