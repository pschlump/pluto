/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/pschlump/pluto/bitmap"
	"github.com/pschlump/pluto/crc"
	"github.com/pschlump/pluto/hashing"
	"github.com/pschlump/pluto/internal/murmur3"
	"github.com/pschlump/pluto/math_util"
)

// TestPhase8MathBitsAndHashingRegressions pins the boundary cases and
// documented panics the Phase 8 models take as preconditions or leave out:
// crc, hashing (with internal/murmur3), bitmap and math_util.  What the
// models prove is in verification/dafny/*.dfy; this is the behaviour around
// their edges.
func TestPhase8MathBitsAndHashingRegressions(t *testing.T) {
	t.Run("crc", func(t *testing.T) {
		message := []byte("123456789")
		for _, c := range []struct {
			name string
			got  uint32
			want uint32
		}{
			{"IEEE", crc.Checksum32(message, crc.IEEETable), 0xCBF43926},
			{"Castagnoli", crc.Checksum32(message, crc.CastagnoliTable), 0xE3069283},
			{"Koopman", crc.Checksum32(message, crc.KoopmanTable), 0x2D3DD0AE},
		} {
			if c.got != c.want {
				t.Errorf("Checksum32 %s = %#x, want %#x", c.name, c.got, c.want)
			}
		}
		if got := crc.Checksum64(message, crc.ECMATable); got != 0x995DC9BBDF1939FA {
			t.Errorf("Checksum64 ECMA = %#x, want 0x995DC9BBDF1939FA", got)
		}
		if got := crc.Checksum64(message, crc.ISOTable); got != 0xB90956C775A41001 {
			t.Errorf("Checksum64 ISO = %#x, want 0xB90956C775A41001", got)
		}
		if got := crc.Checksum32(nil, crc.IEEETable); got != 0 {
			t.Errorf("Checksum32 of no bytes = %#x, want 0", got)
		}
		if got := crc.Update32(0xDEADBEEF, crc.IEEETable, nil); got != 0xDEADBEEF {
			t.Errorf("Update32 of no bytes = %#x, want the running value", got)
		}
		if got := crc.Update64(1, crc.ECMATable, nil); got != 1 {
			t.Errorf("Update64 of no bytes = %#x, want the running value", got)
		}
		// A table entry is the byte run through the shift register: entry 0
		// is 0, and the next entries are the published tables' (the first
		// step of byte 1 is the polynomial, the other seven shift it).
		if crc.IEEETable[0] != 0 || crc.IEEETable[1] != 0x77073096 || crc.IEEETable[255] != 0x2d02ef8d {
			t.Errorf("IEEE table entries 0, 1 and 255 = %#x, %#x, %#x; want 0, 0x77073096, 0x2d02ef8d",
				crc.IEEETable[0], crc.IEEETable[1], crc.IEEETable[255])
		}
		if crc.ECMATable[0] != 0 || crc.ECMATable[1] != 0xb32e4cbe03a75f6f {
			t.Errorf("ECMA table entries 0 and 1 = %#x, %#x; want 0, 0xb32e4cbe03a75f6f", crc.ECMATable[0], crc.ECMATable[1])
		}
		mustPanic(t, "Update32 with a nil table", func() { crc.Update32(0, nil, message) })
		mustPanic(t, "Update64 with a nil table", func() { crc.Update64(0, nil, message) })
		mustPanic(t, "Checksum32 with a nil table", func() { crc.Checksum32(message, nil) })
		mustPanic(t, "Checksum64 with a nil table", func() { crc.Checksum64(message, nil) })
	})

	t.Run("hashing", func(t *testing.T) {
		// The accessors are the endian reading of the bytes.
		two := hashing.NewHashCode([]byte{0x01, 0x02}, hashing.LittleEndian)
		if got := two.PadToUint64(); got != 0x0201 {
			t.Errorf("PadToUint64 little-endian of 01 02 = %#x, want 0x0201", got)
		}
		if got := hashing.NewHashCode([]byte{0x01, 0x02}, hashing.BigEndian).PadToUint64(); got != 0x0102 {
			t.Errorf("PadToUint64 big-endian of 01 02 = %#x, want 0x0102", got)
		}
		eight := []byte{1, 2, 3, 4, 5, 6, 7, 8}
		if got := hashing.NewHashCode(eight, hashing.LittleEndian).AsUint64(); got != 0x0807060504030201 {
			t.Errorf("AsUint64 little-endian = %#x, want 0x0807060504030201", got)
		}
		if got := hashing.NewHashCode(eight, hashing.BigEndian).AsUint64(); got != 0x0102030405060708 {
			t.Errorf("AsUint64 big-endian = %#x, want 0x0102030405060708", got)
		}
		if got := hashing.NewHashCode(eight[:4], hashing.BigEndian).AsUint32(); got != 0x01020304 {
			t.Errorf("AsUint32 big-endian = %#x, want 0x01020304", got)
		}
		if got := hashing.NewHashCode([]byte{0xFF, 0xFF, 0xFF, 0xFE}, hashing.LittleEndian).AsInt32(); got != -16777217 {
			t.Errorf("AsInt32 of ff ff ff fe little-endian = %d, want -16777217", got)
		}
		// A short code padded in big-endian order weighs its first byte least.
		if got := hashing.NewHashCode([]byte{0x01, 0x00}, hashing.BigEndian).PadToUint64(); got != 0x0100 {
			t.Errorf("PadToUint64 big-endian of 01 00 = %#x, want 0x0100", got)
		}
		// Equal compares the order too.
		low := hashing.NewHashCode([]byte{1, 2}, hashing.LittleEndian)
		if !low.Equal(low) || low.Equal(hashing.NewHashCode([]byte{1, 2}, hashing.BigEndian)) {
			t.Error("Equal: a code equals itself and not the same bytes in the other order")
		}
		// The combiners.
		if got := hashing.CombineOrdered(low).Bytes(); !bytes.Equal(got, []byte{1, 2}) {
			t.Errorf("CombineOrdered of one code = %x, want 0102", got)
		}
		ordered := hashing.CombineOrdered(
			hashing.NewHashCode([]byte{0x01, 0x02}, hashing.LittleEndian),
			hashing.NewHashCode([]byte{0x10, 0x20}, hashing.LittleEndian))
		if got := ordered.Bytes(); !bytes.Equal(got, []byte{0x35, 0x6A}) {
			t.Errorf("CombineOrdered of 0102 and 1020 = %x, want 356a (1*37 ^ 0x10, 2*37 ^ 0x20)", got)
		}
		summed := hashing.CombineUnordered(
			hashing.NewHashCode([]byte{0xFE, 0x01}, hashing.LittleEndian),
			hashing.NewHashCode([]byte{0x03, 0x01}, hashing.LittleEndian))
		if got := summed.Bytes(); !bytes.Equal(got, []byte{0x01, 0x02}) {
			t.Errorf("CombineUnordered of fe01 and 0301 = %x, want 0102 (byte-wise, mod 256)", got)
		}
		mustPanic(t, "CombineOrdered with no code", func() { hashing.CombineOrdered() })
		mustPanic(t, "CombineUnordered with no code", func() { hashing.CombineUnordered() })
		mustPanic(t, "CombineOrdered with codes of different lengths", func() {
			hashing.CombineOrdered(low, hashing.NewHashCode([]byte{1}, hashing.LittleEndian))
		})
		// Panics by contract.
		mustPanic(t, "NewHashCode with an unknown order", func() {
			hashing.NewHashCode([]byte{1}, hashing.ByteOrder(7))
		})
		mustPanic(t, "AsUint32 with three bytes", func() { hashing.NewHashCode([]byte{1, 2, 3}, hashing.LittleEndian).AsUint32() })
		mustPanic(t, "AsUint64 with seven bytes", func() {
			hashing.NewHashCode([]byte{1, 2, 3, 4, 5, 6, 7}, hashing.LittleEndian).AsUint64()
		})
		mustPanic(t, "SipHash24 with one key word", func() { hashing.SipHash24(1) })
		mustPanic(t, "SipHash24 with three key words", func() { hashing.SipHash24(1, 2, 3) })
		mustPanic(t, "HashObject with a nil function", func() {
			hashing.HashObject(1, hashing.Int64Funnel, nil)
		})
		mustPanic(t, "HashObject with a nil funnel", func() {
			hashing.HashObject[int](1, nil, hashing.Murmur3_128())
		})
		mustPanic(t, "ConsistentHash with no bucket", func() { hashing.ConsistentHash(low, 0) })
		mustPanic(t, "ConsistentHash with a negative bucket count", func() { hashing.ConsistentHash(low, -3) })

		// Rendezvous: no nodes, one node, the 64-bit requirement, and ties.
		wide := hashing.Murmur3_128()
		if got := hashing.Rendezvous([]byte("key"), nil, wide); got != -1 {
			t.Errorf("Rendezvous with no nodes = %d, want -1", got)
		}
		if got := hashing.RendezvousString("key", nil, wide); got != -1 {
			t.Errorf("RendezvousString with no nodes = %d, want -1", got)
		}
		if got := hashing.Rendezvous([]byte("key"), [][]byte{{'a'}}, wide); got != 0 {
			t.Errorf("Rendezvous with one node = %d, want 0", got)
		}
		mustPanic(t, "Rendezvous with a nil function", func() {
			hashing.Rendezvous([]byte("key"), [][]byte{{'a'}}, nil)
		})
		mustPanic(t, "RendezvousString with a nil function", func() {
			hashing.RendezvousString("key", []string{"a"}, nil)
		})
		mustPanic(t, "Rendezvous with a 32-bit hash", func() {
			hashing.Rendezvous([]byte("key"), [][]byte{{'a'}}, hashing.Murmur3_32())
		})
		mustPanic(t, "RendezvousString with a 32-bit hash", func() {
			hashing.RendezvousString("key", []string{"a"}, hashing.Murmur3_32())
		})
		// A duplicate identity is a tie, and the earliest index wins.
		dup := [][]byte{[]byte("a"), []byte("b"), []byte("a"), []byte("c"), []byte("b")}
		for key := 0; key < 40; key++ {
			got := hashing.Rendezvous([]byte{byte(key)}, dup, wide)
			if got != 0 && got != 1 && got != 3 {
				t.Fatalf("Rendezvous over duplicated nodes = %d: a later duplicate won", got)
			}
		}
		// The same nodes in another order pick the same one.
		nodes := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma"), []byte("delta"), []byte("epsilon")}
		reordered := [][]byte{nodes[3], nodes[0], nodes[4], nodes[2], nodes[1]}
		moves := 0
		for key := 0; key < 200; key++ {
			k := []byte{byte(key), byte(key >> 8)}
			a, b := hashing.Rendezvous(k, nodes, wide), hashing.Rendezvous(k, reordered, wide)
			if string(nodes[a]) != string(reordered[b]) {
				t.Fatalf("key %d: Rendezvous picked %q in one order and %q in another", key, nodes[a], reordered[b])
			}
			// Adding a node moves a key only to the new node.
			grown := append(append([][]byte{}, nodes...), []byte("zeta"))
			c := hashing.Rendezvous(k, grown, wide)
			if c != a && c != len(nodes) {
				t.Fatalf("key %d: adding a node moved it from %d to %d, not to the new node", key, a, c)
			}
			if c != a {
				moves++
			}
		}
		if moves == 0 || moves == 200 {
			t.Fatalf("adding a node moved %d of 200 keys: the witness no longer exercises a move and a stay", moves)
		}

		// Reference values: the zero-argument SipHash24 key is Guava's, and
		// Murmur3 of nothing is nothing.
		if got := hashing.SipHash24().HashBytes(nil).AsUint64(); got != 0x726fdb47dd0e0e31 {
			t.Errorf("SipHash24() of the empty string = %#x, want 0x726fdb47dd0e0e31", got)
		}
		if got := hashing.SipHash24(0, 0).HashBytes(nil).AsUint64(); got != 0x1e924b9d737700d7 {
			t.Errorf("SipHash24(0, 0) of the empty string = %#x, want 0x1e924b9d737700d7", got)
		}
		if got := hashing.Murmur3_32().HashBytes(nil).AsUint32(); got != 0 {
			t.Errorf("Murmur3_32() of nothing = %#x, want 0", got)
		}
		empty128 := hashing.Murmur3_128().HashBytes(nil).Bytes()
		if len(empty128) != 16 || !bytes.Equal(empty128, make([]byte, 16)) {
			t.Errorf("Murmur3_128() of nothing = %x, want sixteen zero bytes", empty128)
		}
		if got := hashing.FarmHashFingerprint64().HashBytes(nil).AsUint64(); got != 0x9ae16a3b2f90404f {
			t.Errorf("FarmHashFingerprint64 of nothing = %#x, want 0x9ae16a3b2f90404f", got)
		}
		// A hasher fed in chunks is HashBytes of the whole, and the integer
		// puts are little-endian.
		h := hashing.Murmur3_128(7).NewHasher()
		h.PutUint16(0x1234)
		h.PutUint32(0x89ABCDEF)
		h.PutUint64(0x0102030405060708)
		h.PutString("x")
		if got, want := h.Hash().Bytes(), hashing.Murmur3_128(7).HashBytes([]byte{0x34, 0x12, 0xEF, 0xCD, 0xAB, 0x89, 8, 7, 6, 5, 4, 3, 2, 1, 'x'}).Bytes(); !bytes.Equal(got, want) {
			t.Errorf("a hasher fed little-endian words hashes %x, want %x", got, want)
		}
		// ConsistentHash stays in range; adding a bucket moves a key only to
		// the new bucket (Go's behaviour; not proved by the model).
		for i := 0; i < 300; i++ {
			code := hashing.Murmur3_128().HashBytes([]byte{byte(i), byte(i >> 8)})
			a, b := hashing.ConsistentHash(code, 10), hashing.ConsistentHash(code, 11)
			if a < 0 || a >= 10 || b < 0 || b >= 11 || (b != a && b != 10) {
				t.Fatalf("code %d: ConsistentHash (%d of 10, %d of 11)", i, a, b)
			}
		}
	})

	t.Run("murmur3", func(t *testing.T) {
		if h1, h2 := murmur3.Sum128(nil, 0); h1 != 0 || h2 != 0 {
			t.Errorf("Sum128(nil, 0) = (%#x, %#x), want (0, 0)", h1, h2)
		}
		// hashing.Murmur3_128 is Sum128, its two halves little-endian.
		for _, seed := range []uint32{0, 1, 0x9747b28c} {
			for n := 0; n <= 40; n++ {
				data := make([]byte, n)
				for i := range data {
					data[i] = byte(i*7 + 1)
				}
				h1, h2 := murmur3.Sum128(data, seed)
				code := hashing.Murmur3_128(seed).HashBytes(data).Bytes()
				if binary.LittleEndian.Uint64(code[:8]) != h1 || binary.LittleEndian.Uint64(code[8:]) != h2 {
					t.Fatalf("seed %#x, %d bytes: Murmur3_128's code is not Sum128's halves", seed, n)
				}
			}
		}
	})

	t.Run("bitmap", func(t *testing.T) {
		if bitmap.MaxBytes != 1<<29 || bitmap.MaxBitOffset != 1<<32-1 {
			t.Errorf("MaxBytes, MaxBitOffset = %d, %d; want 2^29, 2^32-1", bitmap.MaxBytes, bitmap.MaxBitOffset)
		}
		// Bit 0 is the most significant bit of byte 0.
		one := []byte{0x80}
		if got := bitmap.GetBit(one, 0); got != 1 {
			t.Errorf("GetBit(80, 0) = %d, want 1", got)
		}
		if got := bitmap.GetBit(one, 1); got != 0 {
			t.Errorf("GetBit(80, 1) = %d, want 0", got)
		}
		for offset := uint64(8); offset < 12; offset++ {
			if got := bitmap.GetBit(one, offset); got != 0 {
				t.Errorf("GetBit(80, %d) = %d past the end, want 0", offset, got)
			}
		}
		if got := bitmap.GetBit(nil, 1<<20); got != 0 {
			t.Errorf("GetBit(nil, a large offset) = %d, want 0", got)
		}
		// SetBit: the old value, in place, and zero-filled growth.
		buf := []byte{0x00, 0x00}
		rv, old, err := bitmap.SetBit(buf, 15, 1)
		if err != nil || old != 0 || !bytes.Equal(rv, []byte{0x00, 0x01}) || &rv[0] != &buf[0] {
			t.Errorf("SetBit in place = (%x, %d, %v), want (0001, 0, nil) in the same array", rv, old, err)
		}
		if rv, old, err = bitmap.SetBit(buf, 15, 1); err != nil || old != 1 {
			t.Errorf("SetBit again = (%x, %d, %v), want the old value 1", rv, old, err)
		}
		if rv, old, err = bitmap.SetBit(buf, 15, 0); err != nil || old != 1 || !bytes.Equal(rv, []byte{0, 0}) {
			t.Errorf("SetBit clearing = (%x, %d, %v), want (0000, 1, nil)", rv, old, err)
		}
		untouched := []byte{0xFF}
		if rv, old, err = bitmap.SetBit(untouched, 9, 1); err != nil || old != 0 || !bytes.Equal(rv, []byte{0xFF, 0x40}) {
			t.Errorf("SetBit growing = (%x, %d, %v), want (ff40, 0, nil)", rv, old, err)
		}
		if !bytes.Equal(untouched, []byte{0xFF}) {
			t.Errorf("SetBit growing changed the caller's buffer: %x", untouched)
		}
		if _, _, err = bitmap.SetBit(buf, 0, 2); !errors.Is(err, bitmap.ErrBitValue) {
			t.Errorf("SetBit with bit 2 = %v, want ErrBitValue", err)
		}
		if _, _, err = bitmap.SetBit(buf, bitmap.MaxBitOffset+1, 1); !errors.Is(err, bitmap.ErrBitOffset) {
			t.Errorf("SetBit past MaxBitOffset = %v, want ErrBitOffset", err)
		}
		// BitCount: nil, empty, bytes and bits, negative indexes.
		if got := bitmap.BitCount(nil, 0, -1, bitmap.ByteUnit); got != 0 {
			t.Errorf("BitCount(nil) = %d, want 0", got)
		}
		if got := bitmap.BitCount([]byte{}, 0, -1, bitmap.ByteUnit); got != 0 {
			t.Errorf("BitCount(empty) = %d, want 0", got)
		}
		f0f := []byte{0xF0, 0x0F, 0xFF}
		for _, c := range []struct {
			start, end int64
			unit       bitmap.Unit
			want       int64
		}{
			{0, -1, bitmap.ByteUnit, 16},
			{0, 0, bitmap.ByteUnit, 4},
			{-1, -1, bitmap.ByteUnit, 8},
			{-2, -1, bitmap.ByteUnit, 12},
			{5, 3, bitmap.ByteUnit, 0},
			// In bits: F0 is 1111 0000, 0F is 0000 1111, FF is all ones.
			{0, 3, bitmap.BitUnit, 4},
			{4, 7, bitmap.BitUnit, 0},
			{8, 11, bitmap.BitUnit, 0},
			{12, 15, bitmap.BitUnit, 4},
			{4, 15, bitmap.BitUnit, 4},
			{-4, -1, bitmap.BitUnit, 4},
			{-8, -5, bitmap.BitUnit, 4},
		} {
			if got := bitmap.BitCount(f0f, c.start, c.end, c.unit); got != c.want {
				t.Errorf("BitCount(%x, %d, %d, unit %d) = %d, want %d", f0f, c.start, c.end, c.unit, got, c.want)
			}
		}
		// BitPos: a nil buffer is an infinite zero array, an empty one is empty.
		if pos, found := bitmap.BitPos(nil, 0, 0, -1, bitmap.ByteUnit, false); !found || pos != 0 {
			t.Errorf("BitPos(nil, 0) = (%d, %v), want (0, true)", pos, found)
		}
		if pos, found := bitmap.BitPos(nil, 1, 0, -1, bitmap.ByteUnit, false); found || pos != -1 {
			t.Errorf("BitPos(nil, 1) = (%d, %v), want (-1, false)", pos, found)
		}
		for _, bit := range []int{0, 1} {
			if pos, found := bitmap.BitPos([]byte{}, bit, 0, -1, bitmap.ByteUnit, false); found || pos != -1 {
				t.Errorf("BitPos(empty, %d) = (%d, %v), want (-1, false)", bit, pos, found)
			}
		}
		allOnes := []byte{0xFF, 0xFF, 0xFF}
		if pos, found := bitmap.BitPos(allOnes, 0, 0, -1, bitmap.ByteUnit, false); !found || pos != 24 {
			t.Errorf("BitPos(ff ff ff, 0) with no end = (%d, %v), want (24, true)", pos, found)
		}
		if pos, found := bitmap.BitPos(allOnes, 0, 0, -1, bitmap.ByteUnit, true); found || pos != -1 {
			t.Errorf("BitPos(ff ff ff, 0) with an explicit end = (%d, %v), want (-1, false)", pos, found)
		}
		// The answer is a bit offset whatever the unit.
		if pos, found := bitmap.BitPos([]byte{0x00, 0x0F}, 1, 0, 1, bitmap.ByteUnit, true); !found || pos != 12 {
			t.Errorf("BitPos(00 0f, 1, bytes 0..1) = (%d, %v), want (12, true)", pos, found)
		}
		if pos, found := bitmap.BitPos([]byte{0x00, 0x0F}, 1, 0, 9, bitmap.BitUnit, true); found || pos != -1 {
			t.Errorf("BitPos(00 0f, 1, bits 0..9) = (%d, %v), want (-1, false): bit 12 is past the range", pos, found)
		}
		mustPanic(t, "BitPos with bit 2", func() { bitmap.BitPos(allOnes, 2, 0, -1, bitmap.ByteUnit, false) })
		mustPanic(t, "BitPos with an unknown unit", func() {
			bitmap.BitPos(allOnes, 0, 0, -1, bitmap.Unit(5), false)
		})
		mustPanic(t, "BitCount with an unknown unit", func() {
			bitmap.BitCount(allOnes, 0, -1, bitmap.Unit(5))
		})
		// The bit operations.
		if got := bitmap.BitOpAnd(); len(got) != 0 {
			t.Errorf("BitOpAnd of no source = %x, want empty", got)
		}
		if got := bitmap.BitOpOr(); len(got) != 0 {
			t.Errorf("BitOpOr of no source = %x, want empty", got)
		}
		if got := bitmap.BitOpXor(); len(got) != 0 {
			t.Errorf("BitOpXor of no source = %x, want empty", got)
		}
		if got := bitmap.BitOpAnd([]byte{0xF0}); !bytes.Equal(got, []byte{0xF0}) {
			t.Errorf("BitOpAnd of one source = %x, want a copy f0", got)
		}
		if got := bitmap.BitOpAnd([]byte{0xFF, 0xFF}, []byte{0x0F}); !bytes.Equal(got, []byte{0x0F, 0x00}) {
			t.Errorf("BitOpAnd(ff ff, 0f) = %x, want 0f00: AND clears the tail", got)
		}
		if got := bitmap.BitOpOr([]byte{0xFF, 0xFF}, []byte{0x0F}); !bytes.Equal(got, []byte{0xFF, 0xFF}) {
			t.Errorf("BitOpOr(ff ff, 0f) = %x, want ffff: a short source reads as zero", got)
		}
		if got := bitmap.BitOpXor([]byte{0xF0}, []byte{0x0F}); !bytes.Equal(got, []byte{0xFF}) {
			t.Errorf("BitOpXor(f0, 0f) = %x, want ff", got)
		}
		if got := bitmap.BitOpNot([]byte{0xF0, 0x00}); !bytes.Equal(got, []byte{0x0F, 0xFF}) {
			t.Errorf("BitOpNot(f0 00) = %x, want 0fff", got)
		}
		if got := bitmap.BitOpNot(nil); len(got) != 0 {
			t.Errorf("BitOpNot(nil) = %x, want empty", got)
		}
	})

	t.Run("math_util", func(t *testing.T) {
		type pair struct {
			got int8
			ok  bool
		}
		for _, c := range []struct {
			name string
			a, b int8
			want pair
		}{
			{"CheckedAdd(127, 1)", 127, 1, pair{0, false}},
			{"CheckedAdd(-128, -1)", -128, -1, pair{0, false}},
			{"CheckedAdd(127, -1)", 127, -1, pair{126, true}},
			{"CheckedAdd(-128, 1)", -128, 1, pair{-127, true}},
			{"CheckedSubtract(-128, 1)", -128, 1, pair{0, false}},
			{"CheckedSubtract(127, -1)", 127, -1, pair{0, false}},
			{"CheckedSubtract(-128, -1)", -128, -1, pair{-127, true}},
			{"CheckedMultiply(-128, -1)", -128, -1, pair{0, false}},
			{"CheckedMultiply(-128, 1)", -128, 1, pair{-128, true}},
			{"CheckedMultiply(16, 16)", 16, 16, pair{0, false}},
			{"CheckedMultiply(15, 8)", 15, 8, pair{120, true}},
			{"CheckedMultiply(0, -128)", 0, -128, pair{0, true}},
		} {
			var got pair
			switch {
			case len(c.name) > 10 && c.name[:10] == "CheckedAdd":
				got.got, got.ok = math_util.CheckedAdd(c.a, c.b)
			case len(c.name) > 15 && c.name[:15] == "CheckedSubtract":
				got.got, got.ok = math_util.CheckedSubtract(c.a, c.b)
			default:
				got.got, got.ok = math_util.CheckedMultiply(c.a, c.b)
			}
			if got != c.want {
				t.Errorf("%s = (%d, %v), want (%d, %v)", c.name, got.got, got.ok, c.want.got, c.want.ok)
			}
		}
		if r, ok := math_util.CheckedMultiply(math.MinInt64, int64(-1)); ok || r != 0 {
			t.Errorf("CheckedMultiply(MinInt64, -1) = (%d, %v), want (0, false)", r, ok)
		}
		if r, ok := math_util.CheckedAdd(uint8(255), uint8(1)); ok || r != 0 {
			t.Errorf("CheckedAdd(255, 1) as bytes = (%d, %v), want (0, false)", r, ok)
		}
		if r, ok := math_util.CheckedSubtract(uint8(0), uint8(1)); ok || r != 0 {
			t.Errorf("CheckedSubtract(0, 1) as bytes = (%d, %v), want (0, false)", r, ok)
		}
		if r, ok := math_util.CheckedMultiply(uint64(math.MaxUint64), uint64(2)); ok || r != 0 {
			t.Errorf("CheckedMultiply(MaxUint64, 2) = (%d, %v), want (0, false)", r, ok)
		}
		for _, c := range []struct {
			name string
			got  int8
			want int8
		}{
			{"SaturatingAdd(127, 1)", math_util.SaturatingAdd(int8(127), int8(1)), 127},
			{"SaturatingAdd(-128, -1)", math_util.SaturatingAdd(int8(-128), int8(-1)), -128},
			{"SaturatingAdd(100, 27)", math_util.SaturatingAdd(int8(100), int8(27)), 127},
			{"SaturatingAdd(100, 28)", math_util.SaturatingAdd(int8(100), int8(28)), 127},
			{"SaturatingSubtract(-128, 1)", math_util.SaturatingSubtract(int8(-128), int8(1)), -128},
			{"SaturatingSubtract(127, -1)", math_util.SaturatingSubtract(int8(127), int8(-1)), 127},
			{"SaturatingSubtract(-100, -27)", math_util.SaturatingSubtract(int8(-100), int8(-27)), -73},
			{"SaturatingMultiply(-128, -128)", math_util.SaturatingMultiply(int8(-128), int8(-128)), 127},
			{"SaturatingMultiply(-128, 127)", math_util.SaturatingMultiply(int8(-128), int8(127)), -128},
			{"SaturatingMultiply(-128, 1)", math_util.SaturatingMultiply(int8(-128), int8(1)), -128},
			{"SaturatingMultiply(16, 7)", math_util.SaturatingMultiply(int8(16), int8(7)), 112},
			{"SaturatingMultiply(16, 8)", math_util.SaturatingMultiply(int8(16), int8(8)), 127},
		} {
			if c.got != c.want {
				t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
			}
		}
		if got := math_util.SaturatingMultiply(uint8(255), uint8(255)); got != 255 {
			t.Errorf("SaturatingMultiply(255, 255) as bytes = %d, want 255", got)
		}
		// Conversions.
		if r, ok := math_util.CheckedConvert[int8](int16(128)); ok || r != 0 {
			t.Errorf("CheckedConvert[int8](128) = (%d, %v), want (0, false)", r, ok)
		}
		if r, ok := math_util.CheckedConvert[int8](int16(127)); !ok || r != 127 {
			t.Errorf("CheckedConvert[int8](127) = (%d, %v), want (127, true)", r, ok)
		}
		if r, ok := math_util.CheckedConvert[int8](int16(-129)); ok || r != 0 {
			t.Errorf("CheckedConvert[int8](-129) = (%d, %v), want (0, false)", r, ok)
		}
		if _, ok := math_util.CheckedConvert[uint8](int8(-1)); ok {
			t.Error("CheckedConvert[uint8](-1) = ok, want a reported overflow")
		}
		if r, ok := math_util.CheckedConvert[uint8](int16(255)); !ok || r != 255 {
			t.Errorf("CheckedConvert[uint8](255) = (%d, %v), want (255, true)", r, ok)
		}
		if r, ok := math_util.CheckedConvert[int16](uint8(200)); !ok || r != 200 {
			t.Errorf("CheckedConvert[int16](200) = (%d, %v), want (200, true)", r, ok)
		}
		if r, ok := math_util.CheckedConvert[int64](uint64(math.MaxUint64)); ok || r != 0 {
			t.Errorf("CheckedConvert[int64](MaxUint64) = (%d, %v), want (0, false)", r, ok)
		}
		if r, ok := math_util.CheckedConvert[int8](int64(math.MinInt64)); ok || r != 0 {
			t.Errorf("CheckedConvert[int8](MinInt64) = (%d, %v), want (0, false)", r, ok)
		}
		for _, c := range []struct {
			name string
			got  int8
			want int8
		}{
			{"SaturatingConvert[int8](300)", math_util.SaturatingConvert[int8](int16(300)), 127},
			{"SaturatingConvert[int8](-300)", math_util.SaturatingConvert[int8](int16(-300)), -128},
			{"SaturatingConvert[int8](100)", math_util.SaturatingConvert[int8](int16(100)), 100},
		} {
			if c.got != c.want {
				t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
			}
		}
		if got := math_util.SaturatingConvert[uint8](int8(-5)); got != 0 {
			t.Errorf("SaturatingConvert[uint8](-5) = %d, want 0", got)
		}
		// Modulo is the Euclidean remainder; GCD overflows only at 2^63.
		if r, err := math_util.Modulo(-7, 3); err != nil || r != 2 {
			t.Errorf("Modulo(-7, 3) = (%d, %v), want (2, nil)", r, err)
		}
		if r, err := math_util.Modulo(7, -3); !errors.Is(err, math_util.ErrNegative) || r != 0 {
			t.Errorf("Modulo(7, -3) = (%d, %v), want (0, ErrNegative)", r, err)
		}
		if _, err := math_util.Modulo(7, 0); !errors.Is(err, math_util.ErrDivideByZero) {
			t.Errorf("Modulo(7, 0) = %v, want ErrDivideByZero", err)
		}
		if r, err := math_util.Modulo(math.MinInt64, 3); err != nil || r != 1 {
			t.Errorf("Modulo(MinInt64, 3) = (%d, %v), want (1, nil)", r, err)
		}
		if r, err := math_util.Modulo(uint8(7), uint8(3)); err != nil || r != 1 {
			t.Errorf("Modulo(7, 3) as bytes = (%d, %v), want (1, nil)", r, err)
		}
		for _, c := range []struct {
			a, b int
			want int
		}{
			{-12, 18, 6}, {18, -12, 6}, {12, 18, 6}, {0, 0, 0}, {0, 5, 5}, {5, 0, 5}, {17, 13, 1}, {1071, 462, 21},
		} {
			if r, err := math_util.GCD(c.a, c.b); err != nil || r != c.want {
				t.Errorf("GCD(%d, %d) = (%d, %v), want (%d, nil)", c.a, c.b, r, err, c.want)
			}
		}
		if _, err := math_util.GCD(math.MinInt64, math.MinInt64); !errors.Is(err, math_util.ErrOverflow) {
			t.Errorf("GCD(MinInt64, MinInt64) = %v, want ErrOverflow: the gcd is 2^63", err)
		}
		if _, err := math_util.GCD(math.MinInt64, 0); !errors.Is(err, math_util.ErrOverflow) {
			t.Errorf("GCD(MinInt64, 0) = %v, want ErrOverflow", err)
		}
		if r, err := math_util.GCD(int64(math.MinInt64), int64(1<<62)); err != nil || r != 1<<62 {
			t.Errorf("GCD(MinInt64, 2^62) = (%d, %v), want (2^62, nil)", r, err)
		}
		if r, err := math_util.GCD(uint64(math.MaxUint64), uint64(6700417)); err != nil || r != 6700417 {
			t.Errorf("GCD(MaxUint64, 6700417) = (%d, %v), want (6700417, nil)", r, err)
		}
		mustPanic(t, "CheckedPow with a negative exponent", func() { math_util.CheckedPow(int8(2), -1) })
	})
}
