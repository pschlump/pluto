/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hashing_int_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/hashing_int"
)

// family is every byte string of length 0..2 over the alphabet.
func family(alphabet []byte) [][]byte {
	out := [][]byte{nil}
	cur := [][]byte{nil}
	for n := 1; n <= 2; n++ {
		var next [][]byte
		for _, p := range cur {
			for _, v := range alphabet {
				next = append(next, append(append([]byte{}, p...), v))
			}
		}
		out = append(out, next...)
		cur = next
	}
	return out
}

// TestSpecsHold checks every go2lean spec of this package against the
// library: codes of length 0..9 (every one of length 0..2 over 00, 01, 80
// and ff, the corner patterns of each longer length, and random ones), in
// both orders, and the hash functions by number.
func TestSpecsHold(t *testing.T) {
	rng := rand.New(rand.NewSource(8512))
	var data [][]byte
	data = append(data, family([]byte{0x00, 0x01, 0x80, 0xFF})...)
	for n := 3; n <= 9; n++ {
		for _, value := range []byte{0x00, 0x01, 0x7F, 0x80, 0xFF} {
			b := make([]byte, n)
			for i := range b {
				b[i] = value
			}
			data = append(data, b)
			ascending := make([]byte, n)
			for i := range ascending {
				ascending[i] = byte(i)
			}
			data = append(data, ascending)
		}
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		data = append(data, b)
	}
	for _, d := range data {
		for _, big := range []bool{false, true} {
			length, bits := hashing_int.LenAndBits(d, big)
			if !hashing_int.SpecLenAndBits(d, big, length, bits) {
				t.Fatalf("LenAndBits(%x, %v) = (%d, %d)", d, big, length, bits)
			}
			if got := hashing_int.OrderIsKept(d, big); !hashing_int.SpecOrderIsKept(d, big, got) {
				t.Fatalf("OrderIsKept(%x, %v) = %v", d, big, got)
			}
			self, swapped := hashing_int.EqualOnlyToSameOrder(d, big)
			if !hashing_int.SpecEqualOnlyToSameOrder(d, big, self, swapped) {
				t.Fatalf("EqualOnlyToSameOrder(%x, %v) = (%v, %v)", d, big, self, swapped)
			}
			gotLength, same, independent := hashing_int.BytesAreACopy(d, big)
			if !hashing_int.SpecBytesAreACopy(d, big, gotLength, same, independent) {
				t.Fatalf("BytesAreACopy(%x, %v) = (%d, %v, %v)", d, big, gotLength, same, independent)
			}
			got, gotBig := hashing_int.CombineOrderedOfOneIsItself(d, big)
			if !hashing_int.SpecCombineOrderedOfOneIsItself(d, big, got, gotBig) {
				t.Fatalf("CombineOrderedOfOneIsItself(%x, %v) = (%x, %v)", d, big, got, gotBig)
			}
		}
		value, ok := hashing_int.AsUint32IsLittleEndian(d)
		if !hashing_int.SpecAsUint32IsLittleEndian(d, value, ok) {
			t.Fatalf("AsUint32IsLittleEndian(%x) = (%d, %v)", d, value, ok)
		}
		value, ok = hashing_int.AsUint32IsBigEndian(d)
		if !hashing_int.SpecAsUint32IsBigEndian(d, value, ok) {
			t.Fatalf("AsUint32IsBigEndian(%x) = (%d, %v)", d, value, ok)
		}
		wide, wideOK := hashing_int.AsUint64IsLittleEndian(d)
		if !hashing_int.SpecAsUint64IsLittleEndian(d, wide, wideOK) {
			t.Fatalf("AsUint64IsLittleEndian(%x) = (%d, %v)", d, wide, wideOK)
		}
		wide, wideOK = hashing_int.AsUint64IsBigEndian(d)
		if !hashing_int.SpecAsUint64IsBigEndian(d, wide, wideOK) {
			t.Fatalf("AsUint64IsBigEndian(%x) = (%d, %v)", d, wide, wideOK)
		}
		if padded := hashing_int.PadToUint64IsLittleEndian(d); !hashing_int.SpecPadToUint64IsLittleEndian(d, padded) {
			t.Fatalf("PadToUint64IsLittleEndian(%x) = %d", d, padded)
		}
		if padded := hashing_int.PadToUint64IsBigEndian(d); !hashing_int.SpecPadToUint64IsBigEndian(d, padded) {
			t.Fatalf("PadToUint64IsBigEndian(%x) = %d", d, padded)
		}
	}
	pairs := family([]byte{0x00, 0x01, 0x1F, 0x80, 0xFF})
	for _, a := range pairs {
		for _, b := range pairs {
			if got := hashing_int.CombineUnorderedOfTwoAddsBytes(a, b); !hashing_int.SpecCombineUnorderedOfTwoAddsBytes(a, b, got) {
				t.Fatalf("CombineUnorderedOfTwoAddsBytes(%x, %x) = %x", a, b, got)
			}
			if got := hashing_int.CombineOrderedOfTwoMixesBytes(a, b); !hashing_int.SpecCombineOrderedOfTwoMixesBytes(a, b, got) {
				t.Fatalf("CombineOrderedOfTwoMixesBytes(%x, %x) = %x", a, b, got)
			}
		}
	}
	for function := -1; function <= 4; function++ {
		for _, key := range data {
			if got := hashing_int.RendezvousOfNoNodes(function, key); !hashing_int.SpecRendezvousOfNoNodes(function, key, got) {
				t.Fatalf("RendezvousOfNoNodes(%d, %x) = %d", function, key, got)
			}
			if got := hashing_int.RendezvousStringOfNoNodes(function, string(key)); !hashing_int.SpecRendezvousStringOfNoNodes(function, string(key), got) {
				t.Fatalf("RendezvousStringOfNoNodes(%d, %x) = %d", function, key, got)
			}
		}
		if got := hashing_int.RendezvousOfOneNode(function, []byte("key"), []byte("node")); !hashing_int.SpecRendezvousOfOneNode(function, []byte("key"), []byte("node"), got) {
			t.Fatalf("RendezvousOfOneNode(%d) = %d", function, got)
		}
		for _, message := range data {
			for split := -1; split <= len(message)+1; split++ {
				whole, chunked := hashing_int.ChunkIndependence(function, message, split)
				if !hashing_int.SpecChunkIndependence(function, message, split, whole, chunked) {
					t.Fatalf("ChunkIndependence(%d, %x, %d) = (%x, %x)", function, message, split, whole, chunked)
				}
			}
		}
	}
}
