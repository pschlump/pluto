// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 8 Dafny model for pluto/bitmap (bitmap/bitmap.go, bitcount.go,
// bitpos.go, bitop.go): the Redis bit-operation family over byte slices,
// with bytes as 8-bit vectors.  A nil buffer and an empty buffer are
// different values here because they are different to Redis.
//
// Proves:
//   - GetBit is the bit at the offset — bit 0 is the most significant bit of
//     byte 0 — and 0 past the end;
//   - SetBit leaves exactly the old buffer with that one bit changed,
//     zero-extended when it had to grow, and returns the bit's old value;
//     a bit that is not 0 or 1 (ErrBitValue) and an offset past
//     MaxBitOffset (ErrBitOffset) change nothing;
//   - BitCount is the number of set bits of the resolved range: indexes
//     count from the end when negative, start clamps up to 0 and end down
//     to the last element, in bytes or in bits;
//   - BitPos is the first offset of the resolved range whose bit is the one
//     asked for, with Redis's conventions: a nil buffer is an infinite zero
//     array; with no end given the right of the range counts as zero, so a
//     missing 0 is found just past the buffer, while with an end given it
//     is not found; the answer is a bit offset whatever the unit;
//   - BitOpAnd, BitOpOr, BitOpXor combine their sources byte by byte
//     (shorter sources read as zero, and AND clears the tail beyond a
//     shorter source), and BitOpNot complements every byte.
//
// Not modelled: ExecuteFieldOps (the BITFIELD get/set/incrby commands with
// their WRAP/SAT/FAIL overflow policies); the in-place/aliasing half of
// SetBit's contract (a buffer is a value here: what the returned buffer
// holds is proved, not that Go reused the caller's array); the nil
// shortcuts of BitCount and BitPos (the model computes the same answer);
// and the panics on a bad bit, a bad range unit, or a bad SetBit bit.
//
// The scans of the model are one bit at a time and its bit operations go
// one byte at a time, which is what the commands mean; Go's masked,
// word-skipping and word-counting loops in BitCount, BitPos and the BitOp
// word steps are tied to that definition by the differential tests (every
// two-byte buffer for a set of ranges, and longer buffers at random)
// rather than by proof.  What the model does carry of Go's code is the bit
// range resolution, which follows Go's statements, and the loops' bounds —
// the overlap of the sources, AND's cleared tail, the zero-extended growth.
//
// Solving note (as crc.dfy): the functions on bit-vectors are {:opaque};
// the lemmas combining their facts are split on every assertion and assert
// one merge each; and no shift in a proof has a variable amount on a wide
// word — the eight cases of BitIsShift have constant shifts, and a
// variable shift on a 64-bit word times out where the same law with a
// constant takes 0.1 s.

module BitmapModel {

  // -------------------------------------------------------------------------
  // 1. Bits of a byte
  // -------------------------------------------------------------------------

  // Bit j of b, most significant first — Redis's order inside a byte.
  function {:opaque} Bit(b: bv8, j: nat): bv8
    requires j < 8
    decreases 7 - j
  {
    if j == 7 then b & 1 else Bit(b >> 1, j + 1)
  }

  lemma BitUnfold(b: bv8, j: nat)
    requires j < 8
    ensures Bit(b, j) == (if j == 7 then b & 1 else Bit(b >> 1, j + 1))
  {
    assert Bit(b, j) == (if j == 7 then b & 1 else Bit(b >> 1, j + 1)) by {
      reveal Bit();
    }
  }

  // Go's expression for it: the byte shifted right by 7 - j, masked to one
  // bit.  Eight cases, so that every shift has a constant amount.
  lemma {:vcs_split_on_every_assert} BitIsShift(b: bv8, j: nat)
    requires j < 8
    ensures Bit(b, j) == (b >> (7 - j)) & 1
  {
    if j == 0 {
      assert Bit(b, 0) == (b >> 7) & 1 by {
        reveal Bit();
      }
    } else if j == 1 {
      assert Bit(b, 1) == (b >> 6) & 1 by {
        reveal Bit();
      }
    } else if j == 2 {
      assert Bit(b, 2) == (b >> 5) & 1 by {
        reveal Bit();
      }
    } else if j == 3 {
      assert Bit(b, 3) == (b >> 4) & 1 by {
        reveal Bit();
      }
    } else if j == 4 {
      assert Bit(b, 4) == (b >> 3) & 1 by {
        reveal Bit();
      }
    } else if j == 5 {
      assert Bit(b, 5) == (b >> 2) & 1 by {
        reveal Bit();
      }
    } else if j == 6 {
      assert Bit(b, 6) == (b >> 1) & 1 by {
        reveal Bit();
      }
    } else {
      assert Bit(b, 7) == (b >> 0) & 1 by {
        reveal Bit();
      }
  }
  }

  // A bit is 0 or 1.
  lemma BitIs01(b: bv8, j: nat)
    requires j < 8
    ensures Bit(b, j) == 0 || Bit(b, j) == 1
  {
    BitIsShift(b, j);
  }

  lemma BitZero(j: nat)
    requires j < 8
    ensures Bit(0 as bv8, j) == 0
  {
    BitIsShift(0 as bv8, j);
  }

  // The byte with bit j set to bit.
  function {:opaque} Put(b: bv8, j: nat, bit: bv8): bv8
    requires j < 8 && (bit == 0 || bit == 1)
    decreases 7 - j
  {
    if j == 7 then (b & 0xFE) | bit else (Put(b >> 1, j + 1, bit) << 1) | (b & 1)
  }

  lemma PutUnfold(b: bv8, j: nat, bit: bv8)
    requires j < 8 && (bit == 0 || bit == 1)
    ensures Put(b, j, bit) == (if j == 7 then (b & 0xFE) | bit
                               else (Put(b >> 1, j + 1, bit) << 1) | (b & 1))
  {
    assert Put(b, j, bit) == (if j == 7 then (b & 0xFE) | bit
                              else (Put(b >> 1, j + 1, bit) << 1) | (b & 1)) by {
      reveal Put();
    }
  }

  // Go's masks: setting is an or with the bit's mask, clearing an and with
  // its complement.
  lemma {:vcs_split_on_every_assert} PutIsMask(b: bv8, j: nat, bit: bv8)
    requires j < 8 && (bit == 0 || bit == 1)
    ensures Put(b, j, bit) ==
            (if bit == 1 then b | ((1 as bv8) << (7 - j)) else b & !!!((1 as bv8) << (7 - j)))
    decreases 7 - j
  {
    PutUnfold(b, j, bit);
    if j < 7 {
      PutIsMask(b >> 1, j + 1, bit);
      assert Put(b, j, bit) == (Put(b >> 1, j + 1, bit) << 1) | (b & 1);
    }
  }

  // Putting a bit changes that bit and no other.
  lemma {:vcs_split_on_every_assert} PutBits(b: bv8, j: nat, k: nat, bit: bv8)
    requires j < 8 && k < 8 && (bit == 0 || bit == 1)
    ensures Bit(Put(b, j, bit), j) == bit
    ensures k == j || Bit(Put(b, j, bit), k) == Bit(b, k)
  {
    PutIsMask(b, j, bit);
    var one := (1 as bv8) << (7 - j);
    BitIsShift(b, j);
    BitIsShift(Put(b, j, bit), j);
    if bit == 1 {
      assert Bit(Put(b, j, bit), j) == ((b | one) >> (7 - j)) & 1;
      assert ((b | one) >> (7 - j)) & 1 == 1;
    } else {
      assert Bit(Put(b, j, bit), j) == ((b & !!!one) >> (7 - j)) & 1;
      assert ((b & !!!one) >> (7 - j)) & 1 == 0;
    }
    if k != j {
      BitIsShift(b, k);
      BitIsShift(Put(b, j, bit), k);
      if bit == 1 {
        assert Bit(Put(b, j, bit), k) == ((b | one) >> (7 - k)) & 1;
        assert ((b | one) >> (7 - k)) & 1 == (b >> (7 - k)) & 1;
      } else {
        assert Bit(Put(b, j, bit), k) == ((b & !!!one) >> (7 - k)) & 1;
        assert ((b & !!!one) >> (7 - k)) & 1 == (b >> (7 - k)) & 1;
      }
    }
  }

  // -------------------------------------------------------------------------
  // 2. Buffers
  // -------------------------------------------------------------------------

  // A byte slice: nil, or a (possibly empty) sequence of bytes.
  datatype Buf = Nil | Buf(bytes: seq<bv8>)

  const MAX_BYTES: nat := 536870912
  const MAX_BIT_OFFSET: nat := 4294967295

  // Go's len(buf).
  function Len(buf: Buf): nat {
    match buf
    case Nil => 0
    case Buf(bs) => |bs|
  }

  // The byte at i, or 0 past the end (a nil buffer is all zeros).
  function {:opaque} ByteAt(buf: Buf, i: nat): bv8 {
    match buf
    case Nil => 0
    case Buf(bs) => if i < |bs| then bs[i] else 0
  }

  lemma ByteAtUnfold(buf: Buf, i: nat)
    ensures ByteAt(buf, i) == (match buf
                               case Nil => 0
                               case Buf(bs) => if i < |bs| then bs[i] else 0)
  {
    assert ByteAt(buf, i) == (match buf
                              case Nil => 0
                              case Buf(bs) => if i < |bs| then bs[i] else 0) by {
      reveal ByteAt();
    }
  }

  lemma {:vcs_split_on_every_assert} ByteAtPast(buf: Buf, i: nat)
    requires Len(buf) <= i
    ensures ByteAt(buf, i) == 0
  {
    ByteAtUnfold(buf, i);
  }

  // The buffer zero-extended to n bytes: Go's make([]byte, n) and copy.
  function {:opaque} Extended(buf: Buf, n: nat): seq<bv8>
    ensures |Extended(buf, n)| == n
    decreases n
  {
    if n == 0 then [] else Extended(buf, n - 1) + [ByteAt(buf, n - 1)]
  }

  lemma {:vcs_split_on_every_assert} ExtendedLength(buf: Buf, n: nat)
    ensures |Extended(buf, n)| == n
    decreases n
  {
    if n > 0 {
      ExtendedLength(buf, n - 1);
      assert Extended(buf, n) == Extended(buf, n - 1) + [ByteAt(buf, n - 1)] by {
        reveal Extended();
      }
    } else {
      assert Extended(buf, 0) == [] by {
        reveal Extended();
      }
    }
  }

  lemma ExtendedUnfold(buf: Buf, n: nat)
    requires n > 0
    ensures Extended(buf, n) == Extended(buf, n - 1) + [ByteAt(buf, n - 1)]
  {
    assert Extended(buf, n) == Extended(buf, n - 1) + [ByteAt(buf, n - 1)] by {
      reveal Extended();
    }
  }

  // Its bytes are the buffer's.
  lemma {:vcs_split_on_every_assert} ExtendedAt(buf: Buf, n: nat, k: nat)
    requires k < n
    ensures Extended(buf, n)[k] == ByteAt(buf, k)
    decreases n
  {
    ExtendedLength(buf, n - 1);
    ExtendedUnfold(buf, n);
    if k < n - 1 {
      ExtendedAt(buf, n - 1, k);
    }
  }

  // The bit at offset o: bit 0 is the most significant bit of byte 0, bit 7
  // its least significant, bit 8 the most significant of byte 1.
  function {:opaque} At(buf: Buf, o: nat): bv8 {
    Bit(ByteAt(buf, o / 8), o % 8)
  }

  lemma AtUnfold(buf: Buf, o: nat)
    ensures At(buf, o) == Bit(ByteAt(buf, o / 8), o % 8)
  {
    assert At(buf, o) == Bit(ByteAt(buf, o / 8), o % 8) by {
      reveal At();
    }
  }

  lemma AtNil(buf: Buf, o: nat)
    requires buf.Nil?
    ensures At(buf, o) == 0
  {
    AtUnfold(buf, o);
    ByteAtUnfold(buf, o / 8);
    BitZero(o % 8);
  }

  // -------------------------------------------------------------------------
  // 3. GetBit and SetBit
  // -------------------------------------------------------------------------

  // Go's GetBit.
  method {:vcs_split_on_every_assert} GetBit(buf: Buf, offset: nat) returns (value: bv8)
    ensures value == At(buf, offset)
    ensures value == 0 || value == 1
  {
    var i := offset / 8;
    AtUnfold(buf, offset);
    if buf.Nil? || i >= Len(buf) {
      ByteAtPast(buf, i);
      BitZero(offset % 8);
      value := 0;
    } else {
      assert ByteAt(buf, i) == buf.bytes[i] by {
        ByteAtUnfold(buf, i);
      }
      var sh := 7 - offset % 8;
      value := (buf.bytes[i] >> sh) & 1;
      BitIsShift(buf.bytes[i], offset % 8);
    }
  }

  // What a successful SetBit leaves: the buffer, zero-extended to hold the
  // offset when it has to grow, with the one bit set.
  ghost function {:opaque} WithBit(buf: Buf, o: nat, bit: bv8): Buf
    requires bit == 0 || bit == 1
  {
    var i := o / 8;
    if i < Len(buf) then Buf(buf.bytes[i := Put(buf.bytes[i], o % 8, bit)])
    else Buf(Extended(buf, i + 1)[i := Put(ByteAt(buf, i), o % 8, bit)])
  }

  lemma WithBitUnfold(buf: Buf, o: nat, bit: bv8)
    requires bit == 0 || bit == 1
    ensures WithBit(buf, o, bit) ==
            (var i := o / 8;
             if i < Len(buf) then Buf(buf.bytes[i := Put(buf.bytes[i], o % 8, bit)])
             else Buf(Extended(buf, i + 1)[i := Put(ByteAt(buf, i), o % 8, bit)]))
  {
    assert WithBit(buf, o, bit) ==
           (var i := o / 8;
            if i < Len(buf) then Buf(buf.bytes[i := Put(buf.bytes[i], o % 8, bit)])
            else Buf(Extended(buf, i + 1)[i := Put(ByteAt(buf, i), o % 8, bit)])) by {
      reveal WithBit();
    }
  }

  // The result holds the offset, and is never shorter than the buffer.
  lemma {:vcs_split_on_every_assert} WithBitLen(buf: Buf, o: nat, bit: bv8)
    requires bit == 0 || bit == 1
    ensures Len(buf) <= Len(WithBit(buf, o, bit))
    ensures o / 8 < Len(WithBit(buf, o, bit))
    ensures Len(WithBit(buf, o, bit)) == (if o / 8 < Len(buf) then Len(buf) else o / 8 + 1)
  {
    ExtendedLength(buf, o / 8 + 1);
    WithBitUnfold(buf, o, bit);
  }

  lemma {:vcs_split_on_every_assert} WithBitChanged(buf: Buf, o: nat, bit: bv8)
    requires bit == 0 || bit == 1
    ensures At(WithBit(buf, o, bit), o) == bit
  {
    var i := o / 8;
    WithBitUnfold(buf, o, bit);
    AtUnfold(WithBit(buf, o, bit), o);
    if i < Len(buf) {
      assert WithBit(buf, o, bit) == Buf(buf.bytes[i := Put(buf.bytes[i], o % 8, bit)]);
      ByteAtUnfold(WithBit(buf, o, bit), i);
      assert Len(WithBit(buf, o, bit)) == Len(buf);
      assert WithBit(buf, o, bit).bytes[i] == Put(buf.bytes[i], o % 8, bit);
      PutBits(buf.bytes[i], o % 8, o % 8, bit);
    } else {
      var grown := Extended(buf, i + 1);
      assert WithBit(buf, o, bit) == Buf(grown[i := Put(ByteAt(buf, i), o % 8, bit)]);
      ExtendedLength(buf, i + 1);
      ExtendedUnfold(buf, i + 1);
      ByteAtPast(buf, i);
      ByteAtUnfold(WithBit(buf, o, bit), i);
      assert WithBit(buf, o, bit).bytes[i] == Put(0 as bv8, o % 8, bit);
      PutBits(0 as bv8, o % 8, o % 8, bit);
    }
  }

  // No other bit of the buffer changes.
  lemma {:vcs_split_on_every_assert} WithBitSame(buf: Buf, o: nat, p: nat, bit: bv8)
    requires bit == 0 || bit == 1
    requires p != o
    ensures At(WithBit(buf, o, bit), p) == At(buf, p)
  {
    var i := o / 8;
    var q := p / 8;
    WithBitUnfold(buf, o, bit);
    AtUnfold(WithBit(buf, o, bit), p);
    AtUnfold(buf, p);
    if i < Len(buf) {
      assert WithBit(buf, o, bit) == Buf(buf.bytes[i := Put(buf.bytes[i], o % 8, bit)]);
      ByteAtUnfold(WithBit(buf, o, bit), q);
      ByteAtUnfold(buf, q);
      assert Len(WithBit(buf, o, bit)) == Len(buf);
      if q == i {
        // Same byte, another bit.
        assert p % 8 != o % 8;
        assert WithBit(buf, o, bit).bytes[q] == Put(buf.bytes[i], o % 8, bit);
        PutBits(buf.bytes[i], o % 8, p % 8, bit);
      }
    } else {
      var grown := Extended(buf, i + 1);
      assert WithBit(buf, o, bit) == Buf(grown[i := Put(ByteAt(buf, i), o % 8, bit)]);
      ExtendedLength(buf, i + 1);
      ExtendedUnfold(buf, i + 1);
      ByteAtUnfold(WithBit(buf, o, bit), q);
      ByteAtUnfold(buf, q);
      if q < i {
        ExtendedAt(buf, i + 1, q);
      } else if q == i {
        assert p % 8 != o % 8;
        ByteAtPast(buf, q);
        assert WithBit(buf, o, bit).bytes[q] == Put(0 as bv8, o % 8, bit);
        PutBits(0 as bv8, o % 8, p % 8, bit);
        BitZero(p % 8);
      }
    }
  }

  // Go's SetBit.  err is 0 for success, 1 for ErrBitValue, 2 for
  // ErrBitOffset; on error the buffer comes back unchanged.
  method {:vcs_split_on_every_assert} SetBit(buf: Buf, offset: nat, bit: int)
    returns (rv: Buf, previous: bv8, err: int)
    ensures 0 <= err <= 2
    ensures err != 0 ==> rv == buf && previous == 0
    ensures err == 1 <==> (bit != 0 && bit != 1)
    ensures err == 2 <==> ((bit == 0 || bit == 1) && offset > MAX_BIT_OFFSET)
    ensures err == 0 <==> ((bit == 0 || bit == 1) && offset <= MAX_BIT_OFFSET)
    ensures err == 0 ==> (previous == At(buf, offset) &&
                          rv == WithBit(buf, offset, if bit == 1 then 1 else 0))
  {
    if bit != 0 && bit != 1 {
      return buf, 0, 1;
    }
    if offset > MAX_BIT_OFFSET {
      return buf, 0, 2;
    }
    var b: bv8 := if bit == 1 then 1 else 0;
    var i := offset / 8;
    var bytes := if buf.Nil? then [] else buf.bytes;
    if i >= Len(buf) {
      // Go's make([]byte, i+1) and copy: the buffer, then zeros.
      bytes := Extended(buf, i + 1);
      ExtendedLength(buf, i + 1);
      ExtendedUnfold(buf, i + 1);
      assert bytes[i] == ByteAt(buf, i);
      assert ByteAt(buf, i) == (match buf
                               case Nil => 0
                               case Buf(bs) => if i < |bs| then bs[i] else 0) by {
        ByteAtUnfold(buf, i);
      }
    } else {
      assert bytes == buf.bytes;
      assert ByteAt(buf, i) == (match buf
                               case Nil => 0
                               case Buf(bs) => if i < |bs| then bs[i] else 0) by {
        ByteAtUnfold(buf, i);
      }
      assert ByteAt(buf, i) == bytes[i];
    }
    var sh := 7 - offset % 8;
    previous := (bytes[i] >> sh) & 1;
    BitIsShift(bytes[i], offset % 8);
    AtUnfold(buf, offset);
    ByteAtUnfold(buf, i);
    var one := (1 as bv8) << sh;
    var before := bytes[i];
    bytes := bytes[i := (if bit == 1 then bytes[i] | one else bytes[i] & !!!one)];
    PutIsMask(before, offset % 8, b);
    ExtendedLength(buf, i + 1);
    WithBitUnfold(buf, offset, b);
    rv := Buf(bytes);
    err := 0;
  }

  // -------------------------------------------------------------------------
  // 4. Ranges: BitCount and BitPos
  // -------------------------------------------------------------------------

  datatype Unit = ByteUnit | BitUnit

  // Go's range resolution, shared by BitCount and BitPos: a negative index
  // counts back from the end (in the range's unit), start clamps up to 0 and
  // end down to the last element.  total is the buffer's length in that
  // unit.  An empty range comes back as (s, e) with s > e.
  function {:opaque} Range(total: nat, start: int, end: int): (nat, int) {
    var s := if start < 0 then start + total else start;
    var e := if end < 0 then end + total else end;
    var s1: nat := if s < 0 then 0 else s;
    var e1 := if e < 0 then 0 else e;
    (s1, if e1 >= total then total - 1 else e1)
  }

  lemma RangeUnfold(total: nat, start: int, end: int)
    ensures Range(total, start, end) ==
            (var s := if start < 0 then start + total else start;
             var e := if end < 0 then end + total else end;
             var s1: nat := if s < 0 then 0 else s;
             var e1 := if e < 0 then 0 else e;
             (s1, if e1 >= total then total - 1 else e1))
  {
    assert Range(total, start, end) ==
           (var s := if start < 0 then start + total else start;
            var e := if end < 0 then end + total else end;
            var s1: nat := if s < 0 then 0 else s;
            var e1 := if e < 0 then 0 else e;
            (s1, if e1 >= total then total - 1 else e1)) by {
      reveal Range();
    }
  }

  // The end never passes the last element.
  lemma RangeEnd(total: nat, start: int, end: int)
    ensures Range(total, start, end).1 <= total - 1
  {
    RangeUnfold(total, start, end);
  }

  // The bit offsets of the resolved range: whole bytes for ByteUnit, single
  // bits for BitUnit.  Empty is (lo, hi) = (1, 0).
  function {:opaque} BitRange(total: nat, start: int, end: int, unit: Unit): (nat, int) {
    var r := Range(total, start, end);
    if r.0 > r.1 then (1, 0)
    else if unit == ByteUnit then (8 * r.0, 8 * r.1 + 7)
    else (r.0, r.1)
  }

  lemma BitRangeUnfold(total: nat, start: int, end: int, unit: Unit)
    ensures BitRange(total, start, end, unit) ==
            (var r := Range(total, start, end);
             if r.0 > r.1 then (1, 0)
             else if unit == ByteUnit then (8 * r.0, 8 * r.1 + 7)
             else (r.0, r.1))
  {
    assert BitRange(total, start, end, unit) ==
           (var r := Range(total, start, end);
            if r.0 > r.1 then (1, 0)
            else if unit == ByteUnit then (8 * r.0, 8 * r.1 + 7)
            else (r.0, r.1)) by {
      reveal BitRange();
    }
  }

  // A resolved bit range starts no later than one past its end, and is
  // empty only as (1, 0).
  lemma {:vcs_split_on_every_assert} BitRangeShape(total: nat, start: int, end: int, unit: Unit)
    ensures var r := BitRange(total, start, end, unit);
            r.0 <= r.1 + 1 && (r.0 > r.1 ==> r.0 == 1 && r.1 == 0)
  {
    BitRangeUnfold(total, start, end, unit);
    RangeUnfold(total, start, end);
  }

  // The number of set bits at offsets lo..hi.
  ghost function {:opaque} CountBits(buf: Buf, lo: nat, hi: int): nat
    decreases if hi < lo then 0 else hi - lo + 1
  {
    if lo > hi then 0
    else (if At(buf, lo) == 1 then 1 else 0) + CountBits(buf, lo + 1, hi)
  }

  lemma CountBitsUnfold(buf: Buf, lo: nat, hi: int)
    ensures CountBits(buf, lo, hi) ==
            (if lo > hi then 0 else (if At(buf, lo) == 1 then 1 else 0) + CountBits(buf, lo + 1, hi))
  {
    assert CountBits(buf, lo, hi) ==
           (if lo > hi then 0 else (if At(buf, lo) == 1 then 1 else 0) + CountBits(buf, lo + 1, hi)) by {
      reveal CountBits();
    }
  }

  // A range one offset longer at the top.
  lemma {:vcs_split_on_every_assert} CountBitsSnoc(buf: Buf, lo: nat, hi: int)
    requires lo <= hi
    ensures CountBits(buf, lo, hi) ==
            CountBits(buf, lo, hi - 1) + (if At(buf, hi as nat) == 1 then 1 else 0)
    decreases hi - lo
  {
    if lo == hi {
      CountBitsUnfold(buf, lo, hi);
      CountBitsUnfold(buf, lo + 1, hi);
      CountBitsUnfold(buf, lo, hi - 1);
    } else {
      CountBitsUnfold(buf, lo, hi);
      CountBitsSnoc(buf, lo + 1, hi);
      CountBitsUnfold(buf, lo + 1, hi - 1);
      CountBitsUnfold(buf, lo, hi - 1);
    }
  }

  // Go's BitCount: the set bits of the resolved range.  (Go's popcount is
  // word-wise; this is one bit at a time, which is what it counts.)
  method {:vcs_split_on_every_assert} BitCount(buf: Buf, start: int, end: int, unit: Unit)
    returns (count: int)
    ensures var r := BitRange(if unit == BitUnit then 8 * Len(buf) else Len(buf), start, end, unit);
            count == CountBits(buf, r.0, r.1)
  {
    // Go's statements: the length in the unit, then the indexes.
    var total: nat := if unit == BitUnit then Len(buf) * 8 else Len(buf);
    var r := BitRange(total, start, end, unit);
    BitRangeShape(total, start, end, unit);
    var lo := r.0;
    var hi := r.1;
    count := 0;
    var o := lo;
    CountBitsUnfold(buf, lo, lo - 1);
    while o <= hi
      invariant lo <= o && o <= hi + 1
      invariant count == CountBits(buf, lo, o - 1)
      decreases hi - o
    {
      var v := GetBit(buf, o);
      CountBitsSnoc(buf, lo, o);
      if v == 1 {
        count := count + 1;
      }
      o := o + 1;
    }
  }

  // The first offset in lo..hi whose bit is the one asked for, or -1.
  ghost function {:opaque} FirstBit(buf: Buf, lo: nat, hi: int, bit: bv8): int
    requires bit == 0 || bit == 1
    decreases if hi < lo then 0 else hi - lo + 1
  {
    if lo > hi then -1
    else if At(buf, lo) == bit then lo
    else FirstBit(buf, lo + 1, hi, bit)
  }

  lemma FirstBitUnfold(buf: Buf, lo: nat, hi: int, bit: bv8)
    requires bit == 0 || bit == 1
    ensures FirstBit(buf, lo, hi, bit) ==
            (if lo > hi then -1
             else if At(buf, lo) == bit then lo
             else FirstBit(buf, lo + 1, hi, bit))
  {
    assert FirstBit(buf, lo, hi, bit) ==
           (if lo > hi then -1
            else if At(buf, lo) == bit then lo
            else FirstBit(buf, lo + 1, hi, bit)) by {
      reveal FirstBit();
    }
  }

  // A range one offset longer at the top: the earlier answer if there was
  // one, else the new offset if it matches, else -1.
  lemma {:vcs_split_on_every_assert} FirstBitSnoc(buf: Buf, lo: nat, hi: int, bit: bv8)
    requires lo <= hi
    requires bit == 0 || bit == 1
    ensures var f := FirstBit(buf, lo, hi - 1, bit);
            FirstBit(buf, lo, hi, bit) ==
            (if f != -1 then f else if At(buf, hi as nat) == bit then hi else -1)
    decreases hi - lo
  {
    if lo == hi {
      FirstBitUnfold(buf, lo, hi, bit);
      FirstBitUnfold(buf, lo + 1, hi, bit);
      FirstBitUnfold(buf, lo, hi - 1, bit);
    } else {
      FirstBitUnfold(buf, lo, hi, bit);
      FirstBitSnoc(buf, lo + 1, hi, bit);
      FirstBitUnfold(buf, lo + 1, hi - 1, bit);
      FirstBitUnfold(buf, lo, hi - 1, bit);
    }
  }

  // The range BitPos scans: with no end given it reaches the last element.
  function {:opaque} PosRange(n: nat, start: int, end: int, unit: Unit, endGiven: bool): (nat, int) {
    BitRange(if unit == BitUnit then 8 * n else n, start,
             if endGiven then end else (if unit == BitUnit then 8 * n - 1 else n - 1), unit)
  }

  lemma PosRangeUnfold(n: nat, start: int, end: int, unit: Unit, endGiven: bool)
    ensures PosRange(n, start, end, unit, endGiven) ==
            BitRange(if unit == BitUnit then 8 * n else n, start,
                     if endGiven then end else (if unit == BitUnit then 8 * n - 1 else n - 1), unit)
  {
    assert PosRange(n, start, end, unit, endGiven) ==
           BitRange(if unit == BitUnit then 8 * n else n, start,
                    if endGiven then end else (if unit == BitUnit then 8 * n - 1 else n - 1), unit) by {
      reveal PosRange();
    }
  }

  // Go's BitPos.  A nil buffer is an infinite zero array.  Otherwise the
  // answer is the first matching offset of the range; when there is none, a
  // 0 with no end given is the first offset past the range (its right counts
  // as zero), and anything else is not found.
  method {:vcs_split_on_every_assert} BitPos(buf: Buf, bit: int, start: int, end: int, unit: Unit,
                                           endGiven: bool)
    returns (pos: int, found: bool)
    requires bit == 0 || bit == 1
    ensures buf.Nil? ==> (bit == 1 ==> (pos == -1 && !found)) && (bit == 0 ==> (pos == 0 && found))
    ensures !buf.Nil? ==>
            var r := PosRange(Len(buf), start, end, unit, endGiven);
            var b: bv8 := if bit == 1 then 1 else 0;
            var first := FirstBit(buf, r.0, r.1, b);
            (first != -1 ==> pos == first && found) &&
            (first == -1 && bit == 0 && !endGiven && r.0 <= r.1 ==> pos == r.1 + 1 && found) &&
            (first == -1 && (bit == 1 || endGiven || r.0 > r.1) ==> pos == -1 && !found)
  {
    var b: bv8 := if bit == 1 then 1 else 0;
    if buf.Nil? {
      // A missing key is an infinite zero array.
      if bit == 1 {
        return -1, false;
      }
      return 0, true;
    }
    // Go's statements: with no end given the range reaches the last element.
    var total: nat := if unit == BitUnit then Len(buf) * 8 else Len(buf);
    var e0 := if endGiven then end else total - 1;
    var r := BitRange(total, start, e0, unit);
    PosRangeUnfold(Len(buf), start, end, unit, endGiven);
    BitRangeShape(total, start, e0, unit);
    var lo := r.0;
    var hi := r.1;
    pos := -1;
    var o := lo;
    FirstBitUnfold(buf, lo, lo - 1, b);
    while o <= hi
      invariant lo <= o && o <= hi + 1
      invariant pos == FirstBit(buf, lo, o - 1, b)
      decreases hi - o
    {
      var v := GetBit(buf, o);
      FirstBitSnoc(buf, lo, o, b);
      if v == b && pos == -1 {
        pos := o;
      }
      o := o + 1;
    }
    if pos != -1 {
      return pos, true;
    }
    if bit == 0 && !endGiven && lo <= hi {
      // The right of the range counts as zero: the first bit past it.
      return hi + 1, true;
    }
    return -1, false;
  }

  // -------------------------------------------------------------------------
  // 5. BitOpAnd, BitOpOr, BitOpXor, BitOpNot
  // -------------------------------------------------------------------------

  // The byte at i of a source, zero past its end (a nil source is empty).
  function {:opaque} SrcAt(s: seq<bv8>, i: nat): bv8 {
    if i < |s| then s[i] else 0
  }

  lemma SrcAtUnfold(s: seq<bv8>, i: nat)
    ensures SrcAt(s, i) == (if i < |s| then s[i] else 0)
  {
    assert SrcAt(s, i) == (if i < |s| then s[i] else 0) by {
      reveal SrcAt();
    }
  }

  // The sources combined left to right, byte by byte: the first source as
  // it is, each later one combined in.  (Zero for no source, which only
  // arises with an empty result.)
  function {:opaque} FoldOp(op: int, srcs: seq<seq<bv8>>, i: nat): bv8
    decreases |srcs|
  {
    if |srcs| == 0 then 0
    else if |srcs| == 1 then SrcAt(srcs[0], i)
    else Op2(op, FoldOp(op, srcs[..|srcs| - 1], i), SrcAt(srcs[|srcs| - 1], i))
  }

  lemma FoldOpUnfold(op: int, srcs: seq<seq<bv8>>, i: nat)
    ensures FoldOp(op, srcs, i) ==
            (if |srcs| == 0 then 0
             else if |srcs| == 1 then SrcAt(srcs[0], i)
             else Op2(op, FoldOp(op, srcs[..|srcs| - 1], i), SrcAt(srcs[|srcs| - 1], i)))
  {
    assert FoldOp(op, srcs, i) ==
           (if |srcs| == 0 then 0
            else if |srcs| == 1 then SrcAt(srcs[0], i)
            else Op2(op, FoldOp(op, srcs[..|srcs| - 1], i), SrcAt(srcs[|srcs| - 1], i))) by {
      reveal FoldOp();
    }
  }

  // One source more.
  lemma {:vcs_split_on_every_assert} FoldOpSnoc(op: int, srcs: seq<seq<bv8>>, s: seq<bv8>, i: nat)
    requires |srcs| > 0
    ensures FoldOp(op, srcs + [s], i) == Op2(op, FoldOp(op, srcs, i), SrcAt(s, i))
  {
    assert |srcs + [s]| == |srcs| + 1;
    FoldOpUnfold(op, srcs + [s], i);
    FoldOpUnfold(op, srcs, i);
    assert (srcs + [s])[..|srcs + [s]| - 1] == srcs;
    assert (srcs + [s])[|srcs + [s]| - 1] == s;
  }

  // Go's make([]byte, maxlen) and copy from the first source: the first
  // source's bytes, zero beyond its end (all zeros with no source).
  function {:opaque} Initial(srcs: seq<seq<bv8>>, n: nat): seq<bv8>
    ensures |Initial(srcs, n)| == n
    decreases n
  {
    if n == 0 then []
    else Initial(srcs, n - 1) + [if |srcs| > 0 then SrcAt(srcs[0], n - 1) else 0]
  }

  lemma {:vcs_split_on_every_assert} InitialAt(srcs: seq<seq<bv8>>, n: nat, k: nat)
    requires k < n
    ensures Initial(srcs, n)[k] == (if |srcs| > 0 then SrcAt(srcs[0], k) else 0)
    decreases n
  {
    if k < n - 1 {
      InitialAt(srcs, n - 1, k);
      assert Initial(srcs, n)[..n - 1] == Initial(srcs, n - 1) by {
        reveal Initial();
      }
    } else {
      assert Initial(srcs, n) == Initial(srcs, n - 1) + [if |srcs| > 0 then SrcAt(srcs[0], n - 1) else 0] by {
        reveal Initial();
      }
    }
  }

  // The longest source.
  ghost function {:opaque} MaxLen(srcs: seq<seq<bv8>>): nat
    decreases |srcs|
  {
    if |srcs| == 0 then 0
    else
      var m := MaxLen(srcs[..|srcs| - 1]);
      if |srcs[|srcs| - 1]| > m then |srcs[|srcs| - 1]| else m
  }

  lemma MaxLenUnfold(srcs: seq<seq<bv8>>)
    ensures MaxLen(srcs) ==
            (if |srcs| == 0 then 0
             else
               var m := MaxLen(srcs[..|srcs| - 1]);
               if |srcs[|srcs| - 1]| > m then |srcs[|srcs| - 1]| else m)
  {
    assert MaxLen(srcs) ==
           (if |srcs| == 0 then 0
            else
              var m := MaxLen(srcs[..|srcs| - 1]);
              if |srcs[|srcs| - 1]| > m then |srcs[|srcs| - 1]| else m) by {
      reveal MaxLen();
    }
  }

  // The byte operators: 0 is AND, 1 OR, 2 XOR.
  function Op2(op: int, a: bv8, b: bv8): bv8 {
    if op == 0 then a & b else if op == 1 then a | b else a ^ b
  }

  // Go's BitOpAnd (op 0), BitOpOr (1) and BitOpXor (2): the result is as
  // long as the longest source; it starts as the first source and every
  // later one is combined in over their overlap, byte by byte here where Go
  // goes word by word and then byte by byte; AND also clears the tail
  // beyond a shorter source, where that source reads as 0.
  method {:vcs_split_on_every_assert} BitOp(op: int, srcs: seq<seq<bv8>>) returns (res: seq<bv8>)
    requires 0 <= op <= 2
    ensures |res| == MaxLen(srcs)
    ensures forall i {:trigger res[i]} :: 0 <= i < |res| ==> res[i] == FoldOp(op, srcs, i)
  {
    var maxlen := 0;
    var m := 0;
    MaxLenUnfold(srcs[..0]);
    while m < |srcs|
      invariant 0 <= m <= |srcs|
      invariant maxlen == MaxLen(srcs[..m])
      decreases |srcs| - m
    {
      MaxLenUnfold(srcs[..m + 1]);
      assert srcs[..m + 1][..m] == srcs[..m];
      assert srcs[..m + 1][m] == srcs[m];
      if |srcs[m]| > maxlen {
        maxlen := |srcs[m]|;
      }
      m := m + 1;
    }
    assert srcs[..|srcs|] == srcs;
    // Go's make and copy: the first source, zero beyond its end.
    res := Initial(srcs, maxlen);
    // Which is the fold over the first source alone.
    if |srcs| > 0 {
      assert srcs[..1][0] == srcs[0];
      forall i | 0 <= i < |res|
        ensures res[i] == FoldOp(op, srcs[..1], i)
      {
        InitialAt(srcs, maxlen, i);
        assert res[i] == SrcAt(srcs[0], i);
        assert FoldOp(op, srcs[..1], i) == SrcAt(srcs[..1][0], i) by {
          FoldOpUnfold(op, srcs[..1], i);
        }
      }
    }
    var k := 1;
    while k < |srcs|
      invariant 1 <= k && (k <= |srcs| || |srcs| == 0)
      invariant |res| == maxlen && maxlen == MaxLen(srcs)
      invariant forall i {:trigger res[i]} :: 0 <= i < |res| ==> res[i] == FoldOp(op, srcs[..k], i)
      decreases |srcs| - k
    {
      var s := srcs[k];
      var n := if |s| > maxlen then maxlen else |s|;
      // The overlap with this source.
      var i := 0;
      while i < n
        invariant 0 <= i <= n
        invariant |res| == maxlen
        invariant forall j {:trigger res[j]} :: 0 <= j < i ==>
                 res[j] == Op2(op, FoldOp(op, srcs[..k], j), SrcAt(s, j))
        invariant forall j {:trigger res[j]} :: i <= j < |res| ==> res[j] == FoldOp(op, srcs[..k], j)
        decreases n - i
      {
        SrcAtUnfold(s, i);
        res := res[i := Op2(op, res[i], s[i])];
        i := i + 1;
      }
      if op == 0 && n < maxlen {
        // AND with this source's zero padding clears the tail.
        var c := n;
        while c < maxlen
          invariant n <= c <= maxlen
          invariant |res| == maxlen
          invariant forall j {:trigger res[j]} :: 0 <= j < c ==>
                   res[j] == Op2(op, FoldOp(op, srcs[..k], j), SrcAt(s, j))
          invariant forall j {:trigger res[j]} :: c <= j < |res| ==> res[j] == FoldOp(op, srcs[..k], j)
          decreases maxlen - c
        {
          SrcAtUnfold(s, c);
          res := res[c := 0];
          c := c + 1;
        }
      }
      // The whole buffer is now combined with this source.
      assert forall i | 0 <= i < |res| :: res[i] == Op2(op, FoldOp(op, srcs[..k], i), SrcAt(s, i)) by {
        forall i | 0 <= i < |res|
          ensures res[i] == Op2(op, FoldOp(op, srcs[..k], i), SrcAt(s, i))
        {
          SrcAtUnfold(s, i);
          if i >= n && op != 0 {
            // Past this source's end it reads as zero, which changes nothing.
            assert Op2(op, FoldOp(op, srcs[..k], i), 0) == FoldOp(op, srcs[..k], i);
          }
        }
      }
      // Which is the fold over one source more.
      assert srcs[..k + 1] == srcs[..k] + [srcs[k]];
      assert forall i | 0 <= i < |res| :: res[i] == FoldOp(op, srcs[..k + 1], i) by {
        forall i | 0 <= i < |res|
          ensures res[i] == FoldOp(op, srcs[..k + 1], i)
        {
          FoldOpSnoc(op, srcs[..k], srcs[k], i);
        }
      }
      k := k + 1;
    }
  }

  // Go's BitOpNot: every byte complemented, byte by byte here where Go
  // goes word by word and then byte by byte.
  method {:vcs_split_on_every_assert} BitOpNot(src: seq<bv8>) returns (res: seq<bv8>)
    ensures |res| == |src|
    ensures forall i {:trigger res[i]} :: 0 <= i < |res| ==> res[i] == !!!src[i]
  {
    res := seq(|src|, i => 0 as bv8);
    var i := 0;
    while i < |src|
      invariant 0 <= i <= |src|
      invariant |res| == |src|
      invariant forall j {:trigger res[j]} :: 0 <= j < i ==> res[j] == !!!src[j]
      decreases |src| - i
    {
      res := res[i := !!!src[i]];
      i := i + 1;
    }
  }
}
