/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bitmap_int_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/bitmap_int"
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
// library: buffers of length 0..2 (every one over 00, 01, 80 and ff), some
// longer ones, every offset up to a byte past each buffer, SetBit around
// its bound, and BitCount and BitPos over a set of ranges, units and bits.
func TestSpecsHold(t *testing.T) {
	rng := rand.New(rand.NewSource(8528))
	buffers := family([]byte{0x00, 0x01, 0x80, 0xFF})
	for i := 0; i < 12; i++ {
		buffers = append(buffers, append([]byte{}, randomBytes(rng, 3+rng.Intn(40))...))
	}
	edges := []int64{-5, -1, 0, 1, 3, 7, 8, 9, 15, 100}
	for _, buffer := range buffers {
		buf := append([]byte{}, buffer...)
		for offset := uint64(0); offset <= uint64(len(buf))*8+2; offset++ {
			if got := bitmap_int.GetBitIsTheBit(buf, offset); !bitmap_int.SpecGetBitIsTheBit(buf, offset, got) {
				t.Fatalf("GetBitIsTheBit(%x, %d) = %d", buf, offset, got)
			}
		}
		// SetBit writes in place when it need not grow: every call gets its
		// own copy, and the specs read the buffer as it was.
		for _, bit := range []int{-1, 0, 1, 2} {
			for _, offset := range []uint64{0, 1, 7, 8, 9, uint64(len(buf)) * 8, 255, 256, 300} {
				pristine := append([]byte{}, buffer...)
				ok, previous, now := bitmap_int.SetBitSetsTheBit(pristine, offset, bit)
				if !bitmap_int.SpecSetBitSetsTheBit(buffer, offset, bit, ok, previous, now) {
					t.Fatalf("SetBitSetsTheBit(%x, %d, %d) = (%v, %d, %d)", buffer, offset, bit, ok, previous, now)
				}
				pristine = append([]byte{}, buffer...)
				if unchanged := bitmap_int.SetBitBadBitChangesNothing(pristine, offset, bit); !bitmap_int.SpecSetBitBadBitChangesNothing(buffer, offset, bit, unchanged) {
					t.Fatalf("SetBitBadBitChangesNothing(%x, %d, %d) = %v", buffer, offset, bit, unchanged)
				}
				for _, other := range []uint64{0, 1, 3, uint64(len(buf))*8 - 1, uint64(len(buf)) * 8} {
					pristine = append([]byte{}, buffer...)
					ok, same := bitmap_int.SetBitKeepsOtherBits(pristine, offset, bit, other)
					if !bitmap_int.SpecSetBitKeepsOtherBits(buffer, offset, bit, other, ok, same) {
						t.Fatalf("SetBitKeepsOtherBits(%x, %d, %d, %d) = (%v, %v)", buffer, offset, bit, other, ok, same)
					}
				}
			}
		}
		if count := bitmap_int.BitCountWholeIsSumOfOnes(buf); !bitmap_int.SpecBitCountWholeIsSumOfOnes(buf, count) {
			t.Fatalf("BitCountWholeIsSumOfOnes(%x) = %d", buf, count)
		}
		if same := bitmap_int.BitOpNotTwiceIsItself(buf); !bitmap_int.SpecBitOpNotTwiceIsItself(buf, same) {
			t.Fatalf("BitOpNotTwiceIsItself(%x) = %v", buf, same)
		}
		if same := bitmap_int.BitOpAndWithItselfIsItself(buf); !bitmap_int.SpecBitOpAndWithItselfIsItself(buf, same) {
			t.Fatalf("BitOpAndWithItselfIsItself(%x) = %v", buf, same)
		}
		length, zero := bitmap_int.BitOpXorWithItselfIsZero(buf)
		if !bitmap_int.SpecBitOpXorWithItselfIsZero(buf, length, zero) {
			t.Fatalf("BitOpXorWithItselfIsZero(%x) = (%d, %v)", buf, length, zero)
		}
		for _, start := range edges {
			for _, end := range edges {
				for unit := -1; unit <= 2; unit++ {
					ok, count := bitmap_int.BitCountIsWithinRange(buf, start, end, unit)
					if !bitmap_int.SpecBitCountIsWithinRange(buf, start, end, unit, ok, count) {
						t.Fatalf("BitCountIsWithinRange(%x, %d, %d, %d) = (%v, %d)", buf, start, end, unit, ok, count)
					}
					for bit := -1; bit <= 2; bit++ {
						for _, endGiven := range []bool{false, true} {
							ok, pos, found, value := bitmap_int.BitPosFoundIsThatBit(buf, bit, start, end, unit, endGiven)
							if !bitmap_int.SpecBitPosFoundIsThatBit(buf, bit, start, end, unit, endGiven, ok, pos, found, value) {
								t.Fatalf("BitPosFoundIsThatBit(%x, %d, %d, %d, %d, %v) = (%v, %d, %v, %d)",
									buf, bit, start, end, unit, endGiven, ok, pos, found, value)
							}
						}
					}
				}
			}
		}
	}
	for operation := -1; operation <= 3; operation++ {
		length, ok := bitmap_int.BitOpOfNoSourceIsEmpty(operation)
		if !bitmap_int.SpecBitOpOfNoSourceIsEmpty(operation, length, ok) {
			t.Fatalf("BitOpOfNoSourceIsEmpty(%d) = (%d, %v)", operation, length, ok)
		}
	}
}

func randomBytes(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}
