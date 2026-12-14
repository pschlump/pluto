// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 8 Dafny model for pluto/crc (crc/crc.go): table-driven CRC-32 and
// CRC-64 over any reflected polynomial, modelled with Dafny's bit-vectors
// (bv8, bv32, bv64), so that every shift, xor and mask is Go's own.
//
// Proves:
//   - the table of a polynomial is the shift register: entry i is the
//     register after byte i has been shifted through it eight steps, one
//     per bit (MakeTable32 / MakeTable64 build exactly Table32 / Table64);
//   - table/polynomial equivalence: the table-driven loop (Go's update32 /
//     update64) equals the bitwise algorithm — the shift register stepped
//     once per message bit, the textbook CRC — for the same polynomial
//     (TableEqualsBitwise32 / TableEqualsBitwise64);
//   - the table loop computes a fold over the bytes (Update32 / Update64),
//     Checksum is Update from zero, and an incremental checksum equals the
//     one-shot checksum of the concatenated data (UpdateAppend32 / 64);
//   - total termination.
//
// Not modelled: that the bitwise algorithm is the remainder of the message
// polynomial modulo the CRC polynomial (the algebraic definition of a CRC),
// and the nil-table panics (the model takes tables of 256 entries).
//
// Solving note.  Every function on bit-vectors here is {:opaque}, and every
// fact about it comes from a lemma.  A check that merges three or more
// function results with bit expressions at once — or nests visible
// definitions — is exponentially slow in Dafny 4.11 with Z3 4.16, where one
// merge takes a tenth of a second.  So the lemmas that combine facts are
// split on every assertion and assert one merge each, and the lemmas that
// state a function's definition are not split at all (with the split, their
// own postcondition check does not finish).

module CRCModel {

  // -------------------------------------------------------------------------
  // The 32-bit CRC
  // -------------------------------------------------------------------------

  // One step of the shift register: shift right; a one shifted out brings
  // in the polynomial.  (Reflected representation: the polynomial's low bit
  // is its highest degree.)
  function {:opaque} Step32(c: bv32, poly: bv32): bv32 {
    if c & 1 == 1 then (c >> 1) ^ poly else c >> 1
  }

  // One step is additive: stepping the xor of two registers is the xor of
  // their steps.
  lemma StepXor32(x: bv32, y: bv32, poly: bv32)
    ensures Step32(x ^ y, poly) == Step32(x, poly) ^ Step32(y, poly)
  {
    assert Step32(x ^ y, poly) == Step32(x, poly) ^ Step32(y, poly) by {
      reveal Step32();
    }
  }

  // A step of a register whose low bit is zero is just the shift.
  lemma StepZero32(y: bv32, poly: bv32)
    requires y & 1 == 0
    ensures Step32(y, poly) == y >> 1
  {
    assert Step32(y, poly) == y >> 1 by {
      reveal Step32();
    }
  }

  // Eight steps — a byte — written out: the table entry, and the bitwise
  // algorithm's inner loop.
  function {:opaque} Steps8_32(c: bv32, poly: bv32): bv32 {
    Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(c, poly), poly), poly), poly), poly), poly), poly), poly)
  }

  // Eight steps are additive too.
  lemma {:vcs_split_on_every_assert} Steps8Xor32(x: bv32, y: bv32, poly: bv32)
    ensures Steps8_32(x ^ y, poly) == Steps8_32(x, poly) ^ Steps8_32(y, poly)
  {
    StepXor32(x, y, poly);
    assert Step32(x ^ y, poly) ==
            Step32(x, poly) ^ Step32(y, poly);
    StepXor32(Step32(x, poly), Step32(y, poly), poly);
    assert Step32(Step32(x ^ y, poly), poly) ==
            Step32(Step32(x, poly), poly) ^ Step32(Step32(y, poly), poly);
    StepXor32(Step32(Step32(x, poly), poly), Step32(Step32(y, poly), poly), poly);
    assert Step32(Step32(Step32(x ^ y, poly), poly), poly) ==
            Step32(Step32(Step32(x, poly), poly), poly) ^ Step32(Step32(Step32(y, poly), poly), poly);
    StepXor32(Step32(Step32(Step32(x, poly), poly), poly), Step32(Step32(Step32(y, poly), poly), poly), poly);
    assert Step32(Step32(Step32(Step32(x ^ y, poly), poly), poly), poly) ==
            Step32(Step32(Step32(Step32(x, poly), poly), poly), poly) ^ Step32(Step32(Step32(Step32(y, poly), poly), poly), poly);
    StepXor32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly);
    assert Step32(Step32(Step32(Step32(Step32(x ^ y, poly), poly), poly), poly), poly) ==
            Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly) ^ Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly);
    StepXor32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly);
    assert Step32(Step32(Step32(Step32(Step32(Step32(x ^ y, poly), poly), poly), poly), poly), poly) ==
            Step32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), poly) ^ Step32(Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly);
    StepXor32(Step32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), poly), Step32(Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly), poly);
    assert Step32(Step32(Step32(Step32(Step32(Step32(Step32(x ^ y, poly), poly), poly), poly), poly), poly), poly) ==
            Step32(Step32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), poly), poly) ^ Step32(Step32(Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly), poly);
    StepXor32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), poly), poly), Step32(Step32(Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly), poly), poly);
    assert Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(x ^ y, poly), poly), poly), poly), poly), poly), poly), poly) ==
            Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), poly), poly), poly) ^ Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly), poly), poly);
    assert Steps8_32(x ^ y, poly) == Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(x ^ y, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_32();
    }
    assert Steps8_32(x, poly) == Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(x, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_32();
    }
    assert Steps8_32(y, poly) == Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(y, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_32();
    }
  }

  // Eight steps take a register whose low byte is zero down to its high
  // bytes: every step is a pure shift.
  lemma {:vcs_split_on_every_assert} Steps8OfShift32(h: bv32, poly: bv32)
    requires h & (0xFF000000 as bv32) == 0
    ensures Steps8_32(h << 8, poly) == h
  {
    assert (h << 8) >> 1 == h << 7;
    assert (h << 7) >> 1 == h << 6;
    assert (h << 6) >> 1 == h << 5;
    assert (h << 5) >> 1 == h << 4;
    assert (h << 4) >> 1 == h << 3;
    assert (h << 3) >> 1 == h << 2;
    assert (h << 2) >> 1 == h << 1;
    assert (h << 1) >> 1 == h << 0;
    StepZero32(h << 8, poly);
    assert Step32(h << 8, poly) == h << 7;
    StepZero32(h << 7, poly);
    assert Step32(Step32(h << 8, poly), poly) == h << 6;
    StepZero32(h << 6, poly);
    assert Step32(Step32(Step32(h << 8, poly), poly), poly) == h << 5;
    StepZero32(h << 5, poly);
    assert Step32(Step32(Step32(Step32(h << 8, poly), poly), poly), poly) == h << 4;
    StepZero32(h << 4, poly);
    assert Step32(Step32(Step32(Step32(Step32(h << 8, poly), poly), poly), poly), poly) == h << 3;
    StepZero32(h << 3, poly);
    assert Step32(Step32(Step32(Step32(Step32(Step32(h << 8, poly), poly), poly), poly), poly), poly) == h << 2;
    StepZero32(h << 2, poly);
    assert Step32(Step32(Step32(Step32(Step32(Step32(Step32(h << 8, poly), poly), poly), poly), poly), poly), poly) == h << 1;
    StepZero32(h << 1, poly);
    assert Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(h << 8, poly), poly), poly), poly), poly), poly), poly), poly) == h << 0;
    assert Steps8_32(h << 8, poly) == Step32(Step32(Step32(Step32(Step32(Step32(Step32(Step32(h << 8, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_32();
    }
  }

  // Entry i of a table: the register after byte i has been shifted through.
  ghost function Entry32(i: nat, poly: bv32): bv32
    requires i < 256
  {
    Steps8_32((i as bv8) as bv32, poly)
  }

  // The table of a polynomial: its 256 entries.
  ghost function Table32(poly: bv32): seq<bv32> {
    seq(256, i requires 0 <= i < 256 => Entry32(i, poly))
  }

  lemma Table32IsEntries32(poly: bv32)
    ensures |Table32(poly)| == 256
    ensures forall i :: 0 <= i < 256 ==> Table32(poly)[i] == Entry32(i, poly)
  {
  }

  // Go's index into the table: the low byte of the register.
  function LowIndex32(x: bv32): nat {
    (x & (0xFF as bv32)) as nat
  }

  lemma LowIndex32Lt32(x: bv32)
    ensures LowIndex32(x) < 256
  {
  }

  // The index is the low byte, and it goes back and forth.
  lemma LowIndex32RoundTrip32(x: bv32)
    ensures (LowIndex32(x) as bv8) as bv32 == x & (0xFF as bv32)
  {
  }

  // Go's loop body: one byte through the table.
  function {:opaque} Byte32(c: bv32, tab: seq<bv32>, b: bv8): bv32
    requires |tab| == 256
  {
    tab[LowIndex32(c ^ (b as bv32))] ^ (c >> 8)
  }

  lemma Byte32Unfold32(c: bv32, tab: seq<bv32>, b: bv8)
    requires |tab| == 256
    ensures Byte32(c, tab, b) == tab[LowIndex32(c ^ (b as bv32))] ^ (c >> 8)
  {
    assert Byte32(c, tab, b) == tab[LowIndex32(c ^ (b as bv32))] ^ (c >> 8) by {
      reveal Byte32();
    }
  }

  // Go's loop body for one byte is the bitwise algorithm's eight steps: the
  // byte's own steps come from the table, the register's high bytes just
  // shift down, and the two add.
  lemma {:vcs_split_on_every_assert} ByteEqualsBitwise32(c: bv32, poly: bv32, b: bv8)
    ensures Steps8_32(c ^ (b as bv32), poly) == Byte32(c, Table32(poly), b)
  {
    var x := c ^ (b as bv32);
    var low := x & (0xFF as bv32);
    var high := x & (0xFFFFFF00 as bv32);
    assert x == high ^ low;
    Steps8Xor32(high, low, poly);
    assert Steps8_32(x, poly) == Steps8_32(high, poly) ^ Steps8_32(low, poly);
    assert high == (c >> 8) << 8;
    Steps8OfShift32(c >> 8, poly);
    assert Steps8_32(high, poly) == c >> 8;
    assert Steps8_32(low, poly) == Table32(poly)[LowIndex32(x)] by {
      LowIndex32RoundTrip32(x);
      LowIndex32Lt32(x);
      Table32IsEntries32(poly);
    }
    assert Steps8_32(c ^ (b as bv32), poly) == Byte32(c, Table32(poly), b) by {
      Byte32Unfold32(c, Table32(poly), b);
    }
  }

  // The register after the first n bytes of data have gone through the
  // table.
  ghost function {:opaque} PrefixFold32(c: bv32, tab: seq<bv32>, data: seq<bv8>, n: nat): bv32
    requires |tab| == 256 && n <= |data|
    decreases n
  {
    if n == 0 then c else Byte32(PrefixFold32(c, tab, data, n - 1), tab, data[n - 1])
  }

  // The bitwise algorithm: the register after the first n bytes, one step
  // per bit and no table.
  ghost function {:opaque} BitPrefixFold32(c: bv32, poly: bv32, data: seq<bv8>, n: nat): bv32
    requires n <= |data|
    decreases n
  {
    if n == 0 then c
    else Steps8_32(BitPrefixFold32(c, poly, data, n - 1) ^ (data[n - 1] as bv32), poly)
  }

  lemma PrefixFoldZero32(c: bv32, tab: seq<bv32>, data: seq<bv8>)
    requires |tab| == 256
    ensures PrefixFold32(c, tab, data, 0) == c
  {
    assert PrefixFold32(c, tab, data, 0) == c by {
      reveal PrefixFold32();
    }
  }

  lemma PrefixFoldUnfold32(c: bv32, tab: seq<bv32>, data: seq<bv8>, n: nat)
    requires |tab| == 256 && n < |data|
    ensures PrefixFold32(c, tab, data, n + 1) ==
            Byte32(PrefixFold32(c, tab, data, n), tab, data[n])
  {
    assert PrefixFold32(c, tab, data, n + 1) ==
           Byte32(PrefixFold32(c, tab, data, n), tab, data[n]) by {
      reveal PrefixFold32();
    }
  }

  lemma BitPrefixFoldZero32(c: bv32, poly: bv32, data: seq<bv8>)
    ensures BitPrefixFold32(c, poly, data, 0) == c
  {
    assert BitPrefixFold32(c, poly, data, 0) == c by {
      reveal BitPrefixFold32();
    }
  }

  lemma BitPrefixFoldUnfold32(c: bv32, poly: bv32, data: seq<bv8>, n: nat)
    requires n < |data|
    ensures BitPrefixFold32(c, poly, data, n + 1) ==
            Steps8_32(BitPrefixFold32(c, poly, data, n) ^ (data[n] as bv32), poly)
  {
    assert BitPrefixFold32(c, poly, data, n + 1) ==
           Steps8_32(BitPrefixFold32(c, poly, data, n) ^ (data[n] as bv32), poly) by {
      reveal BitPrefixFold32();
    }
  }

  // Table/polynomial equivalence, byte by byte: the register of the table
  // loop equals the register of the bitwise algorithm after n bytes.
  lemma {:vcs_split_on_every_assert} PrefixFoldIsBitwise32(c: bv32, poly: bv32, data: seq<bv8>, n: nat)
    requires n <= |data|
    ensures PrefixFold32(c, Table32(poly), data, n) == BitPrefixFold32(c, poly, data, n)
    decreases n
  {
    if n > 0 {
      PrefixFoldIsBitwise32(c, poly, data, n - 1);
      assert PrefixFold32(c, Table32(poly), data, n - 1) ==
             BitPrefixFold32(c, poly, data, n - 1);
      PrefixFoldUnfold32(c, Table32(poly), data, n - 1);
      BitPrefixFoldUnfold32(c, poly, data, n - 1);
      ByteEqualsBitwise32(BitPrefixFold32(c, poly, data, n - 1), poly, data[n - 1]);
      assert Steps8_32(BitPrefixFold32(c, poly, data, n - 1) ^ (data[n - 1] as bv32), poly) ==
             Byte32(BitPrefixFold32(c, poly, data, n - 1), Table32(poly), data[n - 1]);
    } else {
      PrefixFoldZero32(c, Table32(poly), data);
      BitPrefixFoldZero32(c, poly, data);
    }
  }

  // Go's Update32 and Checksum32, start to finish: invert, fold, invert.
  ghost function {:opaque} Sum32(crc: bv32, tab: seq<bv32>, data: seq<bv8>): bv32
    requires |tab| == 256
  {
    !!!PrefixFold32(!!!crc, tab, data, |data|)
  }

  // The bitwise algorithm for the same, from the same starting value.
  ghost function {:opaque} BitwiseSum32(crc: bv32, poly: bv32, data: seq<bv8>): bv32 {
    !!!BitPrefixFold32(!!!crc, poly, data, |data|)
  }

  lemma Sum32Unfold32(crc: bv32, tab: seq<bv32>, data: seq<bv8>)
    requires |tab| == 256
    ensures Sum32(crc, tab, data) == !!!PrefixFold32(!!!crc, tab, data, |data|)
  {
    assert Sum32(crc, tab, data) == !!!PrefixFold32(!!!crc, tab, data, |data|) by {
      reveal Sum32();
    }
  }

  lemma BitwiseSum32Unfold32(crc: bv32, poly: bv32, data: seq<bv8>)
    ensures BitwiseSum32(crc, poly, data) == !!!BitPrefixFold32(!!!crc, poly, data, |data|)
  {
    assert BitwiseSum32(crc, poly, data) ==
           !!!BitPrefixFold32(!!!crc, poly, data, |data|) by {
      reveal BitwiseSum32();
    }
  }

  // Table/polynomial equivalence: the table-driven checksum of any data is
  // the bitwise algorithm's, for the polynomial the table was built from.
  lemma {:vcs_split_on_every_assert} TableEqualsBitwise32(crc: bv32, poly: bv32, data: seq<bv8>)
    ensures Sum32(crc, Table32(poly), data) == BitwiseSum32(crc, poly, data)
  {
    Sum32Unfold32(crc, Table32(poly), data);
    BitwiseSum32Unfold32(crc, poly, data);
    PrefixFoldIsBitwise32(!!!crc, poly, data, |data|);
  }

  // The fold over a concatenation restricted to the first n bytes is the
  // fold over those bytes of the first part alone.
  lemma {:vcs_split_on_every_assert} PrefixFoldPrefix32(c: bv32, tab: seq<bv32>, a: seq<bv8>, b: seq<bv8>,
                                                      n: nat)
    requires |tab| == 256 && n <= |a|
    ensures PrefixFold32(c, tab, a + b, n) == PrefixFold32(c, tab, a, n)
    decreases n
  {
    if n > 0 {
      PrefixFoldPrefix32(c, tab, a, b, n - 1);
      assert PrefixFold32(c, tab, a + b, n - 1) == PrefixFold32(c, tab, a, n - 1);
      PrefixFoldUnfold32(c, tab, a + b, n - 1);
      PrefixFoldUnfold32(c, tab, a, n - 1);
      assert (a + b)[n - 1] == a[n - 1];
    } else {
      PrefixFoldZero32(c, tab, a + b);
      PrefixFoldZero32(c, tab, a);
    }
  }

  // ... and the fold over a concatenation is the second part's fold started
  // from the first part's result.
  lemma {:vcs_split_on_every_assert} PrefixFoldShift32(c: bv32, tab: seq<bv32>, a: seq<bv8>, b: seq<bv8>,
                                                     n: nat)
    requires |tab| == 256 && n <= |b|
    ensures PrefixFold32(c, tab, a + b, |a| + n) ==
            PrefixFold32(PrefixFold32(c, tab, a + b, |a|), tab, b, n)
    decreases n
  {
    if n > 0 {
      PrefixFoldShift32(c, tab, a, b, n - 1);
      assert PrefixFold32(c, tab, a + b, |a| + n - 1) ==
             PrefixFold32(PrefixFold32(c, tab, a + b, |a|), tab, b, n - 1);
      PrefixFoldUnfold32(c, tab, a + b, |a| + n - 1);
      PrefixFoldUnfold32(PrefixFold32(c, tab, a + b, |a|), tab, b, n - 1);
      assert (a + b)[|a| + n - 1] == b[n - 1];
    } else {
      PrefixFoldZero32(c, tab, a + b);
      PrefixFoldZero32(PrefixFold32(c, tab, a + b, |a|), tab, b);
    }
  }

  lemma {:vcs_split_on_every_assert} PrefixFoldAppend32(c: bv32, tab: seq<bv32>, a: seq<bv8>, b: seq<bv8>)
    requires |tab| == 256
    ensures PrefixFold32(c, tab, a + b, |a| + |b|) ==
            PrefixFold32(PrefixFold32(c, tab, a, |a|), tab, b, |b|)
  {
    PrefixFoldPrefix32(c, tab, a, b, |a|);
    PrefixFoldShift32(c, tab, a, b, |b|);
  }

  // An incremental checksum is the one-shot checksum of the concatenation.
  lemma {:vcs_split_on_every_assert} UpdateAppend32(crc: bv32, tab: seq<bv32>, a: seq<bv8>, b: seq<bv8>)
    requires |tab| == 256
    ensures Sum32(Sum32(crc, tab, a), tab, b) == Sum32(crc, tab, a + b)
  {
    var ra := Sum32(crc, tab, a);
    Sum32Unfold32(crc, tab, a);
    Sum32Unfold32(ra, tab, b);
    Sum32Unfold32(crc, tab, a + b);
    assert ra == !!!PrefixFold32(!!!crc, tab, a, |a|);
    assert !!!ra == PrefixFold32(!!!crc, tab, a, |a|);
    assert Sum32(ra, tab, b) ==
           !!!PrefixFold32(PrefixFold32(!!!crc, tab, a, |a|), tab, b, |b|);
    PrefixFoldAppend32(!!!crc, tab, a, b);
  }

  // MakeTable32: 256 entries, each the register after eight steps.
  method {:vcs_split_on_every_assert} MakeTable32(poly: bv32) returns (tab: seq<bv32>)
    ensures |tab| == 256 && tab == Table32(poly)
  {
    Table32IsEntries32(poly);
    tab := [];
    var i := 0;
    while i < 256
      invariant 0 <= i <= 256
      invariant |tab| == i && tab == Table32(poly)[..i]
      decreases 256 - i
    {
      // Go loops eight times; the eight steps are written out here.
      tab := tab + [Steps8_32((i as bv8) as bv32, poly)];
      i := i + 1;
    }
  }

  // Update32: the table loop, start to finish.
  method {:vcs_split_on_every_assert} Update32(crc: bv32, tab: seq<bv32>, data: seq<bv8>) returns (rv: bv32)
    requires |tab| == 256
    ensures rv == Sum32(crc, tab, data)
  {
    Sum32Unfold32(crc, tab, data);
    PrefixFoldZero32(!!!crc, tab, data);
    var c := !!!crc;
    var i := 0;
    while i < |data|
      invariant 0 <= i <= |data|
      invariant c == PrefixFold32(!!!crc, tab, data, i)
      decreases |data| - i
    {
      PrefixFoldUnfold32(!!!crc, tab, data, i);
      c := Byte32(c, tab, data[i]);
      i := i + 1;
    }
    rv := !!!c;
  }

  // Checksum32 is Update32 from zero.
  method {:vcs_split_on_every_assert} Checksum32(tab: seq<bv32>, data: seq<bv8>) returns (rv: bv32)
    requires |tab| == 256
    ensures rv == Sum32(0, tab, data)
  {
    rv := Update32(0, tab, data);
  }

  // -------------------------------------------------------------------------
  // The 64-bit CRC
  // -------------------------------------------------------------------------

  // One step of the shift register: shift right; a one shifted out brings
  // in the polynomial.  (Reflected representation: the polynomial's low bit
  // is its highest degree.)
  function {:opaque} Step64(c: bv64, poly: bv64): bv64 {
    if c & 1 == 1 then (c >> 1) ^ poly else c >> 1
  }

  // One step is additive: stepping the xor of two registers is the xor of
  // their steps.
  lemma StepXor64(x: bv64, y: bv64, poly: bv64)
    ensures Step64(x ^ y, poly) == Step64(x, poly) ^ Step64(y, poly)
  {
    assert Step64(x ^ y, poly) == Step64(x, poly) ^ Step64(y, poly) by {
      reveal Step64();
    }
  }

  // A step of a register whose low bit is zero is just the shift.
  lemma StepZero64(y: bv64, poly: bv64)
    requires y & 1 == 0
    ensures Step64(y, poly) == y >> 1
  {
    assert Step64(y, poly) == y >> 1 by {
      reveal Step64();
    }
  }

  // Eight steps — a byte — written out: the table entry, and the bitwise
  // algorithm's inner loop.
  function {:opaque} Steps8_64(c: bv64, poly: bv64): bv64 {
    Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(c, poly), poly), poly), poly), poly), poly), poly), poly)
  }

  // Eight steps are additive too.
  lemma {:vcs_split_on_every_assert} Steps8Xor64(x: bv64, y: bv64, poly: bv64)
    ensures Steps8_64(x ^ y, poly) == Steps8_64(x, poly) ^ Steps8_64(y, poly)
  {
    StepXor64(x, y, poly);
    assert Step64(x ^ y, poly) ==
            Step64(x, poly) ^ Step64(y, poly);
    StepXor64(Step64(x, poly), Step64(y, poly), poly);
    assert Step64(Step64(x ^ y, poly), poly) ==
            Step64(Step64(x, poly), poly) ^ Step64(Step64(y, poly), poly);
    StepXor64(Step64(Step64(x, poly), poly), Step64(Step64(y, poly), poly), poly);
    assert Step64(Step64(Step64(x ^ y, poly), poly), poly) ==
            Step64(Step64(Step64(x, poly), poly), poly) ^ Step64(Step64(Step64(y, poly), poly), poly);
    StepXor64(Step64(Step64(Step64(x, poly), poly), poly), Step64(Step64(Step64(y, poly), poly), poly), poly);
    assert Step64(Step64(Step64(Step64(x ^ y, poly), poly), poly), poly) ==
            Step64(Step64(Step64(Step64(x, poly), poly), poly), poly) ^ Step64(Step64(Step64(Step64(y, poly), poly), poly), poly);
    StepXor64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly);
    assert Step64(Step64(Step64(Step64(Step64(x ^ y, poly), poly), poly), poly), poly) ==
            Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly) ^ Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly);
    StepXor64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly);
    assert Step64(Step64(Step64(Step64(Step64(Step64(x ^ y, poly), poly), poly), poly), poly), poly) ==
            Step64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), poly) ^ Step64(Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly);
    StepXor64(Step64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), poly), Step64(Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly), poly);
    assert Step64(Step64(Step64(Step64(Step64(Step64(Step64(x ^ y, poly), poly), poly), poly), poly), poly), poly) ==
            Step64(Step64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), poly), poly) ^ Step64(Step64(Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly), poly);
    StepXor64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), poly), poly), Step64(Step64(Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly), poly), poly);
    assert Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(x ^ y, poly), poly), poly), poly), poly), poly), poly), poly) ==
            Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), poly), poly), poly) ^ Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly), poly), poly);
    assert Steps8_64(x ^ y, poly) == Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(x ^ y, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_64();
    }
    assert Steps8_64(x, poly) == Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(x, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_64();
    }
    assert Steps8_64(y, poly) == Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(y, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_64();
    }
  }

  // Eight steps take a register whose low byte is zero down to its high
  // bytes: every step is a pure shift.
  lemma {:vcs_split_on_every_assert} Steps8OfShift64(h: bv64, poly: bv64)
    requires h & (0xFF00000000000000 as bv64) == 0
    ensures Steps8_64(h << 8, poly) == h
  {
    assert (h << 8) >> 1 == h << 7;
    assert (h << 7) >> 1 == h << 6;
    assert (h << 6) >> 1 == h << 5;
    assert (h << 5) >> 1 == h << 4;
    assert (h << 4) >> 1 == h << 3;
    assert (h << 3) >> 1 == h << 2;
    assert (h << 2) >> 1 == h << 1;
    assert (h << 1) >> 1 == h << 0;
    StepZero64(h << 8, poly);
    assert Step64(h << 8, poly) == h << 7;
    StepZero64(h << 7, poly);
    assert Step64(Step64(h << 8, poly), poly) == h << 6;
    StepZero64(h << 6, poly);
    assert Step64(Step64(Step64(h << 8, poly), poly), poly) == h << 5;
    StepZero64(h << 5, poly);
    assert Step64(Step64(Step64(Step64(h << 8, poly), poly), poly), poly) == h << 4;
    StepZero64(h << 4, poly);
    assert Step64(Step64(Step64(Step64(Step64(h << 8, poly), poly), poly), poly), poly) == h << 3;
    StepZero64(h << 3, poly);
    assert Step64(Step64(Step64(Step64(Step64(Step64(h << 8, poly), poly), poly), poly), poly), poly) == h << 2;
    StepZero64(h << 2, poly);
    assert Step64(Step64(Step64(Step64(Step64(Step64(Step64(h << 8, poly), poly), poly), poly), poly), poly), poly) == h << 1;
    StepZero64(h << 1, poly);
    assert Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(h << 8, poly), poly), poly), poly), poly), poly), poly), poly) == h << 0;
    assert Steps8_64(h << 8, poly) == Step64(Step64(Step64(Step64(Step64(Step64(Step64(Step64(h << 8, poly), poly), poly), poly), poly), poly), poly), poly) by {
      reveal Steps8_64();
    }
  }

  // Entry i of a table: the register after byte i has been shifted through.
  ghost function Entry64(i: nat, poly: bv64): bv64
    requires i < 256
  {
    Steps8_64((i as bv8) as bv64, poly)
  }

  // The table of a polynomial: its 256 entries.
  ghost function Table64(poly: bv64): seq<bv64> {
    seq(256, i requires 0 <= i < 256 => Entry64(i, poly))
  }

  lemma Table64IsEntries64(poly: bv64)
    ensures |Table64(poly)| == 256
    ensures forall i :: 0 <= i < 256 ==> Table64(poly)[i] == Entry64(i, poly)
  {
  }

  // Go's index into the table: the low byte of the register.
  function LowIndex64(x: bv64): nat {
    (x & (0xFF as bv64)) as nat
  }

  lemma LowIndex64Lt64(x: bv64)
    ensures LowIndex64(x) < 256
  {
  }

  // The index is the low byte, and it goes back and forth.
  lemma LowIndex64RoundTrip64(x: bv64)
    ensures (LowIndex64(x) as bv8) as bv64 == x & (0xFF as bv64)
  {
  }

  // Go's loop body: one byte through the table.
  function {:opaque} Byte64(c: bv64, tab: seq<bv64>, b: bv8): bv64
    requires |tab| == 256
  {
    tab[LowIndex64(c ^ (b as bv64))] ^ (c >> 8)
  }

  lemma Byte64Unfold64(c: bv64, tab: seq<bv64>, b: bv8)
    requires |tab| == 256
    ensures Byte64(c, tab, b) == tab[LowIndex64(c ^ (b as bv64))] ^ (c >> 8)
  {
    assert Byte64(c, tab, b) == tab[LowIndex64(c ^ (b as bv64))] ^ (c >> 8) by {
      reveal Byte64();
    }
  }

  // Go's loop body for one byte is the bitwise algorithm's eight steps: the
  // byte's own steps come from the table, the register's high bytes just
  // shift down, and the two add.
  lemma {:vcs_split_on_every_assert} ByteEqualsBitwise64(c: bv64, poly: bv64, b: bv8)
    ensures Steps8_64(c ^ (b as bv64), poly) == Byte64(c, Table64(poly), b)
  {
    var x := c ^ (b as bv64);
    var low := x & (0xFF as bv64);
    var high := x & (0xFFFFFFFFFFFFFF00 as bv64);
    assert x == high ^ low;
    Steps8Xor64(high, low, poly);
    assert Steps8_64(x, poly) == Steps8_64(high, poly) ^ Steps8_64(low, poly);
    assert high == (c >> 8) << 8;
    Steps8OfShift64(c >> 8, poly);
    assert Steps8_64(high, poly) == c >> 8;
    assert Steps8_64(low, poly) == Table64(poly)[LowIndex64(x)] by {
      LowIndex64RoundTrip64(x);
      LowIndex64Lt64(x);
      Table64IsEntries64(poly);
    }
    assert Steps8_64(c ^ (b as bv64), poly) == Byte64(c, Table64(poly), b) by {
      Byte64Unfold64(c, Table64(poly), b);
    }
  }

  // The register after the first n bytes of data have gone through the
  // table.
  ghost function {:opaque} PrefixFold64(c: bv64, tab: seq<bv64>, data: seq<bv8>, n: nat): bv64
    requires |tab| == 256 && n <= |data|
    decreases n
  {
    if n == 0 then c else Byte64(PrefixFold64(c, tab, data, n - 1), tab, data[n - 1])
  }

  // The bitwise algorithm: the register after the first n bytes, one step
  // per bit and no table.
  ghost function {:opaque} BitPrefixFold64(c: bv64, poly: bv64, data: seq<bv8>, n: nat): bv64
    requires n <= |data|
    decreases n
  {
    if n == 0 then c
    else Steps8_64(BitPrefixFold64(c, poly, data, n - 1) ^ (data[n - 1] as bv64), poly)
  }

  lemma PrefixFoldZero64(c: bv64, tab: seq<bv64>, data: seq<bv8>)
    requires |tab| == 256
    ensures PrefixFold64(c, tab, data, 0) == c
  {
    assert PrefixFold64(c, tab, data, 0) == c by {
      reveal PrefixFold64();
    }
  }

  lemma PrefixFoldUnfold64(c: bv64, tab: seq<bv64>, data: seq<bv8>, n: nat)
    requires |tab| == 256 && n < |data|
    ensures PrefixFold64(c, tab, data, n + 1) ==
            Byte64(PrefixFold64(c, tab, data, n), tab, data[n])
  {
    assert PrefixFold64(c, tab, data, n + 1) ==
           Byte64(PrefixFold64(c, tab, data, n), tab, data[n]) by {
      reveal PrefixFold64();
    }
  }

  lemma BitPrefixFoldZero64(c: bv64, poly: bv64, data: seq<bv8>)
    ensures BitPrefixFold64(c, poly, data, 0) == c
  {
    assert BitPrefixFold64(c, poly, data, 0) == c by {
      reveal BitPrefixFold64();
    }
  }

  lemma BitPrefixFoldUnfold64(c: bv64, poly: bv64, data: seq<bv8>, n: nat)
    requires n < |data|
    ensures BitPrefixFold64(c, poly, data, n + 1) ==
            Steps8_64(BitPrefixFold64(c, poly, data, n) ^ (data[n] as bv64), poly)
  {
    assert BitPrefixFold64(c, poly, data, n + 1) ==
           Steps8_64(BitPrefixFold64(c, poly, data, n) ^ (data[n] as bv64), poly) by {
      reveal BitPrefixFold64();
    }
  }

  // Table/polynomial equivalence, byte by byte: the register of the table
  // loop equals the register of the bitwise algorithm after n bytes.
  lemma {:vcs_split_on_every_assert} PrefixFoldIsBitwise64(c: bv64, poly: bv64, data: seq<bv8>, n: nat)
    requires n <= |data|
    ensures PrefixFold64(c, Table64(poly), data, n) == BitPrefixFold64(c, poly, data, n)
    decreases n
  {
    if n > 0 {
      PrefixFoldIsBitwise64(c, poly, data, n - 1);
      assert PrefixFold64(c, Table64(poly), data, n - 1) ==
             BitPrefixFold64(c, poly, data, n - 1);
      PrefixFoldUnfold64(c, Table64(poly), data, n - 1);
      BitPrefixFoldUnfold64(c, poly, data, n - 1);
      ByteEqualsBitwise64(BitPrefixFold64(c, poly, data, n - 1), poly, data[n - 1]);
      assert Steps8_64(BitPrefixFold64(c, poly, data, n - 1) ^ (data[n - 1] as bv64), poly) ==
             Byte64(BitPrefixFold64(c, poly, data, n - 1), Table64(poly), data[n - 1]);
    } else {
      PrefixFoldZero64(c, Table64(poly), data);
      BitPrefixFoldZero64(c, poly, data);
    }
  }

  // Go's Update64 and Checksum64, start to finish: invert, fold, invert.
  ghost function {:opaque} Sum64(crc: bv64, tab: seq<bv64>, data: seq<bv8>): bv64
    requires |tab| == 256
  {
    !!!PrefixFold64(!!!crc, tab, data, |data|)
  }

  // The bitwise algorithm for the same, from the same starting value.
  ghost function {:opaque} BitwiseSum64(crc: bv64, poly: bv64, data: seq<bv8>): bv64 {
    !!!BitPrefixFold64(!!!crc, poly, data, |data|)
  }

  lemma Sum64Unfold64(crc: bv64, tab: seq<bv64>, data: seq<bv8>)
    requires |tab| == 256
    ensures Sum64(crc, tab, data) == !!!PrefixFold64(!!!crc, tab, data, |data|)
  {
    assert Sum64(crc, tab, data) == !!!PrefixFold64(!!!crc, tab, data, |data|) by {
      reveal Sum64();
    }
  }

  lemma BitwiseSum64Unfold64(crc: bv64, poly: bv64, data: seq<bv8>)
    ensures BitwiseSum64(crc, poly, data) == !!!BitPrefixFold64(!!!crc, poly, data, |data|)
  {
    assert BitwiseSum64(crc, poly, data) ==
           !!!BitPrefixFold64(!!!crc, poly, data, |data|) by {
      reveal BitwiseSum64();
    }
  }

  // Table/polynomial equivalence: the table-driven checksum of any data is
  // the bitwise algorithm's, for the polynomial the table was built from.
  lemma {:vcs_split_on_every_assert} TableEqualsBitwise64(crc: bv64, poly: bv64, data: seq<bv8>)
    ensures Sum64(crc, Table64(poly), data) == BitwiseSum64(crc, poly, data)
  {
    Sum64Unfold64(crc, Table64(poly), data);
    BitwiseSum64Unfold64(crc, poly, data);
    PrefixFoldIsBitwise64(!!!crc, poly, data, |data|);
  }

  // The fold over a concatenation restricted to the first n bytes is the
  // fold over those bytes of the first part alone.
  lemma {:vcs_split_on_every_assert} PrefixFoldPrefix64(c: bv64, tab: seq<bv64>, a: seq<bv8>, b: seq<bv8>,
                                                      n: nat)
    requires |tab| == 256 && n <= |a|
    ensures PrefixFold64(c, tab, a + b, n) == PrefixFold64(c, tab, a, n)
    decreases n
  {
    if n > 0 {
      PrefixFoldPrefix64(c, tab, a, b, n - 1);
      assert PrefixFold64(c, tab, a + b, n - 1) == PrefixFold64(c, tab, a, n - 1);
      PrefixFoldUnfold64(c, tab, a + b, n - 1);
      PrefixFoldUnfold64(c, tab, a, n - 1);
      assert (a + b)[n - 1] == a[n - 1];
    } else {
      PrefixFoldZero64(c, tab, a + b);
      PrefixFoldZero64(c, tab, a);
    }
  }

  // ... and the fold over a concatenation is the second part's fold started
  // from the first part's result.
  lemma {:vcs_split_on_every_assert} PrefixFoldShift64(c: bv64, tab: seq<bv64>, a: seq<bv8>, b: seq<bv8>,
                                                     n: nat)
    requires |tab| == 256 && n <= |b|
    ensures PrefixFold64(c, tab, a + b, |a| + n) ==
            PrefixFold64(PrefixFold64(c, tab, a + b, |a|), tab, b, n)
    decreases n
  {
    if n > 0 {
      PrefixFoldShift64(c, tab, a, b, n - 1);
      assert PrefixFold64(c, tab, a + b, |a| + n - 1) ==
             PrefixFold64(PrefixFold64(c, tab, a + b, |a|), tab, b, n - 1);
      PrefixFoldUnfold64(c, tab, a + b, |a| + n - 1);
      PrefixFoldUnfold64(PrefixFold64(c, tab, a + b, |a|), tab, b, n - 1);
      assert (a + b)[|a| + n - 1] == b[n - 1];
    } else {
      PrefixFoldZero64(c, tab, a + b);
      PrefixFoldZero64(PrefixFold64(c, tab, a + b, |a|), tab, b);
    }
  }

  lemma {:vcs_split_on_every_assert} PrefixFoldAppend64(c: bv64, tab: seq<bv64>, a: seq<bv8>, b: seq<bv8>)
    requires |tab| == 256
    ensures PrefixFold64(c, tab, a + b, |a| + |b|) ==
            PrefixFold64(PrefixFold64(c, tab, a, |a|), tab, b, |b|)
  {
    PrefixFoldPrefix64(c, tab, a, b, |a|);
    PrefixFoldShift64(c, tab, a, b, |b|);
  }

  // An incremental checksum is the one-shot checksum of the concatenation.
  lemma {:vcs_split_on_every_assert} UpdateAppend64(crc: bv64, tab: seq<bv64>, a: seq<bv8>, b: seq<bv8>)
    requires |tab| == 256
    ensures Sum64(Sum64(crc, tab, a), tab, b) == Sum64(crc, tab, a + b)
  {
    var ra := Sum64(crc, tab, a);
    Sum64Unfold64(crc, tab, a);
    Sum64Unfold64(ra, tab, b);
    Sum64Unfold64(crc, tab, a + b);
    assert ra == !!!PrefixFold64(!!!crc, tab, a, |a|);
    assert !!!ra == PrefixFold64(!!!crc, tab, a, |a|);
    assert Sum64(ra, tab, b) ==
           !!!PrefixFold64(PrefixFold64(!!!crc, tab, a, |a|), tab, b, |b|);
    PrefixFoldAppend64(!!!crc, tab, a, b);
  }

  // MakeTable64: 256 entries, each the register after eight steps.
  method {:vcs_split_on_every_assert} MakeTable64(poly: bv64) returns (tab: seq<bv64>)
    ensures |tab| == 256 && tab == Table64(poly)
  {
    Table64IsEntries64(poly);
    tab := [];
    var i := 0;
    while i < 256
      invariant 0 <= i <= 256
      invariant |tab| == i && tab == Table64(poly)[..i]
      decreases 256 - i
    {
      // Go loops eight times; the eight steps are written out here.
      tab := tab + [Steps8_64((i as bv8) as bv64, poly)];
      i := i + 1;
    }
  }

  // Update64: the table loop, start to finish.
  method {:vcs_split_on_every_assert} Update64(crc: bv64, tab: seq<bv64>, data: seq<bv8>) returns (rv: bv64)
    requires |tab| == 256
    ensures rv == Sum64(crc, tab, data)
  {
    Sum64Unfold64(crc, tab, data);
    PrefixFoldZero64(!!!crc, tab, data);
    var c := !!!crc;
    var i := 0;
    while i < |data|
      invariant 0 <= i <= |data|
      invariant c == PrefixFold64(!!!crc, tab, data, i)
      decreases |data| - i
    {
      PrefixFoldUnfold64(!!!crc, tab, data, i);
      c := Byte64(c, tab, data[i]);
      i := i + 1;
    }
    rv := !!!c;
  }

  // Checksum64 is Update64 from zero.
  method {:vcs_split_on_every_assert} Checksum64(tab: seq<bv64>, data: seq<bv8>) returns (rv: bv64)
    requires |tab| == 256
    ensures rv == Sum64(0, tab, data)
  {
    rv := Update64(0, tab, data);
  }
}
