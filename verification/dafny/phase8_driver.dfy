// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Executable differential-test driver for the Phase 8 Dafny models
// (CRCModel, HashingModel, BitmapModel, MathUtilModel).  It only calls the models'
// compiled functions and methods and prints what they return; the Go tests
// compare that with the library.
//
// Usage — every result is one token, tokens are joined by ";", and a
// lookup that fails prints "_".  Bytes are written in hex (lower case, no
// separators); "-" is an empty byte string.  Words (a 32- or 64-bit value,
// a polynomial, a seed, a key) are written as decimal numbers.  A bitmap
// buffer is "n" for nil or its bytes in hex ("-" for an empty one).
//   phase8_driver crc32t <poly>              CRC-32 table: 256 entries, ","
//   phase8_driver crc32u <crc> <poly> <bytes>     Update32
//   phase8_driver crc32ua <crc> <poly> <a> <b>    Update32(crc, a + b);
//                                                 Update32(Update32(crc, a), b)
//   phase8_driver crc32c <poly> <bytes>      Checksum32
//   (crc64t, crc64u, crc64ua, crc64c likewise)
//   phase8_driver hcu32 <l|b> <bytes>        AsUint32 of a code (l little-
//                                             endian, b big-endian)
//   phase8_driver hcu64 <l|b> <bytes>        AsUint64
//   phase8_driver hcpad <l|b> <bytes>        PadToUint64
//   phase8_driver hci32 <l|b> <bytes>        AsInt32
//   phase8_driver hci64 <l|b> <bytes>        AsInt64
//   phase8_driver hcfrom32 <n>               hashFromUint32: the code's bytes
//   phase8_driver hcfrom64 <n>               hashFromUint64
//   phase8_driver hcco <l|b> <c> <bytes>c    CombineOrdered: the result's bytes
//   phase8_driver hccu <l|b> <c> <bytes>c    CombineUnordered
//   phase8_driver hash <fun> <c> <bytes>c    the code of c chunks put through
//                                             a hasher: fun is m32 <seed>,
//                                             m128 <seed>, sip <k0> <k1>,
//                                             farm or fp (each followed by
//                                             its key words)
//   phase8_driver rend <fun> <key> <n> <node>n     Rendezvous: the best index
//   phase8_driver rendapp <fun> <key> <n> <node>n <x>   before;after
//   phase8_driver rendperm <fun> <key> <n> <perm>n <node>n   a;b — a for the
//                                             nodes, b for the nodes in the
//                                             order perm (a permutation of
//                                             their indices)
//   phase8_driver m32 <seed> <bytes>         MurmurHash3 x86 32-bit
//   phase8_driver m128 <seed> <bytes>        MurmurHash3 x64 128-bit: h1;h2
//   phase8_driver sip <k0> <k1> <bytes>      SipHash-2-4
//   phase8_driver farm <bytes>               FarmHash Fingerprint64
//   phase8_driver fp <bytes>                 FarmHash Fingerprint2011
//   phase8_driver gb <buf> <offset>          GetBit
//   phase8_driver sb <buf> <offset> <bit>    SetBit: err;previous;the buffer
//                                             to use (err 0 none, 1 value,
//                                             2 offset)
//   phase8_driver bc <buf> <start> <end> <B|b>    BitCount
//   phase8_driver bp <buf> <bit> <start> <end> <B|b> <e|n>   BitPos: pos or _
//   phase8_driver bo <and|or|xor> <n> <buf>n BitOp*: the result's bytes
//   phase8_driver bon <buf>                  BitOpNot
//   The batch modes print one entry per buffer, ","-separated, in
//   increasing buffer order (at most 65536 buffers):
//   phase8_driver bcb <B|b> <start> <end> <len>   BitCount of every buffer of
//                                             len bytes
//   phase8_driver bpb <bit> <start> <end> <B|b> <e|n> <len>   BitPos of every
//                                             buffer of len bytes
//   phase8_driver sob <offset> <bit> <len>   SetBit of every buffer of len
//                                             bytes: err:previous:buffer
//   phase8_driver bob <and|or|xor> <la> <lb> BitOp of every pair of a buffer
//                                             of la bytes and one of lb
//                                             bytes (a outermost)
//   A kind is i8, i16, i32, i64, u8, u16, u32 or u64; a value is decimal:
//   phase8_driver muca <kind> <a> <b>         CheckedAdd: result;ok (1 or 0)
//   phase8_driver mucs <kind> <a> <b>         CheckedSubtract
//   phase8_driver mucm <kind> <a> <b>         CheckedMultiply
//   phase8_driver musa <kind> <a> <b>         SaturatingAdd
//   phase8_driver muss <kind> <a> <b>         SaturatingSubtract
//   phase8_driver musm <kind> <a> <b>         SaturatingMultiply
//   phase8_driver mugcd <kind> <a> <b>        GCD: result;ok
//   phase8_driver mumod <kind> <a> <b>        Modulo: err;value (err 0
//                                             none, 1 zero divisor, 2 negative)
//   phase8_driver mucc <to> <from> <value>    CheckedConvert: result;ok
//   phase8_driver musc <to> <from> <value>    SaturatingConvert
//   phase8_driver muall <kind> <a> <b>         the eight two-value answers,
//                                             ";"-separated, in the order
//                                             they are listed above
//   phase8_driver muboth <to> <from> <value>   CheckedConvert;SaturatingConvert

include "crc.dfy"
include "hashing.dfy"
include "bitmap.dfy"
include "math_util.dfy"

module Phase8DiffDriver {
  import CR = CRCModel
  import HA = HashingModel
  import BI = BitmapModel
  import MU = MathUtilModel

  // The driver verifies like the models: every call is guarded by what it
  // needs, and an argument list that does not carry an operation's
  // arguments prints nothing.

  // -------------------------------------------------------------------------
  // Arguments
  // -------------------------------------------------------------------------

  function ParseNatAcc(s: string, acc: int): int
    decreases |s|
  {
    if |s| == 0 then acc
    else
      var d := (s[0] as int) - 48;
      if 0 <= d <= 9 then ParseNatAcc(s[1..], acc * 10 + d) else acc
  }

  // A decimal natural; 0 when s is not one.
  function ParseNatText(s: string): nat {
    var n := ParseNatAcc(s, 0);
    if n < 0 then 0 else n
  }

  function ParseIntText(s: string): int {
    if |s| >= 2 && s[0] == '-' then -ParseNatAcc(s[1..], 0) else ParseNatAcc(s, 0)
  }

  function HexValue(c: char): int {
    if '0' <= c <= '9' then (c as int) - 48
    else if 'a' <= c <= 'f' then (c as int) - 87
    else if 'A' <= c <= 'F' then (c as int) - 55
    else 0
  }

  lemma HexValueRange(c: char)
    ensures 0 <= HexValue(c) <= 15
  {
  }

  // The bytes of a hex string; "-" or "" for none.
  function ParseBytes(s: string): seq<bv8>
    decreases |s|
  {
    if |s| < 2 then []
    else [((HexValue(s[0]) * 16 + HexValue(s[1])) as bv8)] + ParseBytes(s[2..])
  }

  lemma ParseBytesLength(s: string)
    ensures |ParseBytes(s)| == |s| / 2
    decreases |s|
  {
    if |s| >= 2 {
      ParseBytesLength(s[2..]);
    }
  }

  function HexDigit(n: int): string
    requires 0 <= n <= 15
  {
    var c: char := if n < 10 then (48 + n) as char else (87 + n) as char;
    [c]
  }

  // A byte is a number below 256.
  lemma ByteRange(b: bv8)
    ensures (b as nat) as int <= 255
  {
  }

  method PrintBytes(bs: seq<bv8>) {
    var i := 0;
    while i < |bs|
      invariant 0 <= i <= |bs|
      decreases |bs| - i
    {
      ByteRange(bs[i]);
      var v := (bs[i] as nat) as int;
      print HexDigit(v / 16), HexDigit(v % 16);
      i := i + 1;
    }
  }

  // c byte strings from args[at..at+c).
  method ParseChunks(args: seq<string>, at: int, c: int) returns (chunks: seq<seq<bv8>>)
    requires 0 <= at <= at + c <= |args|
    ensures |chunks| == c
  {
    chunks := [];
    var i := 0;
    while i < c
      invariant 0 <= i <= c
      invariant |chunks| == i
      decreases c - i
    {
      chunks := chunks + [ParseBytes(args[at + i])];
      i := i + 1;
    }
  }

  function ParseOrder(s: string): HA.ByteOrder {
    if s == "b" then HA.BigEndian else HA.LittleEndian
  }

  function ParseBuf(s: string): BI.Buf {
    if s == "n" then BI.Nil else BI.Buf(ParseBytes(s))
  }

  // The buffer of len bytes holding v, least significant byte first.
  function BytesOfNumber(v: int, len: nat): seq<bv8>
    decreases len
  {
    if len == 0 then [] else [(v % 256) as bv8] + BytesOfNumber(v / 256, len - 1)
  }

  lemma BytesOfNumberLength(v: int, len: nat)
    ensures |BytesOfNumber(v, len)| == len
    decreases len
  {
    if len > 0 {
      BytesOfNumberLength(v / 256, len - 1);
    }
  }

  // args holds at least n arguments after the mode.
  function Has(args: seq<string>, n: int): bool {
    |args| >= n + 2
  }

  // 256^n.
  method Pow256(n: nat) returns (r: int)
    ensures r >= 1
  {
    r := 1;
    var p := 0;
    while p < n
      invariant 0 <= p <= n
      invariant r >= 1
      decreases n - p
    {
      r := r * 256;
      p := p + 1;
    }
  }

  // -------------------------------------------------------------------------
  // CRC
  // -------------------------------------------------------------------------

  method PrintTable32(poly: bv32) {
    var tab := CR.MakeTable32(poly);
    var i := 0;
    while i < |tab|
      invariant 0 <= i <= |tab|
      decreases |tab| - i
    {
      if i > 0 {
        print ",";
      }
      print tab[i] as nat;
      i := i + 1;
    }
  }

  method PrintTable64(poly: bv64) {
    var tab := CR.MakeTable64(poly);
    var i := 0;
    while i < |tab|
      invariant 0 <= i <= |tab|
      decreases |tab| - i
    {
      if i > 0 {
        print ",";
      }
      print tab[i] as nat;
      i := i + 1;
    }
  }

  method RunCRC(mode: string, args: seq<string>) {
    if mode == "crc32t" {
      if Has(args, 1) {
        PrintTable32(HA.ToBv32(ParseNatText(args[2])));
      }
    } else if mode == "crc32u" {
      if Has(args, 3) {
        var crc := HA.ToBv32(ParseNatText(args[2]));
        var poly := HA.ToBv32(ParseNatText(args[3]));
        var tab := CR.MakeTable32(poly);
        var rv := CR.Update32(crc, tab, ParseBytes(args[4]));
        print rv as nat;
      }
    } else if mode == "crc32ua" {
      if Has(args, 4) {
        var crc := HA.ToBv32(ParseNatText(args[2]));
        var poly := HA.ToBv32(ParseNatText(args[3]));
        var tab := CR.MakeTable32(poly);
        var a := ParseBytes(args[4]);
        var b := ParseBytes(args[5]);
        var whole := CR.Update32(crc, tab, a + b);
        var first := CR.Update32(crc, tab, a);
        var two := CR.Update32(first, tab, b);
        print whole as nat;
        print ";";
        print two as nat;
      }
    } else if mode == "crc32c" {
      if Has(args, 2) {
        var poly := HA.ToBv32(ParseNatText(args[2]));
        var tab := CR.MakeTable32(poly);
        var rv := CR.Checksum32(tab, ParseBytes(args[3]));
        print rv as nat;
      }
    } else if mode == "crc64t" {
      if Has(args, 1) {
        PrintTable64(HA.ToBv64(ParseNatText(args[2])));
      }
    } else if mode == "crc64u" {
      if Has(args, 3) {
        var crc := HA.ToBv64(ParseNatText(args[2]));
        var poly := HA.ToBv64(ParseNatText(args[3]));
        var tab := CR.MakeTable64(poly);
        var rv := CR.Update64(crc, tab, ParseBytes(args[4]));
        print rv as nat;
      }
    } else if mode == "crc64ua" {
      if Has(args, 4) {
        var crc := HA.ToBv64(ParseNatText(args[2]));
        var poly := HA.ToBv64(ParseNatText(args[3]));
        var tab := CR.MakeTable64(poly);
        var a := ParseBytes(args[4]);
        var b := ParseBytes(args[5]);
        var whole := CR.Update64(crc, tab, a + b);
        var first := CR.Update64(crc, tab, a);
        var two := CR.Update64(first, tab, b);
        print whole as nat;
        print ";";
        print two as nat;
      }
    } else if mode == "crc64c" {
      if Has(args, 2) {
        var poly := HA.ToBv64(ParseNatText(args[2]));
        var tab := CR.MakeTable64(poly);
        var rv := CR.Checksum64(tab, ParseBytes(args[3]));
        print rv as nat;
      }
    }
  }

  // -------------------------------------------------------------------------
  // Hashing
  // -------------------------------------------------------------------------

  // The hash function named at args[at], and where its arguments end.
  method PickHash(args: seq<string>, at: int) returns (f: HA.HashFunction, next: int)
    requires 0 <= at < |args|
    ensures at < next
  {
    var name := args[at];
    if name == "m32" {
      var h := new HA.Murmur3_32Hash(HA.ToBv32(ParseNatText(if Has(args, at) then args[at + 1] else "")));
      f := h;
      next := at + 2;
    } else if name == "m128" {
      var h := new HA.Murmur3_128Hash(HA.ToBv32(ParseNatText(if Has(args, at) then args[at + 1] else "")));
      f := h;
      next := at + 2;
    } else if name == "sip" {
      var k0 := if Has(args, at + 1) then ParseNatText(args[at + 1]) else 0;
      var k1 := if Has(args, at + 2) then ParseNatText(args[at + 2]) else 0;
      var h := new HA.SipHash24Hash(HA.ToBv64(k0), HA.ToBv64(k1));
      f := h;
      next := at + 3;
    } else if name == "farm" {
      var h := new HA.FarmHashFingerprint64Hash();
      f := h;
      next := at + 1;
    } else {
      var h := new HA.Fingerprint2011Hash();
      f := h;
      next := at + 1;
    }
  }

  // Every node's framed hash for key is at least 64 bits, as Rendezvous
  // needs (Go panics otherwise).
  method AllWide(f: HA.HashFunction, key: seq<bv8>, nodes: seq<seq<bv8>>) returns (ok: bool)
    ensures ok ==> forall i :: 0 <= i < |nodes| ==> |f.Hash(HA.Frame(key, nodes[i])).bytes| >= 8
  {
    ok := true;
    var i := 0;
    while i < |nodes|
      invariant 0 <= i <= |nodes|
      invariant ok ==> forall j :: 0 <= j < i ==> |f.Hash(HA.Frame(key, nodes[j])).bytes| >= 8
      decreases |nodes| - i
    {
      var code := f.Hash(HA.Frame(key, nodes[i]));
      if |code.bytes| < 8 {
        ok := false;
      }
      i := i + 1;
    }
  }

  // The framed hash of one node is at least 64 bits.
  method IsWide(f: HA.HashFunction, key: seq<bv8>, node: seq<bv8>) returns (ok: bool)
    ensures ok <==> |f.Hash(HA.Frame(key, node)).bytes| >= 8
  {
    var code := f.Hash(HA.Frame(key, node));
    ok := |code.bytes| >= 8;
  }

  method RunHashing(mode: string, args: seq<string>) {
    if mode == "hcu32" {
      if Has(args, 2) {
        var code := HA.HC(ParseBytes(args[3]), ParseOrder(args[2]));
        if |code.bytes| >= 4 {
          print HA.AsUint32(code) as nat;
        }
      }
    } else if mode == "hcu64" {
      if Has(args, 2) {
        var code := HA.HC(ParseBytes(args[3]), ParseOrder(args[2]));
        if |code.bytes| >= 8 {
          var v := HA.AsUint64(code);
          print v as nat;
        }
      }
    } else if mode == "hcpad" {
      if Has(args, 2) {
        var code := HA.HC(ParseBytes(args[3]), ParseOrder(args[2]));
        var v := HA.PadToUint64(code);
        print v as nat;
      }
    } else if mode == "hci32" {
      if Has(args, 2) {
        var code := HA.HC(ParseBytes(args[3]), ParseOrder(args[2]));
        if |code.bytes| >= 4 {
          print HA.Signed32(HA.AsUint32(code));
        }
      }
    } else if mode == "hci64" {
      if Has(args, 2) {
        var code := HA.HC(ParseBytes(args[3]), ParseOrder(args[2]));
        if |code.bytes| >= 8 {
          var v := HA.AsUint64(code);
          print HA.Signed64(v);
        }
      }
    } else if mode == "hcfrom32" {
      if Has(args, 1) {
        PrintBytes(HA.LeBytes32(HA.ToBv32(ParseNatText(args[2]))));
      }
    } else if mode == "hcfrom64" {
      if Has(args, 1) {
        PrintBytes(HA.LeBytes64(HA.ToBv64(ParseNatText(args[2]))));
      }
    } else if mode == "hcco" || mode == "hccu" {
      if Has(args, 2) {
        var order := ParseOrder(args[2]);
        var c := ParseNatText(args[3]) as int;
        if c <= 256 && Has(args, 2 + c) {
          var chunks := ParseChunks(args, 4, c);
          var codes: seq<HA.HC> := [];
          var i := 0;
          while i < c
            invariant 0 <= i <= c
            invariant |codes| == i
            decreases c - i
          {
            codes := codes + [HA.HC(chunks[i], order)];
            i := i + 1;
          }
          // Equal lengths, as the combinators need (Go panics otherwise).
          if c > 0 {
            var width := |codes[0].bytes|;
            var same := true;
            var j := 0;
            while j < c
              invariant 0 <= j <= c
              invariant same ==> forall k :: 0 <= k < j ==> |codes[k].bytes| == width
              decreases c - j
            {
              if |codes[j].bytes| != width {
                same := false;
              }
              j := j + 1;
            }
            if same {
              assert HA.SameLength(codes);
              var res: HA.HC;
              if mode == "hcco" {
                res := HA.CombineOrdered(codes);
              } else {
                res := HA.CombineUnordered(codes);
              }
              PrintBytes(res.bytes);
            }
          }
        }
      }
    } else if mode == "hash" {
      if Has(args, 2) {
        var f, next := PickHash(args, 2);
        if Has(args, next - 1) {
          var c := ParseNatText(args[next]) as int;
          if c <= 256 && Has(args, next + c - 1) {
            var chunks := ParseChunks(args, next + 1, c);
            var code := HA.HashInChunks(f, chunks);
            PrintBytes(code.bytes);
          }
        }
      }
    } else if mode == "rend" || mode == "rendapp" || mode == "rendperm" {
      if Has(args, 2) {
        var f, next := PickHash(args, 2);
        if Has(args, next - 1) {
          if Has(args, next) {
            var key := ParseBytes(args[next]);
            var n := ParseNatText(args[next + 1]) as int;
            if n <= 64 && Has(args, next + n) {
              var nodes := ParseChunks(args, next + 2, n);
              if mode == "rend" {
                var wide := AllWide(f, key, nodes);
                if wide {
                  var best := HA.Rendezvous(key, nodes, f);
                  print best;
                }
              } else if mode == "rendapp" {
                if Has(args, next + n + 1) {
                  var x := ParseBytes(args[next + 2 + n]);
                  var wide := AllWide(f, key, nodes);
                  var wideX := IsWide(f, key, x);
                  if wide && wideX {
                    var before, after := HA.RendezvousAppend(key, nodes, x, f);
                    print before;
                    print ";";
                    print after;
                  }
                }
              } else {
                if Has(args, next + 2 * n) {
                  var perm: seq<int> := [];
                  var i := 0;
                  while i < n
                    invariant 0 <= i <= n
                    invariant |perm| == i
                    decreases n - i
                  {
                    perm := perm + [ParseIntText(args[next + 2 + i])];
                    i := i + 1;
                  }
                  // Indices of nodes, as Reorder needs.
                  var inRange := true;
                  var j := 0;
                  while j < n
                    invariant 0 <= j <= n
                    invariant inRange ==> forall k :: 0 <= k < j ==> 0 <= perm[k] < n
                    decreases n - j
                  {
                    if perm[j] < 0 || perm[j] >= n {
                      inRange := false;
                    }
                    j := j + 1;
                  }
                  if inRange {
                    var nodes2 := ParseChunks(args, next + 2 + n, n);
                    var wide := AllWide(f, key, nodes2);
                    if wide {
                      var moved := HA.Reorder(nodes2, perm);
                      var wideMoved := AllWide(f, key, moved);
                      if wideMoved {
                        var a := HA.Rendezvous(key, nodes2, f);
                        var b := HA.Rendezvous(key, moved, f);
                        print a;
                        print ";";
                        print b;
                      }
                    }
                  }
                }
              }
            }
          }
        }
      }
    } else if mode == "m32" {
      if Has(args, 2) {
        print HA.Murmur3Sum32(ParseBytes(args[3]), HA.ToBv32(ParseNatText(args[2]))) as nat;
      }
    } else if mode == "m128" {
      if Has(args, 2) {
        var halves := HA.Murmur3Sum128(ParseBytes(args[3]), HA.ToBv32(ParseNatText(args[2])));
        print halves.0 as nat;
        print ";";
        print halves.1 as nat;
      }
    } else if mode == "sip" {
      if Has(args, 3) {
        print HA.SipHash24(ParseBytes(args[4]), HA.ToBv64(ParseNatText(args[2])), HA.ToBv64(ParseNatText(args[3]))) as nat;
      }
    } else if mode == "farm" {
      if Has(args, 1) {
        print HA.FarmFingerprint64(ParseBytes(args[2])) as nat;
      }
    } else if mode == "fp" {
      if Has(args, 1) {
        print HA.Fingerprint2011(ParseBytes(args[2])) as nat;
      }
    }
  }

  // -------------------------------------------------------------------------
  // Bitmap
  // -------------------------------------------------------------------------

  function ParseUnit(s: string): BI.Unit {
    if s == "b" then BI.BitUnit else BI.ByteUnit
  }

  // BitOp's operator: 0 AND, 1 OR, 2 XOR.
  function ParseOp(s: string): int
    ensures 0 <= ParseOp(s) <= 2
  {
    if s == "or" then 1 else if s == "xor" then 2 else 0
  }

  method PrintPos(pos: int, found: bool) {
    if found {
      print pos;
    } else {
      print "_";
    }
  }

  // Prints a buffer as the driver writes it: "n" for nil, else its bytes.
  method PrintBuf(buf: BI.Buf) {
    if buf.Nil? {
      print "n";
    } else {
      PrintBytes(buf.bytes);
    }
  }

  method PrintBitCountBatch(unit: BI.Unit, start: int, end: int, len: nat) {
    var total := Pow256(len);
    var v := 0;
    while v < total
      invariant 0 <= v <= total
      decreases total - v
    {
      if v > 0 {
        print ",";
      }
      BytesOfNumberLength(v, len);
      var count := BI.BitCount(BI.Buf(BytesOfNumber(v, len)), start, end, unit);
      print count;
      v := v + 1;
    }
  }

  method PrintBitPosBatch(bit: int, start: int, end: int, unit: BI.Unit, endGiven: bool, len: nat) {
    if bit == 0 || bit == 1 {
      var total := Pow256(len);
      var v := 0;
      while v < total
        invariant 0 <= v <= total
        decreases total - v
      {
        if v > 0 {
          print ",";
        }
        BytesOfNumberLength(v, len);
        var pos, found := BI.BitPos(BI.Buf(BytesOfNumber(v, len)), bit, start, end, unit, endGiven);
        PrintPos(pos, found);
        v := v + 1;
      }
    }
  }

  method PrintSetBitBatch(offset: nat, bit: int, len: nat) {
    var total := Pow256(len);
    var v := 0;
    while v < total
      invariant 0 <= v <= total
      decreases total - v
    {
      if v > 0 {
        print ",";
      }
      BytesOfNumberLength(v, len);
      var rv, previous, err := BI.SetBit(BI.Buf(BytesOfNumber(v, len)), offset, bit);
      print err;
      print ":";
      print previous as nat;
      print ":";
      PrintBuf(rv);
      v := v + 1;
    }
  }

  method PrintBitOpBatch(op: int, la: nat, lb: nat)
    requires 0 <= op <= 2
  {
    var ta := Pow256(la);
    var tb := Pow256(lb);
    var a := 0;
    while a < ta
      invariant 0 <= a <= ta
      decreases ta - a
    {
      var b := 0;
      while b < tb
        invariant 0 <= b <= tb
        decreases tb - b
      {
        if a > 0 || b > 0 {
          print ",";
        }
        BytesOfNumberLength(a, la);
        BytesOfNumberLength(b, lb);
        var res := BI.BitOp(op, [BytesOfNumber(a, la), BytesOfNumber(b, lb)]);
        PrintBytes(res);
        b := b + 1;
      }
      a := a + 1;
    }
  }

  method RunBitmap(mode: string, args: seq<string>) {
    if mode == "gb" {
      if Has(args, 2) {
        var value := BI.GetBit(ParseBuf(args[2]), ParseNatText(args[3]));
        print value as nat;
      }
    } else if mode == "sb" {
      if Has(args, 3) {
        var rv, previous, err := BI.SetBit(ParseBuf(args[2]), ParseNatText(args[3]), ParseIntText(args[4]));
        print err;
        print ";";
        print previous as nat;
        print ";";
        PrintBuf(rv);
      }
    } else if mode == "bc" {
      if Has(args, 4) {
        var count := BI.BitCount(ParseBuf(args[2]), ParseIntText(args[3]), ParseIntText(args[4]), ParseUnit(args[5]));
        print count;
      }
    } else if mode == "bp" {
      if Has(args, 6) {
        var bit := ParseIntText(args[3]);
        if bit == 0 || bit == 1 {
          var pos, found := BI.BitPos(ParseBuf(args[2]), bit, ParseIntText(args[4]),
                                      ParseIntText(args[5]), ParseUnit(args[6]), args[7] == "e");
          PrintPos(pos, found);
        }
      }
    } else if mode == "bo" {
      if Has(args, 2) {
        var op := ParseOp(args[2]);
        var n := ParseNatText(args[3]) as int;
        if n <= 64 && Has(args, 2 + n) {
          var srcs: seq<seq<bv8>> := [];
          var i := 0;
          while i < n
            invariant 0 <= i <= n
            invariant |srcs| == i
            decreases n - i
          {
            srcs := srcs + [ParseBytes(args[4 + i])];
            i := i + 1;
          }
          var res := BI.BitOp(op, srcs);
          PrintBytes(res);
        }
      }
    } else if mode == "bon" {
      if Has(args, 1) {
        var res := BI.BitOpNot(ParseBytes(args[2]));
        PrintBytes(res);
      }
    } else if mode == "bcb" {
      if Has(args, 4) {
        var len := ParseNatText(args[5]);
        if len <= 2 {
          PrintBitCountBatch(ParseUnit(args[2]), ParseIntText(args[3]), ParseIntText(args[4]), len);
        }
      }
    } else if mode == "bpb" {
      if Has(args, 6) {
        var len := ParseNatText(args[7]);
        if len <= 2 {
          PrintBitPosBatch(ParseIntText(args[2]), ParseIntText(args[3]), ParseIntText(args[4]), ParseUnit(args[5]),
                           args[6] == "e", len);
        }
      }
    } else if mode == "sob" {
      if Has(args, 3) {
        var len := ParseNatText(args[4]);
        if len <= 2 {
          PrintSetBitBatch(ParseNatText(args[2]), ParseIntText(args[3]), len);
        }
      }
    } else if mode == "bob" {
      if Has(args, 3) {
        var la := ParseNatText(args[3]);
        var lb := ParseNatText(args[4]);
        if la <= 2 && lb <= 1 {
          PrintBitOpBatch(ParseOp(args[2]), la, lb);
        }
      }
    }
  }

  // -------------------------------------------------------------------------
  // math_util
  // -------------------------------------------------------------------------

  function ParseKind(s: string): MU.Kind {
    if s == "i8" then MU.Int8
    else if s == "i16" then MU.Int16
    else if s == "i32" then MU.Int32
    else if s == "i64" then MU.Int64
    else if s == "u8" then MU.Uint8
    else if s == "u16" then MU.Uint16
    else if s == "u32" then MU.Uint32
    else MU.Uint64
  }

  lemma ParseKindValid(s: string)
    ensures ParseKind(s).Valid()
  {
  }

  method PrintFlag(ok: bool) {
    if ok {
      print 1;
    } else {
      print 0;
    }
  }

  // Prints a checked operation's answer: the result, then 1 or 0 for ok.
  method PrintOutcome(r: MU.Outcome) {
    print r.result;
    print ";";
    PrintFlag(r.ok);
  }

  // The binary operations of integer.go and number.go: two values of a kind.
  method RunMathTwo(mode: string, k: MU.Kind, a: int, b: int)
    requires k.Valid() && MU.In(k, a) && MU.In(k, b)
  {
    if mode == "muca" {
      PrintOutcome(MU.CheckedAdd(k, a, b));
    } else if mode == "mucs" {
      PrintOutcome(MU.CheckedSubtract(k, a, b));
    } else if mode == "mucm" {
      PrintOutcome(MU.CheckedMultiply(k, a, b));
    } else if mode == "musa" {
      print MU.SaturatingAdd(k, a, b);
    } else if mode == "muss" {
      print MU.SaturatingSubtract(k, a, b);
    } else if mode == "musm" {
      print MU.SaturatingMultiply(k, a, b);
    } else if mode == "mugcd" {
      PrintOutcome(MU.GCD(k, a, b));
    } else if mode == "mumod" {
      var r := MU.Modulo(k, a, b);
      print r.err;
      print ";";
      print r.value;
    }
  }

  // All eight, in the order above, ";"-separated.
  method RunMathAll(k: MU.Kind, a: int, b: int)
    requires k.Valid() && MU.In(k, a) && MU.In(k, b)
  {
    var modes := ["muca", "mucs", "mucm", "musa", "muss", "musm", "mugcd", "mumod"];
    var i := 0;
    while i < |modes|
      invariant 0 <= i <= |modes|
      decreases |modes| - i
    {
      if i > 0 {
        print ";";
      }
      RunMathTwo(modes[i], k, a, b);
      i := i + 1;
    }
  }

  // Both conversions of one value, ";"-separated.
  method RunMathBoth(to: MU.Kind, from: MU.Kind, value: int)
    requires to.Valid() && from.Valid() && MU.In(from, value)
  {
    PrintOutcome(MU.CheckedConvert(to, from, value));
    print ";";
    print MU.SaturatingConvert(to, from, value);
  }

  method RunMath(mode: string, args: seq<string>) {
    if mode == "mucc" || mode == "musc" {
      // A conversion: the target kind, the source kind, the value.
      if Has(args, 3) {
        var to := ParseKind(args[2]);
        var from := ParseKind(args[3]);
        ParseKindValid(args[2]);
        ParseKindValid(args[3]);
        var value := ParseIntText(args[4]);
        if MU.In(from, value) {
          if mode == "mucc" {
            PrintOutcome(MU.CheckedConvert(to, from, value));
          } else {
            print MU.SaturatingConvert(to, from, value);
          }
        }
      }
    } else if mode == "muboth" {
      if Has(args, 3) {
        var to := ParseKind(args[2]);
        var from := ParseKind(args[3]);
        ParseKindValid(args[2]);
        ParseKindValid(args[3]);
        var value := ParseIntText(args[4]);
        if MU.In(from, value) {
          RunMathBoth(to, from, value);
        }
      }
    } else if mode == "muall" {
      if Has(args, 3) {
        var k := ParseKind(args[2]);
        ParseKindValid(args[2]);
        var a := ParseIntText(args[3]);
        var b := ParseIntText(args[4]);
        if MU.In(k, a) && MU.In(k, b) {
          RunMathAll(k, a, b);
        }
      }
    } else {
      // Two values of one kind.
      if Has(args, 3) {
        var k := ParseKind(args[2]);
        ParseKindValid(args[2]);
        var a := ParseIntText(args[3]);
        var b := ParseIntText(args[4]);
        if MU.In(k, a) && MU.In(k, b) {
          RunMathTwo(mode, k, a, b);
        }
      }
    }
  }

  // -------------------------------------------------------------------------
  // Main
  // -------------------------------------------------------------------------

  method Main(args: seq<string>) {
    if |args| < 2 {
      return;
    }
    var mode := args[1];
    var crc := mode == "crc32t" || mode == "crc32u" || mode == "crc32ua" || mode == "crc32c" ||
               mode == "crc64t" || mode == "crc64u" || mode == "crc64ua" || mode == "crc64c";
    var hashing := mode == "hcu32" || mode == "hcu64" || mode == "hcpad" || mode == "hci32" || mode == "hci64" ||
                   mode == "hcfrom32" || mode == "hcfrom64" || mode == "hcco" || mode == "hccu" ||
                   mode == "hash" || mode == "rend" || mode == "rendapp" || mode == "rendperm" ||
                   mode == "m32" || mode == "m128" || mode == "sip" || mode == "farm" || mode == "fp";
    var bitmap := mode == "gb" || mode == "sb" || mode == "bc" || mode == "bp" || mode == "bo" || mode == "bon" ||
                  mode == "bcb" || mode == "bpb" || mode == "sob" || mode == "bob";
    var math := mode == "muca" || mode == "mucs" || mode == "mucm" || mode == "musa" || mode == "muss" ||
                mode == "musm" || mode == "mugcd" || mode == "mumod" || mode == "mucc" || mode == "musc" ||
                mode == "muall" || mode == "muboth";
    if crc {
      RunCRC(mode, args);
    } else if hashing {
      RunHashing(mode, args);
    } else if bitmap {
      RunBitmap(mode, args);
    } else if math {
      RunMath(mode, args);
    }
  }
}
