// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for the verified Dafny models
// (ShellSortModel and HeapModel). Takes a mode and integer arguments on the
// command line so Go differential tests can drive identical corpora through
// both the verified Dafny models and Pluto's Go implementations.
//
// Usage:
//   driver shell <v0> <v1> ...           -> prints sorted values space-separated
//   driver heap <op> [args...] ...       -> opcodes:
//       P <x>        Push(x)
//       O            Pop()          -> prints "O:<v>:<0|1>"
//       K            Peek()         -> prints "K:<v>:<0|1>"
//       D <idx>      Delete(idx)    -> prints "D:<v>:<0|1>"
//       F <idx> <v>  Fix(idx, v)    -> prints "F:<0|1>"
//       S            Snapshot       -> prints "S:<comma-separated data>"

include "shell_sort.dfy"
include "heap.dfy"

module DiffDriver {
  import opened ShellSortModel
  import opened HeapModel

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

  method PrintSeq(s: seq<int>) {
    var i := 0;
    while i < |s| {
      if i > 0 {
        print ",";
      }
      print s[i];
      i := i + 1;
    }
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var mode := args[1];
    if mode == "shell" {
      var n := |args| - 2;
      var a := new int[n];
      var i := 0;
      while i < n {
        a[i] := ParseInt(args[i + 2]);
        i := i + 1;
      }
      ShellSort(a);
      PrintSeq(a[..]);
      print "\n";
    } else if mode == "heap" {
      var h := new IntHeap();
      var i := 2;
      while i < |args|
        invariant h.Valid()
      {
        var op := args[i];
        if op == "P" && i + 1 < |args| {
          h.Push(ParseInt(args[i + 1]));
          i := i + 2;
        } else if op == "O" {
          var v, ok := h.Pop();
          print "O:", v, ":", (if ok then 1 else 0), "\n";
          i := i + 1;
        } else if op == "K" {
          var p := h.Peek();
          print "K:", p.0, ":", (if p.1 then 1 else 0), "\n";
          i := i + 1;
        } else if op == "D" && i + 1 < |args| {
          var v, ok := h.Delete(ParseInt(args[i + 1]));
          print "D:", v, ":", (if ok then 1 else 0), "\n";
          i := i + 2;
        } else if op == "F" && i + 2 < |args| {
          var ok := h.Fix(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
          print "F:", (if ok then 1 else 0), "\n";
          i := i + 3;
        } else if op == "S" {
          print "S:";
          PrintSeq(h.data);
          print "\n";
          i := i + 1;
        } else {
          i := i + 1;
        }
      }
    }
  }
}
