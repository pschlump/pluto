// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 8 Dafny model for pluto/hashing (hashing/hash_code.go, hasher.go,
// hashing.go, murmur3.go, siphash.go, farmhash.go, fingerprint2011.go,
// rendezvous.go) and pluto/internal/murmur3 (murmur3.go), modelled with
// Dafny's bit-vectors (bv8 … bv64), so that every shift, rotate, xor,
// multiply and add is Go's own; a Go string is its sequence of bytes.
//
// Proves:
//   - HashCode's integer accessors are the endian reading of the bytes:
//     AsUint64 is the big-endian word of the first eight bytes, or the same
//     word of those bytes reversed for a little-endian code; PadToUint64
//     zero-extends a short code on the side its order says; AsUint32 and
//     AsInt32/AsInt64 likewise.  Round trips: a word's little-endian bytes
//     decode back to it, and so do those bytes reversed under the other
//     order (EndianRoundTrip32 / 64, EndianSwap64); Equal is identity;
//     CombineOrdered is the byte-wise multiply-by-37/xor recurrence and
//     CombineUnordered the byte-wise sum, over the codes in order;
//   - the hasher is chunk-independent: what it hashes depends only on the
//     bytes put into it, not on how they were split into Put calls, and each
//     Put appends exactly the little-endian bytes of its value;
//   - Rendezvous (and RendezvousString, which is the same function of the
//     bytes) returns the node of highest weight, the first one on a tie;
//     with all weights distinct it picks the same node whatever the node
//     order (RendezvousPermute); and adding a node moves a key only when the
//     new node wins outright (RendezvousAppend) — so removing a node remaps
//     only the keys assigned to it;
//   - the hash primitives (MurmurHash3 x86 32-bit, MurmurHash3 x64 128-bit,
//     SipHash-2-4, FarmHash Fingerprint64, FarmHash Fingerprint2011) are
//     modelled statement for statement; Dafny proves that each terminates
//     and reads only bytes that are there.
//
// Not modelled: ConsistentHash (its division is floating-point, and its
// termination is a probabilistic property of the linear congruential step);
// the standard-library wrappers of stdlib.go (MD5, SHA-1, SHA-256, SHA-512,
// CRC-32, CRC-32C, Adler-32) and HashObject's generic funnels; WriteBytesTo,
// String, the Float32/Float64 puts; and every documented panic (the model
// takes valid orders, non-nil functions, and hashes of at least 64 bits
// where Rendezvous needs them).
//
// Solving note (as crc.dfy): the functions on bit-vectors are {:opaque};
// the lemmas combining their facts are split on every assertion and assert
// one merge each; the lemmas stating a definition are not split.

module HashingModel {
  // -------------------------------------------------------------------------
  // 1. Words and bytes
  // -------------------------------------------------------------------------

  // A count as Go writes it to a fixed-width word (the lengths put by
  // Rendezvous are far below the modulus).
  function ToBv16(n: nat): bv16 {
    (n % 65536) as bv16
  }

  function ToBv32(n: nat): bv32 {
    (n % 4294967296) as bv32
  }

  function ToBv64(n: nat): bv64 {
    (n % 18446744073709551616) as bv64
  }

  // The bytes of a word, least significant first.
  function LeBytes16(v: bv16): seq<bv8> {
    [(v & (0xFF as bv16)) as bv8, ((v >> 8) & (0xFF as bv16)) as bv8]
  }

  function LeBytes32(v: bv32): seq<bv8> {
    [(v & (0xFF as bv32)) as bv8, ((v >> 8) & (0xFF as bv32)) as bv8,
     ((v >> 16) & (0xFF as bv32)) as bv8, ((v >> 24) & (0xFF as bv32)) as bv8]
  }

  function LeBytes64(v: bv64): seq<bv8> {
    [(v & (0xFF as bv64)) as bv8, ((v >> 8) & (0xFF as bv64)) as bv8,
     ((v >> 16) & (0xFF as bv64)) as bv8, ((v >> 24) & (0xFF as bv64)) as bv8,
     ((v >> 32) & (0xFF as bv64)) as bv8, ((v >> 40) & (0xFF as bv64)) as bv8,
     ((v >> 48) & (0xFF as bv64)) as bv8, ((v >> 56) & (0xFF as bv64)) as bv8]
  }

  // The big-endian word of the first n bytes of d: d[0] is the most
  // significant.
  ghost function {:opaque} Word(d: seq<bv8>, n: nat): bv64
    requires n <= 8 && n <= |d|
    decreases n
  {
    if n == 0 then 0 else (Word(d, n - 1) << 8) | (d[n - 1] as bv64)
  }

  lemma WordZero(d: seq<bv8>)
    ensures Word(d, 0) == 0
  {
    assert Word(d, 0) == 0 by {
      reveal Word();
    }
  }

  lemma WordUnfold(d: seq<bv8>, n: nat)
    requires 0 < n <= 8 && n <= |d|
    ensures Word(d, n) == (Word(d, n - 1) << 8) | (d[n - 1] as bv64)
  {
    assert Word(d, n) == (Word(d, n - 1) << 8) | (d[n - 1] as bv64) by {
      reveal Word();
    }
  }

  // A word depends on its bytes only.
  lemma {:vcs_split_on_every_assert} WordPrefix(d: seq<bv8>, e: seq<bv8>, n: nat)
    requires n <= 8 && n <= |d|
    ensures Word(d + e, n) == Word(d, n)
    decreases n
  {
    if n > 0 {
      WordPrefix(d, e, n - 1);
      assert Word(d + e, n - 1) == Word(d, n - 1);
      WordUnfold(d + e, n);
      WordUnfold(d, n);
      assert (d + e)[n - 1] == d[n - 1];
    } else {
      WordZero(d + e);
      WordZero(d);
    }
  }

  // The first k bytes of the reverse of d[..n): d[n - 1] first.
  ghost function {:opaque} RevN(d: seq<bv8>, n: nat, k: nat): seq<bv8>
    requires k <= n <= |d|
    ensures |RevN(d, n, k)| == k
    decreases k
  {
    if k == 0 then [] else RevN(d, n, k - 1) + [d[n - k]]
  }

  lemma RevNUnfold(d: seq<bv8>, n: nat, k: nat)
    requires 0 < k <= n <= |d|
    ensures RevN(d, n, k) == RevN(d, n, k - 1) + [d[n - k]]
  {
    assert RevN(d, n, k) == RevN(d, n, k - 1) + [d[n - k]] by {
      reveal RevN();
    }
  }

  lemma RevNLength(d: seq<bv8>, n: nat, k: nat)
    requires k <= n <= |d|
    ensures |RevN(d, n, k)| == k
  {
    assert |RevN(d, n, k)| == k by {
      reveal RevN();
    }
  }

  // A word's little-endian bytes, reversed, are its bytes most significant
  // first: the word of the first k of them is the word shifted down.
  lemma {:vcs_split_on_every_assert} LeBytes64AreWords(v: bv64)
    ensures Word(RevN(LeBytes64(v), 8, 8), 8) == v
  {
    var le := LeBytes64(v);
    var r := RevN(le, 8, 8);
    assert Word(r, 1) == v >> 56 by {
      WordUnfold(r, 1);
      WordZero(r);
      RevNUnfold(le, 8, 1);
      RevNPrefix(le, 8, 8, 1);
    }
    assert Word(r, 2) == v >> 48 by {
      WordUnfold(r, 2);
      RevNUnfold(le, 8, 2);
      RevNPrefix(le, 8, 8, 2);
    }
    assert Word(r, 3) == v >> 40 by {
      WordUnfold(r, 3);
      RevNUnfold(le, 8, 3);
      RevNPrefix(le, 8, 8, 3);
    }
    assert Word(r, 4) == v >> 32 by {
      WordUnfold(r, 4);
      RevNUnfold(le, 8, 4);
      RevNPrefix(le, 8, 8, 4);
    }
    assert Word(r, 5) == v >> 24 by {
      WordUnfold(r, 5);
      RevNUnfold(le, 8, 5);
      RevNPrefix(le, 8, 8, 5);
    }
    assert Word(r, 6) == v >> 16 by {
      WordUnfold(r, 6);
      RevNUnfold(le, 8, 6);
      RevNPrefix(le, 8, 8, 6);
    }
    assert Word(r, 7) == v >> 8 by {
      WordUnfold(r, 7);
      RevNUnfold(le, 8, 7);
      RevNPrefix(le, 8, 8, 7);
    }
    assert Word(r, 8) == v by {
      WordUnfold(r, 8);
      RevNUnfold(le, 8, 8);
    }
  }

  // -------------------------------------------------------------------------
  // 2. HashCode
  // -------------------------------------------------------------------------

  datatype ByteOrder = LittleEndian | BigEndian

  // A byte string with an explicit integer byte order.
  datatype HC = HC(bytes: seq<bv8>, order: ByteOrder)

  // Go's NewHashCode: the bytes and their order (a copy in Go; immutable here).
  function NewHashCode(data: seq<bv8>, order: ByteOrder): HC {
    HC(data, order)
  }

  // Go's hashFromUint32 and hashFromUint64.
  function HashFromUint32(value: bv32): HC {
    HC(LeBytes32(value), LittleEndian)
  }

  function HashFromUint64(value: bv64): HC {
    HC(LeBytes64(value), LittleEndian)
  }

  function Len(h: HC): nat {
    |h.bytes|
  }

  function Bits(h: HC): nat {
    8 * |h.bytes|
  }

  function Order(h: HC): ByteOrder {
    h.order
  }

  // A copy of the bytes (the same sequence: immutable here).
  function Bytes(h: HC): seq<bv8> {
    h.bytes
  }

  // Go's AsUint32: the low four bytes in the code's order.
  function AsUint32(h: HC): bv32
    requires |h.bytes| >= 4
  {
    var b0 := h.bytes[0] as bv32;
    var b1 := h.bytes[1] as bv32;
    var b2 := h.bytes[2] as bv32;
    var b3 := h.bytes[3] as bv32;
    if h.order == BigEndian then (b0 << 24) | (b1 << 16) | (b2 << 8) | b3
    else b0 | (b1 << 8) | (b2 << 16) | (b3 << 24)
  }

  // Go's AsUint64: the low eight bytes in the code's order.
  ghost function {:opaque} AsUint64Spec(h: HC): bv64
    requires |h.bytes| >= 8
  {
    if h.order == BigEndian then Word(h.bytes, 8) else Word(RevN(h.bytes, 8, 8), 8)
  }

  // Go's PadToUint64: AsUint64, or the bytes zero-extended on the side the
  // order says when there are fewer than eight.
  ghost function {:opaque} PadToUint64Spec(h: HC): bv64
  {
    if |h.bytes| >= 8 then AsUint64Spec(h)
    else if h.order == BigEndian then Word(h.bytes, |h.bytes|)
    else Word(RevN(h.bytes, |h.bytes|, |h.bytes|), |h.bytes|)
  }

  lemma AsUint64SpecUnfold(h: HC)
    requires |h.bytes| >= 8
    ensures AsUint64Spec(h) ==
            (if h.order == BigEndian then Word(h.bytes, 8) else Word(RevN(h.bytes, 8, 8), 8))
  {
    assert AsUint64Spec(h) ==
           (if h.order == BigEndian then Word(h.bytes, 8) else Word(RevN(h.bytes, 8, 8), 8)) by {
      reveal AsUint64Spec();
    }
  }

  lemma PadToUint64SpecUnfold(h: HC)
    ensures PadToUint64Spec(h) ==
            (if |h.bytes| >= 8 then AsUint64Spec(h)
             else if h.order == BigEndian then Word(h.bytes, |h.bytes|)
             else Word(RevN(h.bytes, |h.bytes|, |h.bytes|), |h.bytes|))
  {
    assert PadToUint64Spec(h) ==
           (if |h.bytes| >= 8 then AsUint64Spec(h)
            else if h.order == BigEndian then Word(h.bytes, |h.bytes|)
            else Word(RevN(h.bytes, |h.bytes|, |h.bytes|), |h.bytes|)) by {
      reveal PadToUint64Spec();
    }
  }

  // Go's AsUint64 loop: for a big-endian code the bytes are folded in from
  // the first to the eighth; for a little-endian code from the eighth back
  // to the first.  The bytes folded in so far are the start of the reversed
  // eight, and the value is their word.
  method {:vcs_split_on_every_assert} AsUint64(h: HC) returns (value: bv64)
    requires |h.bytes| >= 8
    ensures value == AsUint64Spec(h)
  {
    if h.order == BigEndian {
      value := 0;
      WordZero(h.bytes);
      var i := 0;
      while i < 8
        invariant 0 <= i <= 8
        invariant value == Word(h.bytes, i)
        decreases 8 - i
      {
        WordUnfold(h.bytes, i + 1);
        value := (value << 8) | (h.bytes[i] as bv64);
        i := i + 1;
      }
      assert value == AsUint64Spec(h) by {
        AsUint64SpecUnfold(h);
      }
    } else {
      var rev := RevN(h.bytes, 8, 8);
      RevNLength(h.bytes, 8, 8);
      value := 0;
      WordZero(rev[..0]);
      ghost var j := 0;
      var i := 7;
      while i >= 0
        invariant -1 <= i <= 7
        invariant j == 7 - i
        invariant value == Word(rev[..j], j)
        decreases i + 1
      {
        RevNAt(h.bytes, 8, j + 1);
        assert rev[..j + 1] == rev[..j] + [h.bytes[i]];
        WordPrefix(rev[..j], [h.bytes[i]], j);
        WordUnfold(rev[..j + 1], j + 1);
        value := (value << 8) | (h.bytes[i] as bv64);
        i := i - 1;
        j := j + 1;
      }
      assert rev[..8] == rev;
      assert value == AsUint64Spec(h) by {
        AsUint64SpecUnfold(h);
      }
    }
  }

  // Go's PadToUint64: eight bytes or more go through AsUint64; a shorter
  // code is folded in byte by byte, from the first for a big-endian code and
  // from the last for a little-endian one.
  method {:vcs_split_on_every_assert} PadToUint64(h: HC) returns (value: bv64)
    ensures value == PadToUint64Spec(h)
  {
    if |h.bytes| >= 8 {
      value := AsUint64(h);
      assert value == PadToUint64Spec(h) by {
        PadToUint64SpecUnfold(h);
      }
    } else if h.order == BigEndian {
      value := 0;
      WordZero(h.bytes);
      var i := 0;
      while i < |h.bytes|
        invariant 0 <= i <= |h.bytes|
        invariant value == Word(h.bytes, i)
        decreases |h.bytes| - i
      {
        WordUnfold(h.bytes, i + 1);
        value := (value << 8) | (h.bytes[i] as bv64);
        i := i + 1;
      }
      assert value == PadToUint64Spec(h) by {
        PadToUint64SpecUnfold(h);
      }
    } else {
      var n := |h.bytes|;
      var rev := RevN(h.bytes, n, n);
      RevNLength(h.bytes, n, n);
      value := 0;
      WordZero(rev[..0]);
      ghost var j := 0;
      var i := n - 1;
      while i >= 0
        invariant -1 <= i <= n - 1
        invariant j == n - 1 - i
        invariant value == Word(rev[..j], j)
        decreases i + 1
      {
        RevNAt(h.bytes, n, j + 1);
        assert rev[..j + 1] == rev[..j] + [h.bytes[i]];
        WordPrefix(rev[..j], [h.bytes[i]], j);
        WordUnfold(rev[..j + 1], j + 1);
        value := (value << 8) | (h.bytes[i] as bv64);
        i := i - 1;
        j := j + 1;
      }
      assert rev[..n] == rev;
      assert value == PadToUint64Spec(h) by {
        PadToUint64SpecUnfold(h);
      }
    }
  }

  // Go's AsInt32 is Signed32 of AsUint32; AsInt64 is Signed64 of AsUint64:
  // the same bits read as two's complement.
  function Signed32(bits: bv32): int {
    var n := bits as nat;
    if n < 2147483648 then n else n - 4294967296
  }

  function Signed64(bits: bv64): int {
    var n := bits as nat;
    if n < 9223372036854775808 then n else n - 18446744073709551616
  }

  ghost function AsInt64(h: HC): int
    requires |h.bytes| >= 8
  {
    Signed64(AsUint64Spec(h))
  }

  // Go's Equal: the bytes and the order.
  function Equal(h: HC, other: HC): bool {
    h == other
  }

  // Round trips: a word's little-endian bytes decode back to it under the
  // little-endian order, and so do those bytes reversed under the other
  // order; likewise 32 bits at a time.
  lemma {:vcs_split_on_every_assert} EndianRoundTrip32(v: bv32)
    ensures AsUint32(HC(LeBytes32(v), LittleEndian)) == v
  {
    var b0 := LeBytes32(v)[0] as bv32;
    var b1 := LeBytes32(v)[1] as bv32;
    var b2 := LeBytes32(v)[2] as bv32;
    var b3 := LeBytes32(v)[3] as bv32;
    assert AsUint32(HC(LeBytes32(v), LittleEndian)) == b0 | (b1 << 8) | (b2 << 16) | (b3 << 24);
    assert b0 == (v & (0xFF as bv32)) as bv8 as bv32;
    assert b1 == ((v >> 8) & (0xFF as bv32)) as bv8 as bv32;
    assert b2 == ((v >> 16) & (0xFF as bv32)) as bv8 as bv32;
    assert b3 == ((v >> 24) & (0xFF as bv32)) as bv8 as bv32;
  }

  lemma {:vcs_split_on_every_assert} EndianRoundTrip64(v: bv64)
    ensures AsUint64Spec(HC(LeBytes64(v), LittleEndian)) == v
    ensures AsUint64Spec(HC(RevN(LeBytes64(v), 8, 8), BigEndian)) == v
  {
    LeBytes64AreWords(v);
    AsUint64SpecUnfold(HC(LeBytes64(v), LittleEndian));
    AsUint64SpecUnfold(HC(RevN(LeBytes64(v), 8, 8), BigEndian));
  }

  // Four bytes make the low half of a word, zero-extended.
  lemma {:vcs_split_on_every_assert} LeBytes32AreWords(v: bv32)
    ensures Word(RevN(LeBytes32(v), 4, 4), 4) == v as bv64
  {
    var le := LeBytes32(v);
    var r := RevN(le, 4, 4);
    assert Word(r, 1) == (v >> 24) as bv64 by {
      WordUnfold(r, 1);
      WordZero(r);
      RevNUnfold(le, 4, 1);
      RevNPrefix(le, 4, 4, 1);
    }
    assert Word(r, 2) == (v >> 16) as bv64 by {
      WordUnfold(r, 2);
      RevNUnfold(le, 4, 2);
      RevNPrefix(le, 4, 4, 2);
    }
    assert Word(r, 3) == (v >> 8) as bv64 by {
      WordUnfold(r, 3);
      RevNUnfold(le, 4, 3);
      RevNPrefix(le, 4, 4, 3);
    }
    assert Word(r, 4) == v as bv64 by {
      WordUnfold(r, 4);
      RevNUnfold(le, 4, 4);
    }
  }

  // The round trips, through Go's own loops.
  // The round trips, through Go's own loops: a 64-bit word read back with
  // AsUint64 and with PadToUint64, and a 32-bit word zero-extended.
  method {:vcs_split_on_every_assert} RoundTrips(v: bv64, u: bv32)
    returns (a: bv64, b: bv64, c: bv64)
    ensures a == v && b == v && c == u as bv64
  {
    EndianRoundTrip64(v);
    a := AsUint64(HC(LeBytes64(v), LittleEndian));
    PadToUint64SpecUnfold(HC(LeBytes64(v), LittleEndian));
    b := PadToUint64(HC(LeBytes64(v), LittleEndian));
    LeBytes32AreWords(u);
    c := PadToUint64(HC(LeBytes32(u), LittleEndian));
    assert c == u as bv64 by {
      PadToUint64SpecUnfold(HC(LeBytes32(u), LittleEndian));
    }
  }

  // An initial stretch of a reverse is the reverse of a shorter stretch.
  lemma {:vcs_split_on_every_assert} RevNPrefix(d: seq<bv8>, n: nat, k: nat, k1: nat)
    requires k1 <= k <= n <= |d|
    ensures RevN(d, n, k)[..k1] == RevN(d, n, k1)
    decreases k
  {
    if k > k1 {
      RevNPrefix(d, n, k - 1, k1);
      RevNUnfold(d, n, k);
      RevNLength(d, n, k - 1);
      assert RevN(d, n, k)[..k1] == RevN(d, n, k - 1)[..k1];
    }
  }

  // The k-th byte from the end.
  lemma {:vcs_split_on_every_assert} RevNAt(d: seq<bv8>, n: nat, k: nat)
    requires 0 < k <= n <= |d|
    ensures RevN(d, n, n)[k - 1] == d[n - k]
  {
    RevNLength(d, n, n);
    RevNPrefix(d, n, n, k);
    RevNUnfold(d, n, k);
  }

  // -------------------------------------------------------------------------
  // 3. Combining codes
  // -------------------------------------------------------------------------

  // The i-th byte of each of the codes.
  ghost function Column(codes: seq<HC>, i: nat): seq<bv8>
    requires forall k :: 0 <= k < |codes| ==> i < |codes[k].bytes|
  {
    seq(|codes|, k requires 0 <= k < |codes| => codes[k].bytes[i])
  }

  // Guava's recurrence: each value mixed in with a multiply by 37 and an xor.
  ghost function {:opaque} Mix37(vals: seq<bv8>): bv8
    decreases |vals|
  {
    if |vals| == 0 then 0 else (Mix37(vals[..|vals| - 1]) * (37 as bv8)) ^ vals[|vals| - 1]
  }

  // The byte-wise sum.
  ghost function {:opaque} Sum8(vals: seq<bv8>): bv8
    decreases |vals|
  {
    if |vals| == 0 then 0 else Sum8(vals[..|vals| - 1]) + vals[|vals| - 1]
  }

  lemma Mix37Zero()
    ensures Mix37([]) == 0
  {
    assert Mix37([]) == 0 by {
      reveal Mix37();
    }
  }

  lemma Mix37Snoc(vals: seq<bv8>, b: bv8)
    ensures Mix37(vals + [b]) == (Mix37(vals) * (37 as bv8)) ^ b
  {
    assert vals + [b] == vals + [b];
    assert Mix37(vals + [b]) == (Mix37(vals) * (37 as bv8)) ^ b by {
      reveal Mix37();
    }
  }

  lemma Sum8Zero()
    ensures Sum8([]) == 0
  {
    assert Sum8([]) == 0 by {
      reveal Sum8();
    }
  }

  lemma Sum8Snoc(vals: seq<bv8>, b: bv8)
    ensures Sum8(vals + [b]) == Sum8(vals) + b
  {
    assert Sum8(vals + [b]) == Sum8(vals) + b by {
      reveal Sum8();
    }
  }

  // One code longer: the column gains the code's byte.
  lemma {:vcs_split_on_every_assert} ColumnSnoc(codes: seq<HC>, c: HC, i: nat)
    requires forall k :: 0 <= k < |codes| ==> i < |codes[k].bytes|
    requires i < |c.bytes|
    ensures Column(codes + [c], i) == Column(codes, i) + [c.bytes[i]]
  {
    var full := codes + [c];
    var col := Column(codes, i);
    assert |full| == |codes| + 1;
    assert |col| == |codes|;
    assert |Column(full, i)| == |full|;
    assert col + [c.bytes[i]] == Column(full, i) by {
      forall j | 0 <= j < |full|
        ensures (col + [c.bytes[i]])[j] == Column(full, i)[j]
      {
        if j < |codes| {
          assert full[j] == codes[j];
        }
      }
    }
  }

  // Equal-length codes, mixed in order.
  function SameLength(codes: seq<HC>): bool {
    forall k :: 0 <= k < |codes| ==> |codes[k].bytes| == |codes[0].bytes|
  }

  // What CombineOrdered computes: the recurrence over each column.
  ghost function MixedBytes(codes: seq<HC>): seq<bv8>
    requires |codes| > 0 && SameLength(codes)
  {
    seq(|codes[0].bytes|, i requires 0 <= i < |codes[0].bytes| => Mix37(Column(codes, i)))
  }

  // What CombineUnordered computes.
  ghost function SummedBytes(codes: seq<HC>): seq<bv8>
    requires |codes| > 0 && SameLength(codes)
  {
    seq(|codes[0].bytes|, i requires 0 <= i < |codes[0].bytes| => Sum8(Column(codes, i)))
  }

  // Go's CombineOrdered: out starts at zero and every code's bytes are mixed
  // in, byte by byte, codes in order.
  method {:vcs_split_on_every_assert} CombineOrdered(codes: seq<HC>) returns (res: HC)
    requires |codes| > 0 && SameLength(codes)
    ensures res == HC(MixedBytes(codes), codes[0].order)
  {
    var out := seq(|codes[0].bytes|, i => (0 as bv8));
    Mix37Zero();
    assert |out| == |codes[0].bytes|;
    forall i | 0 <= i < |out|
      ensures out[i] == Mix37(Column(codes[..0], i))
    {
      assert Column(codes[..0], i) == [];
    }
    var k := 0;
    while k < |codes|
      invariant 0 <= k <= |codes|
      invariant |out| == |codes[0].bytes|
      invariant forall i :: 0 <= i < |out| ==> out[i] == Mix37(Column(codes[..k], i))
      decreases |codes| - k
    {
      var code := codes[k];
      var i := 0;
      while i < |code.bytes|
        invariant 0 <= i <= |code.bytes|
        invariant |out| == |codes[0].bytes|
        invariant forall j :: 0 <= j < i ==> out[j] == Mix37(Column(codes[..k + 1], j))
        invariant forall j :: i <= j < |out| ==> out[j] == Mix37(Column(codes[..k], j))
        decreases |code.bytes| - i
      {
        assert codes[..k + 1] == codes[..k] + [codes[k]];
        ColumnSnoc(codes[..k], codes[k], i);
        Mix37Snoc(Column(codes[..k], i), code.bytes[i]);
        assert Mix37(Column(codes[..k + 1], i)) ==
               (Mix37(Column(codes[..k], i)) * (37 as bv8)) ^ code.bytes[i];
        out := out[i := (out[i] * (37 as bv8)) ^ code.bytes[i]];
        i := i + 1;
      }
      k := k + 1;
    }
    assert codes[..|codes|] == codes;
    forall i | 0 <= i < |out|
      ensures out[i] == MixedBytes(codes)[i]
    {
      assert Column(codes[..|codes|], i) == Column(codes, i);
    }
    assert out == MixedBytes(codes);
    res := HC(out, codes[0].order);
  }

  // Go's CombineUnordered: the same with addition.
  method {:vcs_split_on_every_assert} CombineUnordered(codes: seq<HC>) returns (res: HC)
    requires |codes| > 0 && SameLength(codes)
    ensures res == HC(SummedBytes(codes), codes[0].order)
  {
    var out := seq(|codes[0].bytes|, i => (0 as bv8));
    Sum8Zero();
    assert |out| == |codes[0].bytes|;
    forall i | 0 <= i < |out|
      ensures out[i] == Sum8(Column(codes[..0], i))
    {
      assert Column(codes[..0], i) == [];
    }
    var k := 0;
    while k < |codes|
      invariant 0 <= k <= |codes|
      invariant |out| == |codes[0].bytes|
      invariant forall i :: 0 <= i < |out| ==> out[i] == Sum8(Column(codes[..k], i))
      decreases |codes| - k
    {
      var code := codes[k];
      var i := 0;
      while i < |code.bytes|
        invariant 0 <= i <= |code.bytes|
        invariant |out| == |codes[0].bytes|
        invariant forall j :: 0 <= j < i ==> out[j] == Sum8(Column(codes[..k + 1], j))
        invariant forall j :: i <= j < |out| ==> out[j] == Sum8(Column(codes[..k], j))
        decreases |code.bytes| - i
      {
        assert codes[..k + 1] == codes[..k] + [codes[k]];
        ColumnSnoc(codes[..k], codes[k], i);
        Sum8Snoc(Column(codes[..k], i), code.bytes[i]);
        assert Sum8(Column(codes[..k + 1], i)) == Sum8(Column(codes[..k], i)) + code.bytes[i];
        out := out[i := out[i] + code.bytes[i]];
        i := i + 1;
      }
      k := k + 1;
    }
    assert codes[..|codes|] == codes;
    forall i | 0 <= i < |out|
      ensures out[i] == SummedBytes(codes)[i]
    {
      assert Column(codes[..|codes|], i) == Column(codes, i);
    }
    assert out == SummedBytes(codes);
    res := HC(out, codes[0].order);
  }
  // -------------------------------------------------------------------------
  // 4. Hash functions and the hasher
  // -------------------------------------------------------------------------

  // Go's HashFunction: a hash of a byte string.  (Bits is the code's width.)
  trait HashFunction {
    function Hash(data: seq<bv8>): HC
  }

  // Go's bufferedHasher: every put appends to one buffer, and Hash hashes
  // the buffer whole.
  class BufferedHasher {
    const f: HashFunction
    var data: seq<bv8>

    constructor(f: HashFunction)
      ensures this.f == f && data == []
    {
      this.f := f;
      data := [];
    }

    method PutByte(value: bv8)
      modifies this
      ensures data == old(data) + [value]
    {
      data := data + [value];
    }

    method PutBytes(value: seq<bv8>)
      modifies this
      ensures data == old(data) + value
    {
      data := data + value;
    }

    // Go's PutString, for the string's bytes.
    method PutString(value: seq<bv8>)
      modifies this
      ensures data == old(data) + value
    {
      PutBytes(value);
    }

    // Go's PutUint16 / PutUint32 / PutUint64: the value, least significant
    // byte first.  (PutInt8 … PutInt64 put the same bits.)
    method PutUint16(value: bv16)
      modifies this
      ensures data == old(data) + LeBytes16(value)
    {
      PutBytes(LeBytes16(value));
    }

    method PutUint32(value: bv32)
      modifies this
      ensures data == old(data) + LeBytes32(value)
    {
      PutBytes(LeBytes32(value));
    }

    method PutUint64(value: bv64)
      modifies this
      ensures data == old(data) + LeBytes64(value)
    {
      PutBytes(LeBytes64(value));
    }

    // Go's Hash.
    method Hash() returns (code: HC)
      ensures code == f.Hash(data)
    {
      return f.Hash(data);
    }
  }

  // The bytes of a list of chunks, in order.
  ghost function {:opaque} Flatten(parts: seq<seq<bv8>>): seq<bv8>
    decreases |parts|
  {
    if |parts| == 0 then [] else Flatten(parts[..|parts| - 1]) + parts[|parts| - 1]
  }

  lemma FlattenZero(parts: seq<seq<bv8>>)
    ensures Flatten(parts[..0]) == []
  {
    assert Flatten(parts[..0]) == [] by {
      reveal Flatten();
    }
  }

  lemma FlattenUnfold(parts: seq<seq<bv8>>, k: nat)
    requires k < |parts|
    ensures Flatten(parts[..k + 1]) == Flatten(parts[..k]) + parts[k]
  {
    assert |parts[..k + 1]| == k + 1;
    assert parts[..k + 1][..k] == parts[..k];
    assert Flatten(parts[..k + 1]) == Flatten(parts[..k]) + parts[k] by {
      reveal Flatten();
    }
  }

  // Putting the chunks in, one PutBytes each, hashes their concatenation.
  method {:vcs_split_on_every_assert} HashInChunks(f: HashFunction, parts: seq<seq<bv8>>) returns (code: HC)
    ensures code == f.Hash(Flatten(parts))
  {
    var h := new BufferedHasher(f);
    FlattenZero(parts);
    var k := 0;
    while k < |parts|
      invariant 0 <= k <= |parts|
      invariant h.data == Flatten(parts[..k])
      decreases |parts| - k
    {
      FlattenUnfold(parts, k);
      h.PutBytes(parts[k]);
      k := k + 1;
    }
    assert parts[..|parts|] == parts;
    code := h.Hash();
  }

  // Chunk independence: however the bytes are split into Put calls, the hash
  // is the hash of the bytes.
  method {:vcs_split_on_every_assert} ChunkIndependence(f: HashFunction, a: seq<seq<bv8>>, b: seq<seq<bv8>>)
    returns (x: HC, y: HC)
    requires Flatten(a) == Flatten(b)
    ensures x == y
  {
    x := HashInChunks(f, a);
    y := HashInChunks(f, b);
  }

  // The puts append exactly the bytes Go's do: a key and a node, each
  // preceded by its length as a little-endian word.
  method {:vcs_split_on_every_assert} Framing(f: HashFunction, key: seq<bv8>, node: seq<bv8>)
    returns (code: HC)
    ensures code == f.Hash(Frame(key, node))
  {
    var h := new BufferedHasher(f);
    h.PutUint64(ToBv64(|key|));
    h.PutString(key);
    h.PutUint64(ToBv64(|node|));
    h.PutString(node);
    assert h.data == Frame(key, node);
    code := h.Hash();
  }

  // -------------------------------------------------------------------------
  // 5. Rendezvous hashing
  // -------------------------------------------------------------------------

  // Go's length framing: the key's length, the key, the node's length, the
  // node — what Rendezvous hashes for a (key, node) pair.
  function Frame(key: seq<bv8>, node: seq<bv8>): seq<bv8> {
    LeBytes64(ToBv64(|key|)) + key + LeBytes64(ToBv64(|node|)) + node
  }

  // The weight of a node for a key: the framed hash, padded to 64 bits and
  // read as a natural — Go compares uint64 values unsigned, which is the
  // order of their values.
  ghost function {:opaque} Weight(f: HashFunction, key: seq<bv8>, node: seq<bv8>): nat {
    PadToUint64Spec(f.Hash(Frame(key, node))) as nat
  }

  lemma WeightUnfold(f: HashFunction, key: seq<bv8>, node: seq<bv8>)
    ensures Weight(f, key, node) == PadToUint64Spec(f.Hash(Frame(key, node))) as nat
  {
    assert Weight(f, key, node) == PadToUint64Spec(f.Hash(Frame(key, node))) as nat by {
      reveal Weight();
    }
  }

  // Go's Rendezvous and RendezvousString: the node of highest weight for the
  // key, the first one on a tie; -1 for no nodes.
  method {:vcs_split_on_every_assert} Rendezvous(key: seq<bv8>, nodes: seq<seq<bv8>>, f: HashFunction)
    returns (best: int)
    requires forall i :: 0 <= i < |nodes| ==> |f.Hash(Frame(key, nodes[i])).bytes| >= 8
    ensures -1 <= best < |nodes|
    ensures |nodes| > 0 ==> best >= 0
    ensures best >= 0 ==>
      (forall i :: 0 <= i < |nodes| ==> Weight(f, key, nodes[i]) <= Weight(f, key, nodes[best])) &&
      (forall i :: 0 <= i < best ==> Weight(f, key, nodes[i]) < Weight(f, key, nodes[best]))
  {
    best := -1;
    var bestWeight: nat := 0;
    var index := 0;
    while index < |nodes|
      invariant 0 <= index <= |nodes|
      invariant -1 <= best < index
      invariant index > 0 ==> best >= 0
      invariant best >= 0 ==>
        (forall i :: 0 <= i < index ==> Weight(f, key, nodes[i]) <= Weight(f, key, nodes[best])) &&
        (forall i :: 0 <= i < best ==> Weight(f, key, nodes[i]) < Weight(f, key, nodes[best]))
      invariant best >= 0 ==> bestWeight == Weight(f, key, nodes[best])
      decreases |nodes| - index
    {
      var code := Framing(f, key, nodes[index]);
      var padded := PadToUint64(code);
      var weight := padded as nat;
      WeightUnfold(f, key, nodes[index]);
      PadToUint64SpecUnfold(code);
      assert weight == Weight(f, key, nodes[index]);
      if best == -1 || weight > bestWeight {
        best := index;
        bestWeight := weight;
      }
      index := index + 1;
    }
  }

  // A rearrangement of the nodes.
  function Reorder(nodes: seq<seq<bv8>>, perm: seq<int>): seq<seq<bv8>>
    requires forall k :: 0 <= k < |perm| ==> 0 <= perm[k] < |nodes|
  {
    seq(|perm|, k requires 0 <= k < |perm| => nodes[perm[k]])
  }

  // Node order.  perm is a permutation (distinct indices covering every
  // node): two lists with the same nodes pick nodes of the same weight, and
  // with all weights distinct they pick the same node.
  method {:vcs_split_on_every_assert} RendezvousPermute(key: seq<bv8>, nodes: seq<seq<bv8>>, perm: seq<int>,
                                                     f: HashFunction)
    returns (a: int, b: int)
    requires forall i :: 0 <= i < |nodes| ==> |f.Hash(Frame(key, nodes[i])).bytes| >= 8
    requires |perm| == |nodes|
    requires forall k {:trigger perm[k]} :: 0 <= k < |perm| ==> 0 <= perm[k] < |nodes|
    requires forall p, q :: 0 <= p < q < |perm| ==> perm[p] != perm[q]
    requires forall i {:trigger perm[i]} :: 0 <= i < |nodes| ==> exists q :: 0 <= q < |perm| && perm[q] == i
    ensures 0 <= a < |nodes| && 0 <= b < |nodes| ==>
            (Weight(f, key, nodes[a]) == Weight(f, key, Reorder(nodes, perm)[b]) &&
             ((forall p, q :: 0 <= p < q < |nodes| ==> Weight(f, key, nodes[p]) != Weight(f, key, nodes[q])) ==>
              nodes[a] == Reorder(nodes, perm)[b]))
  {
    var moved := Reorder(nodes, perm);
    a := Rendezvous(key, nodes, f);
    // The moved list holds the same nodes, so its hashes are long enough.
    assert |moved| == |perm|;
    forall q | 0 <= q < |moved|
      ensures |f.Hash(Frame(key, moved[q])).bytes| >= 8
    {
      assert moved[q] == nodes[perm[q]];
    }
    b := Rendezvous(key, moved, f);
    if |nodes| > 0 {
      // Every node is somewhere in the moved list.
      assert 0 <= perm[a] < |nodes|;
      ghost var q: int :| 0 <= q < |perm| && perm[q] == a;
      assert moved[q] == nodes[a];
      // Each list's pick has at least the other's weight: the moved pick is
      // a node, and the original pick is a moved node.
      assert Weight(f, key, moved[b]) <= Weight(f, key, nodes[a]) by {
        forall i | 0 <= i < |nodes|
          ensures Weight(f, key, moved[i]) <= Weight(f, key, nodes[a])
        {
          assert moved[i] == nodes[perm[i]];
        }
      }
      assert Weight(f, key, nodes[a]) <= Weight(f, key, moved[b]);
      assert Weight(f, key, nodes[a]) == Weight(f, key, moved[b]);
      // With all weights distinct the two picks are one node.
      if forall p, q :: 0 <= p < q < |nodes| ==> Weight(f, key, nodes[p]) != Weight(f, key, nodes[q]) {
        if nodes[a] != moved[b] {
          var p := perm[b];
          assert moved[b] == nodes[p];
          assert Weight(f, key, nodes[a]) == Weight(f, key, nodes[p]);
          if p < a {
            assert Weight(f, key, nodes[p]) != Weight(f, key, nodes[a]);
          } else {
            assert p > a;
            assert Weight(f, key, nodes[a]) != Weight(f, key, nodes[p]);
          }
          assert false;
        }
      }
    }
  }

  // Adding a node: a key keeps its node, or moves to the new node — and it
  // moves only when the new node's weight is the greater.  So removing a
  // node remaps only the keys that were assigned to it.
  method {:vcs_split_on_every_assert} RendezvousAppend(key: seq<bv8>, nodes: seq<seq<bv8>>, x: seq<bv8>,
                                                    f: HashFunction)
    returns (before: int, after: int)
    requires forall i :: 0 <= i < |nodes| ==> |f.Hash(Frame(key, nodes[i])).bytes| >= 8
    requires |f.Hash(Frame(key, x)).bytes| >= 8
    ensures before == after ||
            (after == |nodes| && (forall i :: 0 <= i < |nodes| ==> Weight(f, key, x) > Weight(f, key, nodes[i])))
  {
    var full := nodes + [x];
    forall i | 0 <= i < |full|
      ensures |f.Hash(Frame(key, full[i])).bytes| >= 8
    {
      if i < |nodes| {
        assert full[i] == nodes[i];
      } else {
        assert full[i] == x;
      }
    }
    before := Rendezvous(key, nodes, f);
    after := Rendezvous(key, full, f);
    if |nodes| == 0 {
      assert before == -1;
    } else if after == |nodes| {
      // The new node holds its own against every node; it wins outright
      // unless some earlier node ties with it — and a tie keeps the key.
      forall i | 0 <= i < |nodes|
        ensures Weight(f, key, x) > Weight(f, key, nodes[i])
      {
        // full[after] with after == |nodes| is x.
        assert full[after] == x;
        if Weight(f, key, x) <= Weight(f, key, nodes[i]) {
          // The old pick weighs at least this node, and x at least the old pick.
          assert Weight(f, key, nodes[before]) >= Weight(f, key, nodes[i]);
          assert Weight(f, key, x) >= Weight(f, key, full[before]);
          assert full[before] == nodes[before];
          assert Weight(f, key, nodes[before]) == Weight(f, key, x);
          // But a tie would make before, not after, the first node of that weight.
          assert before < after;
          assert false;
        }
      }
    } else {
      // Both picks are nodes, each at least as heavy as the other, and each
      // the first of its weight.
      assert full[after] == nodes[after];
      assert full[before] == nodes[before];
      assert Weight(f, key, nodes[after]) >= Weight(f, key, nodes[before]);
      assert Weight(f, key, nodes[before]) >= Weight(f, key, nodes[after]);
      assert Weight(f, key, nodes[after]) == Weight(f, key, nodes[before]);
      assert after == before;
    }
  }

  // -------------------------------------------------------------------------
  // 6. The hash primitives, statement for statement
  // -------------------------------------------------------------------------
  //
  // A Dafny function body has no assignments or loops, so each Go loop is a
  // recursive function of the loop's variables (one call per iteration) and
  // each reassigned Go variable a chain of bindings, x0, x1, x2 …, one per
  // assignment.

  // Go's binary.LittleEndian.Uint32 / Uint64 at offset o.
  function {:opaque} LE32(data: seq<bv8>, o: nat): bv32
    requires o + 4 <= |data|
  {
    (data[o] as bv32) | ((data[o + 1] as bv32) << 8) | ((data[o + 2] as bv32) << 16) | ((data[o + 3] as bv32) << 24)
  }

  function {:opaque} LE64(data: seq<bv8>, o: nat): bv64
    requires o + 8 <= |data|
  {
    (data[o] as bv64) | ((data[o + 1] as bv64) << 8) | ((data[o + 2] as bv64) << 16) | ((data[o + 3] as bv64) << 24) |
    ((data[o + 4] as bv64) << 32) | ((data[o + 5] as bv64) << 40) | ((data[o + 6] as bv64) << 48) |
    ((data[o + 7] as bv64) << 56)
  }

  // Go's bits.RotateLeft64(x, -r): a right rotation by r.
  function {:opaque} RotR64(x: bv64, r: nat): bv64
    requires 0 < r < 64
  {
    (x >> r) | (x << (64 - r))
  }

  // Go's zero-padded tail array: at most n bytes from offset o, zero beyond.
  function {:opaque} Padded(data: seq<bv8>, o: nat, n: nat): seq<bv8>
    requires o <= |data|
    decreases n
  {
    if n == 0 then []
    else Padded(data, o, n - 1) + [if o + n - 1 < |data| then data[o + n - 1] else 0]
  }

  lemma PaddedLength(data: seq<bv8>, o: nat, n: nat)
    requires o <= |data|
    ensures |Padded(data, o, n)| == n
  {
    if n > 0 {
      PaddedLength(data, o, n - 1);
      assert Padded(data, o, n) == Padded(data, o, n - 1) + [if o + n - 1 < |data| then data[o + n - 1] else 0] by {
        reveal Padded();
      }
    } else {
      assert Padded(data, o, 0) == [] by {
        reveal Padded();
      }
    }
  }

  // ---- MurmurHash3 x86 32-bit (hashing.murmur3Sum32) ----------------------

  // Go's three mixing statements for a 32-bit block.
  function {:opaque} Murmur3Mix32(k: bv32): bv32 {
    var a := k * 0xcc9e2d51;
    var b := (a << 15) | (a >> 17);
    b * 0x1b873593
  }

  // Go's block loop: four bytes in, the rest carries on.
  function {:opaque} Murmur3Blocks32(d: seq<bv8>, h1: bv32): bv32
    decreases |d|
  {
    if |d| < 4 then h1
    else
      var h := h1 ^ Murmur3Mix32(LE32(d, 0));
      var g := (h << 13) | (h >> 19);
      Murmur3Blocks32(d[4..], g * 5 + 0xe6546b64)
  }

  // Go's tail loop, one byte at a time: k1 ^= uint32(b) << (8 * i).
  function {:opaque} Murmur3ShiftIn32(d: seq<bv8>, i: nat, k1: bv32): bv32
    requires i <= |d| < 4
    decreases |d| - i
  {
    if i == |d| then k1 else Murmur3ShiftIn32(d, i + 1, k1 ^ ((d[i] as bv32) << (8 * i)))
  }

  function Murmur3Sum32(data: seq<bv8>, seed: bv32): bv32 {
    var n := |data| % 4;
    var h1 := Murmur3Blocks32(data, seed);
    var h2 := if n != 0 then h1 ^ Murmur3Mix32(Murmur3ShiftIn32(data[|data| - n..], 0, 0)) else h1;
    // hashing.murmur3FMix32.
    var h3 := h2 ^ ToBv32(|data|);
    var h4 := (h3 ^ (h3 >> 16)) * 0x85ebca6b;
    var h5 := (h4 ^ (h4 >> 13)) * 0xc2b2ae35;
    h5 ^ (h5 >> 16)
  }

  // ---- MurmurHash3 x64 128-bit (internal/murmur3.Sum128) -----------------

  // murmur3.fmix64.
  function {:opaque} Fmix64(k: bv64): bv64 {
    var h1 := k ^ (k >> 33);
    var h2 := h1 * 0xff51afd7ed558ccd;
    var h3 := h2 ^ (h2 >> 33);
    var h4 := h3 * 0xc4ceb9fe1a85ec53;
    h4 ^ (h4 >> 33)
  }

  // The three mixing statements for the first word of a block.
  function {:opaque} Murmur3Mix128Low(k: bv64): bv64 {
    var a := k * 0x87c37b91114253d5;
    var b := (a << 31) | (a >> 33);
    b * 0x4cf5ad432745937f
  }

  // … and for the second.
  function {:opaque} Murmur3Mix128High(k: bv64): bv64 {
    var a := k * 0x4cf5ad432745937f;
    var b := (a << 33) | (a >> 31);
    b * 0x87c37b91114253d5
  }

  // Go's block loop: sixteen bytes in, the rest carries on.
  function {:opaque} Murmur3Blocks128(d: seq<bv8>, h1: bv64, h2: bv64): (bv64, bv64)
    decreases |d|
  {
    if |d| < 16 then (h1, h2)
    else
      var a := h1 ^ Murmur3Mix128Low(LE64(d, 0));
      var a1 := (a << 27) | (a >> 37);
      var a2 := (a1 + h2) * 5 + 0x52dce729;
      var b := h2 ^ Murmur3Mix128High(LE64(d, 8));
      var b1 := (b << 31) | (b >> 33);
      var b2 := (b1 + a2) * 5 + 0x38495ab5;
      Murmur3Blocks128(d[16..], a2, b2)
  }

  function Murmur3Sum128(data: seq<bv8>, seed: bv32): (bv64, bv64) {
    var n := |data| % 16;
    var tail := Padded(data, |data| - n, 16);
    PaddedLength(data, |data| - n, 16);
    var halves := Murmur3Blocks128(data, seed as bv64, seed as bv64);
    var h2 := if n > 8 then halves.1 ^ Murmur3Mix128High(LE64(tail, 8)) else halves.1;
    var h1 := if n % 8 != 0 || n >= 8 then halves.0 ^ Murmur3Mix128Low(LE64(tail, 0)) else halves.0;
    var a := h1 ^ ToBv64(|data|);
    var b := h2 ^ ToBv64(|data|);
    var a1 := a + b;
    var b1 := b + a1;
    var a2 := Fmix64(a1);
    var b2 := Fmix64(b1);
    var a3 := a2 + b2;
    (a3, b2 + a3)
  }

  // ---- SipHash-2-4 (hashing.sipHash24) -----------------------------------

  // Go's round closure.
  function {:opaque} SipRound(v0: bv64, v1: bv64, v2: bv64, v3: bv64): (bv64, bv64, bv64, bv64) {
    var a0 := v0 + v1;
    var a2 := v2 + v3;
    var a1 := (v1 << 13) | (v1 >> 51);
    var a3 := (v3 << 16) | (v3 >> 48);
    var b1 := a1 ^ a0;
    var b3 := a3 ^ a2;
    var b0 := (a0 << 32) | (a0 >> 32);
    var b2 := a2 + b1;
    var c0 := b0 + b3;
    var c1 := (b1 << 17) | (b1 >> 47);
    var c3 := (b3 << 21) | (b3 >> 43);
    var d1 := c1 ^ b2;
    var d3 := c3 ^ c0;
    var d2 := (b2 << 32) | (b2 >> 32);
    (c0, d1, d2, d3)
  }

  // Go's process closure: a message word in, two rounds.
  function {:opaque} SipProcess(v0: bv64, v1: bv64, v2: bv64, v3: bv64, m: bv64): (bv64, bv64, bv64, bv64) {
    var r := SipRound(v0, v1, v2, v3 ^ m);
    var s := SipRound(r.0, r.1, r.2, r.3);
    (s.0 ^ m, s.1, s.2, s.3)
  }

  // Go's block loop: eight bytes in, the rest carries on.
  function {:opaque} SipBlocks(d: seq<bv8>, v0: bv64, v1: bv64, v2: bv64, v3: bv64): (bv64, bv64, bv64, bv64)
    decreases |d|
  {
    if |d| < 8 then (v0, v1, v2, v3)
    else
      var s := SipProcess(v0, v1, v2, v3, LE64(d, 0));
      SipBlocks(d[8..], s.0, s.1, s.2, s.3)
  }

  // Go's four closing rounds (r of them left).
  function {:opaque} SipRounds(r: nat, v0: bv64, v1: bv64, v2: bv64, v3: bv64): (bv64, bv64, bv64, bv64)
    requires r <= 4
    decreases r
  {
    if r == 0 then (v0, v1, v2, v3)
    else
      var s := SipRound(v0, v1, v2, v3);
      SipRounds(r - 1, s.0, s.1, s.2, s.3)
  }

  function SipHash24(data: seq<bv8>, k0: bv64, k1: bv64): bv64 {
    var n := |data| % 8;
    // Go's zero-padded tail array, its last byte the length.
    PaddedLength(data, |data| - n, 8);
    var padded := Padded(data, |data| - n, 8);
    var tail := padded[7 := (|data| % 256) as bv8];
    var mid := SipBlocks(data, 0x736f6d6570736575 ^ k0, 0x646f72616e646f6d ^ k1, 0x6c7967656e657261 ^ k0,
                         0x7465646279746573 ^ k1);
    var s := SipProcess(mid.0, mid.1, mid.2, mid.3, LE64(tail, 0));
    var last := SipRounds(4, s.0, s.1, s.2 ^ 0xff, s.3);
    last.0 ^ last.1 ^ last.2 ^ last.3
  }

  // ---- FarmHash Fingerprint64 (hashing/farmhash.go) ----------------------

  // hashing.farmShiftMix.
  function {:opaque} FarmShiftMix(value: bv64): bv64 {
    value ^ (value >> 47)
  }

  // hashing.farmHashLength16.
  function {:opaque} FarmHashLength16(u: bv64, v: bv64, mul: bv64): bv64 {
    var a := (u ^ v) * mul;
    var a1 := a ^ (a >> 47);
    var b := (v ^ a1) * mul;
    var b1 := b ^ (b >> 47);
    b1 * mul
  }

  // hashing.farmHash0To64: inputs of at most 64 bytes.
  function FarmHash0To64(data: seq<bv8>): bv64
    requires |data| <= 64
  {
    var length := |data|;
    var k0: bv64 := 0xc3a5c85c97cb3127;
    var k1: bv64 := 0xb492b66fbe98f273;
    var k2: bv64 := 0x9ae16a3b2f90404f;
    // mul := farmK2 + uint64(length)*2, in every branch that uses it.
    var mul := k2 + ToBv64(length) * 2;
    if length <= 32 then
      if length <= 16 then
        if length >= 8 then
          var a := LE64(data, 0) + k2;
          var b := LE64(data, length - 8);
          FarmHashLength16(RotR64(b, 37) * mul + a, (RotR64(a, 25) + b) * mul, mul)
        else if length >= 4 then
          var a: bv64 := LE32(data, 0) as bv64;
          FarmHashLength16(ToBv64(length) + (a << 3), LE32(data, length - 4) as bv64, mul)
        else if length > 0 then
          var y := (data[0] as bv64) + ((data[length / 2] as bv64) << 8);
          var z := ToBv64(length) + ((data[length - 1] as bv64) << 2);
          // (In Dafny a bitwise operator binds tighter than *, unlike Go.)
          FarmShiftMix((y * k2) ^ (z * k0)) * k2
        else
          k2
      else
        var a := LE64(data, 0) * k1;
        var b := LE64(data, 8);
        var c := LE64(data, length - 8) * mul;
        var d := LE64(data, length - 16) * k2;
        FarmHashLength16(RotR64(a + b, 43) + RotR64(c, 30) + d, a + RotR64(b + k2, 18) + c, mul)
    else
      var a := LE64(data, 0) * k2;
      var b := LE64(data, 8);
      var c := LE64(data, length - 8) * mul;
      var d := LE64(data, length - 16) * k2;
      var y := RotR64(a + b, 43) + RotR64(c, 30) + d;
      var z := FarmHashLength16(y, a + RotR64(b + k2, 18) + c, mul);
      var e := LE64(data, 16) * mul;
      var f := LE64(data, 24);
      var g := (y + LE64(data, length - 32)) * mul;
      var h := (z + LE64(data, length - 24)) * mul;
      FarmHashLength16(RotR64(e + f, 43) + RotR64(g, 30) + h, e + RotR64(f + a, 18) + g, mul)
  }

  // hashing.farmFinalMix, on the last 64 bytes.
  function {:opaque} FarmFinalMix(x0: bv64, y0: bv64, z0: bv64, v00: bv64, v10: bv64, w00: bv64, w10: bv64,
                                  data: seq<bv8>, remainder: nat): bv64
    requires |data| >= 64
  {
    var part0 := LE64(data, 0);
    var part1 := LE64(data, 8);
    var part2 := LE64(data, 16);
    var part3 := LE64(data, 24);
    var part4 := LE64(data, 32);
    var part5 := LE64(data, 40);
    var part6 := LE64(data, 48);
    var part7 := LE64(data, 56);
    var k0: bv64 := 0xc3a5c85c97cb3127;
    var k1: bv64 := 0xb492b66fbe98f273;
    var mul := k1 + ((z0 & (0xff as bv64)) << 1);
    var w1 := w00 + ToBv64(remainder);
    var v1 := v00 + w1;
    var w2 := w1 + v1;
    var x1 := RotR64(x0 + y0 + v1 + part1, 37) * mul;
    var y1 := RotR64(y0 + v10 + part6, 42) * mul;
    var x2 := x1 ^ (w10 * 9);
    var y2 := y1 + (v1 * 9 + part5);
    var z1 := RotR64(z0 + w2, 33) * mul;
    var va1 := v10 * mul + part0;
    var vb1 := RotR64(x2 + w2 + va1 + part3, 21);
    var va2 := va1 + (part1 + part2);
    var vb2 := vb1 + RotR64(va2, 44);
    var v2 := va2 + part3;
    var v3 := vb2 + va1;
    var wa1 := z1 + w10 + part4;
    var wb1 := RotR64(y2 + part2 + wa1 + part7, 21);
    var wa2 := wa1 + (part5 + part6);
    var wb2 := wb1 + RotR64(wa2, 44);
    var w3 := wa2 + part7;
    var w4 := wb2 + wa1;
    FarmHashLength16(FarmHashLength16(v2, w3, mul) + FarmShiftMix(y2) * k0 + x2,
                     FarmHashLength16(v3, w4, mul) + z1, mul)
  }

  // Go's loop over whole 64-byte blocks, stopping one short of end; each
  // iteration mixes in the block and swaps x and z, before the loop test,
  // so the final mix sees the swapped pair.
  function {:opaque} FarmLoop(data: seq<bv8>, offset: nat, end: nat, tail: nat, x0: bv64, y0: bv64, z0: bv64,
                              v00: bv64, v10: bv64, w00: bv64, w10: bv64): bv64
    requires |data| >= 65
    requires offset + 64 <= end <= |data| - 1 && (end - offset) % 64 == 0 && end % 64 == 0
    requires end + tail == |data| - 1
    decreases end - offset
  {
    var k1: bv64 := 0xb492b66fbe98f273;
    var part0 := LE64(data, offset);
    var part1 := LE64(data, offset + 8);
    var part2 := LE64(data, offset + 16);
    var part3 := LE64(data, offset + 24);
    var part5 := LE64(data, offset + 40);
    var part6 := LE64(data, offset + 48);
    var x1 := RotR64(x0 + y0 + v00 + part1, 37) * k1;
    var y1 := RotR64(y0 + v10 + part6, 42) * k1;
    var x2 := x1 ^ w10;
    var y2 := y1 + (v00 + part5);
    var z1 := RotR64(z0 + w00, 33) * k1;
    var va1 := v10 * k1 + part0;
    var vb1 := RotR64(x2 + w00 + va1 + part3, 21);
    var va2 := va1 + (part1 + part2);
    var vb2 := vb1 + RotR64(va2, 44);
    var v0 := va2 + part3;
    var v1 := vb2 + va1;
    var part4 := LE64(data, offset + 32);
    var part7 := LE64(data, offset + 56);
    var wa1 := z1 + w10 + part4;
    var wb1 := RotR64(y2 + part2 + wa1 + part7, 21);
    var wa2 := wa1 + (part5 + part6);
    var wb2 := wb1 + RotR64(wa2, 44);
    var w0 := wa2 + part7;
    var w1 := wb2 + wa1;
    if offset + 64 == end then
      // The last 64 bytes end one past the end: end + tail = n - 1.
      FarmFinalMix(z1, y2, x2, v0, v1, w0, w1, data[end + tail - 63..], tail)
    else
      // The blocks left are a positive multiple of 64, and not one: the
      // next block is a whole one too.
      assert end - offset >= 128;
      FarmLoop(data, offset + 64, end, tail, z1, y2, x2, v0, v1, w0, w1)
  }

  // hashing.farmHash65Plus: inputs of 65 bytes or more.
  function FarmHash65Plus(data: seq<bv8>): bv64
    requires |data| >= 65
  {
    var n := |data|;
    var k1: bv64 := 0xb492b66fbe98f273;
    var k2: bv64 := 0x9ae16a3b2f90404f;
    var x := 81 * k2 + LE64(data, 0);
    var y := 81 * k1 + 113;
    var z := FarmShiftMix(y * k2 + 113) * k2;
    // tail = (n - 1) mod 64 and end = (n - 1) - tail, a multiple of 64.
    var tail := (n - 1) % 64;
    var end := (n - 1) - tail;
    assert end >= 64;
    FarmLoop(data, 0, end, tail, x, y, z, 0, 0, 0, 0)
  }

  // hashing.farmFingerprint64.
  function FarmFingerprint64(data: seq<bv8>): bv64 {
    if |data| <= 64 then FarmHash0To64(data) else FarmHash65Plus(data)
  }

  // ---- FarmHash Fingerprint2011 (hashing/fingerprint2011.go) -------------

  // hashing.fingerprintHash128To64.
  function {:opaque} FingerprintHash128To64(high: bv64, low: bv64): bv64 {
    var k3: bv64 := 0xc6a4a7935bd1e995;
    var a := (low ^ high) * k3;
    var a1 := a ^ (a >> 47);
    var b := (high ^ a1) * k3;
    var b1 := b ^ (b >> 47);
    b1 * k3
  }

  // hashing.fingerprintWeak32, on the first 32 bytes of data.
  function {:opaque} FingerprintWeak32(data: seq<bv8>, seedA0: bv64, seedB0: bv64): (bv64, bv64)
    requires |data| >= 32
  {
    var part1 := LE64(data, 0);
    var part2 := LE64(data, 8);
    var part3 := LE64(data, 16);
    var part4 := LE64(data, 24);
    var seedA1 := seedA0 + part1;
    var seedB1 := RotR64(seedB0 + seedA1 + part4, 51);
    var c := seedA1;
    var seedA2 := seedA1 + (part2 + part3);
    var seedB2 := seedB1 + RotR64(seedA2, 23);
    (seedA2 + part4, seedB2 + c)
  }

  // Go's loop, while remaining != 0: each iteration mixes in the block at
  // offset, advances by 64, and swaps z and x.  The parameters are the
  // state after the swap, which is what the closing combination in Go sees.
  function {:opaque} FingerprintLoop(data: seq<bv8>, offset: nat, remaining: nat, x0: bv64, y0: bv64, z0: bv64,
                                     v00: bv64, v10: bv64, w00: bv64, w10: bv64): bv64
    requires |data| >= 65
    requires remaining <= |data| - 1 && remaining % 64 == 0
    requires offset + remaining == (|data| - 1) - (|data| - 1) % 64
    requires remaining == 0 || offset + 64 <= |data| - 1
    decreases remaining
  {
    if remaining == 0 then
      FingerprintHash128To64(FingerprintHash128To64(v00, w00) + FarmShiftMix(y0) * 0x8d58ac26afe12e47 + z0,
                             FingerprintHash128To64(v10, w10) + x0)
    else
      var k1: bv64 := 0x8d58ac26afe12e47;
      var part2 := LE64(data, offset + 16);
      var part6 := LE64(data, offset + 48);
      var x1 := RotR64(x0 + y0 + v00 + part2, 37) * k1;
      var y1 := RotR64(y0 + v10 + part6, 42) * k1;
      var x2 := x1 ^ w10;
      var y2 := y1 ^ v00;
      var z1 := RotR64(z0 ^ w00, 33);
      var vv := FingerprintWeak32(data[offset..], v10 * k1, x2 + w00);
      var ww := FingerprintWeak32(data[offset + 32..], z1 + w10, y2);
      FingerprintLoop(data, offset + 64, remaining - 64, z1, y2, x2, vv.0, vv.1, ww.0, ww.1)
  }

  // hashing.fingerprintFull: inputs of 65 bytes or more.
  function FingerprintFull(data: seq<bv8>): bv64
    requires |data| >= 65
  {
    var length := |data|;
    var k0: bv64 := 0xa5b85c5e198ed849;
    var k1: bv64 := 0x8d58ac26afe12e47;
    var x := LE64(data, 0);
    var y := LE64(data, length - 16) ^ k1;
    var z := LE64(data, length - 56) ^ k0;
    var v := FingerprintWeak32(data[length - 64..], ToBv64(length), y);
    var w := FingerprintWeak32(data[length - 32..], ToBv64(length) * k1, k0);
    var z1 := z + FarmShiftMix(v.1) * k1;
    var x1 := RotR64(z1 + x, 39) * k1;
    var y1 := RotR64(y, 33) * k1;
    // remaining = (length - 1) - (length - 1) mod 64, a multiple of 64.
    var remaining := (length - 1) - (length - 1) % 64;
    FingerprintLoop(data, 0, remaining, x1, y1, z1, v.0, v.1, w.0, w.1)
  }

  // hashing.fingerprintHash33To64: inputs of 33 to 64 bytes.
  function FingerprintHash33To64(data: seq<bv8>): bv64
    requires 33 <= |data| <= 64
  {
    var length := |data|;
    var k0: bv64 := 0xa5b85c5e198ed849;
    var k2: bv64 := 0xc47b6e9e3a970ed3;
    var z1 := LE64(data, 24);
    var a1 := LE64(data, 0) + (ToBv64(length) + LE64(data, length - 16)) * k0;
    var b1 := RotR64(a1 + z1, 52);
    var c1 := RotR64(a1, 37);
    var a2 := a1 + LE64(data, 8);
    var c2 := c1 + RotR64(a2, 7);
    var a3 := a2 + LE64(data, 16);
    var vf := a3 + z1;
    var vs := b1 + RotR64(a3, 31) + c2;
    var a4 := LE64(data, 16) + LE64(data, length - 32);
    var z2 := LE64(data, length - 8);
    var b2 := RotR64(a4 + z2, 52);
    var c3 := RotR64(a4, 37);
    var a5 := a4 + LE64(data, length - 24);
    var c4 := c3 + RotR64(a5, 7);
    var a6 := a5 + LE64(data, length - 16);
    var wf := a6 + z2;
    var ws := b2 + RotR64(a6, 31) + c4;
    var r := FarmShiftMix((vf + ws) * k2 + (wf + vs) * k0);
    FarmShiftMix(r * k0 + vs) * k2
  }

  // Go's loop over whole eight-byte words, while offset < aligned.
  function {:opaque} FingerprintMurmurLoop(data: seq<bv8>, offset: nat, aligned: nat, hash0: bv64): bv64
    requires offset <= aligned <= |data| && aligned % 8 == 0 && offset % 8 == 0
    requires offset == aligned || offset + 8 <= |data|
    decreases aligned - offset
  {
    if offset == aligned then hash0
    else
      assert aligned - offset >= 8;
      var k3: bv64 := 0xc6a4a7935bd1e995;
      var h1 := hash0 ^ (FarmShiftMix(LE64(data, offset) * k3) * k3);
      FingerprintMurmurLoop(data, offset + 8, aligned, h1 * k3)
  }

  // hashing.fingerprintMurmur64.
  function FingerprintMurmur64(data: seq<bv8>, seed: bv64): bv64 {
    var length := |data|;
    var k3: bv64 := 0xc6a4a7935bd1e995;
    var aligned := length - length % 8;
    var h0 := seed ^ (ToBv64(length) * k3);
    var h1 := FingerprintMurmurLoop(data, 0, aligned, h0);
    var tail := Padded(data, aligned, 8);
    assert |tail| == 8 by {
      PaddedLength(data, aligned, 8);
    }
    var h2 := if length % 8 != 0 then (h1 ^ LE64(tail, 0)) * k3 else h1;
    var h3 := FarmShiftMix(h2) * k3;
    FarmShiftMix(h3)
  }

  // hashing.fingerprint2011.
  function Fingerprint2011(data: seq<bv8>): bv64 {
    var length := |data|;
    var k0: bv64 := 0xa5b85c5e198ed849;
    var k1: bv64 := 0x8d58ac26afe12e47;
    var k2: bv64 := 0xc47b6e9e3a970ed3;
    var result: bv64 := if length <= 32 then FingerprintMurmur64(data, k0 ^ k1 ^ k2)
                        else if length <= 64 then FingerprintHash33To64(data)
                        else FingerprintFull(data);
    var u := if length >= 8 then LE64(data, 0) else k0;
    var v := if length >= 9 then LE64(data, length - 8) else k0;
    var mixed := FingerprintHash128To64(result + v, u);
    // Go: if result == 0 || result == 1 { return result + ^uint64(1) }.
    if mixed == 0 || mixed == 1 then mixed + (!!! (1 as bv64)) else mixed
  }

  // -------------------------------------------------------------------------
  // 7. The hash functions the package builds from them
  // -------------------------------------------------------------------------

  // hashing.Murmur3_32: a 32-bit code, little-endian.
  class Murmur3_32Hash extends HashFunction {
    const seed: bv32

    constructor(seed: bv32) {
      this.seed := seed;
    }

    function Hash(data: seq<bv8>): HC {
      HashFromUint32(Murmur3Sum32(data, seed))
    }
  }

  // hashing.Murmur3_128: h1 then h2, each little-endian, in a little-endian
  // 128-bit code.
  class Murmur3_128Hash extends HashFunction {
    const seed: bv32

    constructor(seed: bv32) {
      this.seed := seed;
    }

    function Hash(data: seq<bv8>): HC {
      var halves := Murmur3Sum128(data, seed);
      HC(LeBytes64(halves.0) + LeBytes64(halves.1), LittleEndian)
    }
  }

  // hashing.SipHash24: a 64-bit code, little-endian.
  class SipHash24Hash extends HashFunction {
    const k0: bv64
    const k1: bv64

    constructor(k0: bv64, k1: bv64) {
      this.k0 := k0;
      this.k1 := k1;
    }

    function Hash(data: seq<bv8>): HC {
      HashFromUint64(SipHash24(data, k0, k1))
    }
  }

  // hashing.FarmHashFingerprint64: a 64-bit code, little-endian.
  class FarmHashFingerprint64Hash extends HashFunction {
    constructor() {
    }

    function Hash(data: seq<bv8>): HC {
      HashFromUint64(FarmFingerprint64(data))
    }
  }

  // hashing.Fingerprint2011: a 64-bit code, little-endian.
  class Fingerprint2011Hash extends HashFunction {
    constructor() {
    }

    function Hash(data: seq<bv8>): HC {
      HashFromUint64(Fingerprint2011(data))
    }
  }

  // A reverse of a prefix does not look past the prefix.
  lemma {:vcs_split_on_every_assert} RevNTake(d: seq<bv8>, e: seq<bv8>, n: nat, k: nat)
    requires k <= n <= |d|
    ensures RevN(d + e, n, k) == RevN(d, n, k)
    decreases k
  {
    if k > 0 {
      RevNTake(d, e, n, k - 1);
      assert RevN(d + e, n, k - 1) == RevN(d, n, k - 1);
      RevNUnfold(d + e, n, k);
      RevNUnfold(d, n, k);
      assert (d + e)[n - k] == d[n - k];
    }
  }

  // The code widths, and with them Rendezvous's 64-bit requirement: met by
  // every one of these but Murmur3_32, whose code is 32 bits (Go panics
  // there, and the model's precondition leaves it out).
  lemma {:vcs_split_on_every_assert} CodeWidths(data: seq<bv8>)
    ensures forall f: Murmur3_32Hash :: |f.Hash(data).bytes| == 4
    ensures forall f: Murmur3_128Hash :: |f.Hash(data).bytes| == 16
    ensures forall f: SipHash24Hash :: |f.Hash(data).bytes| == 8
    ensures forall f: FarmHashFingerprint64Hash :: |f.Hash(data).bytes| == 8
    ensures forall f: Fingerprint2011Hash :: |f.Hash(data).bytes| == 8
  {
    forall f: Murmur3_32Hash | true
      ensures |f.Hash(data).bytes| == 4
    {
      assert f.Hash(data).bytes == LeBytes32(Murmur3Sum32(data, f.seed));
    }
    forall f: Murmur3_128Hash | true
      ensures |f.Hash(data).bytes| == 16
    {
      assert f.Hash(data).bytes == LeBytes64(Murmur3Sum128(data, f.seed).0) + LeBytes64(Murmur3Sum128(data, f.seed).1);
    }
    forall f: SipHash24Hash | true
      ensures |f.Hash(data).bytes| == 8
    {
      assert f.Hash(data).bytes == LeBytes64(SipHash24(data, f.k0, f.k1));
    }
    forall f: FarmHashFingerprint64Hash | true
      ensures |f.Hash(data).bytes| == 8
    {
      assert f.Hash(data).bytes == LeBytes64(FarmFingerprint64(data));
    }
    forall f: Fingerprint2011Hash | true
      ensures |f.Hash(data).bytes| == 8
    {
      assert f.Hash(data).bytes == LeBytes64(Fingerprint2011(data));
    }
  }

  // So Rendezvous is always in range for the 64- and 128-bit functions: a
  // key and a list of nodes pick the first node of highest weight.
  method {:vcs_split_on_every_assert} RendezvousWithWideHashes(key: seq<bv8>, nodes: seq<seq<bv8>>)
    returns (a: int, b: int, c: int, d: int)
    ensures -1 <= a < |nodes| && -1 <= b < |nodes| && -1 <= c < |nodes| && -1 <= d < |nodes|
  {
    forall i | 0 <= i < |nodes|
      ensures forall f: Murmur3_128Hash :: |f.Hash(Frame(key, nodes[i])).bytes| >= 8
      ensures forall f: SipHash24Hash :: |f.Hash(Frame(key, nodes[i])).bytes| >= 8
      ensures forall f: FarmHashFingerprint64Hash :: |f.Hash(Frame(key, nodes[i])).bytes| >= 8
      ensures forall f: Fingerprint2011Hash :: |f.Hash(Frame(key, nodes[i])).bytes| >= 8
    {
      CodeWidths(Frame(key, nodes[i]));
    }
    var wide := new Murmur3_128Hash(0);
    var sip := new SipHash24Hash(0x0706050403020100, 0x0f0e0d0c0b0a0908);
    var farm := new FarmHashFingerprint64Hash();
    var fp := new Fingerprint2011Hash();
    a := Rendezvous(key, nodes, wide);
    b := Rendezvous(key, nodes, sip);
    c := Rendezvous(key, nodes, farm);
    d := Rendezvous(key, nodes, fp);
  }

  // The first half of the 128-bit Murmur3 code is what AsUint64 and
  // PadToUint64 read.
  lemma {:vcs_split_on_every_assert} Murmur3_128LowHalf(data: seq<bv8>, f: Murmur3_128Hash)
    ensures var code := f.Hash(data);
            var halves := Murmur3Sum128(data, f.seed);
            AsUint64Spec(code) == halves.0 && PadToUint64Spec(code) == halves.0
  {
    var code := f.Hash(data);
    var halves := Murmur3Sum128(data, f.seed);
    var lo := LeBytes64(halves.0);
    var hi := LeBytes64(halves.1);
    assert code.bytes == lo + hi;
    assert code.order == LittleEndian;
    RevNTake(lo, hi, 8, 8);
    LeBytes64AreWords(halves.0);
    AsUint64SpecUnfold(code);
    PadToUint64SpecUnfold(code);
  }
}
