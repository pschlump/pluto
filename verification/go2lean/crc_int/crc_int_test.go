/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package crc_int_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/crc"
	"github.com/pschlump/pluto/verification/go2lean/crc_int"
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
// library, over five polynomials of each width, running values at the
// corners, and every pair of byte strings of length 0..2 drawn from 00,
// 01, 80 and ff (and some longer ones).
func TestSpecsHold(t *testing.T) {
	rng := rand.New(rand.NewSource(8500))
	data := family([]byte{0x00, 0x01, 0x80, 0xFF})
	for i := 0; i < 30; i++ {
		data = append(data, append([]byte{}, p8randBytes(rng, 3+rng.Intn(60))...))
	}
	for _, poly := range []uint32{0, 1, crc.IEEE, crc.Castagnoli, 0xFFFFFFFF} {
		for _, running := range []uint32{0, 1, 0x80000000, 0xDEADBEEF} {
			if got := crc_int.UpdateKeepsOnEmpty32(poly, running); !crc_int.SpecUpdateKeepsOnEmpty32(poly, running, got) {
				t.Fatalf("UpdateKeepsOnEmpty32(%#x, %d) = %d", poly, running, got)
			}
		}
		if got := crc_int.ChecksumEmptyIsZero32(poly); !crc_int.SpecChecksumEmptyIsZero32(poly, got) {
			t.Fatalf("ChecksumEmptyIsZero32(%#x) = %d", poly, got)
		}
		for _, d := range data {
			checksum, fromZero := crc_int.ChecksumIsUpdateFromZero32(poly, d)
			if !crc_int.SpecChecksumIsUpdateFromZero32(poly, d, checksum, fromZero) {
				t.Fatalf("ChecksumIsUpdateFromZero32(%#x, %x) = (%d, %d)", poly, d, checksum, fromZero)
			}
		}
		for _, a := range data {
			for _, b := range data {
				two, whole := crc_int.UpdateAppends32(0xDEADBEEF, poly, a, b)
				if !crc_int.SpecUpdateAppends32(0xDEADBEEF, poly, a, b, two, whole) {
					t.Fatalf("UpdateAppends32(%x, %x) = (%d, %d)", a, b, two, whole)
				}
			}
		}
	}
	for _, poly := range []uint64{0, 1, crc.ECMA, crc.ISO, 0xFFFFFFFFFFFFFFFF} {
		for _, running := range []uint64{0, 1, 0x8000000000000000, 0x0123456789ABCDEF} {
			if got := crc_int.UpdateKeepsOnEmpty64(poly, running); !crc_int.SpecUpdateKeepsOnEmpty64(poly, running, got) {
				t.Fatalf("UpdateKeepsOnEmpty64(%#x, %d) = %d", poly, running, got)
			}
		}
		if got := crc_int.ChecksumEmptyIsZero64(poly); !crc_int.SpecChecksumEmptyIsZero64(poly, got) {
			t.Fatalf("ChecksumEmptyIsZero64(%#x) = %d", poly, got)
		}
		for _, d := range data {
			checksum, fromZero := crc_int.ChecksumIsUpdateFromZero64(poly, d)
			if !crc_int.SpecChecksumIsUpdateFromZero64(poly, d, checksum, fromZero) {
				t.Fatalf("ChecksumIsUpdateFromZero64(%#x, %x) = (%d, %d)", poly, d, checksum, fromZero)
			}
		}
		for _, a := range data {
			for _, b := range data {
				two, whole := crc_int.UpdateAppends64(0x0123456789ABCDEF, poly, a, b)
				if !crc_int.SpecUpdateAppends64(0x0123456789ABCDEF, poly, a, b, two, whole) {
					t.Fatalf("UpdateAppends64(%x, %x) = (%d, %d)", a, b, two, whole)
				}
			}
		}
	}
}

func p8randBytes(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}
