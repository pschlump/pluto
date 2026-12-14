// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for the Phase 9 Dafny models
// (HashTabModel, HashTabDllModel, HashTabBtModel, HashGrowModel).  It runs
// scripted traces of operations against the models' compiled methods and
// prints one ";" separated token per operation plus full layout snapshots;
// the Go tests run the identical traces against the four Go packages and
// compare every token and every bucket/slot position.
//
// Keyed element type: KV(k, v) where equality and ordering inspect only k
// (testing satellite-payload replacement, Upsert old-value return, GetOrInsert
// non-overwrite, UpsertFunc payload update, and handle GetData after replace).
//
// Usage:
//   phase9_driver ht    <n> <hmode> <op>...
//   phase9_driver htdll <n> <hmode> <op>...
//   phase9_driver htbt  <n> <hmode> <op>...
//   phase9_driver hgrow <n> <satNum> <satDen> <hmode> <op>...
//
// Hash modes (all deterministic, nonnegative, agreeing with k-equality):
//   0 : constant 0 (100% collisions; exercises hash_grow's 0 -> 1 remap)
//   1 : ((k % 3) + 3) % 3 (3 buckets -> dense chains/trees/clusters)
//   2 : (((k * 17 + 5) % 1000003) + 1000003) % 1000003 (spread)
//   3 : if k == 0 then 0 else ((k % 7) + 7) % 7 (mixes hash-0 with spread)
//
// Operations (colon-separated fields):
//   I:k:v        Insert(KV(k,v)) -> 1|0
//   S:k          Search(KV(k,0)) -> k=v|_
//   D:k          Delete(KV(k,0)) -> 1|0
//   C:k          Contains(KV(k,0)) -> 1|0
//   L            Len/Length/IsEmpty -> len:len:empty
//   T            Truncate -> ok
//   SL           Slice -> k=v,k=v,... (or -)
//   WK:lim       Walk stopping after lim true visits -> completed:visited
//   AL:lim       All stopping after lim visits -> done:b:k=v,...
//   VL:lim       Values stopping after lim visits -> done:k=v,...
//   IS:k:v,...   InsertSlice -> 1|0
//   DS:k,...     DeleteSlice -> 1|0
//   DF:m:r       DeleteFunc(k mod m == r) -> 1|0
//   CS:k,...     ContainsSlice -> 1|0
//   CA:k,...     ContainsAny -> 1|0
//   CL:k:v       Clone, mutate clone with Insert(KV(k,v)), check Equal -> eqBefore:added:eqAfter
//   SNAP         Full layout snapshot:
//                  ht/htdll/htbt: len|b:k=v,b:k=v,...
//                  hgrow:         size:len:gen|slot:k=v,slot:k=v,...
//   (htdll only)
//   SH:k         Search saving live handle -> k=v|_
//   GH           GetData on saved handle -> k=v|_
//   DFH          DeleteFound on saved handle -> 1|0
//   (hgrow only)
//   U:k:v        Upsert(KV(k,v)) -> replaced:old_k=old_v|_
//   G:k:v        GetOrInsert(KV(k,v)) -> found:k=v
//   R:k          Remove(KV(k,0)) -> found:k=v|_
//   UF:k:d       UpsertFunc(KV(k,0), (e,f) => KV(k, (f?e.v:0)+d)) -> k=v
//   UFA:k        UpsertFuncMayAbort returning None -> size:len:gen
//   SC:cur:cnt   Scan(cur, cnt) -> next|k=v,...
//   SCF:cnt      ScanFullCoverage(cnt) -> k=v,...

include "hash_tab.dfy"
include "hash_tab_dll.dfy"
include "hash_tab_bt.dfy"
include "hash_grow.dfy"

module Phase9DiffDriver {
  import HS = HashSpecs
  import HT = HashTabModel
  import HD = HashTabDllModel
  import HB = HashTabBtModel
  import HG = HashGrowModel

  // Key-value pair compared and hashed solely by k.
  datatype KV = KV(k: int, v: int)

  function KVEq(a: KV, b: KV): bool {
    a.k == b.k
  }

  function KVCmp(a: KV, b: KV): int {
    if a.k < b.k then -1 else if a.k > b.k then 1 else 0
  }

  function ModPos(x: int, m: nat): nat
    requires m > 0
  {
    var r := x % (m as int);
    if r < 0 then (r + (m as int)) as nat else r as nat
  }

  function KVHash(mode: nat): (KV) -> nat {
    if mode == 0 then (x: KV) => 0
    else if mode == 1 then (x: KV) => ModPos(x.k, 3)
    else if mode == 2 then (x: KV) => ModPos(x.k * 17 + 5, 1000003)
    else (x: KV) => if x.k == 0 then 0 else ModPos(x.k, 7)
  }

  lemma KVKeying(mode: nat)
    ensures HS.Keying(KVEq, KVHash(mode))
  {}

  lemma KVStrictOrder(mode: nat)
    ensures HB.StrictWeakOrder(KVCmp)
    ensures HS.Agrees(HB.EqOf(KVCmp), KVHash(mode))
  {
    reveal HB.StrictWeakOrder();
  }

  // -------------------------------------------------------------------------
  // Parsing and formatting helpers
  // -------------------------------------------------------------------------

  function ParseNatAcc(s: string, acc: int): int
    decreases |s|
  {
    if |s| == 0 then acc
    else
      var d := (s[0] as int) - 48;
      if 0 <= d <= 9 then ParseNatAcc(s[1..], acc * 10 + d) else acc
  }

  function ParseNat(s: string): nat {
    var n := ParseNatAcc(s, 0);
    if n < 0 then 0 else n
  }

  function ParseInt(s: string): int {
    if |s| >= 2 && s[0] == '-' then -ParseNatAcc(s[1..], 0) else ParseNatAcc(s, 0)
  }

  function SplitChar(s: string, sep: char): seq<string>
    ensures |SplitChar(s, sep)| >= 1
    decreases |s|
  {
    SplitCharAcc(s, sep, 0, "")
  }

  function SplitCharAcc(s: string, sep: char, idx: nat, cur: string): seq<string>
    requires idx <= |s|
    ensures |SplitCharAcc(s, sep, idx, cur)| >= 1
    decreases |s| - idx
  {
    if idx == |s| then [cur]
    else if s[idx] == sep then [cur] + SplitCharAcc(s, sep, idx + 1, "")
    else SplitCharAcc(s, sep, idx + 1, cur + [s[idx]])
  }

  function NatToString(n: nat): string
    decreases n
  {
    if n < 10 then [((n + 48) as char)]
    else NatToString(n / 10) + [(((n % 10) + 48) as char)]
  }

  function IntToString(x: int): string {
    if x < 0 then "-" + NatToString((-x) as nat) else NatToString(x as nat)
  }

  function BoolStr(b: bool): string {
    if b then "1" else "0"
  }

  function KVStr(x: KV): string {
    IntToString(x.k) + "=" + IntToString(x.v)
  }

  function OptKVStr(o: HS.Option<KV>): string {
    match o
    case None => "_"
    case Some(x) => KVStr(x)
  }

  function KVSeqStr(s: seq<KV>): string
    decreases |s|
  {
    if |s| == 0 then "-"
    else if |s| == 1 then KVStr(s[0])
    else KVStr(s[0]) + "," + KVSeqStr(s[1..])
  }

  function PairSeqStr(s: seq<(int, KV)>): string
    decreases |s|
  {
    if |s| == 0 then "-"
    else if |s| == 1 then IntToString(s[0].0) + ":" + KVStr(s[0].1)
    else IntToString(s[0].0) + ":" + KVStr(s[0].1) + "," + PairSeqStr(s[1..])
  }

  function JoinSemi(s: seq<string>): string
    decreases |s|
  {
    if |s| == 0 then ""
    else if |s| == 1 then s[0]
    else s[0] + ";" + JoinSemi(s[1..])
  }

  // Parse "k1=v1,k2=v2,..." (or "-" for empty) into seq<KV>.
  function ParseKVs(s: string): seq<KV> {
    if s == "" || s == "-" then []
    else
      var parts := SplitChar(s, ',');
      ParseKVList(parts)
  }

  function ParseKVList(parts: seq<string>): seq<KV>
    decreases |parts|
  {
    if |parts| == 0 then []
    else
      var kv := SplitChar(parts[0], '=');
      var item := if |kv| >= 2 then KV(ParseInt(kv[0]), ParseInt(kv[1])) else KV(ParseInt(parts[0]), 0);
      [item] + ParseKVList(parts[1..])
  }

  // Parse "k1,k2,..." (or "-" for empty) into seq<KV> with v = 0.
  function ParseKeys(s: string): seq<KV> {
    if s == "" || s == "-" then []
    else ParseKeyList(SplitChar(s, ','))
  }

  function ParseKeyList(parts: seq<string>): seq<KV>
    decreases |parts|
  {
    if |parts| == 0 then []
    else [KV(ParseInt(parts[0]), 0)] + ParseKeyList(parts[1..])
  }

  function BucketsSnap(bs: seq<seq<KV>>): string {
    PairSeqStr(BucketsPairs(0, bs))
  }

  function BucketsPairs(base: int, bs: seq<seq<KV>>): seq<(int, KV)>
    decreases |bs|
  {
    if |bs| == 0 then []
    else BucketWithIdx(base, bs[0]) + BucketsPairs(base + 1, bs[1..])
  }

  function BucketWithIdx(b: int, c: seq<KV>): seq<(int, KV)>
    decreases |c|
  {
    if |c| == 0 then []
    else [(b, c[0])] + BucketWithIdx(b, c[1..])
  }

  function SlotsSnap(slots: seq<HS.Option<KV>>, base: int): seq<(int, KV)>
    decreases |slots|
  {
    if |slots| == 0 then []
    else (if slots[0].Some? then [(base, slots[0].v)] else []) + SlotsSnap(slots[1..], base + 1)
  }

  // -------------------------------------------------------------------------
  // Trace runners
  // -------------------------------------------------------------------------

  method RunHashTab(n: nat, mode: nat, ops: seq<string>)
    requires n >= 5
  {
    KVKeying(mode);
    var ht := new HT.HashTab<KV>(KVEq, KVHash(mode), n);
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant ht.Valid()
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "I" && |parts| >= 3 {
        var added := ht.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "S" && |parts| >= 2 {
        var r := ht.Search(KV(ParseInt(parts[1]), 0));
        out := out + [OptKVStr(r)];
      } else if cmd == "D" && |parts| >= 2 {
        var f := ht.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(f)];
      } else if cmd == "C" && |parts| >= 2 {
        var c := ht.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "L" {
        var l1 := ht.Len();
        var l2 := ht.Length();
        var em := ht.IsEmpty();
        out := out + [NatToString(l1) + ":" + NatToString(l2) + ":" + BoolStr(em)];
      } else if cmd == "T" {
        ht.Truncate();
        out := out + ["ok"];
      } else if cmd == "SL" {
        var s := ht.Slice();
        out := out + [KVSeqStr(s)];
      } else if cmd == "WK" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var completed, visited := ht.Walk((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(completed) + ":" + NatToString(visited)];
      } else if cmd == "AL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.All((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "VL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.Values((x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "IS" && |parts| >= 2 {
        var ch := ht.InsertSlice(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "II" && |parts| >= 2 {
        var ch := ht.InsertIter(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DS" && |parts| >= 2 {
        var ch := ht.DeleteSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DF" && |parts| >= 3 {
        var m := ParseNat(parts[1]);
        var r := ParseNat(parts[2]);
        if m > 0 {
          var ch := ht.DeleteFunc((x: KV) => ModPos(x.k, m) == r);
          out := out + [BoolStr(ch)];
        }
      } else if cmd == "CS" && |parts| >= 2 {
        var rv := ht.ContainsSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CA" && |parts| >= 2 {
        var rv := ht.ContainsAny(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CL" && |parts| >= 3 {
        var dup := ht.Clone();
        var dupSnap := BucketsSnap(dup.buckets);
        var eqBefore := ht.Equal(dup);
        var added := dup.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        var eqAfter := ht.Equal(dup);
        out := out + [BoolStr(eqBefore) + ":" + BoolStr(added) + ":" + BoolStr(eqAfter) + "|" + dupSnap];
      } else if cmd == "EQS" && |parts| >= 2 {
        var other := new HT.HashTab<KV>(KVEq, KVHash(mode), n);
        var _ := other.InsertSlice(ParseKVs(parts[1]));
        var eq := ht.Equal(other);
        out := out + [BoolStr(eq)];
      } else if cmd == "SNAP" {
        out := out + [NatToString(ht.length) + "|" + BucketsSnap(ht.buckets)];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  method RunHashTabDll(n: nat, mode: nat, ops: seq<string>)
    requires n >= 5
  {
    KVKeying(mode);
    var ht := new HD.HashTabDll<KV>(KVEq, KVHash(mode), n);
    var hasSaved := false;
    var savedId: nat := 0;
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant ht.Valid()
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "I" && |parts| >= 3 {
        var added := ht.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "S" && |parts| >= 2 {
        var r := ht.Search(KV(ParseInt(parts[1]), 0));
        match r {
          case None => out := out + ["_"];
          case Some(h) => out := out + [KVStr(h.data)];
        }
      } else if cmd == "SH" && |parts| >= 2 {
        var r := ht.Search(KV(ParseInt(parts[1]), 0));
        match r {
          case None =>
            hasSaved := false;
            out := out + ["_"];
          case Some(h) =>
            hasSaved := true;
            savedId := h.id;
            out := out + [KVStr(h.data)];
        }
      } else if cmd == "GH" {
        if hasSaved && ht.Live(savedId) {
          out := out + [KVStr(ht.GetData(savedId))];
        } else {
          out := out + ["_"];
        }
      } else if cmd == "DFH" {
        if hasSaved && ht.Live(savedId) {
          var removed := ht.DeleteFound(savedId);
          hasSaved := false;
          out := out + [BoolStr(removed)];
        } else {
          out := out + ["0"];
        }
      } else if cmd == "D" && |parts| >= 2 {
        var f := ht.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(f)];
      } else if cmd == "C" && |parts| >= 2 {
        var c := ht.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "L" {
        var l1 := ht.Len();
        var l2 := ht.Length();
        var em := ht.IsEmpty();
        out := out + [NatToString(l1) + ":" + NatToString(l2) + ":" + BoolStr(em)];
      } else if cmd == "T" {
        ht.Truncate();
        hasSaved := false;
        out := out + ["ok"];
      } else if cmd == "SL" {
        var s := ht.Slice();
        out := out + [KVSeqStr(s)];
      } else if cmd == "WK" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var completed, visited := ht.Walk((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(completed) + ":" + NatToString(visited)];
      } else if cmd == "AL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.All((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "VL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.Values((x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "IS" && |parts| >= 2 {
        var ch := ht.InsertSlice(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "II" && |parts| >= 2 {
        var ch := ht.InsertIter(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DS" && |parts| >= 2 {
        var ch := ht.DeleteSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DF" && |parts| >= 3 {
        var m := ParseNat(parts[1]);
        var r := ParseNat(parts[2]);
        if m > 0 {
          var ch := ht.DeleteFunc((x: KV) => ModPos(x.k, m) == r);
          out := out + [BoolStr(ch)];
        }
      } else if cmd == "CS" && |parts| >= 2 {
        var rv := ht.ContainsSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CA" && |parts| >= 2 {
        var rv := ht.ContainsAny(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CL" && |parts| >= 3 {
        var dup := ht.Clone();
        var dupSnap := BucketsSnap(dup.buckets);
        var eqBefore := ht.Equal(dup);
        var added := dup.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        var eqAfter := ht.Equal(dup);
        out := out + [BoolStr(eqBefore) + ":" + BoolStr(added) + ":" + BoolStr(eqAfter) + "|" + dupSnap];
      } else if cmd == "EQS" && |parts| >= 2 {
        var other := new HD.HashTabDll<KV>(KVEq, KVHash(mode), n);
        var _ := other.InsertSlice(ParseKVs(parts[1]));
        var eq := ht.Equal(other);
        out := out + [BoolStr(eq)];
      } else if cmd == "SNAP" {
        out := out + [NatToString(ht.length) + "|" + BucketsSnap(ht.buckets)];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  method RunHashTabBt(n: nat, mode: nat, ops: seq<string>)
    requires n >= 5
  {
    KVStrictOrder(mode);
    var ht := new HB.HashTabBt<KV>(KVCmp, KVHash(mode), n);
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant ht.Valid()
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "I" && |parts| >= 3 {
        var added := ht.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "S" && |parts| >= 2 {
        var r := ht.Search(KV(ParseInt(parts[1]), 0));
        out := out + [OptKVStr(r)];
      } else if cmd == "D" && |parts| >= 2 {
        var f := ht.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(f)];
      } else if cmd == "C" && |parts| >= 2 {
        var c := ht.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "L" {
        var l1 := ht.Len();
        var l2 := ht.Length();
        var em := ht.IsEmpty();
        out := out + [NatToString(l1) + ":" + NatToString(l2) + ":" + BoolStr(em)];
      } else if cmd == "T" {
        ht.Truncate();
        out := out + ["ok"];
      } else if cmd == "SL" {
        var s := ht.Slice();
        out := out + [KVSeqStr(s)];
      } else if cmd == "WK" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var completed, visited := ht.Walk((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(completed) + ":" + NatToString(visited)];
      } else if cmd == "AL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.All((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "VL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.Values((x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "IS" && |parts| >= 2 {
        var ch := ht.InsertSlice(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "II" && |parts| >= 2 {
        var ch := ht.InsertIter(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DS" && |parts| >= 2 {
        var ch := ht.DeleteSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DF" && |parts| >= 3 {
        var m := ParseNat(parts[1]);
        var r := ParseNat(parts[2]);
        if m > 0 {
          var ch := ht.DeleteFunc((x: KV) => ModPos(x.k, m) == r);
          out := out + [BoolStr(ch)];
        }
      } else if cmd == "CS" && |parts| >= 2 {
        var rv := ht.ContainsSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CA" && |parts| >= 2 {
        var rv := ht.ContainsAny(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CL" && |parts| >= 3 {
        var dup := ht.Clone();
        var dupSnap := BucketsSnap(HB.BucketsSeq(dup.buckets));
        var eqBefore := ht.Equal(dup);
        var added := dup.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        var eqAfter := ht.Equal(dup);
        out := out + [BoolStr(eqBefore) + ":" + BoolStr(added) + ":" + BoolStr(eqAfter) + "|" + dupSnap];
      } else if cmd == "EQS" && |parts| >= 2 {
        var other := new HB.HashTabBt<KV>(KVCmp, KVHash(mode), n);
        var _ := other.InsertSlice(ParseKVs(parts[1]));
        var eq := ht.Equal(other);
        out := out + [BoolStr(eq)];
      } else if cmd == "SNAP" {
        out := out + [NatToString(ht.length) + "|" + BucketsSnap(HB.BucketsSeq(ht.buckets))];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  method RunHashGrow(n: nat, satNum: nat, satDen: nat, mode: nat, ops: seq<string>)
    requires n >= 5 && satDen > 0
  {
    KVKeying(mode);
    var ht := new HG.HashGrow<KV>(KVEq, KVHash(mode), n, satNum, satDen);
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant ht.Valid()
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "I" && |parts| >= 3 {
        var added := ht.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "S" && |parts| >= 2 {
        var r := ht.Search(KV(ParseInt(parts[1]), 0));
        out := out + [OptKVStr(r)];
      } else if cmd == "D" && |parts| >= 2 {
        var f := ht.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(f)];
      } else if cmd == "U" && |parts| >= 3 {
        var oldV, rep := ht.Upsert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(rep) + ":" + OptKVStr(oldV)];
      } else if cmd == "G" && |parts| >= 3 {
        var ex, found := ht.GetOrInsert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(found) + ":" + KVStr(ex)];
      } else if cmd == "R" && |parts| >= 2 {
        var rem, found := ht.Remove(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(found) + ":" + OptKVStr(rem)];
      } else if cmd == "UF" && |parts| >= 3 {
        var k := ParseInt(parts[1]);
        var d := ParseInt(parts[2]);
        var res := ht.UpsertFunc(KV(k, 0), (e: KV, found: bool) => KV(k, (if found then e.v else 0) + d));
        out := out + [KVStr(res)];
      } else if cmd == "UFA" && |parts| >= 2 {
        var k := ParseInt(parts[1]);
        var _ := ht.UpsertFuncMayAbort(KV(k, 0), (e: KV, found: bool) => HS.Option<KV>.None);
        var genStr := if ht.length == 0 then "-" else NatToString(ht.generation % HG.SHIFT32);
        out := out + [NatToString(ht.size) + ":" + NatToString(ht.length) + ":" + genStr];
      } else if cmd == "SC" && |parts| >= 3 {
        if ht.size < HG.SHIFT32 {
          var cur := ParseNat(parts[1]);
          var cnt := ParseInt(parts[2]);
          var items, next := ht.Scan(cur, cnt);
          out := out + [NatToString(next) + "|" + KVSeqStr(items)];
        }
      } else if cmd == "SCF" && |parts| >= 2 {
        if ht.size < HG.SHIFT32 {
          var cnt := ParseInt(parts[1]);
          var all := ht.ScanFullCoverage(cnt);
          out := out + [KVSeqStr(all)];
        }
      } else if cmd == "C" && |parts| >= 2 {
        var c := ht.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "L" {
        var l1 := ht.Len();
        var l2 := ht.Length();
        var em := ht.IsEmpty();
        out := out + [NatToString(l1) + ":" + NatToString(l2) + ":" + BoolStr(em)];
      } else if cmd == "T" {
        ht.Truncate();
        out := out + ["ok"];
      } else if cmd == "SL" {
        var s := ht.Slice();
        out := out + [KVSeqStr(s)];
      } else if cmd == "WK" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var completed, visited := ht.Walk((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(completed) + ":" + NatToString(visited)];
      } else if cmd == "AL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.All((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "VL" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var done := ht.Values((x: KV) => x.k != lim);
        out := out + [BoolStr(done)];
      } else if cmd == "IS" && |parts| >= 2 {
        var ch := ht.InsertSlice(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "II" && |parts| >= 2 {
        var ch := ht.InsertIter(ParseKVs(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DS" && |parts| >= 2 {
        var ch := ht.DeleteSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(ch)];
      } else if cmd == "DF" && |parts| >= 3 {
        var m := ParseNat(parts[1]);
        var r := ParseNat(parts[2]);
        if m > 0 {
          var ch := ht.DeleteFunc((x: KV) => ModPos(x.k, m) == r);
          out := out + [BoolStr(ch)];
        }
      } else if cmd == "CS" && |parts| >= 2 {
        var rv := ht.ContainsSlice(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CA" && |parts| >= 2 {
        var rv := ht.ContainsAny(ParseKeys(parts[1]));
        out := out + [BoolStr(rv)];
      } else if cmd == "CL" && |parts| >= 3 {
        var dup := ht.Clone();
        var dupSnap := PairSeqStr(SlotsSnap(dup.slots, 0));
        var eqBefore := ht.Equal(dup);
        var added := dup.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        var eqAfter := ht.Equal(dup);
        out := out + [BoolStr(eqBefore) + ":" + BoolStr(added) + ":" + BoolStr(eqAfter) + "|" + dupSnap];
      } else if cmd == "EQS" && |parts| >= 2 {
        var other := new HG.HashGrow<KV>(KVEq, KVHash(mode), n, satNum, satDen);
        var _ := other.InsertSlice(ParseKVs(parts[1]));
        var eq := ht.Equal(other);
        out := out + [BoolStr(eq)];
      } else if cmd == "SNAP" {
        var genStr := if ht.length == 0 then "-" else NatToString(ht.generation % HG.SHIFT32);
        out := out + [NatToString(ht.size) + ":" + NatToString(ht.length) + ":" + genStr + "|" + PairSeqStr(SlotsSnap(ht.slots, 0))];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var kind := args[1];
    if kind == "ht" && |args| >= 4 {
      var n := ParseNat(args[2]);
      var mode := ParseNat(args[3]);
      if n >= 5 {
        RunHashTab(n, mode, args[4..]);
      }
    } else if kind == "htdll" && |args| >= 4 {
      var n := ParseNat(args[2]);
      var mode := ParseNat(args[3]);
      if n >= 5 {
        RunHashTabDll(n, mode, args[4..]);
      }
    } else if kind == "htbt" && |args| >= 4 {
      var n := ParseNat(args[2]);
      var mode := ParseNat(args[3]);
      if n >= 5 {
        RunHashTabBt(n, mode, args[4..]);
      }
    } else if kind == "hgrow" && |args| >= 6 {
      var n := ParseNat(args[2]);
      var satNum := ParseNat(args[3]);
      var satDen := ParseNat(args[4]);
      var mode := ParseNat(args[5]);
      if n >= 5 && satDen > 0 {
        RunHashGrow(n, satNum, satDen, mode, args[6..]);
      }
    }
  }
}
