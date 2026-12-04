// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for Phase 3 Dafny models
// (QuickListModel and StreamModel).
//
// Usage:
//   phase3_driver ql <fill> <op>...
//       PH x | PT x | OH | OT | KH | KT | A i | E i v | IB i v | IA i v
//       | D i | DR s e | TR s e | M (self-rotate) | S
//   phase3_driver stream <op>...
//       AD ms sq val | AX ms val (AutoSeq) | DL ms sq | TM maxLen | TI ms sq
//       | SL ms sq | RG sMs sSq eMs eSq cnt | RR eMs eSq sMs sSq cnt
//       | CG name ms sq | DG name | GS name ms sq | DC name cons
//       | RD name cons aMs aSq cnt | AK name ms sq
//       | CL name cons idle ms sq | AC name cons idle sMs sSq cnt | ST

include "quicklist.dfy"
include "stream.dfy"

module Phase3DiffDriver {
  import opened QuickListModel
  import opened StreamModel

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

  method PrintEntries(s: seq<Entry>) {
    var i := 0;
    while i < |s| {
      if i > 0 {
        print ",";
      }
      print s[i].id.ms, "-", s[i].id.sq, "=", s[i].val;
      i := i + 1;
    }
  }

  method PrintIDs(s: seq<ID>) {
    var i := 0;
    while i < |s| {
      if i > 0 {
        print ",";
      }
      print s[i].ms, "-", s[i].sq;
      i := i + 1;
    }
  }

  method RunQuickList(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var fill := ParseInt(args[2]);
    var q := new QuickList(fill);
    var i := 3;
    while i < |args|
      invariant q.Valid()
    {
      var op := args[i];
      if op == "PH" && i + 1 < |args| {
        q.PushHead(ParseInt(args[i + 1]));
        i := i + 2;
      } else if op == "PT" && i + 1 < |args| {
        q.PushTail(ParseInt(args[i + 1]));
        i := i + 2;
      } else if op == "OH" {
        var v, ok := q.PopHead();
        print "OH:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "OT" {
        var v, ok := q.PopTail();
        print "OT:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "KH" {
        var p := q.PeekHead();
        print "KH:", p.0, ":", (if p.1 then 1 else 0), "\n";
        i := i + 1;
      } else if op == "KT" {
        var p := q.PeekTail();
        print "KT:", p.0, ":", (if p.1 then 1 else 0), "\n";
        i := i + 1;
      } else if op == "A" && i + 1 < |args| {
        var v, ok := q.At(ParseInt(args[i + 1]));
        print "A:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 2;
      } else if op == "E" && i + 2 < |args| {
        var ok := q.Set(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        print "E:", (if ok then 1 else 0), "\n";
        i := i + 3;
      } else if op == "IB" && i + 2 < |args| {
        var ok := q.InsertBefore(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        print "IB:", (if ok then 1 else 0), "\n";
        i := i + 3;
      } else if op == "IA" && i + 2 < |args| {
        var ok := q.InsertAfter(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        print "IA:", (if ok then 1 else 0), "\n";
        i := i + 3;
      } else if op == "D" && i + 1 < |args| {
        var ok := q.Delete(ParseInt(args[i + 1]));
        print "D:", (if ok then 1 else 0), "\n";
        i := i + 2;
      } else if op == "DR" && i + 2 < |args| {
        var n := q.DeleteRange(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        print "DR:", n, "\n";
        i := i + 3;
      } else if op == "TR" && i + 2 < |args| {
        q.Trim(ParseInt(args[i + 1]), ParseInt(args[i + 2]));
        i := i + 3;
      } else if op == "M" {
        var v, ok := q.MoveHeadToTail(q);
        print "M:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "S" {
        print "S:";
        var k := 0;
        var flat: seq<int> := [];
        while k < |q.segs| {
          flat := flat + q.segs[k];
          k := k + 1;
        }
        PrintInts(flat);
        print "\n";
        i := i + 1;
      } else {
        i := i + 1;
      }
    }
  }

  function MakeID(ms: int, sq: int): ID {
    var m := if ms < 0 then 0 else if ms > MaxU64 then MaxU64 else ms;
    var s := if sq < 0 then 0 else if sq > MaxU64 then MaxU64 else sq;
    ID(m, s)
  }

  method RunStream(args: seq<string>) {
    var st := new Stream();
    var i := 2;
    while i < |args|
      invariant st.Valid()
    {
      var op := args[i];
      if op == "AD" && i + 3 < |args| {
        var id, err := st.Add(MakeID(ParseInt(args[i + 1]), ParseInt(args[i + 2])), ParseInt(args[i + 3]));
        print "AD:", id.ms, "-", id.sq, ":", (if err == AddOk then 0 else if err == ErrIDTooSmall then 1 else 2), "\n";
        i := i + 4;
      } else if op == "AX" && i + 2 < |args| {
        var id, err := st.Add(MakeID(ParseInt(args[i + 1]), AutoSeq), ParseInt(args[i + 2]));
        print "AX:", id.ms, "-", id.sq, ":", (if err == AddOk then 0 else if err == ErrIDTooSmall then 1 else 2), "\n";
        i := i + 3;
      } else if op == "DL" && i + 2 < |args| {
        var ok := st.Delete(MakeID(ParseInt(args[i + 1]), ParseInt(args[i + 2])));
        print "DL:", (if ok then 1 else 0), "\n";
        i := i + 3;
      } else if op == "TM" && i + 1 < |args| {
        var n := st.TrimMaxLen(ParseInt(args[i + 1]));
        print "TM:", n, "\n";
        i := i + 2;
      } else if op == "TI" && i + 2 < |args| {
        var n := st.TrimMinID(MakeID(ParseInt(args[i + 1]), ParseInt(args[i + 2])));
        print "TI:", n, "\n";
        i := i + 3;
      } else if op == "SL" && i + 2 < |args| {
        st.SetLastID(MakeID(ParseInt(args[i + 1]), ParseInt(args[i + 2])));
        i := i + 3;
      } else if op == "RG" && i + 5 < |args| {
        var out := st.Range(
          MakeID(ParseInt(args[i + 1]), ParseInt(args[i + 2])),
          MakeID(ParseInt(args[i + 3]), ParseInt(args[i + 4])),
          ParseInt(args[i + 5]));
        print "RG:";
        PrintEntries(out);
        print "\n";
        i := i + 6;
      } else if op == "RR" && i + 5 < |args| {
        var out := st.RevRange(
          MakeID(ParseInt(args[i + 1]), ParseInt(args[i + 2])),
          MakeID(ParseInt(args[i + 3]), ParseInt(args[i + 4])),
          ParseInt(args[i + 5]));
        print "RR:";
        PrintEntries(out);
        print "\n";
        i := i + 6;
      } else if op == "CG" && i + 3 < |args| {
        var ok := st.CreateGroup(args[i + 1], MakeID(ParseInt(args[i + 2]), ParseInt(args[i + 3])));
        print "CG:", (if ok then 1 else 0), "\n";
        i := i + 4;
      } else if op == "DG" && i + 1 < |args| {
        var n := st.DestroyGroup(args[i + 1]);
        print "DG:", n, "\n";
        i := i + 2;
      } else if op == "GS" && i + 3 < |args| {
        st.GroupSetID(args[i + 1], MakeID(ParseInt(args[i + 2]), ParseInt(args[i + 3])));
        i := i + 4;
      } else if op == "DC" && i + 2 < |args| {
        var n := st.GroupDeleteConsumer(args[i + 1], args[i + 2]);
        print "DC:", n, "\n";
        i := i + 3;
      } else if op == "RD" && i + 5 < |args| {
        var out := st.ReadGroup(
          args[i + 1], args[i + 2],
          MakeID(ParseInt(args[i + 3]), ParseInt(args[i + 4])),
          ParseInt(args[i + 5]), 100);
        print "RD:";
        PrintEntries(out);
        print "\n";
        i := i + 6;
      } else if op == "AK" && i + 3 < |args| {
        var n := st.Ack(args[i + 1], [MakeID(ParseInt(args[i + 2]), ParseInt(args[i + 3]))]);
        print "AK:", n, "\n";
        i := i + 4;
      } else if op == "CL" && i + 5 < |args| {
        var out := st.Claim(
          args[i + 1], args[i + 2], ParseInt(args[i + 3]), 100,
          [MakeID(ParseInt(args[i + 4]), ParseInt(args[i + 5]))]);
        print "CL:";
        PrintEntries(out);
        print "\n";
        i := i + 6;
      } else if op == "AC" && i + 6 < |args| {
        var cl, nxt, del := st.AutoClaim(
          args[i + 1], args[i + 2], ParseInt(args[i + 3]), 100,
          MakeID(ParseInt(args[i + 4]), ParseInt(args[i + 5])),
          ParseInt(args[i + 6]));
        print "AC:";
        PrintEntries(cl);
        print "|", nxt.ms, "-", nxt.sq, "|";
        PrintIDs(del);
        print "\n";
        i := i + 7;
      } else if op == "ST" {
        var f := st.FirstID();
        var l := st.LastID();
        print "ST:", st.Len(), ":", f.0.ms, "-", f.0.sq, ":", (if f.1 then 1 else 0), ":", l.ms, "-", l.sq, ":";
        PrintEntries(st.entries);
        print "\n";
        i := i + 1;
      } else {
        i := i + 1;
      }
    }
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    if args[1] == "ql" {
      RunQuickList(args);
    } else if args[1] == "stream" {
      RunStream(args);
    }
  }
}
