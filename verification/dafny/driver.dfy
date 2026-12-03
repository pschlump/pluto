// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for the verified Phase 1 Dafny models
// (ShellSortModel, HeapModel, UnionFindModel, MergeSortCore/BottomUp/Inversions).
//
// Usage:
//   driver shell <v0> <v1> ...                -> sorted ints comma-separated
//   driver heap <op> [args...] ...            -> P x | O | K | D idx | F idx v | S
//   driver uf <n> <op> [args...] ...          -> U p q | F p | C p q | N | S
//   driver mergetd <k0> <t0> <k1> <t1> ...    -> SortTopDown "k:t" comma-separated
//   driver mergebu <k0> <t0> <k1> <t1> ...    -> SortBottomUp "k:t" comma-separated
//   driver mergeinv <k0> <k1> ...             -> Inversions count

include "shell_sort.dfy"
include "heap.dfy"
include "union_find.dfy"
include "merge_sort.dfy"

module DiffDriver {
  import opened ShellSortModel
  import opened HeapModel
  import opened UnionFindModel
  import opened MergeSortCore
  import opened MergeSortBottomUp
  import opened MergeSortInversions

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

  method PrintItems(s: seq<Item>) {
    var i := 0;
    while i < |s| {
      if i > 0 {
        print ",";
      }
      print s[i].key, ":", s[i].tag;
      i := i + 1;
    }
  }

  method RunUnionFind(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var n := ParseInt(args[2]);
    if n < 1 {
      return;
    }
    var uf := new UnionFind(n);
    var i := 3;
    while i < |args|
      invariant uf.Valid()
      invariant uf.Len() == n
      invariant fresh(uf.parent) && fresh(uf.rank)
    {
      var op := args[i];
      if op == "U" && i + 2 < |args| {
        var m := uf.Union(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        print "U:", (if m then 1 else 0), "\n";
        i := i + 3;
      } else if op == "F" && i + 1 < |args| {
        var r, ok := uf.Find(ParseInt(args[i + 1]));
        print "F:", r, ":", (if ok then 1 else 0), "\n";
        i := i + 2;
      } else if op == "C" && i + 2 < |args| {
        var same := uf.Connected(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        print "C:", (if same then 1 else 0), "\n";
        i := i + 3;
      } else if op == "N" {
        print "N:", uf.Count(), "\n";
        i := i + 1;
      } else if op == "S" {
        print "S:";
        var j := 0;
        while j < n
          invariant uf.Valid()
          invariant uf.Len() == n
          invariant fresh(uf.parent) && fresh(uf.rank)
          invariant 0 <= j <= n
        {
          if j > 0 {
            print ",";
          }
          var r, _ := uf.Find(j);
          print r;
          j := j + 1;
        }
        print "\n";
        i := i + 1;
      } else {
        i := i + 1;
      }
    }
  }

  method RunMergeSort(mode: string, args: seq<string>)
    requires |args| >= 2
  {
    if mode == "mergeinv" {
      var n := |args| - 2;
      var a := new Item[n];
      var i := 0;
      while i < n {
        a[i] := Item(ParseInt(args[i + 2]), i);
        i := i + 1;
      }
      var inv := Inversions(a);
      print inv, "\n";
      return;
    }
    var n := (|args| - 2) / 2;
    var a := new Item[n];
    var i := 0;
    while i < n {
      a[i] := Item(ParseInt(args[2 + 2 * i]), ParseInt(args[2 + 2 * i + 1]));
      i := i + 1;
    }
    if mode == "mergetd" {
      SortTopDown(a);
    } else {
      SortBottomUp(a);
    }
    PrintItems(a[..]);
    print "\n";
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
    } else if mode == "uf" {
      RunUnionFind(args);
    } else if mode == "mergetd" || mode == "mergebu" || mode == "mergeinv" {
      RunMergeSort(mode, args);
    }
  }
}
