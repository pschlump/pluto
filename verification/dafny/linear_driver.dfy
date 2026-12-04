// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for Phase 2 Dafny linear-container models
// (StackModel, QueueModel, EvictingQueueModel).
//
// Usage:
//   linear_driver stack <op>...        -> P x | O | K | T | S | C (clone+equal)
//   linear_driver queue <op>...        -> P x | E x | O | D | K | T | S | C
//   linear_driver evict <cap> <op>...  -> P x | A <k> <v0..vk-1> | O | K | X | S | R | C

include "stack.dfy"
include "queue.dfy"
include "evicting_queue.dfy"

module LinearDiffDriver {
  import opened StackModel
  import opened QueueModel
  import opened EvictingQueueModel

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

  method RunStack(args: seq<string>) {
    var st := new IntStack();
    var i := 2;
    while i < |args| {
      var op := args[i];
      if op == "P" && i + 1 < |args| {
        st.Push(ParseInt(args[i + 1]));
        i := i + 2;
      } else if op == "O" {
        var v, ok := st.Pop();
        print "O:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "K" {
        var p := st.Peek();
        print "K:", p.0, ":", (if p.1 then 1 else 0), "\n";
        i := i + 1;
      } else if op == "T" {
        st.Truncate();
        i := i + 1;
      } else if op == "S" {
        var sl := st.Slice();
        print "S:";
        PrintSeq(sl);
        print "\n";
        i := i + 1;
      } else if op == "C" {
        var dup := st.Clone();
        var eq := st.Equal(dup);
        print "C:", (if eq then 1 else 0), "\n";
        i := i + 1;
      } else {
        i := i + 1;
      }
    }
  }

  method RunQueue(args: seq<string>) {
    var q := new IntQueue();
    var i := 2;
    while i < |args| {
      var op := args[i];
      if (op == "P" || op == "E") && i + 1 < |args| {
        if op == "P" {
          q.Push(ParseInt(args[i + 1]));
        } else {
          q.Enqueue(ParseInt(args[i + 1]));
        }
        i := i + 2;
      } else if op == "O" {
        var ok := q.Pop();
        print "O:", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "D" {
        var v, ok := q.Dequeue();
        print "D:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "K" {
        var p := q.Peek();
        print "K:", p.0, ":", (if p.1 then 1 else 0), "\n";
        i := i + 1;
      } else if op == "T" {
        q.Truncate();
        i := i + 1;
      } else if op == "S" {
        var sl := q.Slice();
        print "S:";
        PrintSeq(sl);
        print "\n";
        i := i + 1;
      } else if op == "C" {
        var dup := q.Clone();
        var eq := q.Equal(dup);
        print "C:", (if eq then 1 else 0), "\n";
        i := i + 1;
      } else {
        i := i + 1;
      }
    }
  }

  method RunEvictingQueue(args: seq<string>) {
    if |args| < 3 {
      return;
    }
    var cap := ParseInt(args[2]);
    if cap < 0 {
      return;
    }
    var q := new EvictingQueue(cap);
    var i := 3;
    while i < |args|
      invariant q.Valid()
      invariant fresh(q.data)
    {
      var op := args[i];
      if op == "P" && i + 1 < |args| {
        q.Push(ParseInt(args[i + 1]));
        i := i + 2;
      } else if op == "A" && i + 1 < |args| {
        var k := ParseInt(args[i + 1]);
        if k < 0 {
          k := 0;
        }
        var batch: seq<int> := [];
        var j := 0;
        while j < k && i + 2 + j < |args| {
          batch := batch + [ParseInt(args[i + 2 + j])];
          j := j + 1;
        }
        q.PushAll(batch);
        i := i + 2 + j;
      } else if op == "O" {
        var v, ok := q.Pop();
        print "O:", v, ":", (if ok then 1 else 0), "\n";
        i := i + 1;
      } else if op == "K" {
        var p := q.Peek();
        print "K:", p.0, ":", (if p.1 then 1 else 0), "\n";
        i := i + 1;
      } else if op == "X" {
        q.Clear();
        i := i + 1;
      } else if op == "R" {
        print "R:", q.Len(), ":", q.RemainingCapacity(), "\n";
        i := i + 1;
      } else if op == "S" {
        var sl := q.Slice();
        print "S:";
        PrintSeq(sl);
        print "\n";
        i := i + 1;
      } else if op == "C" {
        var dup := q.Clone();
        var eq := q.Equal(dup);
        print "C:", (if eq then 1 else 0), "\n";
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
    var mode := args[1];
    if mode == "stack" {
      RunStack(args);
    } else if mode == "queue" {
      RunQueue(args);
    } else if mode == "evict" {
      RunEvictingQueue(args);
    }
  }
}
