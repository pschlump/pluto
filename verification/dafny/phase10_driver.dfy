// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for all seven Phase 10 Dafny models
// (CuckooModel, HashSetModel, SetViewModel, SetUtilModel, MapUtilModel,
// IterUtilModel, GLibModel).  Each invocation runs a scripted trace or batch
// against the compiled Dafny models and prints ";" separated tokens for
// Go's phase10_diff_test.go to compare against the seven Pluto packages.

include "cuckoo.dfy"
include "hash_set.dfy"
include "set_view.dfy"
include "set_util.dfy"
include "map_util.dfy"
include "iter_util.dfy"
include "g_lib.dfy"

module Phase10DiffDriver {
  import HS = HashSpecs
  import CK = CuckooModel
  import HSET = HashSetModel
  import SV = SetViewModel
  import SU = SetUtilModel
  import MU = MapUtilModel
  import IU = IterUtilModel
  import GL = GLibModel

  datatype KV = KV(k: int, v: int)

  function KVEq(a: KV, b: KV): bool { a.k == b.k }

  function ModPos(x: int, m: nat): nat
    requires m > 0
  {
    var r := x % (m as int);
    if r < 0 then (r + (m as int)) as nat else r as nat
  }

  function KVHashNat(mode: nat): (KV) -> nat {
    if mode == 0 then (x: KV) => 0
    else if mode == 1 then (x: KV) => ModPos(x.k, 3)
    else (x: KV) => ModPos(x.k * 17 + 5, 1000003)
  }

  // Exact 64-bit hash functions matching Go's phase10_diff_test.go uint64 hashes.
  function IntToBv64(x: int): bv64 {
    var u: nat := ModPos(x, 0x1_0000_0000_0000_0000);
    u as bv64
  }

  function SpreadHash64(k: int): bv64 {
    var u: bv64 := IntToBv64(k);
    var m: bv64 := u * (0x9E3779B97F4A7C15 as bv64);
    m ^ (m >> 27)
  }

  function CollideClusterHash64(k: int): bv64 {
    // Low 3 bits vary, higher nibbles overlap heavily -> dense kick chains.
    var b: bv64 := (ModPos(k, 8) as bv64);
    (b << 12) | (b << 8) | (b << 4) | b
  }

  function SmallPairHash64(k: int): bv64 {
    (ModPos(k, 4) as bv64) | ((ModPos(k / 4, 4) as bv64) << 4)
  }

  function ZeroHash64(x: KV): bv64 {
    0 as bv64
  }

  function SpreadKVHash(x: KV): bv64 { SpreadHash64(x.k) }
  function ClusterKVHash(x: KV): bv64 { CollideClusterHash64(x.k) }
  function SmallPairKVHash(x: KV): bv64 { SmallPairHash64(x.k) }

  function KVHashBv(mode: nat): (KV) -> bv64 {
    if mode == 0 then SpreadKVHash
    else if mode == 1 then ClusterKVHash
    else if mode == 2 then ZeroHash64
    else SmallPairKVHash
  }

  lemma KVKeyingNat(mode: nat)
    ensures HS.Keying(KVEq, KVHashNat(mode))
  {}

  lemma KVKeyingBv(mode: nat)
    ensures CK.KeyingBv(KVEq, KVHashBv(mode))
  {}

  // -------------------------------------------------------------------------
  // Parsing & formatting helpers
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

  function BoolStr(b: bool): string { if b then "1" else "0" }
  function KVStr(x: KV): string { IntToString(x.k) + "=" + IntToString(x.v) }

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

  function IntSeqStr(s: seq<int>): string
    decreases |s|
  {
    if |s| == 0 then "-"
    else if |s| == 1 then IntToString(s[0])
    else IntToString(s[0]) + "," + IntSeqStr(s[1..])
  }

  function IntSeqsStr(ss: seq<seq<int>>): string
    decreases |ss|
  {
    if |ss| == 0 then "_"
    else if |ss| == 1 then "[" + IntSeqStr(ss[0]) + "]"
    else "[" + IntSeqStr(ss[0]) + "]|" + IntSeqsStr(ss[1..])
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

  function ParseInts(s: string): seq<int> {
    if s == "" || s == "-" then [] else ParseIntList(SplitChar(s, ','))
  }

  function ParseIntList(parts: seq<string>): seq<int>
    decreases |parts|
  {
    if |parts| == 0 then [] else [ParseInt(parts[0])] + ParseIntList(parts[1..])
  }

  function ParseKVs(s: string): seq<KV> {
    if s == "" || s == "-" then [] else ParseKVList(SplitChar(s, ','))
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

  function ParseKeys(s: string): seq<KV> {
    if s == "" || s == "-" then [] else ParseKeyList(SplitChar(s, ','))
  }

  function ParseKeyList(parts: seq<string>): seq<KV>
    decreases |parts|
  {
    if |parts| == 0 then [] else [KV(ParseInt(parts[0]), 0)] + ParseKeyList(parts[1..])
  }

  // Insertion sort on KV by (k, v) for deterministic order-independent set snapshots.
  function InsertSortedKV(x: KV, s: seq<KV>): seq<KV>
    decreases |s|
  {
    if |s| == 0 then [x]
    else if x.k < s[0].k || (x.k == s[0].k && x.v <= s[0].v) then [x] + s
    else [s[0]] + InsertSortedKV(x, s[1..])
  }

  function SortKVs(s: seq<KV>): seq<KV>
    decreases |s|
  {
    if |s| == 0 then [] else InsertSortedKV(s[0], SortKVs(s[1..]))
  }

  function InsertSortedInt(x: int, s: seq<int>): seq<int>
    decreases |s|
  {
    if |s| == 0 then [x]
    else if x <= s[0] then [x] + s
    else [s[0]] + InsertSortedInt(x, s[1..])
  }

  function SortInts(s: seq<int>): seq<int>
    decreases |s|
  {
    if |s| == 0 then [] else InsertSortedInt(s[0], SortInts(s[1..]))
  }

  function CuckooSlotsSnap(slots: seq<CK.Slot<KV>>, base: int): seq<(int, KV)>
    decreases |slots|
  {
    if |slots| == 0 then []
    else (if slots[0].Occupied? then [(base, slots[0].data)] else []) + CuckooSlotsSnap(slots[1..], base + 1)
  }

  // -------------------------------------------------------------------------
  // 1. Cuckoo runner
  // -------------------------------------------------------------------------

  method RunCuckoo(n: nat, gNum: int, gDen: int, sNum: int, sDen: int, mode: nat, ops: seq<string>)
    requires n >= 5
  {
    KVKeyingBv(mode);
    var ht := new CK.CuckooTab<KV>(KVEq, KVHashBv(mode), n, gNum, gDen, sNum, sDen);
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant ht.Valid()
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "I" && |parts| >= 3 {
        var added, ok := ht.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added) + ":" + BoolStr(ok)];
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
        var cap := ht.Capacity();
        var em := ht.IsEmpty();
        out := out + [NatToString(l1) + ":" + NatToString(cap) + ":" + BoolStr(em) + ":" +
                      NatToString(ht.grows) + ":" + NatToString(ht.shrinks) + ":" + NatToString(ht.forced)];
      } else if cmd == "T" {
        ht.Truncate();
        out := out + ["ok"];
      } else if cmd == "SL" {
        var s := ht.Slice();
        out := out + [KVSeqStr(s)];
      } else if cmd == "IS" && |parts| >= 2 {
        var ch, ok := ht.InsertSlice(ParseKVs(parts[1]));
        out := out + [BoolStr(ch) + ":" + BoolStr(ok)];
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
      } else if cmd == "WK" && |parts| >= 2 {
        var lim := ParseInt(parts[1]);
        var completed, visited := ht.Walk((b: int, x: KV) => x.k != lim);
        out := out + [BoolStr(completed) + ":" + NatToString(visited)];
      } else if cmd == "CL" && |parts| >= 3 {
        var dup := ht.Clone();
        var dupSnap := PairSeqStr(CuckooSlotsSnap(dup.slots, 0));
        var eqBefore := ht.Equal(dup);
        var added, ok := dup.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        var eqAfter := ht.Equal(dup);
        out := out + [BoolStr(eqBefore) + ":" + BoolStr(added) + ":" + BoolStr(ok) + ":" + BoolStr(eqAfter) + "|" + dupSnap];
      } else if cmd == "EQS" && |parts| >= 2 {
        var other := new CK.CuckooTab<KV>(KVEq, KVHashBv(mode), n, gNum, gDen, sNum, sDen);
        var _, _ := other.InsertSlice(ParseKVs(parts[1]));
        var eq := ht.Equal(other);
        out := out + [BoolStr(eq)];
      } else if cmd == "SC" && |parts| >= 3 {
        if ht.size < CK.SHIFT32 {
          var cur := ParseNat(parts[1]);
          var cnt := ParseInt(parts[2]);
          var items, next := ht.Scan(cur, cnt);
          out := out + [NatToString(next) + "|" + KVSeqStr(items)];
        }
      } else if cmd == "SCF" && |parts| >= 2 {
        if ht.size < CK.SHIFT32 {
          var all := ht.ScanFullCoverage(ParseInt(parts[1]));
          out := out + [KVSeqStr(all)];
        }
      } else if cmd == "SNAP" {
        var genStr := if ht.length == 0 then "-" else NatToString(ht.generation % CK.SHIFT32);
        out := out + [NatToString(ht.size) + ":" + NatToString(ht.length) + ":" +
                      NatToString(ht.grows) + ":" + NatToString(ht.shrinks) + ":" +
                      NatToString(ht.forced) + ":" + genStr + "|" +
                      PairSeqStr(CuckooSlotsSnap(ht.slots, 0))];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  // -------------------------------------------------------------------------
  // 2. HashSet runner (sets A, B, and zero-value Z)
  // -------------------------------------------------------------------------

  method RunHashSet(mode: nat, ops: seq<string>) {
    KVKeyingNat(mode);
    var a := new HSET.HashSet<KV>(KVEq, KVHashNat(mode));
    var b := new HSET.HashSet<KV>(KVEq, KVHashNat(mode));
    var z := new HSET.HashSet<KV>.Zero();
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant a.Valid() && b.Valid() && z.Valid()
      invariant a.Initialized() && b.Initialized()
      invariant a.eq == HS.Some(KVEq) && b.eq == HS.Some(KVEq)
      invariant z.eq.Some? ==> z.eq.v == KVEq
      invariant a != b && a != z && b != z
      invariant fresh(a.tab) && fresh(b.tab) && a.tab != b.tab
      invariant z.tab != null ==> fresh(z.tab) && z.tab != a.tab && z.tab != b.tab
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "IA" && |parts| >= 3 {
        var added := a.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "IB" && |parts| >= 3 {
        var added := b.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "DA" && |parts| >= 2 {
        var f := a.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(f)];
      } else if cmd == "DB" && |parts| >= 2 {
        var f := b.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(f)];
      } else if cmd == "CA" && |parts| >= 2 {
        var c := a.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "DF" && |parts| >= 3 {
        var m := ParseNat(parts[1]);
        var r := ParseNat(parts[2]);
        if m > 0 {
          var ch := a.DeleteFunc((x: KV) => ModPos(x.k, m) == r);
          out := out + [BoolStr(ch)];
        }
      } else if cmd == "REL" {
        var eq := a.Equal(b, KVEq);
        var sub := a.IsSubsetOf(b, KVEq);
        var psub := a.IsProperSubsetOf(b, KVEq);
        var sup := a.IsSupersetOf(b, KVEq);
        var psup := a.IsProperSupersetOf(b, KVEq);
        var disj := a.IsDisjointWith(b, KVEq);
        out := out + [BoolStr(eq) + ":" + BoolStr(sub) + ":" + BoolStr(psub) + ":" +
                      BoolStr(sup) + ":" + BoolStr(psup) + ":" + BoolStr(disj)];
      } else if cmd == "ALG" {
        var u := HSET.UnionOf(a, b, KVEq);
        var inter := HSET.IntersectionOf(a, b, KVEq);
        var diff := HSET.DifferenceOf(a, b, KVEq);
        var sym := HSET.SymmetricDifferenceOf(a, b, KVEq);
        var su := u.Slice();
        var si := inter.Slice();
        var sd := diff.Slice();
        var ss := sym.Slice();
        out := out + [KVSeqStr(SortKVs(su)) + "|" + KVSeqStr(SortKVs(si)) + "|" +
                      KVSeqStr(SortKVs(sd)) + "|" + KVSeqStr(SortKVs(ss))];
      } else if cmd == "ADOPT_U" {
        z.Union(a, b, KVEq);
        var sz := z.Slice();
        out := out + [KVSeqStr(SortKVs(sz))];
      } else if cmd == "SELF_U" {
        a.Union(a, a, KVEq);
        var sa := a.Slice();
        out := out + [KVSeqStr(SortKVs(sa))];
      } else if cmd == "SELF_M" {
        a.Minus(a, a, KVEq);
        var sa := a.Slice();
        out := out + [KVSeqStr(SortKVs(sa))];
      } else if cmd == "SNAP" {
        var sa := a.Slice();
        var sb := b.Slice();
        var sz := z.Slice();
        out := out + [KVSeqStr(SortKVs(sa)) + "|" + KVSeqStr(SortKVs(sb)) + "|" + KVSeqStr(SortKVs(sz))];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  // -------------------------------------------------------------------------
  // 3. SetView & MutableView runners
  // -------------------------------------------------------------------------

  method RunSetView(kindStr: string, ops: seq<string>) {
    KVKeyingNat(2);
    var left := new HSET.HashSet<KV>(KVEq, KVHashNat(2));
    var right := new HSET.HashSet<KV>(KVEq, KVHashNat(2));
    var kind :=
      if kindStr == "U" then SV.VUnion
      else if kindStr == "I" then SV.VIntersection
      else if kindStr == "D" then SV.VDifference
      else SV.VSymmetricDifference;
    var view := new SV.SetView<KV>(kind, left, right, KVEq);
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant view.Valid() && left.Initialized() && right.Initialized()
      invariant fresh(left.tab) && fresh(right.tab) && left.tab != right.tab
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "IL" && |parts| >= 3 {
        var added := left.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "IR" && |parts| >= 3 {
        var added := right.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "DL" && |parts| >= 2 {
        var d := left.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(d)];
      } else if cmd == "DR" && |parts| >= 2 {
        var d := right.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(d)];
      } else if cmd == "C" && |parts| >= 2 {
        var c := view.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "SNAP" {
        var m := view.Materialize();
        var l := view.Len();
        var e := view.IsEmpty();
        out := out + [NatToString(l) + ":" + BoolStr(e) + "|" + KVSeqStr(SortKVs(m))];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  method RunMutableView(filtered: bool, lo: int, hi: int, ops: seq<string>) {
    KVKeyingNat(2);
    var backing := new HSET.HashSet<KV>(KVEq, KVHashNat(2));
    var view: SV.MutableView<KV>;
    if filtered {
      view := new SV.MutableView<KV>.Filter(backing, (x: KV) => lo <= x.k && x.k <= hi);
    } else {
      view := new SV.MutableView<KV>.Wrap(backing);
    }
    var out: seq<string> := [];
    var idx := 0;
    while idx < |ops|
      invariant view.Valid() && fresh(backing.tab)
      decreases |ops| - idx
    {
      var parts := SplitChar(ops[idx], ':');
      var cmd := parts[0];
      if cmd == "BI" && |parts| >= 3 {
        var added := backing.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added)];
      } else if cmd == "I" && |parts| >= 3 {
        var added, errOut := view.Insert(KV(ParseInt(parts[1]), ParseInt(parts[2])));
        out := out + [BoolStr(added) + ":" + BoolStr(errOut)];
      } else if cmd == "D" && |parts| >= 2 {
        var d := view.Delete(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(d)];
      } else if cmd == "C" && |parts| >= 2 {
        var c := view.Contains(KV(ParseInt(parts[1]), 0));
        out := out + [BoolStr(c)];
      } else if cmd == "T" {
        view.Truncate();
        out := out + ["ok"];
      } else if cmd == "SNAP" {
        var vm := view.Materialize();
        var bs := backing.Slice();
        var vl := view.Len();
        var ve := view.IsEmpty();
        out := out + [NatToString(vl) + ":" + BoolStr(ve) + "|" + KVSeqStr(SortKVs(vm)) + "|" + KVSeqStr(SortKVs(bs))];
      }
      idx := idx + 1;
    }
    print JoinSemi(out), "\n";
  }

  // -------------------------------------------------------------------------
  // 4. SetUtil runner
  // -------------------------------------------------------------------------

  method RunSetUtil(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var sub := args[0];
    var lim := ParseInt(args[1]);
    if sub == "cart" {
      var inputs: seq<seq<int>> := [];
      var i := 2;
      while i < |args|
        decreases |args| - i
      {
        inputs := inputs + [ParseInts(args[i])];
        i := i + 1;
      }
      var tuples, _ := SU.Cartesian(inputs, lim);
      print IntSeqsStr(tuples), "\n";
    } else if sub == "pow" && |args| >= 3 {
      var vals := ParseInts(args[2]);
      var subs, _ := SU.PowerSet(vals, lim);
      print IntSeqsStr(subs), "\n";
    }
  }

  // -------------------------------------------------------------------------
  // 5. MapUtil runner
  // -------------------------------------------------------------------------

  method SortedKeysOfSet(s: set<int>) returns (ks: seq<int>)
  {
    var rem := s;
    var raw: seq<int> := [];
    while rem != {}
      decreases |rem|
    {
      var k :| k in rem;
      rem := rem - {k};
      raw := raw + [k];
    }
    ks := SortInts(raw);
  }

  function MapKVJoin(ks: seq<int>, m: map<int, int>): string
    decreases |ks|
  {
    if |ks| == 0 then "-"
    else
      var tok := IntToString(ks[0]) + "=" + (if ks[0] in m then IntToString(m[ks[0]]) else "_");
      if |ks| == 1 then tok else tok + "," + MapKVJoin(ks[1..], m)
  }

  function MapNatJoin(ks: seq<int>, m: map<int, nat>): string
    decreases |ks|
  {
    if |ks| == 0 then "-"
    else
      var tok := IntToString(ks[0]) + "=" + (if ks[0] in m then NatToString(m[ks[0]]) else "_");
      if |ks| == 1 then tok else tok + "," + MapNatJoin(ks[1..], m)
  }

  function DiffMapJoin(ks: seq<int>, m: map<int, MU.ValueDiff<int>>): string
    decreases |ks|
  {
    if |ks| == 0 then "-"
    else
      var tok := IntToString(ks[0]) + "=" +
        (if ks[0] in m then IntToString(m[ks[0]].left) + "/" + IntToString(m[ks[0]].right) else "_");
      if |ks| == 1 then tok else tok + "," + DiffMapJoin(ks[1..], m)
  }

  function ParseIntMap(s: string): map<int, int> {
    var kvs := ParseKVs(s);
    BuildIntMap(kvs)
  }

  function BuildIntMap(kvs: seq<KV>): map<int, int>
    decreases |kvs|
  {
    if |kvs| == 0 then map[]
    else BuildIntMap(kvs[..|kvs| - 1])[kvs[|kvs| - 1].k := kvs[|kvs| - 1].v]
  }

  method RunMapUtil(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var sub := args[0];
    if sub == "uidx" {
      var kvs := ParseKVs(args[1]);
      var entries, ok := MU.UniqueIndex((a: int, b: int) => a == b, kvs, (x: KV) => x.k);
      if !ok {
        print "0|_\n";
      } else {
        var pairs: seq<KV> := seq(|entries.v|, i requires 0 <= i < |entries.v| => entries.v[i].val);
        print "1|", KVSeqStr(SortKVs(pairs)), "\n";
      }
    } else if sub == "diff" && |args| >= 3 {
      var l := ParseIntMap(args[1]);
      var r := ParseIntMap(args[2]);
      var d := MU.DifferenceFunc(l, r, (a: int, b: int) => a == b);
      var ck := SortedKeysOfSet(d.common.Keys);
      var dk := SortedKeysOfSet(d.differing.Keys);
      var lk := SortedKeysOfSet(d.leftOnly.Keys);
      var rk := SortedKeysOfSet(d.rightOnly.Keys);
      print MapKVJoin(ck, d.common), ";", DiffMapJoin(dk, d.differing), ";",
            MapKVJoin(lk, d.leftOnly), ";", MapKVJoin(rk, d.rightOnly), "\n";
    }
  }

  // -------------------------------------------------------------------------
  // 6. IterUtil runner
  // -------------------------------------------------------------------------

  method RunIterUtil(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var sub := args[0];
    if sub == "ops" && |args| >= 5 {
      var a := ParseInts(args[1]);
      var b := ParseInts(args[2]);
      var k := ParseNat(args[3]);
      var psize := ParseNat(args[4]);
      var cat := IU.Concat([a, b]);
      var flt := IU.Filter(cat, (x: int) => x % 2 == 0);
      var mapped := IU.Map(cat, (x: int) => x * 3 + 1);
      var tk, tkP := IU.Take(cat, k);
      var sk := IU.Skip(cat, k);
      var partsStr := "_";
      if psize > 0 {
        var parts := IU.Partition(cat, psize);
        partsStr := IntSeqsStr(parts);
      }
      var fr := IU.Frequency(cat);
      var fk := SortedKeysOfSet(fr.Keys);
      var eqSame, _ := IU.ElementsEqualFunc(a, b, (x: int, y: int) => x == y);
      var fst, _ := IU.First(a);
      var lst := IU.Last(a);
      var onl, onlP := IU.Only(a);
      var atV, _ := IU.At(a, k as int);
      var atNeg, _ := IU.At(a, -1);
      var emp := IU.IsEmpty(a);
      var ln := IU.Len(a);
      var optStr := (o: IU.Option<int>) => match o case None => "_" case Some(v) => IntToString(v);
      print IntSeqStr(cat), ";", IntSeqStr(flt), ";", IntSeqStr(mapped), ";",
            IntSeqStr(tk), ":", NatToString(tkP), ";", IntSeqStr(sk), ";",
            partsStr, ";", MapNatJoin(fk, fr), ";", BoolStr(eqSame), ";",
            optStr(fst), ":", optStr(lst), ":", optStr(onl), "/", NatToString(onlP), ":",
            optStr(atV), ":", optStr(atNeg), ":", BoolStr(emp), ":", NatToString(ln), "\n";
    } else if sub == "peek" && |args| >= 3 {
      var src := ParseInts(args[1]);
      var cur := new IU.Peeking<int>(src);
      var out: seq<string> := [];
      var i := 2;
      while i < |args|
        invariant cur.Valid()
        decreases |args| - i
      {
        var cmd := args[i];
        if cmd == "P" {
          var r := cur.Peek();
          out := out + [match r case None => "_" case Some(v) => IntToString(v)];
        } else if cmd == "N" {
          var r := cur.Next();
          out := out + [match r case None => "_" case Some(v) => IntToString(v)];
        } else if cmd == "C" {
          cur.Close();
          out := out + ["C:" + NatToString(cur.stopCalls)];
        }
        i := i + 1;
      }
      print JoinSemi(out), "\n";
    }
  }

  // -------------------------------------------------------------------------
  // 7. GLib runner
  // -------------------------------------------------------------------------

  method RunGLib(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var sub := args[0];
    if sub == "slice" && |args| >= 4 {
      var s := ParseInts(args[1]);
      var needle := ParseInt(args[2]);
      var pos := ParseInt(args[3]);
      var mn := GL.MinArray(s);
      var mx := GL.MaxArray(s);
      var loc := GL.LocationInArray(s, needle);
      var inA := GL.InArray(s, needle);
      var remAt := GL.RemoveAt(s, pos);
      var remCmp := GL.RemoveComparable(s, needle);
      var uniq := GL.Unique(s);
      var pw := GL.Pow(needle, pos);
      var ab := GL.Abs(needle);
      print IntToString(mn), ";", IntToString(mx), ";", IntToString(loc), ";",
            BoolStr(inA), ";", IntSeqStr(remAt), ";", IntSeqStr(remCmp), ";",
            IntSeqStr(uniq), ";", IntToString(pw), ";", NatToString(ab), "\n";
    } else if sub == "geom" && |args| >= 11 {
      // Three integer points a, b, c and one rectangle (x0,y0,x1,y1)
      var px1 := ParseInt(args[1]); var py1 := ParseInt(args[2]);
      var px2 := ParseInt(args[3]); var py2 := ParseInt(args[4]);
      var px3 := ParseInt(args[5]); var py3 := ParseInt(args[6]);
      var rx0 := ParseInt(args[7]); var ry0 := ParseInt(args[8]);
      var rx1 := ParseInt(args[9]); var ry1 := ParseInt(args[10]);
      var a := GL.Point2D(px1 as real, py1 as real);
      var b := GL.Point2D(px2 as real, py2 as real);
      var c := GL.Point2D(px3 as real, py3 as real);
      var r := GL.RectHV(rx0 as real, ry0 as real, rx1 as real, ry1 as real);
      var r2 := GL.RectHV(px2 as real, py2 as real, px3 as real, py3 as real);
      var dsq := (px1 - px2) * (px1 - px2) + (py1 - py2) * (py1 - py2);
      var a2 := (px2 - px1) * (py3 - py1) - (py2 - py1) * (px3 - px1);
      var cxy := GL.CompareXY(a, b);
      var cyx := GL.CompareYX(a, b);
      var ccw := GL.CCW(a, b, c);
      var pol := GL.PolarCompare(a, b, c);
      var rcon := GL.RectContains(r, a);
      var rint := GL.RectIntersects(r, r2);
      var dx := if px1 < rx0 then rx0 - px1 else if px1 > rx1 then px1 - rx1 else 0;
      var dy := if py1 < ry0 then ry0 - py1 else if py1 > ry1 then py1 - ry1 else 0;
      var rdsq := dx * dx + dy * dy;
      print IntToString(dsq), ";", IntToString(a2), ";", IntToString(cxy), ";",
            IntToString(cyx), ";", IntToString(ccw), ";", IntToString(pol), ";",
            BoolStr(rcon), ";", BoolStr(rint), ";", IntToString(rdsq), "\n";
    }
  }

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var kind := args[1];
    if kind == "cuckoo" && |args| >= 8 {
      var n := ParseNat(args[2]);
      if n >= 5 {
        RunCuckoo(n, ParseInt(args[3]), ParseInt(args[4]), ParseInt(args[5]), ParseInt(args[6]), ParseNat(args[7]), args[8..]);
      }
    } else if kind == "hset" && |args| >= 3 {
      RunHashSet(ParseNat(args[2]), args[3..]);
    } else if kind == "sview" && |args| >= 3 {
      RunSetView(args[2], args[3..]);
    } else if kind == "mview" && |args| >= 5 {
      RunMutableView(args[2] == "F", ParseInt(args[3]), ParseInt(args[4]), args[5..]);
    } else if kind == "sutil" {
      RunSetUtil(args[2..]);
    } else if kind == "mutil" {
      RunMapUtil(args[2..]);
    } else if kind == "iutil" {
      RunIterUtil(args[2..]);
    } else if kind == "glib" {
      RunGLib(args[2..]);
    }
  }
}
