// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for Phase 4 Dafny models
// (QuickSortModel, HeapSortModel, MultiwayMergeModel, StringSortCore/LSD/MSD/Quick3,
// and OrderingModel).
//
// Usage:
//   phase4_driver qs <v0> <v1> ...              -> sorted ints comma-separated
//   phase4_driver hs <asc|desc> <v0> <v1> ...   -> InsertArray + Sort/SortDown
//   phase4_driver mw <k> <n0> <k:t>... ...      -> MergeK "k:t" comma-separated
//   phase4_driver lsd <w> <hex0> <hex1> ...     -> LSDSort hex byte strings
//   phase4_driver msd <hex0> <hex1> ...         -> MSDSort hex byte strings
//   phase4_driver q3s <hex0> <hex1> ...         -> Quick3String hex byte strings
//   phase4_driver least <k> <v0> <v1> ...       -> Ordering.LeastOf
//   phase4_driver great <k> <v0> <v1> ...       -> Ordering.GreatestOf

include "quick_sort.dfy"
include "heap_sort.dfy"
include "multiway_merge.dfy"
include "string_sort.dfy"
include "ordering.dfy"

module Phase4DiffDriver {
  import opened QuickSortModel
  import opened HeapSortModel
  import opened MultiwayMergeModel
  import opened StringSortCore
  import opened LSDSortMod
  import opened MSDSortMod
  import opened Quick3StringMod
  import opened OrderingModel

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

  function HexVal(c: char): int
    ensures 0 <= HexVal(c) < 16
  {
    if '0' <= c <= '9' then (c as int) - ('0' as int)
    else if 'a' <= c <= 'f' then 10 + (c as int) - ('a' as int)
    else if 'A' <= c <= 'F' then 10 + (c as int) - ('A' as int)
    else 0
  }

  // Decodes an even-length hex string ("-" represents empty byte string).
  function ParseHexBStr(s: string): seq<int>
    ensures ValidBStr(ParseHexBStr(s))
    decreases |s|
  {
    reveal ValidBStr();
    if s == "-" || |s| < 2 then []
    else [HexVal(s[0]) * 16 + HexVal(s[1])] + ParseHexBStr(s[2..])
  }

  method PrintHexByte(b: int) {
    var digits := "0123456789abcdef";
    var hi := if 0 <= b / 16 < 16 then b / 16 else 0;
    var lo := if 0 <= b % 16 < 16 then b % 16 else 0;
    print digits[hi..hi + 1], digits[lo..lo + 1];
  }

  method PrintHexBStr(bs: seq<int>) {
    if |bs| == 0 {
      print "-";
      return;
    }
    var i := 0;
    while i < |bs| {
      PrintHexByte(bs[i]);
      i := i + 1;
    }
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

  method RunMultiway(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var k := ParseInt(args[2]);
    if k < 0 {
      return;
    }
    var streams: seq<seq<Item>> := [];
    var idx := 3;
    var s := 0;
    while s < k && idx < |args|
      invariant forall q :: 0 <= q < |streams| ==> SortedByKey(streams[q])
    {
      var cnt := ParseInt(args[idx]);
      idx := idx + 1;
      var run: seq<Item> := [];
      var j := 0;
      while j < cnt && idx + 1 < |args|
        invariant SortedByKey(run)
      {
        var key := ParseInt(args[idx]);
        var tag := ParseInt(args[idx + 1]);
        if |run| == 0 || run[|run| - 1].key <= key {
          run := run + [Item(key, tag)];
        }
        idx := idx + 2;
        j := j + 1;
      }
      streams := streams + [run];
      s := s + 1;
    }
    var out := MergeK(streams);
    PrintItems(out);
    print "\n";
  }

  method RunStringSort(mode: string, args: seq<string>) {
    var startIdx := if mode == "lsd" then 3 else 2;
    if |args| < startIdx {
      return;
    }
    var w := if mode == "lsd" then ParseInt(args[2]) else 0;
    if w < 0 {
      return;
    }
    var n := |args| - startIdx;
    var a := new seq<int>[n](_ => []);
    var i := 0;
    while i < n
      invariant 0 <= i <= n
      invariant forall q :: 0 <= q < i ==> ValidBStr(a[q]) && (mode == "lsd" ==> |a[q]| >= w)
    {
      var bs := ParseHexBStr(args[startIdx + i]);
      if mode == "lsd" && |bs| < w {
        // Caller guarantees |bs| >= w for LSD; guard for verifier.
        return;
      }
      a[i] := bs;
      i := i + 1;
    }
    if mode == "lsd" {
      LSDSort(a, w);
    } else if mode == "msd" {
      MSDSort(a);
    } else {
      Quick3String(a);
    }
    var p := 0;
    while p < n {
      if p > 0 {
        print ",";
      }
      PrintHexBStr(a[p]);
      p := p + 1;
    }
    print "\n";
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var mode := args[1];
    if mode == "qs" {
      var n := |args| - 2;
      var a := new int[n];
      var i := 0;
      while i < n {
        a[i] := ParseInt(args[i + 2]);
        i := i + 1;
      }
      QuickSort(a);
      PrintInts(a[..]);
      print "\n";
    } else if mode == "hs" && |args| >= 3 {
      var dir := args[2];
      var vals: seq<int> := [];
      var i := 3;
      while i < |args| {
        vals := vals + [ParseInt(args[i])];
        i := i + 1;
      }
      var hs := new HeapSorter();
      hs.InsertArray(vals);
      var out: seq<int>;
      if dir == "asc" {
        out := hs.Sort();
      } else {
        out := hs.SortDown();
      }
      PrintInts(out);
      print "\n";
    } else if mode == "mw" {
      RunMultiway(args);
    } else if mode == "lsd" || mode == "msd" || mode == "q3s" {
      RunStringSort(mode, args);
    } else if (mode == "least" || mode == "great") && |args| >= 3 {
      var k := ParseInt(args[2]);
      if k < 0 {
        return;
      }
      var vals: seq<int> := [];
      var i := 3;
      while i < |args| {
        vals := vals + [ParseInt(args[i])];
        i := i + 1;
      }
      var out: seq<int>;
      ghost var rest: multiset<int>;
      if mode == "least" {
        out, rest := LeastOf(vals, k);
      } else {
        out, rest := GreatestOf(vals, k);
      }
      PrintInts(out);
      print "\n";
    }
  }
}
